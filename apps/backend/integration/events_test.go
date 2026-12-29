package integration

import (
	"database/sql"
	"net/http"
	"testing"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/family"
)

func TestEventExtractionFromBothEntries(t *testing.T) {
	db := openTestDB(t)
	owner := newQueueFixture(t, db, family.PrototypeProvider(""))
	other := newQueueFixture(t, db)
	var conversation struct{ ID string }
	owner.call(t, http.MethodPost, "/advisor/conversations", owner.token,
		map[string]string{"Idempotency-Key": "events-consultation"}, nil, http.StatusOK, &conversation)
	const childReport = "孩子第一次自己穿衣。"
	var message, diary struct{ ID string }
	owner.call(t, http.MethodPost, "/advisor/conversations/"+conversation.ID+"/messages", owner.token,
		map[string]string{"Idempotency-Key": "events-advisor"}, map[string]string{
			"text": "建议每天让孩子自己穿衣。 " + childReport + " 孩子可能第一次自己穿衣。",
		}, http.StatusOK, &message)
	owner.call(t, http.MethodPost, "/advisor/messages/"+message.ID+"/reply", owner.token, nil, nil, http.StatusOK, nil)
	owner.call(t, http.MethodPost, "/sources", owner.token,
		map[string]string{"Idempotency-Key": "events-diary"}, map[string]string{
			"entry": "diary", "text": "我试着减少催促。", "occurredFrom": "2030-01-03", "occurredTo": "2030-01-03",
		}, http.StatusCreated, &diary)

	queue := family.Queue{DB: db, LeaseDuration: time.Minute}
	for range 2 {
		claim, err := queue.Claim(t.Context(), "events-test-worker")
		if err != nil || claim.ID == "" {
			t.Fatalf("expected a job from a committed source: %v", err)
		}
		if err := family.ExtractEvents(t.Context(), db, claim); err != nil {
			t.Fatal(err)
		}
		var status string
		if err := db.QueryRowContext(t.Context(), "SELECT status FROM familyup.jobs WHERE id = $1", claim.ID).Scan(&status); err != nil || status != "completed" {
			t.Fatal("event extraction did not atomically complete the job")
		}
	}
	rows, err := db.QueryContext(t.Context(), `
		SELECT s.source_id, s.source_revision, s.start_byte, s.end_byte, r.body, e.description, e.kind, e.occurred_from::text, e.frequency
		FROM familyup.effective_growth_events e JOIN familyup.event_sources s ON s.family_id = e.family_id AND s.event_id = e.id
		JOIN familyup.source_revisions r ON r.family_id = s.family_id AND r.source_id = s.source_id AND r.revision = s.source_revision
		WHERE e.family_id = $1 ORDER BY e.input_seq
	`, owner.familyID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		count++
		var id, body, quote, kind string
		var revision, from, to int
		var date sql.NullString
		var frequency sql.NullInt64
		if err := rows.Scan(&id, &revision, &from, &to, &body, &quote, &kind, &date, &frequency); err != nil {
			t.Fatal(err)
		}
		if revision != 1 || from < 0 || to > len(body) || from >= to || body[from:to] != quote || frequency.Valid {
			t.Fatal("invalid source evidence or invented frequency")
		}
		switch id {
		case message.ID:
			if date.Valid || quote != childReport || kind != "observation" {
				t.Fatal("non-report text extracted or unknown date inferred")
			}
		case diary.ID:
			if date.String != "2030-01-03" || kind != "practice" {
				t.Fatal("diary practice or explicit date missing")
			}
		default:
			t.Fatal("unrelated source was processed")
		}
	}
	if err := rows.Err(); err != nil || count != 2 {
		t.Fatalf("expected exactly two parent-reported events, got %d: %v", count, err)
	}
	if err := db.QueryRowContext(t.Context(), `
		SELECT count(*) FROM familyup.effective_growth_events WHERE family_id = $1
	`, other.familyID).Scan(&count); err != nil || count != 0 {
		t.Fatal("another household received events")
	}

	owner.call(t, http.MethodPatch, "/sources/"+diary.ID, owner.token, nil,
		map[string]any{"text": "建议尝试减少催促。", "expectedRevision": 1}, http.StatusOK, nil)
	if err := db.QueryRowContext(t.Context(), `
		SELECT count(*) FROM familyup.effective_growth_events WHERE family_id = $1
	`, owner.familyID).Scan(&count); err != nil || count != 1 {
		t.Fatal("editing the original did not stop the old event immediately")
	}
}

func TestEventDuplicateEvidenceAndRetry(t *testing.T) {
	db := openTestDB(t)
	owner := newQueueFixture(t, db)
	other := newQueueFixture(t, db)
	queue := family.Queue{DB: db, LeaseDuration: time.Minute}
	create := func(f queueFixture, key, entry, date string) family.Claim {
		f.call(t, http.MethodPost, "/sources", f.token, map[string]string{"Idempotency-Key": key},
			map[string]string{"entry": entry, "text": "孩子第一次自己穿衣。", "occurredFrom": date, "occurredTo": date},
			http.StatusCreated, nil)
		claim, err := queue.Claim(t.Context(), "events-dedupe-worker")
		if err != nil || claim.ID == "" {
			t.Fatalf("claim extraction: %v", err)
		}
		if err := family.ExtractEvents(t.Context(), db, claim); err != nil {
			t.Fatal(err)
		}
		return claim
	}
	create(owner, "dedupe-a", "advisor", "2030-01-03")
	second := create(owner, "dedupe-b", "diary", "2030-01-03")
	create(owner, "dedupe-maybe", "diary", "")
	create(owner, "dedupe-different", "diary", "2030-02-02")
	create(other, "dedupe-isolated", "diary", "2030-01-03")

	// Replay a successfully completed job under a new lease.
	if _, err := db.ExecContext(t.Context(), `
		UPDATE familyup.jobs SET status = 'pending', attempts = 0 WHERE id = $1
	`, second.ID); err != nil {
		t.Fatal(err)
	}
	replay, err := queue.Claim(t.Context(), "events-dedupe-worker")
	if err != nil || replay.ID != second.ID {
		t.Fatalf("claim replay: %v", err)
	}
	if err := family.ExtractEvents(t.Context(), db, replay); err != nil {
		t.Fatal(err)
	}

	var events, links, tentative, secondary int
	err = db.QueryRowContext(t.Context(), `
		SELECT count(*), coalesce(sum(refs.total), 0),
			count(*) FILTER (WHERE e.possible_duplicate_of IS NOT NULL),
			count(*) FILTER (WHERE refs.total = 2 AND e.possible_duplicate_of IS NULL)
		FROM familyup.growth_events e
		JOIN LATERAL (
			SELECT count(*) AS total FROM familyup.event_sources
			WHERE family_id = e.family_id AND event_id = e.id
		) refs ON true
		WHERE e.family_id = $1
	`, owner.familyID).Scan(&events, &links, &tentative, &secondary)
	if err != nil || events != 3 || links != 4 || tentative != 1 || secondary != 1 {
		t.Fatalf("expected 3 events, 4 source links, 1 uncertain and 1 corroborated, got %d/%d/%d/%d: %v",
			events, links, tentative, secondary, err)
	}
	err = db.QueryRowContext(t.Context(), `
		SELECT count(*) FROM familyup.growth_events WHERE family_id = $1 AND possible_duplicate_of IS NULL
	`, other.familyID).Scan(&events)
	if err != nil || events != 1 {
		t.Fatal("duplicate matching crossed household boundary")
	}
}
