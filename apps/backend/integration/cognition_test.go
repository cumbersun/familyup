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
