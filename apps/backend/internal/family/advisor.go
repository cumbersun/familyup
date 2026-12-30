package family

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cumbersun/familyup/apps/backend/internal/auth"
	"github.com/cumbersun/familyup/apps/backend/internal/knowledge"
	"github.com/cumbersun/familyup/apps/backend/internal/llm"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

const advisorPageSize = 30

type advisorConversation struct {
	ID     string `json:"id"`
	Cursor string `json:"cursor"`
	Title  string `json:"title"`
}

type advisorMessage struct {
	ID          string       `json:"id"`
	Cursor      string       `json:"cursor"`
	Text        string       `json:"text"`
	Result      safetyResult `json:"result"`
	FeedbackFor string       `json:"feedbackFor,omitempty"`
}

func AdvisorRoutes(db *sql.DB, sessions *auth.Service, provider llm.Provider) []rest.Route {
	return AdvisorRoutesWithKnowledge(db, sessions, provider, defaultKnowledgeLibrary())
}

func AdvisorRoutesWithKnowledge(db *sql.DB, sessions *auth.Service, provider llm.Provider, library *knowledge.Library) []rest.Route {
	return []rest.Route{
		{Method: http.MethodGet, Path: "/advisor/conversations", Handler: withSourceFamily(db, sessions, listAdvisorConversations)},
		{Method: http.MethodPost, Path: "/advisor/conversations", Handler: withSourceFamily(db, sessions, createAdvisorConversation)},
		{Method: http.MethodDelete, Path: "/advisor/conversations/:id", Handler: withSourceFamily(db, sessions, deleteAdvisorConversation)},
		{Method: http.MethodGet, Path: "/advisor/conversations/:id/messages", Handler: withSourceFamily(db, sessions, listAdvisorMessages)},
		{Method: http.MethodPost, Path: "/advisor/conversations/:id/messages", Handler: withSourceFamily(db, sessions, saveAdvisorMessage)},
		{Method: http.MethodPost, Path: "/advisor/messages/:id/reply", Handler: withSourceFamily(db, sessions, replyToAdvisorMessage(db, provider, library))},
		{Method: http.MethodPost, Path: "/advisor/messages/:id/reply/cancel", Handler: withSourceFamily(db, sessions, cancelAdvisorReply)},
	}
}

func advisorCursor(r *http.Request) (int64, error) {
	before := r.URL.Query().Get("before")
	if before == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(before, 10, 64)
	if err != nil || n <= 0 {
		return 0, errors.New("invalid cursor")
	}
	return n, nil
}

func listAdvisorConversations(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	before, err := advisorCursor(r)
	if err != nil {
		profileError(w, r, http.StatusBadRequest, "invalid_cursor")
		return
	}
	rows, err := tx.QueryContext(r.Context(), `
		SELECT c.id, c.position::text, coalesce(nullif(c.title, ''), (
			SELECT left(r.body, 40) FROM familyup.advisor_messages m
			JOIN familyup.sources s ON s.family_id = m.family_id AND s.id = m.source_id AND s.status = 'active'
			JOIN familyup.source_revisions r ON r.family_id = s.family_id AND r.source_id = s.id AND r.revision = s.current_revision
			WHERE m.family_id = c.family_id AND m.conversation_id = c.id
			ORDER BY m.position LIMIT 1
		), CASE WHEN c.diary_source_id IS NULL THEN '新咨询' ELSE '日记延续对话' END)
		FROM familyup.conversations c WHERE c.family_id = $1 AND ($2 = 0 OR c.position < $2)
		ORDER BY c.position DESC LIMIT $3
	`, familyID, before, advisorPageSize)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	defer rows.Close()
	result := make([]advisorConversation, 0)
	for rows.Next() {
		var item advisorConversation
		if err := rows.Scan(&item.ID, &item.Cursor, &item.Title); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		result = append(result, item)
	}
	writeAdvisor(w, r, tx, result, rows.Err())
}

func createAdvisorConversation(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	key := r.Header.Get("Idempotency-Key")
	if !sourceKey.MatchString(key) {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	var input struct {
		Title string `json:"title"`
	}
	if r.ContentLength != 0 && !decodeSource(r, &input) {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if !validRecordTitle(input.Title) {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	var item advisorConversation
	err := tx.QueryRowContext(r.Context(), `
		INSERT INTO familyup.conversations (family_id, request_key, title) VALUES ($1, $2, $3)
		ON CONFLICT (family_id, request_key) DO UPDATE SET request_key = EXCLUDED.request_key
		WHERE familyup.conversations.title = EXCLUDED.title
		RETURNING id, position::text, coalesce(nullif(title, ''), '新咨询')
	`, familyID, key, input.Title).Scan(&item.ID, &item.Cursor, &item.Title)
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusConflict, "key_conflict")
		return
	}
	writeAdvisor(w, r, tx, item, err)
}

func advisorConversationID(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID string) string {
	id := pathvar.Vars(r)["id"]
	if !sourceID.MatchString(id) {
		profileError(w, r, http.StatusNotFound, "conversation_not_found")
		return ""
	}
	var exists bool
	err := tx.QueryRowContext(r.Context(), `SELECT EXISTS (SELECT FROM familyup.conversations WHERE family_id = $1 AND id = $2)`, familyID, id).Scan(&exists)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return ""
	}
	if !exists {
		profileError(w, r, http.StatusNotFound, "conversation_not_found")
		return ""
	}
	return id
}

func listAdvisorMessages(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	id := advisorConversationID(w, r, tx, familyID)
	if id == "" {
		return
	}
	before, err := advisorCursor(r)
	if err != nil {
		profileError(w, r, http.StatusBadRequest, "invalid_cursor")
		return
	}
	rows, err := tx.QueryContext(r.Context(), `
		SELECT s.id, m.position::text, r.body, coalesce(m.feedback_for::text, ''),
			CASE WHEN a.attempt IS NULL AND EXISTS (
			         SELECT FROM familyup.advisor_attempts previous
			         WHERE previous.family_id = m.family_id AND previous.source_id = m.source_id
			           AND previous.result->>'state' = 'completed'
			     ) THEN '{"state":"invalidated"}'::jsonb
			     WHEN a.attempt IS NULL THEN '{"state":"pending"}'::jsonb
			     WHEN a.result IS NOT NULL THEN a.result
			     WHEN a.expires_at <= now() THEN '{"state":"failed","code":"generation_unavailable"}'::jsonb
			     ELSE '{"state":"generating"}'::jsonb END
		FROM familyup.advisor_messages m
		JOIN familyup.families f ON f.id = m.family_id
		JOIN familyup.sources s ON s.family_id = m.family_id AND s.id = m.source_id AND s.status = 'active'
		JOIN familyup.source_revisions r ON r.family_id = s.family_id AND r.source_id = s.id AND r.revision = s.current_revision
		LEFT JOIN LATERAL (
			SELECT attempt, expires_at, result FROM familyup.advisor_attempts
			WHERE family_id = m.family_id AND source_id = m.source_id AND revision = r.revision AND epoch = f.invalidation_epoch
			ORDER BY attempt DESC LIMIT 1
		) a ON true
		WHERE m.family_id = $1 AND m.conversation_id = $2 AND ($3 = 0 OR m.position < $3)
		ORDER BY m.position DESC LIMIT $4
	`, familyID, id, before, advisorPageSize)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	defer rows.Close()
	result := make([]advisorMessage, 0)
	for rows.Next() {
		var item advisorMessage
		var encoded []byte
		if err := rows.Scan(&item.ID, &item.Cursor, &item.Text, &item.FeedbackFor, &encoded); err != nil || json.Unmarshal(encoded, &item.Result) != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		result = append(result, item)
	}
	writeAdvisor(w, r, tx, result, rows.Err())
}

func saveAdvisorMessage(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, userID string) {
	id := advisorConversationID(w, r, tx, familyID)
	if id == "" {
		return
	}
	key := r.Header.Get("Idempotency-Key")
	var submission struct {
		sourceBody
		FeedbackFor string `json:"feedbackFor,omitempty"`
	}
	if !sourceKey.MatchString(key) || !decodeSource(r, &submission) || !submission.valid() ||
		(submission.FeedbackFor != "" && !sourceID.MatchString(submission.FeedbackFor)) {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	ctx := r.Context()
	input := sourceCreate{Entry: "advisor", sourceBody: submission.sourceBody}
	item := advisorMessage{Text: input.Text, Result: safetyResult{State: "pending"}, FeedbackFor: submission.FeedbackFor}
	var storedConversation, storedFeedback string
	var original sourceBody
	err := tx.QueryRowContext(ctx, `
		SELECT m.source_id, m.position::text, m.conversation_id, r.body,
			coalesce(r.occurred_from::text, ''), coalesce(r.occurred_to::text, ''), coalesce(m.feedback_for::text, '')
		FROM familyup.sources s
		JOIN familyup.advisor_messages m ON m.family_id = s.family_id AND m.source_id = s.id
		JOIN familyup.source_revisions r ON r.family_id = s.family_id AND r.source_id = s.id AND r.revision = 1
		WHERE s.family_id = $1 AND s.request_key = $2 AND s.status = 'active'
	`, familyID, key).Scan(&item.ID, &item.Cursor, &storedConversation, &original.Text, &original.OccurredFrom, &original.OccurredTo, &storedFeedback)
	if err == nil && (id != storedConversation || input.sourceBody != original || submission.FeedbackFor != storedFeedback) {
		profileError(w, r, http.StatusConflict, "key_conflict")
		return
	}
	if errors.Is(err, sql.ErrNoRows) {
		if submission.FeedbackFor != "" {
			var exists bool
			err := tx.QueryRowContext(ctx, `
				SELECT EXISTS (
					SELECT FROM familyup.advisor_messages m
					JOIN familyup.sources s ON s.family_id = m.family_id AND s.id = m.source_id AND s.status = 'active'
					JOIN familyup.families f ON f.id = m.family_id
					JOIN familyup.advisor_attempts a ON a.family_id = m.family_id AND a.source_id = m.source_id
						AND a.epoch = f.invalidation_epoch AND a.revision = s.current_revision
					WHERE m.family_id = $1 AND m.conversation_id = $2 AND m.source_id = $3
						AND a.result->>'state' = 'completed' AND coalesce(a.result->>'reply', '') <> ''
				)
			`, familyID, id, submission.FeedbackFor).Scan(&exists)
			if err != nil {
				writeAdvisor(w, r, tx, item, err)
				return
			}
			if !exists {
				profileError(w, r, http.StatusConflict, "feedback_target_unavailable")
				return
			}
		}
		var record sourceRecord
		record, err = persistSource(ctx, tx, familyID, userID, key, input)
		if errors.Is(err, sql.ErrNoRows) {
			profileError(w, r, http.StatusConflict, "key_conflict")
			return
		}
		if err == nil {
			item.ID = record.ID
			err = tx.QueryRowContext(ctx, `
				INSERT INTO familyup.advisor_messages (family_id, conversation_id, source_id, feedback_for)
				VALUES ($1, $2, $3, nullif($4, '')::uuid) RETURNING position::text
			`, familyID, id, item.ID, submission.FeedbackFor).Scan(&item.Cursor)
		}
	}
	writeAdvisor(w, r, tx, item, err)
}

func advisorReplySource(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID string) (sourceRecord, bool) {
	id := pathvar.Vars(r)["id"]
	if !sourceID.MatchString(id) {
		profileError(w, r, http.StatusNotFound, "message_not_found")
		return sourceRecord{}, false
	}
	record, err := readSource(tx.QueryRowContext(r.Context(), sourceFields+effectiveSourceFilter+`
		AND s.id = $2 AND r.revision = s.current_revision AND EXISTS (
			SELECT FROM familyup.advisor_messages m WHERE m.family_id = s.family_id AND m.source_id = s.id
		)
	`, familyID, id))
	switch {
	case errors.Is(err, sql.ErrNoRows):
		profileError(w, r, http.StatusNotFound, "message_not_found")
	case err != nil:
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
	default:
		return record, true
	}
	return sourceRecord{}, false
}

func cancelAdvisorReply(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	key := r.Header.Get("Idempotency-Key")
	if !sourceKey.MatchString(key) {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	record, ok := advisorReplySource(w, r, tx, familyID)
	if !ok {
		return
	}
	ctx := r.Context()
	var result []byte
	err := tx.QueryRowContext(ctx, `
		INSERT INTO familyup.advisor_attempts (family_id, source_id, request_key, revision, epoch, result)
		SELECT f.id, $2, $3, $4, f.invalidation_epoch, '{"state":"cancelled"}'::jsonb
		FROM familyup.families f
		WHERE f.id = $1 AND (
			EXISTS (SELECT FROM familyup.advisor_attempts own WHERE own.family_id = $1
			        AND own.source_id = $2 AND own.request_key = $3)
			OR NOT EXISTS (SELECT FROM familyup.advisor_attempts other WHERE other.family_id = $1
			               AND other.source_id = $2 AND other.revision = $4 AND other.epoch = f.invalidation_epoch
			               AND (other.result->>'state' = 'completed' OR (other.result IS NULL AND other.expires_at > now())))
		)
		ON CONFLICT (family_id, source_id, request_key) WHERE request_key IS NOT NULL
		DO UPDATE SET result = coalesce(advisor_attempts.result, EXCLUDED.result)
		RETURNING CASE WHEN result->>'state' = 'cancelled' THEN result ELSE '{"state":"unchanged"}'::jsonb END
	`, familyID, record.ID, key, record.Revision).Scan(&result)
	if errors.Is(err, sql.ErrNoRows) {
		result, err = []byte(`{"state":"unchanged"}`), nil
	}
	writeAdvisor(w, r, tx, json.RawMessage(result), err)
}

func replyToAdvisorMessage(db *sql.DB, provider llm.Provider, library *knowledge.Library) sourceAction {
	return func(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, userID string) {
		key := r.Header.Get("Idempotency-Key")
		if key != "" && !sourceKey.MatchString(key) {
			profileError(w, r, http.StatusBadRequest, "invalid_input")
			return
		}
		record, ok := advisorReplySource(w, r, tx, familyID)
		if !ok {
			return
		}
		ctx, id := r.Context(), record.ID
		if key != "" {
			var result []byte
			err := tx.QueryRowContext(ctx, `
				SELECT CASE
				    WHEN a.epoch <> f.invalidation_epoch OR a.revision <> $4 THEN '{"state":"invalidated"}'::jsonb
				    WHEN a.result IS NOT NULL THEN a.result
				    WHEN a.expires_at <= now() THEN '{"state":"failed","code":"generation_unavailable"}'::jsonb
				    ELSE '{"state":"generating"}'::jsonb END
				FROM familyup.advisor_attempts a JOIN familyup.families f ON f.id = a.family_id
				WHERE a.family_id = $1 AND a.source_id = $2 AND a.request_key = $3
			`, familyID, id, key, record.Revision).Scan(&result)
			if !errors.Is(err, sql.ErrNoRows) {
				writeAdvisor(w, r, tx, json.RawMessage(result), err)
				return
			}
		}
		var epoch, attempt int64
		var generating bool
		var existing []byte
		err := tx.QueryRowContext(ctx, `
			SELECT f.invalidation_epoch, coalesce(a.attempt, 0),
			       coalesce(a.result IS NULL AND a.expires_at > now(), false), a.result
			FROM familyup.families f
			LEFT JOIN LATERAL (
				SELECT attempt, expires_at, result FROM familyup.advisor_attempts
				WHERE family_id = f.id AND source_id = $2 AND revision = $3 AND epoch = f.invalidation_epoch
				ORDER BY attempt DESC LIMIT 1
			) a ON true WHERE f.id = $1
		`, familyID, id, record.Revision).Scan(&epoch, &attempt, &generating, &existing)
		if err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		if generating {
			writeAdvisor(w, r, tx, safetyResult{State: "generating"}, nil)
			return
		}
		if existing != nil {
			var result safetyResult
			if err := json.Unmarshal(existing, &result); err != nil || result.State == "completed" {
				writeAdvisor(w, r, tx, result, err)
				return
			}
		}

		profile, err := readProfile(ctx, tx, userID)
		eligible := profile.Profile != nil && profile.Profile.PersonalizedGuidanceAllowed
		var history, contextBlocks []advisorContextBlock
		if err == nil && eligible && provider != nil {
			history, err = advisorHistory(r, tx, familyID, id)
			if err == nil {
				contextBlocks, err = advisorContext(ctx, tx, familyID, record, history)
			}
		}
		if err == nil {
			err = tx.QueryRowContext(ctx, `
				INSERT INTO familyup.advisor_attempts (family_id, source_id, revision, epoch, request_key)
				VALUES ($1, $2, $3, $4, nullif($5, '')) RETURNING attempt
			`, familyID, id, record.Revision, epoch, key).Scan(&attempt)
		}
		if err != nil || tx.Commit() != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}

		finished := false
		defer func() {
			if finished {
				return
			}
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
			defer cancel()
			_, _ = db.ExecContext(cleanup, `
				UPDATE familyup.advisor_attempts
				SET result = '{"state":"failed","code":"generation_unavailable"}'::jsonb
				WHERE family_id = $1 AND source_id = $2 AND attempt = $3 AND result IS NULL
			`, familyID, id, attempt)
		}()

		generation, cancelGeneration := context.WithTimeout(ctx, 45*time.Second)
		defer cancelGeneration()
		modelMessages, contextRefs := advisorModelInput(contextBlocks, history)
		refs := append(contextRefs, SourceRef{SourceID: id, Revision: record.Revision})
		check := CommitCheck{FamilyID: familyID, ExpectedEpoch: &epoch, Sources: refs}
		if err := CommitWithCheck(ctx, db, check, func(tx *sql.Tx) error {
			return checkAdvisorConsent(ctx, tx, userID)
		}); err != nil {
			if errors.Is(err, ErrFamilyInactive) || errors.Is(err, ErrStaleEpoch) || errors.Is(err, ErrStaleSource) {
				profileError(w, r, http.StatusConflict, "source_changed")
			} else {
				profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			}
			return
		}
		var science scienceOutcome
		if provider != nil && checkInputRisk(record.Text) == "" && needsScienceSearch(record.Text) {
			if age, precise := profile.Profile.exactGuidanceAge(); precise {
				science = retrieveScience(generation, library, age, record.Text, provider)
			} else {
				science = scienceOutcome{Degraded: true, Code: "age_scope"}
			}
		}
		result := generateAdvisorReply(generation, provider, record, eligible, profile.Profile, science, modelMessages...)
		if result.Reply != "" {
			for _, block := range contextBlocks {
				for _, source := range block.Sources {
					result.ContextSources = append(result.ContextSources, cognitionSource{ID: source.SourceID, Revision: source.Revision})
				}
			}
		}
		if !eligible && result.State == "completed" && result.Code == "" {
			result.Code = "age_scope"
		}
		result.Epoch = epoch
		result.Notice = safetyNotice(result.Code)
		if result.Code == "age_scope" {
			result.Notice = "根据当前年龄资料，本次仅提供低风险通用指导。可在「我的」更新年龄。"
		}
		encoded, err := json.Marshal(result)
		if err == nil {
			err = CommitWithCheck(ctx, db, check, func(tx *sql.Tx) error {
				if err := checkAdvisorConsent(ctx, tx, userID); err != nil {
					return err
				}
				var updated int64
				return tx.QueryRowContext(ctx, `
					UPDATE familyup.advisor_attempts SET result = $4
					WHERE family_id = $1 AND source_id = $2 AND attempt = $3 AND result IS NULL AND expires_at > now()
					RETURNING attempt
				`, familyID, id, attempt, encoded).Scan(&updated)
			})
		}
		switch {
		case errors.Is(err, ErrFamilyInactive), errors.Is(err, ErrStaleEpoch), errors.Is(err, ErrStaleSource), errors.Is(err, sql.ErrNoRows):
			profileError(w, r, http.StatusConflict, "source_changed")
		case err != nil:
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		default:
			finished = true
			httpx.WriteJsonCtx(ctx, w, http.StatusOK, result)
		}
	}
}

func writeAdvisor(w http.ResponseWriter, r *http.Request, tx *sql.Tx, result any, err error) {
	if err != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(r.Context(), w, http.StatusOK, result)
}

func advisorHistory(r *http.Request, tx *sql.Tx, familyID, id string) ([]advisorContextBlock, error) {
	rows, err := tx.QueryContext(r.Context(), `
		SELECT r.body, s.id, r.revision
		FROM familyup.advisor_messages current_message
		JOIN familyup.advisor_messages m ON m.family_id = current_message.family_id
		  AND m.conversation_id = current_message.conversation_id AND m.position < current_message.position
		JOIN familyup.sources s ON s.family_id = m.family_id AND s.id = m.source_id AND s.status = 'active'
		JOIN familyup.source_revisions r ON r.family_id = s.family_id AND r.source_id = s.id AND r.revision = s.current_revision
		WHERE current_message.family_id = $1 AND current_message.source_id = $2
		AND char_length(r.body) <= 1500
		AND NOT EXISTS (
			SELECT FROM familyup.invalidations inv WHERE inv.family_id = s.family_id AND inv.target_kind = 'source'
			AND inv.target_id = s.id AND (inv.target_revision IS NULL OR inv.target_revision = r.revision)
		)
		`+advisorCorrectionFilter+`
		ORDER BY m.position DESC LIMIT 8
	`, familyID, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var history []advisorContextBlock
	remaining := 3600
	for rows.Next() {
		var block advisorContextBlock
		var ref SourceRef
		if err := rows.Scan(&block.Text, &ref.SourceID, &ref.Revision); err != nil {
			return nil, err
		}
		cost := utf8.RuneCountInString(block.Text)
		if cost <= remaining {
			block.Sources = []SourceRef{ref}
			history = append(history, block)
			remaining -= cost
		}
	}
	slices.Reverse(history)
	return history, rows.Err()
}

func checkAdvisorConsent(ctx context.Context, tx *sql.Tx, userID string) error {
	profile, err := readProfile(ctx, tx, userID)
	if err != nil {
		return err
	}
	if !profile.ConsentGranted || profile.Profile == nil {
		return ErrFamilyInactive
	}
	return nil
}
