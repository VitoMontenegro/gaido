-- +goose Up
CREATE TABLE IF NOT EXISTS forum_topic_reads (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    topic_id BIGINT NOT NULL REFERENCES forum_topics(id) ON DELETE CASCADE,
    last_read_post_id BIGINT NOT NULL DEFAULT 0,
    last_read_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    force_unread BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (user_id, topic_id)
);

CREATE INDEX IF NOT EXISTS idx_forum_topic_reads_user ON forum_topic_reads (user_id, topic_id);

CREATE TABLE IF NOT EXISTS forum_user_watermarks (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    forum_id BIGINT NOT NULL DEFAULT 0,
    marked_all_read_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, forum_id)
);

-- +goose Down
DROP TABLE IF EXISTS forum_user_watermarks;
DROP INDEX IF EXISTS idx_forum_topic_reads_user;
DROP TABLE IF EXISTS forum_topic_reads;
