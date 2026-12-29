-- +goose Up
ALTER TABLE familyup.growth_events
    ADD COLUMN possible_duplicate_of uuid,
    ADD CONSTRAINT event_duplicate_same_family
        FOREIGN KEY (family_id, possible_duplicate_of) REFERENCES familyup.growth_events(family_id, id)
        ON DELETE SET NULL (possible_duplicate_of),
    ADD CONSTRAINT event_duplicate_not_self CHECK (id <> possible_duplicate_of);
CREATE INDEX growth_events_duplicate_candidates
    ON familyup.growth_events(family_id, subject, kind, created_at DESC);

-- +goose Down
DROP INDEX familyup.growth_events_duplicate_candidates;
ALTER TABLE familyup.growth_events DROP COLUMN possible_duplicate_of;
