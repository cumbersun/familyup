package integration

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/family"
)

func TestSourceInvalidationAndReadFiltering(t *testing.T) {
	db := openTestDB(t)
	first := newQueueFixture(t, db)
	second := newQueueFixture(t, db)
	ctx := t.Context()

	type sourceResp struct {
		ID       string `json:"id"`
		Entry    string `json:"entry"`
		Revision int64  `json:"revision"`
		Text     string `json:"text"`
	}
	type listResp struct {
		InvalidationEpoch int64        `json:"invalidationEpoch"`
		Sources           []sourceResp `json:"sources"`
	}

	var s1, s2 sourceResp
	first.call(t, http.MethodPost, "/sources", first.token, map[string]string{"Idempotency-Key": "inv-s1"}, map[string]any{
		"entry": "advisor",
		"text":  "fictional observation one",
	}, http.StatusCreated, &s1)
	first.call(t, http.MethodPost, "/sources", first.token, map[string]string{"Idempotency-Key": "inv-s2"}, map[string]any{
		"entry": "diary",
		"text":  "fictional diary two",
	}, http.StatusCreated, &s2)

	var listed listResp
	first.call(t, http.MethodGet, "/sources", first.token, nil, nil, http.StatusOK, &listed)
	if listed.InvalidationEpoch != 0 || len(listed.Sources) != 2 {
		t.Fatalf("expected epoch 0 and 2 sources, got epoch=%d len=%d", listed.InvalidationEpoch, len(listed.Sources))
	}

	// Edit s1 -> revision 2, epoch increments to 1, invalidation recorded for s1@1.
	var s1Edited sourceResp
	first.call(t, http.MethodPatch, "/sources/"+s1.ID, first.token, nil, map[string]any{
		"expectedRevision": 1,
		"text":             "fictional observation one revised",
	}, http.StatusOK, &s1Edited)
	if s1Edited.Revision != 2 {
		t.Fatalf("expected revision 2, got %d", s1Edited.Revision)
	}

	// Idempotent replay of s1's original create key still returns 200 OK.
	var s1Replay sourceResp
	first.call(t, http.MethodPost, "/sources", first.token, map[string]string{"Idempotency-Key": "inv-s1"}, map[string]any{
		"entry": "advisor",
		"text":  "fictional observation one",
	}, http.StatusOK, &s1Replay)
	if s1Replay.ID != s1.ID {
		t.Fatal("idempotent create replay failed after edit")
	}

	// Check epoch & invalidation record after edit.
	first.call(t, http.MethodGet, "/sources", first.token, nil, nil, http.StatusOK, &listed)
	if listed.InvalidationEpoch != 1 || len(listed.Sources) != 2 {
		t.Fatalf("expected epoch 1 and 2 sources after edit, got epoch=%d len=%d", listed.InvalidationEpoch, len(listed.Sources))
	}

	// Cross-household withdrawal must be rejected.
	second.call(t, http.MethodDelete, "/sources/"+s2.ID, second.token, nil, nil, http.StatusNotFound, nil)

	// Withdraw s2 -> epoch increments to 2, s2 filtered from GET /sources/:id, GET /sources, and ReadSnapshot.
	first.call(t, http.MethodDelete, "/sources/"+s2.ID, first.token, nil, nil, http.StatusNoContent, nil)
	first.call(t, http.MethodGet, "/sources/"+s2.ID, first.token, nil, nil, http.StatusNotFound, nil)
	first.call(t, http.MethodDelete, "/sources/"+s2.ID, first.token, nil, nil, http.StatusNotFound, nil)

	first.call(t, http.MethodGet, "/sources", first.token, nil, nil, http.StatusOK, &listed)
	if listed.InvalidationEpoch != 2 || len(listed.Sources) != 1 || listed.Sources[0].ID != s1.ID || listed.Sources[0].Revision != 2 {
		t.Fatalf("unexpected sources after withdrawal: %+v", listed)
	}

	snap, err := family.ReadSnapshot(ctx, db, first.familyID)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Epoch != 2 || len(snap.Sources) != 1 || snap.Sources[0].ID != s1.ID || snap.Sources[0].Revision != 2 {
		t.Fatalf("unexpected snapshot after withdrawal: %+v", snap)
	}

	// Profile update also increments invalidation_epoch and records profile invalidation.
	first.call(t, http.MethodPut, "/family/profile", first.token, nil, map[string]any{
		"background": "updated fictional background",
	}, http.StatusOK, nil)
	snap, err = family.ReadSnapshot(ctx, db, first.familyID)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Epoch != 3 {
		t.Fatalf("expected epoch 3 after profile update, got %d", snap.Epoch)
	}
	var profileInvCount int
	if err := db.QueryRowContext(ctx, `
		SELECT count(*) FROM familyup.invalidations
		WHERE family_id = $1 AND target_kind = 'profile' AND target_revision = 1 AND reason = 'edited'
	`, first.familyID).Scan(&profileInvCount); err != nil {
		t.Fatal(err)
	}
	if profileInvCount != 1 {
		t.Fatalf("expected 1 profile invalidation record, got %d", profileInvCount)
	}

	// Explicit invalidation on s1's current revision immediately filters it out of reads.
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	rev2 := int64(2)
	newEpoch, err := family.RecordInvalidation(ctx, tx, first.familyID, "source", s1.ID, &rev2, "corrected")
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if newEpoch != 4 {
		t.Fatalf("expected epoch 4 after correction invalidation, got %d", newEpoch)
	}
	first.call(t, http.MethodGet, "/sources/"+s1.ID, first.token, nil, nil, http.StatusNotFound, nil)
	first.call(t, http.MethodGet, "/sources", first.token, nil, nil, http.StatusOK, &listed)
	if listed.InvalidationEpoch != 4 || len(listed.Sources) != 0 {
		t.Fatalf("expected epoch 4 and 0 effective sources, got %+v", listed)
	}
}

func TestStaleTasksCannotCommit(t *testing.T) {
	db := openTestDB(t)
	f := newQueueFixture(t, db)
	ctx := t.Context()

	type sourceResp struct {
		ID       string `json:"id"`
		Revision int64  `json:"revision"`
		Text     string `json:"text"`
	}

	var s1, s2 sourceResp
	f.call(t, http.MethodPost, "/sources", f.token, map[string]string{"Idempotency-Key": "commit-s1"}, map[string]any{
		"entry": "advisor",
		"text":  "fictional source for stale commit test",
	}, http.StatusCreated, &s1)
	f.call(t, http.MethodPost, "/sources", f.token, map[string]string{"Idempotency-Key": "commit-s2"}, map[string]any{
		"entry": "diary",
		"text":  "fictional diary for epoch bump",
	}, http.StatusCreated, &s2)

	queue := family.Queue{DB: db, LeaseDuration: 500 * time.Millisecond}

	// Claim s1@1 job first.
	claim1, err := queue.Claim(ctx, "worker-stale")
	if err != nil || claim1.ID == "" {
		t.Fatalf("expected first claim, got %+v err=%v", claim1, err)
	}
	var payload1 struct {
		SourceID string `json:"sourceId"`
		Revision int64  `json:"revision"`
	}
	if err := json.Unmarshal(claim1.Payload, &payload1); err != nil {
		t.Fatal(err)
	}
	if payload1.SourceID != s1.ID || payload1.Revision != 1 {
		t.Fatalf("unexpected claim1 payload: %+v", payload1)
	}

	// Snapshot before any invalidation (epoch 0).
	snapBefore, err := family.ReadSnapshot(ctx, db, f.familyID)
	if err != nil || snapBefore.Epoch != 0 {
		t.Fatalf("expected epoch 0, got %+v err=%v", snapBefore, err)
	}

	// Parent edits s1 to revision 2 while worker holds claim1 for s1@1.
	f.call(t, http.MethodPatch, "/sources/"+s1.ID, f.token, nil, map[string]any{
		"expectedRevision": 1,
		"text":             "fictional source edited to rev 2",
	}, http.StatusOK, nil)

	// 1. Stale source revision commit must be rejected and callback must not execute.
	executed := false
	err = family.CommitWithCheck(ctx, db, family.CommitCheck{
		FamilyID: f.familyID,
		Sources:  []family.SourceRef{{SourceID: s1.ID, Revision: 1}},
		Claim:    &claim1,
	}, func(*sql.Tx) error {
		executed = true
		return nil
	})
	if !errors.Is(err, family.ErrStaleSource) || executed {
		t.Fatalf("expected ErrStaleSource without executing callback, got err=%v executed=%v", err, executed)
	}

	// Discard stale job cleanly; original source s1@2 must remain intact.
	if ok, err := queue.DiscardStale(ctx, claim1, "stale_source"); err != nil || !ok {
		t.Fatalf("DiscardStale failed: ok=%v err=%v", ok, err)
	}
	var staleStatus, staleCode string
	if err := db.QueryRowContext(ctx, `SELECT status, last_error_code FROM familyup.jobs WHERE id = $1`, claim1.ID).Scan(&staleStatus, &staleCode); err != nil {
		t.Fatal(err)
	}
	if staleStatus != "failed" || staleCode != "stale_source" {
		t.Fatalf("unexpected discarded job state: status=%s code=%s", staleStatus, staleCode)
	}

	// 2. Stale epoch commit must be rejected even if referenced source revision is current.
	err = family.CommitWithCheck(ctx, db, family.CommitCheck{
		FamilyID:      f.familyID,
		ExpectedEpoch: &snapBefore.Epoch,
		Sources:       []family.SourceRef{{SourceID: s2.ID, Revision: 1}},
	}, func(*sql.Tx) error {
		executed = true
		return nil
	})
	if !errors.Is(err, family.ErrStaleEpoch) || executed {
		t.Fatalf("expected ErrStaleEpoch without executing callback, got err=%v executed=%v", err, executed)
	}

	// 3. Withdraw s2 -> commit referencing s2@1 must be rejected with ErrStaleSource.
	f.call(t, http.MethodDelete, "/sources/"+s2.ID, f.token, nil, nil, http.StatusNoContent, nil)
	snapAfterWithdraw, err := family.ReadSnapshot(ctx, db, f.familyID)
	if err != nil {
		t.Fatal(err)
	}
	err = family.CommitWithCheck(ctx, db, family.CommitCheck{
		FamilyID:      f.familyID,
		ExpectedEpoch: &snapAfterWithdraw.Epoch,
		Sources:       []family.SourceRef{{SourceID: s2.ID, Revision: 1}},
	}, func(*sql.Tx) error {
		executed = true
		return nil
	})
	if !errors.Is(err, family.ErrStaleSource) || executed {
		t.Fatalf("expected ErrStaleSource for withdrawn source, got err=%v executed=%v", err, executed)
	}

	// 4. Claim s2@1 job and let its lease expire -> CommitWithCheck must reject with ErrStaleLease.
	shortQueue := family.Queue{DB: db, LeaseDuration: 100 * time.Millisecond}
	claimS2, err := shortQueue.Claim(ctx, "worker-short-lease")
	if err != nil || claimS2.ID == "" {
		t.Fatalf("expected s2 claim, got %+v err=%v", claimS2, err)
	}
	time.Sleep(150 * time.Millisecond)
	err = family.CommitWithCheck(ctx, db, family.CommitCheck{
		FamilyID:      f.familyID,
		ExpectedEpoch: &snapAfterWithdraw.Epoch,
		Sources:       []family.SourceRef{{SourceID: s1.ID, Revision: 2}},
		Claim:         &claimS2,
	}, func(*sql.Tx) error {
		executed = true
		return nil
	})
	if !errors.Is(err, family.ErrStaleLease) || executed {
		t.Fatalf("expected ErrStaleLease for expired lease, got err=%v executed=%v", err, executed)
	}

	// 5. Claim s1@2 job (first discard or complete s2 job, or loop until we get s1@2) and commit with matching epoch, revision, and active lease.
	var claimS1V2 family.Claim
	for range 3 {
		c, err := queue.Claim(ctx, "worker-fresh")
		if err != nil || c.ID == "" {
			t.Fatalf("expected claim, got %+v err=%v", c, err)
		}
		var p struct {
			SourceID string `json:"sourceId"`
			Revision int64  `json:"revision"`
		}
		if err := json.Unmarshal(c.Payload, &p); err != nil {
			t.Fatal(err)
		}
		if p.SourceID == s1.ID && p.Revision == 2 {
			claimS1V2 = c
			break
		}
		if _, err := queue.DiscardStale(ctx, c, "stale_source"); err != nil {
			t.Fatal(err)
		}
	}
	if claimS1V2.ID == "" {
		t.Fatal("did not claim s1@2 job")
	}

	committed := false
	err = family.CommitWithCheck(ctx, db, family.CommitCheck{
		FamilyID:      f.familyID,
		ExpectedEpoch: &snapAfterWithdraw.Epoch,
		Sources:       []family.SourceRef{{SourceID: s1.ID, Revision: 2}},
		Claim:         &claimS1V2,
	}, func(*sql.Tx) error {
		committed = true
		return nil
	})
	if err != nil || !committed {
		t.Fatalf("valid CommitWithCheck failed: err=%v committed=%v", err, committed)
	}
	var jobStatus string
	if err := db.QueryRowContext(ctx, `SELECT status FROM familyup.jobs WHERE id = $1`, claimS1V2.ID).Scan(&jobStatus); err != nil {
		t.Fatal(err)
	}
	if jobStatus != "completed" {
		t.Fatalf("expected job completed after valid CommitWithCheck, got %s", jobStatus)
	}

	// 6. Inactive family cannot commit.
	if _, err := db.ExecContext(ctx, `UPDATE familyup.families SET status = 'disabled' WHERE id = $1`, f.familyID); err != nil {
		t.Fatal(err)
	}
	err = family.CommitWithCheck(ctx, db, family.CommitCheck{
		FamilyID: f.familyID,
	}, nil)
	if !errors.Is(err, family.ErrFamilyInactive) {
		t.Fatalf("expected ErrFamilyInactive, got %v", err)
	}
}
