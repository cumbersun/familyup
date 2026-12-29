-- +goose Up
CREATE TABLE familyup.families (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id uuid NOT NULL UNIQUE REFERENCES familyup.users(id) ON DELETE CASCADE,
    timezone text NOT NULL DEFAULT 'Asia/Shanghai',
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled'))
);

INSERT INTO familyup.families (owner_id)
SELECT id FROM familyup.users;

CREATE TABLE familyup.jobs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id uuid NOT NULL REFERENCES familyup.families(id) ON DELETE CASCADE,
    type text NOT NULL CHECK (type <> ''),
    dedupe_key text NOT NULL CHECK (dedupe_key <> ''),
    UNIQUE (family_id, type, dedupe_key)
);

-- +goose Down
DROP TABLE familyup.jobs;
DROP TABLE familyup.families;
