package family

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/zeromicro/go-zero/rest/httpx"
)

const cognitionSchemaVersion = 1

type cognitionSource struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
}

type cognitionBlock struct {
	ID      string            `json:"id"`
	EventID string            `json:"eventId"`
	Kind    string            `json:"kind"`
	Text    string            `json:"text"`
	Domains []string          `json:"domains"`
	Sources []cognitionSource `json:"sources"`
}

type cognitionDocument struct {
	Version       int64            `json:"version"`
	SchemaVersion int              `json:"schemaVersion"`
	Epoch         int64            `json:"invalidationEpoch"`
	InputSeq      int64            `json:"inputSeq"`
	Markdown      string           `json:"markdown"`
	Manifest      []cognitionBlock `json:"manifest"`
}

func readCognition(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	ctx := r.Context()
	var version int64
	var published []byte
	err := tx.QueryRowContext(ctx, `
		SELECT f.current_cognition_version, coalesce(v.manifest, '[]'::jsonb)
		FROM familyup.families f
		LEFT JOIN familyup.cognition_versions v ON v.family_id = f.id AND v.version = f.current_cognition_version
		WHERE f.id = $1 AND f.status = 'active'
	`, familyID).Scan(&version, &published)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	doc, err := buildCognition(ctx, tx, familyID)
	var previous []cognitionBlock
	if err != nil || json.Unmarshal(published, &previous) != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	doc.Version = version
	doc.Manifest = effectivePublishedBlocks(previous, doc.Manifest)
	doc.Markdown = renderCognition(doc.Manifest)
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, doc)
}

func effectivePublishedBlocks(published, current []cognitionBlock) []cognitionBlock {
	currentRefs := make(map[string]map[cognitionSource]bool, len(current))
	for _, block := range current {
		refs := make(map[cognitionSource]bool, len(block.Sources))
		for _, ref := range block.Sources {
			refs[ref] = true
		}
		currentRefs[block.ID] = refs
	}
	result := make([]cognitionBlock, 0, len(published))
	for _, block := range published {
		if strings.HasPrefix(block.Kind, "correction_") {
			continue
		}
		refs := currentRefs[block.ID]
		var effective []cognitionSource
		for _, ref := range block.Sources {
			if refs[ref] {
				effective = append(effective, ref)
			}
		}
		if len(effective) != 0 {
			block.Sources = effective
			result = append(result, block)
		}
	}
	for _, block := range current {
		if strings.HasPrefix(block.Kind, "correction_") {
			result = append(result, block)
		}
	}
	return result
}

func buildCognition(ctx context.Context, tx *sql.Tx, familyID string) (cognitionDocument, error) {
	doc := cognitionDocument{SchemaVersion: cognitionSchemaVersion}
	var manifest []byte
	err := tx.QueryRowContext(ctx, `
		SELECT f.invalidation_epoch, f.input_seq, coalesce(jsonb_agg(block.item ORDER BY block.created_at, block.id)
			FILTER (WHERE block.id IS NOT NULL), '[]'::jsonb)
		FROM familyup.families f
		LEFT JOIN LATERAL (
			SELECT e.id, e.created_at, jsonb_build_object(
				'id', e.id, 'eventId', e.id, 'kind', e.kind, 'text', e.description,
				'domains', e.domains, 'sources', refs.items
			) AS item
			FROM familyup.effective_growth_events e
			JOIN familyup.growth_events original ON original.family_id = e.family_id AND original.id = e.id
			JOIN LATERAL (
				SELECT jsonb_agg(jsonb_build_object('id', src.id, 'revision', src.current_revision)
					ORDER BY src.id) AS items
				FROM (
					SELECT DISTINCT s.id, s.current_revision
					FROM familyup.event_sources ref
					JOIN familyup.sources s ON s.family_id = ref.family_id AND s.id = ref.source_id
						AND s.status = 'active' AND s.current_revision = ref.source_revision
					WHERE ref.family_id = e.family_id AND ref.event_id = e.id
					  AND NOT EXISTS (
						SELECT FROM familyup.invalidations inv WHERE inv.family_id = s.family_id
						AND inv.target_kind = 'source' AND inv.target_id = s.id
						AND (inv.target_revision IS NULL OR inv.target_revision = s.current_revision)
					  )
				) src
			) refs ON refs.items IS NOT NULL
			WHERE e.family_id = f.id
			  AND NOT EXISTS (
			      SELECT FROM familyup.effective_growth_events canonical
			      WHERE canonical.family_id = e.family_id
			        AND canonical.id = original.possible_duplicate_of
			        AND canonical.description = e.description
			  )
			  AND NOT EXISTS (SELECT FROM familyup.cognition_suppressed_events suppressed
			                  WHERE suppressed.family_id = e.family_id AND suppressed.event_id = e.id)
			UNION ALL
			SELECT c.source_id, r.saved_at, jsonb_build_object(
				'id', c.source_id, 'eventId', c.source_id, 'kind', 'correction_' || c.kind, 'text', r.body,
				'domains', '[]'::jsonb, 'sources', jsonb_build_array(jsonb_build_object('id', s.id, 'revision', r.revision))
			)
			FROM familyup.cognition_corrections c
			JOIN familyup.sources s ON s.family_id = c.family_id AND s.id = c.source_id AND s.status = 'active'
			JOIN familyup.source_revisions r ON r.family_id = s.family_id AND r.source_id = s.id AND r.revision = s.current_revision
			WHERE c.family_id = f.id AND c.active
		) block ON true
		WHERE f.id = $1 AND f.status = 'active'
		GROUP BY f.id
	`, familyID).Scan(&doc.Epoch, &doc.InputSeq, &manifest)
	if err != nil {
		return doc, err
	}
	if err := json.Unmarshal(manifest, &doc.Manifest); err != nil {
		return doc, err
	}
	doc.Markdown = renderCognition(doc.Manifest)
	return doc, nil
}

var markdownLiteral = strings.NewReplacer(
	"&", "&amp;", "<", "&lt;", ">", "&gt;", "\\", "\\\\",
	"*", "\\*", "_", "\\_", "[", "\\[", "]", "\\]", "`", "\\`",
	"\n", " ", "\r", " ",
)

func renderCognition(blocks []cognitionBlock) string {
	var doc strings.Builder
	doc.WriteString("# 家庭成长记录\n")
	if len(blocks) == 0 {
		doc.WriteString("\n暂无有来源支持的成长记录。\n")
	}
	for _, block := range blocks {
		doc.WriteString("\n<!-- block:" + block.ID + " -->\n")
		switch block.Kind {
		case "practice":
			doc.WriteString("- 家长报告的实践：")
		case "feedback":
			doc.WriteString("- 家长报告的反馈：")
		case "correction_fact":
			doc.WriteString("- 家长更正的事实报告：")
		case "correction_interpretation":
			doc.WriteString("- 家长补充的解释：")
		default:
			doc.WriteString("- 家长报告的观察：")
		}
		doc.WriteString(markdownLiteral.Replace(block.Text) + "\n")
	}
	return doc.String()
}
