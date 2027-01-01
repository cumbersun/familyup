package integration

import (
	"net/http"
	"testing"
)

func TestPracticePlansVersionsFeedbackAndIsolation(t *testing.T) {
	db := openTestDB(t)
	owner := newQueueFixture(t, db)
	other := newQueueFixture(t, db)

	// Missing stopCondition cannot directly confirm start (AT-03 / AT-20)
	owner.call(t, http.MethodPost, "/growth/plans", owner.token, nil, map[string]any{
		"title":        "出门前放慢节奏",
		"subject":      "parent",
		"confirmStart": true,
		"goal":         "减少催促",
		"scenario":     "早晨出门",
		"strategy":     "蹲下来等待",
		"observePoint": "孩子是否主动拿鞋",
	}, http.StatusBadRequest, nil)

	// Save incomplete draft succeeds
	var plan struct {
		ID             string `json:"id"`
		Status         string `json:"status"`
		CurrentVersion int    `json:"currentVersion"`
		HasAdverse     bool   `json:"hasAdverse"`
		Versions       []struct {
			Version int    `json:"version"`
			Goal    string `json:"goal"`
		} `json:"versions"`
		Feedbacks []struct {
			ID          string `json:"id"`
			PlanVersion *int   `json:"planVersion"`
			DuringPause bool   `json:"duringPause"`
		} `json:"feedbacks"`
	}
	owner.call(t, http.MethodPost, "/growth/plans", owner.token, nil, map[string]any{
		"title":        "出门前放慢节奏",
		"subject":      "parent",
		"confirmStart": false,
		"goal":         "减少催促",
	}, http.StatusCreated, &plan)
	if plan.Status != "draft" || plan.CurrentVersion != 1 {
		t.Fatalf("expected draft v1, got %+v", plan)
	}

	// Cross-household read rejected
	other.call(t, http.MethodGet, "/growth/plans/"+plan.ID, other.token, nil, nil, http.StatusNotFound, nil)

	// Draft cannot record feedback before parent confirms start
	owner.call(t, http.MethodPost, "/growth/plans/"+plan.ID+"/feedbacks", owner.token,
		map[string]string{"Idempotency-Key": "fb-draft-1"},
		map[string]any{"isExecuted": true, "actionOrReason": "提前尝试"}, http.StatusConflict, nil)

	// Complete mandatory fields and confirm start
	owner.call(t, http.MethodPatch, "/growth/plans/"+plan.ID, owner.token, nil, map[string]any{
		"title":         "出门前放慢节奏",
		"subject":       "parent",
		"confirmStart":  true,
		"goal":          "减少连续口头催促",
		"scenario":      "早晨出门穿鞋",
		"strategy":      "蹲下来等两分钟",
		"observePoint":  "是否愿意自己拿鞋",
		"stopCondition": "若明显哭闹立即停止并温和协助",
	}, http.StatusOK, &plan)
	if plan.Status != "active" || plan.CurrentVersion != 1 {
		t.Fatalf("expected active v1, got %+v", plan)
	}

	// Create a diary source and link it as feedback for v1
	var src struct{ ID string }
	owner.call(t, http.MethodPost, "/sources", owner.token,
		map[string]string{"Idempotency-Key": "plan-src-1"},
		map[string]string{"entry": "diary", "text": "今天蹲下来等了一会儿，孩子自己拿起了鞋。"}, http.StatusCreated, &src)

	v1 := 1
	owner.call(t, http.MethodPost, "/growth/plans/"+plan.ID+"/feedbacks", owner.token,
		map[string]string{"Idempotency-Key": "fb-v1-1"},
		map[string]any{
			"planVersion":    v1,
			"sourceId":       src.ID,
			"sourceKind":     "diary",
			"isExecuted":     true,
			"actionOrReason": "蹲下来等待没有催促",
			"childReaction":  "自己拿起了鞋",
		}, http.StatusCreated, nil)

	// Duplicate link of same source to same plan version rejected (AT-21)
	owner.call(t, http.MethodPost, "/growth/plans/"+plan.ID+"/feedbacks", owner.token,
		map[string]string{"Idempotency-Key": "fb-v1-dup"},
		map[string]any{
			"planVersion":    v1,
			"sourceId":       src.ID,
			"sourceKind":     "diary",
			"isExecuted":     true,
			"actionOrReason": "重复关联同一日记",
		}, http.StatusConflict, nil)

	// Modifying active plan creates v2 while preserving v1 feedback (INV-11 / AT-04)
	owner.call(t, http.MethodPatch, "/growth/plans/"+plan.ID, owner.token, nil, map[string]any{
		"title":         "出门前放慢节奏",
		"subject":       "parent",
		"goal":          "提前五分钟预告并提供左右脚小选择",
		"scenario":      "早晨出门穿鞋",
		"strategy":      "温和预告+有限选择",
		"observePoint":  "是否减少抗拒",
		"stopCondition": "若明显哭闹立即停止",
		"reason":        "根据上周反馈微调步子",
	}, http.StatusOK, &plan)
	if plan.CurrentVersion != 2 || len(plan.Versions) != 2 || len(plan.Feedbacks) != 1 || *plan.Feedbacks[0].PlanVersion != 1 {
		t.Fatalf("expected v2 with v1 feedback preserved, got %+v", plan)
	}

	// Pause plan, record adverse feedback during pause, verify duringPause & hasAdverse
	owner.call(t, http.MethodPost, "/growth/plans/"+plan.ID+"/status", owner.token, nil,
		map[string]string{"status": "paused"}, http.StatusOK, &plan)
	if plan.Status != "paused" {
		t.Fatalf("expected paused, got %s", plan.Status)
	}
	v2 := 2
	owner.call(t, http.MethodPost, "/growth/plans/"+plan.ID+"/feedbacks", owner.token,
		map[string]string{"Idempotency-Key": "fb-v2-adverse"},
		map[string]any{
			"planVersion":    v2,
			"isExecuted":     true,
			"actionOrReason": "时间紧尝试选择",
			"adverseEffect":  "孩子显得焦躁大哭",
		}, http.StatusCreated, nil)

	owner.call(t, http.MethodGet, "/growth/plans/"+plan.ID, owner.token, nil, nil, http.StatusOK, &plan)
	if !plan.HasAdverse || len(plan.Feedbacks) != 2 || !plan.Feedbacks[0].DuringPause {
		t.Fatalf("expected adverse + duringPause, got %+v", plan)
	}

	// Review aggregates practices & adverse items without cross-household leak
	var review, otherReview struct {
		Disclaimer   string `json:"disclaimer"`
		Practices    []any  `json:"practices"`
		AdverseItems []any  `json:"adverseItems"`
	}
	owner.call(t, http.MethodGet, "/growth/review", owner.token, nil, nil, http.StatusOK, &review)
	if review.Disclaimer == "" || len(review.Practices) != 2 || len(review.AdverseItems) != 1 {
		t.Fatalf("unexpected review: %+v", review)
	}
	other.call(t, http.MethodGet, "/growth/review", other.token, nil, nil, http.StatusOK, &otherReview)
	if len(otherReview.Practices) != 0 || len(otherReview.AdverseItems) != 0 {
		t.Fatalf("review crossed household boundary: %+v", otherReview)
	}

	// Terminate plan (terminal state cannot restart)
	owner.call(t, http.MethodPost, "/growth/plans/"+plan.ID+"/status", owner.token, nil,
		map[string]string{"status": "terminated"}, http.StatusOK, &plan)
	owner.call(t, http.MethodPost, "/growth/plans/"+plan.ID+"/status", owner.token, nil,
		map[string]string{"status": "active"}, http.StatusConflict, nil)
}
