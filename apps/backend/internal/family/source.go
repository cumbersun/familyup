package family

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cumbersun/familyup/apps/backend/internal/auth"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

var (
	sourceKey = regexp.MustCompile(`^[a-zA-Z0-9._:-]{1,128}$`)
	sourceID  = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

type sourceBody struct {
	Title        string `json:"title,omitempty"`
	Text         string `json:"text"`
	OccurredFrom string `json:"occurredFrom,omitempty"`
	OccurredTo   string `json:"occurredTo,omitempty"`
}

type sourceRecord struct {
	sourceBody
	ID         string    `json:"id"`
	ReporterID string    `json:"reporterId"`
	Entry      string    `json:"entry"`
	Revision   int64     `json:"revision"`
	SavedAt    time.Time `json:"savedAt"`
}

type sourceCreate struct {
	sourceBody
	Entry string `json:"entry"`
}

type sourceEdit struct {
	sourceBody
	Title            *string `json:"title"`
	ExpectedRevision int64   `json:"expectedRevision"`
}

type sourceAction func(http.ResponseWriter, *http.Request, *sql.Tx, string, string)

func sourceRoutes(db *sql.DB, sessions *auth.Service) []rest.Route {
	return []rest.Route{
		{Method: http.MethodGet, Path: "/diary", Handler: withSourceFamily(db, sessions, listDiary)},
		{Method: http.MethodGet, Path: "/diary/:id/analysis", Handler: withSourceFamily(db, sessions, diaryAnalysisStatus)},
		{Method: http.MethodPost, Path: "/diary/:id/analysis", Handler: withSourceFamily(db, sessions, enqueueDiaryAnalysis)},
		{Method: http.MethodPost, Path: "/diary/:id/conversation", Handler: withSourceFamily(db, sessions, openDiaryConversation)},
		{Method: http.MethodGet, Path: "/family/cognition", Handler: withSourceFamily(db, sessions, readCognition)},
		{Method: http.MethodPost, Path: "/family/cognition/corrections", Handler: withSourceFamily(db, sessions, saveCognitionCorrection)},
		{Method: http.MethodPost, Path: "/family/cognition/observations", Handler: withSourceFamily(db, sessions, saveSupplementalObservation)},
		{Method: http.MethodGet, Path: "/growth/overview", Handler: withSourceFamily(db, sessions, readGrowthOverview)},
		{Method: http.MethodGet, Path: "/growth/timeline", Handler: withSourceFamily(db, sessions, readGrowthTimeline)},
		{Method: http.MethodGet, Path: "/growth/events/:id", Handler: withSourceFamily(db, sessions, readGrowthEventDetail)},
		{Method: http.MethodPost, Path: "/growth/events/:id/observations", Handler: withSourceFamily(db, sessions, appendEventObservation)},
		{Method: http.MethodGet, Path: "/growth/plans", Handler: withSourceFamily(db, sessions, listPracticePlans)},
		{Method: http.MethodPost, Path: "/growth/plans", Handler: withSourceFamily(db, sessions, createPracticePlan)},
		{Method: http.MethodGet, Path: "/growth/plans/:id", Handler: withSourceFamily(db, sessions, getPracticePlan)},
		{Method: http.MethodPatch, Path: "/growth/plans/:id", Handler: withSourceFamily(db, sessions, updatePracticePlan)},
		{Method: http.MethodPost, Path: "/growth/plans/:id/status", Handler: withSourceFamily(db, sessions, transitionPlanStatus)},
		{Method: http.MethodPost, Path: "/growth/plans/:id/feedbacks", Handler: withSourceFamily(db, sessions, recordPlanFeedback)},
		{Method: http.MethodGet, Path: "/growth/review", Handler: withSourceFamily(db, sessions, readGrowthReview)},
		{Method: http.MethodGet, Path: "/companion/consent", Handler: withSourceFamily(db, sessions, readCompanionConsent)},
		{Method: http.MethodPut, Path: "/companion/consent", Handler: withSourceFamily(db, sessions, updateCompanionConsent)},
		{Method: http.MethodPost, Path: "/companion/sessions", Handler: withSourceFamily(db, sessions, startCompanionSession)},
		{Method: http.MethodPost, Path: "/companion/sessions/:id/transition", Handler: withSourceFamily(db, sessions, transitionCompanionSession)},
		{Method: http.MethodGet, Path: "/companion/summaries", Handler: withSourceFamily(db, sessions, listCompanionSummaries)},
		{Method: http.MethodDelete, Path: "/companion/summaries/:id", Handler: withSourceFamily(db, sessions, deleteCompanionSummary)},
		{Method: http.MethodGet, Path: "/family/members", Handler: withSourceFamily(db, sessions, listFamilyMembers)},
		{Method: http.MethodPost, Path: "/family/members/invite", Handler: withSourceFamily(db, sessions, inviteFamilyMember)},
		{Method: http.MethodPatch, Path: "/family/members/:id", Handler: withSourceFamily(db, sessions, updateFamilyMember)},
		{Method: http.MethodGet, Path: "/family/children", Handler: withSourceFamily(db, sessions, listFamilyChildren)},
		{Method: http.MethodPost, Path: "/family/children", Handler: withSourceFamily(db, sessions, createFamilyChild)},
		{Method: http.MethodPost, Path: "/family/children/:id/activate", Handler: withSourceFamily(db, sessions, activateFamilyChild)},
		{Method: http.MethodGet, Path: "/inbox/messages", Handler: withSourceFamily(db, sessions, listInboxMessages)},
		{Method: http.MethodPost, Path: "/inbox/messages/:id/read", Handler: withSourceFamily(db, sessions, markInboxMessageRead)},
		{Method: http.MethodGet, Path: "/reminders/settings", Handler: withSourceFamily(db, sessions, readReminderSettings)},
		{Method: http.MethodPut, Path: "/reminders/settings", Handler: withSourceFamily(db, sessions, updateReminderSettings)},
		{Method: http.MethodGet, Path: "/commerce/subscription", Handler: withSourceFamily(db, sessions, readCommerceSubscription)},
		{Method: http.MethodPost, Path: "/commerce/orders", Handler: withSourceFamily(db, sessions, submitCommerceOrder)},
		{Method: http.MethodPost, Path: "/commerce/subscription/cancel-renew", Handler: withSourceFamily(db, sessions, cancelSubscriptionAutoRenew)},
		{Method: http.MethodGet, Path: "/preferences", Handler: withSourceFamily(db, sessions, readUserPreferences)},
		{Method: http.MethodPut, Path: "/preferences", Handler: withSourceFamily(db, sessions, updateUserPreferences)},
		{Method: http.MethodGet, Path: "/sources", Handler: withSourceFamily(db, sessions, listSources)},
		{Method: http.MethodPost, Path: "/sources", Handler: withSourceFamily(db, sessions, createSource)},
		{Method: http.MethodGet, Path: "/sources/:id", Handler: withSourceFamily(db, sessions, getSource)},
		{Method: http.MethodPatch, Path: "/sources/:id", Handler: withSourceFamily(db, sessions, editSource)},
		{Method: http.MethodDelete, Path: "/sources/:id", Handler: withSourceFamily(db, sessions, withdrawSource)},
	}
}

func withSourceFamily(db *sql.DB, sessions *auth.Service, next sourceAction) http.HandlerFunc {
	return sessions.WithIdentity(func(w http.ResponseWriter, r *http.Request, identity auth.Identity) {
		ctx := r.Context()
		if r.Method != http.MethodGet {
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 256*1024))
			if err != nil {
				profileError(w, r, http.StatusBadRequest, "invalid_input")
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))
			r.ContentLength = int64(len(body))
		}
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		defer tx.Rollback()

		var id string
		var ready bool
		query := `
			SELECT f.id, EXISTS (
				SELECT FROM familyup.profiles p JOIN familyup.consents c ON c.family_id = p.family_id
				WHERE p.family_id = f.id AND c.policy_version = $2 AND c.revoked_at IS NULL
			)
			FROM familyup.families f WHERE f.owner_id = $1 AND f.status = 'active'`
		if r.Method != http.MethodGet {
			query += " FOR UPDATE OF f"
		}
		err = tx.QueryRowContext(ctx, query, identity.UserID, policyVersion).Scan(&id, &ready)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			profileError(w, r, http.StatusNotFound, "family_not_found")
		case err != nil:
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		case !ready:
			profileError(w, r, http.StatusForbidden, "setup_required")
		default:
			next(w, r, tx, id, identity.UserID)
		}
	})
}

func decodeSource(r *http.Request, target any) bool {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(target) == nil && decoder.Decode(new(any)) == io.EOF
}

const maxRecordTitleRunes = 120

func validRecordTitle(title string) bool {
	return !strings.ContainsRune(title, 0) && utf8.RuneCountInString(title) <= maxRecordTitleRunes
}

func (body sourceBody) valid() bool {
	if strings.TrimSpace(body.Text) == "" || utf8.RuneCountInString(body.Text) > 16000 ||
		strings.ContainsRune(body.Text, 0) || !validRecordTitle(body.Title) {
		return false
	}
	if body.OccurredFrom == "" && body.OccurredTo == "" {
		return true
	}
	from, fromErr := time.Parse(time.DateOnly, body.OccurredFrom)
	to, toErr := time.Parse(time.DateOnly, body.OccurredTo)
	return fromErr == nil && toErr == nil && from.Year() > 0 && !to.Before(from)
}

const sourceProjection = `s.id, s.reporter_id, CASE s.kind WHEN 'diary' THEN 'diary' ELSE 'advisor' END,
	       r.revision, r.body, r.title, coalesce(r.occurred_from::text, ''), coalesce(r.occurred_to::text, ''), r.saved_at`

const sourceFrom = `
	FROM familyup.sources s JOIN familyup.source_revisions r
	ON r.family_id = s.family_id AND r.source_id = s.id
	WHERE s.family_id = $1 AND s.kind IN ('message', 'diary') AND s.status = 'active'
`

const sourceFields = "SELECT " + sourceProjection + sourceFrom

const effectiveSourceFilter = `
	  AND NOT EXISTS (
	      SELECT 1 FROM familyup.invalidations inv
	      WHERE inv.family_id = s.family_id
	        AND inv.target_kind = 'source'
	        AND inv.target_id = s.id
	        AND (inv.target_revision IS NULL OR inv.target_revision = r.revision)
	  )
`

func readSource(row *sql.Row) (sourceRecord, error) {
	return scanSource(row)
}

func scanSource(row interface{ Scan(...any) error }) (sourceRecord, error) {
	var record sourceRecord
	err := row.Scan(&record.ID, &record.ReporterID, &record.Entry, &record.Revision, &record.Text, &record.Title,
		&record.OccurredFrom, &record.OccurredTo, &record.SavedAt)
	return record, err
}

func writeSource(w http.ResponseWriter, r *http.Request, tx *sql.Tx, status int, record sourceRecord, err error) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		profileError(w, r, http.StatusNotFound, "source_not_found")
	case err != nil:
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
	case tx.Commit() != nil:
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
	default:
		record.SavedAt = record.SavedAt.UTC()
		httpx.WriteJsonCtx(r.Context(), w, status, record)
	}
}

func insertRevision(ctx context.Context, tx *sql.Tx, familyID string, record *sourceRecord) error {
	return tx.QueryRowContext(ctx, `
		WITH advance AS (
			UPDATE familyup.families SET input_seq = input_seq + 1 WHERE id = $1
			RETURNING input_seq
		)
		INSERT INTO familyup.source_revisions (family_id, source_id, revision, body, occurred_from, occurred_to, input_seq, title)
		SELECT $1, $2, $3, $4, nullif($5, '')::date, nullif($6, '')::date, input_seq, $7 FROM advance
		RETURNING saved_at
	`, familyID, record.ID, record.Revision, record.Text, record.OccurredFrom, record.OccurredTo, record.Title).Scan(&record.SavedAt)
}

func extractJobType(entry string) string {
	if entry == "diary" {
		return "extract_diary"
	}
	return "extract_message"
}

func enqueueSourceExtract(ctx context.Context, tx *sql.Tx, familyID string, record sourceRecord) error {
	payload, err := json.Marshal(struct {
		SourceID string `json:"sourceId"`
		Revision int64  `json:"revision"`
	}{
		SourceID: record.ID,
		Revision: record.Revision,
	})
	if err != nil {
		return err
	}
	key := record.ID + ":" + strconv.FormatInt(record.Revision, 10)
	_, err = (Queue{}).Enqueue(ctx, tx, familyID, extractJobType(record.Entry), key, payload)
	return err
}

func createSource(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, userID string) {
	var input sourceCreate
	key := r.Header.Get("Idempotency-Key")
	if !sourceKey.MatchString(key) || !decodeSource(r, &input) ||
		(input.Entry != "advisor" && input.Entry != "diary") || (input.Entry == "advisor" && input.Title != "") {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if !input.valid() {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	ctx := r.Context()
	record, err := readSource(tx.QueryRowContext(ctx, sourceFields+" AND s.request_key = $2 AND r.revision = 1", familyID, key))
	switch {
	case err == nil:
		if record.sourceBody != input.sourceBody || record.Entry != input.Entry {
			profileError(w, r, http.StatusConflict, "key_conflict")
			return
		}
		writeSource(w, r, tx, http.StatusOK, record, nil)
		return
	case !errors.Is(err, sql.ErrNoRows):
		writeSource(w, r, tx, http.StatusOK, record, err)
		return
	}

	record, err = persistSource(ctx, tx, familyID, userID, key, input)
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusConflict, "key_conflict")
		return
	}
	writeSource(w, r, tx, http.StatusCreated, record, err)
}

func persistSource(ctx context.Context, tx *sql.Tx, familyID, userID, key string, input sourceCreate) (sourceRecord, error) {
	kind := "message"
	if input.Entry == "diary" {
		kind = "diary"
	}
	record := sourceRecord{sourceBody: input.sourceBody, Entry: input.Entry, ReporterID: userID, Revision: 1}
	err := tx.QueryRowContext(ctx, `
		INSERT INTO familyup.sources (family_id, reporter_id, kind, request_key, current_revision)
		VALUES ($1, $2, $3, $4, 1)
		ON CONFLICT (family_id, request_key) DO NOTHING RETURNING id
	`, familyID, userID, kind, key).Scan(&record.ID)
	if err == nil {
		err = insertRevision(ctx, tx, familyID, &record)
	}
	if err == nil {
		err = enqueueSourceExtract(ctx, tx, familyID, record)
	}
	return record, err
}

func listSources(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	ctx := r.Context()
	var epoch int64
	if err := tx.QueryRowContext(ctx, `SELECT invalidation_epoch FROM familyup.families WHERE id = $1`, familyID).Scan(&epoch); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	sources, err := readEffectiveSourcesTx(ctx, tx, familyID)
	if err != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, map[string]any{
		"invalidationEpoch": epoch,
		"sources":           sources,
	})
}

func getSource(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	id := pathvar.Vars(r)["id"]
	if !sourceID.MatchString(id) {
		profileError(w, r, http.StatusNotFound, "source_not_found")
		return
	}
	record, err := readSource(tx.QueryRowContext(r.Context(), sourceFields+effectiveSourceFilter+" AND s.id = $2 AND r.revision = s.current_revision", familyID, id))
	if errors.Is(err, sql.ErrNoRows) {
		err = tx.QueryRowContext(r.Context(), `
			SELECT s.id, s.reporter_id, 'correction'::text, r.revision, r.body, ''::text, ''::text, r.saved_at
			FROM familyup.sources s JOIN familyup.source_revisions r
				ON r.family_id = s.family_id AND r.source_id = s.id AND r.revision = s.current_revision
			JOIN familyup.cognition_corrections c ON c.family_id = s.family_id AND c.source_id = s.id AND c.active
			WHERE s.family_id = $1 AND s.id = $2 AND s.kind = 'correction' AND s.status = 'active'
		`, familyID, id).Scan(&record.ID, &record.ReporterID, &record.Entry, &record.Revision, &record.Text,
			&record.OccurredFrom, &record.OccurredTo, &record.SavedAt)
	}
	writeSource(w, r, tx, http.StatusOK, record, err)
}

func editSource(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	id := pathvar.Vars(r)["id"]
	if !sourceID.MatchString(id) {
		profileError(w, r, http.StatusNotFound, "source_not_found")
		return
	}
	var input sourceEdit
	if !decodeSource(r, &input) || !input.valid() || input.ExpectedRevision < 1 {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	if input.Title != nil {
		trimmed := strings.TrimSpace(*input.Title)
		if !validRecordTitle(trimmed) {
			profileError(w, r, http.StatusBadRequest, "invalid_input")
			return
		}
		input.Title = &trimmed
	}
	ctx := r.Context()
	record, err := readSource(tx.QueryRowContext(ctx, sourceFields+effectiveSourceFilter+" AND s.id = $2 AND r.revision = s.current_revision", familyID, id))
	if err != nil {
		writeSource(w, r, tx, http.StatusOK, record, err)
		return
	}
	input.sourceBody.Title = record.Title
	if input.Title != nil {
		if record.Entry != "diary" {
			profileError(w, r, http.StatusBadRequest, "invalid_input")
			return
		}
		input.sourceBody.Title = *input.Title
	}
	if record.sourceBody == input.sourceBody &&
		(input.ExpectedRevision == record.Revision || input.ExpectedRevision == record.Revision-1) {
		writeSource(w, r, tx, http.StatusOK, record, nil)
		return
	}
	if input.ExpectedRevision != record.Revision {
		profileError(w, r, http.StatusConflict, "revision_conflict")
		return
	}
	oldRevision := record.Revision
	record.sourceBody = input.sourceBody
	record.Revision++
	err = insertRevision(ctx, tx, familyID, &record)
	if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE familyup.sources SET current_revision = $3 WHERE family_id = $1 AND id = $2`,
			familyID, id, record.Revision)
	}
	if err == nil {
		_, err = RecordInvalidation(ctx, tx, familyID, "source", id, &oldRevision, "edited")
	}
	if err == nil {
		err = enqueueSourceExtract(ctx, tx, familyID, record)
	}
	writeSource(w, r, tx, http.StatusOK, record, err)
}

func withdrawSource(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	id := pathvar.Vars(r)["id"]
	if !sourceID.MatchString(id) {
		profileError(w, r, http.StatusNotFound, "source_not_found")
		return
	}
	ctx := r.Context()
	result, err := tx.ExecContext(ctx, `
		UPDATE familyup.sources
		SET status = 'withdrawn'
		WHERE family_id = $1 AND id = $2 AND kind IN ('message', 'diary') AND status = 'active'
	`, familyID, id)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	rows, err := result.RowsAffected()
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if rows == 0 {
		profileError(w, r, http.StatusNotFound, "source_not_found")
		return
	}
	if _, err := tx.ExecContext(ctx, `UPDATE familyup.families SET input_seq = input_seq + 1 WHERE id = $1`, familyID); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if _, err := RecordInvalidation(ctx, tx, familyID, "source", id, nil, "withdrawn"); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if _, err := recordDeletionAndEnqueue(ctx, tx, familyID, nil, "source", id, "manual_review_required"); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if err := tx.Commit(); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
