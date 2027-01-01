-- +goose Up
CREATE TABLE familyup.companion_consents (
    family_id uuid PRIMARY KEY REFERENCES familyup.families(id) ON DELETE CASCADE,
    interaction_granted boolean NOT NULL DEFAULT false,
    parent_summary_granted boolean NOT NULL DEFAULT false,
    long_term_cognition_granted boolean NOT NULL DEFAULT false,
    caregiver_present boolean NOT NULL DEFAULT false,
    duration_minutes integer NOT NULL DEFAULT 15 CHECK (duration_minutes >= 5 AND duration_minutes <= 30),
    consent_version text NOT NULL DEFAULT 'l2-candidate-v1',
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE familyup.companion_sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id uuid NOT NULL REFERENCES familyup.families(id) ON DELETE CASCADE,
    activity text NOT NULL CHECK (activity IN ('free_chat', 'story', 'english', 'encyclopedia', 'game')),
    state text NOT NULL CHECK (state IN ('awaiting_child_consent', 'active', 'paused', 'safety_aborted', 'ended')),
    duration_seconds integer NOT NULL CHECK (duration_seconds > 0),
    elapsed_seconds integer NOT NULL DEFAULT 0 CHECK (elapsed_seconds >= 0),
    end_reason text NOT NULL DEFAULT '',
    started_at timestamptz NOT NULL DEFAULT now(),
    ended_at timestamptz,
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (family_id, id)
);

CREATE TABLE familyup.companion_summaries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id uuid NOT NULL REFERENCES familyup.families(id) ON DELETE CASCADE,
    session_id uuid NOT NULL,
    activity text NOT NULL,
    summary_text text NOT NULL,
    child_quote_note text NOT NULL DEFAULT '儿童自述不等于已核实事实，AI 摘要不作为独立事实证据。',
    status text NOT NULL DEFAULT 'visible' CHECK (status IN ('visible', 'revoked', 'deleted')),
    created_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (family_id, session_id) REFERENCES familyup.companion_sessions(family_id, id) ON DELETE CASCADE
);

CREATE INDEX companion_sessions_family_state
    ON familyup.companion_sessions (family_id, state, updated_at DESC);

CREATE INDEX companion_summaries_family_created
    ON familyup.companion_summaries (family_id, created_at DESC);

-- +goose Down
DROP INDEX IF EXISTS familyup.companion_summaries_family_created;
DROP INDEX IF EXISTS familyup.companion_sessions_family_state;
DROP TABLE IF EXISTS familyup.companion_summaries;
DROP TABLE IF EXISTS familyup.companion_sessions;
DROP TABLE IF EXISTS familyup.companion_consents;
