package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

// fork: 额度申请仓储（raw SQL）。通过 clientFromContext 参与调用方的 Ent 事务。
type quotaRequestRepository struct {
	client *dbent.Client
}

// NewQuotaRequestRepository 创建额度申请仓储。
func NewQuotaRequestRepository(client *dbent.Client) service.QuotaRequestRepository {
	return &quotaRequestRepository{client: client}
}

const quotaRequestSelectColumns = `
	qr.id, qr.user_id, COALESCE(u.email, ''), COALESCE(u.username, ''),
	qr.kind, qr.status, qr.requested_amount, qr.granted_amount,
	qr.reason, qr.review_note, qr.reviewed_by, COALESCE(rv.email, ''),
	qr.reviewed_at, qr.created_at, qr.updated_at`

const quotaRequestFromClause = `
	FROM quota_requests qr
	LEFT JOIN users u ON u.id = qr.user_id
	LEFT JOIN users rv ON rv.id = qr.reviewed_by`

func (r *quotaRequestRepository) LockUser(ctx context.Context, userID int64) error {
	if dbent.TxFromContext(ctx) == nil {
		return errors.New("quota request LockUser requires a transaction")
	}
	// 事务级 advisory lock：只串行化同一用户的额度申请，不锁 users 行，避免阻塞计费扣款。
	_, err := clientFromContext(ctx, r.client).ExecContext(ctx,
		`SELECT pg_advisory_xact_lock(hashtextextended('quota_request:' || $1::text, 0))`, userID)
	return err
}

func (r *quotaRequestRepository) CountAutoSince(ctx context.Context, userID int64, since time.Time) (int, error) {
	var count int
	err := scanSingleRow(ctx, clientFromContext(ctx, r.client),
		`SELECT COUNT(*) FROM quota_requests WHERE user_id = $1 AND kind = $2 AND created_at >= $3`,
		[]any{userID, service.QuotaRequestKindAuto, since.UTC()}, &count)
	return count, err
}

func (r *quotaRequestRepository) Create(ctx context.Context, req *service.QuotaRequest) error {
	createdAt := req.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now()
	}
	updatedAt := req.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}
	err := scanSingleRow(ctx, clientFromContext(ctx, r.client), `
		INSERT INTO quota_requests
			(user_id, kind, status, requested_amount, granted_amount, reason, review_note, reviewed_by, reviewed_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id`,
		[]any{req.UserID, req.Kind, req.Status, req.RequestedAmount, quotaNullFloat(req.GrantedAmount),
			req.Reason, req.ReviewNote, nullInt64Ptr(req.ReviewedBy), quotaNullTime(req.ReviewedAt),
			createdAt.UTC(), updatedAt.UTC()},
		&req.ID)
	if isUniqueConstraintViolation(err) {
		return service.ErrQuotaRequestPendingExists
	}
	return err
}

func (r *quotaRequestRepository) GetByID(ctx context.Context, id int64) (*service.QuotaRequest, error) {
	return r.getOne(ctx, `WHERE qr.id = $1`, id)
}

func (r *quotaRequestRepository) GetPendingByUser(ctx context.Context, userID int64) (*service.QuotaRequest, error) {
	req, err := r.getOne(ctx, `WHERE qr.user_id = $1 AND qr.status = $2`, userID, service.QuotaRequestStatusPending)
	if errors.Is(err, service.ErrQuotaRequestNotFound) {
		return nil, nil
	}
	return req, err
}

func (r *quotaRequestRepository) getOne(ctx context.Context, where string, args ...any) (*service.QuotaRequest, error) {
	rows, err := clientFromContext(ctx, r.client).QueryContext(ctx,
		`SELECT `+quotaRequestSelectColumns+quotaRequestFromClause+` `+where+` LIMIT 1`, args...)
	if err != nil {
		return nil, err
	}
	items, err := scanQuotaRequests(rows)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, service.ErrQuotaRequestNotFound
	}
	return &items[0], nil
}

func (r *quotaRequestRepository) ReviewPending(ctx context.Context, review service.QuotaRequestReview) (*service.QuotaRequest, error) {
	client := clientFromContext(ctx, r.client)
	result, err := client.ExecContext(ctx, `
		UPDATE quota_requests
		SET status = $2, granted_amount = $3, review_note = $4, reviewed_by = $5, reviewed_at = $6, updated_at = NOW()
		WHERE id = $1 AND status = $7`,
		review.ID, review.Status, quotaNullFloat(review.GrantedAmount), review.ReviewNote,
		nullInt64Ptr(review.ReviewedBy), review.ReviewedAt.UTC(), service.QuotaRequestStatusPending)
	if err != nil {
		return nil, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		if _, err := r.GetByID(ctx, review.ID); err != nil {
			return nil, err
		}
		return nil, service.ErrQuotaRequestNotPending
	}
	return r.GetByID(ctx, review.ID)
}

func (r *quotaRequestRepository) CancelPending(ctx context.Context, id, userID int64) error {
	client := clientFromContext(ctx, r.client)
	result, err := client.ExecContext(ctx, `
		UPDATE quota_requests SET status = $3, updated_at = NOW()
		WHERE id = $1 AND user_id = $2 AND status = $4`,
		id, userID, service.QuotaRequestStatusCancelled, service.QuotaRequestStatusPending)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected > 0 {
		return nil
	}
	req, err := r.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if req.UserID != userID {
		return service.ErrQuotaRequestNotFound
	}
	return service.ErrQuotaRequestNotPending
}

func (r *quotaRequestRepository) List(ctx context.Context, filter service.QuotaRequestFilter, params pagination.PaginationParams) ([]service.QuotaRequest, *pagination.PaginationResult, error) {
	where, args := buildQuotaRequestWhere(filter)
	client := clientFromContext(ctx, r.client)

	var total int64
	if err := scanSingleRow(ctx, client, `SELECT COUNT(*)`+quotaRequestFromClause+where, args, &total); err != nil {
		return nil, nil, err
	}

	orderBy := quotaRequestOrderBy(params)
	limit := params.Limit()
	offset := params.Offset()
	query := `SELECT ` + quotaRequestSelectColumns + quotaRequestFromClause + where +
		` ORDER BY ` + orderBy +
		fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)
	rows, err := client.QueryContext(ctx, query, append(args, limit, offset)...)
	if err != nil {
		return nil, nil, err
	}
	items, err := scanQuotaRequests(rows)
	if err != nil {
		return nil, nil, err
	}

	page := params.Page
	if page < 1 {
		page = 1
	}
	pages := 0
	if total > 0 {
		pages = int((total + int64(limit) - 1) / int64(limit))
	}
	return items, &pagination.PaginationResult{Total: total, Page: page, PageSize: limit, Pages: pages}, nil
}

func (r *quotaRequestRepository) DailySummary(ctx context.Context, filter service.QuotaRequestFilter, tz string) ([]service.QuotaRequestDaySummary, error) {
	tz = normalizeQuotaRequestTimezone(tz)
	where, args := buildQuotaRequestWhere(filter)
	tzArg := len(args) + 1
	query := fmt.Sprintf(`
		SELECT
			to_char((qr.created_at AT TIME ZONE $%[1]d)::date, 'YYYY-MM-DD') AS day,
			COUNT(*) FILTER (WHERE qr.kind = 'auto'),
			COALESCE(SUM(qr.granted_amount) FILTER (WHERE qr.kind = 'auto'), 0),
			COUNT(*) FILTER (WHERE qr.kind = 'manual' AND qr.status = 'pending'),
			COUNT(*) FILTER (WHERE qr.kind = 'manual' AND qr.status = 'approved'),
			COALESCE(SUM(qr.granted_amount) FILTER (WHERE qr.kind = 'manual' AND qr.status = 'approved'), 0),
			COUNT(*) FILTER (WHERE qr.status = 'rejected'),
			COUNT(*) FILTER (WHERE qr.status = 'cancelled')
		%[2]s%[3]s
		GROUP BY day
		ORDER BY day`, tzArg, quotaRequestFromClause, where)
	rows, err := clientFromContext(ctx, r.client).QueryContext(ctx, query, append(args, tz)...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]service.QuotaRequestDaySummary, 0)
	for rows.Next() {
		var d service.QuotaRequestDaySummary
		if err := rows.Scan(&d.Date, &d.AutoCount, &d.AutoAmount, &d.PendingCount,
			&d.ApprovedCount, &d.ApprovedAmount, &d.RejectedCount, &d.CancelledCount); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *quotaRequestRepository) CountPending(ctx context.Context) (int64, error) {
	var count int64
	err := scanSingleRow(ctx, clientFromContext(ctx, r.client),
		`SELECT COUNT(*) FROM quota_requests WHERE status = $1`,
		[]any{service.QuotaRequestStatusPending}, &count)
	return count, err
}

func buildQuotaRequestWhere(filter service.QuotaRequestFilter) (string, []any) {
	conds := make([]string, 0, 6)
	args := make([]any, 0, 6)
	add := func(cond string, value any) {
		args = append(args, value)
		conds = append(conds, strings.ReplaceAll(cond, "?", "$"+strconv.Itoa(len(args))))
	}
	if filter.UserID != nil {
		add("qr.user_id = ?", *filter.UserID)
	}
	if filter.Kind != "" {
		add("qr.kind = ?", filter.Kind)
	}
	if filter.Status != "" {
		add("qr.status = ?", filter.Status)
	}
	if filter.Start != nil {
		add("qr.created_at >= ?", filter.Start.UTC())
	}
	if filter.End != nil {
		add("qr.created_at < ?", filter.End.UTC())
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		pattern := "%" + escapeLike(search) + "%"
		if id, err := strconv.ParseInt(search, 10, 64); err == nil {
			args = append(args, pattern, id)
			n := len(args)
			conds = append(conds, fmt.Sprintf("(u.email ILIKE $%d OR u.username ILIKE $%d OR qr.user_id = $%d)", n-1, n-1, n))
		} else {
			add("(u.email ILIKE ? OR u.username ILIKE ?)", pattern)
		}
	}
	if len(conds) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

func quotaRequestOrderBy(params pagination.PaginationParams) string {
	column := "qr.created_at"
	switch params.SortBy {
	case "id":
		column = "qr.id"
	case "requested_amount":
		column = "qr.requested_amount"
	case "granted_amount":
		column = "qr.granted_amount"
	case "reviewed_at":
		column = "qr.reviewed_at"
	}
	order := "DESC"
	if params.NormalizedSortOrder(pagination.SortOrderDesc) == pagination.SortOrderAsc {
		order = "ASC"
	}
	return column + " " + order + " NULLS LAST, qr.id " + order
}

func normalizeQuotaRequestTimezone(tz string) string {
	tz = strings.TrimSpace(tz)
	if tz != "" {
		if _, err := time.LoadLocation(tz); err == nil {
			return tz
		}
	}
	return timezone.Name()
}

func scanQuotaRequests(rows *sql.Rows) (items []service.QuotaRequest, err error) {
	defer func() {
		if closeErr := rows.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()
	items = make([]service.QuotaRequest, 0)
	for rows.Next() {
		var (
			item       service.QuotaRequest
			granted    sql.NullFloat64
			reviewedBy sql.NullInt64
			reviewedAt sql.NullTime
		)
		if err := rows.Scan(
			&item.ID, &item.UserID, &item.UserEmail, &item.Username,
			&item.Kind, &item.Status, &item.RequestedAmount, &granted,
			&item.Reason, &item.ReviewNote, &reviewedBy, &item.ReviewerEmail,
			&reviewedAt, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if granted.Valid {
			v := granted.Float64
			item.GrantedAmount = &v
		}
		if reviewedBy.Valid {
			v := reviewedBy.Int64
			item.ReviewedBy = &v
		}
		if reviewedAt.Valid {
			v := reviewedAt.Time
			item.ReviewedAt = &v
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func quotaNullFloat(v *float64) any {
	if v == nil {
		return nil
	}
	return *v
}

func quotaNullTime(v *time.Time) any {
	if v == nil {
		return nil
	}
	return v.UTC()
}
