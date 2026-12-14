package common

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"github.com/arran4/go-be-lazy"
	"github.com/arran4/goa4web/core/consts"
	"github.com/arran4/goa4web/internal/db"
)

// ForumCategories loads all forum categories once.
func (cd *CoreData) ForumCategories() ([]*db.Forumcategory, error) {
	return cd.cache.forumCategories.Load(func() ([]*db.Forumcategory, error) {
		if cd.queries == nil {
			return nil, nil
		}
		return cd.queries.GetAllForumCategories(cd.ctx, db.GetAllForumCategoriesParams{ViewerID: cd.UserID})
	})
}

// ForumCategory loads a single forum category by its identifier.
func (cd *CoreData) ForumCategory(id int32) (*db.Forumcategory, error) {
	if cd.queries == nil {
		return nil, nil
	}
	return cd.queries.GetForumCategoryById(cd.ctx, db.GetForumCategoryByIdParams{Idforumcategory: id, ViewerID: cd.UserID})
}

// ForumThreadByID returns a single forum thread lazily loading it once per ID.
func (cd *CoreData) ForumThreadByID(id int32, ops ...lazy.Option[int32, *db.GetThreadLastPosterAndPermsForUserRow]) (*db.GetThreadLastPosterAndPermsForUserRow, error) {
	fetch := func(i int32) (*db.GetThreadLastPosterAndPermsForUserRow, error) {
		if cd.queries == nil {
			return nil, nil
		}
		return cd.queries.GetThreadLastPosterAndPermsForUser(cd.ctx, db.GetThreadLastPosterAndPermsForUserParams{
			ViewerID:      cd.UserID,
			ThreadID:      i,
			ViewerMatchID: sql.NullInt32{Int32: cd.UserID, Valid: cd.UserID != 0},
		})
	}
	return lazy.Map(&cd.cache.forumThreadRows, &cd.cache.mapMu, id, fetch, ops...)
}

// ForumThread is a convenience wrapper around ForumThreadByID.
func (cd *CoreData) ForumThread(id int32, ops ...lazy.Option[int32, *db.GetThreadLastPosterAndPermsForUserRow]) (*db.GetThreadLastPosterAndPermsForUserRow, error) {
	return cd.ForumThreadByID(id, ops...)
}

// CanReceiveForumReply checks the currently applicable account, topic, thread
// and comment visibility. Long-lived connections use a fresh viewer cache each time.
func (cd *CoreData) CanReceiveForumReply(topicID, threadID, commentID int32) bool {
	comment, err := cd.forumCommentForViewer(topicID, threadID, commentID, false)
	return err == nil && comment != nil
}

// CheckForumReplyVisibility checks the reply and opener using current grants.
// A missing or inaccessible resource is a denial. Query failures are returned
// so durable delivery can retry the authorization check.
func (cd *CoreData) CheckForumReplyVisibility(topicID, threadID, commentID int32) (bool, error) {
	comment, err := cd.forumCommentForViewer(topicID, threadID, commentID, true)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return comment != nil, err
}

// forumCommentForViewer loads the source with fresh grants. A zero topicID
// takes the topic from the authorized thread.
func (cd *CoreData) forumCommentForViewer(topicID, threadID, commentID int32, requireOpener bool) (*db.GetCommentByIdForUserRow, error) {
	if cd == nil || cd.queries == nil || cd.UserID <= 0 {
		return nil, sql.ErrNoRows
	}
	if _, err := cd.queries.GetLoginRoleForUser(cd.ctx, cd.UserID); err != nil {
		return nil, err
	}
	viewer := cd.ForUser(cd.UserID)
	thread, err := viewer.ForumThreadByID(threadID)
	if err != nil {
		return nil, err
	}
	if thread == nil || (topicID != 0 && thread.ForumtopicIdforumtopic != topicID) {
		return nil, sql.ErrNoRows
	}
	topic, err := viewer.ForumTopicByID(thread.ForumtopicIdforumtopic)
	if err != nil {
		return nil, err
	}
	if topic == nil {
		return nil, sql.ErrNoRows
	}
	if requireOpener && thread.Firstpost != commentID {
		opener, err := viewer.CommentByID(thread.Firstpost)
		if err != nil {
			return nil, err
		}
		if opener == nil || opener.DeletedAt.Valid || opener.ForumthreadID != threadID {
			return nil, sql.ErrNoRows
		}
	}
	comment, err := viewer.CommentByID(commentID)
	if err != nil {
		return nil, err
	}
	if comment == nil || comment.DeletedAt.Valid || comment.ForumthreadID != threadID {
		return nil, sql.ErrNoRows
	}
	return comment, nil
}

// AdminForumThreadByID returns a thread without applying user-facing grants.
func (cd *CoreData) AdminForumThreadByID(id int32) (*db.AdminGetForumThreadByIdRow, error) {
	if cd.queries == nil {
		return nil, nil
	}
	return cd.queries.AdminGetForumThreadById(cd.ctx, id)
}

// ForumThreads loads the threads for a forum topic once per topic.
func (cd *CoreData) ForumThreads(topicID int32) ([]*db.GetForumThreadsByForumTopicIdForUserWithFirstAndLastPosterAndFirstPostTextRow, error) {
	if cd.cache.forumThreads == nil {
		cd.cache.forumThreads = make(map[int32]*lazy.Value[[]*db.GetForumThreadsByForumTopicIdForUserWithFirstAndLastPosterAndFirstPostTextRow])
	}
	lv, ok := cd.cache.forumThreads[topicID]
	if !ok {
		lv = &lazy.Value[[]*db.GetForumThreadsByForumTopicIdForUserWithFirstAndLastPosterAndFirstPostTextRow]{}
		cd.cache.forumThreads[topicID] = lv
	}
	return lv.Load(func() ([]*db.GetForumThreadsByForumTopicIdForUserWithFirstAndLastPosterAndFirstPostTextRow, error) {
		if cd.queries == nil {
			return nil, nil
		}
		return cd.queries.GetForumThreadsByForumTopicIdForUserWithFirstAndLastPosterAndFirstPostText(cd.ctx, db.GetForumThreadsByForumTopicIdForUserWithFirstAndLastPosterAndFirstPostTextParams{
			ViewerID:      cd.UserID,
			TopicID:       topicID,
			ViewerMatchID: sql.NullInt32{Int32: cd.UserID, Valid: cd.UserID != 0},
		})
	})
}

// ForumTopicByID loads a forum topic once per ID using caching.
func (cd *CoreData) ForumTopicByID(id int32, ops ...lazy.Option[int32, *db.GetForumTopicByIdForUserRow]) (*db.GetForumTopicByIdForUserRow, error) {
	fetch := func(i int32) (*db.GetForumTopicByIdForUserRow, error) {
		if cd.queries == nil {
			return nil, nil
		}
		return cd.queries.GetForumTopicByIdForUser(cd.ctx, db.GetForumTopicByIdForUserParams{
			ViewerID:      cd.UserID,
			Idforumtopic:  i,
			ViewerMatchID: sql.NullInt32{Int32: cd.UserID, Valid: cd.UserID != 0},
		})
	}
	return lazy.Map(&cd.cache.forumTopics, &cd.cache.mapMu, id, fetch, ops...)
}

// ForumTopics loads forum topics for a given category once per category.
func (cd *CoreData) ForumTopics(categoryID int32) ([]*db.GetForumTopicsForUserRow, error) {
	if cd.cache.forumTopicLists == nil {
		cd.cache.forumTopicLists = make(map[int32]*lazy.Value[[]*db.GetForumTopicsForUserRow])
	}
	lv, ok := cd.cache.forumTopicLists[categoryID]
	if !ok {
		lv = &lazy.Value[[]*db.GetForumTopicsForUserRow]{}
		cd.cache.forumTopicLists[categoryID] = lv
	}
	return lv.Load(func() ([]*db.GetForumTopicsForUserRow, error) {
		if cd.queries == nil {
			return nil, nil
		}
		if categoryID == 0 {
			return cd.queries.GetForumTopicsForUser(cd.ctx, db.GetForumTopicsForUserParams{ViewerID: cd.UserID, ViewerMatchID: sql.NullInt32{Int32: cd.UserID, Valid: cd.UserID != 0}})
		}
		rows, err := cd.queries.GetAllForumTopicsByCategoryIdForUserWithLastPosterName(cd.ctx, db.GetAllForumTopicsByCategoryIdForUserWithLastPosterNameParams{
			ViewerID:      cd.UserID,
			CategoryID:    categoryID,
			ViewerMatchID: sql.NullInt32{Int32: cd.UserID, Valid: cd.UserID != 0},
		})
		if err != nil {
			return nil, err
		}
		result := make([]*db.GetForumTopicsForUserRow, len(rows))
		for i, r := range rows {
			result[i] = &db.GetForumTopicsForUserRow{
				Idforumtopic:                 r.Idforumtopic,
				Lastposter:                   r.Lastposter,
				ForumcategoryIdforumcategory: r.ForumcategoryIdforumcategory,
				LanguageID:                   r.LanguageID,
				Title:                        r.Title,
				Description:                  r.Description,
				Threads:                      r.Threads,
				Comments:                     r.Comments,
				Lastaddition:                 r.Lastaddition,
				Handler:                      r.Handler,
				Lastposterusername:           r.Lastposterusername,
			}
		}
		return result, nil
	})
}

// ForumThreadReplies returns comments for the given thread.
func (cd *CoreData) ForumThreadReplies(threadID int32) ([]*db.GetCommentsByThreadIdForUserRow, error) {
	return cd.ThreadComments(threadID)
}

// ForumComment loads a single comment by ID for the current user.
func (cd *CoreData) ForumComment(id int32) (*db.GetCommentByIdForUserRow, error) {
	if cd.queries == nil {
		return nil, nil
	}
	return cd.queries.GetCommentByIdForUser(cd.ctx, db.GetCommentByIdForUserParams{
		ViewerID: cd.UserID,
		ID:       id,
		UserID:   sql.NullInt32{Int32: cd.UserID, Valid: cd.UserID != 0},
	})
}

// UpdateForumComment updates an existing comment owned by the current user.
func (cd *CoreData) UpdateForumComment(commentID, languageID int32, text string) error {
	if cd.queries == nil {
		return nil
	}
	text, queuedFetches := cd.sanitizeCodeImagesAndQueue(text)
	paths, err := cd.imagePathsFromText(text)
	if err != nil {
		return fmt.Errorf("parse images: %w", err)
	}
	comment, err := cd.CommentByID(commentID)
	if err != nil || comment == nil {
		return fmt.Errorf("load comment: %w", err)
	}
	if err := cd.validateImagePathsForThread(cd.UserID, comment.ForumthreadID, paths); err != nil {
		return fmt.Errorf("validate images: %w", err)
	}
	err = cd.updateForumCommentWithWork(db.UpdateForumCommentForEditorParams{
		LanguageID:   sql.NullInt32{Int32: languageID, Valid: languageID != 0},
		Text:         sql.NullString{String: text, Valid: true},
		CommentID:    commentID,
		EditorID:     cd.UserID,
		EditorUserID: sql.NullInt32{Int32: cd.UserID, Valid: cd.UserID != 0},
	})
	if err != nil {
		return err
	}
	if err := cd.recordThreadImages(comment.ForumthreadID, paths); err != nil {
		log.Printf("record thread images: %v", err)
	}
	for _, fetch := range queuedFetches {
		cd.StartRemoteImageCacheFetch(fetch.id, fetch.sourceURL)
	}
	return nil
}

// EditForumComment updates a comment providing the commenter identifier explicitly.
func (cd *CoreData) EditForumComment(commentID, commenterID, languageID int32, text string) error {
	if cd.queries == nil {
		return nil
	}
	text, queuedFetches := cd.sanitizeCodeImagesAndQueue(text)
	paths, err := cd.imagePathsFromText(text)
	if err != nil {
		return fmt.Errorf("parse images: %w", err)
	}
	comment, err := cd.CommentByID(commentID)
	if err != nil || comment == nil {
		return fmt.Errorf("load comment: %w", err)
	}
	if err := cd.validateImagePathsForThread(commenterID, comment.ForumthreadID, paths); err != nil {
		return fmt.Errorf("validate images: %w", err)
	}
	err = cd.updateForumCommentWithWork(db.UpdateForumCommentForEditorParams{
		LanguageID:   sql.NullInt32{Int32: languageID, Valid: languageID != 0},
		Text:         sql.NullString{String: text, Valid: true},
		CommentID:    commentID,
		EditorID:     cd.UserID,
		EditorUserID: sql.NullInt32{Int32: cd.UserID, Valid: cd.UserID != 0},
	})
	if err != nil {
		return err
	}
	if err := cd.recordThreadImages(comment.ForumthreadID, paths); err != nil {
		log.Printf("record thread images: %v", err)
	}
	for _, fetch := range queuedFetches {
		cd.StartRemoteImageCacheFetch(fetch.id, fetch.sourceURL)
	}
	return nil
}

func (cd *CoreData) updateForumCommentWithWork(arg db.UpdateForumCommentForEditorParams) error {
	return cd.withCommentWork(cd.ctx, cd.jobService != nil, arg.Text.String, arg.EditorUserID, func(q db.Querier) (int64, error) {
		rows, err := q.UpdateForumCommentForEditor(cd.ctx, arg)
		if err != nil {
			return 0, err
		}
		if rows == 0 {
			return 0, fmt.Errorf("edit denied: access restricted or comment not found")
		}
		return int64(arg.CommentID), nil
	})
}

func TopicSubscriptionPattern(topicID int32, isPrivate bool) string {
	if isPrivate {
		return fmt.Sprintf("create thread:/private/topic/%d/*", topicID)
	}
	return fmt.Sprintf("create thread:/forum/topic/%d/*", topicID)
}

func ThreadSubscriptionPattern(topicID, threadID int32, isPrivate bool) string {
	if isPrivate {
		return fmt.Sprintf("reply:/private/topic/%d/thread/%d/*", topicID, threadID)
	}
	return fmt.Sprintf("reply:/forum/topic/%d/thread/%d/*", topicID, threadID)
}

// SubscribeTopic subscribes the current user to new threads in the given topic.
func (cd *CoreData) SubscribeTopic(userID, topicID int32, isPrivate bool) error {
	if cd.queries == nil {
		return nil
	}
	return cd.queries.InsertSubscription(cd.ctx, db.InsertSubscriptionParams{UsersIdusers: userID, Pattern: TopicSubscriptionPattern(topicID, isPrivate), Method: "internal"})
}

// UnsubscribeTopic removes the current user's subscription to a topic.
func (cd *CoreData) UnsubscribeTopic(userID, topicID int32, isPrivate bool) error {
	if cd.queries == nil {
		return nil
	}
	return cd.queries.DeleteSubscriptionForSubscriber(cd.ctx, db.DeleteSubscriptionForSubscriberParams{SubscriberID: userID, Pattern: TopicSubscriptionPattern(topicID, isPrivate), Method: "internal"})
}

// SubscribeThread subscribes the current user to new threads in the given thread.
func (cd *CoreData) SubscribeThread(topicID int32, threadID int32, isPrivate bool) error {
	if cd.queries == nil {
		return nil
	}
	return cd.queries.InsertSubscription(cd.ctx, db.InsertSubscriptionParams{UsersIdusers: cd.UserID, Pattern: ThreadSubscriptionPattern(topicID, threadID, isPrivate), Method: "internal"})
}

// UnsubscribeThread removes the current user's subscription to a thread.
func (cd *CoreData) UnsubscribeThread(topicID int32, threadID int32, isPrivate bool) error {
	if cd.queries == nil {
		return nil
	}
	return cd.queries.DeleteSubscriptionForSubscriber(cd.ctx, db.DeleteSubscriptionForSubscriberParams{SubscriberID: cd.UserID, Pattern: ThreadSubscriptionPattern(topicID, threadID, isPrivate), Method: "internal"})
}

// GrantForumCategory creates a grant for a forum category.
func (cd *CoreData) GrantForumCategory(categoryID int32, uid, rid sql.NullInt32, action string) (int64, error) {
	if cd.queries == nil {
		return 0, nil
	}
	if action == "" {
		action = "see"
	}
	return cd.queries.AdminCreateGrant(cd.ctx, db.AdminCreateGrantParams{
		UserID:   uid,
		RoleID:   rid,
		Section:  "forum",
		Item:     sql.NullString{String: "category", Valid: true},
		RuleType: "allow",
		ItemID:   sql.NullInt32{Int32: categoryID, Valid: true},
		ItemRule: sql.NullString{},
		Action:   action,
		Extra:    sql.NullString{},
	})
}

// RevokeForumCategory removes a forum category grant by ID.
func (cd *CoreData) RevokeForumCategory(grantID int32) error {
	if cd.queries == nil {
		return nil
	}
	return cd.queries.AdminDeleteGrant(cd.ctx, grantID)
}

// GrantForumTopic creates a grant for a forum topic.
func (cd *CoreData) GrantForumTopic(topicID int32, uid, rid sql.NullInt32, action string) (int64, error) {
	if cd.queries == nil {
		return 0, nil
	}
	if action == "" {
		action = "see"
	}
	return cd.queries.AdminCreateGrant(cd.ctx, db.AdminCreateGrantParams{
		UserID:   uid,
		RoleID:   rid,
		Section:  "forum",
		Item:     sql.NullString{String: "topic", Valid: true},
		RuleType: "allow",
		ItemID:   sql.NullInt32{Int32: topicID, Valid: true},
		ItemRule: sql.NullString{},
		Action:   action,
		Extra:    sql.NullString{},
	})
}

// RevokeForumTopic removes a forum topic grant by ID.
func (cd *CoreData) RevokeForumTopic(grantID int32) error {
	if cd.queries == nil {
		return nil
	}
	return cd.queries.AdminDeleteGrant(cd.ctx, grantID)
}

// GrantForumThread creates a grant for a forum thread.
func (cd *CoreData) GrantForumThread(threadID int32, uid, rid sql.NullInt32, action string) (int64, error) {
	if cd.queries == nil {
		return 0, nil
	}
	if action == "" {
		action = "view"
	}
	return cd.queries.AdminCreateGrant(cd.ctx, db.AdminCreateGrantParams{
		UserID:   uid,
		RoleID:   rid,
		Section:  consts.PermissionSectionPrivateForumThread.String(),
		Item:     sql.NullString{String: consts.PermissionItemThread.String(), Valid: true},
		RuleType: "allow",
		ItemID:   sql.NullInt32{Int32: threadID, Valid: true},
		ItemRule: sql.NullString{},
		Action:   action,
		Extra:    sql.NullString{},
	})
}

// CopyPrivateTopicGrantsToThread materializes the topic's view and reply grants on a new private thread.
func (cd *CoreData) CopyPrivateThreadGrantsToThread(srcThreadID, dstThreadID int32) error {
	return cd.queries.SystemCopyPrivateThreadGrantsToThread(cd.ctx, db.SystemCopyPrivateThreadGrantsToThreadParams{
		SrcThreadID: sql.NullInt32{Int32: srcThreadID, Valid: true},
		DstThreadID: sql.NullInt32{Int32: dstThreadID, Valid: true},
	})
}

func (cd *CoreData) CopyPrivateTopicGrantsToThread(topicID, threadID int32) error {
	if cd.queries == nil {
		return nil
	}
	return cd.queries.SystemCopyPrivateTopicGrantsToThread(cd.ctx, db.SystemCopyPrivateTopicGrantsToThreadParams{
		ThreadID: threadID,
		TopicID:  topicID,
	})
}

// RevokeForumThread removes a forum thread grant by ID.
func (cd *CoreData) RevokeForumThread(grantID int32) error {
	if cd.queries == nil {
		return nil
	}
	return cd.queries.AdminDeleteGrant(cd.ctx, grantID)
}

var ErrPreferenceNotFound = errors.New("preference not found")

// CheckAutoSubscribePreference resolves the user's auto-subscribe preference.
func CheckAutoSubscribePreference(ctx context.Context, q db.Querier, userID int32) (auto, email bool, err error) {
	if q == nil {
		return true, false, ErrPreferenceNotFound
	}
	pref, err := q.GetPreferenceForLister(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return true, false, ErrPreferenceNotFound // Honor the database default of true for auto_subscribe_replies
		}
		return false, false, err
	}
	if pref == nil {
		return true, false, ErrPreferenceNotFound
	}
	auto = pref.AutoSubscribeReplies
	if pref.Emailforumupdates.Valid {
		email = pref.Emailforumupdates.Bool
	}
	return auto, email, nil
}

// EnsureSubscriptionIdempotent ensures the exact pattern/method exists without blind insertion.
func EnsureSubscriptionIdempotent(ctx context.Context, q db.Querier, userID int32, pattern, method string) error {
	if q == nil || userID == 0 {
		return nil
	}
	ids, err := q.ListSubscribersForPattern(ctx, db.ListSubscribersForPatternParams{Pattern: pattern, Method: method})
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("list subscribers: %w", err)
	}
	for _, id := range ids {
		if id == userID {
			return nil
		}
	}
	return q.InsertSubscription(ctx, db.InsertSubscriptionParams{UsersIdusers: userID, Pattern: pattern, Method: method})
}
