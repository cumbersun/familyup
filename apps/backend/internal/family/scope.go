package family

import (
	"context"
	"database/sql"
)

// Scope is resolved from the authenticated account, never from a family ID supplied by the app.
type Scope struct {
	id string
}

func ForIdentity(ctx context.Context, db *sql.DB, userID string) (Scope, error) {
	var scope Scope
	err := db.QueryRowContext(ctx, `
		SELECT id FROM familyup.families WHERE owner_id = $1 AND status = 'active'
	`, userID).Scan(&scope.id)
	return scope, err
}

type Job struct {
	ID       string
	FamilyID string
	Type     string
}

type jobStore interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// Enqueue accepts an existing transaction so callers can commit a business change and its job together.
func (scope Scope) Enqueue(ctx context.Context, db jobStore, kind, key string) (Job, error) {
	var job Job
	err := db.QueryRowContext(ctx, `
		INSERT INTO familyup.jobs (family_id, type, dedupe_key)
		SELECT id, $2, $3 FROM familyup.families WHERE id = $1 AND status = 'active'
		ON CONFLICT (family_id, type, dedupe_key) DO UPDATE SET dedupe_key = EXCLUDED.dedupe_key
		RETURNING id, family_id, type
	`, scope.id, kind, key).Scan(&job.ID, &job.FamilyID, &job.Type)
	return job, err
}

func (scope Scope) Job(ctx context.Context, db jobStore, id string) (Job, error) {
	var job Job
	err := db.QueryRowContext(ctx, `
		SELECT j.id, j.family_id, j.type
		FROM familyup.jobs j JOIN familyup.families f ON f.id = j.family_id
		WHERE j.family_id = $1 AND j.id = $2 AND f.status = 'active'
	`, scope.id, id).Scan(&job.ID, &job.FamilyID, &job.Type)
	return job, err
}
