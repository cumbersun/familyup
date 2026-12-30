-- +goose Up
CREATE TABLE familyup.rights_requests (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id uuid NOT NULL REFERENCES familyup.families(id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('data_copy', 'support', 'report')),
    detail text NOT NULL,
    status text NOT NULL DEFAULT 'submitted' CHECK (status IN ('submitted', 'processing', 'completed', 'failed')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX rights_requests_family_created_idx
    ON familyup.rights_requests (family_id, created_at DESC, id DESC);

ALTER TABLE familyup.deletion_ledger
    ADD COLUMN receipt_hash bytea;

CREATE UNIQUE INDEX deletion_ledger_receipt_idx
    ON familyup.deletion_ledger (receipt_hash)
    WHERE receipt_hash IS NOT NULL;

-- +goose Down
DROP INDEX familyup.deletion_ledger_receipt_idx;
ALTER TABLE familyup.deletion_ledger DROP COLUMN receipt_hash;
DROP TABLE familyup.rights_requests;
