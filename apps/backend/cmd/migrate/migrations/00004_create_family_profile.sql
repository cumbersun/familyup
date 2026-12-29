-- +goose Up
CREATE TABLE familyup.consents (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id uuid NOT NULL REFERENCES familyup.families(id) ON DELETE CASCADE,
    policy_version text NOT NULL,
    scopes text[] NOT NULL CHECK (cardinality(scopes) > 0),
    granted_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz
);
CREATE UNIQUE INDEX consents_active_policy_idx
    ON familyup.consents(family_id, policy_version) WHERE revoked_at IS NULL;

CREATE TABLE familyup.profiles (
    family_id uuid PRIMARY KEY REFERENCES familyup.families(id) ON DELETE CASCADE,
    age_years integer NOT NULL CHECK (age_years BETWEEN 0 AND 17),
    age_as_of date NOT NULL,
    background text NOT NULL DEFAULT '' CHECK (length(background) <= 1000),
    revision bigint NOT NULL DEFAULT 1
);

-- +goose Down
DROP TABLE familyup.profiles;
DROP TABLE familyup.consents;
