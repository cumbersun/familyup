-- +goose Up
ALTER TABLE familyup.families
    ADD COLUMN current_cognition_version bigint NOT NULL DEFAULT 0 CHECK (current_cognition_version >= 0),
    ADD COLUMN processed_input_seq bigint NOT NULL DEFAULT 0 CHECK (processed_input_seq >= 0 AND processed_input_seq <= input_seq);

CREATE TABLE familyup.cognition_versions (
    family_id uuid NOT NULL REFERENCES familyup.families(id) ON DELETE CASCADE,
    version bigint NOT NULL CHECK (version > 0),
    schema_version integer NOT NULL CHECK (schema_version > 0),
    watermark bigint NOT NULL CHECK (watermark > 0),
    built_epoch bigint NOT NULL CHECK (built_epoch >= 0),
    markdown text NOT NULL,
    manifest jsonb NOT NULL CHECK (jsonb_typeof(manifest) = 'array'),
    published_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (family_id, version)
);

-- +goose Down
DROP TABLE familyup.cognition_versions;
ALTER TABLE familyup.families DROP COLUMN processed_input_seq, DROP COLUMN current_cognition_version;
