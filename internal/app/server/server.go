package server

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/sessions"

	"github.com/arran4/goa4web/config"
	"github.com/arran4/goa4web/core"
	"github.com/arran4/goa4web/core/common"
	"github.com/arran4/goa4web/core/consts"
	coretemplates "github.com/arran4/goa4web/core/templates"
	"github.com/arran4/goa4web/handlers"
	"github.com/arran4/goa4web/internal/db"
	"github.com/arran4/goa4web/internal/dbdrivers"
	"github.com/arran4/goa4web/internal/dlq"
	"github.com/arran4/goa4web/internal/email"
	"github.com/arran4/goa4web/internal/eventbus"
	"github.com/arran4/goa4web/internal/jobs"
	"github.com/arran4/goa4web/internal/middleware"
	nav "github.com/arran4/goa4web/internal/navigation"
	"github.com/arran4/goa4web/internal/router"
	"github.com/arran4/goa4web/internal/stats"
	"github.com/arran4/goa4web/internal/tasks"
	"github.com/arran4/goa4web/internal/websocket"
	"github.com/arran4/goa4web/workers"
)

// AuthenticationInterruptionHandler may handle a request after its previously
// authenticated session has been invalidated and before the login redirect.
type AuthenticationInterruptionHandler func(http.ResponseWriter, *http.Request) bool

// gracefulShutdownTimeout bounds cooperative HTTP, event-bus, and worker shutdown.
const gracefulShutdownTimeout = 5 * time.Second

// Server bundles the application's configuration, router and runtime dependencies.
type Server struct {
	RouterReg       *router.Registry
	Nav             *nav.Registry
	Config          *config.RuntimeConfig
	ConfigFile      string
	Router          http.Handler
	NotFoundHandler http.Handler
	Store           *sessions.CookieStore
	DB              *sql.DB
	Queries         db.Querier
	Bus             *eventbus.Bus
	EmailReg        *email.Registry

	// Signing keys (simple strings, no complex objects)
	FeedSignKey  string
	ImageSignKey string
	LinkSignKey  string
	ShareSignKey string

	SessionManager  common.SessionManager
	TasksReg        *tasks.Registry
	DBReg           *dbdrivers.Registry
	DLQReg          *dlq.Registry
	Websocket       *websocket.Module
	LanguageCache   *common.LanguageCache
	HTTPClient      *http.Client
	authInterrupted AuthenticationInterruptionHandler

	WorkerCancel context.CancelFunc
	WorkerGroup  *workers.Group
	JobService   *jobs.Service

	addr       string
	httpServer *http.Server

	cachedEmailProvider common.MailProvider
	cachedEmailError    error
	lastEmailConfig     *config.RuntimeConfig
	emailMu             sync.Mutex

	trustedProxiesParsed []netip.Prefix
	lastTrustedProxies   string
	configMu             sync.Mutex
	shutdownMu           sync.Mutex
	shutdownAttempted    bool
}

// Addr returns the address the server is listening on after Start is called.
func (s *Server) Addr() string {
	s.shutdownMu.Lock()
	defer s.shutdownMu.Unlock()
	return s.addr
}

// Start begins serving HTTP requests on the given address. If the port is
// specified as :0, the automatically chosen address can be retrieved via Addr().
func (s *Server) Start(addr string) error {
	s.shutdownMu.Lock()
	stopping := s.shutdownAttempted
	s.shutdownMu.Unlock()
	if stopping {
		return nil
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}
	boundAddr := ln.Addr().String()
	httpServer := &http.Server{Handler: s.Router}

	s.shutdownMu.Lock()
	if s.shutdownAttempted {
		s.shutdownMu.Unlock()
		_ = ln.Close()
		return nil
	}
	s.addr = boundAddr
	s.httpServer = httpServer
	s.shutdownMu.Unlock()

	log.Printf("Server started on http://%s", boundAddr)
	if err := httpServer.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}

// Shutdown stops HTTP intake, drains accepted bus work, and then cancels workers.
func (s *Server) Shutdown(ctx context.Context) error {
	s.shutdownMu.Lock()
	s.shutdownAttempted = true
	httpServer := s.httpServer
	s.shutdownMu.Unlock()
	var firstErr error
	if httpServer != nil {
		if err := httpServer.Shutdown(ctx); err != nil {
			firstErr = fmt.Errorf("shutdown server: %w", err)
			if closeErr := httpServer.Close(); closeErr != nil && !errors.Is(closeErr, http.ErrServerClosed) {
				log.Printf("force close HTTP server: %v", closeErr)
			}
		}
	}
	if s.Bus != nil {
		if err := s.Bus.Shutdown(ctx); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("drain event bus: %w", err)
		}
	}
	if s.WorkerCancel != nil {
		s.WorkerCancel()
	}
	if s.WorkerGroup != nil {
		if err := s.WorkerGroup.Wait(ctx); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("wait for workers: %w", err)
		}
	}
	return firstErr
}

// Close releases resources associated with the server such as background
// workers, the event bus and the database connection.
func (s *Server) Close() {
	s.shutdownMu.Lock()
	shutdownAttempted := s.shutdownAttempted
	s.shutdownMu.Unlock()
	if !shutdownAttempted {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), gracefulShutdownTimeout)
		if err := s.Shutdown(shutdownCtx); err != nil {
			log.Printf("server close: %v", err)
		}
		cancel()
	} else if s.WorkerCancel != nil {
		s.WorkerCancel()
	}
	if s.DB != nil {
		if err := s.DB.Close(); err != nil {
			log.Printf("DB close error: %v", err)
		}
	}
}

// Option configures the Server returned by New.
type Option func(*Server)

// WithHandler sets the HTTP handler used by the server.
func WithHandler(h http.Handler) Option { return func(s *Server) { s.Router = h } }

// WithStore sets the session store used by the server.
func WithStore(store *sessions.CookieStore) Option { return func(s *Server) { s.Store = store } }

// WithDB sets the database pool.
func WithDB(db *sql.DB) Option { return func(s *Server) { s.DB = db } }

// WithQuerier sets a custom query implementation for the server.
func WithQuerier(q db.Querier) Option { return func(s *Server) { s.Queries = q } }

// WithConfig supplies the runtime configuration.
func WithConfig(cfg *config.RuntimeConfig) Option { return func(s *Server) { s.Config = cfg } }

// WithConfigFile sets the config file path.
func WithConfigFile(path string) Option { return func(s *Server) { s.ConfigFile = path } }

// WithRouterRegistry sets the router registry.
func WithRouterRegistry(r *router.Registry) Option { return func(s *Server) { s.RouterReg = r } }

// WithNavRegistry sets the navigation registry.
func WithNavRegistry(n *nav.Registry) Option { return func(s *Server) { s.Nav = n } }

// WithDLQRegistry sets the dead letter queue registry.
func WithDLQRegistry(r *dlq.Registry) Option { return func(s *Server) { s.DLQReg = r } }

// WithBus sets the event bus used by the server.
func WithBus(b *eventbus.Bus) Option { return func(s *Server) { s.Bus = b } }

// WithEmailRegistry sets the email provider registry.
func WithEmailRegistry(r *email.Registry) Option { return func(s *Server) { s.EmailReg = r } }

// WithImageSignKey sets the image signing key.
func WithImageSignKey(key string) Option {
	return func(s *Server) { s.ImageSignKey = key }
}

// WithHTTPClient sets the HTTP client used by the server and background workers.
func WithHTTPClient(client *http.Client) Option {
	return func(s *Server) { s.HTTPClient = client }
}

// WithLinkSignKey sets the external link signing key.
func WithLinkSignKey(key string) Option {
	return func(s *Server) { s.LinkSignKey = key }
}

// WithShareSignKey sets the share signing key.
func WithShareSignKey(key string) Option {
	return func(s *Server) { s.ShareSignKey = key }
}

// WithFeedSignKey sets the feed signing key.
func WithFeedSignKey(key string) Option {
	return func(s *Server) { s.FeedSignKey = key }
}

// WithSessionManager sets the session manager used by the server.
func WithSessionManager(sm common.SessionManager) Option {
	return func(s *Server) { s.SessionManager = sm }
}

// WithAuthenticationInterruptionHandler offers invalidated authenticated
// requests to h before the normal login redirect discards their request body.
func WithAuthenticationInterruptionHandler(h AuthenticationInterruptionHandler) Option {
	return func(s *Server) { s.authInterrupted = h }
}

// WithDBRegistry sets the database driver registry.
func WithDBRegistry(r *dbdrivers.Registry) Option { return func(s *Server) { s.DBReg = r } }

// WithWebsocket sets the websocket module.
func WithWebsocket(w *websocket.Module) Option { return func(s *Server) { s.Websocket = w } }

// WithTasksRegistry sets the tasks registry used by the server.
func WithTasksRegistry(r *tasks.Registry) Option { return func(s *Server) { s.TasksReg = r } }

// WithJobService sets the durable background job service used by the server.
func WithJobService(svc *jobs.Service) Option { return func(s *Server) { s.JobService = svc } }

func (s *Server) getJobService(q db.Querier) *jobs.Service {
	if s.JobService != nil {
		return s.JobService
	}
	if q == nil {
		return nil
	}
	s.configMu.Lock()
	defer s.configMu.Unlock()
	if s.JobService == nil {
		s.JobService = jobs.NewConfiguredService(q)
	}
	return s.JobService
}

// New returns a Server configured using the supplied options.
func New(opts ...Option) *Server {
	s := &Server{
		LanguageCache: common.NewLanguageCache(),
	}
	for _, o := range opts {
		o(s)
	}

	return s
}

func (s *Server) getEmailProvider() (common.MailProvider, error) {
	s.emailMu.Lock()
	defer s.emailMu.Unlock()
	if s.lastEmailConfig == s.Config {
		return s.cachedEmailProvider, s.cachedEmailError
	}
	p, err := s.EmailReg.ProviderFromConfig(s.Config)
	s.cachedEmailProvider = p
	s.cachedEmailError = err
	s.lastEmailConfig = s.Config
	return p, err
}

func (s *Server) getTrustedProxies() []netip.Prefix {
	s.configMu.Lock()
	defer s.configMu.Unlock()

	current := s.Config.TrustedProxies
	if s.lastTrustedProxies == current && s.trustedProxiesParsed != nil {
		return s.trustedProxiesParsed
	}

	var parsed []netip.Prefix
	if current != "" {
		for p := range strings.SplitSeq(current, ",") {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			if prefix, err := netip.ParsePrefix(p); err == nil {
				parsed = append(parsed, prefix)
			} else if addr, err := netip.ParseAddr(p); err == nil {
				parsed = append(parsed, netip.PrefixFrom(addr, addr.BitLen()))
			} else {
				log.Printf("invalid trusted proxy: %s", p)
			}
		}
	}
	s.trustedProxiesParsed = parsed
	s.lastTrustedProxies = current
	return parsed
}

// CoreDataMiddleware constructs the middleware responsible for populating
// CoreData in the request context using the server's configured dependencies.
func (s *Server) GetCoreData(w http.ResponseWriter, r *http.Request) (*common.CoreData, *http.Request) {
	session, err := core.GetSession(r)
	if err != nil {
		core.SessionErrorRedirect(w, r, err)
		return nil, nil
	}
	queries := s.Queries
	if queries == nil {
		if s.DB != nil {
			queries = db.NewForDriver(s.DB, s.Config.DBDriver)
		}
	}
	sm := s.SessionManager
	if sm == nil && queries != nil {
		sm = db.NewSessionProxy(queries)
	}

	var uid int32
	var sessionUID int32
	if v, ok := session.Values["UID"].(int32); ok {
		sessionUID = v
	}

	invalidated := false
	// Issue 3102: Enforce SessionRef hash check.
	// Only lookup UID from db based on HashSessionRef.
	// Reject legacy or missing SessionRefs by clearing the session UID.
	if ref, ok := session.Values["SessionRef"].(string); ok && ref != "" && sm != nil {
		hash := core.HashSessionRef(ref)
		validUID, err := sm.GetSessionUserID(r.Context(), hash)
		if err == nil && validUID > 0 && sessionUID == validUID {
			uid = validUID
		} else {
			invalidated = true
		}
	} else {
		// Legacy cookie or missing SessionRef. Do not trust UID.
		if _, ok := session.Values["UID"]; ok {
			invalidated = true
		}
	}
	if expi, ok := session.Values["ExpiryTime"]; ok {
		var exp int64
		switch t := expi.(type) {
		case int64:
			exp = t
		case int:
			exp = int64(t)
		case float64:
			exp = int64(t)
		}
		if exp != 0 && time.Now().Unix() > exp {
			invalidated = true
		}
	}

	if invalidated {
		uid = 0
		// Canonical safe recovery path for missing/malformed/mismatched/revoked auth.
		if ref, ok := session.Values["SessionRef"].(string); ok && ref != "" && sm != nil {
			if err := sm.DeleteSessionByID(r.Context(), core.HashSessionRef(ref)); err != nil {
				log.Printf("failed to revoke expired/invalidated session: %v", err)
			}
		}
		for k := range session.Values {
			delete(session.Values, k)
		}
		session.Options.MaxAge = -1

		// Clear CSRF session as well
		csrfSessionName := core.SessionName + "_csrf"
		if csrfSession, err := core.Store.Get(r, csrfSessionName); err == nil && csrfSession != nil {
			for k := range csrfSession.Values {
				delete(csrfSession.Values, k)
			}
			csrfSession.Options.MaxAge = -1
			_ = csrfSession.Save(r, w)
		}
		if s.authInterrupted == nil {
			_ = middleware.RedirectToLogin(w, r, session)
			return nil, nil
		}
	}
	if queries == nil {
		ue := common.UserError{Err: fmt.Errorf("db not initialized"), ErrorMessage: "database unavailable"}
		log.Printf("%s: %v", ue.ErrorMessage, ue.Err)
		handlers.RenderErrorPage(w, r, errors.New(ue.ErrorMessage))
		return nil, nil
	}

	if s.Config.DBLogVerbosity > 0 && s.DB != nil {
		log.Printf("db pool stats: %+v", s.DB.Stats())
	}

	base := "http://" + r.Host
	if s.Config.BaseURL != "" {
		base = strings.TrimRight(s.Config.BaseURL, "/")
	}
	provider, providerErr := s.getEmailProvider()
	trustedProxies := s.getTrustedProxies()
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	modules := []string{}
	if s.RouterReg != nil {
		modules = s.RouterReg.Names()
	}
	customQueries, _ := queries.(db.CustomQueries)
	coreOpts := []common.CoreOption{
		common.WithSiteTemplateRenderer(func(cd *common.CoreData, w io.Writer, request *http.Request, name string, data any) error {
			var opts []coretemplates.Option
			if cd.Config != nil && cd.Config.TemplatesDir != "" {
				opts = append(opts, coretemplates.WithDir(cd.Config.TemplatesDir))
			}
			if cd.Silent {
				opts = append(opts, coretemplates.WithSilence(true))
			}
			return coretemplates.GetCompiledSiteTemplates(cd.Funcs(request), opts...).ExecuteTemplate(w, name, data)
		}),
		common.WithImageSignKey(s.ImageSignKey),
		common.WithCustomQueries(customQueries),
		common.WithLinkSignKey(s.LinkSignKey),
		common.WithShareSignKey(s.ShareSignKey),
		common.WithFeedSignKey(s.FeedSignKey),
		common.WithEventBus(s.Bus),
		common.WithSession(session),
		common.WithEmailProvider(provider),
		common.WithAbsoluteURLBase(base),
		common.WithSessionManager(sm),
		common.WithNavRegistry(s.Nav),
		common.WithTasksRegistry(s.TasksReg),
		common.WithDLQRegistry(s.DLQReg),
		common.WithDBRegistry(s.DBReg),
		common.WithEmailRegistry(s.EmailReg),
		common.WithRouterModules(modules),
		common.WithOffset(offset),
		common.WithSiteTitle("Arran's Site"),
		common.WithTrustedProxies(trustedProxies),
		common.WithLanguageCache(s.LanguageCache),
		common.WithWebAuthn(),
	}
	if s.HTTPClient != nil {
		coreOpts = append(coreOpts, common.WithHTTPClient(s.HTTPClient))
	}
	if jobSvc := s.getJobService(queries); jobSvc != nil {
		coreOpts = append(coreOpts, common.WithJobService(jobSvc))
	}
	if s.WorkerGroup != nil {
		coreOpts = append(coreOpts, common.WithBackgroundRunner(s.WorkerGroup))
	}
	cd := common.NewCoreData(r.Context(), queries, s.Config, coreOpts...)
	if providerErr != nil {
		cd.EmailProviderError = providerErr.Error()
	}
	cd.UserID = uid
	_ = cd.UserRoles()

	cd.AdminMode = r.URL.Query().Get("mode") == "admin"
	if strings.HasPrefix(r.URL.Path, "/admin") && cd.HasAdminRole() {
		cd.AdminMode = true
	}
	if s.Nav != nil {
		cd.IndexItems = s.Nav.IndexItemsWithPermission(func(section, item string) bool {
			return cd.HasGrant(section, item, "view", 0) || cd.IsAdmin()
		})
	}
	cd.FeedsEnabled = s.Config.FeedsEnabled
	if uid != 0 && s.Config.NotificationsEnabled {
		cd.NotificationCount = int32(cd.UnreadNotificationCount())
	}
	ctx := context.WithValue(r.Context(), consts.KeyCoreData, cd)
	rCtx := r.WithContext(ctx)
	if invalidated {
		if s.authInterrupted != nil {
			if err := session.Save(rCtx, w); err != nil {
				log.Printf("save invalidated session before interruption handler: %v", err)
			} else if s.authInterrupted(w, rCtx) {
				return nil, nil
			}
		}
		_ = middleware.RedirectToLogin(w, rCtx, session)
		return nil, nil
	}
	return cd, rCtx
}

func (s *Server) CoreDataMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, rCtx := s.GetCoreData(w, r); rCtx != nil {
				next.ServeHTTP(w, rCtx)
			}
		})
	}
}

// startWorkers launches the background workers when the server starts.
func (s *Server) startWorkers(ctx context.Context) {
	if s.WorkerCancel != nil {
		return
	}
	emailProvider, err := s.EmailReg.ProviderFromConfig(s.Config)
	if err != nil {
		log.Printf("Email provider init failed: %v", err)
	}
	if s.Config.EmailEnabled && s.Config.EmailProvider != "" && s.Config.EmailFrom == "" {
		log.Printf("%s not set while EMAIL_PROVIDER=%s", config.EnvEmailFrom, s.Config.EmailProvider)
	}
	var q db.Querier
	if s.Queries != nil {
		q = s.Queries
	} else if s.DB != nil {
		q = db.NewForDriver(s.DB, s.Config.DBDriver)
	} else {
		log.Printf("startWorkers: no db or querier available")
		return
	}
	dlqProvider := s.DLQReg.ProviderFromConfig(s.Config, q)
	var workerOpts []workers.Option
	if s.HTTPClient != nil {
		workerOpts = append(workerOpts, workers.WithHTTPClient(s.HTTPClient))
	}
	if jobSvc := s.getJobService(q); jobSvc != nil {
		workerOpts = append(workerOpts, workers.WithJobService(jobSvc))
	}
	s.WorkerGroup = workers.Start(context.WithoutCancel(ctx), q, emailProvider, dlqProvider, s.Config, s.Bus, workerOpts...)
	s.WorkerCancel = s.WorkerGroup.Cancel
}

// Run starts the HTTP server and blocks until the context is cancelled.
func Run(ctx context.Context, srv *Server, addr string) error {
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- srv.Start(addr)
	}()
	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
	}
	log.Printf("Shutting down server...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), gracefulShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown error: %w", err)
	}

	modules := []string{}
	if srv.RouterReg != nil {
		modules = srv.RouterReg.Names()
	}
	data := stats.BuildServerStatsData(srv.Config, srv.ConfigFile, srv.TasksReg, srv.DBReg, srv.DLQReg, srv.EmailReg, modules)

	if b, err := formatServerStats(data); err == nil {
		log.Printf("%s", b)
	} else {
		log.Printf("Server stats error: %v", err)
	}

	if srv.DB != nil {
		queries := db.NewForDriver(srv.DB, srv.Config.DBDriver)
		customQueries, _ := queries.(db.CustomQueries)
		usageCtx, usageCancel := context.WithTimeout(context.Background(), time.Second)
		defer usageCancel()
		usageData := stats.BuildUsageStatsData(usageCtx, queries, customQueries, srv.Config.StatsStartYear)
		if b, err := formatUsageStats(usageData); err == nil {
			log.Printf("%s", b)
		} else {
			log.Printf("Usage stats error: %v", err)
		}
	}

	return nil
}

// RunContext starts the server using the configured HTTPListen address.
func (s *Server) RunContext(ctx context.Context) error {
	s.startWorkers(ctx)
	return Run(ctx, s, s.Config.HTTPListen)
}
