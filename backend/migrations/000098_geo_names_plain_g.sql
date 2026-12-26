-- +goose Up
-- У назвах країн, регіонів і міст пишемо «г» замість «ґ» (slug не змінюється).
UPDATE countries SET name = translate(name, 'ґҐ', 'гГ'), updated_at = NOW() WHERE name ~ '[ґҐ]';
UPDATE regions SET name = translate(name, 'ґҐ', 'гГ'), updated_at = NOW() WHERE name ~ '[ґҐ]';
UPDATE cities SET name = translate(name, 'ґҐ', 'гГ'), updated_at = NOW() WHERE name ~ '[ґҐ]';

-- +goose Down
-- Початкове написання не зберігаємо, повертати нічого.
SELECT 1;
