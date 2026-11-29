-- +goose Up
-- Категорії турів — лише 9 «Видів турів» (група main):
-- Походи/вело/спорт · Каміно/паломницькі · Дівочі/йога · Різдвяні/новорічні · Дитячі ·
-- Екскурсійні · Ретрити/wellness · Гастрономічні/винні · Фото-тури.
-- Решта категорій видаляються разом із привʼязками турів (tour_category_links — ON DELETE CASCADE).
-- Нові категорії адміністратор може додати в адмінці без зміни коду.
DELETE FROM tour_categories WHERE group_code <> 'main';

-- +goose Down
INSERT INTO tour_categories (slug, name, group_code, sort_order) VALUES
    ('aktyvni', 'Активні та пригодницькі', 'theme', 10),
    ('hirski-trekinhovi', 'Гірські та трекінгові', 'theme', 20),
    ('kulturno-piznavalni', 'Культурно-пізнавальні', 'theme', 30),
    ('yoha-retryty', 'Йога та ретрити', 'theme', 50),
    ('ozdorovchi', 'Оздоровчі', 'theme', 60),
    ('pryrodni-eko', 'Природні та екологічні', 'theme', 70),
    ('morski-plyazhni', 'Морські та пляжні', 'theme', 90),
    ('zhinochi', 'Жіночі', 'audience', 10),
    ('simeini', 'Сімейні з дітьми', 'audience', 30),
    ('molodizhni', 'Молодіжні', 'audience', 40),
    ('dlya-starshoho-viku', 'Для старшого віку', 'audience', 50),
    ('novorichni', 'Новорічні', 'occasion', 10),
    ('rizdvyani', 'Різдвяні', 'occasion', 20),
    ('svyatkovi', 'Святкові', 'occasion', 30),
    ('zymovi', 'Зимові', 'occasion', 40),
    ('litni', 'Літні', 'occasion', 50),
    ('avtorski', 'Авторські', 'format', 10),
    ('avtobusni', 'Автобусні', 'format', 20),
    ('kruyizni', 'Круїзні', 'format', 30)
ON CONFLICT (slug) DO NOTHING;
