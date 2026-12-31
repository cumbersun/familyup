-- +goose Up
ALTER TABLE familyup.profiles
    ADD COLUMN child_nickname text,
    ADD COLUMN parent_name text,
    ADD COLUMN parent_relation text;

-- +goose Down
ALTER TABLE familyup.profiles
    DROP COLUMN child_nickname,
    DROP COLUMN parent_name,
    DROP COLUMN parent_relation;
