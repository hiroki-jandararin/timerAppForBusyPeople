-- +goose Up
CREATE TABLE routine_shares (
    token      TEXT PRIMARY KEY,
    routine_id TEXT NOT NULL REFERENCES routines(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX routine_shares_active_routine_idx
    ON routine_shares (routine_id) WHERE revoked_at IS NULL;

-- +goose Down
DROP TABLE routine_shares;
