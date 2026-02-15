-- +goose Up
CREATE TABLE IF NOT EXISTS clicks (
    id         SERIAL PRIMARY KEY,
    link_id    INT         NOT NULL REFERENCES links(id) ON DELETE CASCADE,
    user_agent TEXT        NOT NULL DEFAULT '',
    ip_address VARCHAR(45) NOT NULL DEFAULT '',
    clicked_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_clicks_link_id            ON clicks(link_id);
CREATE INDEX idx_clicks_link_id_clicked_at ON clicks(link_id, clicked_at DESC);
CREATE INDEX idx_clicks_link_id_user_agent ON clicks(link_id, user_agent);

-- +goose Down
DROP TABLE IF EXISTS clicks;