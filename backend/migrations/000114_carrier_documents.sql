-- +goose Up
-- Документи перевізника. Самі файли — у закритій теці carrier-documents, тут лише випадковий ключ.
CREATE TABLE carrier_documents (
    id BIGSERIAL PRIMARY KEY,
    provider_id BIGINT NOT NULL REFERENCES carrier_profiles(provider_id) ON DELETE CASCADE,
    doc_type VARCHAR(40) NOT NULL CHECK (doc_type IN (
        'passport', 'vehicle_registration', 'fop_registration', 'company_registration', 'transport_license')),
    storage_key VARCHAR(80) NOT NULL UNIQUE,
    mime_type VARCHAR(50) NOT NULL,
    size_bytes BIGINT NOT NULL,
    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (provider_id, doc_type)
);

-- Файли, які треба стерти з диска. Сюди ж ключ потрапляє перед записом файлу:
-- якщо завантаження обірветься, файл приберуть після not_before.
CREATE TABLE carrier_document_deletions (
    storage_key VARCHAR(80) PRIMARY KEY,
    not_before TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_carrier_document_deletions_due ON carrier_document_deletions(not_before);

-- +goose StatementBegin
CREATE FUNCTION carrier_document_file_released() RETURNS TRIGGER AS $func$
BEGIN
    INSERT INTO carrier_document_deletions (storage_key) VALUES (OLD.storage_key)
    ON CONFLICT (storage_key) DO UPDATE SET not_before = NOW();
    RETURN NULL;
END;
$func$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_carrier_document_deleted
    AFTER DELETE ON carrier_documents
    FOR EACH ROW EXECUTE FUNCTION carrier_document_file_released();
CREATE TRIGGER trg_carrier_document_replaced
    AFTER UPDATE OF storage_key ON carrier_documents
    FOR EACH ROW WHEN (OLD.storage_key <> NEW.storage_key)
    EXECUTE FUNCTION carrier_document_file_released();

-- +goose Down
-- Файли в carrier-documents відкат не видаляє: теку треба очистити вручну.
DROP TABLE IF EXISTS carrier_documents;
DROP TABLE IF EXISTS carrier_document_deletions;
DROP FUNCTION IF EXISTS carrier_document_file_released();
