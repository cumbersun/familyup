package family

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var (
	ErrFamilyInactive = errors.New("family inactive or not found")
	ErrStaleEpoch     = errors.New("stale invalidation epoch")
	ErrStaleSource    = errors.New("stale or invalidated source")
	ErrStaleLease     = errors.New("stale or expired job lease")
)

type SourceRef struct {
	SourceID string
	Revision int64
}

type EffectiveSource struct {
	ID           string    `json:"id"`
	ReporterID   string    `json:"reporterId"`
	Entry        string    `json:"entry"`
	Revision     int64     `json:"revision"`
	Text         string    `json:"text"`
	OccurredFrom string    `json:"occurredFrom,omitempty"`
	OccurredTo   string    `json:"occurredTo,omitempty"`
	SavedAt      time.Time `json:"savedAt"`
}

type Snapshot struct {
	FamilyID string
	Epoch    int64
	InputSeq int64
	Sources  []EffectiveSource
}

type CommitCheck struct {
	FamilyID      string
	ExpectedEpoch *int64
	Sources       []SourceRef
	Claim         *Claim
}

// RecordInvalidation advances invalidation_epoch and appends an invalidation entry inside the caller's transaction.
// The caller should hold a row lock on familyup.families (FOR UPDATE).
func RecordInvalidation(ctx context.Context, tx *sql.Tx, familyID, targetKind, targetID string, targetRevision *int64, reason string) (int64, error) {
	var epoch int64
	err := tx.QueryRowContext(ctx, `
		UPDATE familyup.families
		SET invalidation_epoch = invalidation_epoch + 1
		WHERE id = $1 AND status = 'active'
		RETURNING invalidation_epoch
	`, familyID).Scan(&epoch)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrFamilyInactive
	}
	if err != nil {
		return 0, err
	}
	var rev any
	if targetRevision != nil {
		rev = *targetRevision
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO familyup.invalidations (family_id, epoch, target_kind, target_id, target_revision, reason)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, familyID, epoch, targetKind, targetID, rev, reason)
	if err != nil {
		return 0, err
	}
	return epoch, nil
}

// ReadSnapshot returns a consistent view of the household's epoch, input_seq, and currently effective parent sources.
func ReadSnapshot(ctx context.Context, db *sql.DB, familyID string) (Snapshot, error) {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Snapshot{}, err
	}
	defer tx.Rollback()

	var snap Snapshot
	snap.FamilyID = familyID
	err = tx.QueryRowContext(ctx, `
		SELECT invalidation_epoch, input_seq
		FROM familyup.families
		WHERE id = $1 AND status = 'active'
	`, familyID).Scan(&snap.Epoch, &snap.InputSeq)
	if errors.Is(err, sql.ErrNoRows) {
		return Snapshot{}, ErrFamilyInactive
	}
	if err != nil {
		return Snapshot{}, err
	}

	sources, err := readEffectiveSourcesTx(ctx, tx, familyID)
	if err != nil {
		return Snapshot{}, err
	}
	snap.Sources = sources
	if err := tx.Commit(); err != nil {
		return Snapshot{}, err
	}
	return snap, nil
}

func readEffectiveSourcesTx(ctx context.Context, tx *sql.Tx, familyID string) ([]EffectiveSource, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT s.id, s.reporter_id, CASE s.kind WHEN 'diary' THEN 'diary' ELSE 'advisor' END,
		       r.revision, r.body, coalesce(r.occurred_from::text, ''), coalesce(r.occurred_to::text, ''), r.saved_at
		FROM familyup.sources s
		JOIN familyup.source_revisions r
		  ON r.family_id = s.family_id AND r.source_id = s.id AND r.revision = s.current_revision
		WHERE s.family_id = $1
		  AND s.kind IN ('message', 'diary')
		  AND s.status = 'active'
		  AND NOT EXISTS (
		      SELECT 1 FROM familyup.invalidations inv
		      WHERE inv.family_id = s.family_id
		        AND inv.target_kind = 'source'
		        AND inv.target_id = s.id
		        AND (inv.target_revision IS NULL OR inv.target_revision = r.revision)
		  )
		ORDER BY r.input_seq DESC
	`, familyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sources := make([]EffectiveSource, 0)
	for rows.Next() {
		var s EffectiveSource
		if err := rows.Scan(&s.ID, &s.ReporterID, &s.Entry, &s.Revision, &s.Text,
			&s.OccurredFrom, &s.OccurredTo, &s.SavedAt); err != nil {
			return nil, err
		}
		s.SavedAt = s.SavedAt.UTC()
		sources = append(sources, s)
	}
	return sources, rows.Err()
}

// VerifyCommit locks the household row and verifies status, invalidation_epoch, referenced source revisions,
// and optional job lease ownership inside tx. If any check fails, it returns a sentinel error and the caller
// must roll back the transaction without committing derived writes.
func VerifyCommit(ctx context.Context, tx *sql.Tx, check CommitCheck) error {
	var status string
	var epoch int64
	err := tx.QueryRowContext(ctx, `
		SELECT status, invalidation_epoch
		FROM familyup.families
		WHERE id = $1
		FOR UPDATE
	`, check.FamilyID).Scan(&status, &epoch)
	if errors.Is(err, sql.ErrNoRows) || status != "active" {
		return ErrFamilyInactive
	}
	if err != nil {
		return err
	}
	if check.ExpectedEpoch != nil && epoch != *check.ExpectedEpoch {
		return ErrStaleEpoch
	}

	for _, ref := range check.Sources {
		if ref.SourceID == "" || ref.Revision <= 0 {
			return ErrStaleSource
		}
		var valid bool
		err := tx.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM familyup.sources s
				WHERE s.family_id = $1
				  AND s.id = $2
				  AND s.status = 'active'
				  AND s.current_revision = $3
				  AND NOT EXISTS (
				      SELECT 1 FROM familyup.invalidations inv
				      WHERE inv.family_id = s.family_id
				        AND inv.target_id = s.id
				        AND inv.target_kind IN ('source', 'profile')
				        AND (inv.target_revision IS NULL OR inv.target_revision = $3)
				  )
			)
		`, check.FamilyID, ref.SourceID, ref.Revision).Scan(&valid)
		if err != nil {
			return err
		}
		if !valid {
			return ErrStaleSource
		}
	}

	if check.Claim != nil {
		if check.Claim.FamilyID != check.FamilyID || check.Claim.ID == "" || check.Claim.LeaseToken == "" {
			return ErrStaleLease
		}
		result, err := tx.ExecContext(ctx, `
			UPDATE familyup.jobs
			SET status = 'completed', lease_until = NULL, lease_token = NULL,
			    last_error_code = NULL, updated_at = now()
			WHERE id = $1 AND family_id = $2 AND status = 'running'
			  AND lease_token = $3 AND lease_until > now()
		`, check.Claim.ID, check.FamilyID, check.Claim.LeaseToken)
		if err != nil {
			return err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if rows != 1 {
			return ErrStaleLease
		}
	}
	return nil
}

// CommitWithCheck runs VerifyCommit and fn atomically in a single transaction.
// If verification fails or fn returns an error, the transaction is rolled back.
func CommitWithCheck(ctx context.Context, db *sql.DB, check CommitCheck, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := VerifyCommit(ctx, tx, check); err != nil {
		return err
	}
	if fn != nil {
		if err := fn(tx); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DiscardStale marks a leased job as terminally failed with a sanitized stale reason code
// so permanently obsolete jobs do not retry indefinitely.
func (q Queue) DiscardStale(ctx context.Context, claim Claim, code string) (bool, error) {
	if code == "" {
		code = "stale_commit"
	}
	result, err := q.DB.ExecContext(ctx, `
		UPDATE familyup.jobs
		SET status = 'failed', lease_until = NULL, lease_token = NULL,
		    last_error_code = $4, updated_at = now()
		WHERE id = $1 AND family_id = $2 AND status = 'running'
		  AND lease_token = $3 AND lease_until > now()
	`, claim.ID, claim.FamilyID, claim.LeaseToken, sanitizeErrorCode(code))
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	return rows == 1, err
}
