-- +goose Up
ALTER TABLE guide_cities
    ADD COLUMN IF NOT EXISTS position INT NOT NULL DEFAULT 0;

WITH ranked AS (
    SELECT id, ROW_NUMBER() OVER (PARTITION BY guide_id ORDER BY is_primary DESC, id ASC) - 1 AS pos
    FROM guide_cities
)
UPDATE guide_cities gc
SET position = ranked.pos
FROM ranked
WHERE gc.id = ranked.id;

CREATE INDEX IF NOT EXISTS idx_guide_cities_guide_pos ON guide_cities (guide_id, position, id);

-- +goose Down
DROP INDEX IF EXISTS idx_guide_cities_guide_pos;
ALTER TABLE guide_cities DROP COLUMN IF EXISTS position;
