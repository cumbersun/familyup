package integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/family"
)

func TestGrowthArchiveTimelineAndIsolation(t *testing.T) {
	db := openTestDB(t)
	owner := newQueueFixture(t, db)
	other := newQueueFixture(t, db)
	queue := family.Queue{DB: db, LeaseDuration: time.Minute}

	// Create two diary sources: one with known occurred date, one with unknown occurred date
	var srcKnown, srcUnknown struct{ ID string }
	owner.call(t, http.MethodPost, "/sources", owner.token,
		map[string]string{"Idempotency-Key": "growth-known-1"},
		map[string]string{
			"entry":        "diary",
			"title":        "第一次自己穿衣",
			"text":         "孩子在家第一次自己穿衣。",
			"occurredFrom": "2026-12-20",
			"occurredTo":   "2026-12-20",
		}, http.StatusCreated, &srcKnown)
	owner.call(t, http.MethodPost, "/sources", owner.token,
		map[string]string{"Idempotency-Key": "growth-unknown-1"},
		map[string]string{
			"entry": "diary",
			"title": "幼儿园主动帮忙",
			"text":  "孩子在幼儿园穿衣时请老师帮忙。",
		}, http.StatusCreated, &srcUnknown)

	for i := 0; i < 2; i++ {
		claim, err := queue.Claim(t.Context(), "growth-worker")
		if err != nil || claim.ID == "" {
			t.Fatalf("claim extraction %d: %v", i, err)
		}
		if err := family.ExtractEvents(t.Context(), db, claim); err != nil {
			t.Fatal(err)
		}
	}

	// Publish cognition so portraitBlocks matches /family/cognition (AT-02)
	if _, err := queue.Enqueue(t.Context(), db, owner.familyID, "organize_cognition", "growth-publish-1", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	orgClaim, err := queue.Claim(t.Context(), "growth-worker")
	if err != nil || orgClaim.Type != "organize_cognition" {
		t.Fatalf("claim organize: %v", err)
	}
	if err := family.OrganizeCognition(t.Context(), db, orgClaim); err != nil {
		t.Fatal(err)
	}

	// Overview should reflect both effective events, unknown count = 1, and 2 portrait blocks
	var overview, otherOverview struct {
		EventCount       int `json:"eventCount"`
		UnknownTimeCount int `json:"unknownTimeCount"`
		PortraitBlocks   []struct {
			ID string `json:"id"`
		} `json:"portraitBlocks"`
	}
	owner.call(t, http.MethodGet, "/growth/overview", owner.token, nil, nil, http.StatusOK, &overview)
	if overview.EventCount != 2 || overview.UnknownTimeCount != 1 || len(overview.PortraitBlocks) != 2 {
		t.Fatalf("unexpected overview: %+v", overview)
	}
	other.call(t, http.MethodGet, "/growth/overview", other.token, nil, nil, http.StatusOK, &otherOverview)
	if otherOverview.EventCount != 0 || len(otherOverview.PortraitBlocks) != 0 {
		t.Fatalf("overview crossed household boundary: %+v", otherOverview)
	}

	// Timeline separates known vs unknown occurred time
	var timeline, unknownOnly, otherTimeline struct {
		KnownEvents []struct {
			ID            string `json:"id"`
			TimePrecision string `json:"timePrecision"`
		} `json:"knownEvents"`
		UnknownEvents []struct {
			ID            string `json:"id"`
			TimePrecision string `json:"timePrecision"`
		} `json:"unknownEvents"`
	}
	owner.call(t, http.MethodGet, "/growth/timeline", owner.token, nil, nil, http.StatusOK, &timeline)
	if len(timeline.KnownEvents) != 1 || timeline.KnownEvents[0].TimePrecision != "exact" {
		t.Fatalf("expected 1 exact known event, got %+v", timeline.KnownEvents)
	}
	if len(timeline.UnknownEvents) != 1 || timeline.UnknownEvents[0].TimePrecision != "unknown" {
		t.Fatalf("expected 1 unknown event, got %+v", timeline.UnknownEvents)
	}
	owner.call(t, http.MethodGet, "/growth/timeline?timePrecision=unknown", owner.token, nil, nil, http.StatusOK, &unknownOnly)
	if len(unknownOnly.KnownEvents) != 0 || len(unknownOnly.UnknownEvents) != 1 {
		t.Fatalf("unexpected timePrecision=unknown filter result: %+v", unknownOnly)
	}
	other.call(t, http.MethodGet, "/growth/timeline", other.token, nil, nil, http.StatusOK, &otherTimeline)
	if len(otherTimeline.KnownEvents) != 0 || len(otherTimeline.UnknownEvents) != 0 {
		t.Fatalf("timeline crossed household boundary: %+v", otherTimeline)
	}

	eventID := timeline.KnownEvents[0].ID

	// Event detail accessible by owner, isolated from other household
	var detail struct {
		ID          string `json:"id"`
		Description string `json:"description"`
		Sources     []struct {
			ID string `json:"id"`
		} `json:"sources"`
	}
	owner.call(t, http.MethodGet, "/growth/events/"+eventID, owner.token, nil, nil, http.StatusOK, &detail)
	if detail.ID != eventID || len(detail.Sources) != 1 {
		t.Fatalf("unexpected event detail: %+v", detail)
	}
	other.call(t, http.MethodGet, "/growth/events/"+eventID, other.token, nil, nil, http.StatusNotFound, nil)

	// Append supplemental observation with idempotency key creates independent source without mutating original
	var obsResp, obsReplay struct {
		ID string `json:"id"`
	}
	owner.call(t, http.MethodPost, "/growth/events/"+eventID+"/observations", owner.token,
		map[string]string{"Idempotency-Key": "obs-idem-1"},
		map[string]string{"subject": "child", "text": "第二天早上也自己穿好了外套。"}, http.StatusCreated, &obsResp)
	if obsResp.ID == "" || obsResp.ID == srcKnown.ID {
		t.Fatalf("expected new independent sourceId, got %+v", obsResp)
	}
	owner.call(t, http.MethodPost, "/growth/events/"+eventID+"/observations", owner.token,
		map[string]string{"Idempotency-Key": "obs-idem-1"},
		map[string]string{"subject": "child", "text": "第二天早上也自己穿好了外套。"}, http.StatusOK, &obsReplay)
	if obsReplay.ID != obsResp.ID {
		t.Fatalf("idempotent replay returned different source ID: %s vs %s", obsReplay.ID, obsResp.ID)
	}

	// Verify original event description remained untouched
	var afterObs struct {
		Description string `json:"description"`
	}
	owner.call(t, http.MethodGet, "/growth/events/"+eventID, owner.token, nil, nil, http.StatusOK, &afterObs)
	if afterObs.Description != detail.Description {
		t.Fatalf("original event mutated: %q vs %q", afterObs.Description, detail.Description)
	}

	// Cross-household observation append is rejected with 404
	other.call(t, http.MethodPost, "/growth/events/"+eventID+"/observations", other.token,
		map[string]string{"Idempotency-Key": "obs-cross-1"},
		map[string]string{"subject": "child", "text": "越权补充"}, http.StatusNotFound, nil)

	// Withdrawing source immediately removes event from effective timeline (AT-02)
	owner.call(t, http.MethodDelete, "/sources/"+srcKnown.ID, owner.token, nil, nil, http.StatusNoContent, nil)
	owner.call(t, http.MethodGet, "/growth/events/"+eventID, owner.token, nil, nil, http.StatusNotFound, nil)
}
