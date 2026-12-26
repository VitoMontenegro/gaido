-- Каталог бизнесов: новый состав категорий, фото бизнеса.
-- Таблицы catalog_000101_* хранят состояние до миграции, чтобы Down вернул всё как было.

-- +goose Up
CREATE TABLE provider_photos (
    id BIGSERIAL PRIMARY KEY,
    provider_id BIGINT NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
    storage_key VARCHAR(500) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_provider_photos_provider ON provider_photos(provider_id, sort_order);

CREATE TABLE catalog_000101_categories AS
SELECT id, name, icon, sort_order, is_active FROM service_categories;

INSERT INTO service_categories (slug, name, icon, sort_order)
VALUES
    ('beauty', 'Краса та догляд', '💅', 1),
    ('health', 'Здоровʼя та медицина', '🩺', 2),
    ('legal', 'Юридичні послуги', '⚖️', 3),
    ('accounting', 'Бухгалтерія та податки', '🧾', 4),
    ('real-estate', 'Нерухомість', '🏠', 5),
    ('education', 'Освіта та курси', '🎓', 6),
    ('kids', 'Послуги для дітей', '🧸', 7),
    ('translation', 'Переклади', '🗣', 8),
    ('auto', 'Авто та перевезення', '🚗', 9),
    ('home-repair', 'Ремонт та будівництво', '🔧', 10),
    ('tech-repair', 'Ремонт техніки', '🔧', 11),
    ('ukrainian-food', 'Їжа та кондитерка', '🍽', 12),
    ('restaurants', 'Ресторани й кафе', '🍴', 13),
    ('shops', 'Магазини та продукти', '🛍', 14),
    ('leisure', 'Дозвілля та розваги', '🎭', 15),
    ('photo-video', 'Фото та відео', '📷', 16),
    ('celebrations', 'Івенти та свята', '🎉', 17),
    ('it', 'IT та діджитал', '💻', 18),
    ('finance', 'Фінанси та страхування', '💰', 19),
    ('sport', 'Спорт та фітнес', '⚽', 20),
    ('transport-taxi', 'Таксі та транспорт', '🚕', 21),
    ('tourism', 'Подорожі', '🧳', 22),
    ('cleaning', 'Клінінг', '🧹', 23),
    ('garden', 'Сад/город', '🌱', 24),
    ('pets', 'Домашні улюбленці', '🐾', 25),
    ('help-ukrainians', 'Допомога українцям', '🤝', 26),
    ('ukrainian-places', 'Українські місця', '🇺🇦', 27),
    ('other', 'Інше', '📌', 28)
ON CONFLICT (slug) DO UPDATE
SET name = EXCLUDED.name, sort_order = EXCLUDED.sort_order, is_active = TRUE;

-- Услуги, переезжающие в другую категорию. existing_id заполнен, если в новой
-- категории уже есть услуга с тем же slug: тогда переносятся только объявления.
CREATE TEMP TABLE catalog_000101_moves ON COMMIT DROP AS
SELECT s.id AS service_id, tc.id AS category_id, t.id AS existing_id
FROM services s
JOIN service_categories sc ON sc.id = s.category_id
JOIN service_categories tc ON tc.slug = CASE
    WHEN sc.slug = 'tech' AND s.slug = 'it-services' THEN 'it'
    WHEN sc.slug = 'tech' THEN 'tech-repair'
    WHEN sc.slug = 'ukrainian-food' AND s.slug IN ('restaurant', 'cafe') THEN 'restaurants'
END
LEFT JOIN services t ON t.category_id = tc.id AND t.slug = s.slug;

CREATE TABLE catalog_000101_services AS
SELECT id, category_id, sort_order FROM services
WHERE id IN (SELECT service_id FROM catalog_000101_moves WHERE existing_id IS NULL);

CREATE TABLE catalog_000101_offerings AS
SELECT o.id, o.category_id, o.service_id
FROM service_offerings o
JOIN service_categories c ON c.id = o.category_id
WHERE c.slug IN ('tech', 'jobs')
   OR o.service_id IN (SELECT service_id FROM catalog_000101_moves);

CREATE TABLE catalog_000101_suggestions AS
SELECT sg.id, sg.category_id
FROM service_suggestions sg
JOIN service_categories c ON c.id = sg.category_id
WHERE c.slug IN ('tech', 'jobs');

UPDATE services s SET category_id = m.category_id
FROM catalog_000101_moves m
WHERE s.id = m.service_id AND m.existing_id IS NULL;

CREATE TABLE catalog_000101_new_services (id BIGINT NOT NULL);

WITH inserted AS (
    INSERT INTO services (category_id, slug, name, sort_order)
    SELECT c.id, v.slug, v.name, v.sort_order
    FROM (VALUES
        ('accounting', 'accounting', 'Бухгалтерія та податки', 1),
        ('real-estate', 'real-estate', 'Нерухомість', 1),
        ('kids', 'kids', 'Послуги для дітей', 1),
        ('restaurants', 'restaurant', 'Ресторани', 1),
        ('restaurants', 'cafe', 'Кафе', 2),
        ('leisure', 'leisure', 'Дозвілля та розваги', 1),
        ('finance', 'finance', 'Фінанси та страхування', 1),
        ('other', 'other', 'Інше', 1)
    ) AS v(category_slug, slug, name, sort_order)
    JOIN service_categories c ON c.slug = v.category_slug
    ON CONFLICT (category_id, slug) DO NOTHING
    RETURNING id
)
INSERT INTO catalog_000101_new_services SELECT id FROM inserted;

UPDATE service_offerings o
SET category_id = m.category_id, service_id = COALESCE(m.existing_id, o.service_id)
FROM catalog_000101_moves m
WHERE o.service_id = m.service_id;

UPDATE service_offerings o
SET category_id = target.category_id, service_id = target.id
FROM services target
JOIN service_categories tc ON tc.id = target.category_id AND tc.slug = 'other'
WHERE target.slug = 'other'
  AND o.category_id = (SELECT id FROM service_categories WHERE slug = 'jobs');

-- Объявления tech без услуги (или с услугой чужой категории).
UPDATE service_offerings
SET category_id = (SELECT id FROM service_categories WHERE slug = 'tech-repair')
WHERE category_id = (SELECT id FROM service_categories WHERE slug = 'tech');

UPDATE service_suggestions sg
SET category_id = tc.id
FROM service_categories c
JOIN service_categories tc ON tc.slug = CASE c.slug WHEN 'tech' THEN 'tech-repair' ELSE 'other' END
WHERE sg.category_id = c.id AND c.slug IN ('tech', 'jobs');

UPDATE service_categories SET is_active = FALSE WHERE slug IN ('tech', 'jobs');

-- +goose Down
UPDATE services s SET category_id = b.category_id, sort_order = b.sort_order
FROM catalog_000101_services b
WHERE s.id = b.id;

-- Включая объявления, созданные уже после Up с переехавшими услугами.
UPDATE service_offerings o SET category_id = b.category_id
FROM catalog_000101_services b
WHERE o.service_id = b.id;

UPDATE service_offerings o SET category_id = b.category_id, service_id = b.service_id
FROM catalog_000101_offerings b
WHERE o.id = b.id;

UPDATE service_suggestions sg SET category_id = b.category_id
FROM catalog_000101_suggestions b
WHERE sg.id = b.id;

DELETE FROM services s
WHERE s.id IN (SELECT id FROM catalog_000101_new_services)
  AND NOT EXISTS (SELECT 1 FROM service_offerings o WHERE o.service_id = s.id);

-- Новые категории удаляются, только если ими никто не успел воспользоваться.
DELETE FROM service_categories c
WHERE c.id NOT IN (SELECT id FROM catalog_000101_categories)
  AND NOT EXISTS (SELECT 1 FROM service_offerings o WHERE o.category_id = c.id)
  AND NOT EXISTS (SELECT 1 FROM service_suggestions sg WHERE sg.category_id = c.id);

UPDATE service_categories c
SET name = b.name, icon = b.icon, sort_order = b.sort_order, is_active = b.is_active
FROM catalog_000101_categories b
WHERE c.id = b.id;

DROP TABLE catalog_000101_new_services;
DROP TABLE catalog_000101_suggestions;
DROP TABLE catalog_000101_offerings;
DROP TABLE catalog_000101_services;
DROP TABLE catalog_000101_categories;
DROP TABLE provider_photos;
