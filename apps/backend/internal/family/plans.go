package family

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

type planVersionDTO struct {
	Version       int        `json:"version"`
	Goal          string     `json:"goal"`
	Scenario      string     `json:"scenario"`
	Strategy      string     `json:"strategy"`
	ObservePoint  string     `json:"observePoint"`
	StopCondition string     `json:"stopCondition"`
	Reason        string     `json:"reason,omitempty"`
	StartedAt     time.Time  `json:"startedAt"`
	EndedAt       *time.Time `json:"endedAt,omitempty"`
}

type planFeedbackDTO struct {
	ID             string    `json:"id"`
	PlanVersion    *int      `json:"planVersion,omitempty"`
	SourceID       string    `json:"sourceId,omitempty"`
	SourceKind     string    `json:"sourceKind"`
	IsExecuted     bool      `json:"isExecuted"`
	ActionOrReason string    `json:"actionOrReason"`
	OccurredAtText string    `json:"occurredAtText,omitempty"`
	ChildReaction  string    `json:"childReaction,omitempty"`
	ParentFeeling  string    `json:"parentFeeling,omitempty"`
	AdverseEffect  string    `json:"adverseEffect,omitempty"`
	DuringPause    bool      `json:"duringPause"`
	CreatedAt      time.Time `json:"createdAt"`
}

type practicePlanDTO struct {
	ID             string            `json:"id"`
	Title          string            `json:"title"`
	Subject        string            `json:"subject"`
	Cycle          string            `json:"cycle,omitempty"`
	Status         string            `json:"status"`
	CurrentVersion int               `json:"currentVersion"`
	HasAdverse     bool              `json:"hasAdverse"`
	UpdatedAt      time.Time         `json:"updatedAt"`
	Versions       []planVersionDTO  `json:"versions,omitempty"`
	Feedbacks      []planFeedbackDTO `json:"feedbacks,omitempty"`
}

type planWriteInput struct {
	Title         string `json:"title"`
	Subject       string `json:"subject"`
	Cycle         string `json:"cycle"`
	ConfirmStart  bool   `json:"confirmStart"`
	Goal          string `json:"goal"`
	Scenario      string `json:"scenario"`
	Strategy      string `json:"strategy"`
	ObservePoint  string `json:"observePoint"`
	StopCondition string `json:"stopCondition"`
	Reason        string `json:"reason"`
}

func validPlanSubject(s string) bool {
	return s == "child" || s == "parent" || s == "family"
}

func validPlanStartFields(in planWriteInput) bool {
	return strings.TrimSpace(in.Title) != "" &&
		validPlanSubject(in.Subject) &&
		strings.TrimSpace(in.Goal) != "" &&
		strings.TrimSpace(in.Scenario) != "" &&
		strings.TrimSpace(in.Strategy) != "" &&
		strings.TrimSpace(in.ObservePoint) != "" &&
		strings.TrimSpace(in.StopCondition) != ""
}

func listPracticePlans(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	statusFilter := strings.TrimSpace(r.URL.Query().Get("status"))
	if statusFilter != "" && statusFilter != "all" && statusFilter != "draft" &&
		statusFilter != "active" && statusFilter != "paused" &&
		statusFilter != "completed" && statusFilter != "terminated" && statusFilter != "ended" {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	ctx := r.Context()
	rows, err := tx.QueryContext(ctx, `
		SELECT p.id, p.title, p.subject, p.cycle, p.status, p.current_version, p.updated_at,
		       EXISTS (
		           SELECT 1 FROM familyup.plan_feedbacks fb
		           WHERE fb.family_id = p.family_id AND fb.plan_id = p.id AND trim(fb.adverse_effect) <> ''
		             AND (fb.source_id IS NULL OR EXISTS (
		                 SELECT 1 FROM familyup.sources s
		                 WHERE s.family_id = fb.family_id AND s.id = fb.source_id AND s.status = 'active'
		             ))
		       ) AS has_adverse
		FROM familyup.practice_plans p
		WHERE p.family_id = $1
		  AND ($2 = '' OR $2 = 'all' OR ($2 = 'ended' AND p.status IN ('completed', 'terminated')) OR p.status = $2)
		ORDER BY p.updated_at DESC, p.id DESC
	`, familyID, statusFilter)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	defer rows.Close()

	plans := make([]practicePlanDTO, 0)
	for rows.Next() {
		var p practicePlanDTO
		if err := rows.Scan(&p.ID, &p.Title, &p.Subject, &p.Cycle, &p.Status, &p.CurrentVersion, &p.UpdatedAt, &p.HasAdverse); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		plans = append(plans, p)
	}
	if rows.Err() != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, map[string]any{"plans": plans})
}

func createPracticePlan(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	var in planWriteInput
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	if !validPlanSubject(in.Subject) {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	status := "draft"
	if in.ConfirmStart {
		if !validPlanStartFields(in) {
			profileError(w, r, http.StatusBadRequest, "missing_required_fields")
			return
		}
		status = "active"
	} else if strings.TrimSpace(in.Title) == "" && strings.TrimSpace(in.Goal) == "" {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = "未命名计划草稿"
	}
	ctx := r.Context()
	var planID string
	var updatedAt time.Time
	err := tx.QueryRowContext(ctx, `
		INSERT INTO familyup.practice_plans (family_id, title, subject, cycle, status, current_version)
		VALUES ($1, $2, $3, $4, $5, 1)
		RETURNING id, updated_at
	`, familyID, title, in.Subject, strings.TrimSpace(in.Cycle), status).Scan(&planID, &updatedAt)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO familyup.plan_versions (family_id, plan_id, version, goal, scenario, strategy, observe_point, stop_condition, reason)
		VALUES ($1, $2, 1, $3, $4, $5, $6, $7, $8)
	`, familyID, planID,
		strings.TrimSpace(in.Goal),
		strings.TrimSpace(in.Scenario),
		strings.TrimSpace(in.Strategy),
		strings.TrimSpace(in.ObservePoint),
		strings.TrimSpace(in.StopCondition),
		strings.TrimSpace(in.Reason),
	)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	detail, err := loadPlanDetail(ctx, tx, familyID, planID)
	if err != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusCreated, detail)
}

func getPracticePlan(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	planID := pathvar.Vars(r)["id"]
	if !sourceID.MatchString(planID) {
		profileError(w, r, http.StatusNotFound, "plan_not_found")
		return
	}
	detail, err := loadPlanDetail(r.Context(), tx, familyID, planID)
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusNotFound, "plan_not_found")
		return
	}
	if err != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(r.Context(), w, http.StatusOK, detail)
}

func updatePracticePlan(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	planID := pathvar.Vars(r)["id"]
	if !sourceID.MatchString(planID) {
		profileError(w, r, http.StatusNotFound, "plan_not_found")
		return
	}
	var in planWriteInput
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF || !validPlanSubject(in.Subject) {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	ctx := r.Context()
	var currentStatus string
	var currentVersion int
	err := tx.QueryRowContext(ctx, `
		SELECT status, current_version FROM familyup.practice_plans
		WHERE family_id = $1 AND id = $2 FOR UPDATE
	`, familyID, planID).Scan(&currentStatus, &currentVersion)
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusNotFound, "plan_not_found")
		return
	}
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if currentStatus == "completed" || currentStatus == "terminated" {
		profileError(w, r, http.StatusConflict, "plan_terminal")
		return
	}

	if currentStatus == "draft" {
		nextStatus := "draft"
		if in.ConfirmStart {
			if !validPlanStartFields(in) {
				profileError(w, r, http.StatusBadRequest, "missing_required_fields")
				return
			}
			nextStatus = "active"
		}
		title := strings.TrimSpace(in.Title)
		if title == "" {
			title = "未命名计划草稿"
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE familyup.practice_plans
			SET title = $3, subject = $4, cycle = $5, status = $6, updated_at = now()
			WHERE family_id = $1 AND id = $2
		`, familyID, planID, title, in.Subject, strings.TrimSpace(in.Cycle), nextStatus); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE familyup.plan_versions
			SET goal = $4, scenario = $5, strategy = $6, observe_point = $7, stop_condition = $8, reason = $9
			WHERE family_id = $1 AND plan_id = $2 AND version = $3
		`, familyID, planID, currentVersion,
			strings.TrimSpace(in.Goal), strings.TrimSpace(in.Scenario), strings.TrimSpace(in.Strategy),
			strings.TrimSpace(in.ObservePoint), strings.TrimSpace(in.StopCondition), strings.TrimSpace(in.Reason)); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
	} else {
		// Active or paused: modifying target MUST atomically close current version and create next version (INV-11)
		if !validPlanStartFields(in) {
			profileError(w, r, http.StatusBadRequest, "missing_required_fields")
			return
		}
		nextVersion := currentVersion + 1
		if _, err := tx.ExecContext(ctx, `
			UPDATE familyup.plan_versions SET ended_at = now()
			WHERE family_id = $1 AND plan_id = $2 AND version = $3 AND ended_at IS NULL
		`, familyID, planID, currentVersion); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO familyup.plan_versions (family_id, plan_id, version, goal, scenario, strategy, observe_point, stop_condition, reason)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		`, familyID, planID, nextVersion,
			strings.TrimSpace(in.Goal), strings.TrimSpace(in.Scenario), strings.TrimSpace(in.Strategy),
			strings.TrimSpace(in.ObservePoint), strings.TrimSpace(in.StopCondition), strings.TrimSpace(in.Reason)); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE familyup.practice_plans
			SET title = $3, subject = $4, cycle = $5, current_version = $6, updated_at = now()
			WHERE family_id = $1 AND id = $2
		`, familyID, planID, strings.TrimSpace(in.Title), in.Subject, strings.TrimSpace(in.Cycle), nextVersion); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
	}

	detail, err := loadPlanDetail(ctx, tx, familyID, planID)
	if err != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, detail)
}

func transitionPlanStatus(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	planID := pathvar.Vars(r)["id"]
	if !sourceID.MatchString(planID) {
		profileError(w, r, http.StatusNotFound, "plan_not_found")
		return
	}
	var in struct {
		Status string `json:"status"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	ctx := r.Context()
	var currentStatus string
	var currentVersion int
	err := tx.QueryRowContext(ctx, `
		SELECT status, current_version FROM familyup.practice_plans
		WHERE family_id = $1 AND id = $2 FOR UPDATE
	`, familyID, planID).Scan(&currentStatus, &currentVersion)
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusNotFound, "plan_not_found")
		return
	}
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}

	allowed := false
	switch currentStatus {
	case "draft":
		allowed = in.Status == "active" || in.Status == "terminated"
	case "active":
		allowed = in.Status == "paused" || in.Status == "completed" || in.Status == "terminated"
	case "paused":
		allowed = in.Status == "active" || in.Status == "terminated"
	}
	if !allowed {
		profileError(w, r, http.StatusConflict, "invalid_transition")
		return
	}

	// Starting from draft requires all mandatory fields including stop_condition
	if currentStatus == "draft" && in.Status == "active" {
		var goal, scenario, strategy, observePoint, stopCondition string
		if err := tx.QueryRowContext(ctx, `
			SELECT goal, scenario, strategy, observe_point, stop_condition
			FROM familyup.plan_versions WHERE family_id = $1 AND plan_id = $2 AND version = $3
		`, familyID, planID, currentVersion).Scan(&goal, &scenario, &strategy, &observePoint, &stopCondition); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		if strings.TrimSpace(goal) == "" || strings.TrimSpace(scenario) == "" ||
			strings.TrimSpace(strategy) == "" || strings.TrimSpace(observePoint) == "" ||
			strings.TrimSpace(stopCondition) == "" {
			profileError(w, r, http.StatusBadRequest, "missing_required_fields")
			return
		}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE familyup.practice_plans SET status = $3, updated_at = now()
		WHERE family_id = $1 AND id = $2
	`, familyID, planID, in.Status); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if in.Status == "completed" || in.Status == "terminated" {
		_, _ = tx.ExecContext(ctx, `
			UPDATE familyup.plan_versions SET ended_at = now()
			WHERE family_id = $1 AND plan_id = $2 AND version = $3 AND ended_at IS NULL
		`, familyID, planID, currentVersion)
	}

	detail, err := loadPlanDetail(ctx, tx, familyID, planID)
	if err != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, detail)
}

func recordPlanFeedback(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	planID := pathvar.Vars(r)["id"]
	if !sourceID.MatchString(planID) {
		profileError(w, r, http.StatusNotFound, "plan_not_found")
		return
	}
	key := r.Header.Get("Idempotency-Key")
	if !sourceKey.MatchString(key) {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	var in struct {
		PlanVersion    *int   `json:"planVersion"`
		SourceID       string `json:"sourceId"`
		SourceKind     string `json:"sourceKind"`
		IsExecuted     bool   `json:"isExecuted"`
		ActionOrReason string `json:"actionOrReason"`
		OccurredAtText string `json:"occurredAtText"`
		ChildReaction  string `json:"childReaction"`
		ParentFeeling  string `json:"parentFeeling"`
		AdverseEffect  string `json:"adverseEffect"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	actionText := strings.TrimSpace(in.ActionOrReason)
	if actionText == "" {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	if in.SourceKind == "" {
		in.SourceKind = "independent"
	}
	if in.SourceKind != "independent" && in.SourceKind != "diary" && in.SourceKind != "advisor" {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}

	ctx := r.Context()
	reqKey := fmt.Sprintf("plan-fb:%x", sha256.Sum256([]byte(planID+":"+key)))

	// Check idempotent replay
	var existing planFeedbackDTO
	var existingVer sql.NullInt32
	var existingSrc sql.NullString
	err := tx.QueryRowContext(ctx, `
		SELECT id, plan_version, source_id, source_kind, is_executed, action_or_reason,
		       occurred_at_text, child_reaction, parent_feeling, adverse_effect, during_pause, created_at
		FROM familyup.plan_feedbacks
		WHERE family_id = $1 AND plan_id = $2 AND request_key = $3
	`, familyID, planID, reqKey).Scan(
		&existing.ID, &existingVer, &existingSrc, &existing.SourceKind, &existing.IsExecuted,
		&existing.ActionOrReason, &existing.OccurredAtText, &existing.ChildReaction,
		&existing.ParentFeeling, &existing.AdverseEffect, &existing.DuringPause, &existing.CreatedAt,
	)
	if err == nil {
		if existingVer.Valid {
			v := int(existingVer.Int32)
			existing.PlanVersion = &v
		}
		if existingSrc.Valid {
			existing.SourceID = existingSrc.String
		}
		if tx.Commit() != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		httpx.WriteJsonCtx(ctx, w, http.StatusOK, existing)
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}

	var planStatus string
	var currentVersion int
	err = tx.QueryRowContext(ctx, `
		SELECT status, current_version FROM familyup.practice_plans
		WHERE family_id = $1 AND id = $2 FOR UPDATE
	`, familyID, planID).Scan(&planStatus, &currentVersion)
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusNotFound, "plan_not_found")
		return
	}
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if planStatus == "draft" {
		profileError(w, r, http.StatusConflict, "plan_not_started")
		return
	}

	var verArg sql.NullInt32
	if in.PlanVersion != nil {
		if *in.PlanVersion <= 0 || *in.PlanVersion > currentVersion {
			profileError(w, r, http.StatusBadRequest, "invalid_version")
			return
		}
		verArg = sql.NullInt32{Int32: int32(*in.PlanVersion), Valid: true}
	}

	var srcArg sql.NullString
	if strings.TrimSpace(in.SourceID) != "" {
		if !sourceID.MatchString(in.SourceID) {
			profileError(w, r, http.StatusBadRequest, "invalid_input")
			return
		}
		var srcExists bool
		if err := tx.QueryRowContext(ctx, `
			SELECT EXISTS (SELECT 1 FROM familyup.sources WHERE family_id = $1 AND id = $2 AND status = 'active')
		`, familyID, in.SourceID).Scan(&srcExists); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		if !srcExists {
			profileError(w, r, http.StatusNotFound, "source_not_found")
			return
		}
		srcArg = sql.NullString{String: in.SourceID, Valid: true}

		// AT-21: deduplicate same source within same plan version
		if verArg.Valid {
			var dup bool
			if err := tx.QueryRowContext(ctx, `
				SELECT EXISTS (
					SELECT 1 FROM familyup.plan_feedbacks
					WHERE family_id = $1 AND plan_id = $2 AND plan_version = $3 AND source_id = $4
				)
			`, familyID, planID, verArg.Int32, in.SourceID).Scan(&dup); err != nil {
				profileError(w, r, http.StatusServiceUnavailable, "unavailable")
				return
			}
			if dup {
				profileError(w, r, http.StatusConflict, "duplicate_source_feedback")
				return
			}
		}
	}

	duringPause := planStatus == "paused"
	var created planFeedbackDTO
	var createdVer sql.NullInt32
	var createdSrc sql.NullString
	err = tx.QueryRowContext(ctx, `
		INSERT INTO familyup.plan_feedbacks (
			family_id, plan_id, plan_version, source_id, source_kind, is_executed,
			action_or_reason, occurred_at_text, child_reaction, parent_feeling, adverse_effect, during_pause, request_key
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, plan_version, source_id, source_kind, is_executed, action_or_reason,
		          occurred_at_text, child_reaction, parent_feeling, adverse_effect, during_pause, created_at
	`, familyID, planID, verArg, srcArg, in.SourceKind, in.IsExecuted, actionText,
		strings.TrimSpace(in.OccurredAtText), strings.TrimSpace(in.ChildReaction),
		strings.TrimSpace(in.ParentFeeling), strings.TrimSpace(in.AdverseEffect), duringPause, reqKey,
	).Scan(
		&created.ID, &createdVer, &createdSrc, &created.SourceKind, &created.IsExecuted,
		&created.ActionOrReason, &created.OccurredAtText, &created.ChildReaction,
		&created.ParentFeeling, &created.AdverseEffect, &created.DuringPause, &created.CreatedAt,
	)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if createdVer.Valid {
		v := int(createdVer.Int32)
		created.PlanVersion = &v
	}
	if createdSrc.Valid {
		created.SourceID = createdSrc.String
	}
	_, _ = tx.ExecContext(ctx, `UPDATE familyup.practice_plans SET updated_at = now() WHERE family_id = $1 AND id = $2`, familyID, planID)
	if tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusCreated, created)
}

func readGrowthReview(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	ctx := r.Context()
	var published []byte
	if err := tx.QueryRowContext(ctx, `
		SELECT coalesce(v.manifest, '[]'::jsonb)
		FROM familyup.families f
		LEFT JOIN familyup.cognition_versions v ON v.family_id = f.id AND v.version = f.current_cognition_version
		WHERE f.id = $1 AND f.status = 'active'
	`, familyID).Scan(&published); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	doc, err := buildCognition(ctx, tx, familyID)
	var previous []cognitionBlock
	if err != nil || json.Unmarshal(published, &previous) != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	observations := effectivePublishedBlocks(previous, doc.Manifest)

	type reviewPractice struct {
		PlanID         string    `json:"planId"`
		PlanTitle      string    `json:"planTitle"`
		PlanVersion    *int      `json:"planVersion,omitempty"`
		IsExecuted     bool      `json:"isExecuted"`
		ActionOrReason string    `json:"actionOrReason"`
		AdverseEffect  string    `json:"adverseEffect,omitempty"`
		DuringPause    bool      `json:"duringPause"`
		CreatedAt      time.Time `json:"createdAt"`
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT p.id, p.title, fb.plan_version, fb.is_executed, fb.action_or_reason, fb.adverse_effect, fb.during_pause, fb.created_at
		FROM familyup.plan_feedbacks fb
		JOIN familyup.practice_plans p ON p.family_id = fb.family_id AND p.id = fb.plan_id
		WHERE fb.family_id = $1
		  AND (fb.source_id IS NULL OR EXISTS (
		      SELECT 1 FROM familyup.sources s WHERE s.family_id = fb.family_id AND s.id = fb.source_id AND s.status = 'active'
		  ))
		ORDER BY fb.created_at DESC
		LIMIT 50
	`, familyID)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	defer rows.Close()

	practices := make([]reviewPractice, 0)
	adverse := make([]reviewPractice, 0)
	for rows.Next() {
		var item reviewPractice
		var ver sql.NullInt32
		if err := rows.Scan(&item.PlanID, &item.PlanTitle, &ver, &item.IsExecuted, &item.ActionOrReason, &item.AdverseEffect, &item.DuringPause, &item.CreatedAt); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		if ver.Valid {
			v := int(ver.Int32)
			item.PlanVersion = &v
		}
		practices = append(practices, item)
		if strings.TrimSpace(item.AdverseEffect) != "" {
			adverse = append(adverse, item)
		}
	}
	if rows.Err() != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, map[string]any{
		"disclaimer":   "成长复盘仅汇总当前有效观察、实际实践与负面变化，不输出因果效果，也不将自然发育归因于产品。",
		"observations": observations,
		"practices":    practices,
		"adverseItems": adverse,
	})
}

func loadPlanDetail(ctx context.Context, tx *sql.Tx, familyID, planID string) (practicePlanDTO, error) {
	var p practicePlanDTO
	err := tx.QueryRowContext(ctx, `
		SELECT id, title, subject, cycle, status, current_version, updated_at
		FROM familyup.practice_plans WHERE family_id = $1 AND id = $2
	`, familyID, planID).Scan(&p.ID, &p.Title, &p.Subject, &p.Cycle, &p.Status, &p.CurrentVersion, &p.UpdatedAt)
	if err != nil {
		return p, err
	}

	vRows, err := tx.QueryContext(ctx, `
		SELECT version, goal, scenario, strategy, observe_point, stop_condition, reason, started_at, ended_at
		FROM familyup.plan_versions WHERE family_id = $1 AND plan_id = $2
		ORDER BY version DESC
	`, familyID, planID)
	if err != nil {
		return p, err
	}
	defer vRows.Close()
	p.Versions = make([]planVersionDTO, 0)
	for vRows.Next() {
		var v planVersionDTO
		var ended sql.NullTime
		if err := vRows.Scan(&v.Version, &v.Goal, &v.Scenario, &v.Strategy, &v.ObservePoint, &v.StopCondition, &v.Reason, &v.StartedAt, &ended); err != nil {
			return p, err
		}
		if ended.Valid {
			t := ended.Time
			v.EndedAt = &t
		}
		p.Versions = append(p.Versions, v)
	}
	if vRows.Err() != nil {
		return p, vRows.Err()
	}

	fRows, err := tx.QueryContext(ctx, `
		SELECT id, plan_version, source_id, source_kind, is_executed, action_or_reason,
		       occurred_at_text, child_reaction, parent_feeling, adverse_effect, during_pause, created_at
		FROM familyup.plan_feedbacks
		WHERE family_id = $1 AND plan_id = $2
		  AND (source_id IS NULL OR EXISTS (
		      SELECT 1 FROM familyup.sources s WHERE s.family_id = familyup.plan_feedbacks.family_id AND s.id = familyup.plan_feedbacks.source_id AND s.status = 'active'
		  ))
		ORDER BY created_at DESC
	`, familyID, planID)
	if err != nil {
		return p, err
	}
	defer fRows.Close()
	p.Feedbacks = make([]planFeedbackDTO, 0)
	for fRows.Next() {
		var fb planFeedbackDTO
		var ver sql.NullInt32
		var src sql.NullString
		if err := fRows.Scan(&fb.ID, &ver, &src, &fb.SourceKind, &fb.IsExecuted, &fb.ActionOrReason,
			&fb.OccurredAtText, &fb.ChildReaction, &fb.ParentFeeling, &fb.AdverseEffect, &fb.DuringPause, &fb.CreatedAt); err != nil {
			return p, err
		}
		if ver.Valid {
			v := int(ver.Int32)
			fb.PlanVersion = &v
		}
		if src.Valid {
			fb.SourceID = src.String
		}
		if strings.TrimSpace(fb.AdverseEffect) != "" {
			p.HasAdverse = true
		}
		p.Feedbacks = append(p.Feedbacks, fb)
	}
	return p, fRows.Err()
}
