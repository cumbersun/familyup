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
	SchemaVersion int              `json:"schemaVersion"`
	Epoch         int64            `json:"invalidationEpoch"`
	InputSeq      int64            `json:"inputSeq"`
	Markdown      string           `json:"markdown"`
	Manifest      []cognitionBlock `json:"manifest"`
}

func cognitionPreview(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	document, err := buildCognition(r.Context(), tx, familyID)
	if err != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(r.Context(), w, http.StatusOK, document)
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
			WHERE e.family_id = f.id AND original.possible_duplicate_of IS NULL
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
		default:
			doc.WriteString("- 家长报告的观察：")
		}
		doc.WriteString(markdownLiteral.Replace(block.Text) + "\n")
	}
	return doc.String()
}
