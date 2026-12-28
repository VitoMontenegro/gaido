-- 14 групп категорий для главной /servis/. Сами категории (ID, slug, названия, порядок) не меняются.
-- Slug групп не совпадают со slug категорий и зарезервированными адресами (domain.ReservedServiceSlugs).

-- +goose Up
CREATE TABLE service_category_groups (
    id BIGSERIAL PRIMARY KEY,
    slug VARCHAR(100) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    icon_key VARCHAR(50) NOT NULL DEFAULT '',
    sort_order INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO service_category_groups (slug, name, icon_key, sort_order)
VALUES
    ('orenda-zhytla', 'Оренда житла', 'housing', 1),
    ('krasa-ta-kosmetolohiia', 'Краса та косметологія', 'beauty', 2),
    ('restorany-ta-kaviarni', 'Ресторани й кавʼярні', 'restaurants', 3),
    ('transport', 'Транспорт', 'transport', 4),
    ('dity-osvita-rozvahy', 'Діти, догляд, освіта та розваги', 'kids', 5),
    ('dim-i-sad', 'Послуги для дому та саду', 'home-garden', 6),
    ('budivnytstvo-i-remont', 'Будівництво і ремонт', 'construction', 7),
    ('biznes-i-fakhivtsi', 'Бізнес і фахівці', 'business', 8),
    ('yurydychni-posluhy', 'Юридичні послуги', 'legal', 9),
    ('pidtrymka-ta-intehratsiia', 'Підтримка та інтеграція', 'support', 10),
    ('podorozhi-ta-vidpochynok', 'Подорожі та відпочинок', 'travel', 11),
    ('likari-ta-zdorovia', 'Лікарі та здоровʼя', 'health', 12),
    ('foto-ta-video', 'Фото та відео', 'photo-video', 13),
    ('it-posluhy', 'IT-послуги', 'it', 14);

ALTER TABLE service_categories
    ADD COLUMN group_id BIGINT REFERENCES service_category_groups(id) ON DELETE SET NULL;

CREATE INDEX idx_service_categories_group ON service_categories(group_id);

UPDATE service_categories c
SET group_id = g.id
FROM (VALUES
    ('real-estate', 'orenda-zhytla'),
    ('beauty', 'krasa-ta-kosmetolohiia'),
    ('restaurants', 'restorany-ta-kaviarni'),
    ('ukrainian-food', 'restorany-ta-kaviarni'),
    ('transport-taxi', 'transport'),
    ('auto', 'transport'),
    ('kids', 'dity-osvita-rozvahy'),
    ('education', 'dity-osvita-rozvahy'),
    ('leisure', 'dity-osvita-rozvahy'),
    ('celebrations', 'dity-osvita-rozvahy'),
    ('cleaning', 'dim-i-sad'),
    ('garden', 'dim-i-sad'),
    ('pets', 'dim-i-sad'),
    ('tech-repair', 'dim-i-sad'),
    ('home-repair', 'budivnytstvo-i-remont'),
    ('accounting', 'biznes-i-fakhivtsi'),
    ('finance', 'biznes-i-fakhivtsi'),
    ('translation', 'biznes-i-fakhivtsi'),
    ('shops', 'biznes-i-fakhivtsi'),
    ('other', 'biznes-i-fakhivtsi'),
    ('legal', 'yurydychni-posluhy'),
    ('help-ukrainians', 'pidtrymka-ta-intehratsiia'),
    ('ukrainian-places', 'pidtrymka-ta-intehratsiia'),
    ('tourism', 'podorozhi-ta-vidpochynok'),
    ('health', 'likari-ta-zdorovia'),
    ('sport', 'likari-ta-zdorovia'),
    ('photo-video', 'foto-ta-video'),
    ('it', 'it-posluhy')
) AS v(category_slug, group_slug)
JOIN service_category_groups g ON g.slug = v.group_slug
WHERE c.slug = v.category_slug;

-- +goose StatementBegin
DO $$
DECLARE
    bad TEXT;
BEGIN
    SELECT string_agg(slug, ', ' ORDER BY slug) INTO bad
    FROM service_categories WHERE is_active AND group_id IS NULL;
    IF bad IS NOT NULL THEN
        RAISE EXCEPTION 'active service categories without a group: %', bad;
    END IF;

    SELECT string_agg(g.slug, ', ' ORDER BY g.slug) INTO bad
    FROM service_category_groups g JOIN service_categories c ON c.slug = g.slug;
    IF bad IS NOT NULL THEN
        RAISE EXCEPTION 'group slugs collide with categories: %', bad;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP INDEX idx_service_categories_group;
ALTER TABLE service_categories DROP COLUMN group_id;
DROP TABLE service_category_groups;
