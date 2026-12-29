package family

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Claim struct {
	ID          string
	FamilyID    string
	Type        string
	Payload     json.RawMessage
	Attempts    int
	MaxAttempts int
	LeaseToken  string
	LeaseUntil  time.Time
}

type Queue struct {
	DB            *sql.DB
	LeaseDuration time.Duration
	BaseBackoff   time.Duration
}

type Outbox interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func intervalMicroseconds(d time.Duration) int64 {
	if us := d.Microseconds(); us > 0 {
		return us
	}
	return 1
}

// Enqueue writes a job using the caller's transaction.
func (q Queue) Enqueue(ctx context.Context, tx Outbox, familyID, kind, key string, payload json.RawMessage) (Job, error) {
	var job Job
	trimmed := strings.TrimSpace(string(payload))
	if kind == "" || key == "" || len(trimmed) == 0 || trimmed[0] != '{' || !json.Valid(payload) {
		return job, errors.New("invalid job")
	}
	err := tx.QueryRowContext(ctx, `
		INSERT INTO familyup.jobs (family_id, type, dedupe_key, payload)
		SELECT id, $2, $3, $4 FROM familyup.families WHERE id = $1 AND status = 'active'
		ON CONFLICT (family_id, type, dedupe_key) DO UPDATE SET dedupe_key = EXCLUDED.dedupe_key
		RETURNING id, family_id, type
	`, familyID, kind, key, []byte(payload)).Scan(&job.ID, &job.FamilyID, &job.Type)
	return job, err
}

func (q Queue) Claim(ctx context.Context, workerID string) (Claim, error) {
	var claim Claim
	if workerID == "" || q.LeaseDuration <= 0 {
		return claim, errors.New("invalid worker or lease")
	}
	tx, err := q.DB.BeginTx(ctx, nil)
	if err != nil {
		return claim, err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		UPDATE familyup.jobs SET status = 'failed', lease_until = NULL, lease_token = NULL,
		  last_error_code = 'attempts_exhausted', updated_at = now()
		WHERE id IN (
			SELECT id FROM familyup.jobs
			WHERE status = 'running' AND lease_until <= now() AND attempts >= max_attempts
			FOR UPDATE SKIP LOCKED
		)
	`)
	if err != nil {
		return Claim{}, err
	}

	err = tx.QueryRowContext(ctx, `
		SELECT j.id, j.family_id, j.type, j.payload, j.attempts, j.max_attempts
		FROM familyup.jobs j
		WHERE ((j.status = 'pending' AND j.run_after <= now()) OR
		       (j.status = 'running' AND j.lease_until <= now()))
		  AND j.attempts < j.max_attempts
		  AND (j.type = 'cleanup_deletion' OR EXISTS (SELECT 1 FROM familyup.families f WHERE f.id = j.family_id AND f.status = 'active'))
		ORDER BY j.run_after, j.created_at, j.id
		FOR UPDATE SKIP LOCKED LIMIT 1
	`).Scan(&claim.ID, &claim.FamilyID, &claim.Type, &claim.Payload, &claim.Attempts, &claim.MaxAttempts)
	if errors.Is(err, sql.ErrNoRows) {
		return Claim{}, tx.Commit()
	}
	if err != nil {
		return Claim{}, err
	}
	if !json.Valid(claim.Payload) {
		return Claim{}, errors.New("invalid stored payload")
	}
	claim.LeaseToken = uuid.NewString()
	claim.Attempts++
	err = tx.QueryRowContext(ctx, `
		UPDATE familyup.jobs SET status = 'running', attempts = $2, lease_token = $3,
		  lease_until = now() + ($4 * interval '1 microsecond'), updated_at = now()
		WHERE id = $1 RETURNING lease_until
	`, claim.ID, claim.Attempts, claim.LeaseToken, intervalMicroseconds(q.LeaseDuration)).Scan(&claim.LeaseUntil)
	if err != nil {
		return Claim{}, err
	}
	if err = tx.Commit(); err != nil {
		return Claim{}, err
	}
	return claim, nil
}

func (q Queue) Complete(ctx context.Context, claim Claim) (bool, error) {
	result, err := q.DB.ExecContext(ctx, `
		UPDATE familyup.jobs SET status = 'completed', lease_until = NULL, lease_token = NULL,
		  last_error_code = NULL, updated_at = now()
		WHERE id = $1 AND family_id = $2 AND status = 'running' AND lease_token = $3 AND lease_until > now()
	`, claim.ID, claim.FamilyID, claim.LeaseToken)
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	return rows == 1, err
}

func sanitizeErrorCode(code string) string {
	code = strings.ToLower(code)
	var safe strings.Builder
	for _, r := range code {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' || r == '-' {
			safe.WriteRune(r)
		}
		if safe.Len() == 64 {
			break
		}
	}
	if safe.Len() == 0 {
		return "worker_error"
	}
	return safe.String()
}

func (q Queue) Fail(ctx context.Context, claim Claim, code string) (bool, error) {
	base := q.BaseBackoff
	if base <= 0 {
		base = time.Second
	}
	delay := base * time.Duration(1<<min(max(claim.Attempts, 1), 10))
	result, err := q.DB.ExecContext(ctx, `
		UPDATE familyup.jobs SET status = CASE WHEN attempts >= max_attempts THEN 'failed' ELSE 'pending' END,
		  lease_until = NULL, lease_token = NULL,
		  run_after = CASE WHEN attempts >= max_attempts THEN run_after ELSE now() + ($4 * interval '1 microsecond') END,
		  last_error_code = $5, updated_at = now()
		WHERE id = $1 AND family_id = $2 AND status = 'running' AND lease_token = $3 AND lease_until > now()
	`, claim.ID, claim.FamilyID, claim.LeaseToken, intervalMicroseconds(delay), sanitizeErrorCode(code))
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	return rows == 1, err
}
