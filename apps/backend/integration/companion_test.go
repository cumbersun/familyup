package integration

import (
	"net/http"
	"testing"
)

func TestChildCompanionConsentStateMachineAndIsolation(t *testing.T) {
	db := openTestDB(t)
	owner := newQueueFixture(t, db)
	other := newQueueFixture(t, db)

	// Default consent has interactionGranted=false -> starting session must be forbidden (403)
	owner.call(t, http.MethodPost, "/companion/sessions", owner.token, nil,
		map[string]string{"activity": "free_chat"}, http.StatusForbidden, nil)

	// Enable interaction + caregiver + longTermCognition ONLY (parentSummaryGranted=false) (AT-06 / AT-17)
	owner.call(t, http.MethodPut, "/companion/consent", owner.token, nil, map[string]any{
		"interactionGranted":       true,
		"parentSummaryGranted":     false,
		"longTermCognitionGranted": true,
		"caregiverPresent":         true,
		"durationMinutes":          10,
	}, http.StatusOK, nil)

	var sess struct {
		ID             string `json:"id"`
		Activity       string `json:"activity"`
		State          string `json:"state"`
		ElapsedSeconds int    `json:"elapsedSeconds"`
	}
	owner.call(t, http.MethodPost, "/companion/sessions", owner.token, nil,
		map[string]string{"activity": "free_chat"}, http.StatusCreated, &sess)
	if sess.State != "awaiting_child_consent" {
		t.Fatalf("expected awaiting_child_consent, got %s", sess.State)
	}

	// Cross-household transition rejected with 404
	other.call(t, http.MethodPost, "/companion/sessions/"+sess.ID+"/transition", other.token, nil,
		map[string]any{"action": "child_accept"}, http.StatusNotFound, nil)

	// Child accepts -> active
	owner.call(t, http.MethodPost, "/companion/sessions/"+sess.ID+"/transition", owner.token, nil,
		map[string]any{"action": "child_accept"}, http.StatusOK, &sess)
	if sess.State != "active" {
		t.Fatalf("expected active, got %s", sess.State)
	}

	// Switch activity does NOT reset elapsed time (AT-05)
	owner.call(t, http.MethodPost, "/companion/sessions/"+sess.ID+"/transition", owner.token, nil,
		map[string]any{"action": "switch_activity", "activity": "story", "elapsedSeconds": 120}, http.StatusOK, &sess)
	if sess.Activity != "story" || sess.ElapsedSeconds != 120 {
		t.Fatalf("unexpected activity switch: %+v", sess)
	}
	owner.call(t, http.MethodPost, "/companion/sessions/"+sess.ID+"/transition", owner.token, nil,
		map[string]any{"action": "switch_activity", "activity": "english", "elapsedSeconds": 30}, http.StatusOK, &sess)
	if sess.ElapsedSeconds != 120 {
		t.Fatalf("elapsedSeconds regressed on switch: %d", sess.ElapsedSeconds)
	}

	// End session -> because parentSummaryGranted=false, summaries must remain unauthorized and empty (AT-17)
	owner.call(t, http.MethodPost, "/companion/sessions/"+sess.ID+"/transition", owner.token, nil,
		map[string]any{"action": "end", "elapsedSeconds": 180}, http.StatusOK, &sess)
	if sess.State != "ended" {
		t.Fatalf("expected ended, got %s", sess.State)
	}
	var sumResp struct {
		Authorized bool `json:"authorized"`
		Summaries  []struct {
			ID string `json:"id"`
		} `json:"summaries"`
	}
	owner.call(t, http.MethodGet, "/companion/summaries", owner.token, nil, nil, http.StatusOK, &sumResp)
	if sumResp.Authorized || len(sumResp.Summaries) != 0 {
		t.Fatalf("longTermCognition alone leaked parent summary: %+v", sumResp)
	}

	// Start second session and trigger safety_abort -> terminal state cannot be resumed (AT-23)
	owner.call(t, http.MethodPost, "/companion/sessions", owner.token, nil,
		map[string]string{"activity": "game"}, http.StatusCreated, &sess)
	owner.call(t, http.MethodPost, "/companion/sessions/"+sess.ID+"/transition", owner.token, nil,
		map[string]any{"action": "child_accept"}, http.StatusOK, &sess)
	owner.call(t, http.MethodPost, "/companion/sessions/"+sess.ID+"/transition", owner.token, nil,
		map[string]any{"action": "safety_abort", "reason": "risk_detected"}, http.StatusOK, &sess)
	if sess.State != "safety_aborted" {
		t.Fatalf("expected safety_aborted, got %s", sess.State)
	}
	owner.call(t, http.MethodPost, "/companion/sessions/"+sess.ID+"/transition", owner.token, nil,
		map[string]any{"action": "resume"}, http.StatusConflict, nil)

	// Enable parentSummaryGranted, complete a 3rd session, verify summary visible, then revoke & verify hidden
	owner.call(t, http.MethodPut, "/companion/consent", owner.token, nil, map[string]any{
		"interactionGranted":       true,
		"parentSummaryGranted":     true,
		"longTermCognitionGranted": false,
		"caregiverPresent":         true,
		"durationMinutes":          10,
	}, http.StatusOK, nil)
	owner.call(t, http.MethodPost, "/companion/sessions", owner.token, nil,
		map[string]string{"activity": "encyclopedia"}, http.StatusCreated, &sess)
	owner.call(t, http.MethodPost, "/companion/sessions/"+sess.ID+"/transition", owner.token, nil,
		map[string]any{"action": "child_accept"}, http.StatusOK, &sess)
	owner.call(t, http.MethodPost, "/companion/sessions/"+sess.ID+"/transition", owner.token, nil,
		map[string]any{"action": "end", "elapsedSeconds": 240}, http.StatusOK, &sess)

	owner.call(t, http.MethodGet, "/companion/summaries", owner.token, nil, nil, http.StatusOK, &sumResp)
	if !sumResp.Authorized || len(sumResp.Summaries) != 1 {
		t.Fatalf("expected 1 visible summary, got %+v", sumResp)
	}
	// Other household cannot delete owner's summary
	other.call(t, http.MethodDelete, "/companion/summaries/"+sumResp.Summaries[0].ID, other.token, nil, nil, http.StatusNotFound, nil)

	// Revoking consent hides summaries immediately
	owner.call(t, http.MethodPut, "/companion/consent", owner.token, nil, map[string]any{
		"interactionGranted":       false,
		"parentSummaryGranted":     false,
		"longTermCognitionGranted": false,
		"caregiverPresent":         false,
		"durationMinutes":          10,
	}, http.StatusOK, nil)
	owner.call(t, http.MethodGet, "/companion/summaries", owner.token, nil, nil, http.StatusOK, &sumResp)
	if sumResp.Authorized || len(sumResp.Summaries) != 0 {
		t.Fatalf("revoked summary consent still returned summaries: %+v", sumResp)
	}
}
