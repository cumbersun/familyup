-- +goose Up
ALTER TABLE familyup.profiles
    ADD COLUMN age_kind text NOT NULL DEFAULT 'completed_years',
    ADD COLUMN birth_month date,
    ADD CONSTRAINT profile_age_kind_check CHECK (
        (age_kind IN ('completed_years', 'estimated_years') AND birth_month IS NULL)
        OR (age_kind = 'birth_month' AND birth_month IS NOT NULL AND extract(day FROM birth_month) = 1)
    );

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
            jsonb_build_object('ageYears', NEW.age_years, 'ageAsOf', NEW.age_as_of, 'background', NEW.background,
                               'ageKind', NEW.age_kind, 'birthMonth', to_char(NEW.birth_month, 'YYYY-MM')),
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

ALTER TABLE familyup.profiles
    DROP CONSTRAINT profile_age_kind_check,
    DROP COLUMN birth_month,
    DROP COLUMN age_kind;
