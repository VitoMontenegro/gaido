-- Дошка оголошень /servis/forum: «Шукаю / Дарую / Продам».
-- Не повʼязана з форумами /svit/forums (forum_topics).

-- +goose Up
-- Єдине джерело slug і назв категорій; API віддає їх через GET /classifieds/categories.
CREATE TABLE classified_categories (
    slug VARCHAR(50) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0
);

INSERT INTO classified_categories (slug, name, sort_order) VALUES
    ('kids', 'Дитячі товари', 1),
    ('clothes', 'Одяг', 2),
    ('furniture', 'Меблі', 3),
    ('electronics', 'Техніка', 4),
    ('auto', 'Авто', 5),
    ('housing', 'Житло', 6),
    ('services', 'Послуги', 7),
    ('home', 'Речі для дому', 8),
    ('other', 'Інше', 9);

CREATE TABLE classifieds (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    rubric VARCHAR(10) NOT NULL CHECK (rubric IN ('seek', 'give', 'sell')),
    category_slug VARCHAR(50) NOT NULL REFERENCES classified_categories(slug) ON UPDATE CASCADE,
    title VARCHAR(150) NOT NULL,
    description TEXT NOT NULL,
    price NUMERIC(12, 2) CHECK (price > 0),
    currency VARCHAR(3),
    city_id BIGINT REFERENCES cities(id) ON DELETE SET NULL,
    contact_text VARCHAR(255) NOT NULL DEFAULT '',
    contact_url VARCHAR(500) NOT NULL DEFAULT '',
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'published', 'rejected', 'archived')),
    reject_reason TEXT NOT NULL DEFAULT '',
    -- Зростає з кожною правкою: модератор публікує саме ту версію, яку бачив.
    revision INT NOT NULL DEFAULT 1,
    -- Заповнює лише схвалення модератором.
    published_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    reminded_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT classifieds_rubric_price_check CHECK (
        (rubric = 'sell' AND price IS NOT NULL AND currency IS NOT NULL)
        OR (rubric <> 'sell' AND price IS NULL AND currency IS NULL)),
    CONSTRAINT classifieds_published_dates_check CHECK (
        status <> 'published' OR (published_at IS NOT NULL AND expires_at IS NOT NULL))
);

CREATE INDEX idx_classifieds_user ON classifieds(user_id);
CREATE INDEX idx_classifieds_status_expires ON classifieds(status, expires_at);
CREATE INDEX idx_classifieds_published ON classifieds(published_at DESC, id DESC) WHERE status = 'published';

CREATE TABLE classified_photos (
    classified_id BIGINT NOT NULL REFERENCES classifieds(id) ON DELETE CASCADE,
    sort_order INT NOT NULL CHECK (sort_order BETWEEN 0 AND 4),
    storage_key VARCHAR(500) NOT NULL,
    PRIMARY KEY (classified_id, sort_order)
);

CREATE TABLE classified_recommendations (
    classified_id BIGINT NOT NULL REFERENCES classifieds(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (classified_id, user_id)
);

CREATE INDEX idx_classified_recommendations_user ON classified_recommendations(user_id);

-- Журнал для добового ліміту: видалення оголошення спробу не повертає.
CREATE TABLE classified_submissions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_classified_submissions_user ON classified_submissions(user_id, created_at);

-- +goose Down
-- Після повторного Up id почнуться з 1: старі скарги й сповіщення вказували б на чужі оголошення.
DELETE FROM complaints WHERE target_type = 'classified';
DELETE FROM notifications WHERE type LIKE 'CLASSIFIED\_%';
DROP TABLE classified_submissions;
DROP TABLE classified_recommendations;
DROP TABLE classified_photos;
DROP TABLE classifieds;
DROP TABLE classified_categories;
