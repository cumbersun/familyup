package integration

import (
	"net/http"
	"testing"
)

func TestRemindersCommercePreferencesAndIsolation(t *testing.T) {
	db := openTestDB(t)
	owner := newQueueFixture(t, db)
	other := newQueueFixture(t, db)

	// 1. Reminders default OFF (AT-11)
	var rem struct {
		PlanFollowupEnabled bool   `json:"planFollowupEnabled"`
		WeeklyReviewEnabled bool   `json:"weeklyReviewEnabled"`
		RemindTime          string `json:"remindTime"`
		Timezone            string `json:"timezone"`
	}
	owner.call(t, http.MethodGet, "/reminders/settings", owner.token, nil, nil, http.StatusOK, &rem)
	if rem.PlanFollowupEnabled || rem.WeeklyReviewEnabled {
		t.Fatalf("expected reminders default OFF, got %+v", rem)
	}
	owner.call(t, http.MethodPut, "/reminders/settings", owner.token, nil, map[string]any{
		"planFollowupEnabled": true,
		"weeklyReviewEnabled": false,
		"remindTime":          "20:30",
		"timezone":            "Asia/Shanghai",
		"quietRange":          "21:30-08:00",
	}, http.StatusOK, &rem)
	if !rem.PlanFollowupEnabled || rem.RemindTime != "20:30" {
		t.Fatalf("unexpected updated reminders: %+v", rem)
	}

	// 2. Inbox: seed one unread + one invalidated message -> invalidated returns 410, cross-household returns 404
	var unreadID, invID string
	if err := db.QueryRowContext(t.Context(), `
		INSERT INTO familyup.inbox_messages (family_id, category, summary, status)
		VALUES ($1, '实践计划', '非敏感提醒摘要', 'unread') RETURNING id
	`, owner.familyID).Scan(&unreadID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(t.Context(), `
		INSERT INTO familyup.inbox_messages (family_id, category, summary, status)
		VALUES ($1, '家庭协作', '已失效目标提醒', 'invalidated') RETURNING id
	`, owner.familyID).Scan(&invID); err != nil {
		t.Fatal(err)
	}
	other.call(t, http.MethodPost, "/inbox/messages/"+unreadID+"/read", other.token, nil, nil, http.StatusNotFound, nil)
	owner.call(t, http.MethodPost, "/inbox/messages/"+unreadID+"/read", owner.token, nil, nil, http.StatusOK, nil)
	owner.call(t, http.MethodPost, "/inbox/messages/"+invID+"/read", owner.token, nil, nil, http.StatusGone, nil)

	// 3. Commerce: failed payment NEVER unlocks; confirmed receipt is idempotent; cancel auto-renew keeps active (AT-12 / AT-27)
	owner.call(t, http.MethodPost, "/commerce/orders", owner.token,
		map[string]string{"Idempotency-Key": "ord-fail-1"},
		map[string]string{"planCode": "family_plus_monthly", "simulateOutcome": "failed"}, http.StatusCreated, nil)

	var subResp struct {
		Subscription struct {
			Status                string `json:"status"`
			AutoRenew             bool   `json:"autoRenew"`
			BasicRightsAlwaysFree bool   `json:"basicRightsAlwaysFree"`
		} `json:"subscription"`
		Orders []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"orders"`
	}
	owner.call(t, http.MethodGet, "/commerce/subscription", owner.token, nil, nil, http.StatusOK, &subResp)
	if subResp.Subscription.Status != "free" || !subResp.Subscription.BasicRightsAlwaysFree {
		t.Fatalf("failed payment unlocked subscription: %+v", subResp.Subscription)
	}

	var ord1, ordReplay struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	owner.call(t, http.MethodPost, "/commerce/orders", owner.token,
		map[string]string{"Idempotency-Key": "ord-ok-1"},
		map[string]string{"planCode": "family_plus_monthly", "simulateOutcome": "confirmed"}, http.StatusCreated, &ord1)
	owner.call(t, http.MethodPost, "/commerce/orders", owner.token,
		map[string]string{"Idempotency-Key": "ord-ok-1"},
		map[string]string{"planCode": "family_plus_monthly", "simulateOutcome": "confirmed"}, http.StatusOK, &ordReplay)
	if ordReplay.ID != ord1.ID {
		t.Fatalf("duplicate receipt created second order: %s vs %s", ordReplay.ID, ord1.ID)
	}

	// Cancel auto-renew keeps status=active until expiry
	var cancelledSub struct {
		Status    string `json:"status"`
		AutoRenew bool   `json:"autoRenew"`
	}
	owner.call(t, http.MethodPost, "/commerce/subscription/cancel-renew", owner.token, nil, nil, http.StatusOK, &cancelledSub)
	if cancelledSub.Status != "active" || cancelledSub.AutoRenew {
		t.Fatalf("cancel auto-renew broke active period: %+v", cancelledSub)
	}

	// Other household remains free & sees 0 orders
	var otherSub struct {
		Subscription struct{ Status string } `json:"subscription"`
		Orders       []any                   `json:"orders"`
	}
	other.call(t, http.MethodGet, "/commerce/subscription", other.token, nil, nil, http.StatusOK, &otherSub)
	if otherSub.Subscription.Status != "free" || len(otherSub.Orders) != 0 {
		t.Fatalf("commerce state leaked across households: %+v", otherSub)
	}

	// 4. Preferences save & read
	var prefs struct {
		FontScale    string `json:"fontScale"`
		ReduceMotion bool   `json:"reduceMotion"`
	}
	owner.call(t, http.MethodPut, "/preferences", owner.token, nil, map[string]any{
		"language":     "zh-CN",
		"fontScale":    "large",
		"reduceMotion": true,
	}, http.StatusOK, &prefs)
	if prefs.FontScale != "large" || !prefs.ReduceMotion {
		t.Fatalf("unexpected preferences: %+v", prefs)
	}
}
