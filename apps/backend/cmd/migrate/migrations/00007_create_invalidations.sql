-- +goose Up
ALTER TABLE familyup.families
    ADD COLUMN invalidation_epoch bigint NOT NULL DEFAULT 0 CHECK (invalidation_epoch >= 0);

CREATE TABLE familyup.invalidations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id uuid NOT NULL REFERENCES familyup.families(id) ON DELETE CASCADE,
    epoch bigint NOT NULL CHECK (epoch > 0),
    target_kind text NOT NULL CHECK (target_kind IN ('source', 'profile', 'family')),
    target_id uuid NOT NULL,
    target_revision bigint CHECK (target_revision IS NULL OR target_revision > 0),
    reason text NOT NULL CHECK (reason IN ('edited', 'withdrawn', 'corrected', 'deleted')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX invalidations_family_epoch_idx
    ON familyup.invalidations(family_id, epoch);
CREATE INDEX invalidations_target_idx
    ON familyup.invalidations(family_id, target_kind, target_id);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION familyup.snapshot_profile_source() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    owner uuid;
    sequence bigint;
    new_epoch bigint;
    source uuid;
BEGIN
    IF TG_OP = 'UPDATE' AND OLD.revision IS DISTINCT FROM NEW.revision THEN
        UPDATE familyup.families
            SET input_seq = input_seq + 1,
                invalidation_epoch = invalidation_epoch + 1
            WHERE id = NEW.family_id
            RETURNING owner_id, input_seq, invalidation_epoch INTO owner, sequence, new_epoch;
    ELSE
        UPDATE familyup.families SET input_seq = input_seq + 1 WHERE id = NEW.family_id
            RETURNING owner_id, input_seq, invalidation_epoch INTO owner, sequence, new_epoch;
    END IF;

    INSERT INTO familyup.sources (family_id, reporter_id, kind, current_revision)
        VALUES (NEW.family_id, owner, 'profile', NEW.revision)
        ON CONFLICT (family_id) WHERE kind = 'profile'
        DO UPDATE SET current_revision = EXCLUDED.current_revision
        RETURNING id INTO source;

    INSERT INTO familyup.source_revisions (family_id, source_id, revision, profile_payload, input_seq)
        VALUES (NEW.family_id, source, NEW.revision,
            jsonb_build_object('ageYears', NEW.age_years, 'ageAsOf', NEW.age_as_of, 'background', NEW.background),
            sequence);

    IF TG_OP = 'UPDATE' AND OLD.revision IS DISTINCT FROM NEW.revision THEN
        INSERT INTO familyup.invalidations (family_id, epoch, target_kind, target_id, target_revision, reason)
            VALUES (NEW.family_id, new_epoch, 'profile', source, OLD.revision, 'edited');
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION familyup.snapshot_profile_source() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    owner uuid;
    sequence bigint;
    source uuid;
BEGIN
    UPDATE familyup.families SET input_seq = input_seq + 1 WHERE id = NEW.family_id
        RETURNING owner_id, input_seq INTO owner, sequence;

    INSERT INTO familyup.sources (family_id, reporter_id, kind, current_revision)
        VALUES (NEW.family_id, owner, 'profile', NEW.revision)
        ON CONFLICT (family_id) WHERE kind = 'profile'
        DO UPDATE SET current_revision = EXCLUDED.current_revision
        RETURNING id INTO source;

    INSERT INTO familyup.source_revisions (family_id, source_id, revision, profile_payload, input_seq)
        VALUES (NEW.family_id, source, NEW.revision,
            jsonb_build_object('ageYears', NEW.age_years, 'ageAsOf', NEW.age_as_of, 'background', NEW.background),
            sequence);
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TABLE familyup.invalidations;
ALTER TABLE familyup.families DROP COLUMN invalidation_epoch;
