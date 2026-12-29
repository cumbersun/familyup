package integration

import (
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/family"
)

func TestCognitionDocumentPreservesContext(t *testing.T) {
	db := openTestDB(t)
	owner := newQueueFixture(t, db)
	other := newQueueFixture(t, db)
	queue := family.Queue{DB: db, LeaseDuration: time.Minute}
	const home = "孩子在家第一次自己穿衣。"
	const school = "孩子在幼儿园穿衣时请老师帮忙。"
	ids := make(map[string]string)
	for i, text := range []string{home, school, "孩子可能第一次自己穿衣。"} {
		var stored struct{ ID string }
		owner.call(t, http.MethodPost, "/sources", owner.token,
			map[string]string{"Idempotency-Key": "cognition-" + string(rune('a'+i))},
			map[string]string{"entry": "diary", "text": text}, http.StatusCreated, &stored)
		ids[text] = stored.ID
		claim, err := queue.Claim(t.Context(), "cognition-worker")
		if err != nil || claim.ID == "" {
			t.Fatalf("claim extraction: %v", err)
		}
		if err := family.ExtractEvents(t.Context(), db, claim); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := queue.Enqueue(t.Context(), db, owner.familyID, "organize_cognition", "test-publish", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	organize, err := queue.Claim(t.Context(), "cognition-worker")
	if err != nil || organize.Type != "organize_cognition" {
		t.Fatalf("claim organization: %v", err)
	}
	if err := family.OrganizeCognition(t.Context(), db, organize); err != nil {
		t.Fatal(err)
	}

	type document struct {
		Markdown string
		Manifest []struct {
			ID, Text, Kind string
			Sources        []struct {
				ID       string
				Revision int
			}
		}
	}
	const path = "/family/cognition"
	var original, repeated, isolated document
	owner.call(t, http.MethodGet, path, owner.token, nil, nil, http.StatusOK, &original)
	owner.call(t, http.MethodGet, path, owner.token, nil, nil, http.StatusOK, &repeated)
	if len(original.Manifest) != 2 || !reflect.DeepEqual(original, repeated) {
		t.Fatalf("expected two stable contextual observation blocks, got %d", len(original.Manifest))
	}
	for i, quote := range []string{home, school} {
		block := original.Manifest[i]
		if block.Text != quote || block.Kind != "observation" || len(block.Sources) != 1 ||
			block.Sources[0].ID != ids[quote] || block.Sources[0].Revision != 1 ||
			!strings.Contains(original.Markdown, "<!-- block:"+block.ID+" -->") ||
			!strings.Contains(original.Markdown, quote) {
			t.Fatalf("missing source provenance or context for block %d", i)
		}
	}
	other.call(t, http.MethodGet, path, other.token, nil, nil, http.StatusOK, &isolated)
	if len(isolated.Manifest) != 0 || strings.Contains(isolated.Markdown, home) {
		t.Fatal("cognition crossed household boundary")
	}

	owner.call(t, http.MethodPatch, "/sources/"+ids[school], owner.token, nil,
		map[string]any{"text": "日记编辑，原观察撤回。", "expectedRevision": 1}, http.StatusOK, nil)
	owner.call(t, http.MethodGet, path, owner.token, nil, nil, http.StatusOK, &repeated)
	if len(repeated.Manifest) != 1 || repeated.Manifest[0].ID != original.Manifest[0].ID ||
		strings.Contains(repeated.Markdown, school) {
		t.Fatal("editing evidence did not remove the invalidated observation")
	}
}

func TestCognitionDailyWatermarkAndFailedPublication(t *testing.T) {
	db := openTestDB(t)
	owner := newQueueFixture(t, db)
	queue := family.Queue{DB: db, LeaseDuration: time.Minute}
	const route = "/family/cognition"
	const firstReport = "孩子在家第一次自己穿衣。"
	const lateReport = "孩子在幼儿园穿衣时请老师帮忙。"
	type published struct {
		Version  int
		Markdown string
	}
	var current published
	owner.call(t, http.MethodGet, route, owner.token, nil, nil, http.StatusOK, &current)
	if current.Version != 0 {
		t.Fatal("document was visible before the first publication")
	}

	claim := func(kind string) family.Claim {
		t.Helper()
		job, err := queue.Claim(t.Context(), "cognition-daily-test")
		if err != nil || job.Type != kind {
			t.Fatalf("expected job %q, got %q: %v", kind, job.Type, err)
		}
		return job
	}
	record := func(key, text string) {
		t.Helper()
		owner.call(t, http.MethodPost, "/sources", owner.token, map[string]string{"Idempotency-Key": key},
			map[string]string{"entry": "diary", "text": text}, http.StatusCreated, nil)
	}
	schedule := func(now time.Time) {
		t.Helper()
		if err := family.ScheduleCognition(t.Context(), db, now); err != nil {
			t.Fatal(err)
		}
	}
	publish := func() {
		t.Helper()
		if err := family.OrganizeCognition(t.Context(), db, claim("organize_cognition")); err != nil {
			t.Fatal(err)
		}
	}
	mark := func() (int64, int64) {
		t.Helper()
		var processed, input int64
		if err := db.QueryRowContext(t.Context(), `
			SELECT processed_input_seq, input_seq FROM familyup.families WHERE id = $1
		`, owner.familyID).Scan(&processed, &input); err != nil {
			t.Fatal(err)
		}
		return processed, input
	}

	now := time.Date(2030, 1, 3, 10, 0, 0, 0, time.UTC)
	record("daily-first", firstReport)
	if err := family.ExtractEvents(t.Context(), db, claim("extract_diary")); err != nil {
		t.Fatal(err)
	}
	schedule(now)
	record("daily-late", lateReport)
	publish()
	markOne, oldInput := mark()
	if markOne != oldInput {
		t.Fatal("successful publication did not capture the input watermark")
	}

	if err := family.ExtractEvents(t.Context(), db, claim("extract_diary")); err != nil {
		t.Fatal(err)
	}
	if processed, input := mark(); processed != markOne || input <= markOne {
		t.Fatal("late extracted event did not remain above the watermark")
	}
	owner.call(t, http.MethodGet, route, owner.token, nil, nil, http.StatusOK, &current)
	if current.Version != 1 || !strings.Contains(current.Markdown, firstReport) || strings.Contains(current.Markdown, lateReport) {
		t.Fatal("the late event was visible before the next publication")
	}
	schedule(now.Add(time.Hour))
	if duplicate, err := queue.Claim(t.Context(), "cognition-daily-test"); err != nil || duplicate.ID != "" {
		t.Fatal("same household day scheduled twice")
	}

	schedule(now.AddDate(0, 0, 1))
	publish()
	previous, _ := mark()
	owner.call(t, http.MethodGet, route, owner.token, nil, nil, http.StatusOK, &current)
	if previous <= markOne || current.Version != 2 || !strings.Contains(current.Markdown, lateReport) {
		t.Fatal("next daily publication did not capture the late event")
	}
	oldDoc := current
	if _, err := db.ExecContext(t.Context(), `
		WITH advance AS (
			UPDATE familyup.families SET input_seq = input_seq + 1 WHERE id = $1 RETURNING input_seq
		)
		UPDATE familyup.growth_events SET description = '映射不可靠的新语义', input_seq = advance.input_seq
		FROM advance WHERE family_id = $1 AND description = $2
	`, owner.familyID, firstReport); err != nil {
		t.Fatal(err)
	}
	schedule(now.AddDate(0, 0, 2))
	job := claim("organize_cognition")
	if err := family.OrganizeCognition(t.Context(), db, job); err == nil {
		t.Fatal("a block ID was reused for a different semantic unit")
	}
	var status string
	if err := db.QueryRowContext(t.Context(), "SELECT status FROM familyup.jobs WHERE id = $1", job.ID).Scan(&status); err != nil || status != "running" {
		t.Fatal("failed publication incorrectly completed the job")
	}
	if processed, _ := mark(); processed != previous {
		t.Fatal("failed publication changed the watermark")
	}
	owner.call(t, http.MethodGet, route, owner.token, nil, nil, http.StatusOK, &current)
	if current != oldDoc {
		t.Fatal("failed publication replaced the old valid document")
	}
}
