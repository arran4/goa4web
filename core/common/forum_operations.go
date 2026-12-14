package common

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/arran4/goa4web/a4code"
	"github.com/arran4/goa4web/core/consts"
	"github.com/arran4/goa4web/internal/db"
	"github.com/arran4/goa4web/internal/eventbus"
)

// ForumOperationForbiddenError reports that an actor lacks permission for a forum operation.
type ForumOperationForbiddenError struct {
	Action string
}

func (e ForumOperationForbiddenError) Error() string {
	if e.Action == "" {
		return "forum operation forbidden"
	}
	return fmt.Sprintf("forum %s forbidden", e.Action)
}

// ForumResourceNotFoundError reports that a requested forum resource is not visible to the actor.
type ForumResourceNotFoundError struct {
	Resource string
}

func (e ForumResourceNotFoundError) Error() string {
	if e.Resource == "" {
		return "forum resource not found"
	}
	return fmt.Sprintf("forum %s not found", e.Resource)
}

// ForumHandlerMismatchError reports that public/private route semantics do not match a topic.
type ForumHandlerMismatchError struct {
	ExpectedPrivate bool
}

func (e ForumHandlerMismatchError) Error() string {
	if e.ExpectedPrivate {
		return "topic is not a private forum topic"
	}
	return "private forum topic cannot be used through the public forum"
}

// ForumInvalidActivityError reports that a submitted thread activity position or comment reference is invalid.
type ForumInvalidActivityError struct {
	Reason string
	Err    error
}

// Error returns the diagnostic message for the invalid activity error.
func (e ForumInvalidActivityError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Reason, e.Err)
	}
	return e.Reason
}

// UserErrorMessage returns a safe user-facing message for invalid thread activity submissions.
func (e ForumInvalidActivityError) UserErrorMessage() string {
	return "Invalid thread activity position."
}

// Unwrap returns the underlying parsing or validation error, if any.
func (e ForumInvalidActivityError) Unwrap() error {
	return e.Err
}

// CreateForumThreadParams describes a normal forum or private-forum thread creation.
type CreateForumThreadParams struct {
	ActorID                int32
	TopicID                int32
	LanguageID             int32
	Text                   string
	At                     time.Time
	Private                bool
	EnforceHandler         bool
	SynchronousSideEffects bool
	BasePath               string
	PublicLabels           []string
	PrivateLabels          []string
	ReplyToCommentID       int32
	ReplyToThreadID        int32
}

// CreateForumThreadResult identifies the thread and opening comment created by CreateForumThread.
type CreateForumThreadResult struct {
	ThreadID  int32
	CommentID int32
	URL       string
	// SideEffectError describes a projection failure after the thread was committed.
	SideEffectError error
}

// ForumReplyIntentEventKey stores the canonical forum reply notification intent in TaskEvent.Data.
const ForumReplyIntentEventKey = "forum_reply_intent"

// ReplyForumThreadParams describes a normal reply to a forum or private-forum thread.
type ReplyForumThreadParams struct {
	ActorID                int32
	TopicID                int32
	ThreadID               int32
	LastDisplayedCommentID int32
	LastDisplayedActivity  string
	LanguageID             int32
	Text                   string
	At                     time.Time
	Private                bool
	EnforceHandler         bool
	SynchronousSideEffects bool
	BasePath               string
}

// ForumReplyCommand is the canonical application command for replying to a forum thread.
type ForumReplyCommand = ReplyForumThreadParams

// ForumReplyNotificationIntent captures the canonical domain facts of a committed
// forum reply so notification policy can evaluate recipients and render payloads
// without depending on HTTP requests, transport paths, or handler Task types.
type ForumReplyNotificationIntent struct {
	// Queued records that the notification intent committed with the reply.
	Queued              bool
	ActorID             int32
	Username            string
	TopicID             int32
	TopicTitle          string
	ThreadID            int32
	CommentID           int32
	AppendID            int64
	CommentAnchor       string
	Appended            bool
	ActivityID          string
	ActivityPosition    int64
	Private             bool
	CanonicalPath       string
	CommentURL          string
	AbsoluteCommentURL  string
	CommentText         string
	SubmittedText       string
	ThreadOpenerPreview string
	SubjectPrefix       string
}

// ForumReplyNotifier evaluates and dispatches canonical notifications for a committed forum reply.
type ForumReplyNotifier interface {
	NotifyForumReply(ctx context.Context, intent ForumReplyNotificationIntent) error
}

// ReplyForumThreadResult identifies the comment created or appended by ReplyForumThread.
type ReplyForumThreadResult struct {
	ThreadID             int32
	TopicID              int32
	CommentID            int32
	AppendID             int64
	URL                  string
	Appended             bool
	ActivityID           string
	CanonicalPath        string
	CommentURL           string
	Private              bool
	Intent               ForumReplyNotificationIntent
	AcknowledgementError error
	// SideEffectError describes a worker or notifier failure after the reply was committed.
	SideEffectError error
}

// ForumReplyResult is the canonical application result of replying to a forum thread.
type ForumReplyResult = ReplyForumThreadResult

// ForumReplyService executes forum reply commands and dispatches canonical side effects
// without requiring an *http.Request or handler Task.
type ForumReplyService struct {
	cd       *CoreData
	notifier ForumReplyNotifier
}

// NewForumReplyService constructs a ForumReplyService backed by cd and an optional notifier.
func NewForumReplyService(cd *CoreData, notifier ForumReplyNotifier) *ForumReplyService {
	return &ForumReplyService{cd: cd, notifier: notifier}
}

// Reply executes the forum reply command and returns the canonical result.
func (s *ForumReplyService) Reply(ctx context.Context, cmd ForumReplyCommand) (*ForumReplyResult, error) {
	if s == nil || s.cd == nil {
		return nil, fmt.Errorf("reply to forum thread: service not initialized")
	}
	cd := s.cd
	if s.notifier != nil && cd.forumReplyNotifier == nil {
		cd = cd.ForUser(cd.UserID)
		cd.forumReplyNotifier = s.notifier
	}
	res, err := cd.ReplyForumThread(ctx, cmd)
	if err != nil {
		return nil, err
	}
	if !cmd.SynchronousSideEffects && !res.Intent.Queued && cd.forumReplyNotifier != nil {
		if err := cd.forumReplyNotifier.NotifyForumReply(ctx, res.Intent); err != nil {
			res.SideEffectError = errors.Join(res.SideEffectError, fmt.Errorf("notify forum reply: %w", err))
		}
	}
	return res, nil
}

type forumCommentAppendResult struct {
	appended      bool
	canonicalText string
	textAvailable bool
	appendID      int64
}

// CanCreateForumThread reports whether actorID may post a thread in topicID.
func CanCreateForumThread(ctx context.Context, q db.Querier, section consts.PermissionSection, topicID, actorID int32) (bool, error) {
	_, err := q.SystemCheckGrant(ctx, db.SystemCheckGrantParams{
		ViewerID:               actorID,
		Section:                section.String(),
		Item:                   sql.NullString{String: consts.PermissionItemTopic.String(), Valid: true},
		Action:                 consts.PermissionActionPost.String(),
		ItemID:                 sql.NullInt32{Int32: topicID, Valid: true},
		IsSpecificPrivateForum: (section == consts.PermissionSectionPrivateForum || section == consts.PermissionSectionPrivateForumThread) && topicID != 0,
		UserID:                 sql.NullInt32{Int32: actorID, Valid: actorID != 0},
	})
	if err == nil {
		return true, nil
	}
	if err == sql.ErrNoRows {
		return false, nil
	}
	return false, err
}

// CanReplyForumThread reports whether actorID may reply to a visible, unlocked thread.
func CanReplyForumThread(ctx context.Context, q db.Querier, section consts.PermissionSection, itemType consts.PermissionItem, itemID, threadID, actorID int32) (bool, error) {
	thread, err := q.GetThreadBySectionThreadIDForReplier(ctx, db.GetThreadBySectionThreadIDForReplierParams{
		ReplierID:      actorID,
		ThreadID:       threadID,
		Section:        section.String(),
		ItemType:       sql.NullString{String: itemType.String(), Valid: true},
		ItemID:         sql.NullInt32{Int32: itemID, Valid: itemID != 0},
		ReplierMatchID: sql.NullInt32{Int32: actorID, Valid: actorID != 0},
	})
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return thread != nil && (!thread.Locked.Valid || !thread.Locked.Bool), nil
}

// CanonicalForumBasePath normalizes a forum base path to the canonical domain prefix ("/private" or "/forum").
func CanonicalForumBasePath(private bool, basePath string) string {
	trimmed := strings.TrimSpace(basePath)
	if idx := strings.Index(trimmed, "/topic/"); idx > 0 {
		trimmed = trimmed[:idx]
	}
	trimmed = strings.TrimRight(trimmed, "/")
	if private || trimmed == "/private" || strings.HasPrefix(trimmed, "/private/") {
		return "/private"
	}
	if trimmed == "" || trimmed == "/api" {
		return "/forum"
	}
	return trimmed
}

func forumBasePath(private bool, basePath string) string {
	return CanonicalForumBasePath(private, basePath)
}

func buildForumReplyActivityID(commentID int32, appended bool, appendID int64) string {
	if !appended {
		return fmt.Sprintf("comment:%d", commentID)
	}
	if appendID > 0 {
		return fmt.Sprintf("comment:%d:append:%d", commentID, appendID)
	}
	return fmt.Sprintf("comment:%d:append", commentID)
}

func (cd *CoreData) forumAppendWindow(isPrivate bool) int {
	if cd == nil || cd.Config == nil {
		return 0
	}
	if isPrivate {
		return cd.Config.PrivateForumPostAppendWindow
	}
	return cd.Config.ForumPostAppendWindow
}

func forumAppendGrantTarget(isPrivate bool, topicID, threadID int32) (consts.PermissionSection, consts.PermissionItem, int32) {
	if isPrivate {
		return consts.PermissionSectionPrivateForumThread, consts.PermissionItemThread, threadID
	}
	return consts.PermissionSectionForum, consts.PermissionItemTopic, topicID
}

// AppendCommentInSectionWithActivity conditionally appends text to a comment and allocates its append activity record atomically.
func (cd *CoreData) AppendCommentInSectionWithActivity(ctx context.Context, arg db.AppendCommentInSectionForCommenterParams) (int64, int64, error) {
	if cd == nil || cd.queries == nil {
		return 0, 0, fmt.Errorf("append comment with activity: no queries")
	}
	appender, ok := cd.queries.(db.CommentAppender)
	if !ok {
		return 0, 0, fmt.Errorf("append comment with activity: querier does not implement CommentAppender")
	}
	return appender.AppendCommentInSectionWithActivity(ctx, arg)
}

func (cd *CoreData) attemptAppendForumComment(ctx context.Context, actorID, threadID, topicID, commentID int32, text string, writtenAt time.Time, isPrivate bool) (forumCommentAppendResult, error) {
	appendWindowMins := cd.forumAppendWindow(isPrivate)
	if appendWindowMins <= 0 {
		return forumCommentAppendResult{}, nil
	}

	text, queuedFetches := cd.sanitizeCodeImagesAndQueue(text)
	paths, err := cd.imagePathsFromText(text)
	if err != nil {
		return forumCommentAppendResult{}, fmt.Errorf("parse images: %w", imageValidationUserError(err))
	}
	if err := cd.validateImagePathsForThread(actorID, threadID, paths); err != nil {
		return forumCommentAppendResult{}, fmt.Errorf("validate images: %w", err)
	}

	section, itemType, itemID := forumAppendGrantTarget(isPrivate, topicID, threadID)
	rowsAffected, appendID, err := cd.appendForumReply(ctx, text, db.AppendCommentInSectionForCommenterParams{
		Text:             text,
		Written:          sql.NullTime{Time: writtenAt.UTC(), Valid: true},
		CommentID:        commentID,
		CommenterID:      actorID,
		ForumthreadID:    threadID,
		AppendWindowMins: int64(appendWindowMins),
		Section:          section.String(),
		ItemType:         sql.NullString{String: itemType.String(), Valid: true},
		ItemID:           sql.NullInt32{Int32: itemID, Valid: true},
		GrantUserID:      sql.NullInt32{Int32: actorID, Valid: actorID != 0},
	})
	if err != nil {
		return forumCommentAppendResult{}, fmt.Errorf("append forum reply: %w", err)
	}
	if rowsAffected == 0 {
		return forumCommentAppendResult{}, nil
	}

	for _, fetch := range queuedFetches {
		cd.StartRemoteImageCacheFetch(fetch.id, fetch.sourceURL)
	}
	if err := cd.recordThreadImages(threadID, paths); err != nil {
		log.Printf("record thread images after append: %v", err)
	}

	comment, err := cd.queries.GetCommentByIdForUser(ctx, db.GetCommentByIdForUserParams{
		ViewerID: actorID,
		ID:       commentID,
		UserID:   sql.NullInt32{Int32: actorID, Valid: actorID != 0},
	})
	if err != nil || comment == nil {
		if err != nil {
			log.Printf("reload appended forum comment %d: %v", commentID, err)
		}
		return forumCommentAppendResult{
			appended: true,
			appendID: appendID,
		}, nil
	}
	return forumCommentAppendResult{
		appended:      true,
		canonicalText: comment.Text.String,
		textAvailable: true,
		appendID:      appendID,
	}, nil
}

func (cd *CoreData) forumTopicForActor(ctx context.Context, topicID, actorID int32) (*db.GetForumTopicByIdForUserRow, error) {
	topic, err := cd.queries.GetForumTopicByIdForUser(ctx, db.GetForumTopicByIdForUserParams{
		ViewerID:      actorID,
		Idforumtopic:  topicID,
		ViewerMatchID: sql.NullInt32{Int32: actorID, Valid: actorID != 0},
	})
	if err == sql.ErrNoRows || topic == nil {
		return nil, ForumResourceNotFoundError{Resource: "topic"}
	}
	if err != nil {
		return nil, fmt.Errorf("get forum topic for actor: %w", err)
	}
	return topic, nil
}

func (cd *CoreData) cleanupUninitializedForumThread(ctx context.Context, threadID int32, cause error) error {
	grants, grantsErr := cd.queries.AdminListGrantsByThreadID(ctx, sql.NullInt32{Int32: threadID, Valid: true})
	if grantsErr == nil {
		for _, grant := range grants {
			if err := cd.queries.AdminDeleteGrant(ctx, grant.ID); err != nil {
				grantsErr = fmt.Errorf("delete grant %d: %w", grant.ID, err)
				break
			}
		}
	}
	if err := cd.queries.SystemDeleteUninitializedThread(ctx, threadID); err != nil {
		return fmt.Errorf("%w; cleanup uninitialized thread %d: %v", cause, threadID, err)
	}
	if grantsErr != nil {
		return fmt.Errorf("%w; cleanup grants for uninitialized thread %d: %v", cause, threadID, grantsErr)
	}
	return cause
}

// CreateForumThread creates a thread and opening comment through the same permission and side-effect boundary used by HTTP handlers and scenario imports.
func (cd *CoreData) CreateForumThread(ctx context.Context, params CreateForumThreadParams) (*CreateForumThreadResult, error) {
	if cd == nil || cd.queries == nil {
		return nil, fmt.Errorf("create forum thread: no queries")
	}
	topic, err := cd.forumTopicForActor(ctx, params.TopicID, params.ActorID)
	if err != nil {
		return nil, err
	}
	isPrivate := topic.Handler == "private"
	if params.EnforceHandler && params.Private != isPrivate {
		return nil, ForumHandlerMismatchError{ExpectedPrivate: params.Private}
	}
	section := consts.PermissionSectionForum
	if isPrivate {
		section = consts.PermissionSectionPrivateForum
	}
	allowed, err := CanCreateForumThread(ctx, cd.queries, section, params.TopicID, params.ActorID)
	if err != nil {
		return nil, fmt.Errorf("check forum thread create permission: %w", err)
	}
	if !allowed {
		return nil, ForumOperationForbiddenError{Action: "thread creation"}
	}

	var threadID64 int64
	if params.ReplyToThreadID != 0 {
		threadID64, err = cd.queries.SystemCreateReplyThread(ctx, db.SystemCreateReplyThreadParams{
			TopicID:          params.TopicID,
			ReplyToCommentID: sql.NullInt32{Int32: params.ReplyToCommentID, Valid: params.ReplyToCommentID != 0},
			ReplyToThreadID:  sql.NullInt32{Int32: params.ReplyToThreadID, Valid: true},
		})
	} else {
		threadID64, err = cd.queries.SystemCreateThread(ctx, params.TopicID)
	}
	if err != nil {
		return nil, fmt.Errorf("create forum thread row: %w", err)
	}
	threadID := int32(threadID64)

	if isPrivate {
		if params.ReplyToThreadID != 0 {
			err = cd.CopyPrivateThreadGrantsToThread(params.ReplyToThreadID, threadID)
		} else {
			err = cd.CopyPrivateTopicGrantsToThread(params.TopicID, threadID)
		}
		if err != nil {
			return nil, cd.cleanupUninitializedForumThread(ctx, threadID, fmt.Errorf("copy private grants to thread: %w", err))
		}
	}

	writtenAt := params.At
	if writtenAt.IsZero() {
		writtenAt = time.Now().UTC()
	}
	commentSection := consts.PermissionSectionForum
	if isPrivate {
		commentSection = consts.PermissionSectionPrivateForum
	}
	commentID64, err := cd.createCommentInSectionForCommenterAt(
		commentSection, consts.PermissionItemTopic, consts.PermissionActionPost,
		params.TopicID, threadID, params.ActorID, params.LanguageID, params.Text, writtenAt, cd.insertComment,
	)
	if err != nil {
		return nil, cd.cleanupUninitializedForumThread(ctx, threadID, fmt.Errorf("create forum opening comment: %w", err))
	}
	if commentID64 == 0 {
		return nil, cd.cleanupUninitializedForumThread(ctx, threadID, ForumOperationForbiddenError{Action: "opening comment creation"})
	}
	commentID := int32(commentID64)

	if err := cd.SetThreadPublicLabels(threadID, params.PublicLabels); err != nil {
		log.Printf("set public labels: %v", err)
	}
	if err := cd.SetThreadPrivateLabels(threadID, params.PrivateLabels); err != nil {
		log.Printf("set private labels: %v", err)
	}

	basePath := forumBasePath(isPrivate, params.BasePath)
	endURL := fmt.Sprintf("%s/topic/%d/thread/%d", basePath, params.TopicID, threadID)
	username := ""
	if user := cd.UserByID(params.ActorID); user != nil {
		username = user.Username.String
	}
	subjectPrefix := "Forum"
	if isPrivate {
		subjectPrefix = "Private Forum"
	}
	evt := cd.Event()
	if evt != nil {
		evt.Path = endURL
	}
	if err := cd.HandleThreadUpdated(ctx, ThreadUpdatedEvent{
		Event:                 evt,
		ThreadID:              threadID,
		TopicID:               params.TopicID,
		CommentID:             commentID,
		TopicTitle:            topic.Title.String,
		Author:                username,
		Username:              username,
		CommentText:           params.Text,
		PostURL:               cd.AbsoluteURL(endURL),
		ThreadURL:             cd.AbsoluteURL(endURL),
		IncludePostCount:      true,
		IncludeSearch:         true,
		MarkThreadRead:        true,
		ExternalLinksRecorded: cd.jobService != nil,
		SearchRecorded:        cd.jobService != nil,
		AdditionalData: map[string]any{
			"ThreadOpenerPreview": a4code.SnipTextWords(params.Text, 10),
			"SubjectPrefix":       subjectPrefix,
		},
	}); err != nil {
		log.Printf("thread create side effects: %v", err)
	}
	result := &CreateForumThreadResult{ThreadID: threadID, CommentID: commentID, URL: endURL}
	if params.SynchronousSideEffects {
		if err := cd.ApplyForumMutationWorkers(ctx, threadID, params.TopicID, commentID, params.Text); err != nil {
			result.SideEffectError = fmt.Errorf("apply forum thread workers: %w", err)
		}
	}

	return result, nil
}

// ReplyForumThread creates a reply through the same permission and side-effect boundary used by HTTP handlers and scenario imports.
func (cd *CoreData) ReplyForumThread(ctx context.Context, params ReplyForumThreadParams) (*ReplyForumThreadResult, error) {
	if cd == nil || cd.queries == nil {
		return nil, fmt.Errorf("reply to forum thread: no queries")
	}
	thread, err := cd.queries.GetThreadLastPosterAndPermsForUser(ctx, db.GetThreadLastPosterAndPermsForUserParams{
		ViewerID:      params.ActorID,
		ThreadID:      params.ThreadID,
		ViewerMatchID: sql.NullInt32{Int32: params.ActorID, Valid: params.ActorID != 0},
	})
	if err == sql.ErrNoRows || thread == nil {
		return nil, ForumResourceNotFoundError{Resource: "thread"}
	}
	if err != nil {
		return nil, fmt.Errorf("get forum thread for actor: %w", err)
	}
	if params.TopicID != 0 && thread.ForumtopicIdforumtopic != 0 && thread.ForumtopicIdforumtopic != params.TopicID {
		return nil, ForumResourceNotFoundError{Resource: "thread"}
	}
	topicID := thread.ForumtopicIdforumtopic
	if topicID == 0 {
		topicID = params.TopicID
	}
	topic, err := cd.forumTopicForActor(ctx, topicID, params.ActorID)
	if err != nil {
		return nil, err
	}
	isPrivate := topic.Handler == "private"
	if params.EnforceHandler && params.Private != isPrivate {
		return nil, ForumHandlerMismatchError{ExpectedPrivate: params.Private}
	}
	section := consts.PermissionSectionForum
	itemType := consts.PermissionItemTopic
	itemID := topic.Idforumtopic
	if isPrivate {
		section = consts.PermissionSectionPrivateForumThread
		itemType = consts.PermissionItemThread
		itemID = thread.Idforumthread
	}
	allowed, err := CanReplyForumThread(ctx, cd.queries, section, itemType, itemID, thread.Idforumthread, params.ActorID)
	if err != nil {
		return nil, fmt.Errorf("check forum reply permission: %w", err)
	}
	if !allowed {
		return nil, ForumOperationForbiddenError{Action: "reply"}
	}

	var validatedRead *validatedThreadReadMarker
	if params.LastDisplayedCommentID != 0 || params.LastDisplayedActivity != "" {
		validatedRead, err = cd.validateThreadReadActivity(ctx, thread, ReadForumThreadParams{
			ActorID:        params.ActorID,
			ThreadID:       thread.Idforumthread,
			LastCommentID:  params.LastDisplayedCommentID,
			LastActivityID: params.LastDisplayedActivity,
		})
		if err != nil {
			return nil, err
		}
	}

	writtenAt := params.At
	if writtenAt.IsZero() {
		writtenAt = time.Now().UTC()
	}

	var comments []*db.GetCommentsByThreadIdForUserRow
	commentsLoaded := false
	appendResult := forumCommentAppendResult{}
	if cd.forumAppendWindow(isPrivate) > 0 {
		comments, err = cd.ThreadComments(thread.Idforumthread)
		if err != nil {
			return nil, fmt.Errorf("load forum replies for append candidate: %w", err)
		}
		commentsLoaded = true
		if len(comments) > 0 {
			candidate := comments[len(comments)-1]
			appendResult, err = cd.attemptAppendForumComment(
				ctx,
				params.ActorID,
				thread.Idforumthread,
				topic.Idforumtopic,
				candidate.Idcomments,
				params.Text,
				writtenAt,
				isPrivate,
			)
			if err != nil {
				return nil, err
			}
		}
	}

	commentID := int32(0)
	commentText := params.Text
	canonicalTextAvailable := true
	if appendResult.appended {
		commentID = comments[len(comments)-1].Idcomments
		commentText = appendResult.canonicalText
		canonicalTextAvailable = appendResult.textAvailable
	} else {
		commentID64, createErr := cd.createCommentInSectionForCommenterAt(
			section, itemType, consts.PermissionActionReply, itemID,
			thread.Idforumthread, params.ActorID, params.LanguageID, params.Text, writtenAt, cd.insertForumReply,
		)
		if createErr != nil {
			return nil, fmt.Errorf("create forum reply: %w", createErr)
		}
		if commentID64 == 0 {
			return nil, ForumOperationForbiddenError{Action: "reply"}
		}
		commentID = int32(commentID64)
	}

	// Live delivery is a best-effort wake-up. The next page or fragment request
	// can read the committed reply even if no subscriber received this signal.
	if cd.bus != nil {
		_ = cd.Publish(eventbus.ForumReplyCommitted{
			TopicID: topic.Idforumtopic, ThreadID: thread.Idforumthread, CommentID: commentID, Time: writtenAt,
		})
	}

	anchor := fmt.Sprintf("c%d", commentID)
	if commentsLoaded && len(comments) > 0 {
		anchorIndex := len(comments)
		if !appendResult.appended {
			anchorIndex++
		}
		if anchorIndex > 0 {
			anchor = fmt.Sprintf("c%d", anchorIndex)
		}
	} else if currentComments, commentsErr := cd.ThreadComments(thread.Idforumthread); commentsErr != nil {
		log.Printf("fetch comments to determine reply anchor: %v", commentsErr)
	} else if len(currentComments) > 0 {
		anchor = fmt.Sprintf("c%d", len(currentComments))
	}
	basePath := forumBasePath(isPrivate, params.BasePath)
	canonicalPath := fmt.Sprintf("%s/topic/%d/thread/%d", basePath, topic.Idforumtopic, thread.Idforumthread)
	endURL := fmt.Sprintf("%s#%s", canonicalPath, anchor)
	absCommentURL := cd.AbsoluteURL(endURL)
	activityID := buildForumReplyActivityID(commentID, appendResult.appended, appendResult.appendID)
	activityPosition := CalculateActivityPosition(commentID, appendResult.appendID)
	username := ""
	if user := cd.UserByID(params.ActorID); user != nil {
		username = user.Username.String
	}
	openerText := ""
	openerPreview := ""
	data := map[string]any{}
	if firstPost, firstPostErr := cd.CommentByID(thread.Firstpost); firstPostErr == nil && firstPost != nil && firstPost.Text.Valid {
		openerText = firstPost.Text.String
		openerPreview = a4code.SnipTextWords(firstPost.Text.String, 10)
		data["ThreadOpenerPreview"] = openerPreview
		data["Text"] = openerText
	}
	subjectPrefix := "Forum"
	if isPrivate {
		subjectPrefix = "Private Forum"
	}
	data["SubjectPrefix"] = subjectPrefix
	data["CommentText"] = commentText
	data["CommentID"] = commentID
	data["CommentAnchor"] = anchor
	data["ActivityID"] = activityID
	data["ActivityPosition"] = activityPosition
	data["CanonicalPath"] = canonicalPath
	data["Private"] = isPrivate

	intent := ForumReplyNotificationIntent{
		Queued:              cd.jobService != nil,
		ActorID:             params.ActorID,
		Username:            username,
		TopicID:             topic.Idforumtopic,
		TopicTitle:          topic.Title.String,
		ThreadID:            thread.Idforumthread,
		CommentID:           commentID,
		AppendID:            appendResult.appendID,
		CommentAnchor:       anchor,
		Appended:            appendResult.appended,
		ActivityID:          activityID,
		ActivityPosition:    activityPosition,
		Private:             isPrivate,
		CanonicalPath:       canonicalPath,
		CommentURL:          endURL,
		AbsoluteCommentURL:  absCommentURL,
		CommentText:         commentText,
		SubmittedText:       params.Text,
		ThreadOpenerPreview: openerPreview,
		SubjectPrefix:       subjectPrefix,
	}
	data[ForumReplyIntentEventKey] = intent

	if err := cd.HandleThreadUpdated(ctx, ThreadUpdatedEvent{
		ThreadID:              thread.Idforumthread,
		TopicID:               topic.Idforumtopic,
		CommentID:             commentID,
		ActivityID:            activityID,
		ActivityPosition:      activityPosition,
		Thread:                thread,
		TopicTitle:            topic.Title.String,
		Username:              username,
		CommentText:           commentText,
		CommentURL:            absCommentURL,
		ClearUnreadForOthers:  true,
		MarkThreadRead:        false,
		IncludePostCount:      true,
		IncludeSearch:         canonicalTextAvailable,
		ExternalLinksRecorded: cd.jobService != nil,
		SearchRecorded:        cd.jobService != nil,
		AdditionalData:        data,
	}); err != nil {
		log.Printf("thread reply side effects: %v", err)
	}
	var ackErr error
	if validatedRead != nil {
		if err := cd.applyValidatedThreadRead(ctx, thread.Idforumthread, validatedRead); err != nil {
			// The reply is already committed; surface the side-effect failure without
			// reporting the reply itself as failed so callers do not blindly retry and duplicate it.
			log.Printf("acknowledge displayed thread activity (thread=%d comment=%d): %v", thread.Idforumthread, commentID, err)
			ackErr = fmt.Errorf("acknowledge displayed thread activity: %w", err)
		}
	}
	var sideEffectErr error
	if params.SynchronousSideEffects {
		if err := cd.applyForumMutationWorkers(ctx, thread.Idforumthread, topic.Idforumtopic, commentID, commentText, canonicalTextAvailable); err != nil {
			sideEffectErr = fmt.Errorf("apply forum reply workers: %w", err)
		}
		if !intent.Queued && cd.forumReplyNotifier != nil {
			if err := cd.forumReplyNotifier.NotifyForumReply(ctx, intent); err != nil {
				sideEffectErr = errors.Join(sideEffectErr, fmt.Errorf("notify forum reply: %w", err))
			}
		}
	}

	return &ReplyForumThreadResult{
		ThreadID:             thread.Idforumthread,
		TopicID:              topic.Idforumtopic,
		CommentID:            commentID,
		AppendID:             appendResult.appendID,
		URL:                  endURL,
		Appended:             appendResult.appended,
		ActivityID:           activityID,
		CanonicalPath:        canonicalPath,
		CommentURL:           endURL,
		Private:              isPrivate,
		Intent:               intent,
		AcknowledgementError: ackErr,
		SideEffectError:      sideEffectErr,
	}, nil
}

// ReadForumThreadParams describes the parameters to mark a thread as read.
type ReadForumThreadParams struct {
	ActorID              int32
	ThreadID             int32
	LastCommentID        int32
	LastActivityPosition int64
	LastActivityID       string
}

type validatedThreadReadMarker struct {
	actorCD          *CoreData
	markerID         int32
	activityPosition int64
}

// validateThreadReadActivity performs non-mutating validation of the actor's thread visibility,
// submitted comment/activity position consistency, comment visibility, and append existence.
func (cd *CoreData) validateThreadReadActivity(ctx context.Context, preloadedThread *db.GetThreadLastPosterAndPermsForUserRow, params ReadForumThreadParams) (*validatedThreadReadMarker, error) {
	if cd == nil || cd.queries == nil {
		return nil, fmt.Errorf("read forum thread: no queries")
	}

	if preloadedThread == nil {
		thread, err := cd.queries.GetThreadLastPosterAndPermsForUser(ctx, db.GetThreadLastPosterAndPermsForUserParams{
			ViewerID:      params.ActorID,
			ThreadID:      params.ThreadID,
			ViewerMatchID: sql.NullInt32{Int32: params.ActorID, Valid: params.ActorID != 0},
		})
		if err == sql.ErrNoRows || thread == nil {
			return nil, ForumResourceNotFoundError{Resource: "thread"}
		}
		if err != nil {
			return nil, fmt.Errorf("get forum thread for actor: %w", err)
		}
	}

	markerID := params.LastCommentID
	activityPos := params.LastActivityPosition
	if params.LastActivityID != "" {
		pos, err := ParseActivityPosition(params.LastActivityID)
		if err != nil {
			return nil, ForumInvalidActivityError{
				Reason: fmt.Sprintf("read forum thread: invalid activity position %q", params.LastActivityID),
				Err:    err,
			}
		}
		if activityPos != 0 && activityPos != pos {
			return nil, ForumInvalidActivityError{
				Reason: fmt.Sprintf("read forum thread: activity position %d does not match activity string %q (%d)", activityPos, params.LastActivityID, pos),
			}
		}
		activityPos = pos
	}
	if activityPos < 0 {
		return nil, ForumInvalidActivityError{
			Reason: fmt.Sprintf("read forum thread: negative activity position %d", activityPos),
		}
	}
	if activityPos != 0 {
		posCommentID, appendID := ActivityPositionCommentAndAppend(activityPos)
		if posCommentID <= 0 {
			return nil, ForumInvalidActivityError{
				Reason: fmt.Sprintf("read forum thread: invalid comment ID in activity position %d", activityPos),
			}
		}
		if appendID < 0 {
			return nil, ForumInvalidActivityError{
				Reason: fmt.Sprintf("read forum thread: invalid append ID in activity position %d", activityPos),
			}
		}
		if markerID > 0 && markerID != posCommentID {
			return nil, ForumInvalidActivityError{
				Reason: fmt.Sprintf("read forum thread: last_comment %d and last_activity %d refer to different comments", markerID, posCommentID),
			}
		}
		markerID = posCommentID
	}
	if markerID <= 0 {
		return nil, ForumInvalidActivityError{
			Reason: "read forum thread: missing captured comment position",
		}
	}
	if activityPos == 0 {
		activityPos = CalculateActivityPosition(markerID, 0)
	}

	actorCD := cd.ForUser(params.ActorID)
	comments, err := actorCD.ThreadComments(params.ThreadID)
	if err != nil {
		return nil, fmt.Errorf("fetch thread comments: %w", err)
	}
	if len(comments) == 0 {
		return nil, ForumResourceNotFoundError{Resource: "comment"}
	}
	visible := false
	for _, comment := range comments {
		if comment.Idcomments == markerID {
			visible = true
			break
		}
	}
	if !visible {
		return nil, ForumResourceNotFoundError{Resource: "comment"}
	}

	_, appendID := ActivityPositionCommentAndAppend(activityPos)
	if appendID > 0 {
		appends, err := cd.queries.SystemListCommentAppendsByCommentID(ctx, markerID)
		if err != nil {
			return nil, fmt.Errorf("fetch comment appends for verification: %w", err)
		}
		appendFound := false
		for _, app := range appends {
			if int64(app.ID) == appendID {
				appendFound = true
				break
			}
		}
		if !appendFound {
			return nil, ForumResourceNotFoundError{Resource: "append"}
		}
	}

	return &validatedThreadReadMarker{
		actorCD:          actorCD,
		markerID:         markerID,
		activityPosition: activityPos,
	}, nil
}

// applyValidatedThreadRead persists the validated read marker watermark and acknowledges
// matching notifications up to the validated activity position.
func (cd *CoreData) applyValidatedThreadRead(_ context.Context, threadID int32, validated *validatedThreadReadMarker) error {
	if validated == nil || validated.actorCD == nil {
		return fmt.Errorf("apply thread read: missing validated state")
	}
	if err := validated.actorCD.acknowledgeThreadActivityPosition(threadID, validated.markerID, validated.activityPosition, true); err != nil {
		return fmt.Errorf("acknowledge thread activity: %w", err)
	}
	return nil
}

// ReadForumThread marks a thread as read for the actor, clearing new/unread status and setting the read marker.
func (cd *CoreData) ReadForumThread(ctx context.Context, params ReadForumThreadParams) error {
	validated, err := cd.validateThreadReadActivity(ctx, nil, params)
	if err != nil {
		return err
	}
	return cd.applyValidatedThreadRead(ctx, params.ThreadID, validated)
}

// SubscribeForumParams describes the parameters for subscribing to a topic or thread.
type SubscribeForumParams struct {
	ActorID  int32
	TopicID  int32
	ThreadID int32
}

// SubscribeForum subscribes the actor to a topic or thread.
func (cd *CoreData) SubscribeForum(ctx context.Context, params SubscribeForumParams) error {
	if cd == nil || cd.queries == nil {
		return fmt.Errorf("subscribe forum: no queries")
	}
	actorCD := cd.ForUser(params.ActorID)

	if params.ThreadID != 0 {
		// Must have access to thread
		thread, err := actorCD.queries.GetThreadLastPosterAndPermsForUser(ctx, db.GetThreadLastPosterAndPermsForUserParams{
			ViewerID:      params.ActorID,
			ThreadID:      params.ThreadID,
			ViewerMatchID: sql.NullInt32{Int32: params.ActorID, Valid: params.ActorID != 0},
		})
		if err == sql.ErrNoRows || thread == nil {
			return ForumResourceNotFoundError{Resource: "thread"}
		}
		if err != nil {
			return fmt.Errorf("get forum thread for actor: %w", err)
		}

		return actorCD.SubscribeThread(params.TopicID, params.ThreadID, false)
	} else if params.TopicID != 0 {
		// Must have access to topic
		topic, err := actorCD.forumTopicForActor(ctx, params.TopicID, params.ActorID)
		if err != nil {
			return err
		}
		isPrivate := topic.Handler == "private"
		return cd.SubscribeTopic(params.ActorID, params.TopicID, isPrivate)
	}
	return nil
}

// UnsubscribeForum unsubscribes the actor from a topic or thread.
func (cd *CoreData) UnsubscribeForum(ctx context.Context, params SubscribeForumParams) error {
	if cd == nil || cd.queries == nil {
		return fmt.Errorf("unsubscribe forum: no queries")
	}
	actorCD := cd.ForUser(params.ActorID)

	if params.ThreadID != 0 {
		// Must have access to thread
		thread, err := actorCD.queries.GetThreadLastPosterAndPermsForUser(ctx, db.GetThreadLastPosterAndPermsForUserParams{
			ViewerID:      params.ActorID,
			ThreadID:      params.ThreadID,
			ViewerMatchID: sql.NullInt32{Int32: params.ActorID, Valid: params.ActorID != 0},
		})
		if err == sql.ErrNoRows || thread == nil {
			return ForumResourceNotFoundError{Resource: "thread"}
		}
		if err != nil {
			return fmt.Errorf("get forum thread for actor: %w", err)
		}
		return actorCD.UnsubscribeThread(params.TopicID, params.ThreadID, false)
	} else if params.TopicID != 0 {
		// Must have access to topic
		topic, err := actorCD.forumTopicForActor(ctx, params.TopicID, params.ActorID)
		if err != nil {
			return err
		}
		isPrivate := topic.Handler == "private"
		return cd.UnsubscribeTopic(params.ActorID, params.TopicID, isPrivate)
	}
	return nil
}

// EditPrivateTopicParams describes the parameters for editing a private topic.
type EditPrivateTopicParams struct {
	ActorID     int32
	TopicID     int32
	Title       string
	Description string
}

// EditPrivateTopic updates a private topic title and description, verifying authorization and emitting necessary side effects.
func (cd *CoreData) EditPrivateTopic(ctx context.Context, params EditPrivateTopicParams) error {
	if cd == nil || cd.queries == nil {
		return fmt.Errorf("edit private topic: no queries")
	}

	actorCD := cd.ForUser(params.ActorID)

	topic, err := actorCD.forumTopicForActor(ctx, params.TopicID, params.ActorID)
	if err != nil {
		return err // forumTopicForActor returns ForumResourceNotFoundError if not visible
	}

	if topic.Handler != "private" {
		return ForumHandlerMismatchError{ExpectedPrivate: true}
	}

	if !actorCD.HasGrant("privateforum", "topic", "edit", 0) &&
		!actorCD.HasGrant("privateforum", "topic", "edit", params.TopicID) {
		return ForumOperationForbiddenError{Action: "edit private topic"}
	}

	if params.Title == "" {
		return fmt.Errorf("title cannot be empty")
	}

	err = cd.queries.SystemUpdateForumTopicTitleAndDescription(ctx, db.SystemUpdateForumTopicTitleAndDescriptionParams{
		Title:       sql.NullString{String: params.Title, Valid: true},
		Description: sql.NullString{String: params.Description, Valid: true},
		ID:          params.TopicID,
	})
	if err != nil {
		return fmt.Errorf("update private topic: %w", err)
	}

	return nil
}

// EditForumCommentParams describes the parameters for editing a forum comment.
type EditForumCommentParams struct {
	ActorID                int32
	CommentID              int32
	LanguageID             int32
	Text                   string
	SynchronousSideEffects bool
}

// EditForumCommentAction updates an existing forum comment, enforcing authorization and emitting side effects.
// The name "EditForumCommentAction" distinguishes it from the existing lower-level "EditForumComment" method in CoreData.
func (cd *CoreData) EditForumCommentAction(ctx context.Context, params EditForumCommentParams) error {
	if cd == nil || cd.queries == nil {
		return fmt.Errorf("edit forum comment: no queries")
	}

	actorCD := cd.ForUser(params.ActorID)

	// We load the comment and thread to ensure we have permission and needed IDs for side effects.
	fullComment, err := actorCD.queries.GetCommentByIdForUser(ctx, db.GetCommentByIdForUserParams{
		ViewerID: params.ActorID,
		ID:       params.CommentID,
		UserID:   sql.NullInt32{Int32: params.ActorID, Valid: params.ActorID != 0},
	})
	if err != nil {
		if err == sql.ErrNoRows {
			return ForumResourceNotFoundError{Resource: "comment"}
		}
		return fmt.Errorf("get comment for actor: %w", err)
	}

	// We need to resolve the topic to ensure we can edit in the right section.
	thread, err := actorCD.queries.GetThreadLastPosterAndPermsForUser(ctx, db.GetThreadLastPosterAndPermsForUserParams{
		ViewerID:      params.ActorID,
		ThreadID:      fullComment.ForumthreadID,
		ViewerMatchID: sql.NullInt32{Int32: params.ActorID, Valid: params.ActorID != 0},
	})
	if err != nil {
		return fmt.Errorf("load thread: %w", err)
	}

	topic, err := actorCD.forumTopicForActor(ctx, thread.ForumtopicIdforumtopic, params.ActorID)
	if err != nil {
		return fmt.Errorf("load topic: %w", err)
	}

	// Set the correct section on the actorCD so CanEditComment works correctly.
	if topic.Handler == "private" {
		actorCD.SetCurrentSection(consts.PermissionSectionPrivateForum.String())
	} else {
		actorCD.SetCurrentSection(consts.PermissionSectionForum.String())
	}

	// Ensure the current topic is set so CanEditCommentTarget works correctly.
	actorCD.SetCurrentThreadAndTopic(thread.Idforumthread, topic.Idforumtopic)

	if !actorCD.CanEditCommentTarget(fullComment.Idcomments, fullComment.ForumthreadID, fullComment.UsersIdusers) {
		return ForumOperationForbiddenError{Action: "edit forum comment"}
	}

	langID := params.LanguageID
	if langID == 0 && fullComment.LanguageID.Valid {
		langID = fullComment.LanguageID.Int32
	}

	if err := actorCD.UpdateForumComment(params.CommentID, langID, params.Text); err != nil {
		return fmt.Errorf("update forum comment: %w", err)
	}

	endURL := fmt.Sprintf("/forum/topic/%d/thread/%d#comment-%d", thread.ForumtopicIdforumtopic, fullComment.ForumthreadID, params.CommentID)
	if topic.Handler == "private" {
		basePath := "/private"
		if cd.ForumBasePath != "" {
			basePath = cd.ForumBasePath
		}
		endURL = fmt.Sprintf("%s/topic/%d/thread/%d#comment-%d", basePath, thread.ForumtopicIdforumtopic, fullComment.ForumthreadID, params.CommentID)
	}

	if err := actorCD.HandleThreadUpdated(ctx, ThreadUpdatedEvent{
		ThreadID:              fullComment.ForumthreadID,
		TopicID:               thread.ForumtopicIdforumtopic,
		CommentID:             params.CommentID,
		TopicTitle:            topic.Title.String,
		CommentText:           params.Text,
		CommentURL:            cd.AbsoluteURL(endURL),
		ClearUnreadForOthers:  true,
		MarkThreadRead:        true,
		IncludePostCount:      true,
		IncludeSearch:         true,
		ExternalLinksRecorded: actorCD.jobService != nil,
		SearchRecorded:        actorCD.jobService != nil,
	}); err != nil {
		log.Printf("thread comment update side effects: %v", err)
	}

	if params.SynchronousSideEffects {
		if err := actorCD.applyForumMutationWorkers(ctx, fullComment.ForumthreadID, thread.ForumtopicIdforumtopic, params.CommentID, params.Text, true); err != nil {
			return fmt.Errorf("apply forum edit workers: %w", err)
		}
	}

	return nil
}

// ThreadLabelParams describes the parameters to add or remove a label on a thread.
type ThreadLabelParams struct {
	ActorID  int32
	ThreadID int32
	Label    string
}

// AddThreadPublicLabelAction adds a public label to a thread, checking authorization first.
func (cd *CoreData) AddThreadPublicLabelAction(ctx context.Context, params ThreadLabelParams) error {
	if cd == nil || cd.queries == nil {
		return fmt.Errorf("add thread public label: no queries")
	}

	actorCD := cd.ForUser(params.ActorID)
	thread, err := actorCD.queries.GetThreadLastPosterAndPermsForUser(ctx, db.GetThreadLastPosterAndPermsForUserParams{
		ViewerID:      params.ActorID,
		ThreadID:      params.ThreadID,
		ViewerMatchID: sql.NullInt32{Int32: params.ActorID, Valid: params.ActorID != 0},
	})
	if err == sql.ErrNoRows || thread == nil {
		return ForumResourceNotFoundError{Resource: "thread"}
	}
	if err != nil {
		return fmt.Errorf("get forum thread for actor: %w", err)
	}

	topic, err := actorCD.forumTopicForActor(ctx, thread.ForumtopicIdforumtopic, params.ActorID)
	if err != nil {
		return fmt.Errorf("load topic: %w", err)
	}

	section := consts.PermissionSectionForum
	if topic.Handler == "private" {
		section = consts.PermissionSectionPrivateForum
	}

	if !actorCD.HasGrant(section.String(), consts.PermissionItemTopic.String(), consts.PermissionActionLabel.String(), 0) &&
		!actorCD.HasGrant(section.String(), consts.PermissionItemTopic.String(), consts.PermissionActionLabel.String(), thread.ForumtopicIdforumtopic) {
		return ForumOperationForbiddenError{Action: "label thread"}
	}

	return actorCD.AddThreadPublicLabel(params.ThreadID, params.Label)
}

// RemoveThreadPublicLabelAction removes a public label from a thread, checking authorization first.
func (cd *CoreData) RemoveThreadPublicLabelAction(ctx context.Context, params ThreadLabelParams) error {
	if cd == nil || cd.queries == nil {
		return fmt.Errorf("remove thread public label: no queries")
	}

	actorCD := cd.ForUser(params.ActorID)
	thread, err := actorCD.queries.GetThreadLastPosterAndPermsForUser(ctx, db.GetThreadLastPosterAndPermsForUserParams{
		ViewerID:      params.ActorID,
		ThreadID:      params.ThreadID,
		ViewerMatchID: sql.NullInt32{Int32: params.ActorID, Valid: params.ActorID != 0},
	})
	if err == sql.ErrNoRows || thread == nil {
		return ForumResourceNotFoundError{Resource: "thread"}
	}
	if err != nil {
		return fmt.Errorf("get forum thread for actor: %w", err)
	}

	topic, err := actorCD.forumTopicForActor(ctx, thread.ForumtopicIdforumtopic, params.ActorID)
	if err != nil {
		return fmt.Errorf("load topic: %w", err)
	}

	section := consts.PermissionSectionForum
	if topic.Handler == "private" {
		section = consts.PermissionSectionPrivateForum
	}

	if !actorCD.HasGrant(section.String(), consts.PermissionItemTopic.String(), consts.PermissionActionLabel.String(), 0) &&
		!actorCD.HasGrant(section.String(), consts.PermissionItemTopic.String(), consts.PermissionActionLabel.String(), thread.ForumtopicIdforumtopic) {
		return ForumOperationForbiddenError{Action: "label thread"}
	}

	return actorCD.RemoveThreadPublicLabel(params.ThreadID, params.Label)
}

// AddThreadPrivateLabelAction adds a private label to a thread, checking authorization first.
func (cd *CoreData) AddThreadPrivateLabelAction(ctx context.Context, params ThreadLabelParams) error {
	if cd == nil || cd.queries == nil {
		return fmt.Errorf("add thread private label: no queries")
	}

	actorCD := cd.ForUser(params.ActorID)
	thread, err := actorCD.queries.GetThreadLastPosterAndPermsForUser(ctx, db.GetThreadLastPosterAndPermsForUserParams{
		ViewerID:      params.ActorID,
		ThreadID:      params.ThreadID,
		ViewerMatchID: sql.NullInt32{Int32: params.ActorID, Valid: params.ActorID != 0},
	})
	if err == sql.ErrNoRows || thread == nil {
		return ForumResourceNotFoundError{Resource: "thread"}
	}
	if err != nil {
		return fmt.Errorf("get forum thread for actor: %w", err)
	}

	// As long as they can fetch the thread (which we just did successfully using their context), they can privately label it.
	// Note: We avoid an additional query here since GetThreadLastPosterAndPermsForUser already enforces visibility!

	return actorCD.AddThreadPrivateLabel(params.ThreadID, params.Label)
}

// RemoveThreadPrivateLabelAction removes a private label from a thread, checking authorization first.
func (cd *CoreData) RemoveThreadPrivateLabelAction(ctx context.Context, params ThreadLabelParams) error {
	if cd == nil || cd.queries == nil {
		return fmt.Errorf("remove thread private label: no queries")
	}

	actorCD := cd.ForUser(params.ActorID)
	thread, err := actorCD.queries.GetThreadLastPosterAndPermsForUser(ctx, db.GetThreadLastPosterAndPermsForUserParams{
		ViewerID:      params.ActorID,
		ThreadID:      params.ThreadID,
		ViewerMatchID: sql.NullInt32{Int32: params.ActorID, Valid: params.ActorID != 0},
	})
	if err == sql.ErrNoRows || thread == nil {
		return ForumResourceNotFoundError{Resource: "thread"}
	}
	if err != nil {
		return fmt.Errorf("get forum thread for actor: %w", err)
	}

	return actorCD.RemoveThreadPrivateLabel(params.ThreadID, params.Label)
}

// TopicLabelParams describes the parameters to add or remove a label on a topic.
type TopicLabelParams struct {
	ActorID        int32
	TopicID        int32
	Label          string
	Private        bool
	EnforceHandler bool
}

// AddTopicPublicLabelAction adds a public label to a topic, checking authorization first.
func (cd *CoreData) AddTopicPublicLabelAction(ctx context.Context, params TopicLabelParams) error {
	if cd == nil || cd.queries == nil {
		return fmt.Errorf("add topic public label: no queries")
	}

	actorCD := cd.ForUser(params.ActorID)
	topic, err := actorCD.forumTopicForActor(ctx, params.TopicID, params.ActorID)
	if err != nil {
		return err
	}

	isPrivate := topic.Handler == "private"
	if params.EnforceHandler && params.Private != isPrivate {
		return ForumHandlerMismatchError{ExpectedPrivate: params.Private}
	}

	section := consts.PermissionSectionForum
	if isPrivate {
		section = consts.PermissionSectionPrivateForum
	}

	if !actorCD.HasGrant(section.String(), consts.PermissionItemTopic.String(), consts.PermissionActionLabel.String(), 0) &&
		!actorCD.HasGrant(section.String(), consts.PermissionItemTopic.String(), consts.PermissionActionLabel.String(), params.TopicID) {
		return ForumOperationForbiddenError{Action: "label topic"}
	}

	return actorCD.AddTopicPublicLabel(params.TopicID, params.Label)
}

// RemoveTopicPublicLabelAction removes a public label from a topic, checking authorization first.
func (cd *CoreData) RemoveTopicPublicLabelAction(ctx context.Context, params TopicLabelParams) error {
	if cd == nil || cd.queries == nil {
		return fmt.Errorf("remove topic public label: no queries")
	}

	actorCD := cd.ForUser(params.ActorID)
	topic, err := actorCD.forumTopicForActor(ctx, params.TopicID, params.ActorID)
	if err != nil {
		return err
	}

	isPrivate := topic.Handler == "private"
	if params.EnforceHandler && params.Private != isPrivate {
		return ForumHandlerMismatchError{ExpectedPrivate: params.Private}
	}

	section := consts.PermissionSectionForum
	if isPrivate {
		section = consts.PermissionSectionPrivateForum
	}

	if !actorCD.HasGrant(section.String(), consts.PermissionItemTopic.String(), consts.PermissionActionLabel.String(), 0) &&
		!actorCD.HasGrant(section.String(), consts.PermissionItemTopic.String(), consts.PermissionActionLabel.String(), params.TopicID) {
		return ForumOperationForbiddenError{Action: "label topic"}
	}

	return actorCD.RemoveTopicPublicLabel(params.TopicID, params.Label)
}

// AddTopicPrivateLabelAction adds a private label to a topic, checking authorization first.
func (cd *CoreData) AddTopicPrivateLabelAction(ctx context.Context, params TopicLabelParams) error {
	if cd == nil || cd.queries == nil {
		return fmt.Errorf("add topic private label: no queries")
	}

	actorCD := cd.ForUser(params.ActorID)
	topic, err := actorCD.forumTopicForActor(ctx, params.TopicID, params.ActorID)
	if err != nil {
		return err
	}

	isPrivate := topic.Handler == "private"
	if params.EnforceHandler && params.Private != isPrivate {
		return ForumHandlerMismatchError{ExpectedPrivate: params.Private}
	}

	return actorCD.AddTopicPrivateLabel(params.TopicID, params.Label)
}

// RemoveTopicPrivateLabelAction removes a private label from a topic, checking authorization first.
func (cd *CoreData) RemoveTopicPrivateLabelAction(ctx context.Context, params TopicLabelParams) error {
	if cd == nil || cd.queries == nil {
		return fmt.Errorf("remove topic private label: no queries")
	}

	actorCD := cd.ForUser(params.ActorID)
	topic, err := actorCD.forumTopicForActor(ctx, params.TopicID, params.ActorID)
	if err != nil {
		return err
	}

	isPrivate := topic.Handler == "private"
	if params.EnforceHandler && params.Private != isPrivate {
		return ForumHandlerMismatchError{ExpectedPrivate: params.Private}
	}

	return actorCD.RemoveTopicPrivateLabel(params.TopicID, params.Label)
}

// SetTopicLabelsParams describes the parameters to replace all labels on a topic.
type SetTopicLabelsParams struct {
	ActorID        int32
	TopicID        int32
	PublicLabels   []string
	PrivateLabels  []string
	Private        bool
	EnforceHandler bool
}

// SetTopicLabelsAction replaces all public and private labels on a topic, checking authorization first.
func (cd *CoreData) SetTopicLabelsAction(ctx context.Context, params SetTopicLabelsParams) error {
	if cd == nil || cd.queries == nil {
		return fmt.Errorf("set topic labels: no queries")
	}

	actorCD := cd.ForUser(params.ActorID)
	topic, err := actorCD.forumTopicForActor(ctx, params.TopicID, params.ActorID)
	if err != nil {
		return err
	}

	isPrivate := topic.Handler == "private"
	if params.EnforceHandler && params.Private != isPrivate {
		return ForumHandlerMismatchError{ExpectedPrivate: params.Private}
	}

	section := consts.PermissionSectionForum
	if isPrivate {
		section = consts.PermissionSectionPrivateForum
	}

	if !actorCD.HasGrant(section.String(), consts.PermissionItemTopic.String(), consts.PermissionActionLabel.String(), 0) &&
		!actorCD.HasGrant(section.String(), consts.PermissionItemTopic.String(), consts.PermissionActionLabel.String(), params.TopicID) {
		return ForumOperationForbiddenError{Action: "label topic"}
	}

	if err := actorCD.SetTopicPublicLabels(params.TopicID, params.PublicLabels); err != nil {
		return fmt.Errorf("set topic public labels: %w", err)
	}

	if err := actorCD.SetTopicPrivateLabels(params.TopicID, params.PrivateLabels); err != nil {
		return fmt.Errorf("set topic private labels: %w", err)
	}

	return nil
}
