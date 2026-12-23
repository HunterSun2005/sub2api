package service

import (
	"context"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
)

// fork: 额度申请。

const (
	QuotaRequestKindAuto   = "auto"   // 免审批，提交即发放
	QuotaRequestKindManual = "manual" // 需管理员审批

	QuotaRequestStatusApproved  = "approved"
	QuotaRequestStatusPending   = "pending"
	QuotaRequestStatusRejected  = "rejected"
	QuotaRequestStatusCancelled = "cancelled"
)

const (
	SettingKeyQuotaRequestWeeklyFreeCount = "quota_request_weekly_free_count"
	SettingKeyQuotaRequestFreeMaxAmount   = "quota_request_free_max_amount"
	// 当前余额超过该值时不可使用免审批次数。
	SettingKeyQuotaRequestFreeBalanceLimit = "quota_request_free_balance_limit"

	DefaultQuotaRequestWeeklyFreeCount  = 2
	DefaultQuotaRequestFreeMaxAmount    = 100.0
	DefaultQuotaRequestFreeBalanceLimit = 200.0

	// 配置项与单次申请金额的合理性上限，防止误输入。
	MaxQuotaRequestWeeklyFreeCount  = 100
	MaxQuotaRequestFreeMaxAmount    = 100000.0
	MaxQuotaRequestFreeBalanceLimit = 1000000.0
	MaxQuotaRequestAmount           = 1000000.0

	MaxQuotaRequestReasonLength     = 1000
	MaxQuotaRequestReviewNoteLength = 1000
)

var (
	ErrQuotaRequestInvalidAmount      = infraerrors.BadRequest("QUOTA_REQUEST_INVALID_AMOUNT", "amount must be between 0.01 and the allowed maximum")
	ErrQuotaRequestReasonRequired     = infraerrors.BadRequest("QUOTA_REQUEST_REASON_REQUIRED", "a reason is required for requests that need approval")
	ErrQuotaRequestReasonTooLong      = infraerrors.BadRequest("QUOTA_REQUEST_REASON_TOO_LONG", "reason is too long")
	ErrQuotaRequestPendingExists      = infraerrors.Conflict("QUOTA_REQUEST_PENDING_EXISTS", "you already have a request waiting for approval")
	ErrQuotaRequestNotFound           = infraerrors.NotFound("QUOTA_REQUEST_NOT_FOUND", "quota request not found")
	ErrQuotaRequestNotPending         = infraerrors.Conflict("QUOTA_REQUEST_NOT_PENDING", "quota request is no longer pending")
	ErrQuotaRequestAdminNotAllowed    = infraerrors.Forbidden("QUOTA_REQUEST_ADMIN_NOT_ALLOWED", "administrators cannot submit quota requests")
	ErrQuotaRequestRejectNoteRequired = infraerrors.BadRequest("QUOTA_REQUEST_REJECT_NOTE_REQUIRED", "a reason is required when rejecting a request")
	ErrQuotaRequestNoteTooLong        = infraerrors.BadRequest("QUOTA_REQUEST_NOTE_TOO_LONG", "review note is too long")
	ErrQuotaRequestInvalidSettings    = infraerrors.BadRequest("QUOTA_REQUEST_INVALID_SETTINGS", "invalid quota request settings")
)

// QuotaRequest 一条额度申请记录。
type QuotaRequest struct {
	ID              int64
	UserID          int64
	UserEmail       string
	Username        string
	Kind            string
	Status          string
	RequestedAmount float64
	GrantedAmount   *float64
	Reason          string
	ReviewNote      string
	ReviewedBy      *int64
	ReviewerEmail   string
	ReviewedAt      *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// QuotaRequestFilter 列表与日历的过滤条件。
type QuotaRequestFilter struct {
	UserID *int64
	Search string // 匹配用户邮箱 / 用户名 / 用户 ID
	Kind   string
	Status string
	Start  *time.Time // created_at >= Start
	End    *time.Time // created_at < End
}

// QuotaRequestDaySummary 日历视图中某一天的汇总。
type QuotaRequestDaySummary struct {
	Date           string  `json:"date"` // YYYY-MM-DD（按请求时区）
	AutoCount      int64   `json:"auto_count"`
	AutoAmount     float64 `json:"auto_amount"`
	PendingCount   int64   `json:"pending_count"`
	ApprovedCount  int64   `json:"approved_count"`
	ApprovedAmount float64 `json:"approved_amount"`
	RejectedCount  int64   `json:"rejected_count"`
	CancelledCount int64   `json:"cancelled_count"`
}

// QuotaRequestSettings 额度申请规则参数（管理员可配置）。
type QuotaRequestSettings struct {
	WeeklyFreeCount  int     `json:"weekly_free_count"`
	FreeMaxAmount    float64 `json:"free_max_amount"`
	FreeBalanceLimit float64 `json:"free_balance_limit"` // 当前余额超过此值时不可免审批
}

// QuotaRequestOverview 用户侧概览：本周剩余免审批次数等。
type QuotaRequestOverview struct {
	WeeklyFreeCount  int           `json:"weekly_free_count"`
	FreeMaxAmount    float64       `json:"free_max_amount"`
	FreeBalanceLimit float64       `json:"free_balance_limit"`
	Balance          float64       `json:"balance"`
	UsedFreeCount    int           `json:"used_free_count"`
	RemainingFree    int           `json:"remaining_free"`
	WeekStart        time.Time     `json:"week_start"`
	NextResetAt      time.Time     `json:"next_reset_at"`
	Pending          *QuotaRequest `json:"-"`
}

// QuotaRequestReview 管理员审批结果。
type QuotaRequestReview struct {
	ID            int64
	Status        string
	GrantedAmount *float64
	ReviewNote    string
	ReviewedBy    *int64
	ReviewedAt    time.Time
}

// QuotaRequestRepository 额度申请持久化接口。
type QuotaRequestRepository interface {
	// LockUser 在当前事务内对该用户的额度申请加锁，串行化同一用户的并发提交。
	LockUser(ctx context.Context, userID int64) error
	CountAutoSince(ctx context.Context, userID int64, since time.Time) (int, error)
	Create(ctx context.Context, req *QuotaRequest) error
	GetByID(ctx context.Context, id int64) (*QuotaRequest, error)
	GetPendingByUser(ctx context.Context, userID int64) (*QuotaRequest, error)
	// ReviewPending 仅当记录仍为 pending 时写入审批结果，返回更新后的记录；否则返回 ErrQuotaRequestNotPending。
	ReviewPending(ctx context.Context, review QuotaRequestReview) (*QuotaRequest, error)
	// CancelPending 用户撤回自己的待审批申请。
	CancelPending(ctx context.Context, id, userID int64) error
	List(ctx context.Context, filter QuotaRequestFilter, params pagination.PaginationParams) ([]QuotaRequest, *pagination.PaginationResult, error)
	DailySummary(ctx context.Context, filter QuotaRequestFilter, tz string) ([]QuotaRequestDaySummary, error)
	CountPending(ctx context.Context) (int64, error)
}
