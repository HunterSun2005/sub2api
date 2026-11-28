-- fork: 额度申请（免审批自动发放 + 人工审批）
-- 编号使用 900 段，避免与上游迁移编号冲突。

CREATE TABLE IF NOT EXISTS quota_requests (
    id               BIGSERIAL PRIMARY KEY,
    user_id          BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind             VARCHAR(16) NOT NULL,           -- auto: 免审批 / manual: 需审批
    status           VARCHAR(16) NOT NULL,           -- approved / pending / rejected / cancelled
    requested_amount DECIMAL(20, 8) NOT NULL,
    granted_amount   DECIMAL(20, 8),                 -- 实际发放金额（审批时可调整）
    reason           TEXT NOT NULL DEFAULT '',       -- 用户填写的申请理由
    review_note      TEXT NOT NULL DEFAULT '',       -- 管理员备注 / 驳回原因
    reviewed_by      BIGINT REFERENCES users(id) ON DELETE SET NULL,
    reviewed_at      TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT quota_requests_kind_check CHECK (kind IN ('auto', 'manual')),
    CONSTRAINT quota_requests_status_check CHECK (status IN ('approved', 'pending', 'rejected', 'cancelled')),
    CONSTRAINT quota_requests_requested_amount_check CHECK (requested_amount > 0)
);

-- 每个用户同一时间最多一条待审批申请
CREATE UNIQUE INDEX IF NOT EXISTS quota_requests_one_pending_per_user
    ON quota_requests (user_id) WHERE status = 'pending';

CREATE INDEX IF NOT EXISTS idx_quota_requests_user_created
    ON quota_requests (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_quota_requests_status_created
    ON quota_requests (status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_quota_requests_created
    ON quota_requests (created_at DESC);
