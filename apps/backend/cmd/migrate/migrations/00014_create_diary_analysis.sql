-- +goose Up
ALTER TABLE familyup.jobs ADD CONSTRAINT jobs_family_id_key UNIQUE (family_id, id);

CREATE TABLE familyup.diary_analyses (
    family_id uuid NOT NULL,
    job_id uuid PRIMARY KEY,
    source_id uuid NOT NULL,
    source_revision bigint NOT NULL,
    epoch bigint NOT NULL,
    position bigint GENERATED ALWAYS AS IDENTITY UNIQUE,
    result jsonb CHECK (jsonb_typeof(result) = 'object'),
    FOREIGN KEY (family_id, job_id) REFERENCES familyup.jobs(family_id, id) ON DELETE CASCADE,
    FOREIGN KEY (family_id, source_id, source_revision)
        REFERENCES familyup.source_revisions(family_id, source_id, revision) ON DELETE CASCADE
);

CREATE INDEX diary_analyses_source ON familyup.diary_analyses(family_id, source_id, source_revision, position DESC);

ALTER TABLE familyup.conversations
    ADD COLUMN diary_source_id uuid,
    ADD COLUMN diary_revision bigint,
    ADD CONSTRAINT conversation_diary_pair CHECK ((diary_source_id IS NULL) = (diary_revision IS NULL)),
    ADD CONSTRAINT conversation_diary_revision FOREIGN KEY (family_id, diary_source_id, diary_revision)
        REFERENCES familyup.source_revisions(family_id, source_id, revision) ON DELETE SET NULL (diary_source_id, diary_revision),
    ADD CONSTRAINT one_conversation_per_diary_revision UNIQUE (family_id, diary_source_id, diary_revision);

-- +goose Down
ALTER TABLE familyup.conversations
    DROP COLUMN diary_source_id,
    DROP COLUMN diary_revision;
DROP TABLE familyup.diary_analyses;
ALTER TABLE familyup.jobs DROP CONSTRAINT jobs_family_id_key;
