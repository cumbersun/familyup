-- +goose Up
ALTER TABLE familyup.families ADD COLUMN input_seq bigint NOT NULL DEFAULT 0;
ALTER TABLE familyup.families ADD CONSTRAINT families_reporter_key UNIQUE (id, owner_id);

CREATE TABLE familyup.sources (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id uuid NOT NULL,
    reporter_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('message', 'diary', 'profile')),
    request_key text,
    current_revision bigint NOT NULL CHECK (current_revision > 0),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'withdrawn')),
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((kind = 'profile') = (request_key IS NULL)),
    UNIQUE (family_id, id),
    UNIQUE (family_id, request_key),
    FOREIGN KEY (family_id, reporter_id) REFERENCES familyup.families(id, owner_id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX one_profile_source_per_family
    ON familyup.sources(family_id) WHERE kind = 'profile';

CREATE TABLE familyup.source_revisions (
    family_id uuid NOT NULL,
    source_id uuid NOT NULL,
    revision bigint NOT NULL CHECK (revision > 0),
    body text,
    profile_payload jsonb,
    occurred_from date,
    occurred_to date,
    input_seq bigint NOT NULL CHECK (input_seq > 0),
    saved_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((body IS NULL) <> (profile_payload IS NULL)),
    CHECK ((occurred_from IS NULL AND occurred_to IS NULL) OR
           (occurred_from IS NOT NULL AND occurred_to IS NOT NULL AND occurred_from <= occurred_to)),
    PRIMARY KEY (family_id, source_id, revision),
    UNIQUE (family_id, input_seq),
    FOREIGN KEY (family_id, source_id) REFERENCES familyup.sources(family_id, id) ON DELETE CASCADE
);

ALTER TABLE familyup.sources ADD CONSTRAINT sources_current_revision_fk
    FOREIGN KEY (family_id, id, current_revision)
    REFERENCES familyup.source_revisions(family_id, source_id, revision)
    DEFERRABLE INITIALLY DEFERRED;

-- +goose StatementBegin
CREATE FUNCTION familyup.snapshot_profile_source() RETURNS trigger LANGUAGE plpgsql AS $$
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

CREATE TRIGGER profile_source_revision
    AFTER INSERT OR UPDATE OF revision ON familyup.profiles
    FOR EACH ROW EXECUTE FUNCTION familyup.snapshot_profile_source();

-- v4 only retained the current profile. Snapshot that version without inventing earlier versions.
UPDATE familyup.profiles SET revision = revision;

-- +goose Down
DROP TRIGGER profile_source_revision ON familyup.profiles;
DROP FUNCTION familyup.snapshot_profile_source();
ALTER TABLE familyup.sources DROP CONSTRAINT sources_current_revision_fk;
DROP TABLE familyup.source_revisions;
DROP TABLE familyup.sources;
ALTER TABLE familyup.families DROP CONSTRAINT families_reporter_key;
ALTER TABLE familyup.families DROP COLUMN input_seq;
