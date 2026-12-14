package db

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"sync"
	"time"
)

// FakeSQLResult implements sql.Result for tests.
type FakeSQLResult struct {
	LastInsertIDValue int64
	RowsAffectedValue int64
}

func (r FakeSQLResult) LastInsertId() (int64, error) {
	return r.LastInsertIDValue, nil
}

func (r FakeSQLResult) RowsAffected() (int64, error) {
	return r.RowsAffectedValue, nil
}

// QuerierStub records calls for selective db.Querier methods in tests.
type QuerierStub struct {
	SystemQueueForumReplyEmailActivityCalls []SystemQueueForumReplyEmailActivityParams
	SystemQueueForumReplyEmailActivityFn    func(context.Context, SystemQueueForumReplyEmailActivityParams) error
	SystemCapturePendingActionFn            func(ctx context.Context, arg SystemCapturePendingActionParams) (int64, error)
	SystemConsumePendingActionFn            func(ctx context.Context, id string) (int64, error)
	SystemDeleteExpiredPendingActionsFn     func(ctx context.Context) (int64, error)
	SystemGetPendingActionFn                func(ctx context.Context, id string) (*PendingAction, error)
	SystemInsertPendingActionFn             func(ctx context.Context, arg SystemInsertPendingActionParams) error
	SystemGetSessionByIDFn                  func(ctx context.Context, sessionID string) (*SystemGetSessionByIDRow, error)

	AppendCommentInSectionForCommenterFn   func(context.Context, AppendCommentInSectionForCommenterParams) (int64, error)
	SystemHasOtherUserReadItemAtOrBeyondFn func(context.Context, SystemHasOtherUserReadItemAtOrBeyondParams) (bool, error)

	CreateAPIKeyStub                func(ctx context.Context, arg CreateAPIKeyParams) (int64, error)
	SystemGetActiveAPIKeyByHashStub func(ctx context.Context, apiKey string) (*ApiKey, error)
	ListAPIKeysByUserStub           func(ctx context.Context, usersIdusers int32) ([]*ApiKey, error)
	UpdateAPIKeyLastUsedStub        func(ctx context.Context, id int32) error
	RevokeAPIKeyStub                func(ctx context.Context, arg RevokeAPIKeyParams) error
	InsertPasskeyStub               func(ctx context.Context, arg InsertPasskeyParams) error
	UpdatePasskeyAfterLoginStub     func(ctx context.Context, arg UpdatePasskeyAfterLoginParams) error

	ListVisibleNotificationEntriesForListerFn func(context.Context, ListVisibleNotificationEntriesForListerParams) ([]*ListVisibleNotificationEntriesForListerRow, error)
	SystemCountDigestDeliveryMembersFn        func(context.Context, int32) (int64, error)
	SystemDiscardQueuedDigestFn               func(context.Context, int32) error

	Querier
	mu sync.Mutex

	AdminListGrantsByThreadIDCalls   []sql.NullInt32
	AdminListGrantsByThreadIDReturns []*AdminListGrantsByThreadIDRow
	AdminListGrantsByThreadIDErr     error
	AdminListGrantsByThreadIDFn      func(context.Context, sql.NullInt32) ([]*AdminListGrantsByThreadIDRow, error)

	AdminCountSentEmailsCalls   []AdminCountSentEmailsParams
	AdminCountSentEmailsReturns int64
	AdminCountSentEmailsErr     error
	AdminCountSentEmailsFn      func(context.Context, AdminCountSentEmailsParams) (int64, error)

	AdminCountUnsentPendingEmailsCalls   []AdminCountUnsentPendingEmailsParams
	AdminCountUnsentPendingEmailsReturns int64
	AdminCountUnsentPendingEmailsErr     error
	AdminCountUnsentPendingEmailsFn      func(context.Context, AdminCountUnsentPendingEmailsParams) (int64, error)

	AdminListUnsentPendingEmailsCalls   []AdminListUnsentPendingEmailsParams
	AdminListUnsentPendingEmailsReturns []*AdminListUnsentPendingEmailsRow
	AdminListUnsentPendingEmailsErr     error
	AdminListUnsentPendingEmailsFn      func(context.Context, AdminListUnsentPendingEmailsParams) ([]*AdminListUnsentPendingEmailsRow, error)

	AdminListSentEmailsCalls   []AdminListSentEmailsParams
	AdminListSentEmailsReturns []*AdminListSentEmailsRow
	AdminListSentEmailsErr     error
	AdminListSentEmailsFn      func(context.Context, AdminListSentEmailsParams) ([]*AdminListSentEmailsRow, error)

	AdminCountAllImagePostsCalls   int
	AdminCountAllImagePostsReturns int64
	AdminCountAllImagePostsErr     error
	AdminCountAllImagePostsFn      func(context.Context) (int64, error)

	AdminListAllImagePostsCalls   []AdminListAllImagePostsParams
	AdminListAllImagePostsReturns []*AdminListAllImagePostsRow
	AdminListAllImagePostsErr     error
	AdminListAllImagePostsFn      func(context.Context, AdminListAllImagePostsParams) ([]*AdminListAllImagePostsRow, error)

	GetImagePostInfoByPathCalls []GetImagePostInfoByPathParams
	GetImagePostInfoByPathRow   *GetImagePostInfoByPathRow
	GetImagePostInfoByPathErr   error
	GetImagePostInfoByPathFn    func(context.Context, GetImagePostInfoByPathParams) (*GetImagePostInfoByPathRow, error)

	AdminScrubCommentCalls []AdminScrubCommentParams
	AdminScrubCommentErr   error
	AdminScrubCommentFn    func(context.Context, AdminScrubCommentParams) error

	AdminUpdateCommentTextCalls []AdminUpdateCommentTextParams
	AdminUpdateCommentTextErr   error
	AdminUpdateCommentTextFn    func(context.Context, AdminUpdateCommentTextParams) error

	AdminArchiveCommentCalls []AdminArchiveCommentParams
	AdminArchiveCommentErr   error
	AdminArchiveCommentFn    func(context.Context, AdminArchiveCommentParams) error

	AdminIsCommentDeactivatedCalls   []int32
	AdminIsCommentDeactivatedReturns bool
	AdminIsCommentDeactivatedErr     error
	AdminIsCommentDeactivatedFn      func(context.Context, int32) (bool, error)

	AdminRestoreCommentCalls []AdminRestoreCommentParams
	AdminRestoreCommentErr   error
	AdminRestoreCommentFn    func(context.Context, AdminRestoreCommentParams) error

	AdminListDeactivatedCommentsCalls   []AdminListDeactivatedCommentsParams
	AdminListDeactivatedCommentsReturns []*AdminListDeactivatedCommentsRow
	AdminListDeactivatedCommentsErr     error
	AdminListDeactivatedCommentsFn      func(context.Context, AdminListDeactivatedCommentsParams) ([]*AdminListDeactivatedCommentsRow, error)

	AdminMarkCommentRestoredCalls []int32
	AdminMarkCommentRestoredErr   error
	AdminMarkCommentRestoredFn    func(context.Context, int32) error

	AdminListSentEmailIDsCalls   []AdminListSentEmailIDsParams
	AdminListSentEmailIDsReturns []int32
	AdminListSentEmailIDsErr     error
	AdminListSentEmailIDsFn      func(context.Context, AdminListSentEmailIDsParams) ([]int32, error)

	AdminListRequestCommentsCalls   []int32
	AdminListRequestCommentsReturns []*AdminRequestComment
	AdminListRequestCommentsErr     error
	AdminListRequestCommentsFn      func(context.Context, int32) ([]*AdminRequestComment, error)

	AdminGetRequestByIDCalls   []int32
	AdminGetRequestByIDReturns *AdminRequestQueue
	AdminGetRequestByIDErr     error
	AdminGetRequestByIDFn      func(context.Context, int32) (*AdminRequestQueue, error)

	AdminListFailedEmailIDsCalls   []AdminListFailedEmailIDsParams
	AdminListFailedEmailIDsReturns []int32
	AdminListFailedEmailIDsErr     error
	AdminListFailedEmailIDsFn      func(context.Context, AdminListFailedEmailIDsParams) ([]int32, error)

	AdminListAllCommentsWithThreadInfoCalls   []AdminListAllCommentsWithThreadInfoParams
	AdminListAllCommentsWithThreadInfoReturns []*AdminListAllCommentsWithThreadInfoRow
	AdminListAllCommentsWithThreadInfoErr     error
	AdminListAllCommentsWithThreadInfoFn      func(context.Context, AdminListAllCommentsWithThreadInfoParams) ([]*AdminListAllCommentsWithThreadInfoRow, error)

	AdminGetAllWritingsByAuthorCalls   []int32
	AdminGetAllWritingsByAuthorReturns []*AdminGetAllWritingsByAuthorRow
	AdminGetAllWritingsByAuthorErr     error
	AdminGetAllWritingsByAuthorFn      func(context.Context, int32) ([]*AdminGetAllWritingsByAuthorRow, error)

	AdminGetUserEmailByIDCalls   []int32
	AdminGetUserEmailByIDReturns *UserEmail
	AdminGetUserEmailByIDErr     error
	AdminGetUserEmailByIDFn      func(context.Context, int32) (*UserEmail, error)

	InsertUserEmailCalls []InsertUserEmailParams
	InsertUserEmailErr   error
	InsertUserEmailFn    func(context.Context, InsertUserEmailParams) error

	AdminDeleteUserEmailCalls []int32
	AdminDeleteUserEmailErr   error
	AdminDeleteUserEmailFn    func(context.Context, int32) error

	AdminUpdateUserEmailDetailsCalls []AdminUpdateUserEmailDetailsParams
	AdminUpdateUserEmailDetailsErr   error
	AdminUpdateUserEmailDetailsFn    func(context.Context, AdminUpdateUserEmailDetailsParams) error

	SystemUpdateVerificationCodeCalls []SystemUpdateVerificationCodeParams
	SystemUpdateVerificationCodeErr   error
	SystemUpdateVerificationCodeFn    func(context.Context, SystemUpdateVerificationCodeParams) error

	AdminListRecentNotificationsCalls   []int32
	AdminListRecentNotificationsReturns []*Notification
	AdminListRecentNotificationsErr     error
	AdminListRecentNotificationsFn      func(context.Context, int32) ([]*Notification, error)

	AdminListAnnouncementsWithNewsCalls   int
	AdminListAnnouncementsWithNewsReturns []*AdminListAnnouncementsWithNewsRow
	AdminListAnnouncementsWithNewsErr     error
	AdminListAnnouncementsWithNewsFn      func(context.Context) ([]*AdminListAnnouncementsWithNewsRow, error)

	ListBannedIpsCalls   int
	ListBannedIpsReturns []*BannedIp
	ListBannedIpsErr     error
	ListBannedIpsFn      func(context.Context) ([]*BannedIp, error)

	GetAllAnsweredFAQWithFAQCategoriesForUserCalls   []GetAllAnsweredFAQWithFAQCategoriesForUserParams
	GetAllAnsweredFAQWithFAQCategoriesForUserReturns []*GetAllAnsweredFAQWithFAQCategoriesForUserRow
	GetAllAnsweredFAQWithFAQCategoriesForUserErr     error
	GetAllAnsweredFAQWithFAQCategoriesForUserFn      func(context.Context, GetAllAnsweredFAQWithFAQCategoriesForUserParams) ([]*GetAllAnsweredFAQWithFAQCategoriesForUserRow, error)

	ListActiveBansReturns               []*BannedIp
	ListActiveBansErr                   error
	ListActiveBansCalls                 int
	ContentLabelStatus                  map[string]map[int32]map[string]struct{}
	ContentPrivateLabels                map[string]map[int32]map[int32]map[string]bool
	ContentPublicLabels                 map[string]map[int32]map[string]struct{}
	AddContentLabelStatusErr            error
	AddContentLabelStatusCalls          []AddContentLabelStatusParams
	AddContentPrivateLabelErr           error
	AddContentPrivateLabelCalls         []AddContentPrivateLabelParams
	AddContentPrivateLabelFn            func(context.Context, AddContentPrivateLabelParams) error
	AddContentPrivateLabelIgnoreLabels  map[string]bool
	AddContentPublicLabelErr            error
	AddContentPublicLabelCalls          []AddContentPublicLabelParams
	ListContentLabelStatusErr           error
	ListContentLabelStatusCalls         []ListContentLabelStatusParams
	ListContentLabelStatusReturns       []*ListContentLabelStatusRow
	ListContentPublicLabelsErr          error
	ListContentPublicLabelsCalls        []ListContentPublicLabelsParams
	ListContentPublicLabelsReturns      []*ListContentPublicLabelsRow
	ListContentPublicLabelsFn           func(ListContentPublicLabelsParams) ([]*ListContentPublicLabelsRow, error)
	RemoveContentLabelStatusErr         error
	RemoveContentLabelStatusCalls       []RemoveContentLabelStatusParams
	RemoveContentPrivateLabelErr        error
	RemoveContentPrivateLabelCalls      []RemoveContentPrivateLabelParams
	RemoveContentPublicLabelErr         error
	RemoveContentPublicLabelCalls       []RemoveContentPublicLabelParams
	SystemClearContentPrivateLabelErr   error
	SystemClearContentPrivateLabelCalls []SystemClearContentPrivateLabelParams

	ClearUnreadContentPrivateLabelExceptUserErr   error
	ClearUnreadContentPrivateLabelExceptUserCalls []ClearUnreadContentPrivateLabelExceptUserParams
	ClearUnreadContentPrivateLabelExceptUserFn    func(context.Context, ClearUnreadContentPrivateLabelExceptUserParams) error

	SystemGetUserByIDRow   *SystemGetUserByIDRow
	SystemGetUserByIDErr   error
	SystemGetUserByIDCalls []int32

	SystemGetUsersByIDsCalls   [][]int32
	SystemGetUsersByIDsReturns []*SystemGetUsersByIDsRow
	SystemGetUsersByIDsErr     error
	SystemGetUsersByIDsFn      func(context.Context, []int32) ([]*SystemGetUsersByIDsRow, error)

	SystemGetUserByEmailRow   *SystemGetUserByEmailRow
	SystemGetUserByEmailErr   error
	SystemGetUserByEmailCalls []string
	SystemGetUserByEmailFn    func(context.Context, string) (*SystemGetUserByEmailRow, error)

	GetUserEmailByEmailRow   *UserEmail
	GetUserEmailByEmailErr   error
	GetUserEmailByEmailCalls []string
	GetUserEmailByEmailFn    func(context.Context, string) (*UserEmail, error)

	SystemGetUserByUsernameRow   *SystemGetUserByUsernameRow
	SystemGetUserByUsernameErr   error
	SystemGetUserByUsernameCalls []sql.NullString
	SystemGetUserByUsernameFn    func(context.Context, sql.NullString) (*SystemGetUserByUsernameRow, error)

	SystemGetLastNotificationForRecipientByMessageRow   *Notification
	SystemGetLastNotificationForRecipientByMessageErr   error
	SystemGetLastNotificationForRecipientByMessageCalls []SystemGetLastNotificationForRecipientByMessageParams

	SystemCreateNotificationErr                     error
	SystemCreateNotificationCalls                   []SystemCreateNotificationParams
	SystemRecordAdminJobFailureNotificationCalls    []SystemRecordAdminJobFailureNotificationParams
	SystemSummarizeAdminJobFailureNotificationCalls []SystemSummarizeAdminJobFailureNotificationParams
	SystemCreateNotificationForActivityErr          error
	SystemCreateNotificationForActivityCalls        []SystemCreateNotificationForActivityParams
	SystemAcknowledgeNotificationsForResourceErr    error
	SystemAcknowledgeNotificationsForResourceCalls  []SystemAcknowledgeNotificationsForResourceParams
	SystemAcknowledgeNotificationsForResourceFn     func(context.Context, SystemAcknowledgeNotificationsForResourceParams) error

	GetContentReadMarkerCalls []GetContentReadMarkerParams
	GetContentReadMarkerRow   *GetContentReadMarkerRow
	GetContentReadMarkerErr   error
	GetContentReadMarkerFn    func(context.Context, GetContentReadMarkerParams) (*GetContentReadMarkerRow, error)

	SystemCreateCommentAppendCalls   []SystemCreateCommentAppendParams
	SystemCreateCommentAppendReturns int64
	SystemCreateCommentAppendErr     error
	SystemCreateCommentAppendFn      func(context.Context, SystemCreateCommentAppendParams) (int64, error)
	nextCommentAppendID              int64

	SystemListCommentAppendsByCommentIDCalls   []int32
	SystemListCommentAppendsByCommentIDReturns []*CommentAppend
	SystemListCommentAppendsByCommentIDErr     error
	SystemListCommentAppendsByCommentIDFn      func(context.Context, int32) ([]*CommentAppend, error)

	SystemCreateThreadCalls                    []int32
	SystemCreateThreadReturns                  int64
	SystemCreateThreadErr                      error
	SystemCreateThreadFn                       func(context.Context, int32) (int64, error)
	SystemCreateReplyThreadCalls               []SystemCreateReplyThreadParams
	SystemCreateReplyThreadReturns             int64
	SystemCreateReplyThreadErr                 error
	SystemCreateReplyThreadFn                  func(context.Context, SystemCreateReplyThreadParams) (int64, error)
	SystemDeleteUninitializedThreadCalls       []int32
	SystemDeleteUninitializedThreadErr         error
	SystemDeleteUninitializedThreadFn          func(context.Context, int32) error
	SystemCopyPrivateTopicGrantsToThreadCalls  []SystemCopyPrivateTopicGrantsToThreadParams
	SystemCopyPrivateTopicGrantsToThreadErr    error
	SystemCopyPrivateTopicGrantsToThreadFn     func(context.Context, SystemCopyPrivateTopicGrantsToThreadParams) error
	SystemCopyPrivateThreadGrantsToThreadCalls []SystemCopyPrivateThreadGrantsToThreadParams
	SystemCopyPrivateThreadGrantsToThreadErr   error
	SystemCopyPrivateThreadGrantsToThreadFn    func(context.Context, SystemCopyPrivateThreadGrantsToThreadParams) error

	GetReplyThreadsForListerCalls   []GetReplyThreadsForListerParams
	GetReplyThreadsForListerReturns []*GetReplyThreadsForListerRow
	GetReplyThreadsForListerErr     error
	GetReplyThreadsForListerFn      func(context.Context, GetReplyThreadsForListerParams) ([]*GetReplyThreadsForListerRow, error)

	SystemGetForumTopicByTitleCalls   []sql.NullString
	SystemGetForumTopicByTitleReturns *Forumtopic
	SystemGetForumTopicByTitleErr     error
	SystemGetForumTopicByTitleFn      func(context.Context, sql.NullString) (*Forumtopic, error)

	CreateForumTopicForPosterCalls   []CreateForumTopicForPosterParams
	CreateForumTopicForPosterReturns int64
	CreateForumTopicForPosterErr     error
	CreateForumTopicForPosterFn      func(context.Context, CreateForumTopicForPosterParams) (int64, error)

	SystemAssignWritingThreadIDCalls []SystemAssignWritingThreadIDParams
	SystemAssignWritingThreadIDErr   error
	SystemAssignWritingThreadIDFn    func(context.Context, SystemAssignWritingThreadIDParams) error

	SystemInsertDeadLetterCalls int

	SystemGetDeadLetterCalls   []int32
	SystemGetDeadLetterReturns *DeadLetter
	SystemGetDeadLetterErr     error
	SystemGetDeadLetterFn      func(context.Context, int32) (*DeadLetter, error)

	SystemUpdateDeadLetterCalls []SystemUpdateDeadLetterParams
	SystemUpdateDeadLetterErr   error
	SystemUpdateDeadLetterFn    func(context.Context, SystemUpdateDeadLetterParams) error

	InsertPendingEmailErr   error
	InsertPendingEmailCalls []InsertPendingEmailParams

	AdminListAdministratorEmailsErr     error
	AdminListAdministratorEmailsReturns []string
	AdminListAdministratorEmailsCalls   int

	AdminListUserEmailsReturns []*UserEmail
	AdminListUserEmailsErr     error
	AdminListUserEmailsCalls   []int32

	AdminGetImagePostRow   *AdminGetImagePostRow
	AdminGetImagePostErr   error
	AdminGetImagePostCalls []int32
	AdminGetImagePostFn    func(context.Context, int32) (*AdminGetImagePostRow, error)

	AdminGetExternalLinkByCacheIDCalls   []AdminGetExternalLinkByCacheIDParams
	AdminGetExternalLinkByCacheIDReturns *ExternalLink
	AdminGetExternalLinkByCacheIDErr     error
	AdminGetExternalLinkByCacheIDFn      func(context.Context, AdminGetExternalLinkByCacheIDParams) (*ExternalLink, error)

	AdminApproveImagePostCalls []int32
	AdminApproveImagePostErr   error
	AdminApproveImagePostFn    func(context.Context, int32) error

	AdminUserPostCountsByIDReturns *AdminUserPostCountsByIDRow
	AdminUserPostCountsByIDErr     error
	AdminUserPostCountsByIDCalls   []int32

	GetBookmarksForUserReturns *GetBookmarksForUserRow
	GetBookmarksForUserErr     error
	GetBookmarksForUserCalls   []int32

	ListGrantsByUserIDReturns []*Grant
	ListGrantsByUserIDErr     error
	ListGrantsByUserIDCalls   []sql.NullInt32

	AdminListGrantsByRoleIDReturns []*Grant
	AdminListGrantsByRoleIDErr     error
	AdminListGrantsByRoleIDCalls   []sql.NullInt32
	AdminListGrantsByRoleIDFn      func(context.Context, sql.NullInt32) ([]*Grant, error)

	GetRoleByNameReturns *Role
	GetRoleByNameErr     error
	GetRoleByNameCalls   []string
	GetRoleByNameFn      func(context.Context, string) (*Role, error)

	SystemListLanguagesReturns []*Language
	SystemListLanguagesErr     error
	SystemListLanguagesCalls   int
	SystemListLanguagesFn      func(context.Context) ([]*Language, error)

	AdminInsertBannedIpCalls []AdminInsertBannedIpParams
	AdminInsertBannedIpErr   error
	AdminInsertBannedIpFn    func(context.Context, AdminInsertBannedIpParams) error

	InsertPasswordCalls []InsertPasswordParams
	InsertPasswordErr   error
	InsertPasswordFn    func(context.Context, InsertPasswordParams) error

	SystemDeletePasswordResetsByUserCalls  []int32
	SystemDeletePasswordResetsByUserErr    error
	SystemDeletePasswordResetsByUserResult sql.Result
	SystemDeletePasswordResetsByUserFn     func(context.Context, int32) (sql.Result, error)

	AdminCountPasswordResetsCalls   []AdminCountPasswordResetsParams
	AdminCountPasswordResetsReturns int64
	AdminCountPasswordResetsErr     error
	AdminCountPasswordResetsFn      func(context.Context, AdminCountPasswordResetsParams) (int64, error)

	AdminCountPendingPasswordResetsByUserCalls   int
	AdminCountPendingPasswordResetsByUserReturns []*AdminCountPendingPasswordResetsByUserRow
	AdminCountPendingPasswordResetsByUserErr     error
	AdminCountPendingPasswordResetsByUserFn      func(context.Context) ([]*AdminCountPendingPasswordResetsByUserRow, error)

	AdminGetPasswordResetByIDCalls   []int32
	AdminGetPasswordResetByIDReturns *PendingPassword
	AdminGetPasswordResetByIDErr     error
	AdminGetPasswordResetByIDFn      func(context.Context, int32) (*PendingPassword, error)

	AdminListPasswordResetsCalls   []AdminListPasswordResetsParams
	AdminListPasswordResetsReturns []*AdminListPasswordResetsRow
	AdminListPasswordResetsErr     error
	AdminListPasswordResetsFn      func(context.Context, AdminListPasswordResetsParams) ([]*AdminListPasswordResetsRow, error)

	DeletePendingPasswordCalls []int32
	DeletePendingPasswordErr   error
	DeletePendingPasswordFn    func(context.Context, int32) error

	GetPasswordResetByCodeCalls   []GetPasswordResetByCodeParams
	GetPasswordResetByCodeReturns *PendingPassword
	GetPasswordResetByCodeErr     error
	GetPasswordResetByCodeFn      func(context.Context, GetPasswordResetByCodeParams) (*PendingPassword, error)

	AdminPromoteAnnouncementCalls []int32
	AdminPromoteAnnouncementErr   error
	AdminPromoteAnnouncementFn    func(context.Context, int32) error

	AdminDemoteAnnouncementCalls []int32
	AdminDemoteAnnouncementErr   error
	AdminDemoteAnnouncementFn    func(context.Context, int32) error

	AdminDeleteForumThreadCalls []int32
	AdminDeleteForumThreadErr   error
	AdminDeleteForumThreadFn    func(context.Context, int32) error

	AdminCancelBannedIpCalls      []string
	AdminCancelBannedIpErr        error
	AdminCancelBannedIpFn         func(context.Context, string) error
	GetPendingPasswordCalls       []int32
	GetPendingPasswordReturns     *PendingPassword
	GetPendingPasswordErr         error
	GetPendingPasswordFn          func(context.Context, int32) (*PendingPassword, error)
	GetPendingPasswordByCodeCalls []string
	GetPendingPasswordByCodeRow   *PendingPassword
	GetPendingPasswordByCodeErr   error
	GetPendingPasswordByCodeFn    func(context.Context, string) (*PendingPassword, error)
	GetPasswordResetByUserCalls   []GetPasswordResetByUserParams
	GetPasswordResetByUserReturns *PendingPassword
	GetPasswordResetByUserErr     error
	GetPasswordResetByUserFn      func(context.Context, GetPasswordResetByUserParams) (*PendingPassword, error)

	CreatePasswordResetForUserCalls []CreatePasswordResetForUserParams
	CreatePasswordResetForUserErr   error
	CreatePasswordResetForUserFn    func(context.Context, CreatePasswordResetForUserParams) error

	SystemDeletePasswordResetCalls []int32
	SystemDeletePasswordResetErr   error
	SystemDeletePasswordResetFn    func(context.Context, int32) error

	SystemMarkPasswordResetVerifiedCalls []int32
	SystemMarkPasswordResetVerifiedErr   error
	SystemMarkPasswordResetVerifiedFn    func(context.Context, int32) error

	SystemPurgePasswordResetsBeforeCalls  []time.Time
	SystemPurgePasswordResetsBeforeResult sql.Result
	SystemPurgePasswordResetsBeforeErr    error
	SystemPurgePasswordResetsBeforeFn     func(context.Context, time.Time) (sql.Result, error)

	AdminInsertRequestQueueCalls   []AdminInsertRequestQueueParams
	AdminInsertRequestQueueReturns sql.Result
	AdminInsertRequestQueueErr     error
	AdminInsertRequestQueueFn      func(context.Context, AdminInsertRequestQueueParams) (sql.Result, error)

	UpdateExternalLinkMetadataCalls []UpdateExternalLinkMetadataParams
	UpdateExternalLinkMetadataErr   error
	UpdateExternalLinkMetadataFn    func(context.Context, UpdateExternalLinkMetadataParams) error

	CreateExternalLinkCalls   []string
	CreateExternalLinkReturns sql.Result
	CreateExternalLinkErr     error
	CreateExternalLinkFn      func(context.Context, string) (sql.Result, error)

	GetExternalLinkCalls   []string
	GetExternalLinkReturns *ExternalLink
	GetExternalLinkErr     error
	GetExternalLinkFn      func(context.Context, string) (*ExternalLink, error)

	GetExternalLinkByIDCalls   []int32
	GetExternalLinkByIDReturns *ExternalLink
	GetExternalLinkByIDErr     error
	GetExternalLinkByIDFn      func(context.Context, int32) (*ExternalLink, error)

	SystemRegisterExternalLinkClickCalls []string
	SystemRegisterExternalLinkClickErr   error
	SystemRegisterExternalLinkClickFn    func(context.Context, string) error

	UpdateExternalLinkImageCacheCalls []UpdateExternalLinkImageCacheParams
	UpdateExternalLinkImageCacheErr   error
	UpdateExternalLinkImageCacheFn    func(context.Context, UpdateExternalLinkImageCacheParams) error

	GetImageCacheEntryCalls   []string
	GetImageCacheEntryReturns *ImageCacheEntry
	GetImageCacheEntryErr     error
	GetImageCacheEntryFn      func(context.Context, string) (*ImageCacheEntry, error)

	CreatePendingImageCacheEntryCalls []CreatePendingImageCacheEntryParams
	CreatePendingImageCacheEntryErr   error
	CreatePendingImageCacheEntryFn    func(context.Context, CreatePendingImageCacheEntryParams) error

	UpsertImageCacheEntryCalls []UpsertImageCacheEntryParams
	UpsertImageCacheEntryErr   error
	UpsertImageCacheEntryFn    func(context.Context, UpsertImageCacheEntryParams) error

	RecordImageCacheFetchFailureCalls []RecordImageCacheFetchFailureParams
	RecordImageCacheFetchFailureErr   error
	RecordImageCacheFetchFailureFn    func(context.Context, RecordImageCacheFetchFailureParams) error

	TouchImageCacheEntryCalls []TouchImageCacheEntryParams
	TouchImageCacheEntryErr   error
	TouchImageCacheEntryFn    func(context.Context, TouchImageCacheEntryParams) error

	DeleteImageCacheEntryCalls []string
	DeleteImageCacheEntryErr   error
	DeleteImageCacheEntryFn    func(context.Context, string) error

	ListExpiredExternalImageCacheEntriesCalls   []ListExpiredExternalImageCacheEntriesParams
	ListExpiredExternalImageCacheEntriesReturns []*ImageCacheEntry
	ListExpiredExternalImageCacheEntriesErr     error
	ListExpiredExternalImageCacheEntriesFn      func(context.Context, ListExpiredExternalImageCacheEntriesParams) ([]*ImageCacheEntry, error)

	ListOldestUsedImageCacheEntriesCalls   []int32
	ListOldestUsedImageCacheEntriesReturns []*ImageCacheEntry
	ListOldestUsedImageCacheEntriesErr     error
	ListOldestUsedImageCacheEntriesFn      func(context.Context, int32) ([]*ImageCacheEntry, error)

	AdminInsertRequestCommentCalls []AdminInsertRequestCommentParams
	AdminInsertRequestCommentErr   error
	AdminInsertRequestCommentFn    func(context.Context, AdminInsertRequestCommentParams) error

	InsertAdminUserCommentCalls []InsertAdminUserCommentParams
	InsertAdminUserCommentErr   error
	InsertAdminUserCommentFn    func(context.Context, InsertAdminUserCommentParams) error

	SystemGetLoginRow   *SystemGetLoginRow
	SystemGetLoginErr   error
	SystemGetLoginCalls []sql.NullString
	SystemGetLoginFn    func(context.Context, sql.NullString) (*SystemGetLoginRow, error)

	SystemListVerifiedEmailsByUserIDReturn []*UserEmail
	SystemListVerifiedEmailsByUserIDErr    error
	SystemListVerifiedEmailsByUserIDCalls  []int32
	SystemListVerifiedEmailsByUserIDFn     func(context.Context, int32) ([]*UserEmail, error)

	SystemRebuildForumTopicMetaByIDCalls []int32
	SystemRebuildForumTopicMetaByIDErr   error
	SystemRebuildForumTopicMetaByIDFn    func(context.Context, int32) error

	GetLoginRoleForUserReturns int32
	GetLoginRoleForUserErr     error
	GetLoginRoleForUserCalls   []int32
	GetLoginRoleForUserFn      func(context.Context, int32) (int32, error)

	SystemListPendingEmailsCalls  []SystemListPendingEmailsParams
	SystemListPendingEmailsReturn []*SystemListPendingEmailsRow
	SystemListPendingEmailsErr    error
	SystemListPendingEmailsFn     func(context.Context, SystemListPendingEmailsParams) ([]*SystemListPendingEmailsRow, error)

	SystemMarkPendingEmailSentCalls []int32
	SystemMarkPendingEmailSentErr   error
	SystemMarkPendingEmailSentFn    func(context.Context, int32) error

	SystemAcknowledgeDigestNotificationsForPendingEmailCalls []int32
	SystemAcknowledgeDigestNotificationsForPendingEmailErr   error
	SystemAcknowledgeDigestNotificationsForPendingEmailFn    func(context.Context, int32) error

	SystemMarkDigestDeliveryAcknowledgedForPendingEmailCalls []int32
	SystemMarkDigestDeliveryAcknowledgedForPendingEmailErr   error
	SystemMarkDigestDeliveryAcknowledgedForPendingEmailFn    func(context.Context, int32) error

	SystemIncrementPendingEmailErrorCalls []int32
	SystemIncrementPendingEmailErrorErr   error
	SystemIncrementPendingEmailErrorFn    func(context.Context, int32) error

	GetPendingEmailErrorCountCalls   []int32
	GetPendingEmailErrorCountReturns int32
	GetPendingEmailErrorCountErr     error
	GetPendingEmailErrorCountFn      func(context.Context, int32) (int32, error)

	ListGrantsExtendedReturns []*ListGrantsExtendedRow
	ListGrantsExtendedErr     error
	ListGrantsExtendedCalls   []ListGrantsExtendedParams
	ListGrantsExtendedFn      func(context.Context, ListGrantsExtendedParams) ([]*ListGrantsExtendedRow, error)

	SearchGrantsReturns []*SearchGrantsRow
	SearchGrantsErr     error
	SearchGrantsCalls   []SearchGrantsParams
	SearchGrantsFn      func(context.Context, SearchGrantsParams) ([]*SearchGrantsRow, error)

	AdminDeletePendingEmailCalls []int32
	AdminDeletePendingEmailErr   error
	AdminDeletePendingEmailFn    func(context.Context, int32) error

	ListAdminUserCommentsReturns []*AdminUserComment
	ListAdminUserCommentsErr     error
	ListAdminUserCommentsCalls   []int32

	ListContentPrivateLabelsReturns []*ListContentPrivateLabelsRow
	ListContentPrivateLabelsErr     error
	ListContentPrivateLabelsCalls   []ListContentPrivateLabelsParams
	ListContentPrivateLabelsFn      func(ListContentPrivateLabelsParams) ([]*ListContentPrivateLabelsRow, error)

	ListSubscriptionsByUserReturns []*ListSubscriptionsByUserRow
	ListSubscriptionsByUserErr     error
	ListSubscriptionsByUserCalls   []int32

	SystemGetTemplateOverrideReturns string
	SystemGetTemplateOverrideErr     error
	SystemGetTemplateOverrideCalls   []string
	SystemGetTemplateOverrideSeq     []string
	systemGetTemplateOverrideIdx     int
	SystemGetTemplateOverrideFn      func(context.Context, string) (string, error)

	AdminSetTemplateOverrideCalls []AdminSetTemplateOverrideParams
	AdminSetTemplateOverrideErr   error

	ListSubscribersForPatternsParams []ListSubscribersForPatternsParams
	ListSubscribersForPatternsReturn map[string][]int32
	ListSubscribersForPatternsFn     func(context.Context, ListSubscribersForPatternsParams) ([]int32, error)

	GetPreferenceForListerParams []int32
	GetPreferenceForListerReturn map[int32]*Preference
	GetPreferenceForListerFn     func(context.Context, int32) (*Preference, error)

	InsertSubscriptionParams []InsertSubscriptionParams
	DeleteSubscriptionParams []DeleteSubscriptionForSubscriberParams
	DeleteSubscriptionErr    error

	SystemInsertLoginAttemptCalls []SystemInsertLoginAttemptParams
	SystemInsertLoginAttemptErr   error
	SystemInsertLoginAttemptFn    func(context.Context, SystemInsertLoginAttemptParams) error

	SystemCountRecentLoginAttemptsCalls   []SystemCountRecentLoginAttemptsParams
	SystemCountRecentLoginAttemptsReturns int64
	SystemCountRecentLoginAttemptsErr     error
	SystemCountRecentLoginAttemptsFn      func(context.Context, SystemCountRecentLoginAttemptsParams) (int64, error)

	SystemInsertUserCalls   []sql.NullString
	SystemInsertUserReturns int64
	SystemInsertUserErr     error
	SystemInsertUserFn      func(context.Context, sql.NullString) (int64, error)

	SystemCreateUserRoleCalls []SystemCreateUserRoleParams
	SystemCreateUserRoleErr   error
	SystemCreateUserRoleFn    func(context.Context, SystemCreateUserRoleParams) error

	GetNotificationForListerCalls   []GetNotificationForListerParams
	GetNotificationForListerReturns *Notification
	GetNotificationForListerErr     error
	GetNotificationForListerFn      func(context.Context, GetNotificationForListerParams) (*Notification, error)

	ListUnreadNotificationsForListerCalls   []ListUnreadNotificationsForListerParams
	ListUnreadNotificationsForListerReturns []*Notification
	ListUnreadNotificationsForListerErr     error
	ListUnreadNotificationsForListerFn      func(context.Context, ListUnreadNotificationsForListerParams) ([]*Notification, error)

	SetNotificationReadForListerCalls []SetNotificationReadForListerParams
	SetNotificationReadForListerErr   error
	SetNotificationReadForListerFn    func(context.Context, SetNotificationReadForListerParams) error

	SetNotificationPriorityForListerCalls []SetNotificationPriorityForListerParams
	SetNotificationPriorityForListerErr   error
	SetNotificationPriorityForListerFn    func(context.Context, SetNotificationPriorityForListerParams) error

	GetMaxNotificationPriorityCalls   []int32
	GetMaxNotificationPriorityReturns any
	GetMaxNotificationPriorityErr     error
	GetMaxNotificationPriorityFn      func(context.Context, int32) (any, error)

	InsertPreferenceForListerCalls []InsertPreferenceForListerParams
	InsertPreferenceForListerErr   error
	InsertPreferenceForListerFn    func(context.Context, InsertPreferenceForListerParams) error

	UpdateCustomCssForListerCalls []UpdateCustomCssForListerParams
	UpdateCustomCssForListerErr   error
	UpdateCustomCssForListerFn    func(context.Context, UpdateCustomCssForListerParams) error

	UpdateImageSafeDimensionForListerCalls []UpdateImageSafeDimensionForListerParams
	UpdateImageSafeDimensionForListerErr   error
	UpdateImageSafeDimensionForListerFn    func(context.Context, UpdateImageSafeDimensionForListerParams) error

	GetUserEmailByIDCalls   []int32
	GetUserEmailByIDReturns *UserEmail
	GetUserEmailByIDErr     error
	GetUserEmailByIDFn      func(context.Context, int32) (*UserEmail, error)

	GetUserEmailByCodeCalls []sql.NullString
	GetUserEmailByCodeRow   *UserEmail
	GetUserEmailByCodeErr   error
	GetUserEmailByCodeFn    func(context.Context, sql.NullString) (*UserEmail, error)

	GetPublicProfileRoleForUserCalls   []int32
	GetPublicProfileRoleForUserReturns int32
	GetPublicProfileRoleForUserErr     error
	GetPublicProfileRoleForUserFn      func(context.Context, int32) (int32, error)

	GetUserLanguagesCalls   []int32
	GetUserLanguagesReturns []*UserLanguage
	GetUserLanguagesErr     error
	GetUserLanguagesFn      func(context.Context, int32) ([]*UserLanguage, error)

	DeleteUserLanguagesForUserCalls []int32
	DeleteUserLanguagesForUserErr   error
	DeleteUserLanguagesForUserFn    func(context.Context, int32) error

	InsertUserLangCalls []InsertUserLangParams
	InsertUserLangErr   error
	InsertUserLangFn    func(context.Context, InsertUserLangParams) error

	UpdatePreferenceForListerCalls []UpdatePreferenceForListerParams
	UpdatePreferenceForListerErr   error
	UpdatePreferenceForListerFn    func(context.Context, UpdatePreferenceForListerParams) error

	ListUserEmailsForListerCalls   []ListUserEmailsForListerParams
	ListUserEmailsForListerReturns []*UserEmail
	ListUserEmailsForListerErr     error
	ListUserEmailsForListerFn      func(context.Context, ListUserEmailsForListerParams) ([]*UserEmail, error)

	SetVerificationCodeForListerCalls []SetVerificationCodeForListerParams
	SetVerificationCodeForListerErr   error
	SetVerificationCodeForListerFn    func(context.Context, SetVerificationCodeForListerParams) error

	SystemMarkUserEmailVerifiedCalls []SystemMarkUserEmailVerifiedParams
	SystemMarkUserEmailVerifiedErr   error
	SystemMarkUserEmailVerifiedFn    func(context.Context, SystemMarkUserEmailVerifiedParams) error

	SystemDeleteUserEmailsByEmailExceptIDCalls []SystemDeleteUserEmailsByEmailExceptIDParams
	SystemDeleteUserEmailsByEmailExceptIDErr   error
	SystemDeleteUserEmailsByEmailExceptIDFn    func(context.Context, SystemDeleteUserEmailsByEmailExceptIDParams) error

	CreateFAQQuestionForWriterCalls  []CreateFAQQuestionForWriterParams
	CreateFAQQuestionForWriterErr    error
	CreateFAQQuestionForWriterFn     func(context.Context, CreateFAQQuestionForWriterParams) error
	InsertFAQQuestionForWriterCalls  []InsertFAQQuestionForWriterParams
	InsertFAQQuestionForWriterResult sql.Result
	InsertFAQQuestionForWriterErr    error

	ListSubscribersForPatternParams []ListSubscribersForPatternParams
	ListSubscribersForPatternReturn map[string][]int32

	GetCommentByIdForUserCalls []GetCommentByIdForUserParams
	GetCommentByIdForUserRow   *GetCommentByIdForUserRow
	GetCommentByIdForUserErr   error
	GetCommentByIdForUserFn    func(context.Context, GetCommentByIdForUserParams) (*GetCommentByIdForUserRow, error)

	GetCommentsByIdsForUserWithThreadInfoCalls   []GetCommentsByIdsForUserWithThreadInfoParams
	GetCommentsByIdsForUserWithThreadInfoReturns []*GetCommentsByIdsForUserWithThreadInfoRow
	GetCommentsByIdsForUserWithThreadInfoErr     error
	GetCommentsByIdsForUserWithThreadInfoFn      func(context.Context, GetCommentsByIdsForUserWithThreadInfoParams) ([]*GetCommentsByIdsForUserWithThreadInfoRow, error)

	CreateCommentInSectionForCommenterCalls  []CreateCommentInSectionForCommenterParams
	CreateCommentInSectionForCommenterFn     func(context.Context, CreateCommentInSectionForCommenterParams) (int64, error)
	CreateCommentInSectionForCommenterResult int64
	CreateCommentInSectionForCommenterErr    error

	ListUploadedImagePathsByUserCalls    []ListUploadedImagePathsByUserParams
	ListUploadedImagePathsByUserFn       func(context.Context, ListUploadedImagePathsByUserParams) ([]sql.NullString, error)
	ListUploadedImagePathsByUserReturns  []sql.NullString
	ListUploadedImagePathsByUserErr      error
	GetUploadedImageByPathCalls          []sql.NullString
	GetUploadedImageByPathFn             func(context.Context, sql.NullString) (*UploadedImage, error)
	GetUploadedImageByPathReturns        *UploadedImage
	GetUploadedImageByPathErr            error
	CreateUploadedImageForUploaderCalls  []CreateUploadedImageForUploaderParams
	CreateUploadedImageForUploaderFn     func(context.Context, CreateUploadedImageForUploaderParams) (int64, error)
	CreateUploadedImageForUploaderResult int64
	CreateUploadedImageForUploaderErr    error

	ListThreadImagePathsCalls   []ListThreadImagePathsParams
	ListThreadImagePathsFn      func(context.Context, ListThreadImagePathsParams) ([]sql.NullString, error)
	ListThreadImagePathsReturns []sql.NullString
	ListThreadImagePathsErr     error

	CreateThreadImageCalls []CreateThreadImageParams
	CreateThreadImageFn    func(context.Context, CreateThreadImageParams) error
	CreateThreadImageErr   error

	UpsertContentReadMarkerCalls []UpsertContentReadMarkerParams
	UpsertContentReadMarkerFn    func(context.Context, UpsertContentReadMarkerParams) error
	UpsertContentReadMarkerErr   error

	SystemGetUserByIDFn func(context.Context, int32) (*SystemGetUserByIDRow, error)

	SystemInsertDeadLetterFn  func(context.Context, string) error
	SystemInsertDeadLetterErr error

	GetThreadLastPosterAndPermsForUserFn func(context.Context, GetThreadLastPosterAndPermsForUserParams) (*GetThreadLastPosterAndPermsForUserRow, error)

	GetThreadBySectionThreadIDForReplierFn func(context.Context, GetThreadBySectionThreadIDForReplierParams) (*Forumthread, error)

	RemoveContentPrivateLabelFn func(context.Context, RemoveContentPrivateLabelParams) error

	GetForumTopicByIdForUserFn      func(context.Context, GetForumTopicByIdForUserParams) (*GetForumTopicByIdForUserRow, error)
	GetForumTopicByIdForUserCalls   []GetForumTopicByIdForUserParams
	GetForumTopicByIdForUserReturns *GetForumTopicByIdForUserRow
	GetForumTopicByIdForUserErr     error
	GetForumTopicByIdFn             func(context.Context, int32) (*Forumtopic, error)
	GetForumTopicByIdCalls          []int32
	GetForumTopicByIdReturns        *Forumtopic
	GetForumTopicByIdErr            error

	ListPrivateTopicParticipantsByTopicIDForUserFn func(context.Context, ListPrivateTopicParticipantsByTopicIDForUserParams) ([]*ListPrivateTopicParticipantsByTopicIDForUserRow, error)

	GetCommentsBySectionThreadIdForUserCalls   []GetCommentsBySectionThreadIdForUserParams
	GetCommentsBySectionThreadIdForUserReturns []*GetCommentsBySectionThreadIdForUserRow
	GetCommentsBySectionThreadIdForUserErr     error

	GetCommentsByThreadIdForUserCalls   []GetCommentsByThreadIdForUserParams
	GetCommentsByThreadIdForUserReturns []*GetCommentsByThreadIdForUserRow
	GetCommentsByThreadIdForUserErr     error
	GetCommentsByThreadIdForUserFn      func(context.Context, GetCommentsByThreadIdForUserParams) ([]*GetCommentsByThreadIdForUserRow, error)

	DeleteThreadsByTopicIDCalls []int32
	DeleteThreadsByTopicIDErr   error

	SystemCheckGrantReturns int32
	SystemCheckGrantErr     error
	SystemCheckGrantCalls   []SystemCheckGrantParams
	SystemCheckGrantFn      func(SystemCheckGrantParams) (int32, error)

	GetPublicWritingsCalls   []GetPublicWritingsParams
	GetPublicWritingsReturns []*Writing
	GetPublicWritingsErr     error
	GetPublicWritingsFn      func(context.Context, GetPublicWritingsParams) ([]*Writing, error)

	GetWritingForListerByIDRow   *GetWritingForListerByIDRow
	GetWritingForListerByIDErr   error
	GetWritingForListerByIDCalls []GetWritingForListerByIDParams

	GetWritingCategoryByIdCalls []int32
	GetWritingCategoryByIdRow   *WritingCategory
	GetWritingCategoryByIdErr   error

	ListWritingCategoriesForListerCalls   []ListWritingCategoriesForListerParams
	ListWritingCategoriesForListerReturns []*WritingCategory
	ListWritingCategoriesForListerErr     error
	ListWritingCategoriesForListerFn      func(ListWritingCategoriesForListerParams) ([]*WritingCategory, error)

	SystemListWritingCategoriesCalls   []SystemListWritingCategoriesParams
	SystemListWritingCategoriesReturns []*WritingCategory
	SystemListWritingCategoriesErr     error
	SystemListWritingCategoriesFn      func(SystemListWritingCategoriesParams) ([]*WritingCategory, error)

	GetBlogEntryForListerByIDRow   *GetBlogEntryForListerByIDRow
	GetBlogEntryForListerByIDErr   error
	GetBlogEntryForListerByIDCalls []GetBlogEntryForListerByIDParams

	GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingRow   *GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingRow
	GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingErr   error
	GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingCalls []int32

	GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingForUserRow   *GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingForUserRow
	GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingForUserErr   error
	GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingForUserCalls []GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingForUserParams

	GetForumThreadsByForumTopicIdForUserWithFirstAndLastPosterAndFirstPostTextCalls []GetForumThreadsByForumTopicIdForUserWithFirstAndLastPosterAndFirstPostTextParams
	GetForumThreadsByForumTopicIdForUserWithFirstAndLastPosterAndFirstPostTextFn    func(context.Context, GetForumThreadsByForumTopicIdForUserWithFirstAndLastPosterAndFirstPostTextParams) ([]*GetForumThreadsByForumTopicIdForUserWithFirstAndLastPosterAndFirstPostTextRow, error)

	GetAllForumCategoriesCalls   []GetAllForumCategoriesParams
	GetAllForumCategoriesReturns []*Forumcategory
	GetAllForumCategoriesErr     error
	GetAllForumCategoriesFn      func(context.Context, GetAllForumCategoriesParams) ([]*Forumcategory, error)
	GetForumCategoryByIdCalls    []GetForumCategoryByIdParams
	GetForumCategoryByIdReturns  *Forumcategory
	GetForumCategoryByIdErr      error
	GetForumCategoryByIdFn       func(context.Context, GetForumCategoryByIdParams) (*Forumcategory, error)

	GetAllForumTopicsByCategoryIdForUserWithLastPosterNameCalls   []GetAllForumTopicsByCategoryIdForUserWithLastPosterNameParams
	GetAllForumTopicsByCategoryIdForUserWithLastPosterNameReturns []*GetAllForumTopicsByCategoryIdForUserWithLastPosterNameRow
	GetAllForumTopicsByCategoryIdForUserWithLastPosterNameErr     error
	GetAllForumTopicsByCategoryIdForUserWithLastPosterNameFn      func(context.Context, GetAllForumTopicsByCategoryIdForUserWithLastPosterNameParams) ([]*GetAllForumTopicsByCategoryIdForUserWithLastPosterNameRow, error)

	SystemCheckRoleGrantReturns int32
	SystemCheckRoleGrantErr     error
	SystemCheckRoleGrantCalls   []SystemCheckRoleGrantParams
	SystemCheckRoleGrantFn      func(SystemCheckRoleGrantParams) (int32, error)

	GetPermissionsByUserIDReturns []*GetPermissionsByUserIDRow
	GetPermissionsByUserIDErr     error
	GetPermissionsByUserIDCalls   []int32
	GetPermissionsByUserIDFn      func(int32) ([]*GetPermissionsByUserIDRow, error)

	GetThreadBySectionThreadIDForReplierCalls  []GetThreadBySectionThreadIDForReplierParams
	GetThreadBySectionThreadIDForReplierReturn *Forumthread
	GetThreadBySectionThreadIDForReplierErr    error

	GetUnreadNotificationCountForListerCalls   []int32
	GetUnreadNotificationCountForListerReturns int64
	GetUnreadNotificationCountForListerErr     error

	GetNotificationCountForListerCalls   []int32
	GetNotificationCountForListerReturns int64
	GetNotificationCountForListerErr     error

	GetThreadLastPosterAndPermsForUserCalls   []GetThreadLastPosterAndPermsForUserParams
	GetThreadLastPosterAndPermsForUserReturns *GetThreadLastPosterAndPermsForUserRow
	GetThreadLastPosterAndPermsForUserErr     error

	GetPrivateTopicThreadsAndLabelsForUserCalls   []GetPrivateTopicThreadsAndLabelsForUserParams
	GetPrivateTopicThreadsAndLabelsForUserReturns []*GetPrivateTopicThreadsAndLabelsForUserRow
	GetPrivateTopicThreadsAndLabelsForUserErr     error
	GetPrivateTopicThreadsAndLabelsForUserFn      func(context.Context, GetPrivateTopicThreadsAndLabelsForUserParams) ([]*GetPrivateTopicThreadsAndLabelsForUserRow, error)

	ListBlogEntriesForListerCalls   []ListBlogEntriesForListerParams
	ListBlogEntriesForListerReturns []*ListBlogEntriesForListerRow
	ListBlogEntriesForListerErr     error
	ListBlogEntriesForListerFn      func(ListBlogEntriesForListerParams) ([]*ListBlogEntriesForListerRow, error)

	ListPrivateTopicParticipantsByTopicIDForUserCalls   []ListPrivateTopicParticipantsByTopicIDForUserParams
	ListPrivateTopicParticipantsByTopicIDForUserReturns []*ListPrivateTopicParticipantsByTopicIDForUserRow
	ListPrivateTopicParticipantsByTopicIDForUserErr     error

	ListPrivateTopicsByUserIDCalls   []sql.NullInt32
	ListPrivateTopicsByUserIDReturns []*ListPrivateTopicsByUserIDRow
	ListPrivateTopicsByUserIDErr     error
	ListPrivateTopicsByUserIDFn      func(context.Context, sql.NullInt32) ([]*ListPrivateTopicsByUserIDRow, error)

	AdminListForumTopicGrantsByTopicIDCalls   []sql.NullInt32
	AdminListForumTopicGrantsByTopicIDReturns []*AdminListForumTopicGrantsByTopicIDRow
	AdminListForumTopicGrantsByTopicIDErr     error

	AdminListPrivateTopicParticipantsByTopicIDCalls   []sql.NullInt32
	AdminListPrivateTopicParticipantsByTopicIDReturns []*AdminListPrivateTopicParticipantsByTopicIDRow
	AdminListPrivateTopicParticipantsByTopicIDErr     error
	AdminListPrivateTopicParticipantsByTopicIDFn      func(context.Context, sql.NullInt32) ([]*AdminListPrivateTopicParticipantsByTopicIDRow, error)

	AdminMoveThreadsToTopicCalls   []AdminMoveThreadsToTopicParams
	AdminMoveThreadsToTopicReturns error
	AdminMoveThreadsToTopicFn      func(context.Context, AdminMoveThreadsToTopicParams) error

	AdminUpdateGrantItemIDBySectionAndTopicIDCalls   []AdminUpdateGrantItemIDBySectionAndTopicIDParams
	AdminUpdateGrantItemIDBySectionAndTopicIDReturns error
	AdminUpdateGrantItemIDBySectionAndTopicIDFn      func(context.Context, AdminUpdateGrantItemIDBySectionAndTopicIDParams) error

	AdminCreateForumCategoryCalls   []AdminCreateForumCategoryParams
	AdminCreateForumCategoryReturns int64
	AdminCreateForumCategoryErr     error
	AdminCreateForumCategoryFn      func(context.Context, AdminCreateForumCategoryParams) (int64, error)

	AdminUpdateForumCategoryCalls []AdminUpdateForumCategoryParams
	AdminUpdateForumCategoryErr   error
	AdminUpdateForumCategoryFn    func(context.Context, AdminUpdateForumCategoryParams) error

	AdminUpdateWritingCategoryCalls []AdminUpdateWritingCategoryParams
	AdminUpdateWritingCategoryErr   error
	AdminUpdateWritingCategoryFn    func(context.Context, AdminUpdateWritingCategoryParams) error

	AdminUpdateFAQCalls []AdminUpdateFAQParams
	AdminUpdateFAQErr   error
	AdminUpdateFAQFn    func(context.Context, AdminUpdateFAQParams) error

	AdminCountForumTopicsCalls   int
	AdminCountForumTopicsReturns int64
	AdminCountForumTopicsErr     error
	AdminCountForumTopicsFn      func(context.Context) (int64, error)

	AdminListForumTopicsCalls   []AdminListForumTopicsParams
	AdminListForumTopicsReturns []*Forumtopic
	AdminListForumTopicsErr     error
	AdminListForumTopicsFn      func(context.Context, AdminListForumTopicsParams) ([]*Forumtopic, error)

	AdminGetTopicGrantsCalls   []sql.NullInt32
	AdminGetTopicGrantsReturns []*AdminGetTopicGrantsRow
	AdminGetTopicGrantsErr     error
	AdminGetTopicGrantsFn      func(context.Context, sql.NullInt32) ([]*AdminGetTopicGrantsRow, error)

	AdminListRolesCalls   int
	AdminListRolesReturns []*Role
	AdminListRolesErr     error
	AdminListRolesFn      func(context.Context) ([]*Role, error)

	ListGrantsCalls   int
	ListGrantsReturns []*Grant
	ListGrantsErr     error
	ListGrantsFn      func(context.Context) ([]*Grant, error)

	ListBloggersForListerCalls   []ListBloggersForListerParams
	ListBloggersForListerReturns []*ListBloggersForListerRow
	ListBloggersForListerErr     error
	ListBloggersForListerFn      func(ListBloggersForListerParams) ([]*ListBloggersForListerRow, error)

	ListBloggersSearchForListerCalls   []ListBloggersSearchForListerParams
	ListBloggersSearchForListerReturns []*ListBloggersSearchForListerRow
	ListBloggersSearchForListerErr     error
	ListBloggersSearchForListerFn      func(ListBloggersSearchForListerParams) ([]*ListBloggersSearchForListerRow, error)

	ListWritersForListerCalls   []ListWritersForListerParams
	ListWritersForListerReturns []*ListWritersForListerRow
	ListWritersForListerErr     error
	ListWritersForListerFn      func(ListWritersForListerParams) ([]*ListWritersForListerRow, error)

	ListWritersSearchForListerCalls   []ListWritersSearchForListerParams
	ListWritersSearchForListerReturns []*ListWritersSearchForListerRow
	ListWritersSearchForListerErr     error
	ListWritersSearchForListerFn      func(ListWritersSearchForListerParams) ([]*ListWritersSearchForListerRow, error)

	ListBlogEntriesByAuthorForListerCalls   []ListBlogEntriesByAuthorForListerParams
	ListBlogEntriesByAuthorForListerReturns []*ListBlogEntriesByAuthorForListerRow
	ListBlogEntriesByAuthorForListerErr     error
	ListBlogEntriesByAuthorForListerFn      func(context.Context, ListBlogEntriesByAuthorForListerParams) ([]*ListBlogEntriesByAuthorForListerRow, error)

	ListBlogEntriesByIDsForListerCalls   []ListBlogEntriesByIDsForListerParams
	ListBlogEntriesByIDsForListerReturns []*ListBlogEntriesByIDsForListerRow
	ListBlogEntriesByIDsForListerErr     error
	ListBlogEntriesByIDsForListerFn      func(context.Context, ListBlogEntriesByIDsForListerParams) ([]*ListBlogEntriesByIDsForListerRow, error)

	ListSiteNewsSearchFirstForListerCalls   []ListSiteNewsSearchFirstForListerParams
	ListSiteNewsSearchFirstForListerReturns []int32
	ListSiteNewsSearchFirstForListerErr     error
	ListSiteNewsSearchFirstForListerFn      func(ListSiteNewsSearchFirstForListerParams) ([]int32, error)

	ListSiteNewsSearchNextForListerCalls   []ListSiteNewsSearchNextForListerParams
	ListSiteNewsSearchNextForListerReturns []int32
	ListSiteNewsSearchNextForListerErr     error
	ListSiteNewsSearchNextForListerFn      func(ListSiteNewsSearchNextForListerParams) ([]int32, error)

	GetNewsPostsWithWriterUsernameAndThreadCommentCountDescendingCalls   []GetNewsPostsWithWriterUsernameAndThreadCommentCountDescendingParams
	GetNewsPostsWithWriterUsernameAndThreadCommentCountDescendingReturns []*GetNewsPostsWithWriterUsernameAndThreadCommentCountDescendingRow
	GetNewsPostsWithWriterUsernameAndThreadCommentCountDescendingErr     error
	GetNewsPostsWithWriterUsernameAndThreadCommentCountDescendingFn      func(context.Context, GetNewsPostsWithWriterUsernameAndThreadCommentCountDescendingParams) ([]*GetNewsPostsWithWriterUsernameAndThreadCommentCountDescendingRow, error)

	GetNewsPostsByIdsForUserWithWriterIdAndThreadCommentCountCalls   []GetNewsPostsByIdsForUserWithWriterIdAndThreadCommentCountParams
	GetNewsPostsByIdsForUserWithWriterIdAndThreadCommentCountReturns []*GetNewsPostsByIdsForUserWithWriterIdAndThreadCommentCountRow
	GetNewsPostsByIdsForUserWithWriterIdAndThreadCommentCountErr     error
	GetNewsPostsByIdsForUserWithWriterIdAndThreadCommentCountFn      func(GetNewsPostsByIdsForUserWithWriterIdAndThreadCommentCountParams) ([]*GetNewsPostsByIdsForUserWithWriterIdAndThreadCommentCountRow, error)

	ListImagePostsByBoardForListerCalls   []ListImagePostsByBoardForListerParams
	ListImagePostsByBoardForListerReturns []*ListImagePostsByBoardForListerRow
	ListImagePostsByBoardForListerErr     error
	ListImagePostsByBoardForListerFn      func(ListImagePostsByBoardForListerParams) ([]*ListImagePostsByBoardForListerRow, error)

	ListBoardsByParentIDForListerCalls   []ListBoardsByParentIDForListerParams
	ListBoardsByParentIDForListerReturns []*Imageboard
	ListBoardsByParentIDForListerErr     error
	ListBoardsByParentIDForListerFn      func(ListBoardsByParentIDForListerParams) ([]*Imageboard, error)

	UpdateTimezoneForListerCalls []UpdateTimezoneForListerParams
	UpdateTimezoneForListerErr   error
	UpdateTimezoneForListerFn    func(context.Context, UpdateTimezoneForListerParams) error

	EnsureExternalLinkCalls   []string
	EnsureExternalLinkReturns sql.Result
	EnsureExternalLinkErr     error
	EnsureExternalLinkFn      func(context.Context, string) (sql.Result, error)

	ListForumcategoryPathCalls   []int32
	ListForumcategoryPathReturns []*ListForumcategoryPathRow
	ListForumcategoryPathErr     error
	ListForumcategoryPathFn      func(context.Context, int32) ([]*ListForumcategoryPathRow, error)

	AdminGetFAQActiveQuestionsCalls   int
	AdminGetFAQActiveQuestionsReturns []*Faq
	AdminGetFAQActiveQuestionsErr     error
	AdminGetFAQActiveQuestionsFn      func(context.Context) ([]*Faq, error)

	AdminGetFAQCategoriesCalls   int
	AdminGetFAQCategoriesReturns []*FaqCategory
	AdminGetFAQCategoriesErr     error
	AdminGetFAQCategoriesFn      func(context.Context) ([]*FaqCategory, error)

	AdminGetFAQUnansweredQuestionsCalls   int
	AdminGetFAQUnansweredQuestionsReturns []*Faq
	AdminGetFAQUnansweredQuestionsErr     error
	AdminGetFAQUnansweredQuestionsFn      func(context.Context) ([]*Faq, error)

	AdminGetFAQDismissedQuestionsCalls   int
	AdminGetFAQDismissedQuestionsReturns []*AdminGetFAQDismissedQuestionsRow
	AdminGetFAQDismissedQuestionsErr     error
	AdminGetFAQDismissedQuestionsFn      func(context.Context) ([]*AdminGetFAQDismissedQuestionsRow, error)

	AdminListTopicsWithUserGrantsNoRolesCalls   []any
	AdminListTopicsWithUserGrantsNoRolesReturns []*AdminListTopicsWithUserGrantsNoRolesRow
	AdminListTopicsWithUserGrantsNoRolesErr     error
	AdminListTopicsWithUserGrantsNoRolesFn      func(context.Context, any) ([]*AdminListTopicsWithUserGrantsNoRolesRow, error)

	AdminCreateGrantCalls   []AdminCreateGrantParams
	AdminCreateGrantReturns int64
	AdminCreateGrantErr     error
	AdminCreateGrantFn      func(context.Context, AdminCreateGrantParams) (int64, error)

	UpdateSubscriptionByIDForSubscriberCalls []UpdateSubscriptionByIDForSubscriberParams
	UpdateSubscriptionByIDForSubscriberErr   error
	UpdateSubscriptionByIDForSubscriberFn    func(context.Context, UpdateSubscriptionByIDForSubscriberParams) error

	DeleteSubscriptionByIDForSubscriberCalls []DeleteSubscriptionByIDForSubscriberParams
	DeleteSubscriptionByIDForSubscriberErr   error
	DeleteSubscriptionByIDForSubscriberFn    func(context.Context, DeleteSubscriptionByIDForSubscriberParams) error

	GetUserRoleByIDCalls                    []int32
	GetUserRoleByIDRow                      *GetUserRoleByIDRow
	GetUserRoleByIDErr                      error
	GetUserRoleByIDFn                       func(context.Context, int32) (*GetUserRoleByIDRow, error)
	CountUnreadPrivateThreadsForUserCalls   []CountUnreadPrivateThreadsForUserParams
	CountUnreadPrivateThreadsForUserReturns int64
	CountUnreadPrivateThreadsForUserErr     error
	CountUnreadPrivateThreadsForUserFn      func(context.Context, CountUnreadPrivateThreadsForUserParams) (int64, error)
	ListUnreadPrivateThreadsForUserCalls    []ListUnreadPrivateThreadsForUserParams
	ListUnreadPrivateThreadsForUserReturns  []*ListUnreadPrivateThreadsForUserRow
	ListUnreadPrivateThreadsForUserErr      error
	ListUnreadPrivateThreadsForUserFn       func(context.Context, ListUnreadPrivateThreadsForUserParams) ([]*ListUnreadPrivateThreadsForUserRow, error)

	AppendCommentInSectionWithActivityCalls   []AppendCommentInSectionForCommenterParams
	AppendCommentInSectionWithActivityReturns [2]int64
	AppendCommentInSectionWithActivityErr     error
	AppendCommentInSectionWithActivityFn      func(context.Context, AppendCommentInSectionForCommenterParams) (int64, int64, error)
}

// AppendCommentInSectionForCommenter invokes the configured append mutation, defaulting to an ineligible result.
func (s *QuerierStub) AppendCommentInSectionForCommenter(ctx context.Context, arg AppendCommentInSectionForCommenterParams) (int64, error) {
	s.mu.Lock()
	fn := s.AppendCommentInSectionForCommenterFn
	s.mu.Unlock()
	if fn == nil {
		return 0, nil
	}
	return fn(ctx, arg)
}

// AppendCommentInSectionWithActivity invokes the configured transactional append or defaults to executing the append mutation followed by activity allocation.
func (s *QuerierStub) AppendCommentInSectionWithActivity(ctx context.Context, arg AppendCommentInSectionForCommenterParams) (int64, int64, error) {
	s.mu.Lock()
	s.AppendCommentInSectionWithActivityCalls = append(s.AppendCommentInSectionWithActivityCalls, arg)
	fn := s.AppendCommentInSectionWithActivityFn
	ret := s.AppendCommentInSectionWithActivityReturns
	err := s.AppendCommentInSectionWithActivityErr
	s.mu.Unlock()

	if fn != nil {
		return fn(ctx, arg)
	}
	if err != nil || ret[0] != 0 || ret[1] != 0 {
		return ret[0], ret[1], err
	}

	rowsAffected, err := s.AppendCommentInSectionForCommenter(ctx, arg)
	if err != nil {
		return 0, 0, err
	}
	if rowsAffected == 0 {
		return 0, 0, nil
	}

	createdAt := arg.Written.Time
	if !arg.Written.Valid {
		createdAt = time.Now().UTC()
	}
	appendID, err := s.SystemCreateCommentAppend(ctx, SystemCreateCommentAppendParams{
		CommentID:    arg.CommentID,
		UsersIdusers: arg.CommenterID,
		CreatedAt:    createdAt,
	})
	if err != nil {
		return 0, 0, err
	}
	return rowsAffected, appendID, nil
}

// SystemHasOtherUserReadItemAtOrBeyond invokes the configured read-marker check.
func (s *QuerierStub) SystemHasOtherUserReadItemAtOrBeyond(ctx context.Context, arg SystemHasOtherUserReadItemAtOrBeyondParams) (bool, error) {
	s.mu.Lock()
	fn := s.SystemHasOtherUserReadItemAtOrBeyondFn
	s.mu.Unlock()
	if fn == nil {
		return false, errors.New("SystemHasOtherUserReadItemAtOrBeyond not stubbed")
	}
	return fn(ctx, arg)
}

// AdminListGrantsByThreadID records calls and returns configured private-thread grants.
func (s *QuerierStub) AdminListGrantsByThreadID(ctx context.Context, itemID sql.NullInt32) ([]*AdminListGrantsByThreadIDRow, error) {
	s.mu.Lock()
	s.AdminListGrantsByThreadIDCalls = append(s.AdminListGrantsByThreadIDCalls, itemID)
	fn := s.AdminListGrantsByThreadIDFn
	rows := s.AdminListGrantsByThreadIDReturns
	err := s.AdminListGrantsByThreadIDErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, itemID)
	}
	return rows, err
}

func (s *QuerierStub) ensurePublicLabelSetLocked(item string, itemID int32) map[string]struct{} {
	if s.ContentPublicLabels == nil {
		s.ContentPublicLabels = make(map[string]map[int32]map[string]struct{})
	}
	itemMap, ok := s.ContentPublicLabels[item]
	if !ok {
		itemMap = make(map[int32]map[string]struct{})
		s.ContentPublicLabels[item] = itemMap
	}
	labels, ok := itemMap[itemID]
	if !ok {
		labels = make(map[string]struct{})
		itemMap[itemID] = labels
	}
	return labels
}

func (s *QuerierStub) publicLabelSet(item string, itemID int32) map[string]struct{} {
	itemMap := s.ContentPublicLabels[item]
	if itemMap == nil {
		return nil
	}
	return itemMap[itemID]
}

func (s *QuerierStub) ensureAuthorLabelSetLocked(item string, itemID int32) map[string]struct{} {
	if s.ContentLabelStatus == nil {
		s.ContentLabelStatus = make(map[string]map[int32]map[string]struct{})
	}
	itemMap, ok := s.ContentLabelStatus[item]
	if !ok {
		itemMap = make(map[int32]map[string]struct{})
		s.ContentLabelStatus[item] = itemMap
	}
	labels, ok := itemMap[itemID]
	if !ok {
		labels = make(map[string]struct{})
		itemMap[itemID] = labels
	}
	return labels
}

func (s *QuerierStub) authorLabelSet(item string, itemID int32) map[string]struct{} {
	itemMap := s.ContentLabelStatus[item]
	if itemMap == nil {
		return nil
	}
	return itemMap[itemID]
}

func (s *QuerierStub) ensurePrivateLabelSetLocked(item string, itemID int32, userID int32) map[string]bool {
	if s.ContentPrivateLabels == nil {
		s.ContentPrivateLabels = make(map[string]map[int32]map[int32]map[string]bool)
	}
	itemMap, ok := s.ContentPrivateLabels[item]
	if !ok {
		itemMap = make(map[int32]map[int32]map[string]bool)
		s.ContentPrivateLabels[item] = itemMap
	}
	userMap, ok := itemMap[itemID]
	if !ok {
		userMap = make(map[int32]map[string]bool)
		itemMap[itemID] = userMap
	}
	labels, ok := userMap[userID]
	if !ok {
		labels = make(map[string]bool)
		userMap[userID] = labels
	}
	return labels
}

func (s *QuerierStub) privateLabelSet(item string, itemID int32, userID int32) map[string]bool {
	itemMap := s.ContentPrivateLabels[item]
	if itemMap == nil {
		return nil
	}
	userMap := itemMap[itemID]
	if userMap == nil {
		return nil
	}
	return userMap[userID]
}

// AddContentPublicLabel records the call and stores the label for later retrieval.
func (s *QuerierStub) AddContentPublicLabel(ctx context.Context, arg AddContentPublicLabelParams) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.AddContentPublicLabelCalls = append(s.AddContentPublicLabelCalls, arg)
	if s.AddContentPublicLabelErr != nil {
		return s.AddContentPublicLabelErr
	}
	labels := s.ensurePublicLabelSetLocked(arg.Item, arg.ItemID)
	labels[arg.Label] = struct{}{}
	return nil
}

// ListContentPublicLabels records the call and returns stored public labels.
func (s *QuerierStub) ListContentPublicLabels(ctx context.Context, arg ListContentPublicLabelsParams) ([]*ListContentPublicLabelsRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ListContentPublicLabelsCalls = append(s.ListContentPublicLabelsCalls, arg)
	if s.ListContentPublicLabelsFn != nil {
		return s.ListContentPublicLabelsFn(arg)
	}
	if s.ListContentPublicLabelsReturns != nil && s.ContentPublicLabels == nil {
		return s.ListContentPublicLabelsReturns, s.ListContentPublicLabelsErr
	}
	if s.ListContentPublicLabelsErr != nil {
		return nil, s.ListContentPublicLabelsErr
	}
	var res []*ListContentPublicLabelsRow
	labels := s.publicLabelSet(arg.Item, arg.ItemID)
	if len(labels) == 0 {
		return res, nil
	}
	names := make([]string, 0, len(labels))
	for label := range labels {
		names = append(names, label)
	}
	sort.Strings(names)
	for _, l := range names {
		res = append(res, &ListContentPublicLabelsRow{Item: arg.Item, ItemID: arg.ItemID, Label: l})
	}
	return res, nil
}

func (s *QuerierStub) CreateCommentInSectionForCommenter(ctx context.Context, arg CreateCommentInSectionForCommenterParams) (sql.Result, error) {
	s.mu.Lock()
	s.CreateCommentInSectionForCommenterCalls = append(s.CreateCommentInSectionForCommenterCalls, arg)
	fn := s.CreateCommentInSectionForCommenterFn
	id, err := s.CreateCommentInSectionForCommenterResult, s.CreateCommentInSectionForCommenterErr
	s.mu.Unlock()
	if fn != nil {
		id, err = fn(ctx, arg)
	}
	if err != nil {
		return nil, err
	}
	var rows int64
	if id > 0 {
		rows = 1
	}
	return FakeSQLResult{LastInsertIDValue: id, RowsAffectedValue: rows}, nil
}

// ListUploadedImagePathsByUser records the call and returns stored paths.
func (s *QuerierStub) ListUploadedImagePathsByUser(ctx context.Context, arg ListUploadedImagePathsByUserParams) ([]sql.NullString, error) {
	s.mu.Lock()
	s.ListUploadedImagePathsByUserCalls = append(s.ListUploadedImagePathsByUserCalls, arg)
	fn := s.ListUploadedImagePathsByUserFn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	if s.ListUploadedImagePathsByUserErr != nil {
		return nil, s.ListUploadedImagePathsByUserErr
	}
	return s.ListUploadedImagePathsByUserReturns, nil
}

// GetUploadedImageByPath records the call and returns the configured uploaded image.
func (s *QuerierStub) GetUploadedImageByPath(ctx context.Context, path sql.NullString) (*UploadedImage, error) {
	s.mu.Lock()
	s.GetUploadedImageByPathCalls = append(s.GetUploadedImageByPathCalls, path)
	fn := s.GetUploadedImageByPathFn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, path)
	}
	if s.GetUploadedImageByPathErr != nil {
		return nil, s.GetUploadedImageByPathErr
	}
	return s.GetUploadedImageByPathReturns, nil
}

// CreateUploadedImageForUploader records the call and returns the configured upload ID.
func (s *QuerierStub) CreateUploadedImageForUploader(ctx context.Context, arg CreateUploadedImageForUploaderParams) (int64, error) {
	s.mu.Lock()
	s.CreateUploadedImageForUploaderCalls = append(s.CreateUploadedImageForUploaderCalls, arg)
	fn := s.CreateUploadedImageForUploaderFn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return s.CreateUploadedImageForUploaderResult, s.CreateUploadedImageForUploaderErr
}

// ListThreadImagePaths records the call and returns stored paths.
func (s *QuerierStub) ListThreadImagePaths(ctx context.Context, arg ListThreadImagePathsParams) ([]sql.NullString, error) {
	s.mu.Lock()
	s.ListThreadImagePathsCalls = append(s.ListThreadImagePathsCalls, arg)
	fn := s.ListThreadImagePathsFn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	if s.ListThreadImagePathsErr != nil {
		return nil, s.ListThreadImagePathsErr
	}
	return s.ListThreadImagePathsReturns, nil
}

// CreateThreadImage records the call and returns a stubbed error.
func (s *QuerierStub) CreateThreadImage(ctx context.Context, arg CreateThreadImageParams) error {
	s.mu.Lock()
	s.CreateThreadImageCalls = append(s.CreateThreadImageCalls, arg)
	fn := s.CreateThreadImageFn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return s.CreateThreadImageErr
}

// RemoveContentPublicLabel records the call and removes the label from the store.
func (s *QuerierStub) RemoveContentPublicLabel(ctx context.Context, arg RemoveContentPublicLabelParams) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.RemoveContentPublicLabelCalls = append(s.RemoveContentPublicLabelCalls, arg)
	if s.RemoveContentPublicLabelErr != nil {
		return s.RemoveContentPublicLabelErr
	}
	if itemMap := s.ContentPublicLabels[arg.Item]; itemMap != nil {
		if labels := itemMap[arg.ItemID]; labels != nil {
			delete(labels, arg.Label)
			if len(labels) == 0 {
				delete(itemMap, arg.ItemID)
			}
		}
		if len(itemMap) == 0 {
			delete(s.ContentPublicLabels, arg.Item)
		}
	}
	return nil
}

func (s *QuerierStub) ClearUnreadContentPrivateLabelExceptUser(ctx context.Context, arg ClearUnreadContentPrivateLabelExceptUserParams) error {
	s.mu.Lock()
	s.ClearUnreadContentPrivateLabelExceptUserCalls = append(s.ClearUnreadContentPrivateLabelExceptUserCalls, arg)
	fn := s.ClearUnreadContentPrivateLabelExceptUserFn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return s.ClearUnreadContentPrivateLabelExceptUserErr
}

// AddContentLabelStatus records the call and stores the author label for later retrieval.
func (s *QuerierStub) AddContentLabelStatus(ctx context.Context, arg AddContentLabelStatusParams) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.AddContentLabelStatusCalls = append(s.AddContentLabelStatusCalls, arg)
	if s.AddContentLabelStatusErr != nil {
		return s.AddContentLabelStatusErr
	}
	labels := s.ensureAuthorLabelSetLocked(arg.Item, arg.ItemID)
	labels[arg.Label] = struct{}{}
	return nil
}

// ListContentLabelStatus records the call and returns stored author labels.
func (s *QuerierStub) ListContentLabelStatus(ctx context.Context, arg ListContentLabelStatusParams) ([]*ListContentLabelStatusRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ListContentLabelStatusCalls = append(s.ListContentLabelStatusCalls, arg)
	if s.ListContentLabelStatusReturns != nil && s.ContentLabelStatus == nil {
		return s.ListContentLabelStatusReturns, s.ListContentLabelStatusErr
	}
	if s.ListContentLabelStatusErr != nil {
		return nil, s.ListContentLabelStatusErr
	}
	var res []*ListContentLabelStatusRow
	labels := s.authorLabelSet(arg.Item, arg.ItemID)
	if len(labels) == 0 {
		return res, nil
	}
	names := make([]string, 0, len(labels))
	for label := range labels {
		names = append(names, label)
	}
	sort.Strings(names)
	for _, l := range names {
		res = append(res, &ListContentLabelStatusRow{Item: arg.Item, ItemID: arg.ItemID, Label: l})
	}
	return res, nil
}

// RemoveContentLabelStatus records the call and removes the author label from the store.
func (s *QuerierStub) RemoveContentLabelStatus(ctx context.Context, arg RemoveContentLabelStatusParams) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.RemoveContentLabelStatusCalls = append(s.RemoveContentLabelStatusCalls, arg)
	if s.RemoveContentLabelStatusErr != nil {
		return s.RemoveContentLabelStatusErr
	}
	if itemMap := s.ContentLabelStatus[arg.Item]; itemMap != nil {
		if labels := itemMap[arg.ItemID]; labels != nil {
			delete(labels, arg.Label)
			if len(labels) == 0 {
				delete(itemMap, arg.ItemID)
			}
		}
		if len(itemMap) == 0 {
			delete(s.ContentLabelStatus, arg.Item)
		}
	}
	return nil
}

// AddContentPrivateLabel records the call and stores the private label for later retrieval.
func (s *QuerierStub) AddContentPrivateLabel(ctx context.Context, arg AddContentPrivateLabelParams) error {
	s.mu.Lock()
	s.AddContentPrivateLabelCalls = append(s.AddContentPrivateLabelCalls, arg)
	fn := s.AddContentPrivateLabelFn
	err := s.AddContentPrivateLabelErr
	ignoreErr := s.AddContentPrivateLabelIgnoreLabels != nil && s.AddContentPrivateLabelIgnoreLabels[arg.Label]
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	if err != nil && !ignoreErr {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	labels := s.ensurePrivateLabelSetLocked(arg.Item, arg.ItemID, arg.UserID)
	labels[arg.Label] = arg.Invert
	return nil
}

// ListContentPrivateLabels records the call and returns stored private labels.
func (s *QuerierStub) ListContentPrivateLabels(ctx context.Context, arg ListContentPrivateLabelsParams) ([]*ListContentPrivateLabelsRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ListContentPrivateLabelsCalls = append(s.ListContentPrivateLabelsCalls, arg)

	if s.ListContentPrivateLabelsFn != nil {
		return s.ListContentPrivateLabelsFn(arg)
	}
	if s.ListContentPrivateLabelsReturns != nil && s.ContentPrivateLabels == nil {
		return s.ListContentPrivateLabelsReturns, s.ListContentPrivateLabelsErr
	}

	if s.ListContentPrivateLabelsErr != nil {
		return nil, s.ListContentPrivateLabelsErr
	}
	var res []*ListContentPrivateLabelsRow
	labels := s.privateLabelSet(arg.Item, arg.ItemID, arg.UserID)
	if len(labels) == 0 {
		return res, nil
	}
	names := make([]string, 0, len(labels))
	for label := range labels {
		names = append(names, label)
	}
	sort.Strings(names)
	for _, l := range names {
		res = append(res, &ListContentPrivateLabelsRow{Item: arg.Item, ItemID: arg.ItemID, UserID: arg.UserID, Label: l, Invert: labels[l]})
	}
	return res, nil
}

// RemoveContentPrivateLabel records the call and removes the private label from the store.
func (s *QuerierStub) RemoveContentPrivateLabel(ctx context.Context, arg RemoveContentPrivateLabelParams) error {
	s.mu.Lock()
	s.RemoveContentPrivateLabelCalls = append(s.RemoveContentPrivateLabelCalls, arg)
	fn := s.RemoveContentPrivateLabelFn
	err := s.RemoveContentPrivateLabelErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if itemMap := s.ContentPrivateLabels[arg.Item]; itemMap != nil {
		if userMap := itemMap[arg.ItemID]; userMap != nil {
			if labels := userMap[arg.UserID]; labels != nil {
				delete(labels, arg.Label)
				if len(labels) == 0 {
					delete(userMap, arg.UserID)
				}
			}
			if len(userMap) == 0 {
				delete(itemMap, arg.ItemID)
			}
		}
		if len(itemMap) == 0 {
			delete(s.ContentPrivateLabels, arg.Item)
		}
	}
	return nil
}

// SystemClearContentPrivateLabel records the call and removes the label for all users.
func (s *QuerierStub) SystemClearContentPrivateLabel(ctx context.Context, arg SystemClearContentPrivateLabelParams) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.SystemClearContentPrivateLabelCalls = append(s.SystemClearContentPrivateLabelCalls, arg)
	if s.SystemClearContentPrivateLabelErr != nil {
		return s.SystemClearContentPrivateLabelErr
	}
	if itemMap := s.ContentPrivateLabels[arg.Item]; itemMap != nil {
		if userMap := itemMap[arg.ItemID]; userMap != nil {
			for uid, labels := range userMap {
				delete(labels, arg.Label)
				if len(labels) == 0 {
					delete(userMap, uid)
				}
			}
			if len(userMap) == 0 {
				delete(itemMap, arg.ItemID)
			}
		}
		if len(itemMap) == 0 {
			delete(s.ContentPrivateLabels, arg.Item)
		}
	}
	return nil
}

func (s *QuerierStub) ListActiveBans(ctx context.Context) ([]*BannedIp, error) {
	s.mu.Lock()
	s.ListActiveBansCalls++
	rows := s.ListActiveBansReturns
	err := s.ListActiveBansErr
	s.mu.Unlock()
	if rows == nil {
		return []*BannedIp{}, err
	}
	return rows, err
}

func (s *QuerierStub) AdminListPrivateTopicParticipantsByTopicID(ctx context.Context, itemID sql.NullInt32) ([]*AdminListPrivateTopicParticipantsByTopicIDRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.AdminListPrivateTopicParticipantsByTopicIDCalls = append(s.AdminListPrivateTopicParticipantsByTopicIDCalls, itemID)
	if s.AdminListPrivateTopicParticipantsByTopicIDFn != nil {
		return s.AdminListPrivateTopicParticipantsByTopicIDFn(ctx, itemID)
	}
	return s.AdminListPrivateTopicParticipantsByTopicIDReturns, s.AdminListPrivateTopicParticipantsByTopicIDErr
}

func (s *QuerierStub) AdminMoveThreadsToTopic(ctx context.Context, arg AdminMoveThreadsToTopicParams) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.AdminMoveThreadsToTopicCalls = append(s.AdminMoveThreadsToTopicCalls, arg)
	if s.AdminMoveThreadsToTopicFn != nil {
		return s.AdminMoveThreadsToTopicFn(ctx, arg)
	}
	return s.AdminMoveThreadsToTopicReturns
}

func (s *QuerierStub) AdminUpdateGrantItemIDBySectionAndTopicID(ctx context.Context, arg AdminUpdateGrantItemIDBySectionAndTopicIDParams) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.AdminUpdateGrantItemIDBySectionAndTopicIDCalls = append(s.AdminUpdateGrantItemIDBySectionAndTopicIDCalls, arg)
	if s.AdminUpdateGrantItemIDBySectionAndTopicIDFn != nil {
		return s.AdminUpdateGrantItemIDBySectionAndTopicIDFn(ctx, arg)
	}
	return s.AdminUpdateGrantItemIDBySectionAndTopicIDReturns
}

func (s *QuerierStub) AdminCreateForumCategory(ctx context.Context, arg AdminCreateForumCategoryParams) (int64, error) {
	s.mu.Lock()
	s.AdminCreateForumCategoryCalls = append(s.AdminCreateForumCategoryCalls, arg)
	fn := s.AdminCreateForumCategoryFn
	ret := s.AdminCreateForumCategoryReturns
	err := s.AdminCreateForumCategoryErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) SystemCreateUserRole(ctx context.Context, arg SystemCreateUserRoleParams) error {
	s.mu.Lock()
	s.SystemCreateUserRoleCalls = append(s.SystemCreateUserRoleCalls, arg)
	fn := s.SystemCreateUserRoleFn
	err := s.SystemCreateUserRoleErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) GetUserRoleByID(ctx context.Context, id int32) (*GetUserRoleByIDRow, error) {
	s.mu.Lock()
	s.GetUserRoleByIDCalls = append(s.GetUserRoleByIDCalls, id)
	fn := s.GetUserRoleByIDFn
	row := s.GetUserRoleByIDRow
	err := s.GetUserRoleByIDErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, id)
	}
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (s *QuerierStub) SystemMarkUserEmailVerified(ctx context.Context, arg SystemMarkUserEmailVerifiedParams) error {
	s.mu.Lock()
	s.SystemMarkUserEmailVerifiedCalls = append(s.SystemMarkUserEmailVerifiedCalls, arg)
	fn := s.SystemMarkUserEmailVerifiedFn
	err := s.SystemMarkUserEmailVerifiedErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) SystemDeleteUserEmailsByEmailExceptID(ctx context.Context, arg SystemDeleteUserEmailsByEmailExceptIDParams) error {
	s.mu.Lock()
	s.SystemDeleteUserEmailsByEmailExceptIDCalls = append(s.SystemDeleteUserEmailsByEmailExceptIDCalls, arg)
	fn := s.SystemDeleteUserEmailsByEmailExceptIDFn
	err := s.SystemDeleteUserEmailsByEmailExceptIDErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) GetUserEmailByID(ctx context.Context, id int32) (*UserEmail, error) {
	s.mu.Lock()
	s.GetUserEmailByIDCalls = append(s.GetUserEmailByIDCalls, id)
	fn := s.GetUserEmailByIDFn
	ret := s.GetUserEmailByIDReturns
	err := s.GetUserEmailByIDErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, id)
	}
	return ret, err
}

func (s *QuerierStub) GetUserEmailByCode(ctx context.Context, code sql.NullString) (*UserEmail, error) {
	s.mu.Lock()
	s.GetUserEmailByCodeCalls = append(s.GetUserEmailByCodeCalls, code)
	fn := s.GetUserEmailByCodeFn
	row := s.GetUserEmailByCodeRow
	err := s.GetUserEmailByCodeErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, code)
	}
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errors.New("GetUserEmailByCode not stubbed")
	}
	return row, nil
}

func (s *QuerierStub) GetPublicProfileRoleForUser(ctx context.Context, id int32) (int32, error) {
	s.mu.Lock()
	s.GetPublicProfileRoleForUserCalls = append(s.GetPublicProfileRoleForUserCalls, id)
	fn := s.GetPublicProfileRoleForUserFn
	ret := s.GetPublicProfileRoleForUserReturns
	err := s.GetPublicProfileRoleForUserErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, id)
	}
	return ret, err
}

func (s *QuerierStub) GetUserLanguages(ctx context.Context, id int32) ([]*UserLanguage, error) {
	s.mu.Lock()
	s.GetUserLanguagesCalls = append(s.GetUserLanguagesCalls, id)
	fn := s.GetUserLanguagesFn
	ret := s.GetUserLanguagesReturns
	err := s.GetUserLanguagesErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, id)
	}
	return ret, err
}

func (s *QuerierStub) DeleteUserLanguagesForUser(ctx context.Context, id int32) error {
	s.mu.Lock()
	s.DeleteUserLanguagesForUserCalls = append(s.DeleteUserLanguagesForUserCalls, id)
	fn := s.DeleteUserLanguagesForUserFn
	err := s.DeleteUserLanguagesForUserErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, id)
	}
	return err
}

func (s *QuerierStub) InsertUserLang(ctx context.Context, arg InsertUserLangParams) error {
	s.mu.Lock()
	s.InsertUserLangCalls = append(s.InsertUserLangCalls, arg)
	fn := s.InsertUserLangFn
	err := s.InsertUserLangErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) UpdatePreferenceForLister(ctx context.Context, arg UpdatePreferenceForListerParams) error {
	s.mu.Lock()
	s.UpdatePreferenceForListerCalls = append(s.UpdatePreferenceForListerCalls, arg)
	fn := s.UpdatePreferenceForListerFn
	err := s.UpdatePreferenceForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) ListUserEmailsForLister(ctx context.Context, arg ListUserEmailsForListerParams) ([]*UserEmail, error) {
	s.mu.Lock()
	s.ListUserEmailsForListerCalls = append(s.ListUserEmailsForListerCalls, arg)
	fn := s.ListUserEmailsForListerFn
	ret := s.ListUserEmailsForListerReturns
	err := s.ListUserEmailsForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) SetVerificationCodeForLister(ctx context.Context, arg SetVerificationCodeForListerParams) error {
	s.mu.Lock()
	s.SetVerificationCodeForListerCalls = append(s.SetVerificationCodeForListerCalls, arg)
	fn := s.SetVerificationCodeForListerFn
	err := s.SetVerificationCodeForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) GetNotificationForLister(ctx context.Context, arg GetNotificationForListerParams) (*Notification, error) {
	s.mu.Lock()
	s.GetNotificationForListerCalls = append(s.GetNotificationForListerCalls, arg)
	fn := s.GetNotificationForListerFn
	ret := s.GetNotificationForListerReturns
	err := s.GetNotificationForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) ListUnreadNotificationsForLister(ctx context.Context, arg ListUnreadNotificationsForListerParams) ([]*Notification, error) {
	s.mu.Lock()
	s.ListUnreadNotificationsForListerCalls = append(s.ListUnreadNotificationsForListerCalls, arg)
	fn := s.ListUnreadNotificationsForListerFn
	ret := s.ListUnreadNotificationsForListerReturns
	err := s.ListUnreadNotificationsForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) GetNotificationIDByActivityForLister(context.Context, GetNotificationIDByActivityForListerParams) (int32, error) {
	return 0, sql.ErrNoRows
}

func (s *QuerierStub) SetNotificationReadForLister(ctx context.Context, arg SetNotificationReadForListerParams) error {
	s.mu.Lock()
	s.SetNotificationReadForListerCalls = append(s.SetNotificationReadForListerCalls, arg)
	fn := s.SetNotificationReadForListerFn
	err := s.SetNotificationReadForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) SetNotificationPriorityForLister(ctx context.Context, arg SetNotificationPriorityForListerParams) error {
	s.mu.Lock()
	s.SetNotificationPriorityForListerCalls = append(s.SetNotificationPriorityForListerCalls, arg)
	fn := s.SetNotificationPriorityForListerFn
	err := s.SetNotificationPriorityForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) GetMaxNotificationPriority(ctx context.Context, listerID int32) (any, error) {
	s.mu.Lock()
	s.GetMaxNotificationPriorityCalls = append(s.GetMaxNotificationPriorityCalls, listerID)
	fn := s.GetMaxNotificationPriorityFn
	ret := s.GetMaxNotificationPriorityReturns
	err := s.GetMaxNotificationPriorityErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, listerID)
	}
	return ret, err
}

func (s *QuerierStub) InsertPreferenceForLister(ctx context.Context, arg InsertPreferenceForListerParams) error {
	s.mu.Lock()
	s.InsertPreferenceForListerCalls = append(s.InsertPreferenceForListerCalls, arg)
	fn := s.InsertPreferenceForListerFn
	err := s.InsertPreferenceForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) UpdateCustomCssForLister(ctx context.Context, arg UpdateCustomCssForListerParams) error {
	s.mu.Lock()
	s.UpdateCustomCssForListerCalls = append(s.UpdateCustomCssForListerCalls, arg)
	fn := s.UpdateCustomCssForListerFn
	err := s.UpdateCustomCssForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) UpdateImageSafeDimensionForLister(ctx context.Context, arg UpdateImageSafeDimensionForListerParams) error {
	s.mu.Lock()
	s.UpdateImageSafeDimensionForListerCalls = append(s.UpdateImageSafeDimensionForListerCalls, arg)
	fn := s.UpdateImageSafeDimensionForListerFn
	err := s.UpdateImageSafeDimensionForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) SystemInsertLoginAttempt(ctx context.Context, arg SystemInsertLoginAttemptParams) error {
	s.mu.Lock()
	s.SystemInsertLoginAttemptCalls = append(s.SystemInsertLoginAttemptCalls, arg)
	fn := s.SystemInsertLoginAttemptFn
	err := s.SystemInsertLoginAttemptErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) SystemCountRecentLoginAttempts(ctx context.Context, arg SystemCountRecentLoginAttemptsParams) (int64, error) {
	s.mu.Lock()
	s.SystemCountRecentLoginAttemptsCalls = append(s.SystemCountRecentLoginAttemptsCalls, arg)
	fn := s.SystemCountRecentLoginAttemptsFn
	ret := s.SystemCountRecentLoginAttemptsReturns
	err := s.SystemCountRecentLoginAttemptsErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) SystemInsertUser(ctx context.Context, username sql.NullString) (int64, error) {
	s.mu.Lock()
	s.SystemInsertUserCalls = append(s.SystemInsertUserCalls, username)
	fn := s.SystemInsertUserFn
	ret := s.SystemInsertUserReturns
	err := s.SystemInsertUserErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, username)
	}
	return ret, err
}

func (s *QuerierStub) AdminListTopicsWithUserGrantsNoRoles(ctx context.Context, includeAdmin any) ([]*AdminListTopicsWithUserGrantsNoRolesRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.AdminListTopicsWithUserGrantsNoRolesCalls = append(s.AdminListTopicsWithUserGrantsNoRolesCalls, includeAdmin)
	if s.AdminListTopicsWithUserGrantsNoRolesFn != nil {
		return s.AdminListTopicsWithUserGrantsNoRolesFn(ctx, includeAdmin)
	}
	return s.AdminListTopicsWithUserGrantsNoRolesReturns, s.AdminListTopicsWithUserGrantsNoRolesErr
}

func (s *QuerierStub) ListForumcategoryPath(ctx context.Context, categoryID int32) ([]*ListForumcategoryPathRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ListForumcategoryPathCalls = append(s.ListForumcategoryPathCalls, categoryID)
	if s.ListForumcategoryPathFn != nil {
		return s.ListForumcategoryPathFn(ctx, categoryID)
	}
	return s.ListForumcategoryPathReturns, s.ListForumcategoryPathErr
}

func (s *QuerierStub) SystemGetDeadLetter(ctx context.Context, id int32) (*DeadLetter, error) {
	s.mu.Lock()
	s.SystemGetDeadLetterCalls = append(s.SystemGetDeadLetterCalls, id)
	fn := s.SystemGetDeadLetterFn
	ret := s.SystemGetDeadLetterReturns
	err := s.SystemGetDeadLetterErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, id)
	}
	return ret, err
}

func (s *QuerierStub) ListBlogEntriesForLister(ctx context.Context, arg ListBlogEntriesForListerParams) ([]*ListBlogEntriesForListerRow, error) {
	s.mu.Lock()
	s.ListBlogEntriesForListerCalls = append(s.ListBlogEntriesForListerCalls, arg)
	fn := s.ListBlogEntriesForListerFn
	ret := s.ListBlogEntriesForListerReturns
	err := s.ListBlogEntriesForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(arg)
	}
	return ret, err
}

func (s *QuerierStub) SystemUpdateDeadLetter(ctx context.Context, arg SystemUpdateDeadLetterParams) error {
	s.mu.Lock()
	s.SystemUpdateDeadLetterCalls = append(s.SystemUpdateDeadLetterCalls, arg)
	fn := s.SystemUpdateDeadLetterFn
	err := s.SystemUpdateDeadLetterErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) AdminUpdateForumCategory(ctx context.Context, arg AdminUpdateForumCategoryParams) error {
	s.mu.Lock()
	s.AdminUpdateForumCategoryCalls = append(s.AdminUpdateForumCategoryCalls, arg)
	fn := s.AdminUpdateForumCategoryFn
	err := s.AdminUpdateForumCategoryErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) AdminUpdateWritingCategory(ctx context.Context, arg AdminUpdateWritingCategoryParams) error {
	s.mu.Lock()
	s.AdminUpdateWritingCategoryCalls = append(s.AdminUpdateWritingCategoryCalls, arg)
	fn := s.AdminUpdateWritingCategoryFn
	err := s.AdminUpdateWritingCategoryErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) AdminCountForumTopics(ctx context.Context) (int64, error) {
	s.mu.Lock()
	s.AdminCountForumTopicsCalls++
	fn := s.AdminCountForumTopicsFn
	ret := s.AdminCountForumTopicsReturns
	err := s.AdminCountForumTopicsErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx)
	}
	return ret, err
}

func (s *QuerierStub) AdminListForumTopics(ctx context.Context, arg AdminListForumTopicsParams) ([]*Forumtopic, error) {
	s.mu.Lock()
	s.AdminListForumTopicsCalls = append(s.AdminListForumTopicsCalls, arg)
	fn := s.AdminListForumTopicsFn
	ret := s.AdminListForumTopicsReturns
	err := s.AdminListForumTopicsErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) AdminGetTopicGrants(ctx context.Context, topicID sql.NullInt32) ([]*AdminGetTopicGrantsRow, error) {
	s.mu.Lock()
	s.AdminGetTopicGrantsCalls = append(s.AdminGetTopicGrantsCalls, topicID)
	fn := s.AdminGetTopicGrantsFn
	ret := s.AdminGetTopicGrantsReturns
	err := s.AdminGetTopicGrantsErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, topicID)
	}
	return ret, err
}

func (s *QuerierStub) AdminListRoles(ctx context.Context) ([]*Role, error) {
	s.mu.Lock()
	s.AdminListRolesCalls++
	fn := s.AdminListRolesFn
	ret := s.AdminListRolesReturns
	err := s.AdminListRolesErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx)
	}
	return ret, err
}

func (s *QuerierStub) GetRoleByName(ctx context.Context, name string) (*Role, error) {
	s.mu.Lock()
	s.GetRoleByNameCalls = append(s.GetRoleByNameCalls, name)
	fn := s.GetRoleByNameFn
	ret := s.GetRoleByNameReturns
	err := s.GetRoleByNameErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, name)
	}
	return ret, err
}

func (s *QuerierStub) SystemListLanguages(ctx context.Context) ([]*Language, error) {
	s.mu.Lock()
	s.SystemListLanguagesCalls++
	fn := s.SystemListLanguagesFn
	ret := s.SystemListLanguagesReturns
	err := s.SystemListLanguagesErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx)
	}
	return ret, err
}

func (s *QuerierStub) ListGrants(ctx context.Context) ([]*Grant, error) {
	s.mu.Lock()
	s.ListGrantsCalls++
	fn := s.ListGrantsFn
	ret := s.ListGrantsReturns
	err := s.ListGrantsErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx)
	}
	return ret, err
}

func (s *QuerierStub) ListBloggersForLister(ctx context.Context, arg ListBloggersForListerParams) ([]*ListBloggersForListerRow, error) {
	s.mu.Lock()
	s.ListBloggersForListerCalls = append(s.ListBloggersForListerCalls, arg)
	fn := s.ListBloggersForListerFn
	ret := s.ListBloggersForListerReturns
	err := s.ListBloggersForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(arg)
	}
	return ret, err
}

func (s *QuerierStub) ListBloggersSearchForLister(ctx context.Context, arg ListBloggersSearchForListerParams) ([]*ListBloggersSearchForListerRow, error) {
	s.mu.Lock()
	s.ListBloggersSearchForListerCalls = append(s.ListBloggersSearchForListerCalls, arg)
	fn := s.ListBloggersSearchForListerFn
	ret := s.ListBloggersSearchForListerReturns
	err := s.ListBloggersSearchForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(arg)
	}
	return ret, err
}

func (s *QuerierStub) ListWritersForLister(ctx context.Context, arg ListWritersForListerParams) ([]*ListWritersForListerRow, error) {
	s.mu.Lock()
	s.ListWritersForListerCalls = append(s.ListWritersForListerCalls, arg)
	fn := s.ListWritersForListerFn
	ret := s.ListWritersForListerReturns
	err := s.ListWritersForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(arg)
	}
	return ret, err
}

func (s *QuerierStub) ListWritersSearchForLister(ctx context.Context, arg ListWritersSearchForListerParams) ([]*ListWritersSearchForListerRow, error) {
	s.mu.Lock()
	s.ListWritersSearchForListerCalls = append(s.ListWritersSearchForListerCalls, arg)
	fn := s.ListWritersSearchForListerFn
	ret := s.ListWritersSearchForListerReturns
	err := s.ListWritersSearchForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(arg)
	}
	return ret, err
}

func (s *QuerierStub) ListSiteNewsSearchFirstForLister(ctx context.Context, arg ListSiteNewsSearchFirstForListerParams) ([]int32, error) {
	s.mu.Lock()
	s.ListSiteNewsSearchFirstForListerCalls = append(s.ListSiteNewsSearchFirstForListerCalls, arg)
	fn := s.ListSiteNewsSearchFirstForListerFn
	ret := s.ListSiteNewsSearchFirstForListerReturns
	err := s.ListSiteNewsSearchFirstForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(arg)
	}
	return ret, err
}

func (s *QuerierStub) ListSiteNewsSearchNextForLister(ctx context.Context, arg ListSiteNewsSearchNextForListerParams) ([]int32, error) {
	s.mu.Lock()
	s.ListSiteNewsSearchNextForListerCalls = append(s.ListSiteNewsSearchNextForListerCalls, arg)
	fn := s.ListSiteNewsSearchNextForListerFn
	ret := s.ListSiteNewsSearchNextForListerReturns
	err := s.ListSiteNewsSearchNextForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(arg)
	}
	return ret, err
}

func (s *QuerierStub) GetNewsPostsWithWriterUsernameAndThreadCommentCountDescending(ctx context.Context, arg GetNewsPostsWithWriterUsernameAndThreadCommentCountDescendingParams) ([]*GetNewsPostsWithWriterUsernameAndThreadCommentCountDescendingRow, error) {
	s.mu.Lock()
	s.GetNewsPostsWithWriterUsernameAndThreadCommentCountDescendingCalls = append(s.GetNewsPostsWithWriterUsernameAndThreadCommentCountDescendingCalls, arg)
	fn := s.GetNewsPostsWithWriterUsernameAndThreadCommentCountDescendingFn
	ret := s.GetNewsPostsWithWriterUsernameAndThreadCommentCountDescendingReturns
	err := s.GetNewsPostsWithWriterUsernameAndThreadCommentCountDescendingErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) GetNewsPostsByIdsForUserWithWriterIdAndThreadCommentCount(ctx context.Context, arg GetNewsPostsByIdsForUserWithWriterIdAndThreadCommentCountParams) ([]*GetNewsPostsByIdsForUserWithWriterIdAndThreadCommentCountRow, error) {
	s.mu.Lock()
	s.GetNewsPostsByIdsForUserWithWriterIdAndThreadCommentCountCalls = append(s.GetNewsPostsByIdsForUserWithWriterIdAndThreadCommentCountCalls, arg)
	fn := s.GetNewsPostsByIdsForUserWithWriterIdAndThreadCommentCountFn
	ret := s.GetNewsPostsByIdsForUserWithWriterIdAndThreadCommentCountReturns
	err := s.GetNewsPostsByIdsForUserWithWriterIdAndThreadCommentCountErr
	s.mu.Unlock()
	if fn != nil {
		return fn(arg)
	}
	return ret, err
}

func (s *QuerierStub) ListImagePostsByBoardForLister(ctx context.Context, arg ListImagePostsByBoardForListerParams) ([]*ListImagePostsByBoardForListerRow, error) {
	s.mu.Lock()
	s.ListImagePostsByBoardForListerCalls = append(s.ListImagePostsByBoardForListerCalls, arg)
	fn := s.ListImagePostsByBoardForListerFn
	ret := s.ListImagePostsByBoardForListerReturns
	err := s.ListImagePostsByBoardForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(arg)
	}
	return ret, err
}

func (s *QuerierStub) ListBoardsByParentIDForLister(ctx context.Context, arg ListBoardsByParentIDForListerParams) ([]*Imageboard, error) {
	s.mu.Lock()
	s.ListBoardsByParentIDForListerCalls = append(s.ListBoardsByParentIDForListerCalls, arg)
	fn := s.ListBoardsByParentIDForListerFn
	ret := s.ListBoardsByParentIDForListerReturns
	err := s.ListBoardsByParentIDForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(arg)
	}
	return ret, err
}

func (s *QuerierStub) UpdateTimezoneForLister(ctx context.Context, arg UpdateTimezoneForListerParams) error {
	s.mu.Lock()
	s.UpdateTimezoneForListerCalls = append(s.UpdateTimezoneForListerCalls, arg)
	fn := s.UpdateTimezoneForListerFn
	err := s.UpdateTimezoneForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) AdminListForumTopicGrantsByTopicID(ctx context.Context, itemID sql.NullInt32) ([]*AdminListForumTopicGrantsByTopicIDRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.AdminListForumTopicGrantsByTopicIDCalls = append(s.AdminListForumTopicGrantsByTopicIDCalls, itemID)
	return s.AdminListForumTopicGrantsByTopicIDReturns, s.AdminListForumTopicGrantsByTopicIDErr
}

func (s *QuerierStub) DeleteThreadsByTopicID(ctx context.Context, forumtopicIdforumtopic int32) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.DeleteThreadsByTopicIDCalls = append(s.DeleteThreadsByTopicIDCalls, forumtopicIdforumtopic)
	return s.DeleteThreadsByTopicIDErr
}

// GetCommentByIdForUser records the call and returns the configured response.
func (s *QuerierStub) GetCommentByIdForUser(ctx context.Context, arg GetCommentByIdForUserParams) (*GetCommentByIdForUserRow, error) {
	s.mu.Lock()
	s.GetCommentByIdForUserCalls = append(s.GetCommentByIdForUserCalls, arg)
	fn := s.GetCommentByIdForUserFn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	if s.GetCommentByIdForUserErr != nil {
		return nil, s.GetCommentByIdForUserErr
	}
	return s.GetCommentByIdForUserRow, nil
}

func (s *QuerierStub) GetCommentsBySectionThreadIdForUser(ctx context.Context, arg GetCommentsBySectionThreadIdForUserParams) ([]*GetCommentsBySectionThreadIdForUserRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.GetCommentsBySectionThreadIdForUserCalls = append(s.GetCommentsBySectionThreadIdForUserCalls, arg)
	return s.GetCommentsBySectionThreadIdForUserReturns, s.GetCommentsBySectionThreadIdForUserErr
}

func (s *QuerierStub) GetCommentsByThreadIdForUser(ctx context.Context, arg GetCommentsByThreadIdForUserParams) ([]*GetCommentsByThreadIdForUserRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.GetCommentsByThreadIdForUserCalls = append(s.GetCommentsByThreadIdForUserCalls, arg)
	if s.GetCommentsByThreadIdForUserFn != nil {
		return s.GetCommentsByThreadIdForUserFn(ctx, arg)
	}
	return s.GetCommentsByThreadIdForUserReturns, s.GetCommentsByThreadIdForUserErr
}

// SystemCheckGrant records the call and returns the configured response.
func (s *QuerierStub) SystemCheckGrant(ctx context.Context, arg SystemCheckGrantParams) (int32, error) {
	s.mu.Lock()
	s.SystemCheckGrantCalls = append(s.SystemCheckGrantCalls, arg)
	fn := s.SystemCheckGrantFn
	ret := s.SystemCheckGrantReturns
	err := s.SystemCheckGrantErr
	s.mu.Unlock()
	if fn != nil {
		return fn(arg)
	}
	if err != nil {
		return 0, err
	}
	if ret != 0 {
		return ret, nil
	}
	return 0, sql.ErrNoRows
}

// GetPublicWritings records the call and returns the configured response.
func (s *QuerierStub) GetPublicWritings(ctx context.Context, arg GetPublicWritingsParams) ([]*Writing, error) {
	s.mu.Lock()
	s.GetPublicWritingsCalls = append(s.GetPublicWritingsCalls, arg)
	fn := s.GetPublicWritingsFn
	ret := s.GetPublicWritingsReturns
	err := s.GetPublicWritingsErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

// GetWritingForListerByID records the call and returns the configured response.
func (s *QuerierStub) GetWritingForListerByID(ctx context.Context, arg GetWritingForListerByIDParams) (*GetWritingForListerByIDRow, error) {
	s.mu.Lock()
	s.GetWritingForListerByIDCalls = append(s.GetWritingForListerByIDCalls, arg)
	row := s.GetWritingForListerByIDRow
	err := s.GetWritingForListerByIDErr
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errors.New("GetWritingForListerByID not stubbed")
	}
	return row, nil
}

// GetUserEmailByEmail records the call and returns the configured response.
func (s *QuerierStub) GetUserEmailByEmail(ctx context.Context, email string) (*UserEmail, error) {
	s.mu.Lock()
	s.GetUserEmailByEmailCalls = append(s.GetUserEmailByEmailCalls, email)
	fn := s.GetUserEmailByEmailFn
	row := s.GetUserEmailByEmailRow
	err := s.GetUserEmailByEmailErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, email)
	}
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errors.New("GetUserEmailByEmail not stubbed")
	}
	return row, nil
}
func (s *QuerierStub) GetWritingCategoryById(ctx context.Context, idwritingcategory int32) (*WritingCategory, error) {
	s.mu.Lock()
	s.GetWritingCategoryByIdCalls = append(s.GetWritingCategoryByIdCalls, idwritingcategory)
	row := s.GetWritingCategoryByIdRow
	err := s.GetWritingCategoryByIdErr
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errors.New("GetWritingCategoryById not stubbed")
	}
	return row, nil
}

func (s *QuerierStub) ListWritingCategoriesForLister(ctx context.Context, arg ListWritingCategoriesForListerParams) ([]*WritingCategory, error) {
	s.mu.Lock()
	s.ListWritingCategoriesForListerCalls = append(s.ListWritingCategoriesForListerCalls, arg)
	fn := s.ListWritingCategoriesForListerFn
	s.mu.Unlock()
	if fn != nil {
		return fn(arg)
	}
	return s.ListWritingCategoriesForListerReturns, s.ListWritingCategoriesForListerErr
}

func (s *QuerierStub) SystemListWritingCategories(ctx context.Context, arg SystemListWritingCategoriesParams) ([]*WritingCategory, error) {
	s.mu.Lock()
	s.SystemListWritingCategoriesCalls = append(s.SystemListWritingCategoriesCalls, arg)
	fn := s.SystemListWritingCategoriesFn
	s.mu.Unlock()
	if fn != nil {
		return fn(arg)
	}
	return s.SystemListWritingCategoriesReturns, s.SystemListWritingCategoriesErr
}

func (s *QuerierStub) GetBlogEntryForListerByID(ctx context.Context, arg GetBlogEntryForListerByIDParams) (*GetBlogEntryForListerByIDRow, error) {
	s.mu.Lock()
	s.GetBlogEntryForListerByIDCalls = append(s.GetBlogEntryForListerByIDCalls, arg)
	row := s.GetBlogEntryForListerByIDRow
	err := s.GetBlogEntryForListerByIDErr
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errors.New("GetBlogEntryForListerByID not stubbed")
	}
	return row, nil
}

func (s *QuerierStub) GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescending(ctx context.Context, id int32) (*GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingRow, error) {
	s.mu.Lock()
	s.GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingCalls = append(s.GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingCalls, id)
	row := s.GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingRow
	err := s.GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingErr
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (s *QuerierStub) GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingForUser(ctx context.Context, arg GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingForUserParams) (*GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingForUserRow, error) {
	s.mu.Lock()
	s.GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingForUserCalls = append(s.GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingForUserCalls, arg)
	row := s.GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingForUserRow
	err := s.GetLinkerItemByIdWithPosterUsernameAndCategoryTitleDescendingForUserErr
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (s *QuerierStub) GetForumThreadsByForumTopicIdForUserWithFirstAndLastPosterAndFirstPostText(ctx context.Context, arg GetForumThreadsByForumTopicIdForUserWithFirstAndLastPosterAndFirstPostTextParams) ([]*GetForumThreadsByForumTopicIdForUserWithFirstAndLastPosterAndFirstPostTextRow, error) {
	s.mu.Lock()
	s.GetForumThreadsByForumTopicIdForUserWithFirstAndLastPosterAndFirstPostTextCalls = append(s.GetForumThreadsByForumTopicIdForUserWithFirstAndLastPosterAndFirstPostTextCalls, arg)
	fn := s.GetForumThreadsByForumTopicIdForUserWithFirstAndLastPosterAndFirstPostTextFn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return nil, nil
}

func (s *QuerierStub) GetAllForumCategories(ctx context.Context, arg GetAllForumCategoriesParams) ([]*Forumcategory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.GetAllForumCategoriesCalls = append(s.GetAllForumCategoriesCalls, arg)
	fn := s.GetAllForumCategoriesFn
	if fn != nil {
		return fn(ctx, arg)
	}
	return s.GetAllForumCategoriesReturns, s.GetAllForumCategoriesErr
}

func (s *QuerierStub) GetForumCategoryById(ctx context.Context, arg GetForumCategoryByIdParams) (*Forumcategory, error) {
	s.mu.Lock()
	s.GetForumCategoryByIdCalls = append(s.GetForumCategoryByIdCalls, arg)
	fn := s.GetForumCategoryByIdFn
	row := s.GetForumCategoryByIdReturns
	err := s.GetForumCategoryByIdErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return row, err
}

func (s *QuerierStub) GetAllForumTopicsByCategoryIdForUserWithLastPosterName(ctx context.Context, arg GetAllForumTopicsByCategoryIdForUserWithLastPosterNameParams) ([]*GetAllForumTopicsByCategoryIdForUserWithLastPosterNameRow, error) {
	s.mu.Lock()
	s.GetAllForumTopicsByCategoryIdForUserWithLastPosterNameCalls = append(s.GetAllForumTopicsByCategoryIdForUserWithLastPosterNameCalls, arg)
	fn := s.GetAllForumTopicsByCategoryIdForUserWithLastPosterNameFn
	rows := s.GetAllForumTopicsByCategoryIdForUserWithLastPosterNameReturns
	err := s.GetAllForumTopicsByCategoryIdForUserWithLastPosterNameErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return rows, err
}

// SystemCheckRoleGrant records the call and returns the configured response.

// GetPermissionsByUserID records the call and returns the configured response.
func (s *QuerierStub) GetPermissionsByUserID(ctx context.Context, idusers int32) ([]*GetPermissionsByUserIDRow, error) {
	s.mu.Lock()
	s.GetPermissionsByUserIDCalls = append(s.GetPermissionsByUserIDCalls, idusers)
	fn := s.GetPermissionsByUserIDFn
	ret := s.GetPermissionsByUserIDReturns
	err := s.GetPermissionsByUserIDErr
	s.mu.Unlock()
	if fn != nil {
		return fn(idusers)
	}
	return ret, err
}

func (s *QuerierStub) GetThreadBySectionThreadIDForReplier(ctx context.Context, arg GetThreadBySectionThreadIDForReplierParams) (*Forumthread, error) {
	s.mu.Lock()
	s.GetThreadBySectionThreadIDForReplierCalls = append(s.GetThreadBySectionThreadIDForReplierCalls, arg)
	fn := s.GetThreadBySectionThreadIDForReplierFn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return s.GetThreadBySectionThreadIDForReplierReturn, s.GetThreadBySectionThreadIDForReplierErr
}

func (s *QuerierStub) GetThreadLastPosterAndPermsForUser(ctx context.Context, arg GetThreadLastPosterAndPermsForUserParams) (*GetThreadLastPosterAndPermsForUserRow, error) {
	s.mu.Lock()
	s.GetThreadLastPosterAndPermsForUserCalls = append(s.GetThreadLastPosterAndPermsForUserCalls, arg)
	fn := s.GetThreadLastPosterAndPermsForUserFn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return s.GetThreadLastPosterAndPermsForUserReturns, s.GetThreadLastPosterAndPermsForUserErr
}

func (s *QuerierStub) GetForumTopicByIdForUser(ctx context.Context, arg GetForumTopicByIdForUserParams) (*GetForumTopicByIdForUserRow, error) {
	s.mu.Lock()
	s.GetForumTopicByIdForUserCalls = append(s.GetForumTopicByIdForUserCalls, arg)
	fn := s.GetForumTopicByIdForUserFn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return s.GetForumTopicByIdForUserReturns, s.GetForumTopicByIdForUserErr
}

func (s *QuerierStub) GetForumTopicById(ctx context.Context, idforumtopic int32) (*Forumtopic, error) {
	s.mu.Lock()
	s.GetForumTopicByIdCalls = append(s.GetForumTopicByIdCalls, idforumtopic)
	fn := s.GetForumTopicByIdFn
	row := s.GetForumTopicByIdReturns
	err := s.GetForumTopicByIdErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, idforumtopic)
	}
	return row, err
}

func (s *QuerierStub) ListPrivateTopicParticipantsByTopicIDForUser(ctx context.Context, arg ListPrivateTopicParticipantsByTopicIDForUserParams) ([]*ListPrivateTopicParticipantsByTopicIDForUserRow, error) {
	s.mu.Lock()
	s.ListPrivateTopicParticipantsByTopicIDForUserCalls = append(s.ListPrivateTopicParticipantsByTopicIDForUserCalls, arg)
	fn := s.ListPrivateTopicParticipantsByTopicIDForUserFn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return s.ListPrivateTopicParticipantsByTopicIDForUserReturns, s.ListPrivateTopicParticipantsByTopicIDForUserErr
}

// ListPrivateTopicsByUserID records the call and returns stubbed topics.
func (s *QuerierStub) ListPrivateTopicsByUserID(ctx context.Context, userID sql.NullInt32) ([]*ListPrivateTopicsByUserIDRow, error) {
	s.mu.Lock()
	s.ListPrivateTopicsByUserIDCalls = append(s.ListPrivateTopicsByUserIDCalls, userID)
	fn := s.ListPrivateTopicsByUserIDFn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, userID)
	}
	return s.ListPrivateTopicsByUserIDReturns, s.ListPrivateTopicsByUserIDErr
}

// SystemGetUserByID records the call and returns the configured response.
func (s *QuerierStub) SystemGetUserByID(ctx context.Context, idusers int32) (*SystemGetUserByIDRow, error) {
	s.mu.Lock()
	s.SystemGetUserByIDCalls = append(s.SystemGetUserByIDCalls, idusers)
	fn := s.SystemGetUserByIDFn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, idusers)
	}
	if s.SystemGetUserByIDErr != nil {
		return nil, s.SystemGetUserByIDErr
	}
	if s.SystemGetUserByIDRow == nil {
		return nil, errors.New("SystemGetUserByID not stubbed")
	}
	return s.SystemGetUserByIDRow, nil
}

// SystemGetUsersByIDs records the call and returns the configured response.
func (s *QuerierStub) SystemGetUsersByIDs(ctx context.Context, ids []int32) ([]*SystemGetUsersByIDsRow, error) {
	s.mu.Lock()
	s.SystemGetUsersByIDsCalls = append(s.SystemGetUsersByIDsCalls, ids)
	fn := s.SystemGetUsersByIDsFn
	ret := s.SystemGetUsersByIDsReturns
	err := s.SystemGetUsersByIDsErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, ids)
	}
	return ret, err
}

// SystemGetUserByEmail records the call and returns the configured response.
func (s *QuerierStub) SystemGetUserByEmail(ctx context.Context, email string) (*SystemGetUserByEmailRow, error) {
	s.mu.Lock()
	s.SystemGetUserByEmailCalls = append(s.SystemGetUserByEmailCalls, email)
	fn := s.SystemGetUserByEmailFn
	row := s.SystemGetUserByEmailRow
	err := s.SystemGetUserByEmailErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, email)
	}
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errors.New("SystemGetUserByEmail not stubbed")
	}
	return row, nil
}

// SystemGetLastNotificationForRecipientByMessage records the call and returns the configured response.
func (s *QuerierStub) SystemGetLastNotificationForRecipientByMessage(ctx context.Context, arg SystemGetLastNotificationForRecipientByMessageParams) (*Notification, error) {
	s.mu.Lock()
	s.SystemGetLastNotificationForRecipientByMessageCalls = append(s.SystemGetLastNotificationForRecipientByMessageCalls, arg)
	s.mu.Unlock()
	if s.SystemGetLastNotificationForRecipientByMessageErr != nil {
		return nil, s.SystemGetLastNotificationForRecipientByMessageErr
	}
	if s.SystemGetLastNotificationForRecipientByMessageRow == nil {
		return nil, errors.New("SystemGetLastNotificationForRecipientByMessage not stubbed")
	}
	return s.SystemGetLastNotificationForRecipientByMessageRow, nil
}

// SystemCreateNotification records the call and returns the configured response.
func (s *QuerierStub) SystemCreateNotification(ctx context.Context, arg SystemCreateNotificationParams) error {
	s.mu.Lock()
	s.SystemCreateNotificationCalls = append(s.SystemCreateNotificationCalls, arg)
	s.mu.Unlock()
	return s.SystemCreateNotificationErr
}

// SystemRecordAdminJobFailureNotification records a failure aggregate write.
func (s *QuerierStub) SystemRecordAdminJobFailureNotification(_ context.Context, arg SystemRecordAdminJobFailureNotificationParams) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.SystemRecordAdminJobFailureNotificationCalls = append(s.SystemRecordAdminJobFailureNotificationCalls, arg)
	return nil
}

// SystemSummarizeAdminJobFailureNotification records a failure summary update.
func (s *QuerierStub) SystemSummarizeAdminJobFailureNotification(_ context.Context, arg SystemSummarizeAdminJobFailureNotificationParams) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.SystemSummarizeAdminJobFailureNotificationCalls = append(s.SystemSummarizeAdminJobFailureNotificationCalls, arg)
	return nil
}

// SystemCreateNotificationForActivity records the activity-keyed notification upsert.
func (s *QuerierStub) SystemCreateNotificationForActivity(ctx context.Context, arg SystemCreateNotificationForActivityParams) error {
	s.mu.Lock()
	s.SystemCreateNotificationForActivityCalls = append(s.SystemCreateNotificationForActivityCalls, arg)
	s.SystemCreateNotificationCalls = append(s.SystemCreateNotificationCalls, SystemCreateNotificationParams{
		RecipientID: arg.RecipientID,
		Link:        arg.Link,
		Message:     arg.Message,
	})
	s.mu.Unlock()
	return s.SystemCreateNotificationForActivityErr
}

// SystemAcknowledgeNotificationsForResource records a resource-scoped acknowledgement.
func (s *QuerierStub) SystemAcknowledgeNotificationsForResource(ctx context.Context, arg SystemAcknowledgeNotificationsForResourceParams) error {
	s.mu.Lock()
	s.SystemAcknowledgeNotificationsForResourceCalls = append(s.SystemAcknowledgeNotificationsForResourceCalls, arg)
	fn := s.SystemAcknowledgeNotificationsForResourceFn
	err := s.SystemAcknowledgeNotificationsForResourceErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) SystemCreateCommentAppend(ctx context.Context, arg SystemCreateCommentAppendParams) (int64, error) {
	s.mu.Lock()
	s.SystemCreateCommentAppendCalls = append(s.SystemCreateCommentAppendCalls, arg)
	fn := s.SystemCreateCommentAppendFn
	ret := s.SystemCreateCommentAppendReturns
	err := s.SystemCreateCommentAppendErr
	if fn == nil && ret == 0 && err == nil {
		s.nextCommentAppendID++
		ret = s.nextCommentAppendID
	}
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) SystemListCommentAppendsByCommentID(ctx context.Context, commentID int32) ([]*CommentAppend, error) {
	s.mu.Lock()
	s.SystemListCommentAppendsByCommentIDCalls = append(s.SystemListCommentAppendsByCommentIDCalls, commentID)
	fn := s.SystemListCommentAppendsByCommentIDFn
	ret := s.SystemListCommentAppendsByCommentIDReturns
	err := s.SystemListCommentAppendsByCommentIDErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, commentID)
	}
	return ret, err
}

func (s *QuerierStub) SystemCreateThread(ctx context.Context, forumtopicIdforumtopic int32) (int64, error) {
	s.mu.Lock()
	s.SystemCreateThreadCalls = append(s.SystemCreateThreadCalls, forumtopicIdforumtopic)
	fn := s.SystemCreateThreadFn
	ret := s.SystemCreateThreadReturns
	err := s.SystemCreateThreadErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, forumtopicIdforumtopic)
	}
	return ret, err
}

func (s *QuerierStub) SystemCreateReplyThread(ctx context.Context, arg SystemCreateReplyThreadParams) (int64, error) {
	s.mu.Lock()
	s.SystemCreateReplyThreadCalls = append(s.SystemCreateReplyThreadCalls, arg)
	fn := s.SystemCreateReplyThreadFn
	ret := s.SystemCreateReplyThreadReturns
	err := s.SystemCreateReplyThreadErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) SystemDeleteUninitializedThread(ctx context.Context, threadID int32) error {
	s.mu.Lock()
	s.SystemDeleteUninitializedThreadCalls = append(s.SystemDeleteUninitializedThreadCalls, threadID)
	fn := s.SystemDeleteUninitializedThreadFn
	err := s.SystemDeleteUninitializedThreadErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, threadID)
	}
	return err
}

// SystemCopyPrivateTopicGrantsToThread records the call and returns the configured response.
func (s *QuerierStub) SystemCopyPrivateTopicGrantsToThread(ctx context.Context, arg SystemCopyPrivateTopicGrantsToThreadParams) error {
	s.mu.Lock()
	s.SystemCopyPrivateTopicGrantsToThreadCalls = append(s.SystemCopyPrivateTopicGrantsToThreadCalls, arg)
	fn := s.SystemCopyPrivateTopicGrantsToThreadFn
	err := s.SystemCopyPrivateTopicGrantsToThreadErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) SystemGetForumTopicByTitle(ctx context.Context, title sql.NullString) (*Forumtopic, error) {
	s.mu.Lock()
	s.SystemGetForumTopicByTitleCalls = append(s.SystemGetForumTopicByTitleCalls, title)
	fn := s.SystemGetForumTopicByTitleFn
	row := s.SystemGetForumTopicByTitleReturns
	err := s.SystemGetForumTopicByTitleErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, title)
	}
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errors.New("SystemGetForumTopicByTitle not stubbed")
	}
	return row, nil
}

func (s *QuerierStub) AdminGetExternalLinkByCacheID(ctx context.Context, arg AdminGetExternalLinkByCacheIDParams) (*ExternalLink, error) {
	s.mu.Lock()
	s.AdminGetExternalLinkByCacheIDCalls = append(s.AdminGetExternalLinkByCacheIDCalls, arg)
	fn := s.AdminGetExternalLinkByCacheIDFn
	ret := s.AdminGetExternalLinkByCacheIDReturns
	err := s.AdminGetExternalLinkByCacheIDErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) CreateForumTopicForPoster(ctx context.Context, arg CreateForumTopicForPosterParams) (int64, error) {
	s.mu.Lock()
	s.CreateForumTopicForPosterCalls = append(s.CreateForumTopicForPosterCalls, arg)
	fn := s.CreateForumTopicForPosterFn
	ret := s.CreateForumTopicForPosterReturns
	err := s.CreateForumTopicForPosterErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) SystemAssignWritingThreadID(ctx context.Context, arg SystemAssignWritingThreadIDParams) error {
	s.mu.Lock()
	s.SystemAssignWritingThreadIDCalls = append(s.SystemAssignWritingThreadIDCalls, arg)
	fn := s.SystemAssignWritingThreadIDFn
	err := s.SystemAssignWritingThreadIDErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

// InsertPendingEmail records the call and returns the configured response.
func (s *QuerierStub) InsertPendingEmail(ctx context.Context, arg InsertPendingEmailParams) error {
	s.mu.Lock()
	s.InsertPendingEmailCalls = append(s.InsertPendingEmailCalls, arg)
	s.mu.Unlock()
	return s.InsertPendingEmailErr
}

// AdminListAdministratorEmails records the call and returns the configured response.
func (s *QuerierStub) AdminListAdministratorEmails(ctx context.Context) ([]string, error) {
	s.mu.Lock()
	s.AdminListAdministratorEmailsCalls++
	s.mu.Unlock()
	return s.AdminListAdministratorEmailsReturns, s.AdminListAdministratorEmailsErr
}

func (s *QuerierStub) AdminListUserEmails(ctx context.Context, id int32) ([]*UserEmail, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.AdminListUserEmailsCalls = append(s.AdminListUserEmailsCalls, id)
	return s.AdminListUserEmailsReturns, s.AdminListUserEmailsErr
}

func (s *QuerierStub) AdminUserPostCountsByID(ctx context.Context, id int32) (*AdminUserPostCountsByIDRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.AdminUserPostCountsByIDCalls = append(s.AdminUserPostCountsByIDCalls, id)
	return s.AdminUserPostCountsByIDReturns, s.AdminUserPostCountsByIDErr
}

func (s *QuerierStub) GetBookmarksForUser(ctx context.Context, id int32) (*GetBookmarksForUserRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.GetBookmarksForUserCalls = append(s.GetBookmarksForUserCalls, id)
	return s.GetBookmarksForUserReturns, s.GetBookmarksForUserErr
}

func (s *QuerierStub) ListGrantsByUserID(ctx context.Context, userID sql.NullInt32) ([]*Grant, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ListGrantsByUserIDCalls = append(s.ListGrantsByUserIDCalls, userID)
	return s.ListGrantsByUserIDReturns, s.ListGrantsByUserIDErr
}

func (s *QuerierStub) AdminListGrantsByRoleID(ctx context.Context, roleID sql.NullInt32) ([]*Grant, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.AdminListGrantsByRoleIDCalls = append(s.AdminListGrantsByRoleIDCalls, roleID)
	if s.AdminListGrantsByRoleIDFn != nil {
		return s.AdminListGrantsByRoleIDFn(ctx, roleID)
	}
	return s.AdminListGrantsByRoleIDReturns, s.AdminListGrantsByRoleIDErr
}

func (s *QuerierStub) ListGrantsExtended(ctx context.Context, arg ListGrantsExtendedParams) ([]*ListGrantsExtendedRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ListGrantsExtendedCalls = append(s.ListGrantsExtendedCalls, arg)
	if s.ListGrantsExtendedFn != nil {
		return s.ListGrantsExtendedFn(ctx, arg)
	}
	return s.ListGrantsExtendedReturns, s.ListGrantsExtendedErr
}

func (s *QuerierStub) SearchGrants(ctx context.Context, arg SearchGrantsParams) ([]*SearchGrantsRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.SearchGrantsCalls = append(s.SearchGrantsCalls, arg)
	if s.SearchGrantsFn != nil {
		return s.SearchGrantsFn(ctx, arg)
	}
	return s.SearchGrantsReturns, s.SearchGrantsErr
}

func (s *QuerierStub) ListAdminUserComments(ctx context.Context, userID int32) ([]*AdminUserComment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ListAdminUserCommentsCalls = append(s.ListAdminUserCommentsCalls, userID)
	return s.ListAdminUserCommentsReturns, s.ListAdminUserCommentsErr
}

// ListSubscriptionsByUser records the call and returns configured rows.
func (s *QuerierStub) ListSubscriptionsByUser(ctx context.Context, userID int32) ([]*ListSubscriptionsByUserRow, error) {
	s.mu.Lock()
	s.ListSubscriptionsByUserCalls = append(s.ListSubscriptionsByUserCalls, userID)
	ret := s.ListSubscriptionsByUserReturns
	err := s.ListSubscriptionsByUserErr
	s.mu.Unlock()
	return ret, err
}

// SystemGetTemplateOverride records the call and returns the configured response.
func (s *QuerierStub) SystemGetTemplateOverride(ctx context.Context, name string) (string, error) {
	s.mu.Lock()
	s.SystemGetTemplateOverrideCalls = append(s.SystemGetTemplateOverrideCalls, name)
	fn := s.SystemGetTemplateOverrideFn
	idx := s.systemGetTemplateOverrideIdx
	var body string
	if len(s.SystemGetTemplateOverrideSeq) > 0 {
		if idx >= len(s.SystemGetTemplateOverrideSeq) {
			idx = len(s.SystemGetTemplateOverrideSeq) - 1
		}
		body = s.SystemGetTemplateOverrideSeq[idx]
		if s.systemGetTemplateOverrideIdx < len(s.SystemGetTemplateOverrideSeq)-1 {
			s.systemGetTemplateOverrideIdx++
		}
	} else {
		body = s.SystemGetTemplateOverrideReturns
	}
	err := s.SystemGetTemplateOverrideErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, name)
	}
	return body, err
}

// AdminSetTemplateOverride records the call and returns the configured response.
func (s *QuerierStub) AdminSetTemplateOverride(ctx context.Context, arg AdminSetTemplateOverrideParams) error {
	s.mu.Lock()
	s.AdminSetTemplateOverrideCalls = append(s.AdminSetTemplateOverrideCalls, arg)
	err := s.AdminSetTemplateOverrideErr
	s.mu.Unlock()
	return err
}

func (s *QuerierStub) ListSubscribersForPatterns(ctx context.Context, arg ListSubscribersForPatternsParams) ([]int32, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ListSubscribersForPatternsParams = append(s.ListSubscribersForPatternsParams, arg)
	if s.ListSubscribersForPatternsFn != nil {
		return s.ListSubscribersForPatternsFn(ctx, arg)
	}
	// Flatten returns for all patterns or just return a default set
	var ret []int32
	if s.ListSubscribersForPatternsReturn != nil {
		for _, p := range arg.Patterns {
			ret = append(ret, s.ListSubscribersForPatternsReturn[p]...)
		}
	}
	return ret, nil
}

func (s *QuerierStub) EnsureExternalLink(ctx context.Context, url string) (sql.Result, error) {
	s.mu.Lock()
	s.EnsureExternalLinkCalls = append(s.EnsureExternalLinkCalls, url)
	fn := s.EnsureExternalLinkFn
	ret := s.EnsureExternalLinkReturns
	err := s.EnsureExternalLinkErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, url)
	}
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return FakeSQLResult{}, nil
	}
	return ret, nil
}

func (s *QuerierStub) GetPreferenceForLister(ctx context.Context, listerID int32) (*Preference, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.GetPreferenceForListerParams = append(s.GetPreferenceForListerParams, listerID)
	if s.GetPreferenceForListerFn != nil {
		return s.GetPreferenceForListerFn(ctx, listerID)
	}
	if s.GetPreferenceForListerReturn != nil {
		if v, ok := s.GetPreferenceForListerReturn[listerID]; ok {
			return v, nil
		}
	}
	return nil, nil
}

func (s *QuerierStub) InsertSubscription(ctx context.Context, arg InsertSubscriptionParams) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.InsertSubscriptionParams = append(s.InsertSubscriptionParams, arg)
	return nil
}

func (s *QuerierStub) DeleteSubscriptionForSubscriber(ctx context.Context, arg DeleteSubscriptionForSubscriberParams) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.DeleteSubscriptionParams = append(s.DeleteSubscriptionParams, arg)
	return s.DeleteSubscriptionErr
}

func (s *QuerierStub) CreateFAQQuestionForWriter(ctx context.Context, arg CreateFAQQuestionForWriterParams) error {
	s.mu.Lock()
	s.CreateFAQQuestionForWriterCalls = append(s.CreateFAQQuestionForWriterCalls, arg)
	fn := s.CreateFAQQuestionForWriterFn
	err := s.CreateFAQQuestionForWriterErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

// InsertFAQQuestionForWriter records the call and returns the configured sql.Result.
func (s *QuerierStub) InsertFAQQuestionForWriter(ctx context.Context, arg InsertFAQQuestionForWriterParams) (sql.Result, error) {
	s.mu.Lock()
	s.InsertFAQQuestionForWriterCalls = append(s.InsertFAQQuestionForWriterCalls, arg)
	res := s.InsertFAQQuestionForWriterResult
	err := s.InsertFAQQuestionForWriterErr
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if res == nil {
		return FakeSQLResult{}, nil
	}
	return res, nil
}

func (s *QuerierStub) ListSubscribersForPattern(ctx context.Context, arg ListSubscribersForPatternParams) ([]int32, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ListSubscribersForPatternParams = append(s.ListSubscribersForPatternParams, arg)
	if s.ListSubscribersForPatternReturn != nil {
		if v, ok := s.ListSubscribersForPatternReturn[arg.Pattern]; ok {
			return v, nil
		}
	}
	return nil, nil
}
func (s *QuerierStub) GetUnreadNotificationCountForLister(ctx context.Context, listerID int32) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.GetUnreadNotificationCountForListerCalls = append(s.GetUnreadNotificationCountForListerCalls, listerID)
	return s.GetUnreadNotificationCountForListerReturns, s.GetUnreadNotificationCountForListerErr
}

func (s *QuerierStub) GetNotificationCountForLister(ctx context.Context, listerID int32) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.GetNotificationCountForListerCalls = append(s.GetNotificationCountForListerCalls, listerID)
	return s.GetNotificationCountForListerReturns, s.GetNotificationCountForListerErr
}

// GetContentReadMarker records the marker lookup and returns the configured response.
func (s *QuerierStub) GetContentReadMarker(ctx context.Context, arg GetContentReadMarkerParams) (*GetContentReadMarkerRow, error) {
	s.mu.Lock()
	s.GetContentReadMarkerCalls = append(s.GetContentReadMarkerCalls, arg)
	row := s.GetContentReadMarkerRow
	err := s.GetContentReadMarkerErr
	fn := s.GetContentReadMarkerFn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, sql.ErrNoRows
	}
	return row, nil
}

func (s *QuerierStub) UpsertContentReadMarker(ctx context.Context, arg UpsertContentReadMarkerParams) error {
	s.mu.Lock()
	s.UpsertContentReadMarkerCalls = append(s.UpsertContentReadMarkerCalls, arg)
	fn := s.UpsertContentReadMarkerFn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return s.UpsertContentReadMarkerErr
}

func (s *QuerierStub) SystemInsertDeadLetter(ctx context.Context, message string) error {
	s.mu.Lock()
	s.SystemInsertDeadLetterCalls++
	fn := s.SystemInsertDeadLetterFn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, message)
	}
	return s.SystemInsertDeadLetterErr
}

func (s *QuerierStub) SystemCheckRoleGrant(ctx context.Context, arg SystemCheckRoleGrantParams) (int32, error) {
	s.mu.Lock()
	s.SystemCheckRoleGrantCalls = append(s.SystemCheckRoleGrantCalls, arg)
	fn := s.SystemCheckRoleGrantFn
	ret := s.SystemCheckRoleGrantReturns
	err := s.SystemCheckRoleGrantErr
	s.mu.Unlock()
	if fn != nil {
		return fn(arg)
	}
	return ret, err
}

func (s *QuerierStub) GetPasswordResetByUser(ctx context.Context, arg GetPasswordResetByUserParams) (*PendingPassword, error) {
	s.mu.Lock()
	s.GetPasswordResetByUserCalls = append(s.GetPasswordResetByUserCalls, arg)
	fn := s.GetPasswordResetByUserFn
	ret := s.GetPasswordResetByUserReturns
	err := s.GetPasswordResetByUserErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) CreatePasswordResetForUser(ctx context.Context, arg CreatePasswordResetForUserParams) error {
	s.mu.Lock()
	s.CreatePasswordResetForUserCalls = append(s.CreatePasswordResetForUserCalls, arg)
	fn := s.CreatePasswordResetForUserFn
	err := s.CreatePasswordResetForUserErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) AdminInsertRequestQueue(ctx context.Context, arg AdminInsertRequestQueueParams) (sql.Result, error) {
	s.mu.Lock()
	s.AdminInsertRequestQueueCalls = append(s.AdminInsertRequestQueueCalls, arg)
	fn := s.AdminInsertRequestQueueFn
	ret := s.AdminInsertRequestQueueReturns
	err := s.AdminInsertRequestQueueErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return FakeSQLResult{}, nil
	}
	return ret, nil
}
func (s *QuerierStub) UpdateExternalLinkImageCache(ctx context.Context, arg UpdateExternalLinkImageCacheParams) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.UpdateExternalLinkImageCacheCalls = append(s.UpdateExternalLinkImageCacheCalls, arg)
	fn := s.UpdateExternalLinkImageCacheFn
	err := s.UpdateExternalLinkImageCacheErr
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) GetImageCacheEntry(ctx context.Context, id string) (*ImageCacheEntry, error) {
	s.mu.Lock()
	s.GetImageCacheEntryCalls = append(s.GetImageCacheEntryCalls, id)
	fn := s.GetImageCacheEntryFn
	ret := s.GetImageCacheEntryReturns
	err := s.GetImageCacheEntryErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, id)
	}
	return ret, err
}

func (s *QuerierStub) CreatePendingImageCacheEntry(ctx context.Context, arg CreatePendingImageCacheEntryParams) error {
	s.mu.Lock()
	s.CreatePendingImageCacheEntryCalls = append(s.CreatePendingImageCacheEntryCalls, arg)
	fn := s.CreatePendingImageCacheEntryFn
	err := s.CreatePendingImageCacheEntryErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) UpsertImageCacheEntry(ctx context.Context, arg UpsertImageCacheEntryParams) error {
	s.mu.Lock()
	s.UpsertImageCacheEntryCalls = append(s.UpsertImageCacheEntryCalls, arg)
	fn := s.UpsertImageCacheEntryFn
	err := s.UpsertImageCacheEntryErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) RecordImageCacheFetchFailure(ctx context.Context, arg RecordImageCacheFetchFailureParams) error {
	s.mu.Lock()
	s.RecordImageCacheFetchFailureCalls = append(s.RecordImageCacheFetchFailureCalls, arg)
	fn := s.RecordImageCacheFetchFailureFn
	err := s.RecordImageCacheFetchFailureErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) TouchImageCacheEntry(ctx context.Context, arg TouchImageCacheEntryParams) error {
	s.mu.Lock()
	s.TouchImageCacheEntryCalls = append(s.TouchImageCacheEntryCalls, arg)
	fn := s.TouchImageCacheEntryFn
	err := s.TouchImageCacheEntryErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) DeleteImageCacheEntry(ctx context.Context, id string) error {
	s.mu.Lock()
	s.DeleteImageCacheEntryCalls = append(s.DeleteImageCacheEntryCalls, id)
	fn := s.DeleteImageCacheEntryFn
	err := s.DeleteImageCacheEntryErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, id)
	}
	return err
}

func (s *QuerierStub) ListExpiredExternalImageCacheEntries(ctx context.Context, arg ListExpiredExternalImageCacheEntriesParams) ([]*ImageCacheEntry, error) {
	s.mu.Lock()
	s.ListExpiredExternalImageCacheEntriesCalls = append(s.ListExpiredExternalImageCacheEntriesCalls, arg)
	fn := s.ListExpiredExternalImageCacheEntriesFn
	ret := s.ListExpiredExternalImageCacheEntriesReturns
	err := s.ListExpiredExternalImageCacheEntriesErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) ListOldestUsedImageCacheEntries(ctx context.Context, limit int32) ([]*ImageCacheEntry, error) {
	s.mu.Lock()
	s.ListOldestUsedImageCacheEntriesCalls = append(s.ListOldestUsedImageCacheEntriesCalls, limit)
	fn := s.ListOldestUsedImageCacheEntriesFn
	ret := s.ListOldestUsedImageCacheEntriesReturns
	err := s.ListOldestUsedImageCacheEntriesErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, limit)
	}
	return ret, err
}

func (s *QuerierStub) UpdateExternalLinkMetadata(ctx context.Context, arg UpdateExternalLinkMetadataParams) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.UpdateExternalLinkMetadataCalls = append(s.UpdateExternalLinkMetadataCalls, arg)
	fn := s.UpdateExternalLinkMetadataFn
	err := s.UpdateExternalLinkMetadataErr
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) GetPrivateTopicThreadsAndLabelsForUser(ctx context.Context, arg GetPrivateTopicThreadsAndLabelsForUserParams) ([]*GetPrivateTopicThreadsAndLabelsForUserRow, error) {
	s.mu.Lock()
	s.GetPrivateTopicThreadsAndLabelsForUserCalls = append(s.GetPrivateTopicThreadsAndLabelsForUserCalls, arg)
	fn := s.GetPrivateTopicThreadsAndLabelsForUserFn
	ret := s.GetPrivateTopicThreadsAndLabelsForUserReturns
	err := s.GetPrivateTopicThreadsAndLabelsForUserErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) CreateExternalLink(ctx context.Context, url string) (sql.Result, error) {
	s.mu.Lock()
	s.CreateExternalLinkCalls = append(s.CreateExternalLinkCalls, url)
	fn := s.CreateExternalLinkFn
	ret := s.CreateExternalLinkReturns
	err := s.CreateExternalLinkErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, url)
	}
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return FakeSQLResult{}, nil
	}
	return ret, nil
}

func (s *QuerierStub) GetExternalLink(ctx context.Context, url string) (*ExternalLink, error) {
	s.mu.Lock()
	s.GetExternalLinkCalls = append(s.GetExternalLinkCalls, url)
	fn := s.GetExternalLinkFn
	ret := s.GetExternalLinkReturns
	err := s.GetExternalLinkErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, url)
	}
	if err != nil {
		return nil, err
	}
	if ret == nil {
		// Simulate not found if not configured?
		// For consistency with other methods, we might return nil, nil if nothing configured?
		// Or errors.New("GetExternalLink not stubbed")?
		// Many stubs return (nil, nil) or whatever is in Returns (which is nil).
		// But in tests we usually check for sql.ErrNoRows if we want to simulate missing.
		return nil, nil // Or sql.ErrNoRows?
	}
	return ret, nil
}

func (s *QuerierStub) GetExternalLinkByID(ctx context.Context, id int32) (*ExternalLink, error) {
	s.mu.Lock()
	s.GetExternalLinkByIDCalls = append(s.GetExternalLinkByIDCalls, id)
	fn := s.GetExternalLinkByIDFn
	ret := s.GetExternalLinkByIDReturns
	err := s.GetExternalLinkByIDErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, id)
	}
	if err != nil {
		return nil, err
	}
	return ret, nil
}

func (s *QuerierStub) SystemRegisterExternalLinkClick(ctx context.Context, url string) error {
	s.mu.Lock()
	s.SystemRegisterExternalLinkClickCalls = append(s.SystemRegisterExternalLinkClickCalls, url)
	fn := s.SystemRegisterExternalLinkClickFn
	err := s.SystemRegisterExternalLinkClickErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, url)
	}
	return err
}

func (s *QuerierStub) AdminCountSentEmails(ctx context.Context, arg AdminCountSentEmailsParams) (int64, error) {
	s.mu.Lock()
	s.AdminCountSentEmailsCalls = append(s.AdminCountSentEmailsCalls, arg)
	fn := s.AdminCountSentEmailsFn
	ret := s.AdminCountSentEmailsReturns
	err := s.AdminCountSentEmailsErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) AdminCountUnsentPendingEmails(ctx context.Context, arg AdminCountUnsentPendingEmailsParams) (int64, error) {
	s.mu.Lock()
	s.AdminCountUnsentPendingEmailsCalls = append(s.AdminCountUnsentPendingEmailsCalls, arg)
	fn := s.AdminCountUnsentPendingEmailsFn
	ret := s.AdminCountUnsentPendingEmailsReturns
	err := s.AdminCountUnsentPendingEmailsErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) AdminListUnsentPendingEmails(ctx context.Context, arg AdminListUnsentPendingEmailsParams) ([]*AdminListUnsentPendingEmailsRow, error) {
	s.mu.Lock()
	s.AdminListUnsentPendingEmailsCalls = append(s.AdminListUnsentPendingEmailsCalls, arg)
	fn := s.AdminListUnsentPendingEmailsFn
	ret := s.AdminListUnsentPendingEmailsReturns
	err := s.AdminListUnsentPendingEmailsErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) AdminListSentEmails(ctx context.Context, arg AdminListSentEmailsParams) ([]*AdminListSentEmailsRow, error) {
	s.mu.Lock()
	s.AdminListSentEmailsCalls = append(s.AdminListSentEmailsCalls, arg)
	fn := s.AdminListSentEmailsFn
	ret := s.AdminListSentEmailsReturns
	err := s.AdminListSentEmailsErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) AdminListSentEmailIDs(ctx context.Context, arg AdminListSentEmailIDsParams) ([]int32, error) {
	s.mu.Lock()
	s.AdminListSentEmailIDsCalls = append(s.AdminListSentEmailIDsCalls, arg)
	fn := s.AdminListSentEmailIDsFn
	ret := s.AdminListSentEmailIDsReturns
	err := s.AdminListSentEmailIDsErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) AdminListFailedEmailIDs(ctx context.Context, arg AdminListFailedEmailIDsParams) ([]int32, error) {
	s.mu.Lock()
	s.AdminListFailedEmailIDsCalls = append(s.AdminListFailedEmailIDsCalls, arg)
	fn := s.AdminListFailedEmailIDsFn
	ret := s.AdminListFailedEmailIDsReturns
	err := s.AdminListFailedEmailIDsErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) CountUnreadPrivateThreadsForUser(ctx context.Context, arg CountUnreadPrivateThreadsForUserParams) (int64, error) {
	s.CountUnreadPrivateThreadsForUserCalls = append(s.CountUnreadPrivateThreadsForUserCalls, arg)
	fn := s.CountUnreadPrivateThreadsForUserFn
	ret := s.CountUnreadPrivateThreadsForUserReturns
	err := s.CountUnreadPrivateThreadsForUserErr
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (s *QuerierStub) ListUnreadPrivateThreadsForUser(ctx context.Context, arg ListUnreadPrivateThreadsForUserParams) ([]*ListUnreadPrivateThreadsForUserRow, error) {
	s.ListUnreadPrivateThreadsForUserCalls = append(s.ListUnreadPrivateThreadsForUserCalls, arg)
	fn := s.ListUnreadPrivateThreadsForUserFn
	ret := s.ListUnreadPrivateThreadsForUserReturns
	err := s.ListUnreadPrivateThreadsForUserErr
	if fn != nil {
		return fn(ctx, arg)
	}
	return ret, err
}

func (q *QuerierStub) CreateAPIKey(ctx context.Context, arg CreateAPIKeyParams) (int64, error) {
	if q.CreateAPIKeyStub != nil {
		return q.CreateAPIKeyStub(ctx, arg)
	}
	return 0, nil
}

func (q *QuerierStub) SystemGetActiveAPIKeyByHash(ctx context.Context, apiKey string) (*ApiKey, error) {
	if q.SystemGetActiveAPIKeyByHashStub != nil {
		return q.SystemGetActiveAPIKeyByHashStub(ctx, apiKey)
	}
	return nil, nil
}

func (q *QuerierStub) ListAPIKeysByUser(ctx context.Context, usersIdusers int32) ([]*ApiKey, error) {
	if q.ListAPIKeysByUserStub != nil {
		return q.ListAPIKeysByUserStub(ctx, usersIdusers)
	}
	return nil, nil
}

func (q *QuerierStub) UpdateAPIKeyLastUsed(ctx context.Context, id int32) error {
	if q.UpdateAPIKeyLastUsedStub != nil {
		return q.UpdateAPIKeyLastUsedStub(ctx, id)
	}
	return nil
}

func (q *QuerierStub) RevokeAPIKey(ctx context.Context, arg RevokeAPIKeyParams) error {
	if q.RevokeAPIKeyStub != nil {
		return q.RevokeAPIKeyStub(ctx, arg)
	}
	return nil
}

func (q *QuerierStub) InsertPasskey(ctx context.Context, arg InsertPasskeyParams) error {
	if q.InsertPasskeyStub != nil {
		return q.InsertPasskeyStub(ctx, arg)
	}
	return nil
}

func (q *QuerierStub) GetPasskeysByUserID(ctx context.Context, userID int32) ([]*UserPasskey, error) {
	return nil, nil
}

func (q *QuerierStub) GetPasskeyByCredentialID(ctx context.Context, credentialID []byte) (*UserPasskey, error) {
	return nil, nil
}

func (q *QuerierStub) UpdatePasskeyAfterLogin(ctx context.Context, arg UpdatePasskeyAfterLoginParams) error {
	if q.UpdatePasskeyAfterLoginStub != nil {
		return q.UpdatePasskeyAfterLoginStub(ctx, arg)
	}
	return nil
}

func (q *QuerierStub) DeletePasskey(ctx context.Context, arg DeletePasskeyParams) error {
	return nil
}

func (s *QuerierStub) GetReplyThreadsForLister(ctx context.Context, arg GetReplyThreadsForListerParams) ([]*GetReplyThreadsForListerRow, error) {
	s.mu.Lock()
	s.GetReplyThreadsForListerCalls = append(s.GetReplyThreadsForListerCalls, arg)
	fn := s.GetReplyThreadsForListerFn
	rows := s.GetReplyThreadsForListerReturns
	err := s.GetReplyThreadsForListerErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return rows, err
}

func (s *QuerierStub) SystemCopyPrivateThreadGrantsToThread(ctx context.Context, arg SystemCopyPrivateThreadGrantsToThreadParams) error {
	s.mu.Lock()
	s.SystemCopyPrivateThreadGrantsToThreadCalls = append(s.SystemCopyPrivateThreadGrantsToThreadCalls, arg)
	fn := s.SystemCopyPrivateThreadGrantsToThreadFn
	err := s.SystemCopyPrivateThreadGrantsToThreadErr
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, arg)
	}
	return err
}

func (s *QuerierStub) SystemGetSessionByID(ctx context.Context, sessionID string) (*SystemGetSessionByIDRow, error) {
	if s.SystemGetSessionByIDFn != nil {
		return s.SystemGetSessionByIDFn(ctx, sessionID)
	}
	return &SystemGetSessionByIDRow{UsersIdusers: 42}, nil
}

func (q *QuerierStub) SystemDeleteExpiredPendingActions(ctx context.Context) (int64, error) {
	if q.SystemDeleteExpiredPendingActionsFn != nil {
		return q.SystemDeleteExpiredPendingActionsFn(ctx)
	}
	return 0, nil
}

func (q *QuerierStub) SystemGetPendingAction(ctx context.Context, id string) (*PendingAction, error) {
	if q.SystemGetPendingActionFn != nil {
		return q.SystemGetPendingActionFn(ctx, id)
	}
	return nil, errors.New("unconfigured stub")
}

func (q *QuerierStub) SystemInsertPendingAction(ctx context.Context, arg SystemInsertPendingActionParams) error {
	if q.SystemInsertPendingActionFn != nil {
		return q.SystemInsertPendingActionFn(ctx, arg)
	}
	return errors.New("unconfigured stub")
}

func (q *QuerierStub) SystemCapturePendingAction(ctx context.Context, arg SystemCapturePendingActionParams) (int64, error) {
	if q.SystemCapturePendingActionFn != nil {
		return q.SystemCapturePendingActionFn(ctx, arg)
	}
	return 0, errors.New("unconfigured stub")
}

func (q *QuerierStub) SystemConsumePendingAction(ctx context.Context, id string) (int64, error) {
	if q.SystemConsumePendingActionFn != nil {
		return q.SystemConsumePendingActionFn(ctx, id)
	}
	return 0, errors.New("unconfigured stub")
}
