-- +goose Up
ALTER TABLE familyup.profiles
    ADD COLUMN IF NOT EXISTS child_nickname text,
    ADD COLUMN IF NOT EXISTS parent_name text,
    ADD COLUMN IF NOT EXISTS parent_relation text;

-- +goose Down
ALTER TABLE familyup.profiles
    DROP COLUMN IF EXISTS child_nickname,
    DROP COLUMN IF EXISTS parent_name,
    DROP COLUMN IF EXISTS parent_relation;
