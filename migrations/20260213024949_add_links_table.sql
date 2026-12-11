-- +goose Up
CREATE TABLE IF NOT EXISTS links (
    id           SERIAL PRIMARY KEY,
    user_id      INT         NOT NULL REFERENCES users(id),
    folder_id    INT,
    short_code   VARCHAR(50) NOT NULL UNIQUE,
    original_url TEXT        NOT NULL,
    is_custom    BOOLEAN     NOT NULL DEFAULT FALSE,
    is_active    BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT links_folder_owner_fkey FOREIGN KEY (folder_id, user_id)
        REFERENCES folders(id, user_id)
);

-- +goose Down
DROP TABLE IF EXISTS links;