-- +goose Up
CREATE TABLE familyup.practice_plans (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id uuid NOT NULL REFERENCES familyup.families(id) ON DELETE CASCADE,
    title text NOT NULL,
    subject text NOT NULL CHECK (subject IN ('child', 'parent', 'family')),
    cycle text NOT NULL DEFAULT '',
    status text NOT NULL CHECK (status IN ('draft', 'active', 'paused', 'completed', 'terminated')),
    current_version integer NOT NULL DEFAULT 1 CHECK (current_version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (family_id, id)
);

CREATE TABLE familyup.plan_versions (
    family_id uuid NOT NULL,
    plan_id uuid NOT NULL,
    version integer NOT NULL CHECK (version > 0),
    goal text NOT NULL DEFAULT '',
    scenario text NOT NULL DEFAULT '',
    strategy text NOT NULL DEFAULT '',
    observe_point text NOT NULL DEFAULT '',
    stop_condition text NOT NULL DEFAULT '',
    reason text NOT NULL DEFAULT '',
    started_at timestamptz NOT NULL DEFAULT now(),
    ended_at timestamptz,
    PRIMARY KEY (family_id, plan_id, version),
    FOREIGN KEY (family_id, plan_id) REFERENCES familyup.practice_plans(family_id, id) ON DELETE CASCADE
);

CREATE TABLE familyup.plan_feedbacks (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id uuid NOT NULL,
    plan_id uuid NOT NULL,
    plan_version integer,
    source_id uuid,
    source_kind text NOT NULL DEFAULT 'independent' CHECK (source_kind IN ('independent', 'diary', 'advisor')),
    is_executed boolean NOT NULL DEFAULT true,
    action_or_reason text NOT NULL,
    occurred_at_text text NOT NULL DEFAULT '',
    child_reaction text NOT NULL DEFAULT '',
    parent_feeling text NOT NULL DEFAULT '',
    adverse_effect text NOT NULL DEFAULT '',
    during_pause boolean NOT NULL DEFAULT false,
    request_key text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (family_id, plan_id, request_key),
    FOREIGN KEY (family_id, plan_id) REFERENCES familyup.practice_plans(family_id, id) ON DELETE CASCADE,
    FOREIGN KEY (family_id, plan_id, plan_version) REFERENCES familyup.plan_versions(family_id, plan_id, version) ON DELETE CASCADE,
    FOREIGN KEY (family_id, source_id) REFERENCES familyup.sources(family_id, id) ON DELETE SET NULL (source_id)
);

CREATE UNIQUE INDEX plan_feedbacks_unique_source_per_version
    ON familyup.plan_feedbacks (family_id, plan_id, plan_version, source_id)
    WHERE source_id IS NOT NULL AND plan_version IS NOT NULL;

CREATE INDEX practice_plans_family_status
    ON familyup.practice_plans (family_id, status, updated_at DESC);

-- +goose Down
DROP INDEX IF EXISTS familyup.practice_plans_family_status;
DROP INDEX IF EXISTS familyup.plan_feedbacks_unique_source_per_version;
DROP TABLE IF EXISTS familyup.plan_feedbacks;
DROP TABLE IF EXISTS familyup.plan_versions;
DROP TABLE IF EXISTS familyup.practice_plans;
