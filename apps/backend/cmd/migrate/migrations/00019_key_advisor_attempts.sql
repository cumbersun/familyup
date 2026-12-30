-- +goose Up
ALTER TABLE familyup.advisor_attempts ADD COLUMN request_key text;
CREATE UNIQUE INDEX advisor_attempts_request_key_idx
    ON familyup.advisor_attempts (family_id, source_id, request_key)
    WHERE request_key IS NOT NULL;

-- +goose Down
DROP INDEX familyup.advisor_attempts_request_key_idx;
ALTER TABLE familyup.advisor_attempts DROP COLUMN request_key;
