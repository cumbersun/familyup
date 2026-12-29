-- +goose Up
ALTER TABLE familyup.sources DROP CONSTRAINT sources_kind_check;
ALTER TABLE familyup.sources ADD CONSTRAINT sources_kind_check
    CHECK (kind IN ('message', 'diary', 'profile', 'correction'));

CREATE TABLE familyup.cognition_corrections (
    family_id uuid NOT NULL,
    source_id uuid PRIMARY KEY,
    target_event_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('fact', 'interpretation')),
    active boolean NOT NULL DEFAULT true,
    FOREIGN KEY (family_id, source_id) REFERENCES familyup.sources(family_id, id) ON DELETE CASCADE,
    UNIQUE (family_id, source_id)
);

CREATE UNIQUE INDEX one_active_cognition_correction
    ON familyup.cognition_corrections(family_id, target_event_id, kind) WHERE active;

CREATE TABLE familyup.correction_anchors (
    family_id uuid NOT NULL,
    correction_source_id uuid NOT NULL,
    source_id uuid NOT NULL,
    source_revision bigint NOT NULL,
    start_byte integer NOT NULL,
    end_byte integer NOT NULL,
    CHECK (start_byte >= 0 AND end_byte > start_byte),
    PRIMARY KEY (family_id, correction_source_id, source_id, source_revision, start_byte),
    FOREIGN KEY (family_id, correction_source_id)
        REFERENCES familyup.cognition_corrections(family_id, source_id) ON DELETE CASCADE,
    FOREIGN KEY (family_id, source_id, source_revision)
        REFERENCES familyup.source_revisions(family_id, source_id, revision) ON DELETE CASCADE
);

CREATE VIEW familyup.cognition_suppressed_events AS
SELECT c.family_id, c.target_event_id AS event_id
FROM familyup.cognition_corrections c
WHERE c.active AND c.kind = 'fact'
UNION
SELECT a.family_id, e.event_id
FROM familyup.correction_anchors a
JOIN familyup.cognition_corrections c ON c.family_id = a.family_id AND c.source_id = a.correction_source_id
JOIN familyup.event_sources e ON e.family_id = a.family_id AND e.source_id = a.source_id
    AND e.source_revision = a.source_revision AND e.start_byte < a.end_byte AND a.start_byte < e.end_byte
WHERE c.active AND c.kind = 'fact';

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM familyup.sources WHERE kind = 'correction') THEN
        RAISE EXCEPTION 'rollback requires preserving existing correction originals';
    END IF;
END $$;
-- +goose StatementEnd
DROP VIEW familyup.cognition_suppressed_events;
DROP TABLE familyup.correction_anchors;
DROP TABLE familyup.cognition_corrections;
ALTER TABLE familyup.sources DROP CONSTRAINT sources_kind_check;
ALTER TABLE familyup.sources ADD CONSTRAINT sources_kind_check CHECK (kind IN ('message', 'diary', 'profile'));
