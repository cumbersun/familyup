package family

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/cumbersun/familyup/apps/backend/internal/knowledge"
	"github.com/cumbersun/familyup/apps/backend/internal/llm"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

const diaryAnalysisSystemPrompt = "你是面向中国 3–6 岁儿童家长的成长记录观察助手。请基于家长记录的日记原文，用温和、简短的中文总结可观察到的孩子表现与情绪线索，并给出 1 个可在日常尝试的小步骤。区分家长报告与观察推断，不编造医学诊断或研究结论。"

type diaryAnalysis struct {
	Epoch            int64             `json:"invalidationEpoch"`
	SafetyState      string            `json:"safetyState"`
	Risk             string            `json:"risk"`
	Delivery         string            `json:"delivery"`
	OutputChecked    bool              `json:"outputChecked,omitempty"`
	State            string            `json:"state"`
	Code             string            `json:"code,omitempty"`
	Revision         int64             `json:"revision"`
	Observation      string            `json:"observation,omitempty"`
	Notice           string            `json:"notice,omitempty"`
	ScienceCitations []scienceCitation `json:"scienceCitations,omitempty"`
	KnowledgeVersion string            `json:"knowledgeVersion,omitempty"`
}

func diaryWithEpoch(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID string) (sourceRecord, int64, bool) {
	id := pathvar.Vars(r)["id"]
	if !sourceID.MatchString(id) {
		profileError(w, r, http.StatusNotFound, "diary_not_found")
		return sourceRecord{}, 0, false
	}
	ctx := r.Context()
	record, err := readSource(tx.QueryRowContext(ctx, sourceFields+effectiveSourceFilter+
		" AND s.id = $2 AND s.kind = 'diary' AND s.current_revision = r.revision", familyID, id))
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusNotFound, "diary_not_found")
		return sourceRecord{}, 0, false
	}
	var epoch int64
	if err != nil || tx.QueryRowContext(ctx, "SELECT invalidation_epoch FROM familyup.families WHERE id = $1", familyID).Scan(&epoch) != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return sourceRecord{}, 0, false
	}
	return record, epoch, true
}

func currentDiaryAnalysis(ctx context.Context, tx *sql.Tx, familyID string, record sourceRecord, epoch int64) (diaryAnalysis, error) {
	result := diaryAnalysis{State: "idle", Revision: record.Revision}
	var state string
	var encoded []byte
	err := tx.QueryRowContext(ctx, `
		SELECT j.status, a.result FROM familyup.diary_analyses a
		JOIN familyup.jobs j ON j.family_id = a.family_id AND j.id = a.job_id
		WHERE a.family_id = $1 AND a.source_id = $2 AND a.source_revision = $3 AND a.epoch = $4
		ORDER BY a.position DESC LIMIT 1
	`, familyID, record.ID, record.Revision, epoch).Scan(&state, &encoded)
	switch {
	case err == nil:
		result.State = state
		if len(encoded) != 0 {
			if err := json.Unmarshal(encoded, &result); err != nil {
				return result, err
			}
		}
	case !errors.Is(err, sql.ErrNoRows):
		return result, err
	}
	result.Epoch = epoch
	result.SafetyState, result.Risk, result.Delivery = "unchecked", "unknown", "withheld"
	err = tx.QueryRowContext(ctx, `
		SELECT state, risk FROM familyup.diary_safety_checks
		WHERE family_id = $1 AND source_id = $2 AND source_revision = $3 AND epoch = $4
	`, familyID, record.ID, record.Revision, epoch).Scan(&result.SafetyState, &result.Risk)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return result, err
	}
	canRelease := result.State == "completed" && result.SafetyState == "completed" &&
		result.Risk == "allowed" && result.OutputChecked && strings.TrimSpace(result.Observation) != ""
	result.OutputChecked = false
	if canRelease {
		result.Delivery = "available"
	} else {
		result.Observation, result.KnowledgeVersion = "", ""
		result.ScienceCitations = nil
		if result.Code != "feature_coming_soon" {
			result.Notice = ""
		}
	}
	return result, nil
}

func diaryAnalysisStatus(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	// Serialize publication with correction, withdrawal and safety result updates.
	ctx := r.Context()
	var familyStatus string
	if err := tx.QueryRowContext(ctx, "SELECT status FROM familyup.families WHERE id = $1 FOR SHARE", familyID).Scan(&familyStatus); err != nil {
		writeAdvisor(w, r, tx, nil, err)
		return
	}
	var ready bool
	err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT FROM familyup.consents
		  WHERE family_id = $1 AND policy_version = $2 AND revoked_at IS NULL)
	`, familyID, policyVersion).Scan(&ready)
	if err != nil {
		writeAdvisor(w, r, tx, nil, err)
		return
	}
	if familyStatus != "active" || !ready {
		profileError(w, r, http.StatusForbidden, "setup_required")
		return
	}
	record, epoch, ok := diaryWithEpoch(w, r, tx, familyID)
	if !ok {
		return
	}
	result, err := currentDiaryAnalysis(r.Context(), tx, familyID, record, epoch)
	writeAdvisor(w, r, tx, result, err)
}

func enqueueDiaryAnalysis(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	key := r.Header.Get("Idempotency-Key")
	if !sourceKey.MatchString(key) {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	ctx := r.Context()
	record, epoch, ok := diaryWithEpoch(w, r, tx, familyID)
	if !ok {
		return
	}
	result, err := currentDiaryAnalysis(ctx, tx, familyID, record, epoch)
	if err != nil || result.State == "pending" || result.State == "running" {
		writeAdvisor(w, r, tx, result, err)
		return
	}
	encoded, err := json.Marshal(struct {
		ID       string `json:"sourceId"`
		Revision int64  `json:"revision"`
	}{record.ID, record.Revision})
	if err != nil {
		writeAdvisor(w, r, tx, result, err)
		return
	}
	key = record.ID + ":" + strconv.FormatInt(record.Revision, 10) + ":" + strconv.FormatInt(epoch, 10) + ":" + key
	job, err := (Queue{}).Enqueue(ctx, tx, familyID, "analyze_diary", key, encoded)
	if err == nil {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO familyup.diary_analyses (family_id, job_id, source_id, source_revision, epoch)
			VALUES ($1, $2, $3, $4, $5) ON CONFLICT (job_id) DO NOTHING
		`, familyID, job.ID, record.ID, record.Revision, epoch)
	}
	if err == nil {
		result, err = currentDiaryAnalysis(ctx, tx, familyID, record, epoch)
	}
	writeAdvisor(w, r, tx, result, err)
}

func openDiaryConversation(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	record, _, ok := diaryWithEpoch(w, r, tx, familyID)
	if !ok {
		return
	}
	item := advisorConversation{Title: "日记延续对话"}
	key := "/diary/" + record.ID + "/" + strconv.FormatInt(record.Revision, 10)
	err := tx.QueryRowContext(r.Context(), `
		INSERT INTO familyup.conversations (family_id, request_key, diary_source_id, diary_revision)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (family_id, diary_source_id, diary_revision) DO UPDATE SET diary_revision = EXCLUDED.diary_revision
		RETURNING id, position::text
	`, familyID, key, record.ID, record.Revision).Scan(&item.ID, &item.Cursor)
	writeAdvisor(w, r, tx, item, err)
}

func AnalyzeDiary(ctx context.Context, db *sql.DB, claim Claim, provider llm.Provider) error {
	return AnalyzeDiaryWithKnowledge(ctx, db, claim, provider, defaultKnowledgeLibrary())
}

func AnalyzeDiaryWithKnowledge(ctx context.Context, db *sql.DB, claim Claim, provider llm.Provider, library *knowledge.Library) error {
	var record sourceRecord
	var epoch int64
	var userID string
	err := db.QueryRowContext(ctx, `
		SELECT a.source_id, a.source_revision, a.epoch, r.body, f.owner_id
		FROM familyup.diary_analyses a
		JOIN familyup.families f ON f.id = a.family_id AND f.status = 'active' AND f.invalidation_epoch = a.epoch
		JOIN familyup.sources s ON s.family_id = a.family_id AND s.id = a.source_id
		    AND s.status = 'active' AND s.kind = 'diary' AND s.current_revision = a.source_revision
		JOIN familyup.source_revisions r ON r.family_id = s.family_id AND r.source_id = s.id AND r.revision = s.current_revision
		WHERE a.family_id = $1 AND a.job_id = $2
	`, claim.FamilyID, claim.ID).Scan(&record.ID, &record.Revision, &epoch, &record.Text, &userID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrStaleSource
	}
	if err != nil {
		return err
	}
	record.Entry = "diary"
	result := diaryAnalysis{State: "failed", Revision: record.Revision}
	if risk := checkInputRisk(record.Text); risk != "" {
		result.State = "completed"
		result.Code = risk
		result.Notice = safetyNotice(risk)
	} else if provider == nil {
		result.Code = "feature_coming_soon"
		result.Notice = safetyNotice("feature_coming_soon")
	} else {
		var science scienceOutcome
		if needsScienceSearch(record.Text) {
			state, err := readProfile(ctx, db, userID)
			if err != nil {
				return err
			}
			if age, precise := state.Profile.exactGuidanceAge(); precise {
				science = retrieveScience(ctx, library, age, record.Text, provider)
			} else {
				science = scienceOutcome{Degraded: true, Notice: safetyNotice("science_no_match")}
			}
		}
		result.KnowledgeVersion = science.KnowledgeVersion
		if science.Degraded {
			result.State = "completed"
			result.Observation = scienceFallback
			result.Notice = science.Notice
			result.OutputChecked = true
		} else {
			resp, genErr := provider.Generate(ctx, llm.Request{
				SystemPrompt:  diaryAnalysisSystemPrompt + science.Grounding,
				Messages:      []llm.Message{{Role: llm.RoleUser, Content: record.Text}},
				PromptVersion: "diary-analysis-v1",
				MaxTokens:     384,
			})
			switch {
			case genErr != nil:
				result.Code = "generation_unavailable"
				result.Notice = safetyNotice("generation_unavailable")
			case !validModelOutput(resp):
				result.Code = "output_unverified"
				result.Notice = safetyNotice("output_unverified")
			default:
				result.State = "completed"
				result.Observation = strings.TrimSpace(resp.Content)
				result.OutputChecked = true
				result.ScienceCitations = science.Citations
			}
		}
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return err
	}
	return CommitWithCheck(ctx, db, CommitCheck{
		FamilyID: claim.FamilyID, ExpectedEpoch: &epoch, Claim: &claim,
		Sources: []SourceRef{{SourceID: record.ID, Revision: record.Revision}},
	}, func(tx *sql.Tx) error {
		var granted bool
		err := tx.QueryRowContext(ctx, `
			SELECT EXISTS (SELECT FROM familyup.consents WHERE family_id = $1 AND policy_version = $2 AND revoked_at IS NULL)
		`, claim.FamilyID, policyVersion).Scan(&granted)
		if err != nil {
			return err
		}
		if !granted {
			return ErrFamilyInactive
		}
		_, err = tx.ExecContext(ctx, "UPDATE familyup.diary_analyses SET result = $3 WHERE family_id = $1 AND job_id = $2",
			claim.FamilyID, claim.ID, encoded)
		return err
	})
}
