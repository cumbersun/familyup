package family

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cumbersun/familyup/apps/backend/internal/auth"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

const policyVersion = "sp001-profile-v1"

type profile struct {
	AgeYears                    int    `json:"ageYears"`
	Background                  string `json:"background"`
	PersonalizedGuidanceAllowed bool   `json:"personalizedGuidanceAllowed"`
}

type profileState struct {
	PolicyVersion    string     `json:"policyVersion"`
	ConsentGranted   bool       `json:"consentGranted"`
	ConsentGrantedAt *time.Time `json:"consentGrantedAt,omitempty"`
	Profile          *profile   `json:"profile"`
}

type profileInput struct {
	ConsentVersion string `json:"consentVersion"`
	AgeYears       *int   `json:"ageYears"`
	Background     string `json:"background"`
}

func profileRoutes(db *sql.DB, sessions *auth.Service) []rest.Route {
	return []rest.Route{
		{Method: http.MethodGet, Path: "/family/profile", Handler: sessions.WithIdentity(func(w http.ResponseWriter, r *http.Request, identity auth.Identity) {
			state, err := readProfile(r.Context(), db, identity.UserID)
			switch {
			case errors.Is(err, sql.ErrNoRows):
				profileError(w, r, http.StatusNotFound, "family_not_found")
			case err != nil:
				profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			default:
				httpx.OkJsonCtx(r.Context(), w, state)
			}
		})},
		{Method: http.MethodPut, Path: "/family/profile", Handler: sessions.WithIdentity(func(w http.ResponseWriter, r *http.Request, identity auth.Identity) {
			saveProfile(w, r, db, identity.UserID)
		})},
	}
}

func readProfile(ctx context.Context, db jobStore, userID string) (profileState, error) {
	state := profileState{PolicyVersion: policyVersion}
	var years sql.NullInt64
	var grantedAt sql.NullTime
	var background sql.NullString
	err := db.QueryRowContext(ctx, `
		SELECT c.id IS NOT NULL, c.granted_at,
		       p.age_years + extract(year FROM age((now() AT TIME ZONE f.timezone)::date, p.age_as_of))::integer,
		       p.background
		FROM familyup.families f
		LEFT JOIN familyup.consents c ON c.family_id = f.id AND c.policy_version = $2 AND c.revoked_at IS NULL
		LEFT JOIN familyup.profiles p ON p.family_id = f.id AND c.id IS NOT NULL
		WHERE f.owner_id = $1 AND f.status = 'active'
	`, userID, policyVersion).Scan(&state.ConsentGranted, &grantedAt, &years, &background)
	if err != nil {
		return state, err
	}
	if grantedAt.Valid {
		granted := grantedAt.Time.UTC()
		state.ConsentGrantedAt = &granted
	}
	if years.Valid {
		value := int(years.Int64)
		state.Profile = &profile{AgeYears: value, Background: background.String, PersonalizedGuidanceAllowed: value >= 3 && value <= 6}
	}
	return state, nil
}

func saveProfile(w http.ResponseWriter, r *http.Request, db *sql.DB, userID string) {
	var input profileInput
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF ||
		(input.AgeYears != nil && (*input.AgeYears < 0 || *input.AgeYears > 17)) ||
		utf8.RuneCountInString(input.Background) > 1000 || strings.ContainsRune(input.Background, 0) {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	if input.ConsentVersion != "" && input.ConsentVersion != policyVersion {
		profileError(w, r, http.StatusConflict, "policy_changed")
		return
	}
	ctx := r.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	defer tx.Rollback()

	var familyID string
	err = tx.QueryRowContext(ctx, `SELECT id FROM familyup.families
		WHERE owner_id = $1 AND status = 'active' FOR UPDATE`, userID).Scan(&familyID)
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusNotFound, "family_not_found")
		return
	}
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	current, err := readProfile(ctx, tx, userID)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if !current.ConsentGranted && input.ConsentVersion == "" {
		profileError(w, r, http.StatusForbidden, "consent_required")
		return
	}
	if current.Profile == nil && input.AgeYears == nil {
		profileError(w, r, http.StatusBadRequest, "age_required")
		return
	}
	if !current.ConsentGranted {
		_, err = tx.ExecContext(ctx, `INSERT INTO familyup.consents (family_id, policy_version, scopes)
			VALUES ($1, $2, ARRAY['family_profile', 'age_appropriate_guidance'])`, familyID, policyVersion)
		if err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
	}

	if current.Profile != nil && input.AgeYears != nil && *input.AgeYears == current.Profile.AgeYears {
		input.AgeYears = nil
	}
	if input.AgeYears == nil {
		_, err = tx.ExecContext(ctx, `UPDATE familyup.profiles SET background = $2, revision = revision + 1
			WHERE family_id = $1 AND background IS DISTINCT FROM $2`, familyID, input.Background)
	} else {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO familyup.profiles (family_id, age_years, age_as_of, background)
			SELECT id, $2, (now() AT TIME ZONE timezone)::date, $3 FROM familyup.families WHERE id = $1
			ON CONFLICT (family_id) DO UPDATE SET age_years = EXCLUDED.age_years,
				age_as_of = EXCLUDED.age_as_of, background = EXCLUDED.background,
				revision = familyup.profiles.revision + 1
		`, familyID, *input.AgeYears, input.Background)
	}
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	state, err := readProfile(ctx, tx, userID)
	if err != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.OkJsonCtx(ctx, w, state)
}

func profileError(w http.ResponseWriter, r *http.Request, status int, code string) {
	httpx.WriteJsonCtx(r.Context(), w, status, map[string]string{"code": code})
}
