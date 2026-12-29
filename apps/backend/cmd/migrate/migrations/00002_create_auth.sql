-- +goose Up
CREATE TABLE familyup.users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auth_subject text NOT NULL UNIQUE,
    password_hash bytea NOT NULL CHECK (octet_length(password_hash) = 49),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE familyup.sessions (
    token_hash bytea PRIMARY KEY CHECK (octet_length(token_hash) = 32),
    user_id uuid NOT NULL REFERENCES familyup.users(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);
CREATE INDEX sessions_user_id_idx ON familyup.sessions(user_id);

-- +goose Down
DROP TABLE familyup.sessions;
DROP TABLE familyup.users;
