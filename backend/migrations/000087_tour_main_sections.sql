-- +goose Up
-- Основні види турів (окрема група «Види турів» над детальними фільтрами).
-- Категорії, що збігаються за змістом (фото-, гастрономічні, дитячі), переносяться в цю групу,
-- а не дублюються: адреси добірок /tours/fototury, /tours/hastronomichni, /tours/dytyachi лишаються.
ALTER TABLE tour_categories DROP CONSTRAINT IF EXISTS tour_categories_group_chk;
ALTER TABLE tour_categories ADD CONSTRAINT tour_categories_group_chk
    CHECK (group_code IN ('main', 'theme', 'audience', 'occasion', 'format'));

UPDATE tour_categories SET group_code = 'main', name = 'Фото-тури', sort_order = 90, updated_at = NOW() WHERE slug = 'fototury';
UPDATE tour_categories SET group_code = 'main', name = 'Гастрономічні та винні тури', sort_order = 80, updated_at = NOW() WHERE slug = 'hastronomichni';
UPDATE tour_categories SET group_code = 'main', name = 'Дитячі тури', sort_order = 50, updated_at = NOW() WHERE slug = 'dytyachi';

INSERT INTO tour_categories (slug, name, group_code, sort_order) VALUES
    ('pokhody-velo-sport', 'Походи, вело-тури та спорт', 'main', 10),
    ('kamino-palomnytski', 'Каміно та паломницькі тури', 'main', 20),
    ('divochi-yoha', 'Дівочі тури та йога-тури', 'main', 30),
    ('rizdvyani-novorichni', 'Різдвяні та новорічні тури', 'main', 40),
    ('ekskursiini', 'Екскурсійні тури', 'main', 60),
    ('retryty-wellness', 'Ретрити та wellness-тури', 'main', 70)
ON CONFLICT (slug) DO NOTHING;

-- +goose Down
DELETE FROM tour_categories WHERE slug IN ('pokhody-velo-sport', 'kamino-palomnytski', 'divochi-yoha', 'rizdvyani-novorichni', 'ekskursiini', 'retryty-wellness');
UPDATE tour_categories SET group_code = 'theme', name = 'Фототури', sort_order = 80 WHERE slug = 'fototury';
UPDATE tour_categories SET group_code = 'theme', name = 'Гастрономічні', sort_order = 40 WHERE slug = 'hastronomichni';
UPDATE tour_categories SET group_code = 'audience', name = 'Дитячі', sort_order = 20 WHERE slug = 'dytyachi';
ALTER TABLE tour_categories DROP CONSTRAINT IF EXISTS tour_categories_group_chk;
ALTER TABLE tour_categories ADD CONSTRAINT tour_categories_group_chk
    CHECK (group_code IN ('theme', 'audience', 'occasion', 'format'));
