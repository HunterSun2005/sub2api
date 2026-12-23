//go:build unit

package service

import (
	"context"
	"math"
	"sort"
	"strconv"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// fakes
// ---------------------------------------------------------------------------

type quotaRepoFake struct {
	items  []*QuotaRequest
	nextID int64
	locked []int64
}

func (r *quotaRepoFake) LockUser(_ context.Context, userID int64) error {
	r.locked = append(r.locked, userID)
	return nil
}

func (r *quotaRepoFake) CountAutoSince(_ context.Context, userID int64, since time.Time) (int, error) {
	n := 0
	for _, it := range r.items {
		if it.UserID == userID && it.Kind == QuotaRequestKindAuto && !it.CreatedAt.Before(since) {
			n++
		}
	}
	return n, nil
}

func (r *quotaRepoFake) Create(_ context.Context, req *QuotaRequest) error {
	if req.Status == QuotaRequestStatusPending {
		for _, it := range r.items {
			if it.UserID == req.UserID && it.Status == QuotaRequestStatusPending {
				return ErrQuotaRequestPendingExists
			}
		}
	}
	r.nextID++
	req.ID = r.nextID
	cp := *req
	r.items = append(r.items, &cp)
	return nil
}

func (r *quotaRepoFake) find(id int64) *QuotaRequest {
	for _, it := range r.items {
		if it.ID == id {
			return it
		}
	}
	return nil
}

func (r *quotaRepoFake) GetByID(_ context.Context, id int64) (*QuotaRequest, error) {
	if it := r.find(id); it != nil {
		cp := *it
		return &cp, nil
	}
	return nil, ErrQuotaRequestNotFound
}

func (r *quotaRepoFake) GetPendingByUser(_ context.Context, userID int64) (*QuotaRequest, error) {
	for _, it := range r.items {
		if it.UserID == userID && it.Status == QuotaRequestStatusPending {
			cp := *it
			return &cp, nil
		}
	}
	return nil, nil
}

func (r *quotaRepoFake) ReviewPending(_ context.Context, review QuotaRequestReview) (*QuotaRequest, error) {
	it := r.find(review.ID)
	if it == nil {
		return nil, ErrQuotaRequestNotFound
	}
	if it.Status != QuotaRequestStatusPending {
		return nil, ErrQuotaRequestNotPending
	}
	it.Status = review.Status
	it.GrantedAmount = review.GrantedAmount
	it.ReviewNote = review.ReviewNote
	it.ReviewedBy = review.ReviewedBy
	at := review.ReviewedAt
	it.ReviewedAt = &at
	cp := *it
	return &cp, nil
}

func (r *quotaRepoFake) CancelPending(_ context.Context, id, userID int64) error {
	it := r.find(id)
	if it == nil || it.UserID != userID {
		return ErrQuotaRequestNotFound
	}
	if it.Status != QuotaRequestStatusPending {
		return ErrQuotaRequestNotPending
	}
	it.Status = QuotaRequestStatusCancelled
	return nil
}

func (r *quotaRepoFake) List(_ context.Context, filter QuotaRequestFilter, params pagination.PaginationParams) ([]QuotaRequest, *pagination.PaginationResult, error) {
	out := make([]QuotaRequest, 0)
	for _, it := range r.items {
		if filter.UserID != nil && it.UserID != *filter.UserID {
			continue
		}
		out = append(out, *it)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out, &pagination.PaginationResult{Total: int64(len(out)), Page: 1, PageSize: params.Limit()}, nil
}

func (r *quotaRepoFake) DailySummary(context.Context, QuotaRequestFilter, string) ([]QuotaRequestDaySummary, error) {
	return nil, nil
}

func (r *quotaRepoFake) CountPending(context.Context) (int64, error) {
	var n int64
	for _, it := range r.items {
		if it.Status == QuotaRequestStatusPending {
			n++
		}
	}
	return n, nil
}

type quotaUserRepoFake struct {
	UserRepository // 未实现的方法调用会 panic
	users          map[int64]*User
}

func (r *quotaUserRepoFake) GetByID(_ context.Context, id int64) (*User, error) {
	if u, ok := r.users[id]; ok {
		cp := *u
		return &cp, nil
	}
	return nil, ErrUserNotFound
}

func (r *quotaUserRepoFake) UpdateBalance(_ context.Context, id int64, amount float64) error {
	u, ok := r.users[id]
	if !ok {
		return ErrUserNotFound
	}
	u.Balance += amount
	return nil
}

type quotaSettingRepoFake struct {
	SettingRepository
	values map[string]string
}

func (r *quotaSettingRepoFake) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := r.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (r *quotaSettingRepoFake) SetMultiple(_ context.Context, settings map[string]string) error {
	for k, v := range settings {
		r.values[k] = v
	}
	return nil
}

type quotaTestEnv struct {
	svc      *QuotaRequestService
	repo     *quotaRepoFake
	users    *quotaUserRepoFake
	settings *quotaSettingRepoFake
	now      time.Time
}

const (
	quotaTestUserID  int64 = 10
	quotaTestAdminID int64 = 1
)

func newQuotaTestEnv(t *testing.T) *quotaTestEnv {
	t.Helper()
	env := &quotaTestEnv{
		repo: &quotaRepoFake{},
		users: &quotaUserRepoFake{users: map[int64]*User{
			quotaTestUserID:  {ID: quotaTestUserID, Role: RoleUser, Balance: 5},
			quotaTestAdminID: {ID: quotaTestAdminID, Role: RoleAdmin},
		}},
		settings: &quotaSettingRepoFake{values: map[string]string{}},
		// 2026-11-25 是周三
		now: time.Date(2026, 11, 25, 15, 0, 0, 0, timezone.Location()),
	}
	env.svc = NewQuotaRequestService(env.repo, env.users, env.settings, nil, nil, nil)
	env.svc.runInTx = func(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) }
	env.svc.now = func() time.Time { return env.now }
	return env
}

func (e *quotaTestEnv) balance() float64 {
	return e.users.users[quotaTestUserID].Balance
}

// ---------------------------------------------------------------------------
// tests
// ---------------------------------------------------------------------------

func TestQuotaRequestSubmitAutoApprovesWithinWeeklyAllowance(t *testing.T) {
	env := newQuotaTestEnv(t)
	ctx := context.Background()

	first, err := env.svc.Submit(ctx, quotaTestUserID, 100, "")
	require.NoError(t, err)
	require.Equal(t, QuotaRequestKindAuto, first.Kind)
	require.Equal(t, QuotaRequestStatusApproved, first.Status)
	require.NotNil(t, first.GrantedAmount)
	require.InDelta(t, 100, *first.GrantedAmount, 1e-9)
	require.NotNil(t, first.ReviewedAt)
	require.Equal(t, []int64{quotaTestUserID}, env.repo.locked, "auto submit must lock the user")

	second, err := env.svc.Submit(ctx, quotaTestUserID, 30.456, "")
	require.NoError(t, err)
	require.Equal(t, QuotaRequestKindAuto, second.Kind)
	require.InDelta(t, 30.46, second.RequestedAmount, 1e-9, "amount is rounded to cents")

	require.InDelta(t, 5+100+30.46, env.balance(), 1e-9)

	overview, err := env.svc.GetOverview(ctx, quotaTestUserID)
	require.NoError(t, err)
	require.Equal(t, 2, overview.UsedFreeCount)
	require.Equal(t, 0, overview.RemainingFree)
	require.Equal(t, time.Monday, overview.WeekStart.Weekday())
	require.Equal(t, 0, overview.WeekStart.Hour())
	require.Equal(t, overview.WeekStart.AddDate(0, 0, 7), overview.NextResetAt)
}

func TestQuotaRequestSubmitNeedsApprovalWhenAllowanceUsedUp(t *testing.T) {
	env := newQuotaTestEnv(t)
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		_, err := env.svc.Submit(ctx, quotaTestUserID, 10, "")
		require.NoError(t, err)
	}

	_, err := env.svc.Submit(ctx, quotaTestUserID, 10, "  ")
	require.ErrorIs(t, err, ErrQuotaRequestReasonRequired)

	req, err := env.svc.Submit(ctx, quotaTestUserID, 10, "  project deadline  ")
	require.NoError(t, err)
	require.Equal(t, QuotaRequestKindManual, req.Kind)
	require.Equal(t, QuotaRequestStatusPending, req.Status)
	require.Nil(t, req.GrantedAmount)
	require.Equal(t, "project deadline", req.Reason)
	require.InDelta(t, 25, env.balance(), 1e-9, "pending request must not change balance")
}

func TestQuotaRequestSubmitOverFreeLimitNeedsApprovalAndKeepsAllowance(t *testing.T) {
	env := newQuotaTestEnv(t)
	ctx := context.Background()

	_, err := env.svc.Submit(ctx, quotaTestUserID, 100.01, "")
	require.ErrorIs(t, err, ErrQuotaRequestReasonRequired)

	req, err := env.svc.Submit(ctx, quotaTestUserID, 500, "need more")
	require.NoError(t, err)
	require.Equal(t, QuotaRequestKindManual, req.Kind)

	overview, err := env.svc.GetOverview(ctx, quotaTestUserID)
	require.NoError(t, err)
	require.Equal(t, 2, overview.RemainingFree, "manual requests do not consume free allowance")
	require.NotNil(t, overview.Pending)
	require.Equal(t, req.ID, overview.Pending.ID)

	// 有待审批时仍可使用免审批额度
	auto, err := env.svc.Submit(ctx, quotaTestUserID, 50, "")
	require.NoError(t, err)
	require.Equal(t, QuotaRequestKindAuto, auto.Kind)
}

func TestQuotaRequestSubmitRejectsSecondPending(t *testing.T) {
	env := newQuotaTestEnv(t)
	ctx := context.Background()

	_, err := env.svc.Submit(ctx, quotaTestUserID, 500, "first")
	require.NoError(t, err)
	_, err = env.svc.Submit(ctx, quotaTestUserID, 600, "second")
	require.ErrorIs(t, err, ErrQuotaRequestPendingExists)
}

func TestQuotaRequestAllowanceResetsOnMonday(t *testing.T) {
	env := newQuotaTestEnv(t)
	ctx := context.Background()

	// 上周日 23:59 用掉两次
	env.now = time.Date(2026, 11, 22, 23, 59, 0, 0, timezone.Location())
	for i := 0; i < 2; i++ {
		_, err := env.svc.Submit(ctx, quotaTestUserID, 10, "")
		require.NoError(t, err)
	}
	overview, err := env.svc.GetOverview(ctx, quotaTestUserID)
	require.NoError(t, err)
	require.Equal(t, 0, overview.RemainingFree)

	// 周一 00:00 重置
	env.now = time.Date(2026, 11, 23, 0, 0, 0, 0, timezone.Location())
	overview, err = env.svc.GetOverview(ctx, quotaTestUserID)
	require.NoError(t, err)
	require.Equal(t, 2, overview.RemainingFree)

	req, err := env.svc.Submit(ctx, quotaTestUserID, 10, "")
	require.NoError(t, err)
	require.Equal(t, QuotaRequestKindAuto, req.Kind)
}

func TestQuotaRequestSubmitValidation(t *testing.T) {
	env := newQuotaTestEnv(t)
	ctx := context.Background()

	for _, amount := range []float64{0, -1, 0.004, MaxQuotaRequestAmount + 1} {
		_, err := env.svc.Submit(ctx, quotaTestUserID, amount, "x")
		require.ErrorIsf(t, err, ErrQuotaRequestInvalidAmount, "amount=%v", amount)
	}

	long := make([]rune, MaxQuotaRequestReasonLength+1)
	for i := range long {
		long[i] = '字'
	}
	_, err := env.svc.Submit(ctx, quotaTestUserID, 500, string(long))
	require.ErrorIs(t, err, ErrQuotaRequestReasonTooLong)

	_, err = env.svc.Submit(ctx, quotaTestAdminID, 10, "")
	require.ErrorIs(t, err, ErrQuotaRequestAdminNotAllowed)

	_, err = env.svc.Submit(ctx, 999, 10, "")
	require.ErrorIs(t, err, ErrUserNotFound)
	require.Empty(t, env.repo.items)
}

func TestQuotaRequestApproveWithAdjustedAmount(t *testing.T) {
	env := newQuotaTestEnv(t)
	ctx := context.Background()
	req, err := env.svc.Submit(ctx, quotaTestUserID, 500, "need more")
	require.NoError(t, err)

	adjusted := 300.0
	reviewed, err := env.svc.Approve(ctx, quotaTestAdminID, req.ID, &adjusted, " ok ")
	require.NoError(t, err)
	require.Equal(t, QuotaRequestStatusApproved, reviewed.Status)
	require.InDelta(t, 300, *reviewed.GrantedAmount, 1e-9)
	require.Equal(t, "ok", reviewed.ReviewNote)
	require.Equal(t, quotaTestAdminID, *reviewed.ReviewedBy)
	require.InDelta(t, 305, env.balance(), 1e-9)

	_, err = env.svc.Approve(ctx, quotaTestAdminID, req.ID, nil, "")
	require.ErrorIs(t, err, ErrQuotaRequestNotPending)
	require.InDelta(t, 305, env.balance(), 1e-9, "double approval must not grant twice")
}

func TestQuotaRequestApproveDefaultsToRequestedAmount(t *testing.T) {
	env := newQuotaTestEnv(t)
	ctx := context.Background()
	req, err := env.svc.Submit(ctx, quotaTestUserID, 250, "need more")
	require.NoError(t, err)

	reviewed, err := env.svc.Approve(ctx, quotaTestAdminID, req.ID, nil, "")
	require.NoError(t, err)
	require.InDelta(t, 250, *reviewed.GrantedAmount, 1e-9)
	require.InDelta(t, 255, env.balance(), 1e-9)

	zero := 0.0
	req2, err := env.svc.Submit(ctx, quotaTestUserID, 250, "again")
	require.NoError(t, err)
	_, err = env.svc.Approve(ctx, quotaTestAdminID, req2.ID, &zero, "")
	require.ErrorIs(t, err, ErrQuotaRequestInvalidAmount)

	_, err = env.svc.Approve(ctx, quotaTestAdminID, 999, nil, "")
	require.ErrorIs(t, err, ErrQuotaRequestNotFound)
}

func TestQuotaRequestRejectRequiresNote(t *testing.T) {
	env := newQuotaTestEnv(t)
	ctx := context.Background()
	req, err := env.svc.Submit(ctx, quotaTestUserID, 500, "need more")
	require.NoError(t, err)

	_, err = env.svc.Reject(ctx, quotaTestAdminID, req.ID, "   ")
	require.ErrorIs(t, err, ErrQuotaRequestRejectNoteRequired)

	reviewed, err := env.svc.Reject(ctx, quotaTestAdminID, req.ID, "too much")
	require.NoError(t, err)
	require.Equal(t, QuotaRequestStatusRejected, reviewed.Status)
	require.Equal(t, "too much", reviewed.ReviewNote)
	require.Nil(t, reviewed.GrantedAmount)
	require.InDelta(t, 5, env.balance(), 1e-9)

	// 驳回后可以再次提交
	_, err = env.svc.Submit(ctx, quotaTestUserID, 200, "try again")
	require.NoError(t, err)
}

func TestQuotaRequestCancelPending(t *testing.T) {
	env := newQuotaTestEnv(t)
	ctx := context.Background()
	req, err := env.svc.Submit(ctx, quotaTestUserID, 500, "need more")
	require.NoError(t, err)

	require.ErrorIs(t, env.svc.Cancel(ctx, quotaTestAdminID, req.ID), ErrQuotaRequestNotFound)
	require.NoError(t, env.svc.Cancel(ctx, quotaTestUserID, req.ID))
	require.ErrorIs(t, env.svc.Cancel(ctx, quotaTestUserID, req.ID), ErrQuotaRequestNotPending)

	_, err = env.svc.Approve(ctx, quotaTestAdminID, req.ID, nil, "")
	require.ErrorIs(t, err, ErrQuotaRequestNotPending)
}

func TestQuotaRequestSettings(t *testing.T) {
	env := newQuotaTestEnv(t)
	ctx := context.Background()

	settings, err := env.svc.GetSettings(ctx)
	require.NoError(t, err)
	require.Equal(t, QuotaRequestSettings{WeeklyFreeCount: 2, FreeMaxAmount: 100, FreeBalanceLimit: 200}, settings)

	saved, err := env.svc.UpdateSettings(ctx, QuotaRequestSettings{WeeklyFreeCount: 1, FreeMaxAmount: 20.555, FreeBalanceLimit: 300.004})
	require.NoError(t, err)
	require.InDelta(t, 20.56, saved.FreeMaxAmount, 1e-9)
	require.InDelta(t, 300, saved.FreeBalanceLimit, 1e-9)
	require.Equal(t, "1", env.settings.values[SettingKeyQuotaRequestWeeklyFreeCount])
	require.Equal(t, "300.00", env.settings.values[SettingKeyQuotaRequestFreeBalanceLimit])

	req, err := env.svc.Submit(ctx, quotaTestUserID, 20.56, "")
	require.NoError(t, err)
	require.Equal(t, QuotaRequestKindAuto, req.Kind)
	_, err = env.svc.Submit(ctx, quotaTestUserID, 1, "")
	require.ErrorIs(t, err, ErrQuotaRequestReasonRequired, "weekly allowance of 1 is used up")

	for _, bad := range []QuotaRequestSettings{
		{WeeklyFreeCount: -1, FreeMaxAmount: 10},
		{WeeklyFreeCount: MaxQuotaRequestWeeklyFreeCount + 1, FreeMaxAmount: 10},
		{WeeklyFreeCount: 1, FreeMaxAmount: -1},
		{WeeklyFreeCount: 1, FreeMaxAmount: MaxQuotaRequestFreeMaxAmount + 1},
		{WeeklyFreeCount: 1, FreeMaxAmount: 10, FreeBalanceLimit: -1},
		{WeeklyFreeCount: 1, FreeMaxAmount: 10, FreeBalanceLimit: MaxQuotaRequestFreeBalanceLimit + 1},
		{WeeklyFreeCount: 1, FreeMaxAmount: 10, FreeBalanceLimit: math.NaN()},
	} {
		_, err := env.svc.UpdateSettings(ctx, bad)
		require.ErrorIsf(t, err, ErrQuotaRequestInvalidSettings, "%+v", bad)
	}

	// 存储中的非法值回落到默认值
	env.settings.values[SettingKeyQuotaRequestWeeklyFreeCount] = "abc"
	env.settings.values[SettingKeyQuotaRequestFreeMaxAmount] = strconv.Itoa(-5)
	env.settings.values[SettingKeyQuotaRequestFreeBalanceLimit] = "-1"
	settings, err = env.svc.GetSettings(ctx)
	require.NoError(t, err)
	require.Equal(t, QuotaRequestSettings{WeeklyFreeCount: 2, FreeMaxAmount: 100, FreeBalanceLimit: 200}, settings)
}

func TestQuotaRequestZeroWeeklyAllowanceAlwaysNeedsApproval(t *testing.T) {
	env := newQuotaTestEnv(t)
	ctx := context.Background()
	_, err := env.svc.UpdateSettings(ctx, QuotaRequestSettings{WeeklyFreeCount: 0, FreeMaxAmount: 100})
	require.NoError(t, err)

	_, err = env.svc.Submit(ctx, quotaTestUserID, 1, "")
	require.ErrorIs(t, err, ErrQuotaRequestReasonRequired)
	req, err := env.svc.Submit(ctx, quotaTestUserID, 1, "why")
	require.NoError(t, err)
	require.Equal(t, QuotaRequestKindManual, req.Kind)
}

func TestQuotaRequestBalanceAboveLimitNeedsApproval(t *testing.T) {
	env := newQuotaTestEnv(t)
	ctx := context.Background()
	env.users.users[quotaTestUserID].Balance = 200.01

	overview, err := env.svc.GetOverview(ctx, quotaTestUserID)
	require.NoError(t, err)
	require.InDelta(t, 200, overview.FreeBalanceLimit, 1e-9, "default balance limit is $200")
	require.InDelta(t, 200.01, overview.Balance, 1e-9)

	_, err = env.svc.Submit(ctx, quotaTestUserID, 10, "")
	require.ErrorIs(t, err, ErrQuotaRequestReasonRequired, "balance over the limit cannot use a free grant")

	req, err := env.svc.Submit(ctx, quotaTestUserID, 10, "still need more")
	require.NoError(t, err)
	require.Equal(t, QuotaRequestKindManual, req.Kind)
	require.InDelta(t, 200.01, env.balance(), 1e-9)

	overview, err = env.svc.GetOverview(ctx, quotaTestUserID)
	require.NoError(t, err)
	require.Equal(t, 2, overview.RemainingFree, "manual requests do not consume free allowance")
}

func TestQuotaRequestBalanceAtLimitStillAutoApproves(t *testing.T) {
	env := newQuotaTestEnv(t)
	ctx := context.Background()
	env.users.users[quotaTestUserID].Balance = 200

	req, err := env.svc.Submit(ctx, quotaTestUserID, 50, "")
	require.NoError(t, err)
	require.Equal(t, QuotaRequestKindAuto, req.Kind, "only a balance strictly above the limit blocks free grants")
	require.InDelta(t, 250, env.balance(), 1e-9)
}

func TestQuotaRequestBalanceLimitUsesBalanceAfterPreviousGrant(t *testing.T) {
	env := newQuotaTestEnv(t)
	ctx := context.Background()
	_, err := env.svc.UpdateSettings(ctx, QuotaRequestSettings{WeeklyFreeCount: 5, FreeMaxAmount: 100, FreeBalanceLimit: 100})
	require.NoError(t, err)

	first, err := env.svc.Submit(ctx, quotaTestUserID, 100, "")
	require.NoError(t, err)
	require.Equal(t, QuotaRequestKindAuto, first.Kind)
	require.InDelta(t, 105, env.balance(), 1e-9)

	_, err = env.svc.Submit(ctx, quotaTestUserID, 10, "")
	require.ErrorIs(t, err, ErrQuotaRequestReasonRequired, "the grant pushed the balance over the limit")
}
