package integration

import (
	"net/http"
	"testing"
)

func TestFamilyCollabMembersMultiChildAndIsolation(t *testing.T) {
	db := openTestDB(t)
	owner := newQueueFixture(t, db)
	other := newQueueFixture(t, db)

	// Invite caregiver -> starts pending
	var member struct {
		ID         string `json:"id"`
		Role       string `json:"role"`
		ShareScope string `json:"shareScope"`
		Status     string `json:"status"`
	}
	owner.call(t, http.MethodPost, "/family/members/invite", owner.token, nil, map[string]any{
		"nickname":     "小满爸爸",
		"shareScope":   "child_observations",
		"expiresHours": 48,
	}, http.StatusCreated, &member)
	if member.Status != "pending" || member.Role != "invited_caregiver" {
		t.Fatalf("unexpected member invite: %+v", member)
	}

	// Cross-household mutation rejected (404)
	other.call(t, http.MethodPatch, "/family/members/"+member.ID, other.token, nil,
		map[string]string{"status": "active"}, http.StatusNotFound, nil)

	// Accept -> update scope -> custody dispute freeze -> revoke (terminal)
	owner.call(t, http.MethodPatch, "/family/members/"+member.ID, owner.token, nil,
		map[string]string{"status": "active"}, http.StatusOK, &member)
	if member.Status != "active" {
		t.Fatalf("expected active, got %s", member.Status)
	}
	owner.call(t, http.MethodPatch, "/family/members/"+member.ID, owner.token, nil,
		map[string]string{"shareScope": "observations_and_plans"}, http.StatusOK, &member)
	if member.ShareScope != "observations_and_plans" {
		t.Fatalf("expected updated scope, got %s", member.ShareScope)
	}
	owner.call(t, http.MethodPatch, "/family/members/"+member.ID, owner.token, nil,
		map[string]string{"status": "frozen_custody_dispute"}, http.StatusOK, &member)
	if member.Status != "frozen_custody_dispute" {
		t.Fatalf("expected frozen_custody_dispute, got %s", member.Status)
	}
	owner.call(t, http.MethodPatch, "/family/members/"+member.ID, owner.token, nil,
		map[string]string{"status": "revoked"}, http.StatusOK, &member)
	if member.Status != "revoked" {
		t.Fatalf("expected revoked, got %s", member.Status)
	}
	// Revoked is terminal (cannot revive)
	owner.call(t, http.MethodPatch, "/family/members/"+member.ID, owner.token, nil,
		map[string]string{"status": "active"}, http.StatusConflict, nil)

	// Multi-child: list seeds default child from profile
	var childrenResp struct {
		Children []struct {
			ID       string `json:"id"`
			Nickname string `json:"nickname"`
			AgeYears int    `json:"ageYears"`
			IsActive bool   `json:"isActive"`
		} `json:"children"`
	}
	owner.call(t, http.MethodGet, "/family/children", owner.token, nil, nil, http.StatusOK, &childrenResp)
	if len(childrenResp.Children) != 1 || !childrenResp.Children[0].IsActive {
		t.Fatalf("expected 1 seeded active child, got %+v", childrenResp.Children)
	}

	// Adding child without guardianConsentConfirmed rejected (400)
	owner.call(t, http.MethodPost, "/family/children", owner.token, nil, map[string]any{
		"nickname":                 "二宝",
		"ageYears":                 2,
		"guardianConsentConfirmed": false,
	}, http.StatusBadRequest, nil)

	// Add second child and activate it
	var second struct {
		ID       string `json:"id"`
		IsActive bool   `json:"isActive"`
	}
	owner.call(t, http.MethodPost, "/family/children", owner.token, nil, map[string]any{
		"nickname":                 "二宝",
		"ageYears":                 2,
		"guardianConsentConfirmed": true,
		"activate":                 false,
	}, http.StatusCreated, &second)
	if second.IsActive {
		t.Fatalf("expected second child initially inactive")
	}

	// Cross-household activate rejected (404)
	other.call(t, http.MethodPost, "/family/children/"+second.ID+"/activate", other.token, nil, nil, http.StatusNotFound, nil)

	// Owner activates second child -> only second child is active
	owner.call(t, http.MethodPost, "/family/children/"+second.ID+"/activate", owner.token, nil, nil, http.StatusOK, &second)
	if !second.IsActive {
		t.Fatalf("expected second child active")
	}
	owner.call(t, http.MethodGet, "/family/children", owner.token, nil, nil, http.StatusOK, &childrenResp)
	activeCount := 0
	for _, c := range childrenResp.Children {
		if c.IsActive {
			activeCount++
		}
	}
	if len(childrenResp.Children) != 2 || activeCount != 1 {
		t.Fatalf("expected 2 children with exactly 1 active, got %+v", childrenResp.Children)
	}
}
