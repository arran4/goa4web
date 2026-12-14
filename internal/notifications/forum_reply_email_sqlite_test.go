//go:build sqlite || sqlite3

package notifications

import (
	"context"
	"database/sql"
	"errors"
	"net/mail"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/arran4/goa4web/config"
	"github.com/arran4/goa4web/internal/db"
	"github.com/arran4/goa4web/internal/email/mock"
	"github.com/arran4/goa4web/migrations"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

type pauseBeforeSealQuerier struct {
	db.Querier
	onSealAttempt func()
}

func (q *pauseBeforeSealQuerier) SystemSealForumReplyEmailWindow(ctx context.Context, arg db.SystemSealForumReplyEmailWindowParams) (int64, error) {
	if q.onSealAttempt != nil {
		q.onSealAttempt()
	}
	return q.Querier.SystemSealForumReplyEmailWindow(ctx, arg)
}

type failingSendProvider struct {
	*mock.Provider
	err error
}

func (p *failingSendProvider) Send(ctx context.Context, to mail.Address, raw []byte) error {
	if err := p.Provider.Send(ctx, to, raw); err != nil {
		return err
	}
	return p.err
}

func openReplyEmailConcurrencyDB(t *testing.T) (*sql.DB, db.Querier) {
	t.Helper()
	ctx := t.Context()
	conn, err := sql.Open("sqlite", "file:reply_email_concurrency?mode=memory&cache=shared&_pragma=busy_timeout(5000)")
	require.NoError(t, err)
	conn.SetMaxOpenConns(4)
	t.Cleanup(func() { _ = conn.Close() })
	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, migrations.ForDriver("sqlite3"))
	require.NoError(t, err)
	_, err = provider.Up(ctx)
	require.NoError(t, err)
	for _, stmt := range []string{
		`INSERT INTO users (idusers, username, email) VALUES (1, 'alice', 'alice@example.test')`,
		`INSERT INTO user_emails (user_id, email, verified_at) VALUES (1, 'alice@example.test', CURRENT_TIMESTAMP)`,
		`INSERT INTO preferences (users_idusers, emailforumupdates) VALUES (1, 1)`,
		`INSERT INTO forumtopic (idforumtopic, handler, title) VALUES (5, 'private', 'Staff')`,
		`INSERT INTO forumthread (idforumthread, forumtopic_idforumtopic, firstpost) VALUES (6, 5, 7)`,
		`INSERT INTO comments (idcomments, forumthread_id, users_idusers, text) VALUES (7, 6, 1, 'opener'), (8, 6, 1, 'reply')`,
		`INSERT INTO grants (user_id, section, item, item_id, action, rule_type) VALUES (1, 'privateforum', 'topic', 5, 'view', 'allow'), (1, 'privateforum_thread', 'thread', 6, 'view', 'allow')`,
		`INSERT INTO subscriptions (users_idusers, pattern, method) VALUES (1, 'reply:/private/topic/5/thread/6/*', 'email')`,
	} {
		_, err = conn.ExecContext(ctx, stmt)
		require.NoError(t, err)
	}
	return conn, db.NewForDriver(conn, "sqlite3")
}

func TestProcessForumReplyEmailWindow_ConcurrentWorkersAndStaleLeaseFence_SQLite(t *testing.T) {
	ctx := t.Context()
	_, q := openReplyEmailConcurrencyDB(t)
	require.NoError(t, q.SystemQueueForumReplyEmailActivity(ctx, db.SystemQueueForumReplyEmailActivityParams{
		RecipientID: 1, ThreadID: 6, ActivityPosition: 8 << 32, WindowEnd: 1000,
	}))

	cfg := config.NewRuntimeConfig()
	cfg.EmailEnabled = true
	cfg.EmailFrom = "noreply@example.test"
	var nowUnix atomic.Int64
	nowUnix.Store(1000)
	clock := func() time.Time { return time.Unix(nowUnix.Load(), 0).UTC() }

	mockProv := &mock.Provider{}
	failProv := &failingSendProvider{Provider: mockProv, err: errors.New("ambiguous timeout")}

	// Stale worker claims at 1000, pauses past lease expiry (1000 + 2m = 1120) while worker B reclaims and attempts send.
	paused := make(chan struct{})
	resumed := make(chan struct{})
	var once sync.Once
	staleQ := &pauseBeforeSealQuerier{
		Querier: q,
		onSealAttempt: func() {
			once.Do(func() {
				close(paused)
				<-resumed
			})
		},
	}
	staleWorker := New(WithQueries(staleQ), WithConfig(cfg), WithReplyEmailClock(clock), WithEmailProvider(mockProv))
	staleErrCh := make(chan error, 1)
	go func() {
		staleErrCh <- staleWorker.ProcessForumReplyEmailWindow(ctx)
	}()

	select {
	case <-paused:
	case err := <-staleErrCh:
		t.Fatalf("stale worker exited before reaching seal: %v", err)
	}
	nowUnix.Store(1120)
	workerB := New(WithQueries(q), WithConfig(cfg), WithReplyEmailClock(clock), WithEmailProvider(failProv))
	require.ErrorContains(t, workerB.ProcessForumReplyEmailWindow(ctx), "uncertain outcome")
	require.Len(t, mockProv.Messages, 1)

	close(resumed)
	require.NoError(t, <-staleErrCh)
	require.Len(t, mockProv.Messages, 1, "stale lease holder must be fenced out before calling provider")

	// Before retry backoff (1120 + 5m - 1s), no retry runs.
	nowUnix.Store(1120 + int64(5*time.Minute/time.Second) - 1)
	require.NoError(t, New(WithQueries(q), WithConfig(cfg), WithReplyEmailClock(clock), WithEmailProvider(mockProv)).ProcessForumReplyEmailWindow(ctx))
	require.Len(t, mockProv.Messages, 1)

	// At backoff (1120 + 5m), two concurrent workers race; only one retry is sent.
	nowUnix.Store(1120 + int64(5*time.Minute/time.Second))
	var start sync.WaitGroup
	start.Add(1)
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			start.Wait()
			_ = New(WithQueries(q), WithConfig(cfg), WithReplyEmailClock(clock), WithEmailProvider(mockProv)).ProcessForumReplyEmailWindow(ctx)
		}()
	}
	start.Done()
	wg.Wait()
	require.Len(t, mockProv.Messages, 2, "only one concurrent worker may send the bounded retry")
}
