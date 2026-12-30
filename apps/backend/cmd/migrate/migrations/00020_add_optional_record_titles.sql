-- +goose Up
ALTER TABLE familyup.source_revisions ADD COLUMN title text NOT NULL DEFAULT '';
ALTER TABLE familyup.conversations ADD COLUMN title text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE familyup.conversations DROP COLUMN title;
ALTER TABLE familyup.source_revisions DROP COLUMN title;
