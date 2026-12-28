-- Листи про рейси та бронювання перевезень і налаштування таких листів.

-- +goose Up
-- Лист ставиться в чергу в одній транзакції зі зміною рейсу. Текст складається з типу й payload сповіщення.
CREATE TABLE transport_notification_mails (
    notification_id BIGINT PRIMARY KEY REFERENCES notifications(id) ON DELETE CASCADE,
    attempts SMALLINT NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sent_at TIMESTAMPTZ
);

CREATE INDEX idx_transport_notification_mails_due ON transport_notification_mails(next_attempt_at) WHERE sent_at IS NULL;

-- Немає рядка — усі листи увімкнено. Листи пасажирам про їхні поїздки не вимикаються.
CREATE TABLE transport_notification_settings (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    moderation_email BOOLEAN NOT NULL DEFAULT TRUE,
    cancellation_email BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS transport_notification_settings;
DROP TABLE IF EXISTS transport_notification_mails;
