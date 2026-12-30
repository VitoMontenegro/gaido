-- +goose Up
ALTER TABLE home_page_versions ADD COLUMN page_key text NOT NULL DEFAULT 'home'
    CHECK (page_key IN ('home', 'svit', 'servis'));
DROP INDEX uq_home_page_versions_live;
DROP INDEX uq_home_page_versions_revision;
CREATE UNIQUE INDEX uq_home_page_versions_live ON home_page_versions(page_key, status)
    WHERE status IN ('draft', 'published');
CREATE UNIQUE INDEX uq_home_page_versions_revision ON home_page_versions(page_key, revision);

-- +goose Down
-- Зберігаємо історію банерів: відкат можливий лише до першого запису нового розділу.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM home_page_versions WHERE page_key <> 'home') THEN
        RAISE EXCEPTION 'Спочатку перенесіть історію банерів розділів';
    END IF;
END $$;
-- +goose StatementEnd
ALTER TABLE home_page_versions DROP COLUMN page_key;
CREATE UNIQUE INDEX uq_home_page_versions_live ON home_page_versions(status) WHERE status IN ('draft', 'published');
CREATE UNIQUE INDEX uq_home_page_versions_revision ON home_page_versions(revision);
