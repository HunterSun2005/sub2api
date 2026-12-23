package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
)

// fork: 额度申请服务。
//
// 规则：
//   - 每个普通用户每周（按系统时区，周一 00:00 起算）有 WeeklyFreeCount 次免审批机会，
//     每次可直接给自己增加不超过 FreeMaxAmount 的余额。
//   - 当前余额超过 FreeBalanceLimit 时不可使用免审批次数（余额充足时无需再免审批加额度）。
//   - 剩余次数为 0、申请金额超过 FreeMaxAmount、或余额超过 FreeBalanceLimit 时，需填写理由提交人工审批；
//     同一用户同一时间最多一条待审批申请。
//   - 剩余次数不单独存储，而是统计本周已发生的免审批记录得出，因此无需定时任务"重置"。

type quotaRequestTxRunner func(ctx context.Context, fn func(ctx context.Context) error) error

// QuotaRequestService 额度申请业务逻辑。
type QuotaRequestService struct {
	repo                 QuotaRequestRepository
	userRepo             UserRepository
	settingRepo          SettingRepository
	runInTx              quotaRequestTxRunner
	billingCacheService  *BillingCacheService
	authCacheInvalidator APIKeyAuthCacheInvalidator
	now                  func() time.Time
}

// NewQuotaRequestService 创建额度申请服务。
func NewQuotaRequestService(
	repo QuotaRequestRepository,
	userRepo UserRepository,
	settingRepo SettingRepository,
	entClient *dbent.Client,
	billingCacheService *BillingCacheService,
	authCacheInvalidator APIKeyAuthCacheInvalidator,
) *QuotaRequestService {
	return &QuotaRequestService{
		repo:                 repo,
		userRepo:             userRepo,
		settingRepo:          settingRepo,
		runInTx:              entQuotaRequestTxRunner(entClient),
		billingCacheService:  billingCacheService,
		authCacheInvalidator: authCacheInvalidator,
		now:                  timezone.Now,
	}
}

func entQuotaRequestTxRunner(client *dbent.Client) quotaRequestTxRunner {
	return func(ctx context.Context, fn func(ctx context.Context) error) error {
		if client == nil {
			return errors.New("quota request service: database client is not configured")
		}
		if dbent.TxFromContext(ctx) != nil {
			return fn(ctx)
		}
		tx, err := client.Tx(ctx)
		if err != nil {
			return fmt.Errorf("begin transaction: %w", err)
		}
		defer func() { _ = tx.Rollback() }()
		if err := fn(dbent.NewTxContext(ctx, tx)); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit transaction: %w", err)
		}
		return nil
	}
}

// GetSettings 读取规则参数，缺失或非法时回落到默认值。
func (s *QuotaRequestService) GetSettings(ctx context.Context) (QuotaRequestSettings, error) {
	settings := QuotaRequestSettings{
		WeeklyFreeCount:  DefaultQuotaRequestWeeklyFreeCount,
		FreeMaxAmount:    DefaultQuotaRequestFreeMaxAmount,
		FreeBalanceLimit: DefaultQuotaRequestFreeBalanceLimit,
	}
	values, err := s.settingRepo.GetMultiple(ctx, []string{
		SettingKeyQuotaRequestWeeklyFreeCount,
		SettingKeyQuotaRequestFreeMaxAmount,
		SettingKeyQuotaRequestFreeBalanceLimit,
	})
	if err != nil {
		return settings, fmt.Errorf("load quota request settings: %w", err)
	}
	if raw := strings.TrimSpace(values[SettingKeyQuotaRequestWeeklyFreeCount]); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 && n <= MaxQuotaRequestWeeklyFreeCount {
			settings.WeeklyFreeCount = n
		}
	}
	if raw := strings.TrimSpace(values[SettingKeyQuotaRequestFreeMaxAmount]); raw != "" {
		if v, err := strconv.ParseFloat(raw, 64); err == nil && v >= 0 && v <= MaxQuotaRequestFreeMaxAmount && !math.IsNaN(v) {
			settings.FreeMaxAmount = roundQuotaAmount(v)
		}
	}
	if raw := strings.TrimSpace(values[SettingKeyQuotaRequestFreeBalanceLimit]); raw != "" {
		if v, err := strconv.ParseFloat(raw, 64); err == nil && v >= 0 && v <= MaxQuotaRequestFreeBalanceLimit && !math.IsNaN(v) {
			settings.FreeBalanceLimit = roundQuotaAmount(v)
		}
	}
	return settings, nil
}

// UpdateSettings 保存规则参数。
func (s *QuotaRequestService) UpdateSettings(ctx context.Context, settings QuotaRequestSettings) (QuotaRequestSettings, error) {
	if settings.WeeklyFreeCount < 0 || settings.WeeklyFreeCount > MaxQuotaRequestWeeklyFreeCount {
		return QuotaRequestSettings{}, ErrQuotaRequestInvalidSettings
	}
	if math.IsNaN(settings.FreeMaxAmount) || settings.FreeMaxAmount < 0 || settings.FreeMaxAmount > MaxQuotaRequestFreeMaxAmount {
		return QuotaRequestSettings{}, ErrQuotaRequestInvalidSettings
	}
	if math.IsNaN(settings.FreeBalanceLimit) || settings.FreeBalanceLimit < 0 || settings.FreeBalanceLimit > MaxQuotaRequestFreeBalanceLimit {
		return QuotaRequestSettings{}, ErrQuotaRequestInvalidSettings
	}
	settings.FreeMaxAmount = roundQuotaAmount(settings.FreeMaxAmount)
	settings.FreeBalanceLimit = roundQuotaAmount(settings.FreeBalanceLimit)
	if err := s.settingRepo.SetMultiple(ctx, map[string]string{
		SettingKeyQuotaRequestWeeklyFreeCount:  strconv.Itoa(settings.WeeklyFreeCount),
		SettingKeyQuotaRequestFreeMaxAmount:    strconv.FormatFloat(settings.FreeMaxAmount, 'f', 2, 64),
		SettingKeyQuotaRequestFreeBalanceLimit: strconv.FormatFloat(settings.FreeBalanceLimit, 'f', 2, 64),
	}); err != nil {
		return QuotaRequestSettings{}, fmt.Errorf("save quota request settings: %w", err)
	}
	return settings, nil
}

// GetOverview 返回用户本周的免审批额度使用情况、当前余额及待审批申请。
func (s *QuotaRequestService) GetOverview(ctx context.Context, userID int64) (*QuotaRequestOverview, error) {
	settings, err := s.GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	weekStart, nextReset := s.currentWeek()
	used, err := s.repo.CountAutoSince(ctx, userID, weekStart)
	if err != nil {
		return nil, err
	}
	pending, err := s.repo.GetPendingByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &QuotaRequestOverview{
		WeeklyFreeCount:  settings.WeeklyFreeCount,
		FreeMaxAmount:    settings.FreeMaxAmount,
		FreeBalanceLimit: settings.FreeBalanceLimit,
		Balance:          user.Balance,
		UsedFreeCount:    used,
		RemainingFree:    remainingFree(settings.WeeklyFreeCount, used),
		WeekStart:        weekStart,
		NextResetAt:      nextReset,
		Pending:          pending,
	}, nil
}

// Submit 提交额度申请：满足免审批条件时直接发放，否则进入待审批。
func (s *QuotaRequestService) Submit(ctx context.Context, userID int64, amount float64, reason string) (*QuotaRequest, error) {
	amount, err := normalizeQuotaAmount(amount)
	if err != nil {
		return nil, err
	}
	reason = strings.TrimSpace(reason)
	if utf8.RuneCountInString(reason) > MaxQuotaRequestReasonLength {
		return nil, ErrQuotaRequestReasonTooLong
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user.IsAdmin() {
		return nil, ErrQuotaRequestAdminNotAllowed
	}

	settings, err := s.GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	weekStart, _ := s.currentWeek()
	now := s.now()

	var created *QuotaRequest
	err = s.runInTx(ctx, func(txCtx context.Context) error {
		if err := s.repo.LockUser(txCtx, userID); err != nil {
			return err
		}
		used, err := s.repo.CountAutoSince(txCtx, userID, weekStart)
		if err != nil {
			return err
		}
		// 加锁后重新读取余额：同一用户的提交已串行化，能看到前一笔免审批发放后的余额。
		current, err := s.userRepo.GetByID(txCtx, userID)
		if err != nil {
			return err
		}

		req := &QuotaRequest{
			UserID:          userID,
			RequestedAmount: amount,
			Reason:          reason,
			CreatedAt:       now,
			UpdatedAt:       now,
		}
		if freeGrantEligible(settings, used, current.Balance, amount) {
			granted := amount
			req.Kind = QuotaRequestKindAuto
			req.Status = QuotaRequestStatusApproved
			req.GrantedAmount = &granted
			req.ReviewedAt = &now
			if err := s.repo.Create(txCtx, req); err != nil {
				return err
			}
			if err := s.userRepo.UpdateBalance(txCtx, userID, granted); err != nil {
				return fmt.Errorf("update user balance: %w", err)
			}
		} else {
			if reason == "" {
				return ErrQuotaRequestReasonRequired
			}
			req.Kind = QuotaRequestKindManual
			req.Status = QuotaRequestStatusPending
			// 唯一索引兜底：已有待审批时 Create 返回 ErrQuotaRequestPendingExists。
			if err := s.repo.Create(txCtx, req); err != nil {
				return err
			}
		}
		created = req
		return nil
	})
	if err != nil {
		return nil, err
	}

	if created.Kind == QuotaRequestKindAuto {
		s.invalidateBalanceCaches(ctx, userID)
	}
	return created, nil
}

// Cancel 用户撤回自己的待审批申请。
func (s *QuotaRequestService) Cancel(ctx context.Context, userID, id int64) error {
	return s.repo.CancelPending(ctx, id, userID)
}

// ListForUser 用户查看自己的申请记录。
func (s *QuotaRequestService) ListForUser(ctx context.Context, userID int64, params pagination.PaginationParams) ([]QuotaRequest, *pagination.PaginationResult, error) {
	params.SortBy = "created_at"
	params.SortOrder = pagination.SortOrderDesc
	return s.repo.List(ctx, QuotaRequestFilter{UserID: &userID}, params)
}

// List 管理员查看所有申请记录。
func (s *QuotaRequestService) List(ctx context.Context, filter QuotaRequestFilter, params pagination.PaginationParams) ([]QuotaRequest, *pagination.PaginationResult, error) {
	return s.repo.List(ctx, filter, params)
}

// Calendar 管理员日历视图：按天汇总。
func (s *QuotaRequestService) Calendar(ctx context.Context, filter QuotaRequestFilter, tz string) ([]QuotaRequestDaySummary, error) {
	return s.repo.DailySummary(ctx, filter, tz)
}

// CountPending 待审批数量（用于管理端提示）。
func (s *QuotaRequestService) CountPending(ctx context.Context) (int64, error) {
	return s.repo.CountPending(ctx)
}

// Approve 审批通过；amount 为空时按申请金额发放。
func (s *QuotaRequestService) Approve(ctx context.Context, reviewerID int64, id int64, amount *float64, note string) (*QuotaRequest, error) {
	note = strings.TrimSpace(note)
	if utf8.RuneCountInString(note) > MaxQuotaRequestReviewNoteLength {
		return nil, ErrQuotaRequestNoteTooLong
	}
	var granted *float64
	if amount != nil {
		v, err := normalizeQuotaAmount(*amount)
		if err != nil {
			return nil, err
		}
		granted = &v
	}

	var reviewed *QuotaRequest
	err := s.runInTx(ctx, func(txCtx context.Context) error {
		if granted == nil {
			current, err := s.repo.GetByID(txCtx, id)
			if err != nil {
				return err
			}
			v := current.RequestedAmount
			granted = &v
		}
		result, err := s.repo.ReviewPending(txCtx, QuotaRequestReview{
			ID:            id,
			Status:        QuotaRequestStatusApproved,
			GrantedAmount: granted,
			ReviewNote:    note,
			ReviewedBy:    reviewerPtr(reviewerID),
			ReviewedAt:    s.now(),
		})
		if err != nil {
			return err
		}
		if err := s.userRepo.UpdateBalance(txCtx, result.UserID, *granted); err != nil {
			return fmt.Errorf("update user balance: %w", err)
		}
		reviewed = result
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.invalidateBalanceCaches(ctx, reviewed.UserID)
	return reviewed, nil
}

// Reject 驳回申请，必须填写原因。
func (s *QuotaRequestService) Reject(ctx context.Context, reviewerID int64, id int64, note string) (*QuotaRequest, error) {
	note = strings.TrimSpace(note)
	if note == "" {
		return nil, ErrQuotaRequestRejectNoteRequired
	}
	if utf8.RuneCountInString(note) > MaxQuotaRequestReviewNoteLength {
		return nil, ErrQuotaRequestNoteTooLong
	}
	return s.repo.ReviewPending(ctx, QuotaRequestReview{
		ID:         id,
		Status:     QuotaRequestStatusRejected,
		ReviewNote: note,
		ReviewedBy: reviewerPtr(reviewerID),
		ReviewedAt: s.now(),
	})
}

func (s *QuotaRequestService) currentWeek() (time.Time, time.Time) {
	start := timezone.StartOfWeek(s.now())
	return start, start.AddDate(0, 0, 7)
}

func (s *QuotaRequestService) invalidateBalanceCaches(ctx context.Context, userID int64) {
	if s.authCacheInvalidator != nil {
		s.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, userID)
	}
	if s.billingCacheService == nil {
		return
	}
	go func() {
		cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.billingCacheService.InvalidateUserBalance(cacheCtx, userID); err != nil {
			logger.LegacyPrintf("service.quota_request", "invalidate user balance cache failed: user_id=%d err=%v", userID, err)
		}
	}()
}

// freeGrantEligible 判断本次申请能否免审批：有剩余次数、金额不超过单次上限、且当前余额不超过余额上限。
func freeGrantEligible(settings QuotaRequestSettings, used int, balance, amount float64) bool {
	return remainingFree(settings.WeeklyFreeCount, used) > 0 &&
		amount <= settings.FreeMaxAmount &&
		balance <= settings.FreeBalanceLimit
}

func remainingFree(weekly, used int) int {
	if used >= weekly {
		return 0
	}
	return weekly - used
}

func roundQuotaAmount(v float64) float64 {
	return math.Round(v*100) / 100
}

func normalizeQuotaAmount(v float64) (float64, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, ErrQuotaRequestInvalidAmount
	}
	v = roundQuotaAmount(v)
	if v < 0.01 || v > MaxQuotaRequestAmount {
		return 0, ErrQuotaRequestInvalidAmount
	}
	return v, nil
}

func reviewerPtr(id int64) *int64 {
	if id <= 0 {
		return nil
	}
	return &id
}
