-- Вакансии: категория, формат, условия и срок размещения.

-- +goose Up
-- NOW() в DEFAULT вычисляется один раз на ALTER, поэтому срок старых записей
-- отсчитывается от момента миграции.
ALTER TABLE jobs
    ADD COLUMN category_id BIGINT REFERENCES service_categories(id) ON DELETE SET NULL,
    ADD COLUMN work_format VARCHAR(20) NOT NULL DEFAULT 'office'
        CONSTRAINT jobs_work_format_check CHECK (work_format IN ('office', 'remote', 'hybrid')),
    ADD COLUMN conditions TEXT NOT NULL DEFAULT '',
    ADD COLUMN published_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ADD COLUMN expires_at TIMESTAMPTZ NOT NULL DEFAULT NOW() + INTERVAL '30 days',
    ADD COLUMN reminded_at TIMESTAMPTZ,
    -- Звідки можуть бути кандидати на віддалену роботу; NULL — без обмежень.
    ADD COLUMN country_id BIGINT REFERENCES countries(id) ON DELETE SET NULL;

-- Опубликованы они были раньше; категория берётся у основной услуги бизнеса.
UPDATE jobs j SET
    published_at = j.created_at,
    category_id = (
        SELECT o.category_id FROM service_offerings o
        JOIN service_categories sc ON sc.id = o.category_id AND sc.is_active
        WHERE o.provider_id = j.provider_id
        ORDER BY (o.status = 'rejected'), o.id LIMIT 1);

CREATE INDEX idx_jobs_provider ON jobs(provider_id);
CREATE INDEX idx_jobs_status_expires ON jobs(status, expires_at);

-- +goose Down
DROP INDEX idx_jobs_status_expires;
DROP INDEX idx_jobs_provider;
ALTER TABLE jobs
    DROP COLUMN country_id,
    DROP COLUMN reminded_at,
    DROP COLUMN expires_at,
    DROP COLUMN published_at,
    DROP COLUMN conditions,
    DROP COLUMN work_format,
    DROP COLUMN category_id;
