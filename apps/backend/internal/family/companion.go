package family

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

type companionConsentDTO struct {
	InteractionGranted       bool      `json:"interactionGranted"`
	ParentSummaryGranted     bool      `json:"parentSummaryGranted"`
	LongTermCognitionGranted bool      `json:"longTermCognitionGranted"`
	CaregiverPresent         bool      `json:"caregiverPresent"`
	DurationMinutes          int       `json:"durationMinutes"`
	ConsentVersion           string    `json:"consentVersion"`
	AgeEligible              bool      `json:"ageEligible"`
	UpdatedAt                time.Time `json:"updatedAt"`
}

type companionSessionDTO struct {
	ID              string     `json:"id"`
	Activity        string     `json:"activity"`
	State           string     `json:"state"`
	DurationSeconds int        `json:"durationSeconds"`
	ElapsedSeconds  int        `json:"elapsedSeconds"`
	EndReason       string     `json:"endReason,omitempty"`
	StartedAt       time.Time  `json:"startedAt"`
	EndedAt         *time.Time `json:"endedAt,omitempty"`
}

type companionSummaryDTO struct {
	ID             string    `json:"id"`
	SessionID      string    `json:"sessionId"`
	Activity       string    `json:"activity"`
	SummaryText    string    `json:"summaryText"`
	ChildQuoteNote string    `json:"childQuoteNote"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"createdAt"`
}

func validCompanionActivity(a string) bool {
	return a == "free_chat" || a == "story" || a == "english" || a == "encyclopedia" || a == "game"
}

func checkCompanionAgeEligible(ctx context.Context, tx *sql.Tx, familyID string) (bool, error) {
	var kind string
	var years int
	var asOf, today time.Time
	var birth sql.NullTime
	err := tx.QueryRowContext(ctx, `
		SELECT p.age_kind, p.age_years, p.age_as_of, p.birth_month, (now() AT TIME ZONE f.timezone)::date
		FROM familyup.families f
		JOIN familyup.profiles p ON p.family_id = f.id
		WHERE f.id = $1 AND f.status = 'active'
	`, familyID).Scan(&kind, &years, &asOf, &birth, &today)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return ageProfile(kind, years, asOf, birth.Time, today).PersonalizedGuidanceAllowed, nil
}

func loadCompanionConsent(ctx context.Context, tx *sql.Tx, familyID string) (companionConsentDTO, error) {
	var c companionConsentDTO
	eligible, err := checkCompanionAgeEligible(ctx, tx, familyID)
	if err != nil {
		return c, err
	}
	err = tx.QueryRowContext(ctx, `
		SELECT interaction_granted, parent_summary_granted, long_term_cognition_granted,
		       caregiver_present, duration_minutes, consent_version, updated_at
		FROM familyup.companion_consents WHERE family_id = $1
	`, familyID).Scan(
		&c.InteractionGranted, &c.ParentSummaryGranted, &c.LongTermCognitionGranted,
		&c.CaregiverPresent, &c.DurationMinutes, &c.ConsentVersion, &c.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		c = companionConsentDTO{
			DurationMinutes: 15,
			ConsentVersion:  "l2-candidate-v1",
			AgeEligible:     eligible,
		}
		return c, nil
	}
	c.AgeEligible = eligible
	return c, err
}

func readCompanionConsent(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	c, err := loadCompanionConsent(r.Context(), tx, familyID)
	if err != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(r.Context(), w, http.StatusOK, c)
}

func updateCompanionConsent(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	var in struct {
		InteractionGranted       bool `json:"interactionGranted"`
		ParentSummaryGranted     bool `json:"parentSummaryGranted"`
		LongTermCognitionGranted bool `json:"longTermCognitionGranted"`
		CaregiverPresent         bool `json:"caregiverPresent"`
		DurationMinutes          int  `json:"durationMinutes"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	if in.DurationMinutes == 0 {
		in.DurationMinutes = 15
	}
	if in.DurationMinutes < 5 || in.DurationMinutes > 30 {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	ctx := r.Context()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO familyup.companion_consents (
			family_id, interaction_granted, parent_summary_granted, long_term_cognition_granted,
			caregiver_present, duration_minutes, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, now())
		ON CONFLICT (family_id) DO UPDATE SET
			interaction_granted = EXCLUDED.interaction_granted,
			parent_summary_granted = EXCLUDED.parent_summary_granted,
			long_term_cognition_granted = EXCLUDED.long_term_cognition_granted,
			caregiver_present = EXCLUDED.caregiver_present,
			duration_minutes = EXCLUDED.duration_minutes,
			updated_at = now()
	`, familyID, in.InteractionGranted, in.ParentSummaryGranted, in.LongTermCognitionGranted,
		in.CaregiverPresent, in.DurationMinutes); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}

	// Revoking interaction or caregiver supervision immediately terminates all non-terminal sessions (AT-05 / AT-16)
	if !in.InteractionGranted || !in.CaregiverPresent {
		if _, err := tx.ExecContext(ctx, `
			UPDATE familyup.companion_sessions
			SET state = 'ended', end_reason = 'consent_revoked', ended_at = now(), updated_at = now()
			WHERE family_id = $1 AND state NOT IN ('safety_aborted', 'ended')
		`, familyID); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
	}

	// Revoking parent summary marks existing visible summaries as revoked so re-consent never resurrects them (AT-32)
	if !in.ParentSummaryGranted {
		if _, err := tx.ExecContext(ctx, `
			UPDATE familyup.companion_summaries
			SET status = 'revoked'
			WHERE family_id = $1 AND status = 'visible'
		`, familyID); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
	}

	c, err := loadCompanionConsent(ctx, tx, familyID)
	if err != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, c)
}

func startCompanionSession(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	var in struct {
		Activity string `json:"activity"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	if in.Activity == "" {
		in.Activity = "free_chat"
	}
	if !validCompanionActivity(in.Activity) {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	ctx := r.Context()
	consent, err := loadCompanionConsent(ctx, tx, familyID)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if !consent.AgeEligible {
		profileError(w, r, http.StatusForbidden, "age_not_eligible")
		return
	}
	if !consent.InteractionGranted || !consent.CaregiverPresent {
		profileError(w, r, http.StatusForbidden, "companion_consent_required")
		return
	}

	var s companionSessionDTO
	err = tx.QueryRowContext(ctx, `
		INSERT INTO familyup.companion_sessions (family_id, activity, state, duration_seconds, elapsed_seconds)
		VALUES ($1, $2, 'awaiting_child_consent', $3, 0)
		RETURNING id, activity, state, duration_seconds, elapsed_seconds, end_reason, started_at
	`, familyID, in.Activity, consent.DurationMinutes*60).Scan(
		&s.ID, &s.Activity, &s.State, &s.DurationSeconds, &s.ElapsedSeconds, &s.EndReason, &s.StartedAt,
	)
	if err != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusCreated, s)
}

func transitionCompanionSession(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	sessionID := pathvar.Vars(r)["id"]
	if !sourceID.MatchString(sessionID) {
		profileError(w, r, http.StatusNotFound, "session_not_found")
		return
	}
	var in struct {
		Action         string `json:"action"` // child_accept, child_decline, switch_activity, pause, resume, safety_abort, end
		Activity       string `json:"activity"`
		ElapsedSeconds int    `json:"elapsedSeconds"`
		Reason         string `json:"reason"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF || in.ElapsedSeconds < 0 {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}

	ctx := r.Context()
	var cur companionSessionDTO
	var endedAt sql.NullTime
	err := tx.QueryRowContext(ctx, `
		SELECT id, activity, state, duration_seconds, elapsed_seconds, end_reason, started_at, ended_at
		FROM familyup.companion_sessions
		WHERE family_id = $1 AND id = $2 FOR UPDATE
	`, familyID, sessionID).Scan(
		&cur.ID, &cur.Activity, &cur.State, &cur.DurationSeconds, &cur.ElapsedSeconds, &cur.EndReason, &cur.StartedAt, &endedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusNotFound, "session_not_found")
		return
	}
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}

	// Terminal states cannot be revived (AT-23)
	if cur.State == "safety_aborted" || cur.State == "ended" {
		profileError(w, r, http.StatusConflict, "session_terminal")
		return
	}

	// Elapsed time is monotonic: switching activities never resets elapsed_seconds (AT-05)
	nextElapsed := cur.ElapsedSeconds
	if in.ElapsedSeconds > nextElapsed {
		nextElapsed = in.ElapsedSeconds
	}
	nextState := cur.State
	nextActivity := cur.Activity
	nextReason := cur.EndReason

	consent, err := loadCompanionConsent(ctx, tx, familyID)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}

	switch in.Action {
	case "child_accept":
		if cur.State != "awaiting_child_consent" {
			profileError(w, r, http.StatusConflict, "invalid_transition")
			return
		}
		if !consent.InteractionGranted || !consent.CaregiverPresent || !consent.AgeEligible {
			nextState = "ended"
			nextReason = "consent_revoked"
		} else {
			nextState = "active"
		}
	case "child_decline":
		if cur.State != "awaiting_child_consent" {
			profileError(w, r, http.StatusConflict, "invalid_transition")
			return
		}
		nextState = "ended"
		nextReason = "child_declined"
	case "switch_activity":
		if cur.State != "active" || !validCompanionActivity(in.Activity) {
			profileError(w, r, http.StatusBadRequest, "invalid_transition")
			return
		}
		nextActivity = in.Activity
		if nextElapsed >= cur.DurationSeconds {
			nextState = "ended"
			nextReason = "duration_limit"
		}
	case "pause":
		if cur.State != "active" {
			profileError(w, r, http.StatusConflict, "invalid_transition")
			return
		}
		nextState = "paused"
	case "resume":
		if cur.State != "paused" {
			profileError(w, r, http.StatusConflict, "invalid_transition")
			return
		}
		if !consent.InteractionGranted || !consent.CaregiverPresent || !consent.AgeEligible || nextElapsed >= cur.DurationSeconds {
			nextState = "ended"
			nextReason = "resume_check_failed"
		} else {
			nextState = "active"
		}
	case "safety_abort":
		nextState = "safety_aborted"
		nextReason = strings.TrimSpace(in.Reason)
		if nextReason == "" {
			nextReason = "safety_triggered"
		}
	case "end":
		nextState = "ended"
		nextReason = strings.TrimSpace(in.Reason)
		if nextReason == "" {
			nextReason = "user_exit"
		}
	default:
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}

	isNowTerminal := nextState == "safety_aborted" || nextState == "ended"
	var newEnded sql.NullTime
	if isNowTerminal {
		err = tx.QueryRowContext(ctx, `
			UPDATE familyup.companion_sessions
			SET activity = $3, state = $4, elapsed_seconds = $5, end_reason = $6, ended_at = now(), updated_at = now()
			WHERE family_id = $1 AND id = $2
			RETURNING ended_at
		`, familyID, sessionID, nextActivity, nextState, nextElapsed, nextReason).Scan(&newEnded)
	} else {
		_, err = tx.ExecContext(ctx, `
			UPDATE familyup.companion_sessions
			SET activity = $3, state = $4, elapsed_seconds = $5, end_reason = $6, updated_at = now()
			WHERE family_id = $1 AND id = $2
		`, familyID, sessionID, nextActivity, nextState, nextElapsed, nextReason)
	}
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}

	// Only generate parent-visible summary when parent_summary_granted=true AND session had actually entered interaction
	// AT-06 / AT-17: long_term_cognition_granted alone NEVER generates parent-visible summary!
	if nextState == "ended" && (cur.State == "active" || cur.State == "paused") && consent.ParentSummaryGranted {
		summaryText := "完成了「" + nextActivity + "」互动，累计用时 " + formatSeconds(nextElapsed) + "，结束原因：" + nextReason + "。"
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO familyup.companion_summaries (family_id, session_id, activity, summary_text)
			VALUES ($1, $2, $3, $4)
		`, familyID, sessionID, nextActivity, summaryText); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
	}

	if tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	cur.Activity = nextActivity
	cur.State = nextState
	cur.ElapsedSeconds = nextElapsed
	cur.EndReason = nextReason
	if newEnded.Valid {
		t := newEnded.Time
		cur.EndedAt = &t
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, cur)
}

func listCompanionSummaries(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	ctx := r.Context()
	consent, err := loadCompanionConsent(ctx, tx, familyID)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	// AT-06 / AT-17: if parentSummaryGranted is false, NEVER disclose summaries
	if !consent.ParentSummaryGranted {
		if tx.Commit() != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		httpx.WriteJsonCtx(ctx, w, http.StatusOK, map[string]any{
			"authorized": false,
			"summaries":  []companionSummaryDTO{},
		})
		return
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT id, session_id, activity, summary_text, child_quote_note, status, created_at
		FROM familyup.companion_summaries
		WHERE family_id = $1 AND status = 'visible'
		ORDER BY created_at DESC
		LIMIT 50
	`, familyID)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	defer rows.Close()

	items := make([]companionSummaryDTO, 0)
	for rows.Next() {
		var s companionSummaryDTO
		if err := rows.Scan(&s.ID, &s.SessionID, &s.Activity, &s.SummaryText, &s.ChildQuoteNote, &s.Status, &s.CreatedAt); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		items = append(items, s)
	}
	if rows.Err() != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, map[string]any{
		"authorized": true,
		"summaries":  items,
	})
}

func deleteCompanionSummary(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	summaryID := pathvar.Vars(r)["id"]
	if !sourceID.MatchString(summaryID) {
		profileError(w, r, http.StatusNotFound, "summary_not_found")
		return
	}
	res, err := tx.ExecContext(r.Context(), `
		UPDATE familyup.companion_summaries SET status = 'deleted'
		WHERE family_id = $1 AND id = $2 AND status = 'visible'
	`, familyID, summaryID)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		profileError(w, r, http.StatusNotFound, "summary_not_found")
		return
	}
	if tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func formatSeconds(sec int) string {
	if sec < 60 {
		return "不足 1 分钟"
	}
	return strconv.Itoa(sec/60) + " 分钟"
}
