package common

import (
	"context"
	"database/sql"

	"github.com/arran4/goa4web/core/consts"
	"github.com/arran4/goa4web/internal/db"
	"github.com/arran4/goa4web/internal/jobs"
)

func (cd *CoreData) insertComment(ctx context.Context, arg db.CreateCommentInSectionForCommenterParams) (int64, error) {
	var commentID int64
	err := cd.withCommentWork(ctx, cd.recordsCommentWork(consts.PermissionSection(arg.Section)), arg.Text.String, arg.CommenterID, func(q db.Querier) (int64, error) {
		var err error
		commentID, err = insertCommentForCommenter(ctx, q, arg)
		return commentID, err
	})
	if err != nil {
		return 0, err
	}
	return commentID, nil
}

func (cd *CoreData) insertForumReply(ctx context.Context, arg db.CreateCommentInSectionForCommenterParams) (int64, error) {
	if cd.jobService == nil {
		return cd.insertComment(ctx, arg)
	}
	var commentID int64
	err := cd.withCommentWork(ctx, true, arg.Text.String, arg.CommenterID, func(q db.Querier) (int64, error) {
		var err error
		commentID, err = insertCommentForCommenter(ctx, q, arg)
		return commentID, err
	}, func(q db.Querier, id int64) error {
		cID := int32(id)
		return jobs.RecordForumReplyNotification(ctx, q, buildForumReplyActivityID(cID, false, 0), CalculateActivityPosition(cID, 0), cID, arg.CommenterID.Int32)
	})
	if err != nil {
		return 0, err
	}
	return commentID, nil
}

func (cd *CoreData) appendForumReply(ctx context.Context, body string, arg db.AppendCommentInSectionForCommenterParams) (int64, int64, error) {
	if cd.jobService == nil {
		return cd.AppendCommentInSectionWithActivity(ctx, arg)
	}
	var rowsAffected, appendID int64
	actor := sql.NullInt32{Int32: arg.CommenterID, Valid: arg.CommenterID != 0}
	err := cd.withCommentWork(ctx, true, body, actor, func(q db.Querier) (int64, error) {
		var err error
		rowsAffected, appendID, err = db.AppendCommentAndRecordActivity(ctx, q, arg)
		if err != nil || rowsAffected == 0 {
			return 0, err
		}
		return int64(arg.CommentID), nil
	}, func(q db.Querier, _ int64) error {
		return jobs.RecordForumReplyNotification(ctx, q, buildForumReplyActivityID(arg.CommentID, true, appendID), CalculateActivityPosition(arg.CommentID, appendID), arg.CommentID, arg.CommenterID)
	})
	if err != nil {
		return 0, 0, err
	}
	return rowsAffected, appendID, nil
}
