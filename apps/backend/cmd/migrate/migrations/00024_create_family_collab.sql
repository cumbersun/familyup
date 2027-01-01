-- +goose Up
CREATE TABLE familyup.family_members (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id uuid NOT NULL REFERENCES familyup.families(id) ON DELETE CASCADE,
    nickname text NOT NULL,
    role text NOT NULL CHECK (role IN ('guardian_admin', 'invited_caregiver')),
    share_scope text NOT NULL CHECK (share_scope IN ('child_observations', 'observations_and_plans', 'observations_timeline_review')),
    status text NOT NULL CHECK (status IN ('pending', 'active', 'revoked', 'frozen_custody_dispute', 'cancelled')),
    expires_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (family_id, id)
);

CREATE TABLE familyup.family_children (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id uuid NOT NULL REFERENCES familyup.families(id) ON DELETE CASCADE,
    nickname text NOT NULL DEFAULT '',
    age_years integer NOT NULL CHECK (age_years >= 0 AND age_years <= 17),
    background text NOT NULL DEFAULT '',
    is_active boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (family_id, id)
);

CREATE UNIQUE INDEX family_children_one_active_per_family
    ON familyup.family_children (family_id)
    WHERE is_active = true;

CREATE INDEX family_members_family_status
    ON familyup.family_members (family_id, status, created_at DESC);

-- +goose Down
DROP INDEX IF EXISTS familyup.family_members_family_status;
DROP INDEX IF EXISTS familyup.family_children_one_active_per_family;
DROP TABLE IF EXISTS familyup.family_children;
DROP TABLE IF EXISTS familyup.family_members;
