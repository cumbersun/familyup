package integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/family"
)

func TestBackupRestoreReplayPreventsResurrectionAndTracksThirdPartyRetry(t *testing.T) {
	db := openTestDB(t)
	deletedUser := newQueueFixture(t, db)
	survivingUser := newQueueFixture(t, db)
	queue := family.Queue{DB: db, LeaseDuration: time.Minute}

	// Capture deletedUser's pre-deletion user row so we can simulate an older backup restoring it.
	var userID, authSubject string
	var passwordHash []byte
	if err := db.QueryRowContext(t.Context(), `
		SELECT u.id, u.auth_subject, u.password_hash
		FROM familyup.users u
		JOIN familyup.families f ON f.owner_id = u.id
		WHERE f.id = $1
	`, deletedUser.familyID).Scan(&userID, &authSubject, &passwordHash); err != nil {
		t.Fatal(err)
	}

	// Surviving user creates two diaries; one will be deleted, one must survive restore+replay.
	var keepDiary, removeDiary struct{ ID string }
	survivingUser.call(t, http.MethodPost, "/sources", survivingUser.token,
		map[string]string{"Idempotency-Key": "drill-keep"},
		map[string]string{"entry": "diary", "text": "保留的虚构日记"}, http.StatusCreated, &keepDiary)
	survivingUser.call(t, http.MethodPost, "/sources", survivingUser.token,
		map[string]string{"Idempotency-Key": "drill-remove"},
		map[string]string{"entry": "diary", "text": "即将删除的虚构日记"}, http.StatusCreated, &removeDiary)

	// Delete one diary of survivingUser and delete entire deletedUser account.
	survivingUser.call(t, http.MethodDelete, "/sources/"+removeDiary.ID, survivingUser.token, nil, nil, http.StatusNoContent, nil)
	var delAccount struct {
		Deleted  bool   `json:"deleted"`
		LedgerID string `json:"ledgerId"`
	}
	deletedUser.call(t, http.MethodDelete, "/family/account", deletedUser.token, nil, nil, http.StatusOK, &delAccount)

	// Process cleanup jobs.
	for range 20 {
		job, err := queue.Claim(t.Context(), "drill-worker")
		if err != nil {
			t.Fatal(err)
		}
		if job.ID == "" {
			break
		}
		if job.Type == "cleanup_deletion" {
			if err := family.ProcessDeletionCleanup(t.Context(), db, job); err != nil {
				t.Fatal(err)
			}
		} else {
			_, _ = queue.DiscardStale(t.Context(), job, "drill_drain")
		}
	}

	// Record a third-party cleanup failure and retry success on the account ledger entry.
	if err := family.RecordThirdPartyCleanupAttempt(t.Context(), db, delAccount.LedgerID, "failed", "vendor_timeout"); err != nil {
		t.Fatalf("record third-party failure failed: %v", err)
	}
	if err := family.RecordThirdPartyCleanupAttempt(t.Context(), db, delAccount.LedgerID, "cleaned", ""); err != nil {
		t.Fatalf("record third-party retry success failed: %v", err)
	}

	var tpStatus, lastErr string
	var attempts int
	if err := db.QueryRowContext(t.Context(), `
		SELECT third_party_status, last_error, attempts FROM familyup.deletion_ledger WHERE id = $1
	`, delAccount.LedgerID).Scan(&tpStatus, &lastErr, &attempts); err != nil {
		t.Fatal(err)
	}
	if tpStatus != "cleaned" || lastErr != "" || attempts < 3 {
		t.Fatalf("unexpected third-party retry tracking: status=%s err=%q attempts=%d", tpStatus, lastErr, attempts)
	}

	// Export sanitized deletion_ledger snapshot prior to simulated restore.
	snapshot, err := family.ExportDeletionLedger(t.Context(), db)
	if err != nil || len(snapshot) < 2 {
		t.Fatalf("export deletion ledger failed: len=%d err=%v", len(snapshot), err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM familyup.deletion_ledger WHERE family_id IN ($1, $2)`, deletedUser.familyID, survivingUser.familyID)
	})

	// SIMULATE BACKUP RESTORE HAZARD:
	// Resurrect deleted user + family, and revert removeDiary back to 'active', and wipe deletion_ledger to simulate an older dump!
	if _, err := db.ExecContext(t.Context(), `
		INSERT INTO familyup.users (id, auth_subject, password_hash, status) VALUES ($1, $2, $3, 'active')
	`, userID, authSubject, passwordHash); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), `
		INSERT INTO familyup.families (id, owner_id, timezone, status) VALUES ($1, $2, 'Asia/Shanghai', 'active')
	`, deletedUser.familyID, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), `
		UPDATE familyup.sources SET status = 'active' WHERE family_id = $1 AND id = $2
	`, survivingUser.familyID, removeDiary.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), `
		DELETE FROM familyup.deletion_ledger WHERE family_id IN ($1, $2)
	`, deletedUser.familyID, survivingUser.familyID); err != nil {
		t.Fatal(err)
	}

	// Replay exported deletion_ledger BEFORE reopening service!
	replayed, err := family.ImportAndReplayDeletionLedger(t.Context(), db, snapshot)
	if err != nil || replayed < 2 {
		t.Fatalf("import and replay failed: replayed=%d err=%v", replayed, err)
	}

	// Verify deleted account is purged again and invisible.
	var resurrectedCount int
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM familyup.families WHERE id = $1`, deletedUser.familyID).Scan(&resurrectedCount); err != nil {
		t.Fatal(err)
	}
	if resurrectedCount != 0 {
		t.Fatalf("deleted family resurrected after replay: count=%d", resurrectedCount)
	}

	// Verify surviving user's deleted diary is invisible (404), while non-deleted diary remains intact (200).
	survivingUser.call(t, http.MethodGet, "/sources/"+removeDiary.ID, survivingUser.token, nil, nil, http.StatusNotFound, nil)
	survivingUser.call(t, http.MethodGet, "/sources/"+keepDiary.ID, survivingUser.token, nil, nil, http.StatusOK, nil)
}
