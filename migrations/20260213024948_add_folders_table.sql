-- +goose Up
CREATE TABLE IF NOT EXISTS folders (
    id         SERIAL PRIMARY KEY,
    user_id    INT          NOT NULL REFERENCES users(id),
    name       VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, name),
    UNIQUE (id, user_id)
);

-- +goose Down
DROP TABLE IF EXISTS folders;
