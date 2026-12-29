package integration

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/auth"
	"github.com/cumbersun/familyup/apps/backend/internal/family"
	"github.com/cumbersun/familyup/apps/backend/internal/llm"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	databaseURL := os.Getenv("FAMILYUP_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("run npm run check:local to initialize a PostgreSQL test fixture")
	}
	config, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		t.Fatal("invalid PostgreSQL fixture configuration")
	}
	db := stdlib.OpenDB(*config)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

type queueFixture struct {
	mux      *http.ServeMux
	db       *sql.DB
	username string
	token    string
	familyID string
	scope    family.Scope
}

func newQueueFixture(t *testing.T, db *sql.DB, safetyProviders ...llm.Provider) queueFixture {
	t.Helper()
	sessions := auth.New(db)
	mux := http.NewServeMux()
	routes := append(sessions.Routes(), family.Routes(db, sessions)...)
	if len(safetyProviders) > 0 {
		routes = append(routes, family.SafetyRoutes(db, sessions, safetyProviders[0])...)
		routes = append(routes, family.AdvisorRoutes(db, sessions, safetyProviders[0])...)
	}
	for _, route := range routes {
		pattern := route.Method + " " + route.Path
		handler := route.Handler
		if strings.Contains(route.Path, ":id") {
			pattern = route.Method + " " + strings.ReplaceAll(route.Path, ":id", "{id}")
			orig := handler
			handler = func(w http.ResponseWriter, r *http.Request) {
				orig(w, pathvar.WithVars(r, map[string]string{"id": r.PathValue("id")}))
			}
		}
		mux.HandleFunc(pattern, handler)
	}

	f := queueFixture{
		mux:      mux,
		db:       db,
		username: "queue-" + strings.ToLower(rand.Text())[:18],
	}
	input := map[string]string{"username": f.username, "password": "fictional-test-password"}
	f.call(t, http.MethodPost, "/auth/register", "", nil, input, http.StatusCreated, nil)
	t.Cleanup(func() {
		if _, err := db.Exec("DELETE FROM familyup.users WHERE auth_subject = $1", f.username); err != nil {
			t.Error("could not clean up fictional account")
		}
	})
	var login struct{ Token string }
	f.call(t, http.MethodPost, "/auth/login", "", nil, input, http.StatusOK, &login)
	f.token = login.Token

	var household struct{ ID string }
	f.call(t, http.MethodGet, "/family", f.token, nil, nil, http.StatusOK, &household)
	f.familyID = household.ID

	age := 4
	f.call(t, http.MethodPut, "/family/profile", f.token, nil, map[string]any{
		"consentVersion": "sp001-profile-v1",
		"ageYears":       age,
		"background":     "fictional household",
	}, http.StatusOK, nil)

	var userID string
	if err := db.QueryRowContext(t.Context(), "SELECT id FROM familyup.users WHERE auth_subject = $1", f.username).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	scope, err := family.ForIdentity(t.Context(), db, userID)
	if err != nil {
		t.Fatal(err)
	}
	f.scope = scope
	return f
}

func (f queueFixture) call(t *testing.T, method, path, token string, headers map[string]string, body any, status int, output any) {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(payload)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)
	if rec.Code != status {
		t.Fatalf("%s %s: got %d (%s), want %d", method, path, rec.Code, rec.Body.String(), status)
	}
	if output != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), output); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSourceSaveAndEnqueueAtomic(t *testing.T) {
	db := openTestDB(t)
	f := newQueueFixture(t, db)
	ctx := t.Context()

	type sourceResp struct {
		ID       string `json:"id"`
		Entry    string `json:"entry"`
		Revision int64  `json:"revision"`
		Text     string `json:"text"`
	}

	secretText := "FICTIONAL-SECRET-OBSERVATION-TEXT-12345"
	var advisor sourceResp
	f.call(t, http.MethodPost, "/sources", f.token, map[string]string{"Idempotency-Key": "adv-key-1"}, map[string]any{
		"entry": "advisor",
		"text":  secretText,
	}, http.StatusCreated, &advisor)

	// Idempotent replay should not duplicate jobs.
	var advisorReplay sourceResp
	f.call(t, http.MethodPost, "/sources", f.token, map[string]string{"Idempotency-Key": "adv-key-1"}, map[string]any{
		"entry": "advisor",
		"text":  secretText,
	}, http.StatusOK, &advisorReplay)
	if advisorReplay.ID != advisor.ID {
		t.Fatal("idempotent replay returned different source id")
	}

	// Edit advisor source -> revision 2 must enqueue extract_message (not extract_advisor).
	var advisorEdited sourceResp
	f.call(t, http.MethodPatch, "/sources/"+advisor.ID, f.token, nil, map[string]any{
		"expectedRevision": 1,
		"text":             secretText + " edited",
	}, http.StatusOK, &advisorEdited)
	if advisorEdited.Revision != 2 {
		t.Fatalf("got revision %d, want 2", advisorEdited.Revision)
	}

	// Create and edit diary source -> extract_diary jobs for rev 1 and rev 2.
	var diary sourceResp
	f.call(t, http.MethodPost, "/sources", f.token, map[string]string{"Idempotency-Key": "diary-key-1"}, map[string]any{
		"entry": "diary",
		"text":  "FICTIONAL-DIARY-BODY",
	}, http.StatusCreated, &diary)
	f.call(t, http.MethodPatch, "/sources/"+diary.ID, f.token, nil, map[string]any{
		"expectedRevision": 1,
		"text":             "FICTIONAL-DIARY-BODY-V2",
	}, http.StatusOK, nil)

	rows, err := db.QueryContext(ctx, `
		SELECT type, dedupe_key, payload::text, status
		FROM familyup.jobs
		WHERE family_id = $1
		ORDER BY created_at, dedupe_key
	`, f.familyID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	type jobRow struct {
		kind, key, payload, status string
	}
	var got []jobRow
	for rows.Next() {
		var r jobRow
		if err := rows.Scan(&r.kind, &r.key, &r.payload, &r.status); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(r.payload, secretText) || strings.Contains(r.payload, "FICTIONAL-DIARY-BODY") {
			t.Fatalf("job payload must not contain raw source text: %s", r.payload)
		}
		got = append(got, r)
	}
	if len(got) != 4 {
		t.Fatalf("got %d jobs, want 4: %+v", len(got), got)
	}
	wantKeys := map[string]string{
		advisor.ID + ":1": "extract_message",
		advisor.ID + ":2": "extract_message",
		diary.ID + ":1":   "extract_diary",
		diary.ID + ":2":   "extract_diary",
	}
	for _, r := range got {
		if wantKeys[r.key] != r.kind || r.status != "pending" {
			t.Fatalf("unexpected job row: %+v", r)
		}
	}

	// Verify rollback atomicity: rolled-back transaction leaves no job.
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := (family.Queue{}).Enqueue(ctx, tx, f.familyID, "extract_message", "rolled-back-key", json.RawMessage(`{"sourceId":"none","revision":1}`)); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM familyup.jobs WHERE family_id = $1 AND dedupe_key = 'rolled-back-key'`, f.familyID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("rolled-back job persisted: count=%d", count)
	}
}

func TestQueueLeaseReclaimAndConcurrency(t *testing.T) {
	db := openTestDB(t)
	f := newQueueFixture(t, db)
	ctx := t.Context()

	job, err := (family.Queue{}).Enqueue(ctx, db, f.familyID, "extract_message", "lease-test-1", json.RawMessage(`{"sourceId":"s1","revision":1}`))
	if err != nil {
		t.Fatal(err)
	}

	queue := family.Queue{DB: db, LeaseDuration: 150 * time.Millisecond}

	// Concurrent claim: only one worker may claim the single job.
	start := make(chan struct{})
	claims := make(chan family.Claim, 4)
	errs := make(chan error, 4)
	for range 4 {
		go func() {
			<-start
			c, err := queue.Claim(ctx, "worker-concurrent")
			errs <- err
			claims <- c
		}()
	}
	close(start)

	var firstClaim family.Claim
	claimedCount := 0
	for range 4 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
		if c := <-claims; c.ID != "" {
			claimedCount++
			firstClaim = c
		}
	}
	if claimedCount != 1 || firstClaim.ID != job.ID || firstClaim.Attempts != 1 || firstClaim.LeaseToken == "" {
		t.Fatalf("unexpected concurrent claim result: count=%d claim=%+v", claimedCount, firstClaim)
	}

	// While lease is active, another worker cannot claim it.
	none, err := queue.Claim(ctx, "worker-2")
	if err != nil || none.ID != "" {
		t.Fatalf("expected no claim while lease active, got %+v err=%v", none, err)
	}

	// Simulate worker-1 process interruption (no Complete/Fail) until lease expires.
	time.Sleep(200 * time.Millisecond)

	reclaimed, err := queue.Claim(ctx, "worker-2")
	if err != nil {
		t.Fatal(err)
	}
	if reclaimed.ID != job.ID || reclaimed.Attempts != 2 || reclaimed.LeaseToken == "" || reclaimed.LeaseToken == firstClaim.LeaseToken {
		t.Fatalf("unexpected reclaimed job: %+v (previous=%+v)", reclaimed, firstClaim)
	}

	// Stale worker-1 cannot complete or fail the job with its expired lease token.
	if ok, err := queue.Complete(ctx, firstClaim); err != nil || ok {
		t.Fatalf("stale Complete should return false, got ok=%v err=%v", ok, err)
	}
	if ok, err := queue.Fail(ctx, firstClaim, "stale_worker"); err != nil || ok {
		t.Fatalf("stale Fail should return false, got ok=%v err=%v", ok, err)
	}

	// Wrong household scope cannot complete the job.
	wrongFamily := reclaimed
	wrongFamily.FamilyID = "00000000-0000-0000-0000-000000000000"
	if ok, err := queue.Complete(ctx, wrongFamily); err != nil || ok {
		t.Fatalf("wrong family Complete should return false, got ok=%v err=%v", ok, err)
	}

	// Active worker-2 completes the job.
	if ok, err := queue.Complete(ctx, reclaimed); err != nil || !ok {
		t.Fatalf("active Complete failed: ok=%v err=%v", ok, err)
	}
	var status string
	var leaseToken sql.NullString
	if err := db.QueryRowContext(ctx, `SELECT status, lease_token::text FROM familyup.jobs WHERE id = $1`, job.ID).Scan(&status, &leaseToken); err != nil {
		t.Fatal(err)
	}
	if status != "completed" || leaseToken.Valid {
		t.Fatalf("unexpected completed state: status=%s lease_token=%v", status, leaseToken)
	}
}

func TestQueueRetryBackoffTerminalFailureAndSourceIntegrity(t *testing.T) {
	db := openTestDB(t)
	f := newQueueFixture(t, db)
	ctx := t.Context()

	var created struct {
		ID   string `json:"id"`
		Text string `json:"text"`
	}
	f.call(t, http.MethodPost, "/sources", f.token, map[string]string{"Idempotency-Key": "retry-src-1"}, map[string]any{
		"entry": "diary",
		"text":  "fictional source that must survive job failures",
	}, http.StatusCreated, &created)

	var jobID string
	if err := db.QueryRowContext(ctx, `
		UPDATE familyup.jobs SET max_attempts = 3
		WHERE family_id = $1 AND dedupe_key = $2
		RETURNING id
	`, f.familyID, created.ID+":1").Scan(&jobID); err != nil {
		t.Fatal(err)
	}

	queue := family.Queue{
		DB:            db,
		LeaseDuration: 500 * time.Millisecond,
		BaseBackoff:   50 * time.Millisecond,
	}

	// Attempt 1 -> Fail -> pending with backoff ~100ms.
	c1, err := queue.Claim(ctx, "worker-retry")
	if err != nil || c1.ID != jobID || c1.Attempts != 1 {
		t.Fatalf("attempt 1 claim failed: %+v err=%v", c1, err)
	}
	if ok, err := queue.Fail(ctx, c1, "Rate Limit! 429"); err != nil || !ok {
		t.Fatalf("attempt 1 fail error: ok=%v err=%v", ok, err)
	}
	var status, errCode string
	var runAfter1 time.Time
	if err := db.QueryRowContext(ctx, `SELECT status, last_error_code, run_after FROM familyup.jobs WHERE id = $1`, jobID).Scan(&status, &errCode, &runAfter1); err != nil {
		t.Fatal(err)
	}
	if status != "pending" || errCode != "ratelimit429" {
		t.Fatalf("unexpected state after attempt 1 fail: status=%s code=%s", status, errCode)
	}

	// Not claimable before run_after.
	early, err := queue.Claim(ctx, "worker-retry")
	if err != nil || early.ID != "" {
		t.Fatalf("job claimed before backoff elapsed: %+v err=%v", early, err)
	}

	time.Sleep(130 * time.Millisecond)

	// Attempt 2 -> Fail -> pending with longer backoff (~200ms).
	c2, err := queue.Claim(ctx, "worker-retry")
	if err != nil || c2.ID != jobID || c2.Attempts != 2 {
		t.Fatalf("attempt 2 claim failed: %+v err=%v", c2, err)
	}
	if ok, err := queue.Fail(ctx, c2, "timeout"); err != nil || !ok {
		t.Fatalf("attempt 2 fail error: ok=%v err=%v", ok, err)
	}

	time.Sleep(240 * time.Millisecond)

	// Attempt 3 -> Fail -> terminal failed.
	c3, err := queue.Claim(ctx, "worker-retry")
	if err != nil || c3.ID != jobID || c3.Attempts != 3 {
		t.Fatalf("attempt 3 claim failed: %+v err=%v", c3, err)
	}
	if ok, err := queue.Fail(ctx, c3, "upstream_500"); err != nil || !ok {
		t.Fatalf("attempt 3 fail error: ok=%v err=%v", ok, err)
	}
	if err := db.QueryRowContext(ctx, `SELECT status, last_error_code FROM familyup.jobs WHERE id = $1`, jobID).Scan(&status, &errCode); err != nil {
		t.Fatal(err)
	}
	if status != "failed" || errCode != "upstream_500" {
		t.Fatalf("expected terminal failed state, got status=%s code=%s", status, errCode)
	}

	// Failed job is not claimable again.
	afterFail, err := queue.Claim(ctx, "worker-retry")
	if err != nil || afterFail.ID != "" {
		t.Fatalf("failed job should not be claimable: %+v err=%v", afterFail, err)
	}

	// Original source must remain intact after job failure.
	var fetched struct {
		ID   string `json:"id"`
		Text string `json:"text"`
	}
	f.call(t, http.MethodGet, "/sources/"+created.ID, f.token, nil, nil, http.StatusOK, &fetched)
	if fetched.Text != "fictional source that must survive job failures" {
		t.Fatalf("original source altered or lost: %+v", fetched)
	}

	// Verify >60s backoff (e.g., attempts=6 -> 64s = "1m4s" in Go) is formatted safely for PostgreSQL.
	bigJob, err := queue.Enqueue(ctx, db, f.familyID, "extract_message", "large-backoff-key", json.RawMessage(`{"sourceId":"s2","revision":1}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE familyup.jobs SET attempts = 5, max_attempts = 10 WHERE id = $1`, bigJob.ID); err != nil {
		t.Fatal(err)
	}
	defaultQueue := family.Queue{DB: db, LeaseDuration: 30 * time.Second}
	bigClaim, err := defaultQueue.Claim(ctx, "worker-big-backoff")
	if err != nil || bigClaim.ID != bigJob.ID || bigClaim.Attempts != 6 {
		t.Fatalf("big backoff claim failed: %+v err=%v", bigClaim, err)
	}
	if ok, err := defaultQueue.Fail(ctx, bigClaim, "long_backoff"); err != nil || !ok {
		t.Fatalf("Fail with >=64s backoff failed: ok=%v err=%v", ok, err)
	}
}

func TestQueueExhaustedLeaseCrashAndDisabledFamily(t *testing.T) {
	db := openTestDB(t)
	f := newQueueFixture(t, db)
	ctx := t.Context()

	jobA, err := (family.Queue{}).Enqueue(ctx, db, f.familyID, "extract_message", "exhaust-a", json.RawMessage(`{"sourceId":"a","revision":1}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE familyup.jobs SET max_attempts = 1 WHERE id = $1`, jobA.ID); err != nil {
		t.Fatal(err)
	}
	jobB, err := (family.Queue{}).Enqueue(ctx, db, f.familyID, "extract_message", "exhaust-b", json.RawMessage(`{"sourceId":"b","revision":1}`))
	if err != nil {
		t.Fatal(err)
	}

	queue := family.Queue{DB: db, LeaseDuration: 100 * time.Millisecond}
	cA, err := queue.Claim(ctx, "worker-crash")
	if err != nil || cA.ID != jobA.ID {
		t.Fatalf("expected jobA, got %+v err=%v", cA, err)
	}
	// Simulate crash on final attempt; wait for lease to expire.
	time.Sleep(150 * time.Millisecond)

	// Next Claim must mark expired jobA failed AND still claim jobB.
	cB, err := queue.Claim(ctx, "worker-next")
	if err != nil || cB.ID != jobB.ID {
		t.Fatalf("expected jobB, got %+v err=%v", cB, err)
	}
	var statusA, codeA string
	if err := db.QueryRowContext(ctx, `SELECT status, last_error_code FROM familyup.jobs WHERE id = $1`, jobA.ID).Scan(&statusA, &codeA); err != nil {
		t.Fatal(err)
	}
	if statusA != "failed" || codeA != "attempts_exhausted" {
		t.Fatalf("expected jobA failed/attempts_exhausted, got %s/%s", statusA, codeA)
	}
	if ok, err := queue.Complete(ctx, cB); err != nil || !ok {
		t.Fatalf("complete jobB failed: ok=%v err=%v", ok, err)
	}

	// Disabled family: cannot enqueue, and pending jobs are not claimed.
	jobC, err := queue.Enqueue(ctx, db, f.familyID, "extract_message", "disabled-family-job", json.RawMessage(`{"sourceId":"c","revision":1}`))
	if err != nil || jobC.ID == "" {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE familyup.families SET status = 'disabled' WHERE id = $1`, f.familyID); err != nil {
		t.Fatal(err)
	}
	if _, err := queue.Enqueue(ctx, db, f.familyID, "extract_message", "disabled-new", json.RawMessage(`{"sourceId":"d","revision":1}`)); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected ErrNoRows for disabled family enqueue, got %v", err)
	}
	claimedDisabled, err := queue.Claim(ctx, "worker-check-disabled")
	if err != nil || claimedDisabled.ID != "" {
		t.Fatalf("disabled family job should not be claimed: %+v err=%v", claimedDisabled, err)
	}
}
