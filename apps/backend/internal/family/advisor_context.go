package family

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/cumbersun/familyup/apps/backend/internal/llm"
)

const advisorContextBudget = 2400

const advisorCorrectionFilter = `
	AND NOT EXISTS (
		SELECT FROM familyup.correction_anchors anchor JOIN familyup.cognition_corrections c
			ON c.family_id = anchor.family_id AND c.source_id = anchor.correction_source_id
		WHERE anchor.family_id = s.family_id AND anchor.source_id = s.id AND anchor.source_revision = r.revision
			AND c.active AND c.kind = 'fact'
	)
`

type advisorContextBlock struct {
	Text    string
	Sources []SourceRef
}

func advisorContext(ctx context.Context, tx *sql.Tx, familyID string, current sourceRecord, history []advisorContextBlock) ([]advisorContextBlock, error) {
	doc, err := buildCognition(ctx, tx, familyID)
	if err != nil {
		return nil, err
	}
	var encoded []byte
	err = tx.QueryRowContext(ctx, `
		SELECT coalesce(v.manifest, '[]'::jsonb) FROM familyup.families f
		LEFT JOIN familyup.cognition_versions v ON v.family_id = f.id AND v.version = f.current_cognition_version
		WHERE f.id = $1 AND f.status = 'active'
	`, familyID).Scan(&encoded)
	if err != nil {
		return nil, err
	}
	var manifest []cognitionBlock
	if err := json.Unmarshal(encoded, &manifest); err != nil {
		return nil, err
	}
	candidates := make([]advisorContextBlock, 0)
	linked, err := linkedAdvisorDiary(ctx, tx, familyID, current.ID)
	if err != nil {
		return nil, err
	}
	if len(linked.Sources) != 0 {
		candidates = append(candidates, linked)
	}
	for _, block := range effectivePublishedBlocks(manifest, doc.Manifest) {
		if !relatedAdvisorText(current.Text, block.Text) {
			continue
		}
		candidate := advisorContextBlock{Text: "家庭记录：" + block.Text}
		if strings.HasPrefix(block.Kind, "correction_") {
			candidate.Text = "家长更正：" + block.Text
		}
		for _, ref := range block.Sources {
			candidate.Sources = append(candidate.Sources, SourceRef{SourceID: ref.ID, Revision: ref.Revision})
		}
		candidates = append(candidates, candidate)
	}
	rows, err := tx.QueryContext(ctx, "SELECT "+sourceProjection+sourceFrom+effectiveSourceFilter+advisorCorrectionFilter+`
		AND s.id <> $2 AND r.revision = s.current_revision
		AND (r.saved_at AT TIME ZONE (SELECT timezone FROM familyup.families WHERE id = $1))::date =
		    (now() AT TIME ZONE (SELECT timezone FROM familyup.families WHERE id = $1))::date
		ORDER BY r.input_seq DESC LIMIT 32
	`, familyID, current.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		record, err := scanSource(rows)
		if err != nil {
			return nil, err
		}
		if sharesAdvisorTopic(current.Text, record.Text) {
			candidates = append(candidates, advisorContextBlock{
				Text:    "家长原文：" + record.Text,
				Sources: []SourceRef{{SourceID: record.ID, Revision: record.Revision}},
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	seen := map[string]bool{current.ID: true}
	for _, old := range history {
		for _, ref := range old.Sources {
			seen[ref.SourceID] = true
		}
	}
	var result []advisorContextBlock
	remaining := advisorContextBudget
	for _, block := range candidates {
		cost := utf8.RuneCountInString(block.Text)
		if cost > remaining {
			continue
		}
		fresh := true
		for _, ref := range block.Sources {
			if seen[ref.SourceID] {
				fresh = false
			}
		}
		if !fresh {
			continue
		}
		result = append(result, block)
		remaining -= cost
		for _, ref := range block.Sources {
			seen[ref.SourceID] = true
		}
	}
	return result, nil
}

func sharesAdvisorTopic(question, record string) bool {
	for _, term := range []string{"穿衣", "睡觉", "睡眠", "催促", "陌生", "同伴", "分离", "阅读", "规则", "进食", "入园", "情绪"} {
		if strings.Contains(question, term) && strings.Contains(record, term) {
			return true
		}
	}
	return false
}

func relatedAdvisorText(question, record string) bool {
	if sharesAdvisorTopic(question, record) {
		return true
	}
	text := []rune(question)
	matches := make(map[string]bool)
	for i := 1; i < len(text); i++ {
		pair := string(text[i-1 : i+1])
		switch pair {
		case "孩子", "今天", "昨天", "我们", "我的", "可以", "怎么", "什么", "一下", "还有":
			continue
		}
		if strings.Contains(record, pair) {
			matches[pair] = true
		}
	}
	return len(matches) >= 3
}

func advisorModelInput(contextBlocks, history []advisorContextBlock) ([]llm.Message, []SourceRef) {
	messages := make([]llm.Message, 0, len(contextBlocks)+len(history))
	var refs []SourceRef
	for _, group := range [][]advisorContextBlock{contextBlocks, history} {
		for _, block := range group {
			messages = append(messages, llm.Message{Role: llm.RoleUser, Content: block.Text})
			refs = append(refs, block.Sources...)
		}
	}
	return messages, refs
}

func linkedAdvisorDiary(ctx context.Context, tx *sql.Tx, familyID, messageID string) (advisorContextBlock, error) {
	var block advisorContextBlock
	var ref SourceRef
	err := tx.QueryRowContext(ctx, `
		SELECT s.id, r.revision, r.body FROM familyup.advisor_messages m
		JOIN familyup.conversations c ON c.family_id = m.family_id AND c.id = m.conversation_id
		JOIN familyup.sources s ON s.family_id = c.family_id AND s.id = c.diary_source_id
		    AND s.status = 'active' AND s.kind = 'diary' AND s.current_revision = c.diary_revision
		JOIN familyup.source_revisions r ON r.family_id = s.family_id AND r.source_id = s.id AND r.revision = s.current_revision
		WHERE m.family_id = $1 AND m.source_id = $2
	`+effectiveSourceFilter+advisorCorrectionFilter, familyID, messageID).Scan(&ref.SourceID, &ref.Revision, &block.Text)
	if errors.Is(err, sql.ErrNoRows) {
		return block, nil
	}
	if err != nil {
		return block, err
	}
	block.Text = "家长原文：" + block.Text
	block.Sources = []SourceRef{ref}
	return block, nil
}
