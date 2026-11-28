package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func newQuotaFilterContext(rawQuery string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/quota-requests?"+rawQuery, nil)
	return c, rec
}

func TestParseQuotaRequestFilterDateRangeIsInclusiveInRequestedTimezone(t *testing.T) {
	c, _ := newQuotaFilterContext("start_date=2026-11-01&end_date=2026-11-30&timezone=Asia/Shanghai&kind=manual&status=pending&search=%20bob%20&user_id=7")

	filter, ok := parseQuotaRequestFilter(c, true)

	require.True(t, ok)
	loc, err := time.LoadLocation("Asia/Shanghai")
	require.NoError(t, err)
	require.True(t, filter.Start.Equal(time.Date(2026, 11, 1, 0, 0, 0, 0, loc)))
	require.True(t, filter.End.Equal(time.Date(2026, 12, 1, 0, 0, 0, 0, loc)), "end date is inclusive")
	require.Equal(t, service.QuotaRequestKindManual, filter.Kind)
	require.Equal(t, service.QuotaRequestStatusPending, filter.Status)
	require.Equal(t, "bob", filter.Search)
	require.Equal(t, int64(7), *filter.UserID)
}

func TestParseQuotaRequestFilterRejectsBadInput(t *testing.T) {
	cases := map[string]bool{
		"kind=unknown":          false,
		"status=done":           false,
		"user_id=abc":           false,
		"start_date=2026/11/01": false,
		"start_date=2026-11-10&end_date=2026-11-01": false,
		"start_date=2026-01-01&end_date=2026-06-30": true, // 列表不限跨度
		"start_date=2026-11-01":                     true, // 列表允许只给一端
		"":                                          true,
	}
	for query, wantOK := range cases {
		c, rec := newQuotaFilterContext(query)
		_, ok := parseQuotaRequestFilter(c, false)
		require.Equalf(t, wantOK, ok, "query=%q", query)
		if !wantOK {
			require.Equalf(t, http.StatusBadRequest, rec.Code, "query=%q", query)
		}
	}
}

func TestParseQuotaRequestFilterCalendarRequiresBoundedRange(t *testing.T) {
	for _, query := range []string{
		"",
		"start_date=2026-11-01",
		"start_date=2026-01-01&end_date=2026-06-30",
	} {
		c, rec := newQuotaFilterContext(query)
		_, ok := parseQuotaRequestFilter(c, true)
		require.Falsef(t, ok, "query=%q", query)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	}

	c, _ := newQuotaFilterContext("start_date=2026-10-27&end_date=2026-12-07")
	_, ok := parseQuotaRequestFilter(c, true)
	require.True(t, ok, "a 6-week calendar grid fits within the limit")
}

func TestQuotaRequestDTOHidesReviewerForUsers(t *testing.T) {
	reviewer := int64(1)
	req := &service.QuotaRequest{
		ID:            3,
		UserID:        10,
		UserEmail:     "u@example.com",
		Username:      "u",
		Kind:          service.QuotaRequestKindManual,
		Status:        service.QuotaRequestStatusRejected,
		ReviewNote:    "no",
		ReviewedBy:    &reviewer,
		ReviewerEmail: "admin@example.com",
	}

	userView := quotaRequestToDTO(req, false)
	require.Empty(t, userView.ReviewerEmail)
	require.Nil(t, userView.ReviewedBy)
	require.Empty(t, userView.UserEmail)
	require.Equal(t, "no", userView.ReviewNote, "users still see the review note")

	adminView := quotaRequestToDTO(req, true)
	require.Equal(t, "admin@example.com", adminView.ReviewerEmail)
	require.Equal(t, "u@example.com", adminView.UserEmail)

	require.Nil(t, quotaRequestToDTO(nil, true))
}
