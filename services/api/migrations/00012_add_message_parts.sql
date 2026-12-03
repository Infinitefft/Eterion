-- +goose Up
ALTER TABLE messages
    ADD COLUMN parts JSONB,
    ADD CONSTRAINT messages_parts_array_check
        CHECK (parts IS NULL OR jsonb_typeof(parts) = 'array');

-- +goose Down
ALTER TABLE messages
    DROP CONSTRAINT messages_parts_array_check,
    DROP COLUMN parts;
