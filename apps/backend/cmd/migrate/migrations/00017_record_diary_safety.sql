-- +goose Up
CREATE TABLE familyup.diary_safety_checks (
    family_id uuid NOT NULL,
    source_id uuid NOT NULL,
    source_revision bigint NOT NULL,
    epoch bigint NOT NULL,
    state text NOT NULL CHECK (state IN ('completed', 'failed')),
    risk text NOT NULL CHECK (risk IN ('allowed', 'response_required', 'unknown')),
    PRIMARY KEY (family_id, source_id, source_revision, epoch),
    FOREIGN KEY (family_id, source_id, source_revision)
        REFERENCES familyup.source_revisions(family_id, source_id, revision) ON DELETE CASCADE,
    CHECK ((state = 'completed' AND risk <> 'unknown') OR (state = 'failed' AND risk = 'unknown'))
);

-- +goose Down
DROP TABLE familyup.diary_safety_checks;
