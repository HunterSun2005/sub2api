package handler

import (
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// fork: 额度申请（用户端 + 管理端）。

// maxQuotaCalendarRangeDays 日历查询的最大跨度，防止一次聚合过多数据。
const maxQuotaCalendarRangeDays = 93

// QuotaRequestHandler 额度申请接口。
type QuotaRequestHandler struct {
	service *service.QuotaRequestService
}

// NewQuotaRequestHandler 创建额度申请接口。
func NewQuotaRequestHandler(svc *service.QuotaRequestService) *QuotaRequestHandler {
	return &QuotaRequestHandler{service: svc}
}

type quotaRequestDTO struct {
	ID              int64      `json:"id"`
	UserID          int64      `json:"user_id"`
	UserEmail       string     `json:"user_email,omitempty"`
	Username        string     `json:"username,omitempty"`
	Kind            string     `json:"kind"`
	Status          string     `json:"status"`
	RequestedAmount float64    `json:"requested_amount"`
	GrantedAmount   *float64   `json:"granted_amount"`
	Reason          string     `json:"reason"`
	ReviewNote      string     `json:"review_note"`
	ReviewedBy      *int64     `json:"reviewed_by,omitempty"`
	ReviewerEmail   string     `json:"reviewer_email,omitempty"`
	ReviewedAt      *time.Time `json:"reviewed_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// quotaRequestToDTO 转换为响应结构；用户端不返回审批人信息。
func quotaRequestToDTO(r *service.QuotaRequest, adminView bool) *quotaRequestDTO {
	if r == nil {
		return nil
	}
	out := &quotaRequestDTO{
		ID:              r.ID,
		UserID:          r.UserID,
		Kind:            r.Kind,
		Status:          r.Status,
		RequestedAmount: r.RequestedAmount,
		GrantedAmount:   r.GrantedAmount,
		Reason:          r.Reason,
		ReviewNote:      r.ReviewNote,
		ReviewedAt:      r.ReviewedAt,
		CreatedAt:       r.CreatedAt,
		UpdatedAt:       r.UpdatedAt,
	}
	if adminView {
		out.UserEmail = r.UserEmail
		out.Username = r.Username
		out.ReviewedBy = r.ReviewedBy
		out.ReviewerEmail = r.ReviewerEmail
	}
	return out
}

func quotaRequestsToDTO(items []service.QuotaRequest, adminView bool) []*quotaRequestDTO {
	out := make([]*quotaRequestDTO, 0, len(items))
	for i := range items {
		out = append(out, quotaRequestToDTO(&items[i], adminView))
	}
	return out
}

func quotaRequestPageResult(p *pagination.PaginationResult) *response.PaginationResult {
	if p == nil {
		return &response.PaginationResult{}
	}
	return &response.PaginationResult{Total: p.Total, Page: p.Page, PageSize: p.PageSize, Pages: p.Pages}
}

// ---------------------------------------------------------------------------
// 用户端
// ---------------------------------------------------------------------------

// GetOverview GET /api/v1/quota-requests/overview
func (h *QuotaRequestHandler) GetOverview(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	overview, err := h.service.GetOverview(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{
		"weekly_free_count":  overview.WeeklyFreeCount,
		"free_max_amount":    overview.FreeMaxAmount,
		"free_balance_limit": overview.FreeBalanceLimit,
		"balance":            overview.Balance,
		"used_free_count":    overview.UsedFreeCount,
		"remaining_free":     overview.RemainingFree,
		"week_start":         overview.WeekStart,
		"next_reset_at":      overview.NextResetAt,
		"pending":            quotaRequestToDTO(overview.Pending, false),
	})
}

// ListMine GET /api/v1/quota-requests
func (h *QuotaRequestHandler) ListMine(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	page, pageSize := response.ParsePagination(c)
	items, result, err := h.service.ListForUser(c.Request.Context(), subject.UserID, pagination.PaginationParams{Page: page, PageSize: pageSize})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.PaginatedWithResult(c, quotaRequestsToDTO(items, false), quotaRequestPageResult(result))
}

type submitQuotaRequestRequest struct {
	Amount float64 `json:"amount" binding:"required"`
	Reason string  `json:"reason"`
}

// Submit POST /api/v1/quota-requests
func (h *QuotaRequestHandler) Submit(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req submitQuotaRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	created, err := h.service.Submit(c.Request.Context(), subject.UserID, req.Amount, req.Reason)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, quotaRequestToDTO(created, false))
}

// Cancel POST /api/v1/quota-requests/:id/cancel
func (h *QuotaRequestHandler) Cancel(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, ok := parseQuotaRequestID(c)
	if !ok {
		return
	}
	if err := h.service.Cancel(c.Request.Context(), subject.UserID, id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"id": id, "status": service.QuotaRequestStatusCancelled})
}

// ---------------------------------------------------------------------------
// 管理端
// ---------------------------------------------------------------------------

// AdminList GET /api/v1/admin/quota-requests
func (h *QuotaRequestHandler) AdminList(c *gin.Context) {
	filter, ok := parseQuotaRequestFilter(c, false)
	if !ok {
		return
	}
	page, pageSize := response.ParsePagination(c)
	params := pagination.PaginationParams{
		Page:      page,
		PageSize:  pageSize,
		SortBy:    c.DefaultQuery("sort_by", "created_at"),
		SortOrder: c.DefaultQuery("sort_order", pagination.SortOrderDesc),
	}
	items, result, err := h.service.List(c.Request.Context(), filter, params)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.PaginatedWithResult(c, quotaRequestsToDTO(items, true), quotaRequestPageResult(result))
}

// AdminCalendar GET /api/v1/admin/quota-requests/calendar
func (h *QuotaRequestHandler) AdminCalendar(c *gin.Context) {
	filter, ok := parseQuotaRequestFilter(c, true)
	if !ok {
		return
	}
	days, err := h.service.Calendar(c.Request.Context(), filter, c.Query("timezone"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"days": days})
}

// AdminPendingCount GET /api/v1/admin/quota-requests/pending-count
func (h *QuotaRequestHandler) AdminPendingCount(c *gin.Context) {
	count, err := h.service.CountPending(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"count": count})
}

type approveQuotaRequestRequest struct {
	Amount *float64 `json:"amount"`
	Note   string   `json:"note"`
}

// AdminApprove POST /api/v1/admin/quota-requests/:id/approve
func (h *QuotaRequestHandler) AdminApprove(c *gin.Context) {
	id, ok := parseQuotaRequestID(c)
	if !ok {
		return
	}
	var req approveQuotaRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	reviewed, err := h.service.Approve(c.Request.Context(), reviewerID(c), id, req.Amount, req.Note)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, quotaRequestToDTO(reviewed, true))
}

type rejectQuotaRequestRequest struct {
	Note string `json:"note"`
}

// AdminReject POST /api/v1/admin/quota-requests/:id/reject
func (h *QuotaRequestHandler) AdminReject(c *gin.Context) {
	id, ok := parseQuotaRequestID(c)
	if !ok {
		return
	}
	var req rejectQuotaRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	reviewed, err := h.service.Reject(c.Request.Context(), reviewerID(c), id, req.Note)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, quotaRequestToDTO(reviewed, true))
}

// AdminGetSettings GET /api/v1/admin/quota-requests/settings
func (h *QuotaRequestHandler) AdminGetSettings(c *gin.Context) {
	settings, err := h.service.GetSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, settings)
}

// AdminUpdateSettings PUT /api/v1/admin/quota-requests/settings
func (h *QuotaRequestHandler) AdminUpdateSettings(c *gin.Context) {
	// 以当前设置为底再解析请求体：请求中缺省的字段保持原值（兼容尚未刷新的旧版管理页面）。
	req, err := h.service.GetSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	settings, err := h.service.UpdateSettings(c.Request.Context(), req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, settings)
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func reviewerID(c *gin.Context) int64 {
	if subject, ok := middleware2.GetAuthSubjectFromContext(c); ok {
		return subject.UserID
	}
	return 0
}

func parseQuotaRequestID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid quota request id")
		return 0, false
	}
	return id, true
}

var (
	quotaRequestKinds    = map[string]bool{service.QuotaRequestKindAuto: true, service.QuotaRequestKindManual: true}
	quotaRequestStatuses = map[string]bool{
		service.QuotaRequestStatusApproved:  true,
		service.QuotaRequestStatusPending:   true,
		service.QuotaRequestStatusRejected:  true,
		service.QuotaRequestStatusCancelled: true,
	}
)

// parseQuotaRequestFilter 解析过滤参数。start_date/end_date 为 YYYY-MM-DD（含首尾两天），
// 按 timezone 参数（缺省为系统时区）解释。requireRange 为 true 时（日历）必须给出且跨度受限。
func parseQuotaRequestFilter(c *gin.Context, requireRange bool) (service.QuotaRequestFilter, bool) {
	filter := service.QuotaRequestFilter{Search: strings.TrimSpace(c.Query("search"))}

	if kind := strings.TrimSpace(c.Query("kind")); kind != "" {
		if !quotaRequestKinds[kind] {
			response.BadRequest(c, "Invalid kind")
			return filter, false
		}
		filter.Kind = kind
	}
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		if !quotaRequestStatuses[status] {
			response.BadRequest(c, "Invalid status")
			return filter, false
		}
		filter.Status = status
	}
	if raw := strings.TrimSpace(c.Query("user_id")); raw != "" {
		userID, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || userID <= 0 {
			response.BadRequest(c, "Invalid user_id")
			return filter, false
		}
		filter.UserID = &userID
	}

	userTZ := c.Query("timezone")
	if raw := strings.TrimSpace(c.Query("start_date")); raw != "" {
		start, err := timezone.ParseInUserLocation("2006-01-02", raw, userTZ)
		if err != nil {
			response.BadRequest(c, "Invalid start_date, expected YYYY-MM-DD")
			return filter, false
		}
		filter.Start = &start
	}
	if raw := strings.TrimSpace(c.Query("end_date")); raw != "" {
		end, err := timezone.ParseInUserLocation("2006-01-02", raw, userTZ)
		if err != nil {
			response.BadRequest(c, "Invalid end_date, expected YYYY-MM-DD")
			return filter, false
		}
		end = end.AddDate(0, 0, 1) // 含结束当天
		filter.End = &end
	}
	if filter.Start != nil && filter.End != nil && !filter.End.After(*filter.Start) {
		response.BadRequest(c, "end_date must not be before start_date")
		return filter, false
	}
	if requireRange {
		if filter.Start == nil || filter.End == nil {
			response.BadRequest(c, "start_date and end_date are required")
			return filter, false
		}
		if filter.End.Sub(*filter.Start) > maxQuotaCalendarRangeDays*24*time.Hour {
			response.BadRequest(c, "date range is too large")
			return filter, false
		}
	}
	return filter, true
}
