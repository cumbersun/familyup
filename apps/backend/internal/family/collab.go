package family

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

type familyMemberDTO struct {
	ID         string     `json:"id"`
	Nickname   string     `json:"nickname"`
	Role       string     `json:"role"`
	ShareScope string     `json:"shareScope"`
	Status     string     `json:"status"`
	ExpiresAt  *time.Time `json:"expiresAt,omitempty"`
	CreatedAt  time.Time  `json:"createdAt"`
}

type familyChildDTO struct {
	ID         string    `json:"id"`
	Nickname   string    `json:"nickname"`
	AgeYears   int       `json:"ageYears"`
	Background string    `json:"background"`
	IsActive   bool      `json:"isActive"`
	CreatedAt  time.Time `json:"createdAt"`
}

func validShareScope(s string) bool {
	return s == "child_observations" || s == "observations_and_plans" || s == "observations_timeline_review"
}

func listFamilyMembers(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	ctx := r.Context()
	rows, err := tx.QueryContext(ctx, `
		SELECT id, nickname, role, share_scope, status, expires_at, created_at
		FROM familyup.family_members
		WHERE family_id = $1
		ORDER BY created_at ASC, id ASC
	`, familyID)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	defer rows.Close()

	members := make([]familyMemberDTO, 0)
	for rows.Next() {
		var m familyMemberDTO
		var exp sql.NullTime
		if err := rows.Scan(&m.ID, &m.Nickname, &m.Role, &m.ShareScope, &m.Status, &exp, &m.CreatedAt); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		if exp.Valid {
			t := exp.Time
			m.ExpiresAt = &t
		}
		members = append(members, m)
	}
	if rows.Err() != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, map[string]any{
		"isolationNotice": "逻辑隔离三类范围：家庭共享 / 儿童个体 / 家长私人。私人来源默认仅作者可见，绝不自动共享。",
		"members":         members,
	})
}

func inviteFamilyMember(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	var in struct {
		Nickname     string `json:"nickname"`
		ShareScope   string `json:"shareScope"`
		ExpiresHours int    `json:"expiresHours"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	nickname := strings.TrimSpace(in.Nickname)
	if nickname == "" || len(nickname) > 64 || !validShareScope(in.ShareScope) {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	if in.ExpiresHours == 0 {
		in.ExpiresHours = 168 // 7 days default
	}
	if in.ExpiresHours < 1 || in.ExpiresHours > 720 {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	exp := time.Now().UTC().Add(time.Duration(in.ExpiresHours) * time.Hour)

	var m familyMemberDTO
	var expOut sql.NullTime
	err := tx.QueryRowContext(r.Context(), `
		INSERT INTO familyup.family_members (family_id, nickname, role, share_scope, status, expires_at)
		VALUES ($1, $2, 'invited_caregiver', $3, 'pending', $4)
		RETURNING id, nickname, role, share_scope, status, expires_at, created_at
	`, familyID, nickname, in.ShareScope, exp).Scan(
		&m.ID, &m.Nickname, &m.Role, &m.ShareScope, &m.Status, &expOut, &m.CreatedAt,
	)
	if err != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if expOut.Valid {
		t := expOut.Time
		m.ExpiresAt = &t
	}
	httpx.WriteJsonCtx(r.Context(), w, http.StatusCreated, m)
}

func updateFamilyMember(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	memberID := pathvar.Vars(r)["id"]
	if !sourceID.MatchString(memberID) {
		profileError(w, r, http.StatusNotFound, "member_not_found")
		return
	}
	var in struct {
		ShareScope string `json:"shareScope"`
		Status     string `json:"status"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	ctx := r.Context()
	var cur familyMemberDTO
	var exp sql.NullTime
	err := tx.QueryRowContext(ctx, `
		SELECT id, nickname, role, share_scope, status, expires_at, created_at
		FROM familyup.family_members
		WHERE family_id = $1 AND id = $2 FOR UPDATE
	`, familyID, memberID).Scan(&cur.ID, &cur.Nickname, &cur.Role, &cur.ShareScope, &cur.Status, &exp, &cur.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusNotFound, "member_not_found")
		return
	}
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if cur.Status == "revoked" || cur.Status == "cancelled" {
		profileError(w, r, http.StatusConflict, "member_terminal")
		return
	}

	nextScope := cur.ShareScope
	if in.ShareScope != "" {
		if !validShareScope(in.ShareScope) {
			profileError(w, r, http.StatusBadRequest, "invalid_input")
			return
		}
		nextScope = in.ShareScope
	}

	nextStatus := cur.Status
	if in.Status != "" && in.Status != cur.Status {
		allowed := false
		switch cur.Status {
		case "pending":
			allowed = in.Status == "active" || in.Status == "cancelled"
		case "active":
			allowed = in.Status == "revoked" || in.Status == "frozen_custody_dispute"
		case "frozen_custody_dispute":
			allowed = in.Status == "revoked"
		}
		if !allowed {
			profileError(w, r, http.StatusConflict, "invalid_transition")
			return
		}
		nextStatus = in.Status
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE familyup.family_members
		SET share_scope = $3, status = $4, updated_at = now()
		WHERE family_id = $1 AND id = $2
	`, familyID, memberID, nextScope, nextStatus); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}

	// Revoking or freezing immediately advances family invalidation_epoch to block in-flight shared projections (AT-07 / AT-18)
	if nextStatus == "revoked" || nextStatus == "frozen_custody_dispute" || nextScope != cur.ShareScope {
		if _, err := tx.ExecContext(ctx, `
			UPDATE familyup.families SET invalidation_epoch = invalidation_epoch + 1 WHERE id = $1
		`, familyID); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
	}

	if tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	cur.ShareScope = nextScope
	cur.Status = nextStatus
	if exp.Valid {
		t := exp.Time
		cur.ExpiresAt = &t
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, cur)
}

func listFamilyChildren(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	ctx := r.Context()
	// Seed default child from existing profile if none exists yet
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM familyup.family_children WHERE family_id = $1`, familyID).Scan(&count); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if count == 0 {
		var nickname, bg string
		var age int
		if err := tx.QueryRowContext(ctx, `
			SELECT coalesce(child_nickname, ''), age_years, coalesce(background, '')
			FROM familyup.profiles WHERE family_id = $1
		`, familyID).Scan(&nickname, &age, &bg); err == nil {
			_, _ = tx.ExecContext(ctx, `
				INSERT INTO familyup.family_children (family_id, nickname, age_years, background, is_active)
				VALUES ($1, $2, $3, $4, true)
			`, familyID, nickname, age, bg)
		}
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT id, nickname, age_years, background, is_active, created_at
		FROM familyup.family_children
		WHERE family_id = $1
		ORDER BY is_active DESC, created_at ASC
	`, familyID)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	defer rows.Close()

	children := make([]familyChildDTO, 0)
	for rows.Next() {
		var c familyChildDTO
		if err := rows.Scan(&c.ID, &c.Nickname, &c.AgeYears, &c.Background, &c.IsActive, &c.CreatedAt); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		children = append(children, c)
	}
	if rows.Err() != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, map[string]any{"children": children})
}

func createFamilyChild(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	var in struct {
		Nickname                 string `json:"nickname"`
		AgeYears                 *int   `json:"ageYears"`
		Background               string `json:"background"`
		GuardianConsentConfirmed bool   `json:"guardianConsentConfirmed"`
		Activate                 bool   `json:"activate"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	if !in.GuardianConsentConfirmed || in.AgeYears == nil || *in.AgeYears < 0 || *in.AgeYears > 17 {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	ctx := r.Context()
	if in.Activate {
		if _, err := tx.ExecContext(ctx, `
			UPDATE familyup.family_children SET is_active = false, updated_at = now()
			WHERE family_id = $1 AND is_active = true
		`, familyID); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
	}
	var c familyChildDTO
	err := tx.QueryRowContext(ctx, `
		INSERT INTO familyup.family_children (family_id, nickname, age_years, background, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, nickname, age_years, background, is_active, created_at
	`, familyID, strings.TrimSpace(in.Nickname), *in.AgeYears, strings.TrimSpace(in.Background), in.Activate).Scan(
		&c.ID, &c.Nickname, &c.AgeYears, &c.Background, &c.IsActive, &c.CreatedAt,
	)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if in.Activate {
		if _, err := tx.ExecContext(ctx, `
			UPDATE familyup.families SET invalidation_epoch = invalidation_epoch + 1 WHERE id = $1
		`, familyID); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
	}
	if tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusCreated, c)
}

func activateFamilyChild(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	childID := pathvar.Vars(r)["id"]
	if !sourceID.MatchString(childID) {
		profileError(w, r, http.StatusNotFound, "child_not_found")
		return
	}
	ctx := r.Context()
	var exists bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM familyup.family_children WHERE family_id = $1 AND id = $2)
	`, familyID, childID).Scan(&exists); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if !exists {
		profileError(w, r, http.StatusNotFound, "child_not_found")
		return
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE familyup.family_children SET is_active = false, updated_at = now()
		WHERE family_id = $1 AND is_active = true
	`, familyID); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	var c familyChildDTO
	err := tx.QueryRowContext(ctx, `
		UPDATE familyup.family_children SET is_active = true, updated_at = now()
		WHERE family_id = $1 AND id = $2
		RETURNING id, nickname, age_years, background, is_active, created_at
	`, familyID, childID).Scan(&c.ID, &c.Nickname, &c.AgeYears, &c.Background, &c.IsActive, &c.CreatedAt)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	// Advance invalidation_epoch on child switch so stale caches cannot cross children (AT-07)
	if _, err := tx.ExecContext(ctx, `
		UPDATE familyup.families SET invalidation_epoch = invalidation_epoch + 1 WHERE id = $1
	`, familyID); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, c)
}
