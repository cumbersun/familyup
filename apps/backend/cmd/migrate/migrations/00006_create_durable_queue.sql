-- +goose Up
ALTER TABLE familyup.jobs
    ADD COLUMN payload jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(payload) = 'object'),
    ADD COLUMN status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'completed', 'failed')),
    ADD COLUMN attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    ADD COLUMN max_attempts integer NOT NULL DEFAULT 5 CHECK (max_attempts > 0),
    ADD COLUMN run_after timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN lease_until timestamptz,
    ADD COLUMN lease_token uuid,
    ADD COLUMN last_error_code text,
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now(),
    ADD CONSTRAINT jobs_lease_state_check
      CHECK ((status = 'running') = (lease_until IS NOT NULL AND lease_token IS NOT NULL));
CREATE INDEX jobs_claim_idx ON familyup.jobs(status, run_after, lease_until, created_at);

-- +goose Down
DROP INDEX familyup.jobs_claim_idx;
ALTER TABLE familyup.jobs DROP CONSTRAINT jobs_lease_state_check;
ALTER TABLE familyup.jobs
    DROP COLUMN updated_at,
    DROP COLUMN created_at,
    DROP COLUMN last_error_code,
    DROP COLUMN lease_token,
    DROP COLUMN lease_until,
    DROP COLUMN run_after,
    DROP COLUMN max_attempts,
    DROP COLUMN attempts,
    DROP COLUMN status,
    DROP COLUMN payload;
