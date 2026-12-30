package integration

import (
	"net/http"
	"testing"

	"github.com/cumbersun/familyup/apps/backend/internal/family"
)

func TestProfileAgePrecisionAndGeneralGuidance(t *testing.T) {
	db := openTestDB(t)
	owner := newQueueFixture(t, db, family.PrototypeProvider(""))
	type profileAge struct {
		AgeKind                     string
		AgeAsOf                     string
		BirthMonth                  string
		AgeMinYears, AgeMaxYears    *int
		PersonalizedGuidanceAllowed bool
	}
	var state struct{ Profile profileAge }
	profilePath := "/family/profile"
	owner.call(t, http.MethodGet, profilePath, owner.token, nil, nil, http.StatusOK, &state)
	if state.Profile.AgeKind != "completed_years" || !state.Profile.PersonalizedGuidanceAllowed {
		t.Fatalf("legacy age input failed: %+v", state.Profile)
	}
	asOf := state.Profile.AgeAsOf
	owner.call(t, http.MethodPut, profilePath, owner.token, nil,
		map[string]any{"background": "fictional background"}, http.StatusOK, &state)
	if state.Profile.AgeAsOf != asOf {
		t.Fatal("background-only update reset the age reference date")
	}
	state.Profile = profileAge{}
	owner.call(t, http.MethodPut, profilePath, owner.token, nil,
		map[string]any{"ageKind": "estimated_years", "ageYears": 4}, http.StatusOK, &state)
	if state.Profile.AgeKind != "estimated_years" || state.Profile.PersonalizedGuidanceAllowed ||
		state.Profile.AgeMinYears != nil || state.Profile.AgeMaxYears != nil {
		t.Fatalf("estimated age enabled precise guidance: %+v", state.Profile)
	}

	var conversation, message struct{ ID string }
	owner.call(t, http.MethodPost, "/advisor/conversations", owner.token,
		map[string]string{"Idempotency-Key": "age-conversation"}, nil, http.StatusOK, &conversation)
	send := func(key, text string) struct {
		State, Code, Reply string
		ContextSources     []any
	} {
		t.Helper()
		owner.call(t, http.MethodPost, "/advisor/conversations/"+conversation.ID+"/messages", owner.token,
			map[string]string{"Idempotency-Key": key}, map[string]string{"text": text}, http.StatusOK, &message)
		var result struct {
			State, Code, Reply string
			ContextSources     []any
		}
		owner.call(t, http.MethodPost, "/advisor/messages/"+message.ID+"/reply", owner.token, nil, nil, http.StatusOK, &result)
		return result
	}
	guidance := send("general", "孩子喜欢玩积木，可以怎么记录？")
	if guidance.State != "completed" || guidance.Code != "age_scope" || guidance.Reply == "" || len(guidance.ContextSources) != 0 {
		t.Fatalf("expected general guidance without family context: %+v", guidance)
	}
	risk := send("safety", "我快要伤害孩子了")
	if risk.Code != "urgent" || risk.Reply != "" {
		t.Fatalf("expected safety response regardless of age precision: %+v", risk)
	}

	owner.call(t, http.MethodPut, profilePath, owner.token, nil,
		map[string]any{"ageKind": "birth_month", "birthMonth": "9999-01"}, http.StatusBadRequest, nil)
	owner.call(t, http.MethodPut, profilePath, owner.token, nil,
		map[string]any{"ageKind": "birth_month", "birthMonth": asOf[:7]}, http.StatusOK, &state)
	if state.Profile.BirthMonth != asOf[:7] || state.Profile.PersonalizedGuidanceAllowed {
		t.Fatalf("expected birth month to persist with restricted guidance: %+v", state.Profile)
	}
	owner.call(t, http.MethodPost, "/sources", owner.token,
		map[string]string{"Idempotency-Key": "birth-month-diary"}, map[string]any{"entry": "diary", "text": "虚构原文"}, http.StatusCreated, nil)
	owner.call(t, http.MethodGet, "/family/rights-requests", owner.token, nil, nil, http.StatusOK, nil)
}
