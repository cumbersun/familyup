package integration

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/family"
	"github.com/cumbersun/familyup/apps/backend/internal/llm"
)

func TestCognitionCorrectionsAreImmediateAndDurable(t *testing.T) {
	db := openTestDB(t)
	var onGenerate func()
	mock := llm.NewMock(llm.MockOptions{Reply: "模拟回复：可以先记录发生的情境和孩子的反应，下次再一起回顾。"})
	provider := llm.NewMock(llm.MockOptions{Handler: func(ctx context.Context, req llm.Request) (llm.Response, error) {
		onGenerate()
		return mock.Generate(ctx, req)
	}})
	owner := newQueueFixture(t, db, provider)
	other := newQueueFixture(t, db)
	queue := family.Queue{DB: db, LeaseDuration: time.Minute}
	job := func(kind string) family.Claim {
		t.Helper()
		claim, err := queue.Claim(t.Context(), "correction-test")
		if err != nil || claim.Type != kind {
			t.Fatalf("want %s job: %s %v", kind, claim.Type, err)
		}
		return claim
	}
	extract := func(kind string) {
		t.Helper()
		if err := family.ExtractEvents(t.Context(), db, job(kind)); err != nil {
			t.Fatal(err)
		}
	}
	organize := func() {
		t.Helper()
		if err := family.OrganizeCognition(t.Context(), db, job("organize_cognition")); err != nil {
			t.Fatal(err)
		}
	}
	const observation = "孩子第一次自己穿衣。"
	owner.call(t, http.MethodPost, "/sources", owner.token, map[string]string{"Idempotency-Key": "correction-diary"},
		map[string]string{"entry": "diary", "text": observation}, http.StatusCreated, nil)
	extract("extract_diary")
	if _, err := queue.Enqueue(t.Context(), db, owner.familyID, "organize_cognition", "correction-first", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	organize()
	const cognition = "/family/cognition"
	const corrections = cognition + "/corrections"
	type document struct {
		Version  int
		Markdown string
		Manifest []struct{ ID, Kind string }
	}
	var doc document
	owner.call(t, http.MethodGet, cognition, owner.token, nil, nil, http.StatusOK, &doc)
	if len(doc.Manifest) != 1 {
		t.Fatal("expected one initial observation")
	}
	block := doc.Manifest[0].ID
	const supplemental = "补充观察：孩子自己把玩具放回盒子。"
	observationPath := cognition + "/observations"
	observationKey := map[string]string{"Idempotency-Key": "supplement-observation"}
	input := map[string]string{"blockId": block, "text": supplemental}
	var added, repeated struct{ ID, Text string }
	other.call(t, http.MethodPost, observationPath, other.token, observationKey, input, http.StatusNotFound, nil)
	owner.call(t, http.MethodPost, observationPath, owner.token, observationKey, input, http.StatusCreated, &added)
	owner.call(t, http.MethodPost, observationPath, owner.token, observationKey, input, http.StatusOK, &repeated)
	if added.ID == "" || added != repeated || added.Text != supplemental {
		t.Fatal("supplement was not preserved as a new idempotent original")
	}
	extract("extract_diary")
	owner.call(t, http.MethodGet, cognition, owner.token, nil, nil, http.StatusOK, &doc)
	if !strings.Contains(doc.Markdown, observation) {
		t.Fatal("adding an observation disabled the original")
	}
	const interpretation = "我理解为他想自己试试，不代表在所有场合都愿意独立完成。"
	change := map[string]string{"blockId": block, "kind": "interpretation", "text": interpretation}
	key := map[string]string{"Idempotency-Key": "explain-observation"}
	other.call(t, http.MethodPost, corrections, other.token, key, change, http.StatusNotFound, nil)

	var conversation, message struct{ ID string }
	owner.call(t, http.MethodPost, "/advisor/conversations", owner.token, map[string]string{"Idempotency-Key": "correction-chat"},
		nil, http.StatusOK, &conversation)
	owner.call(t, http.MethodPost, "/advisor/conversations/"+conversation.ID+"/messages", owner.token,
		map[string]string{"Idempotency-Key": "correction-question"}, map[string]string{"text": "孩子今天想自己穿衣服"}, http.StatusOK, &message)
	var original, duplicate struct {
		ID    string
		Epoch int64 `json:"invalidationEpoch"`
	}
	onGenerate = func() {
		owner.call(t, http.MethodPost, corrections, owner.token, key, change, http.StatusOK, &original)
	}
	owner.call(t, http.MethodPost, "/advisor/messages/"+message.ID+"/reply", owner.token, nil, nil, http.StatusConflict, nil)
	owner.call(t, http.MethodPost, corrections, owner.token, key, change, http.StatusOK, &duplicate)
	if original.ID == "" || original != duplicate || original.Epoch < 1 {
		t.Fatal("correction retry changed the epoch or source")
	}
	owner.call(t, http.MethodGet, cognition, owner.token, nil, nil, http.StatusOK, &doc)
	if doc.Version != 1 || !strings.Contains(doc.Markdown, observation) || !strings.Contains(doc.Markdown, interpretation) {
		t.Fatal("interpretation correction did not immediately retain the observation and add the parent's explanation")
	}
	extract("extract_message")
	organize()
	owner.call(t, http.MethodGet, cognition, owner.token, nil, nil, http.StatusOK, &doc)
	if doc.Version != 2 || !strings.Contains(doc.Markdown, interpretation) {
		t.Fatal("regeneration erased the correction")
	}

	const fact = "更正：那次是家长帮忙穿好的。"
	owner.call(t, http.MethodPost, corrections, owner.token, map[string]string{"Idempotency-Key": "correct-observation"},
		map[string]string{"blockId": block, "kind": "fact", "text": fact}, http.StatusOK, nil)
	owner.call(t, http.MethodGet, cognition, owner.token, nil, nil, http.StatusOK, &doc)
	if strings.Contains(doc.Markdown, observation) || !strings.Contains(doc.Markdown, fact) {
		t.Fatal("fact correction did not immediately disable the old observation")
	}
	// Simulate an event split with overlapping anchored evidence under a new ID.
	if _, err := db.ExecContext(t.Context(), `
		WITH advance AS (
			UPDATE familyup.families SET input_seq = input_seq + 1 WHERE id = $1 RETURNING input_seq
		), split AS (
			INSERT INTO familyup.growth_events (family_id, subject, kind, domains, description, input_seq)
			SELECT e.family_id, e.subject, e.kind, e.domains, '失效观察拆分', advance.input_seq
			FROM familyup.growth_events e CROSS JOIN advance WHERE e.family_id = $1 AND e.id = $2
			RETURNING id
		)
		INSERT INTO familyup.event_sources (family_id, event_id, source_id, source_revision, start_byte, end_byte)
		SELECT s.family_id, split.id, s.source_id, s.source_revision, s.start_byte + 3, s.end_byte
		FROM familyup.event_sources s CROSS JOIN split WHERE s.family_id = $1 AND s.event_id = $2
	`, owner.familyID, block); err != nil {
		t.Fatal(err)
	}
	organize()
	owner.call(t, http.MethodGet, cognition, owner.token, nil, nil, http.StatusOK, &doc)
	if doc.Version != 3 || strings.Contains(doc.Markdown, observation) || strings.Contains(doc.Markdown, "失效观察拆分") ||
		!strings.Contains(doc.Markdown, fact) || !strings.Contains(doc.Markdown, interpretation) {
		t.Fatal("reorganization did not preserve the correction across an overlapping event split")
	}
	owner.call(t, http.MethodGet, "/sources/"+added.ID, owner.token, nil, nil, http.StatusOK, &repeated)
	if repeated.Text != supplemental || repeated.ID != added.ID {
		t.Fatal("correcting an older observation removed the independent supplement")
	}
}
