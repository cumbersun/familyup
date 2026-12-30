package family

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type correctionResult struct {
	ID    string `json:"id"`
	Epoch int64  `json:"invalidationEpoch"`
}

func saveCognitionCorrection(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, userID string) {
	var input struct {
		BlockID string `json:"blockId"`
		Kind    string `json:"kind"`
		Text    string `json:"text"`
	}
	key := r.Header.Get("Idempotency-Key")
	if !sourceKey.MatchString(key) || !decodeSource(r, &input) || !sourceID.MatchString(input.BlockID) ||
		(input.Kind != "fact" && input.Kind != "interpretation") || !(sourceBody{Text: input.Text}).valid() {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	ctx := r.Context()
	var result correctionResult
	var originalBlock, originalKind, originalText string
	err := tx.QueryRowContext(ctx, `
		SELECT s.id, f.invalidation_epoch, c.target_event_id, c.kind, sr.body
		FROM familyup.sources s JOIN familyup.families f ON f.id = s.family_id
		JOIN familyup.source_revisions sr ON sr.family_id = s.family_id AND sr.source_id = s.id AND sr.revision = 1
		JOIN familyup.cognition_corrections c ON c.family_id = s.family_id AND c.source_id = s.id
		WHERE s.family_id = $1 AND s.kind = 'correction' AND s.request_key = $2
	`, familyID, key).Scan(&result.ID, &result.Epoch, &originalBlock, &originalKind, &originalText)
	switch {
	case err == nil:
		if input.BlockID != originalBlock || input.Kind != originalKind || input.Text != originalText {
			profileError(w, r, http.StatusConflict, "key_conflict")
			return
		}
		writeAdvisor(w, r, tx, result, nil)
		return
	case !errors.Is(err, sql.ErrNoRows):
		writeAdvisor(w, r, tx, result, err)
		return
	}
	var targetID string
	err = tx.QueryRowContext(ctx, `
		SELECT e.id FROM familyup.families f
		JOIN familyup.cognition_versions v ON v.family_id = f.id AND v.version = f.current_cognition_version
		JOIN familyup.effective_growth_events e ON e.family_id = f.id AND e.id = $2
		WHERE f.id = $1 AND v.manifest @> jsonb_build_array(jsonb_build_object('id', $2::uuid))
	`, familyID, input.BlockID).Scan(&targetID)
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusNotFound, "block_not_found")
		return
	}
	if err != nil {
		writeAdvisor(w, r, tx, result, err)
		return
	}

	err = tx.QueryRowContext(ctx, `
		INSERT INTO familyup.sources (family_id, reporter_id, kind, request_key, current_revision)
		VALUES ($1, $2, 'correction', $3, 1)
		ON CONFLICT (family_id, request_key) DO NOTHING RETURNING id
	`, familyID, userID, key).Scan(&result.ID)
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusConflict, "key_conflict")
		return
	}
	if err == nil {
		err = insertRevision(ctx, tx, familyID, &sourceRecord{
			ID: result.ID, Revision: 1, sourceBody: sourceBody{Text: input.Text},
		})
	}
	if err == nil {
		_, err = tx.ExecContext(ctx, `
			UPDATE familyup.cognition_corrections SET active = false
			WHERE family_id = $1 AND target_event_id = $2 AND kind = $3 AND active
		`, familyID, targetID, input.Kind)
	}
	if err == nil {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO familyup.cognition_corrections (family_id, source_id, target_event_id, kind)
			VALUES ($1, $2, $3, $4)
		`, familyID, result.ID, targetID, input.Kind)
	}
	if err == nil {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO familyup.correction_anchors (family_id, correction_source_id, source_id, source_revision, start_byte, end_byte)
			SELECT ref.family_id, $2, ref.source_id, ref.source_revision, ref.start_byte, ref.end_byte
			FROM familyup.event_sources ref
			JOIN familyup.sources s ON s.family_id = ref.family_id AND s.id = ref.source_id
				AND s.status = 'active' AND s.current_revision = ref.source_revision
			WHERE ref.family_id = $1 AND ref.event_id = $3
		`, familyID, result.ID, targetID)
	}
	if err == nil {
		result.Epoch, err = RecordInvalidation(ctx, tx, familyID, "family", familyID, nil, "corrected")
	}
	if err == nil {
		_, err = (Queue{}).Enqueue(ctx, tx, familyID, "organize_cognition", "correction:"+result.ID, json.RawMessage(`{}`))
	}
	writeAdvisor(w, r, tx, result, err)
}

func saveSupplementalObservation(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, userID string) {
	var input struct {
		sourceBody
		BlockID string `json:"blockId"`
	}
	key := r.Header.Get("Idempotency-Key")
	if !sourceKey.MatchString(key) || !decodeSource(r, &input) || !sourceID.MatchString(input.BlockID) || !input.valid() || input.Title != "" {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	ctx := r.Context()
	sourceKey := fmt.Sprintf("observation:%x", sha256.Sum256([]byte(input.BlockID+":"+key)))
	record, err := readSource(tx.QueryRowContext(ctx, sourceFields+" AND s.request_key = $2 AND r.revision = 1", familyID, sourceKey))
	switch {
	case err == nil:
		if record.Entry != "diary" || record.sourceBody != input.sourceBody {
			profileError(w, r, http.StatusConflict, "key_conflict")
			return
		}
		writeSource(w, r, tx, http.StatusOK, record, nil)
		return
	case !errors.Is(err, sql.ErrNoRows):
		writeSource(w, r, tx, http.StatusOK, record, err)
		return
	}

	var target string
	err = tx.QueryRowContext(ctx, `
		SELECT e.id FROM familyup.families f
		JOIN familyup.cognition_versions v ON v.family_id = f.id AND v.version = f.current_cognition_version
		JOIN familyup.effective_growth_events e ON e.family_id = f.id AND e.id = $2
		WHERE f.id = $1 AND v.manifest @> jsonb_build_array(jsonb_build_object('id', $2::uuid))
	`, familyID, input.BlockID).Scan(&target)
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusNotFound, "block_not_found")
		return
	}
	if err == nil {
		record, err = persistSource(ctx, tx, familyID, userID, sourceKey, sourceCreate{Entry: "diary", sourceBody: input.sourceBody})
	}
	writeSource(w, r, tx, http.StatusCreated, record, err)
}
