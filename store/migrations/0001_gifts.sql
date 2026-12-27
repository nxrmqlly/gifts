-- +goose Up
CREATE TABLE IF NOT EXISTS gifts (
    id          BIGSERIAL PRIMARY KEY,
    public_id   TEXT UNIQUE NOT NULL,
    message     TEXT NOT NULL,
    secret_text TEXT,
    disabled    BOOLEAN NOT NULL DEFAULT FALSE,
    max_views   INTEGER,
    views       INTEGER NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at  TIMESTAMPTZ,

    CHECK (max_views IS NULL OR max_views > 0),
    CHECK (views >= 0),
    CHECK (max_views IS NULL OR views <= max_views)
);

-- +goose Down
DROP TABLE gifts;
