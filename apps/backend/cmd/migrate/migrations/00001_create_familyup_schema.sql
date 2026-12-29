-- +goose Up
CREATE SCHEMA familyup;

-- +goose Down
DROP SCHEMA familyup RESTRICT;
