-- +goose Up
CREATE TABLE familyup.deletion_ledger (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id uuid NOT NULL,
    user_id uuid,
    target_kind text NOT NULL CHECK (target_kind IN ('source', 'conversation', 'consent', 'account')),
    target_id uuid NOT NULL,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'completed', 'failed')),
    third_party_status text NOT NULL DEFAULT 'manual_review_required'
        CHECK (third_party_status IN ('not_applicable', 'manual_review_required', 'cleaned', 'failed')),
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    last_error text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    completed_at timestamptz
);

CREATE INDEX deletion_ledger_family_idx ON familyup.deletion_ledger(family_id, created_at DESC);
CREATE INDEX deletion_ledger_status_idx ON familyup.deletion_ledger(status, created_at);

-- +goose Down
DROP TABLE familyup.deletion_ledger;
