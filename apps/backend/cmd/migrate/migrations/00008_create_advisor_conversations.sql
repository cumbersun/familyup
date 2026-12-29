-- +goose Up
CREATE TABLE familyup.conversations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id uuid NOT NULL REFERENCES familyup.families(id) ON DELETE CASCADE,
    position bigint GENERATED ALWAYS AS IDENTITY UNIQUE,
    request_key text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (family_id, id),
    UNIQUE (family_id, request_key)
);
CREATE INDEX conversations_family_position_idx ON familyup.conversations(family_id, position DESC);

CREATE TABLE familyup.advisor_messages (
    family_id uuid NOT NULL,
    conversation_id uuid NOT NULL,
    source_id uuid PRIMARY KEY,
    position bigint GENERATED ALWAYS AS IDENTITY UNIQUE,
    FOREIGN KEY (family_id, conversation_id) REFERENCES familyup.conversations(family_id, id) ON DELETE CASCADE,
    FOREIGN KEY (family_id, source_id) REFERENCES familyup.sources(family_id, id) ON DELETE CASCADE,
    UNIQUE (family_id, source_id)
);
CREATE INDEX advisor_messages_conversation_idx ON familyup.advisor_messages(family_id, conversation_id, position DESC);

CREATE TABLE familyup.advisor_attempts (
    family_id uuid NOT NULL,
    source_id uuid NOT NULL,
    revision bigint NOT NULL,
    attempt bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    epoch bigint NOT NULL,
    expires_at timestamptz NOT NULL DEFAULT now() + interval '1 minute',
    result jsonb,
    FOREIGN KEY (family_id, source_id) REFERENCES familyup.advisor_messages(family_id, source_id) ON DELETE CASCADE
);
CREATE INDEX advisor_attempts_source_idx ON familyup.advisor_attempts(family_id, source_id, attempt DESC);

-- +goose Down
DROP TABLE familyup.advisor_attempts;
DROP TABLE familyup.advisor_messages;
DROP TABLE familyup.conversations;
