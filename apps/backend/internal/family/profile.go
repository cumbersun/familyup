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
	AgeKind                     string `json:"ageKind"`
	AgeAsOf                     string `json:"ageAsOf"`
	ReportedAgeYears            int    `json:"reportedAgeYears"`
	BirthMonth                  string `json:"birthMonth,omitempty"`
	AgeMinYears                 *int   `json:"ageMinYears,omitempty"`
	AgeMaxYears                 *int   `json:"ageMaxYears,omitempty"`
	AgeYears                    int    `json:"ageYears"`
	ChildNickname               string `json:"childNickname,omitempty"`
	ParentName                  string `json:"parentName,omitempty"`
	ParentRelation              string `json:"parentRelation,omitempty"`
	Background                  string `json:"background"`
	PersonalizedGuidanceAllowed bool   `json:"personalizedGuidanceAllowed"`
}

type profileState struct {
	InvalidationEpoch int64      `json:"invalidationEpoch"`
	PolicyVersion     string     `json:"policyVersion"`
	ConsentGranted    bool       `json:"consentGranted"`
	ConsentGrantedAt  *time.Time `json:"consentGrantedAt,omitempty"`
	Profile           *profile   `json:"profile"`
}

const (
	completedYears = "completed_years"
	estimatedYears = "estimated_years"
	birthMonth     = "birth_month"
)

type profileInput struct {
	AgeKind        string `json:"ageKind"`
	BirthMonth     string `json:"birthMonth"`
	ConsentVersion string `json:"consentVersion"`
	AgeYears       *int   `json:"ageYears"`
	ChildNickname  string `json:"childNickname"`
	ParentName     string `json:"parentName"`
	ParentRelation string `json:"parentRelation"`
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
	var grantedAt sql.NullTime
	var asOf, birth sql.NullTime
	var today time.Time
	var years sql.NullInt64
	var kind, background, childNickname, parentName, parentRelation sql.NullString
	err := db.QueryRowContext(ctx, `
		SELECT c.id IS NOT NULL, c.granted_at, p.age_years, p.age_as_of, p.age_kind, p.birth_month,
		       p.background, p.child_nickname, p.parent_name, p.parent_relation,
		       (now() AT TIME ZONE f.timezone)::date, f.invalidation_epoch
		FROM familyup.families f
		LEFT JOIN familyup.consents c ON c.family_id = f.id AND c.policy_version = $2 AND c.revoked_at IS NULL
		LEFT JOIN familyup.profiles p ON p.family_id = f.id AND c.id IS NOT NULL
		WHERE f.owner_id = $1 AND f.status = 'active'
	`, userID, policyVersion).Scan(
		&state.ConsentGranted, &grantedAt, &years, &asOf, &kind, &birth,
		&background, &childNickname, &parentName, &parentRelation,
		&today, &state.InvalidationEpoch,
	)
	if err != nil {
		return state, err
	}
	if grantedAt.Valid {
		granted := grantedAt.Time.UTC()
		state.ConsentGrantedAt = &granted
	}
	if years.Valid {
		value := ageProfile(kind.String, int(years.Int64), asOf.Time, birth.Time, today)
		value.ChildNickname = childNickname.String
		value.ParentName = parentName.String
		value.ParentRelation = parentRelation.String
		value.Background = background.String
		state.Profile = &value
	}
	return state, nil
}

func ageProfile(kind string, years int, asOf, birth, today time.Time) profile {
	value := profile{AgeKind: kind, AgeAsOf: asOf.Format(time.DateOnly), ReportedAgeYears: years, AgeYears: years}
	if kind == estimatedYears {
		return value
	}

	// An N-year-old on the reference date has had the Nth birthday but
	// not the next. Use calendar dates so month and leap-day edges survive.
	latest := asOf.AddDate(-years, 0, 0)
	if latest.Month() != asOf.Month() {
		latest = latest.AddDate(0, 0, -1)
	}
	cutoff := asOf.AddDate(-years-1, 0, 0)
	if cutoff.Month() != asOf.Month() {
		cutoff = cutoff.AddDate(0, 0, -1)
	}
	earliest := cutoff.AddDate(0, 0, 1)
	if kind == birthMonth {
		value.BirthMonth = birth.Format("2006-01")
		earliest, latest = birth, birth.AddDate(0, 1, -1)
		if today.Before(latest) {
			latest = today
		}
	}
	minYears, maxYears := fullYears(latest, today), fullYears(earliest, today)
	value.AgeMinYears, value.AgeMaxYears = &minYears, &maxYears
	value.AgeYears = minYears
	value.PersonalizedGuidanceAllowed = minYears >= 3 && maxYears < 7
	return value
}

func fullYears(birth, today time.Time) int {
	years := today.Year() - birth.Year()
	if today.Before(birth.AddDate(years, 0, 0)) {
		years--
	}
	return max(years, 0)
}

func (p *profile) exactGuidanceAge() (int, bool) {
	if p != nil && p.PersonalizedGuidanceAllowed && p.AgeMinYears != nil && p.AgeMaxYears != nil && *p.AgeMinYears == *p.AgeMaxYears {
		return *p.AgeMinYears, true
	}
	return 0, false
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
	input.ChildNickname = strings.TrimSpace(input.ChildNickname)
	input.ParentName = strings.TrimSpace(input.ParentName)
	input.ParentRelation = strings.TrimSpace(input.ParentRelation)
	if utf8.RuneCountInString(input.ChildNickname) > 60 || strings.ContainsRune(input.ChildNickname, 0) ||
		utf8.RuneCountInString(input.ParentName) > 60 || strings.ContainsRune(input.ParentName, 0) ||
		utf8.RuneCountInString(input.ParentRelation) > 40 || strings.ContainsRune(input.ParentRelation, 0) {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	explicitKind := input.AgeKind != ""
	if input.AgeKind == "" && input.AgeYears != nil {
		input.AgeKind = completedYears
	}
	var birth any
	switch input.AgeKind {
	case "":
		if input.BirthMonth != "" {
			profileError(w, r, http.StatusBadRequest, "invalid_age_basis")
			return
		}
	case completedYears, estimatedYears:
		if input.AgeYears == nil || input.BirthMonth != "" {
			profileError(w, r, http.StatusBadRequest, "invalid_age_basis")
			return
		}
	case birthMonth:
		month, err := time.Parse("2006-01", input.BirthMonth)
		if err != nil || month.Year() < 1 || input.AgeYears != nil {
			profileError(w, r, http.StatusBadRequest, "invalid_age_basis")
			return
		}
		birth = month
	default:
		profileError(w, r, http.StatusBadRequest, "invalid_age_basis")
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
	var today time.Time
	err = tx.QueryRowContext(ctx, `SELECT id, (now() AT TIME ZONE timezone)::date FROM familyup.families
		WHERE owner_id = $1 AND status = 'active' FOR UPDATE`, userID).Scan(&familyID, &today)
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
	if current.Profile == nil && input.AgeKind == "" {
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

	if current.Profile != nil && !explicitKind && input.AgeYears != nil && *input.AgeYears == current.Profile.AgeYears {
		input.AgeKind = ""
	}
	reported := 0
	if input.AgeYears != nil {
		reported = *input.AgeYears
	}
	if month, ok := birth.(time.Time); ok {
		reported = fullYears(month, today)
		if month.After(today) || reported > 17 {
			profileError(w, r, http.StatusBadRequest, "invalid_age_basis")
			return
		}
	}
	if input.AgeKind == "" {
		_, err = tx.ExecContext(ctx, `
			UPDATE familyup.profiles
			SET background = $2, child_nickname = $3, parent_name = $4, parent_relation = $5,
			    revision = revision + 1
			WHERE family_id = $1
			  AND (background IS DISTINCT FROM $2
			    OR child_nickname IS DISTINCT FROM $3
			    OR parent_name IS DISTINCT FROM $4
			    OR parent_relation IS DISTINCT FROM $5)
		`, familyID, input.Background, input.ChildNickname, input.ParentName, input.ParentRelation)
	} else {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO familyup.profiles
				(family_id, age_years, age_as_of, background, age_kind, birth_month, child_nickname, parent_name, parent_relation)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (family_id) DO UPDATE SET age_years = EXCLUDED.age_years,
				age_as_of = EXCLUDED.age_as_of, background = EXCLUDED.background,
				age_kind = EXCLUDED.age_kind, birth_month = EXCLUDED.birth_month,
				child_nickname = EXCLUDED.child_nickname, parent_name = EXCLUDED.parent_name,
				parent_relation = EXCLUDED.parent_relation,
				revision = familyup.profiles.revision + 1
			WHERE profiles.background IS DISTINCT FROM EXCLUDED.background
			   OR profiles.child_nickname IS DISTINCT FROM EXCLUDED.child_nickname
			   OR profiles.parent_name IS DISTINCT FROM EXCLUDED.parent_name
			   OR profiles.parent_relation IS DISTINCT FROM EXCLUDED.parent_relation
			   OR profiles.age_kind IS DISTINCT FROM EXCLUDED.age_kind
			   OR profiles.birth_month IS DISTINCT FROM EXCLUDED.birth_month
			   OR (EXCLUDED.age_kind <> 'birth_month' AND
			       (profiles.age_years, profiles.age_as_of) IS DISTINCT FROM (EXCLUDED.age_years, EXCLUDED.age_as_of))
		`, familyID, reported, today, input.Background, input.AgeKind, birth, input.ChildNickname, input.ParentName, input.ParentRelation)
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
