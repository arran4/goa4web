package scenario

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/arran4/goa4web/config"
	"github.com/arran4/goa4web/core/common"
	"github.com/arran4/goa4web/handlers/auth"
	"github.com/arran4/goa4web/internal/db"
	notif "github.com/arran4/goa4web/internal/notifications"
)

// ErrUnsupportedOperation indicates that an operation is valid in format but not yet supported by this runner.
type ErrUnsupportedOperation struct {
	Op        string
	EventFile string
}

func (e ErrUnsupportedOperation) Error() string {
	if e.EventFile != "" {
		return fmt.Sprintf("event %s: operation %q is not supported for application in this runner", e.EventFile, e.Op)
	}
	return fmt.Sprintf("operation %q is not supported for application in this runner", e.Op)
}

// ApplyResult contains the outcome of applying a scenario.
type ApplyResult struct {
	ScenarioName  string
	EventsApplied int
	Registry      *RefRegistry
}

// Runner applies validated scenario events to a goa4web database instance.
type Runner struct {
	coreData     *common.CoreData
	opRegistry   *Registry
	refRegistry  *RefRegistry
	supportedOps map[string]bool
}

// Option configures a Runner.
type Option func(*Runner)

// WithOpRegistry sets a custom Operation Registry on the Runner.
func WithOpRegistry(reg *Registry) Option {
	return func(r *Runner) {
		r.opRegistry = reg
	}
}

// WithRefRegistry sets a custom RefRegistry on the Runner.
func WithRefRegistry(reg *RefRegistry) Option {
	return func(r *Runner) {
		r.refRegistry = reg
	}
}

// NewRunner creates a new Runner with CoreData.
func NewRunner(cd *common.CoreData, opts ...Option) *Runner {
	if cd != nil && cd.ForumReplyNotifier() == nil && cd.Queries() != nil {
		var notifCfg config.RuntimeConfig
		if cd.Config != nil {
			notifCfg = *cd.Config
		}
		notifCfg.NotificationsEnabled = true
		notifCfg.EmailEnabled = false
		if notifCfg.EmailFrom == "" {
			notifCfg.EmailFrom = "noreply@example.test"
		}
		cd.SetForumReplyNotifier(notif.New(
			notif.WithSilence(true),
			notif.WithQueries(cd.Queries()),
			notif.WithConfig(&notifCfg),
		))
	}
	r := &Runner{
		coreData:    cd,
		opRegistry:  DefaultRegistry(),
		refRegistry: NewRefRegistry(),
		supportedOps: map[string]bool{
			"user.create":          true,
			"user.enable":          true,
			"user.role.assign":     true,
			"user.grant":           true,
			"private-forum.create": true,
			"forum.thread.create":  true,
			"forum.reply":          true,
			"forum.thread.read":    true,
			"notification.dismiss": true,
			"forum.subscribe":      true,
			"forum.unsubscribe":    true,
			"private-forum.edit":   true,
			"forum.reply.edit":     true,
			"forum.label.add":      true,
			"forum.label.remove":   true,
			"news.post.create":     true,
			"news.reply":           true,
		},
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// NewRunnerWithQuerier creates a new Runner using a db.Querier.
func NewRunnerWithQuerier(ctx context.Context, q db.Querier, opts ...Option) *Runner {
	cd := common.NewCoreData(ctx, q, &config.RuntimeConfig{
		NotificationsEnabled: true,
		EmailFrom:            "noreply@example.test",
	})
	return NewRunner(cd, opts...)
}

// Registry returns the runner's RefRegistry.
func (r *Runner) Registry() *RefRegistry {
	return r.refRegistry
}

// Preflight checks if the scenario is valid and if ALL events are supported by this runner
// before any database modifications occur.
func (r *Runner) Preflight(s *Scenario) error {
	if err := ValidateWithRegistry(s, r.opRegistry); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	for _, evt := range s.Events {
		if data, ok := evt.OpData.(*ForumThreadCreateData); ok {
			if err := preflightImageAssets(eventAssetFS(s, evt), data.Assets); err != nil {
				return fmt.Errorf("preflight %s: %w", evt.File, err)
			}
		}
		if !r.supportedOps[evt.Op] {
			return ErrUnsupportedOperation{Op: evt.Op, EventFile: evt.File}
		}
		if data, ok := evt.OpData.(*UserRoleAssignData); ok {
			if _, err := r.coreData.RoleByName(data.Role); err != nil {
				return fmt.Errorf("preflight %s: role %q is not available: %w", evt.File, data.Role, err)
			}
		}
	}
	return nil
}

// Apply validates, preflights, and executes all events in a scenario in order.
func (r *Runner) Apply(ctx context.Context, s *Scenario) (*ApplyResult, error) {
	if err := r.Preflight(s); err != nil {
		return nil, err
	}

	applied := 0
	for _, evt := range s.Events {
		if err := r.applyEvent(ctx, eventAssetFS(s, evt), evt); err != nil {
			return nil, fmt.Errorf("apply event %s (%s): %w", evt.File, evt.Op, err)
		}
		applied++
	}

	return &ApplyResult{
		ScenarioName:  s.Meta.Name,
		EventsApplied: applied,
		Registry:      r.refRegistry,
	}, nil
}

func eventAssetFS(s *Scenario, evt *Event) fs.FS {
	if evt != nil && evt.FS != nil {
		return evt.FS
	}
	if s != nil {
		return s.FS
	}
	return nil
}

func (r *Runner) applyEvent(ctx context.Context, assets fs.FS, evt *Event) error {
	switch evt.Op {
	case "user.create":
		data, ok := evt.OpData.(*UserCreateData)
		if !ok {
			return fmt.Errorf("invalid operation data for user.create")
		}
		return r.applyUserCreate(ctx, data)

	case "user.enable":
		data, ok := evt.OpData.(*UserEnableData)
		if !ok {
			return fmt.Errorf("invalid operation data for user.enable")
		}
		return r.applyUserEnable(ctx, data)

	case "user.role.assign":
		data, ok := evt.OpData.(*UserRoleAssignData)
		if !ok {
			return fmt.Errorf("invalid operation data for user.role.assign")
		}
		return r.applyUserRoleAssign(ctx, data)

	case "user.grant":
		data, ok := evt.OpData.(*UserGrantData)
		if !ok {
			return fmt.Errorf("invalid operation data for user.grant")
		}
		return r.applyUserGrant(ctx, data)

	case "private-forum.create":
		data, ok := evt.OpData.(*PrivateForumCreateData)
		if !ok {
			return fmt.Errorf("invalid operation data for private-forum.create")
		}
		return r.applyPrivateForumCreate(ctx, data)

	case "forum.thread.create":
		data, ok := evt.OpData.(*ForumThreadCreateData)
		if !ok {
			return fmt.Errorf("invalid operation data for forum.thread.create")
		}
		return r.applyForumThreadCreate(ctx, assets, data)

	case "forum.reply":
		data, ok := evt.OpData.(*ForumReplyData)
		if !ok {
			return fmt.Errorf("invalid operation data for forum.reply")
		}
		return r.applyForumReply(ctx, data)
	case "news.post.create":
		data, ok := evt.OpData.(*NewsPostCreateData)
		if !ok {
			return fmt.Errorf("invalid operation data for news.post.create")
		}
		return r.applyNewsPostCreate(ctx, data)
	case "news.reply":
		data, ok := evt.OpData.(*NewsReplyData)
		if !ok {
			return fmt.Errorf("invalid operation data for news.reply")
		}
		return r.applyNewsReply(ctx, data)

	case "forum.thread.read":
		data, ok := evt.OpData.(*ForumThreadReadData)
		if !ok {
			return fmt.Errorf("invalid operation data for forum.thread.read")
		}
		return r.applyForumThreadRead(ctx, data)

	case "notification.dismiss":
		data := evt.OpData.(*NotificationDismissData)
		return r.applyNotificationDismiss(ctx, data)

	case "forum.subscribe":
		data, ok := evt.OpData.(*ForumSubscribeData)
		if !ok {
			return fmt.Errorf("invalid operation data for forum.subscribe")
		}
		return r.applyForumSubscribe(ctx, data)

	case "forum.unsubscribe":
		data, ok := evt.OpData.(*ForumUnsubscribeData)
		if !ok {
			return fmt.Errorf("invalid operation data for forum.unsubscribe")
		}
		return r.applyForumUnsubscribe(ctx, data)
	case "private-forum.edit":
		data, _ := evt.OpData.(*PrivateForumEditData)
		return r.applyPrivateForumEdit(ctx, evt, data)
	case "forum.reply.edit":
		data, _ := evt.OpData.(*ForumReplyEditData)
		return r.applyForumReplyEdit(ctx, evt, data)
	case "forum.label.add", "forum.label.remove":
		data, _ := evt.OpData.(*forumLabelDataWithOp)
		return r.applyForumLabel(ctx, evt, data)
	default:
		return ErrUnsupportedOperation{Op: evt.Op, EventFile: evt.File}
	}
}

func (r *Runner) applyNewsPostCreate(ctx context.Context, data *NewsPostCreateData) error {
	actorID, ok := r.refRegistry.ResolveUser(data.Actor)
	if !ok {
		return fmt.Errorf("cannot resolve news author %q", data.Actor)
	}
	id, err := r.coreData.ForUser(actorID).CreateNewsPostAt(data.LanguageID, actorID, data.Body, data.At)
	if err != nil {
		return fmt.Errorf("create news post: %w", err)
	}
	if err := r.refRegistry.Bind(RefTypeNews, data.Ref, int32(id)); err != nil {
		return fmt.Errorf("bind news ref %q: %w", data.Ref, err)
	}
	return nil
}

func (r *Runner) applyNewsReply(ctx context.Context, data *NewsReplyData) error {
	actorID, ok := r.refRegistry.ResolveUser(data.Actor)
	if !ok {
		return fmt.Errorf("cannot resolve news reply author %q", data.Actor)
	}
	value, ok := r.refRegistry.Resolve(RefTypeNews, data.News)
	if !ok {
		return fmt.Errorf("cannot resolve news post %q", data.News)
	}
	postID, ok := value.(int32)
	if !ok {
		return fmt.Errorf("news ref %q has invalid ID", data.News)
	}
	actorCD := r.coreData.ForUser(actorID)
	id, threadInfo, err := actorCD.CreateNewsReplyAt(actorID, postID, data.LanguageID, data.Body, data.At)
	if err != nil {
		return fmt.Errorf("create news reply: %w", err)
	}
	username := ""
	if user := actorCD.UserByID(actorID); user != nil {
		username = user.Username.String
	}
	newsPath := fmt.Sprintf("/news/news/%d", postID)
	if err := actorCD.HandleThreadUpdated(ctx, common.ThreadUpdatedEvent{
		ThreadID:             threadInfo.ThreadID,
		TopicID:              threadInfo.TopicID,
		CommentID:            int32(id),
		LabelItem:            "news",
		LabelItemID:          postID,
		CommentText:          data.Body,
		CommentURL:           actorCD.AbsoluteURL(newsPath),
		PostURL:              actorCD.AbsoluteURL(newsPath),
		Username:             username,
		ClearUnreadForOthers: true,
		MarkThreadRead:       true,
		IncludePostCount:     true,
		IncludeSearch:        true,
	}); err != nil {
		return fmt.Errorf("apply news reply side effects: %w", err)
	}
	if data.Ref != "" {
		if err := r.refRegistry.Bind(RefTypePost, data.Ref, int32(id)); err != nil {
			return fmt.Errorf("bind reply ref %q: %w", data.Ref, err)
		}
	}
	return nil
}

func (r *Runner) applyUserCreate(ctx context.Context, data *UserCreateData) error {
	hash, alg, err := auth.HashPassword(data.Password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	uid, err := r.coreData.CreateUserWithEmail(data.Username, data.Email, hash, alg)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") || strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return fmt.Errorf("user %q already exists: %w", data.Username, err)
		}
		return fmt.Errorf("create user: %w", err)
	}

	if data.Ref != "" {
		if err := r.refRegistry.Bind(RefTypeUser, data.Ref, uid); err != nil {
			return fmt.Errorf("bind user ref %q: %w", data.Ref, err)
		}
	}

	return nil
}

func (r *Runner) applyUserEnable(ctx context.Context, data *UserEnableData) error {
	uid, ok := r.refRegistry.ResolveUser(data.User)
	if !ok {
		return fmt.Errorf("cannot resolve user %q", data.User)
	}

	if err := r.coreData.ApproveUser(uid); err != nil {
		return fmt.Errorf("approve user: %w", err)
	}

	return nil
}

func (r *Runner) applyUserRoleAssign(ctx context.Context, data *UserRoleAssignData) error {
	uid, ok := r.refRegistry.ResolveUser(data.User)
	if !ok {
		return fmt.Errorf("cannot resolve user %q", data.User)
	}
	if err := r.coreData.AssignExistingRole(uid, data.Role); err != nil {
		return fmt.Errorf("assign role %q to user %q: %w", data.Role, data.User, err)
	}
	return nil
}

func (r *Runner) applyPrivateForumCreate(ctx context.Context, data *PrivateForumCreateData) error {
	actorUID, ok := r.refRegistry.ResolveUser(data.Actor)
	if !ok {
		return fmt.Errorf("cannot resolve actor %q", data.Actor)
	}

	participants := make([]common.PrivateTopicParticipant, 0, len(data.Participants))
	for _, p := range data.Participants {
		uid, ok := r.refRegistry.ResolveUser(p)
		if !ok {
			return fmt.Errorf("cannot resolve participant %q", p)
		}
		participants = append(participants, common.PrivateTopicParticipant{
			ID:       uid,
			Username: p,
		})
	}

	topicID, err := r.coreData.CreatePrivateTopic(common.CreatePrivateTopicParams{
		CreatorID:    actorUID,
		Participants: participants,
		Title:        data.Title,
		Description:  data.Description,
	})
	if err != nil {
		return fmt.Errorf("create private topic: %w", err)
	}

	if data.Ref != "" {
		if err := r.refRegistry.Bind(RefTypeForum, data.Ref, topicID); err != nil {
			return fmt.Errorf("bind forum ref %q: %w", data.Ref, err)
		}
	}

	return nil
}

func (r *Runner) resolveInt32Ref(typ RefType, symbol string) (int32, bool) {
	value, ok := r.refRegistry.Resolve(typ, symbol)
	if !ok {
		return 0, false
	}
	switch id := value.(type) {
	case int32:
		return id, true
	case int:
		return int32(id), true
	case int64:
		return int32(id), true
	default:
		return 0, false
	}
}

func (r *Runner) applyForumThreadCreate(ctx context.Context, assets fs.FS, data *ForumThreadCreateData) error {
	actorID, ok := r.refRegistry.ResolveUser(data.Actor)
	if !ok {
		return fmt.Errorf("cannot resolve actor %q", data.Actor)
	}
	topicID, ok := r.resolveInt32Ref(RefTypeForum, data.Topic)
	if !ok {
		return fmt.Errorf("cannot resolve topic %q", data.Topic)
	}
	actorCD := r.coreData.ForUser(actorID)
	text, err := withScenarioImageAssets(assets, actorCD, actorID, data.Body, data.Assets)
	if err != nil {
		return fmt.Errorf("store scenario image assets: %w", err)
	}
	result, err := actorCD.CreateForumThread(ctx, common.CreateForumThreadParams{
		ActorID: actorID, TopicID: topicID, Text: text, At: data.At,
		SynchronousSideEffects: true,
	})
	if err != nil {
		return fmt.Errorf("create forum thread: %w", err)
	}
	if data.Ref != "" {
		if err := r.refRegistry.Bind(RefTypeThread, data.Ref, result.ThreadID); err != nil {
			return fmt.Errorf("bind thread ref %q: %w", data.Ref, err)
		}
	}
	if result.SideEffectError != nil {
		return fmt.Errorf("thread %d committed with a projection failure: %w", result.ThreadID, result.SideEffectError)
	}
	return nil
}

func preflightImageAssets(assets fs.FS, assetPaths []string) error {
	for _, assetPath := range assetPaths {
		cleanPath, err := ValidateAsset(assets, assetPath)
		if err != nil {
			return err
		}
		if assets == nil {
			return fmt.Errorf("asset filesystem is unavailable for %q", cleanPath)
		}
		data, err := fs.ReadFile(assets, cleanPath)
		if err != nil {
			return fmt.Errorf("read asset %q: %w", cleanPath, err)
		}
		if _, err := common.PrepareImageUpload(data, path.Base(cleanPath)); err != nil {
			return fmt.Errorf("validate image asset %q: %w", cleanPath, err)
		}
	}
	return nil
}

func withScenarioImageAssets(assets fs.FS, actorCD *common.CoreData, actorID int32, body string, assetPaths []string) (string, error) {
	if len(assetPaths) == 0 {
		return body, nil
	}
	imageRefs := make([]string, 0, len(assetPaths))
	for _, assetPath := range assetPaths {
		cleanPath, err := ValidateAsset(assets, assetPath)
		if err != nil {
			return "", err
		}
		if assets == nil {
			return "", fmt.Errorf("asset filesystem is unavailable for %q", cleanPath)
		}
		data, err := fs.ReadFile(assets, cleanPath)
		if err != nil {
			return "", fmt.Errorf("read asset %q: %w", cleanPath, err)
		}
		filename, err := actorCD.StoreUploadedImage(data, path.Base(cleanPath), actorID)
		if err != nil {
			return "", fmt.Errorf("upload asset %q: %w", cleanPath, err)
		}
		imageRefs = append(imageRefs, "[img=image:"+filename+"]")
	}
	if body == "" {
		return strings.Join(imageRefs, "\n"), nil
	}
	return body + "\n\n" + strings.Join(imageRefs, "\n"), nil
}

func (r *Runner) applyForumReply(ctx context.Context, data *ForumReplyData) error {
	actorID, ok := r.refRegistry.ResolveUser(data.Actor)
	if !ok {
		return fmt.Errorf("cannot resolve actor %q", data.Actor)
	}
	threadID, ok := r.resolveInt32Ref(RefTypeThread, data.Thread)
	if !ok {
		return fmt.Errorf("cannot resolve thread %q", data.Thread)
	}
	lastDisplayedCommentID := int32(0)
	if data.LastDisplayedComment != "" {
		lastDisplayedCommentID, ok = r.resolveInt32Ref(RefTypePost, data.LastDisplayedComment)
		if !ok {
			return fmt.Errorf("cannot resolve last displayed comment %q", data.LastDisplayedComment)
		}
	}
	actorCD := r.coreData.ForUser(actorID)
	result, err := actorCD.ReplyForumThread(ctx, common.ReplyForumThreadParams{
		ActorID:                actorID,
		ThreadID:               threadID,
		LastDisplayedCommentID: lastDisplayedCommentID,
		LastDisplayedActivity:  data.LastDisplayedActivity,
		Text:                   data.Body,
		At:                     data.At,
		SynchronousSideEffects: true,
	})
	if err != nil {
		return fmt.Errorf("reply to forum thread: %w", err)
	}
	if data.Ref != "" {
		if err := r.refRegistry.Bind(RefTypePost, data.Ref, result.CommentID); err != nil {
			return fmt.Errorf("bind post ref %q: %w", data.Ref, err)
		}
		if err := r.refRegistry.Bind(refTypeReplyActivity, data.Ref, result.ActivityID); err != nil {
			return fmt.Errorf("bind reply activity ref %q: %w", data.Ref, err)
		}
	}
	if result.SideEffectError != nil {
		return fmt.Errorf("reply %s committed with a projection failure: %w", result.ActivityID, result.SideEffectError)
	}
	return nil
}

func (r *Runner) applyUserGrant(ctx context.Context, data *UserGrantData) error {
	uid, ok := r.refRegistry.ResolveUser(data.User)
	if !ok {
		return fmt.Errorf("cannot resolve user %q", data.User)
	}

	if data.ItemRef != "" {
		if data.Section == "privateforum_thread" && data.Item == "thread" {
			threadIDRaw, ok := r.refRegistry.Resolve(RefTypeThread, data.ItemRef)
			if !ok {
				return fmt.Errorf("user.grant: unknown thread reference %q", data.ItemRef)
			}
			threadID, ok := threadIDRaw.(int32)
			if !ok {
				return fmt.Errorf("user.grant: thread reference %q is not an int32", data.ItemRef)
			}
			if threadID == 0 {
				return fmt.Errorf("user.grant: item-scoped grant can never create item_id=0 for %q", data.ItemRef)
			}
			return r.coreData.GrantUserItem(uid, data.Section, data.Item, threadID, data.Action)
		} else {
			return fmt.Errorf("user.grant: ItemRef is not supported for section %q item %q", data.Section, data.Item)
		}
	}

	if err := r.coreData.GrantUser(uid, data.Section, data.Item, data.Action); err != nil {
		return fmt.Errorf("grant user %s (%d) (%s/%s/%s): %w", data.User, uid, data.Section, data.Item, data.Action, err)
	}
	return nil
}

func (r *Runner) applyForumThreadRead(ctx context.Context, data *ForumThreadReadData) error {
	actorID, ok := r.refRegistry.ResolveUser(data.Actor)
	if !ok {
		return fmt.Errorf("cannot resolve actor %q", data.Actor)
	}
	threadID, ok := r.resolveInt32Ref(RefTypeThread, data.Thread)
	if !ok {
		return fmt.Errorf("cannot resolve thread %q", data.Thread)
	}
	commentID, ok := r.resolveInt32Ref(RefTypePost, data.Comment)
	if !ok {
		return fmt.Errorf("cannot resolve comment %q", data.Comment)
	}

	actorCD := r.coreData.ForUser(actorID)

	err := actorCD.ReadForumThread(ctx, common.ReadForumThreadParams{
		ActorID:        actorID,
		ThreadID:       threadID,
		LastCommentID:  commentID,
		LastActivityID: data.Activity,
	})
	if err != nil {
		return fmt.Errorf("read forum thread: %w", err)
	}

	return nil
}

func (r *Runner) applyForumSubscribe(ctx context.Context, data *ForumSubscribeData) error {
	actorID, ok := r.refRegistry.ResolveUser(data.Actor)
	if !ok {
		return fmt.Errorf("cannot resolve actor %q", data.Actor)
	}

	actorCD := r.coreData.ForUser(actorID)

	var topicID int32
	if data.Topic != "" {
		tid, ok := r.resolveInt32Ref(RefTypeForum, data.Topic)
		if !ok {
			return fmt.Errorf("cannot resolve topic %q", data.Topic)
		}
		topicID = tid
	}

	err := actorCD.SubscribeForum(ctx, common.SubscribeForumParams{
		ActorID: actorID,
		TopicID: topicID,
	})
	if err != nil {
		return fmt.Errorf("subscribe forum: %w", err)
	}

	return nil
}

func (r *Runner) applyForumUnsubscribe(ctx context.Context, data *ForumUnsubscribeData) error {
	actorID, ok := r.refRegistry.ResolveUser(data.Actor)
	if !ok {
		return fmt.Errorf("cannot resolve actor %q", data.Actor)
	}

	actorCD := r.coreData.ForUser(actorID)

	var topicID int32
	if data.Topic != "" {
		tid, ok := r.resolveInt32Ref(RefTypeForum, data.Topic)
		if !ok {
			return fmt.Errorf("cannot resolve topic %q", data.Topic)
		}
		topicID = tid
	}

	err := actorCD.UnsubscribeForum(ctx, common.SubscribeForumParams{
		ActorID: actorID,
		TopicID: topicID,
	})
	if err != nil {
		return fmt.Errorf("unsubscribe forum: %w", err)
	}

	return nil
}

func (r *Runner) applyPrivateForumEdit(ctx context.Context, e *Event, data *PrivateForumEditData) error {
	actorID, ok := r.refRegistry.ResolveUser(data.Actor)
	if !ok {
		return fmt.Errorf("actor reference %q not found", data.Actor)
	}

	topicIDRaw, ok := r.refRegistry.Resolve(RefTypeForum, data.ItemRef)
	if !ok {
		return fmt.Errorf("forum topic reference %q not found", data.ItemRef)
	}
	topicID := topicIDRaw.(int32)

	cd := r.coreData.ForUser(actorID)
	err := cd.EditPrivateTopic(ctx, common.EditPrivateTopicParams{
		ActorID:     actorID,
		TopicID:     topicID,
		Title:       data.Title,
		Description: data.Description,
	})
	if err != nil {
		return fmt.Errorf("edit private topic: %w", err)
	}

	return nil
}

func (r *Runner) applyForumReplyEdit(ctx context.Context, e *Event, data *ForumReplyEditData) error {
	actorID, ok := r.refRegistry.ResolveUser(data.Actor)
	if !ok {
		return fmt.Errorf("actor reference %q not found", data.Actor)
	}

	postIDRaw, ok := r.refRegistry.Resolve(RefTypePost, data.ItemRef)
	if !ok {
		return fmt.Errorf("post reference %q not found", data.ItemRef)
	}
	postID := postIDRaw.(int32)

	cd := r.coreData.ForUser(actorID)
	err := cd.EditForumCommentAction(ctx, common.EditForumCommentParams{
		ActorID:                actorID,
		CommentID:              postID,
		LanguageID:             0,
		Text:                   data.Text,
		SynchronousSideEffects: true,
	})
	if err != nil {
		return fmt.Errorf("edit forum reply: %w", err)
	}

	return nil
}

func (r *Runner) applyForumLabel(ctx context.Context, e *Event, data *forumLabelDataWithOp) error {
	actorID, ok := r.refRegistry.ResolveUser(data.Actor)
	if !ok {
		return fmt.Errorf("actor reference %q not found", data.Actor)
	}

	cd := r.coreData.ForUser(actorID)
	var err error

	itemType := data.ItemType
	if itemType == "" {
		itemType = "thread"
	}

	switch itemType {
	case "topic":
		topicIDRaw, ok := r.refRegistry.Resolve(RefTypeForum, data.ItemRef)
		if !ok {
			return fmt.Errorf("topic reference %q not found", data.ItemRef)
		}
		topicID := topicIDRaw.(int32)

		if data.Op() == "forum.label.add" {
			if data.Private {
				err = cd.AddTopicPrivateLabelAction(ctx, common.TopicLabelParams{ActorID: actorID, TopicID: topicID, Label: data.Label})
			} else {
				err = cd.AddTopicPublicLabelAction(ctx, common.TopicLabelParams{ActorID: actorID, TopicID: topicID, Label: data.Label})
			}
		} else if data.Op() == "forum.label.remove" {
			if data.Private {
				err = cd.RemoveTopicPrivateLabelAction(ctx, common.TopicLabelParams{ActorID: actorID, TopicID: topicID, Label: data.Label})
			} else {
				err = cd.RemoveTopicPublicLabelAction(ctx, common.TopicLabelParams{ActorID: actorID, TopicID: topicID, Label: data.Label})
			}
		} else {
			return fmt.Errorf("unknown label op: %s", data.Op())
		}

	case "thread":
		threadIDRaw, ok := r.refRegistry.Resolve(RefTypeThread, data.ItemRef)
		if !ok {
			return fmt.Errorf("thread reference %q not found", data.ItemRef)
		}
		threadID := threadIDRaw.(int32)

		if data.Op() == "forum.label.add" {
			if data.Private {
				err = cd.AddThreadPrivateLabelAction(ctx, common.ThreadLabelParams{ActorID: actorID, ThreadID: threadID, Label: data.Label})
			} else {
				err = cd.AddThreadPublicLabelAction(ctx, common.ThreadLabelParams{ActorID: actorID, ThreadID: threadID, Label: data.Label})
			}
		} else if data.Op() == "forum.label.remove" {
			if data.Private {
				err = cd.RemoveThreadPrivateLabelAction(ctx, common.ThreadLabelParams{ActorID: actorID, ThreadID: threadID, Label: data.Label})
			} else {
				err = cd.RemoveThreadPublicLabelAction(ctx, common.ThreadLabelParams{ActorID: actorID, ThreadID: threadID, Label: data.Label})
			}
		} else {
			return fmt.Errorf("unknown label op: %s", data.Op())
		}

	default:
		return fmt.Errorf("unsupported ItemType: %s", itemType)
	}

	if err != nil {
		return fmt.Errorf("%s: %w", data.Op(), err)
	}

	return nil
}
