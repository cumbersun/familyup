-- +goose Up
CREATE TABLE familyup.growth_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id uuid NOT NULL REFERENCES familyup.families(id) ON DELETE CASCADE,
    subject text NOT NULL CHECK (subject IN ('child', 'parent')),
    kind text NOT NULL CHECK (kind IN ('observation', 'practice', 'feedback')),
    domains text[] NOT NULL CHECK (cardinality(domains) > 0),
    description text NOT NULL,
    occurred_from date,
    occurred_to date,
    frequency integer CHECK (frequency > 0),
    input_seq bigint NOT NULL CHECK (input_seq > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((occurred_from IS NULL AND occurred_to IS NULL) OR
           (occurred_from IS NOT NULL AND occurred_to IS NOT NULL AND occurred_from <= occurred_to)),
    UNIQUE (family_id, id),
    UNIQUE (family_id, input_seq)
);

CREATE TABLE familyup.event_sources (
    family_id uuid NOT NULL,
    event_id uuid NOT NULL,
    source_id uuid NOT NULL,
    source_revision bigint NOT NULL,
    start_byte integer NOT NULL CHECK (start_byte >= 0),
    end_byte integer NOT NULL CHECK (end_byte > start_byte),
    PRIMARY KEY (family_id, event_id, source_id, source_revision, start_byte),
    UNIQUE (family_id, source_id, source_revision, start_byte),
    FOREIGN KEY (family_id, event_id) REFERENCES familyup.growth_events(family_id, id) ON DELETE CASCADE,
    FOREIGN KEY (family_id, source_id, source_revision)
        REFERENCES familyup.source_revisions(family_id, source_id, revision) ON DELETE CASCADE
);

CREATE VIEW familyup.effective_growth_events AS
SELECT e.*
FROM familyup.growth_events e
JOIN familyup.families f ON f.id = e.family_id AND f.status = 'active'
WHERE EXISTS (
    SELECT FROM familyup.event_sources ref
    JOIN familyup.sources s ON s.family_id = ref.family_id AND s.id = ref.source_id
                           AND s.status = 'active' AND s.current_revision = ref.source_revision
    WHERE ref.family_id = e.family_id AND ref.event_id = e.id
      AND NOT EXISTS (
          SELECT FROM familyup.invalidations inv WHERE inv.family_id = ref.family_id
            AND inv.target_kind = 'source' AND inv.target_id = ref.source_id
            AND (inv.target_revision IS NULL OR inv.target_revision = ref.source_revision)
      )
);

-- Older workers acknowledged extraction jobs without processing them.
UPDATE familyup.jobs j
SET status = 'pending', attempts = 0, last_error_code = NULL, run_after = now(), updated_at = now()
FROM familyup.sources s
WHERE j.family_id = s.family_id AND s.status = 'active'
  AND j.status = 'completed' AND j.type IN ('extract_message', 'extract_diary')
  AND j.payload->>'sourceId' = s.id::text AND j.payload->>'revision' = s.current_revision::text;

-- +goose Down
DROP VIEW familyup.effective_growth_events;
DROP TABLE familyup.event_sources;
DROP TABLE familyup.growth_events;
