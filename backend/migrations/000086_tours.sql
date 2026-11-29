-- +goose Up
-- Тури: багатоденні збірні поїздки (від 2 днів) поруч з екскурсіями.

-- Профіль організатора привʼязаний до спільного акаунта users (1:1).
-- guide_id — якщо організатор також гід (той самий акаунт).
CREATE TABLE IF NOT EXISTS tour_organizers (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    kind VARCHAR(20) NOT NULL DEFAULT 'individual',
    name VARCHAR(200) NOT NULL,
    about TEXT NOT NULL DEFAULT '',
    logo_url VARCHAR(500) NOT NULL DEFAULT '',
    phone VARCHAR(64) NOT NULL DEFAULT '',
    email VARCHAR(255) NOT NULL DEFAULT '',
    telegram VARCHAR(255) NOT NULL DEFAULT '',
    viber VARCHAR(64) NOT NULL DEFAULT '',
    whatsapp VARCHAR(64) NOT NULL DEFAULT '',
    website VARCHAR(500) NOT NULL DEFAULT '',
    guide_id BIGINT NULL REFERENCES guide_profiles(id) ON DELETE SET NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT tour_organizers_kind_chk CHECK (kind IN ('organization', 'individual')),
    CONSTRAINT tour_organizers_status_chk CHECK (status IN ('active', 'blocked'))
);

-- Довідник категорій (керує адміністратор). Групи фіксовані, категорії — дані.
CREATE TABLE IF NOT EXISTS tour_categories (
    id BIGSERIAL PRIMARY KEY,
    slug VARCHAR(80) NOT NULL UNIQUE,
    name VARCHAR(120) NOT NULL,
    group_code VARCHAR(20) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    seo_title VARCHAR(200) NOT NULL DEFAULT '',
    seo_description VARCHAR(400) NOT NULL DEFAULT '',
    intro TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT tour_categories_group_chk CHECK (group_code IN ('theme', 'audience', 'occasion', 'format'))
);

INSERT INTO tour_categories (slug, name, group_code, sort_order) VALUES
    ('aktyvni', 'Активні та пригодницькі', 'theme', 10),
    ('hirski-trekinhovi', 'Гірські та трекінгові', 'theme', 20),
    ('kulturno-piznavalni', 'Культурно-пізнавальні', 'theme', 30),
    ('hastronomichni', 'Гастрономічні', 'theme', 40),
    ('yoha-retryty', 'Йога та ретрити', 'theme', 50),
    ('ozdorovchi', 'Оздоровчі', 'theme', 60),
    ('pryrodni-eko', 'Природні та екологічні', 'theme', 70),
    ('fototury', 'Фототури', 'theme', 80),
    ('morski-plyazhni', 'Морські та пляжні', 'theme', 90),
    ('zhinochi', 'Жіночі', 'audience', 10),
    ('dytyachi', 'Дитячі', 'audience', 20),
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

-- Тур. Колонки — жива (опублікована/погоджена) версія; правки опублікованого
-- тура до погодження зберігаються цілком у draft_payload і публічно не читаються.
CREATE TABLE IF NOT EXISTS tours (
    id BIGSERIAL PRIMARY KEY,
    organizer_id BIGINT NOT NULL REFERENCES tour_organizers(id) ON DELETE CASCADE,
    slug VARCHAR(220) NOT NULL DEFAULT '',
    status VARCHAR(20) NOT NULL DEFAULT 'DRAFT',
    title VARCHAR(200) NOT NULL,
    country_id BIGINT NULL REFERENCES countries(id) ON DELETE SET NULL,
    start_city_id BIGINT NULL REFERENCES cities(id) ON DELETE SET NULL,
    destination VARCHAR(200) NOT NULL DEFAULT '',
    duration_days INT NOT NULL,
    price NUMERIC(12, 2) NOT NULL DEFAULT 0,
    currency VARCHAR(3) NOT NULL DEFAULT 'EUR',
    max_participants INT NOT NULL,
    cover_image_url VARCHAR(500) NOT NULL DEFAULT '',
    content JSONB NOT NULL DEFAULT '{}'::jsonb,
    draft_payload JSONB NULL,
    changes_status VARCHAR(20) NOT NULL DEFAULT '',
    review_note TEXT NOT NULL DEFAULT '',
    submitted_at TIMESTAMPTZ NULL,
    published_at TIMESTAMPTZ NULL,
    reviewed_at TIMESTAMPTZ NULL,
    reviewed_by BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT tours_status_chk CHECK (status IN ('DRAFT', 'PENDING', 'PUBLISHED', 'REJECTED')),
    CONSTRAINT tours_changes_chk CHECK (changes_status IN ('', 'editing', 'pending', 'rejected')),
    CONSTRAINT tours_duration_chk CHECK (duration_days >= 2 AND duration_days <= 60),
    CONSTRAINT tours_price_chk CHECK (price >= 0),
    CONSTRAINT tours_participants_chk CHECK (max_participants >= 1 AND max_participants <= 500)
);
CREATE UNIQUE INDEX IF NOT EXISTS tours_slug_uq ON tours (slug) WHERE slug <> '';
CREATE INDEX IF NOT EXISTS idx_tours_organizer ON tours (organizer_id, updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_tours_public ON tours (status, country_id, price);

-- Категорії живої версії (правки — у draft_payload.category_ids).
CREATE TABLE IF NOT EXISTS tour_category_links (
    tour_id BIGINT NOT NULL REFERENCES tours(id) ON DELETE CASCADE,
    category_id BIGINT NOT NULL REFERENCES tour_categories(id) ON DELETE CASCADE,
    PRIMARY KEY (tour_id, category_id)
);
CREATE INDEX IF NOT EXISTS idx_tour_category_links_cat ON tour_category_links (category_id);

-- Заїзди: конкретні дати та облік місць окремо для кожного.
CREATE TABLE IF NOT EXISTS tour_departures (
    id BIGSERIAL PRIMARY KEY,
    tour_id BIGINT NOT NULL REFERENCES tours(id) ON DELETE CASCADE,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    seats_available INT NOT NULL,
    seats_manual_at TIMESTAMPTZ NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    series_id VARCHAR(40) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT tour_departures_dates_chk CHECK (end_date > start_date),
    CONSTRAINT tour_departures_seats_chk CHECK (seats_available >= 0),
    CONSTRAINT tour_departures_status_chk CHECK (status IN ('draft', 'pending', 'approved', 'cancelled'))
);
CREATE UNIQUE INDEX IF NOT EXISTS tour_departures_start_uq ON tour_departures (tour_id, start_date) WHERE status <> 'cancelled';
CREATE INDEX IF NOT EXISTS idx_tour_departures_public ON tour_departures (tour_id, status, start_date);

-- Заявки на конкретний заїзд + діалог (за зразком CRM гідів, окремі таблиці:
-- inquiries.guide_id обовʼязковий, а організатор не завжди гід).
CREATE TABLE IF NOT EXISTS tour_inquiries (
    id BIGSERIAL PRIMARY KEY,
    tour_id BIGINT NOT NULL REFERENCES tours(id) ON DELETE CASCADE,
    departure_id BIGINT NOT NULL REFERENCES tour_departures(id) ON DELETE CASCADE,
    organizer_id BIGINT NOT NULL REFERENCES tour_organizers(id) ON DELETE CASCADE,
    tourist_user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status VARCHAR(20) NOT NULL DEFAULT 'new',
    party_size INT NOT NULL DEFAULT 1,
    seats_reserved INT NOT NULL DEFAULT 0,
    phone VARCHAR(64) NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    cancel_reason TEXT NOT NULL DEFAULT '',
    cancelled_by VARCHAR(20) NOT NULL DEFAULT '',
    first_reply_at TIMESTAMPTZ NULL,
    closed_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT tour_inquiries_status_chk CHECK (status IN ('new', 'discussing', 'pending', 'booked', 'done', 'cancelled')),
    CONSTRAINT tour_inquiries_party_chk CHECK (party_size >= 1 AND party_size <= 100),
    CONSTRAINT tour_inquiries_reserved_chk CHECK (seats_reserved >= 0)
);
CREATE INDEX IF NOT EXISTS idx_tour_inquiries_org ON tour_inquiries (organizer_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_tour_inquiries_tourist ON tour_inquiries (tourist_user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_tour_inquiries_departure ON tour_inquiries (departure_id, status);

CREATE TABLE IF NOT EXISTS tour_inquiry_messages (
    id BIGSERIAL PRIMARY KEY,
    inquiry_id BIGINT NOT NULL REFERENCES tour_inquiries(id) ON DELETE CASCADE,
    author_user_id BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    author_role VARCHAR(20) NOT NULL,
    kind VARCHAR(20) NOT NULL DEFAULT 'text',
    body TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT tour_inquiry_messages_role_chk CHECK (author_role IN ('tourist', 'organizer', 'admin', 'system')),
    CONSTRAINT tour_inquiry_messages_kind_chk CHECK (kind IN ('text', 'system'))
);
CREATE INDEX IF NOT EXISTS idx_tour_inquiry_messages_thread ON tour_inquiry_messages (inquiry_id, id);

CREATE TABLE IF NOT EXISTS tour_inquiry_reads (
    inquiry_id BIGINT NOT NULL REFERENCES tour_inquiries(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    last_read_message_id BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (inquiry_id, user_id)
);

-- Журнал змін вільних місць (підтвердження/скасування заявок, ручні правки, записи поза сайтом).
CREATE TABLE IF NOT EXISTS tour_seat_log (
    id BIGSERIAL PRIMARY KEY,
    departure_id BIGINT NOT NULL REFERENCES tour_departures(id) ON DELETE CASCADE,
    inquiry_id BIGINT NULL REFERENCES tour_inquiries(id) ON DELETE SET NULL,
    actor_user_id BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    delta INT NOT NULL,
    seats_after INT NOT NULL,
    reason VARCHAR(40) NOT NULL,
    note VARCHAR(500) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_tour_seat_log_departure ON tour_seat_log (departure_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS tour_seat_log;
DROP TABLE IF EXISTS tour_inquiry_reads;
DROP TABLE IF EXISTS tour_inquiry_messages;
DROP TABLE IF EXISTS tour_inquiries;
DROP TABLE IF EXISTS tour_departures;
DROP TABLE IF EXISTS tour_category_links;
DROP TABLE IF EXISTS tours;
DROP TABLE IF EXISTS tour_categories;
DROP TABLE IF EXISTS tour_organizers;
