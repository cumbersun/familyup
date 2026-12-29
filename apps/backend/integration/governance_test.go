package integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/family"
)

func TestDataGovernanceDeletionRevocationAndCleanup(t *testing.T) {
	db := openTestDB(t)
	provider := family.PrototypeProvider("")
	owner := newQueueFixture(t, db, provider)
	other := newQueueFixture(t, db, provider)
	queue := family.Queue{DB: db, LeaseDuration: time.Minute}

	// 1. Create a diary + analysis, then delete diary -> invalidates and cleans derived data via ledger.
	var diary struct{ ID string }
	owner.call(t, http.MethodPost, "/sources", owner.token,
		map[string]string{"Idempotency-Key": "gov-diary-1"},
		map[string]string{"entry": "diary", "text": "虚构家庭日记：今天一起搭积木。"}, http.StatusCreated, &diary)
	owner.call(t, http.MethodPost, "/diary/"+diary.ID+"/analysis", owner.token,
		map[string]string{"Idempotency-Key": "gov-diary-analyze-1"}, nil, http.StatusOK, nil)

	// Cross-family delete must fail with 404.
	other.call(t, http.MethodDelete, "/sources/"+diary.ID, other.token, nil, nil, http.StatusNotFound, nil)

	// Owner deletes diary.
	owner.call(t, http.MethodDelete, "/sources/"+diary.ID, owner.token, nil, nil, http.StatusNoContent, nil)
	owner.call(t, http.MethodGet, "/sources/"+diary.ID, owner.token, nil, nil, http.StatusNotFound, nil)

	// 2. Create advisor conversation + message, then delete conversation.
	var conv, msg struct{ ID string }
	owner.call(t, http.MethodPost, "/advisor/conversations", owner.token,
		map[string]string{"Idempotency-Key": "gov-conv-1"}, nil, http.StatusOK, &conv)
	owner.call(t, http.MethodPost, "/advisor/conversations/"+conv.ID+"/messages", owner.token,
		map[string]string{"Idempotency-Key": "gov-msg-1"},
		map[string]string{"text": "虚构咨询消息"}, http.StatusOK, &msg)

	other.call(t, http.MethodDelete, "/advisor/conversations/"+conv.ID, other.token, nil, nil, http.StatusNotFound, nil)
	owner.call(t, http.MethodDelete, "/advisor/conversations/"+conv.ID, owner.token, nil, nil, http.StatusNoContent, nil)
	owner.call(t, http.MethodGet, "/advisor/conversations/"+conv.ID+"/messages", owner.token, nil, nil, http.StatusNotFound, nil)

	// Drain cleanup_deletion jobs and verify ledger records transition to completed.
	cleaned := 0
	for range 20 {
		job, err := queue.Claim(t.Context(), "gov-worker")
		if err != nil {
			t.Fatal(err)
		}
		if job.ID == "" {
			break
		}
		switch job.Type {
		case "cleanup_deletion":
			if err := family.ProcessDeletionCleanup(t.Context(), db, job); err != nil {
				t.Fatalf("cleanup_deletion failed: %v", err)
			}
			cleaned++
		default:
			if _, err := queue.DiscardStale(t.Context(), job, "test_drain"); err != nil {
				t.Fatal(err)
			}
		}
	}
	if cleaned < 2 {
		t.Fatalf("expected at least 2 cleanup_deletion jobs processed, got %d", cleaned)
	}

	var deletions []struct {
		TargetKind       string `json:"targetKind"`
		Status           string `json:"status"`
		ThirdPartyStatus string `json:"thirdPartyStatus"`
	}
	owner.call(t, http.MethodGet, "/family/deletions", owner.token, nil, nil, http.StatusOK, &deletions)
	if len(deletions) < 2 {
		t.Fatalf("expected deletion ledger entries, got %+v", deletions)
	}
	for _, d := range deletions {
		if d.Status != "completed" {
			t.Fatalf("expected completed cleanup status, got %+v", d)
		}
	}

	// 3. Revoke consent -> stops AI / source operations immediately.
	var revokeRes struct {
		Revoked bool `json:"revoked"`
	}
	owner.call(t, http.MethodPost, "/family/consent/revoke", owner.token, nil, nil, http.StatusOK, &revokeRes)
	if !revokeRes.Revoked {
		t.Fatal("expected revoked=true")
	}
	owner.call(t, http.MethodPost, "/sources", owner.token,
		map[string]string{"Idempotency-Key": "gov-after-revoke"},
		map[string]string{"entry": "diary", "text": "撤权后不应允许保存"}, http.StatusForbidden, nil)

	// 4. Delete account -> revokes session immediately, worker purges family while keeping ledger.
	var delAccountRes struct {
		Deleted  bool   `json:"deleted"`
		LedgerID string `json:"ledgerId"`
	}
	owner.call(t, http.MethodDelete, "/family/account", owner.token, nil, nil, http.StatusOK, &delAccountRes)
	if !delAccountRes.Deleted || delAccountRes.LedgerID == "" {
		t.Fatalf("unexpected delete account response: %+v", delAccountRes)
	}
	// Session must be invalidated immediately (401).
	owner.call(t, http.MethodGet, "/family", owner.token, nil, nil, http.StatusUnauthorized, nil)

	// Process account cleanup job.
	accountCleaned := false
	for range 10 {
		job, err := queue.Claim(t.Context(), "gov-worker")
		if err != nil {
			t.Fatal(err)
		}
		if job.ID == "" {
			break
		}
		if job.Type == "cleanup_deletion" {
			if err := family.ProcessDeletionCleanup(t.Context(), db, job); err != nil {
				t.Fatalf("account cleanup failed: %v", err)
			}
			accountCleaned = true
		}
	}
	if !accountCleaned {
		t.Fatal("expected account cleanup_deletion job to run")
	}

	// Verify family rows are purged while deletion_ledger retains completed audit record.
	var familyCount int
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM familyup.families WHERE id = $1`, owner.familyID).Scan(&familyCount); err != nil {
		t.Fatal(err)
	}
	if familyCount != 0 {
		t.Fatalf("expected deleted family to be purged, found %d", familyCount)
	}
	var ledgerStatus, tpStatus string
	if err := db.QueryRowContext(t.Context(), `SELECT status, third_party_status FROM familyup.deletion_ledger WHERE id = $1`, delAccountRes.LedgerID).Scan(&ledgerStatus, &tpStatus); err != nil {
		t.Fatal(err)
	}
	if ledgerStatus != "completed" || tpStatus != "manual_review_required" {
		t.Fatalf("unexpected account ledger state: status=%s third_party=%s", ledgerStatus, tpStatus)
	}
	// Clean up test ledger rows.
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM familyup.deletion_ledger WHERE family_id = $1`, owner.familyID)
	})
}
