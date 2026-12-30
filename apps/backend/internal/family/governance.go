package family

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/auth"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

type deletionRecord struct {
	ID               string     `json:"id"`
	TargetKind       string     `json:"targetKind"`
	TargetID         string     `json:"targetId"`
	Status           string     `json:"status"`
	ThirdPartyStatus string     `json:"thirdPartyStatus"`
	Attempts         int        `json:"attempts"`
	LastError        string     `json:"lastError,omitempty"`
	CreatedAt        time.Time  `json:"createdAt"`
	CompletedAt      *time.Time `json:"completedAt,omitempty"`
}

func governanceRoutes(db *sql.DB, sessions *auth.Service) []rest.Route {
	return []rest.Route{
		{Method: http.MethodPost, Path: "/family/consent/revoke", Handler: sessions.WithIdentity(func(w http.ResponseWriter, r *http.Request, identity auth.Identity) {
			revokeConsent(w, r, db, identity.UserID)
		})},
		{Method: http.MethodDelete, Path: "/family/account", Handler: sessions.WithIdentity(func(w http.ResponseWriter, r *http.Request, identity auth.Identity) {
			deleteAccount(w, r, db, identity.UserID)
		})},
		{Method: http.MethodGet, Path: "/family/deletions", Handler: sessions.WithIdentity(func(w http.ResponseWriter, r *http.Request, identity auth.Identity) {
			listDeletions(w, r, db, identity.UserID)
		})},
		{Method: http.MethodGet, Path: "/family/rights-requests", Handler: sessions.WithIdentity(func(w http.ResponseWriter, r *http.Request, identity auth.Identity) {
			listRightsRequests(w, r, db, identity.UserID)
		})},
		{Method: http.MethodPost, Path: "/family/rights-requests/support", Handler: sessions.WithIdentity(func(w http.ResponseWriter, r *http.Request, identity auth.Identity) {
			submitSupportRequest(w, r, db, identity.UserID)
		})},
		{Method: http.MethodPost, Path: "/family/rights-requests/data-copy", Handler: sessions.WithReauthenticatedIdentity(func(w http.ResponseWriter, r *http.Request, identity auth.Identity) {
			submitRightsRequest(w, r, db, identity.UserID, "data_copy", "all_family_data")
		})},
		{Method: http.MethodGet, Path: "/family/account-deletion-status", Handler: func(w http.ResponseWriter, r *http.Request) {
			accountDeletionStatus(w, r, db)
		}},
	}
}

func recordDeletionAndEnqueue(ctx context.Context, tx *sql.Tx, familyID string, userID *string, targetKind, targetID, thirdPartyStatus string) (string, error) {
	var ledgerID string
	err := tx.QueryRowContext(ctx, `
		INSERT INTO familyup.deletion_ledger (family_id, user_id, target_kind, target_id, status, third_party_status)
		VALUES ($1, $2, $3, $4, 'pending', $5)
		RETURNING id
	`, familyID, userID, targetKind, targetID, thirdPartyStatus).Scan(&ledgerID)
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(struct {
		LedgerID string `json:"ledgerId"`
	}{LedgerID: ledgerID})
	if err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO familyup.jobs (family_id, type, dedupe_key, payload)
		VALUES ($1, 'cleanup_deletion', $2, $3)
		ON CONFLICT (family_id, type, dedupe_key) DO NOTHING
	`, familyID, "cleanup:"+ledgerID, payload); err != nil {
		return "", err
	}
	return ledgerID, nil
}

func deleteAdvisorConversation(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	id := advisorConversationID(w, r, tx, familyID)
	if id == "" {
		return
	}
	ctx := r.Context()

	// Withdraw all active sources belonging to this conversation.
	rows, err := tx.QueryContext(ctx, `
		SELECT m.source_id FROM familyup.advisor_messages m
		JOIN familyup.sources s ON s.family_id = m.family_id AND s.id = m.source_id AND s.status = 'active'
		WHERE m.family_id = $1 AND m.conversation_id = $2
	`, familyID, id)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	var sourceIDs []string
	for rows.Next() {
		var sid string
		if err := rows.Scan(&sid); err != nil {
			rows.Close()
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		sourceIDs = append(sourceIDs, sid)
	}
	rows.Close()
	if rows.Err() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE familyup.sources SET status = 'withdrawn'
		WHERE family_id = $1 AND id IN (
			SELECT source_id FROM familyup.advisor_messages WHERE family_id = $1 AND conversation_id = $2
		)
	`, familyID, id); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	for _, sid := range sourceIDs {
		if _, err := RecordInvalidation(ctx, tx, familyID, "source", sid, nil, "deleted"); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM familyup.conversations WHERE family_id = $1 AND id = $2`, familyID, id); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if _, err := tx.ExecContext(ctx, `UPDATE familyup.families SET input_seq = input_seq + 1, invalidation_epoch = invalidation_epoch + 1 WHERE id = $1`, familyID); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if _, err := recordDeletionAndEnqueue(ctx, tx, familyID, nil, "conversation", id, "manual_review_required"); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if err := tx.Commit(); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func revokeConsent(w http.ResponseWriter, r *http.Request, db *sql.DB, userID string) {
	ctx := r.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	defer tx.Rollback()

	var familyID string
	err = tx.QueryRowContext(ctx, `
		SELECT id FROM familyup.families WHERE owner_id = $1 AND status = 'active' FOR UPDATE
	`, userID).Scan(&familyID)
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusNotFound, "family_not_found")
		return
	}
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE familyup.consents SET revoked_at = now()
		WHERE family_id = $1 AND revoked_at IS NULL
	`, familyID); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if _, err := tx.ExecContext(ctx, `UPDATE familyup.families SET input_seq = input_seq + 1 WHERE id = $1`, familyID); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	epoch, err := RecordInvalidation(ctx, tx, familyID, "family", familyID, nil, "withdrawn")
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE familyup.jobs SET status = 'failed', last_error_code = 'consent_revoked', lease_token = NULL, lease_until = NULL, updated_at = now()
		WHERE family_id = $1 AND status IN ('pending', 'running') AND type <> 'cleanup_deletion'
	`, familyID); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	ledgerID, err := recordDeletionAndEnqueue(ctx, tx, familyID, &userID, "consent", familyID, "not_applicable")
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if err := tx.Commit(); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, map[string]any{
		"revoked":           true,
		"invalidationEpoch": epoch,
		"ledgerId":          ledgerID,
	})
}

func deleteAccount(w http.ResponseWriter, r *http.Request, db *sql.DB, userID string) {
	ctx := r.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	defer tx.Rollback()

	var familyID string
	err = tx.QueryRowContext(ctx, `
		SELECT id FROM familyup.families WHERE owner_id = $1 AND status = 'active' FOR UPDATE
	`, userID).Scan(&familyID)
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusNotFound, "family_not_found")
		return
	}
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE familyup.families SET status = 'disabled', invalidation_epoch = invalidation_epoch + 1, input_seq = input_seq + 1
		WHERE id = $1
	`, familyID); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE familyup.consents SET revoked_at = now() WHERE family_id = $1 AND revoked_at IS NULL
	`, familyID); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM familyup.sessions WHERE user_id = $1`, userID); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE familyup.jobs SET status = 'failed', last_error_code = 'account_deleted', lease_token = NULL, lease_until = NULL, updated_at = now()
		WHERE family_id = $1 AND status IN ('pending', 'running') AND type <> 'cleanup_deletion'
	`, familyID); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	ledgerID, err := recordDeletionAndEnqueue(ctx, tx, familyID, &userID, "account", familyID, "manual_review_required")
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	receipt := make([]byte, 32)
	if _, err := rand.Read(receipt); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	digest := sha256.Sum256(receipt)
	if _, err := tx.ExecContext(ctx, `UPDATE familyup.deletion_ledger SET receipt_hash = $1 WHERE id = $2`, digest[:], ledgerID); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if err := tx.Commit(); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, map[string]any{
		"deleted":  true,
		"ledgerId": ledgerID,
		"receipt":  hex.EncodeToString(receipt),
	})
}

// A receipt issued during authenticated deletion grants access only to that request's status.
func accountDeletionStatus(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	w.Header().Set("Cache-Control", "no-store")
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || len(token) != 64 {
		profileError(w, r, http.StatusUnauthorized, "invalid_receipt")
		return
	}
	raw, err := hex.DecodeString(token)
	if err != nil {
		profileError(w, r, http.StatusUnauthorized, "invalid_receipt")
		return
	}
	digest := sha256.Sum256(raw)
	var status string
	var thirdPartyStatus string
	err = db.QueryRowContext(r.Context(), `
		SELECT CASE WHEN ledger.status = 'pending' AND job.status = 'failed' THEN 'failed'
		            ELSE ledger.status END,
		       ledger.third_party_status
		FROM familyup.deletion_ledger ledger
		LEFT JOIN familyup.jobs job ON job.family_id = ledger.family_id
			AND job.type = 'cleanup_deletion' AND job.dedupe_key = 'cleanup:' || ledger.id::text
		WHERE ledger.receipt_hash = $1 AND ledger.target_kind = 'account'
		  AND ledger.created_at > now() - interval '30 days'
	`, digest[:]).Scan(&status, &thirdPartyStatus)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		profileError(w, r, http.StatusUnauthorized, "invalid_receipt")
	case err != nil:
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
	default:
		httpx.OkJsonCtx(r.Context(), w, map[string]string{"status": status, "thirdPartyStatus": thirdPartyStatus})
	}
}

func listDeletions(w http.ResponseWriter, r *http.Request, db *sql.DB, userID string) {
	ctx := r.Context()
	var familyID string
	err := db.QueryRowContext(ctx, `SELECT id FROM familyup.families WHERE owner_id = $1`, userID).Scan(&familyID)
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusNotFound, "family_not_found")
		return
	}
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	rows, err := db.QueryContext(ctx, `
		SELECT ledger.id, ledger.target_kind, ledger.target_id,
		       CASE WHEN ledger.status = 'pending' AND job.status = 'failed' THEN 'failed' ELSE ledger.status END,
		       ledger.third_party_status, greatest(ledger.attempts, coalesce(job.attempts, 0)),
		       CASE WHEN ledger.status = 'pending' THEN coalesce(nullif(job.last_error_code, ''), ledger.last_error) ELSE ledger.last_error END,
		       ledger.created_at, ledger.completed_at
		FROM familyup.deletion_ledger ledger
		LEFT JOIN familyup.jobs job ON job.family_id = ledger.family_id
		  AND job.type = 'cleanup_deletion' AND job.dedupe_key = 'cleanup:' || ledger.id::text
		WHERE ledger.family_id = $1
		ORDER BY ledger.created_at DESC LIMIT 50
	`, familyID)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	defer rows.Close()
	result := make([]deletionRecord, 0)
	for rows.Next() {
		var item deletionRecord
		var completed sql.NullTime
		if err := rows.Scan(&item.ID, &item.TargetKind, &item.TargetID, &item.Status,
			&item.ThirdPartyStatus, &item.Attempts, &item.LastError, &item.CreatedAt, &completed); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		if completed.Valid {
			t := completed.Time.UTC()
			item.CompletedAt = &t
		}
		item.CreatedAt = item.CreatedAt.UTC()
		result = append(result, item)
	}
	if rows.Err() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, result)
}

// ProcessDeletionCleanup executes background derived-data and account cleanup tracked in deletion_ledger.
func ProcessDeletionCleanup(ctx context.Context, db *sql.DB, claim Claim) error {
	var payload struct {
		LedgerID string `json:"ledgerId"`
	}
	if json.Unmarshal(claim.Payload, &payload) != nil || !sourceID.MatchString(payload.LedgerID) {
		return ErrStaleSource
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var leasedJob string
	err = tx.QueryRowContext(ctx, `
		SELECT id FROM familyup.jobs
		WHERE id = $1 AND family_id = $2 AND lease_token = $3
		  AND type = 'cleanup_deletion' AND status = 'running' AND lease_until > clock_timestamp()
		FOR UPDATE
	`, claim.ID, claim.FamilyID, claim.LeaseToken).Scan(&leasedJob)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrStaleLease
	}
	if err != nil {
		return err
	}

	var familyID, targetKind, targetID string
	var userID sql.NullString
	err = tx.QueryRowContext(ctx, `
		SELECT family_id, user_id::text, target_kind, target_id
		FROM familyup.deletion_ledger WHERE id = $1 AND family_id = $2 FOR UPDATE
	`, payload.LedgerID, claim.FamilyID).Scan(&familyID, &userID, &targetKind, &targetID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrStaleSource
	}
	if err != nil {
		return err
	}

	// Consent was revoked in the request transaction. A delayed cleanup
	// must preserve any authorization and jobs created after that request.
	if targetKind != "consent" {
		if err := applyDeletionEntry(ctx, tx, familyID, userID.String, targetKind, targetID); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE familyup.deletion_ledger
		SET attempts = attempts + 1, status = 'completed', last_error = '', completed_at = now()
		WHERE id = $1
	`, payload.LedgerID); err != nil {
		return err
	}
	// If the account was deleted, its jobs row was cascaded; otherwise mark job completed.
	if targetKind != "account" {
		if _, err := tx.ExecContext(ctx, `
			UPDATE familyup.jobs SET status = 'completed', lease_token = NULL, lease_until = NULL, updated_at = now()
			WHERE id = $1 AND family_id = $2 AND lease_token = $3 AND status = 'running'
		`, claim.ID, claim.FamilyID, claim.LeaseToken); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func applyDeletionEntry(ctx context.Context, tx *sql.Tx, familyID, userID, targetKind, targetID string) error {
	switch targetKind {
	case "source":
		if _, err := tx.ExecContext(ctx, `UPDATE familyup.sources SET status = 'withdrawn' WHERE family_id = $1 AND id = $2`, familyID, targetID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM familyup.diary_analyses WHERE family_id = $1 AND source_id = $2`, familyID, targetID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM familyup.advisor_attempts WHERE family_id = $1 AND source_id = $2`, familyID, targetID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM familyup.event_sources WHERE family_id = $1 AND source_id = $2`, familyID, targetID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM familyup.growth_events e
			WHERE e.family_id = $1 AND NOT EXISTS (
				SELECT FROM familyup.event_sources es WHERE es.family_id = e.family_id AND es.event_id = e.id
			)
		`, familyID); err != nil {
			return err
		}
	case "conversation":
		if _, err := tx.ExecContext(ctx, `
			UPDATE familyup.sources SET status = 'withdrawn'
			WHERE family_id = $1 AND id IN (SELECT source_id FROM familyup.advisor_messages WHERE family_id = $1 AND conversation_id = $2)
		`, familyID, targetID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM familyup.advisor_attempts
			WHERE family_id = $1 AND source_id IN (SELECT source_id FROM familyup.advisor_messages WHERE family_id = $1 AND conversation_id = $2)
		`, familyID, targetID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM familyup.conversations WHERE family_id = $1 AND id = $2`, familyID, targetID); err != nil {
			return err
		}
	case "consent":
		if _, err := tx.ExecContext(ctx, `
			UPDATE familyup.consents SET revoked_at = coalesce(revoked_at, now()) WHERE family_id = $1
		`, familyID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE familyup.jobs SET status = 'failed', last_error_code = 'consent_revoked', lease_token = NULL, lease_until = NULL, updated_at = now()
			WHERE family_id = $1 AND status IN ('pending', 'running') AND type <> 'cleanup_deletion'
		`, familyID); err != nil {
			return err
		}
	case "account":
		if userID != "" {
			if _, err := tx.ExecContext(ctx, `DELETE FROM familyup.sessions WHERE user_id = $1`, userID); err != nil {
				return err
			}
			// Deleting user cascades families, profiles, consents, sources, revisions, conversations, events, cognition, jobs.
			// deletion_ledger has no FK to families/users so it survives for backup replay and audit.
			if _, err := tx.ExecContext(ctx, `DELETE FROM familyup.users WHERE id = $1`, userID); err != nil {
				return err
			}
		} else {
			if _, err := tx.ExecContext(ctx, `DELETE FROM familyup.families WHERE id = $1`, familyID); err != nil {
				return err
			}
		}
	}
	return nil
}

// ReplayDeletionLedger re-applies all deletion_ledger constraints idempotently after a backup restore.
func ReplayDeletionLedger(ctx context.Context, db *sql.DB) (int, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `
		SELECT id, family_id, coalesce(user_id::text, ''), target_kind, target_id
		FROM familyup.deletion_ledger
		ORDER BY created_at ASC
	`)
	if err != nil {
		return 0, err
	}
	type entry struct {
		id, familyID, userID, kind, targetID string
	}
	var entries []entry
	for rows.Next() {
		var e entry
		if err := rows.Scan(&e.id, &e.familyID, &e.userID, &e.kind, &e.targetID); err != nil {
			rows.Close()
			return 0, err
		}
		entries = append(entries, e)
	}
	rows.Close()
	if rows.Err() != nil {
		return 0, rows.Err()
	}

	for _, e := range entries {
		if err := applyDeletionEntry(ctx, tx, e.familyID, e.userID, e.kind, e.targetID); err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE familyup.deletion_ledger SET status = 'completed', completed_at = coalesce(completed_at, now()) WHERE id = $1
		`, e.id); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(entries), nil
}

type LedgerSnapshotEntry struct {
	ReceiptHash      []byte    `json:"receiptHash,omitempty"`
	ID               string    `json:"id"`
	FamilyID         string    `json:"familyId"`
	UserID           string    `json:"userId,omitempty"`
	TargetKind       string    `json:"targetKind"`
	TargetID         string    `json:"targetId"`
	Status           string    `json:"status"`
	ThirdPartyStatus string    `json:"thirdPartyStatus"`
	Attempts         int       `json:"attempts"`
	LastError        string    `json:"lastError,omitempty"`
	CreatedAt        time.Time `json:"createdAt"`
}

// ExportDeletionLedger exports sanitized deletion_ledger rows (zero PII) for off-database archival prior to backup restore.
func ExportDeletionLedger(ctx context.Context, db *sql.DB) ([]LedgerSnapshotEntry, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, family_id, coalesce(user_id::text, ''), target_kind, target_id, status, third_party_status, attempts, last_error, created_at, receipt_hash
		FROM familyup.deletion_ledger
		ORDER BY created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]LedgerSnapshotEntry, 0)
	for rows.Next() {
		var e LedgerSnapshotEntry
		if err := rows.Scan(&e.ID, &e.FamilyID, &e.UserID, &e.TargetKind, &e.TargetID,
			&e.Status, &e.ThirdPartyStatus, &e.Attempts, &e.LastError, &e.CreatedAt, &e.ReceiptHash); err != nil {
			return nil, err
		}
		e.CreatedAt = e.CreatedAt.UTC()
		result = append(result, e)
	}
	return result, rows.Err()
}

// ImportAndReplayDeletionLedger merges an exported ledger snapshot into a restored database and replays all deletion constraints.
func ImportAndReplayDeletionLedger(ctx context.Context, db *sql.DB, snapshot []LedgerSnapshotEntry) (int, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	for _, e := range snapshot {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO familyup.deletion_ledger (id, family_id, user_id, target_kind, target_id, status, third_party_status, attempts, last_error, created_at, receipt_hash)
			VALUES ($1, $2, nullif($3, '')::uuid, $4, $5, $6, $7, $8, $9, $10, $11)
			ON CONFLICT (id) DO UPDATE SET receipt_hash = EXCLUDED.receipt_hash
			WHERE deletion_ledger.receipt_hash IS NULL AND EXCLUDED.receipt_hash IS NOT NULL
		`, e.ID, e.FamilyID, e.UserID, e.TargetKind, e.TargetID, e.Status, e.ThirdPartyStatus, e.Attempts, e.LastError, e.CreatedAt, e.ReceiptHash); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return ReplayDeletionLedger(ctx, db)
}

// RecordThirdPartyCleanupAttempt records third-party cleanup outcomes and retry failures in deletion_ledger.
func RecordThirdPartyCleanupAttempt(ctx context.Context, db *sql.DB, ledgerID, thirdPartyStatus, errorCode string) error {
	res, err := db.ExecContext(ctx, `
		UPDATE familyup.deletion_ledger
		SET attempts = attempts + 1,
		    third_party_status = $2,
		    last_error = $3
		WHERE id = $1
	`, ledgerID, thirdPartyStatus, errorCode)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// Exported helper for deleting a conversation id path variable safely in tests.
var _ = pathvar.Vars
