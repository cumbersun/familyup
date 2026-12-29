package family

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

var (
	eventSentence    = regexp.MustCompile(`[^。！？!?\n]+[。！？!?]?`)
	eventUncertain   = regexp.MustCompile(`[？?]|可能|也许|假如|如果|应该|建议|想要|可以|还没|不曾|没有|不再|会不会|怎么办|是否`)
	eventObservation = regexp.MustCompile(`孩子.{0,12}(第一次|首次).{0,8}(自己|独立).{0,8}(穿衣|穿好衣服|穿上衣服)`)
	eventPractice    = regexp.MustCompile(`(我|家长).{0,12}(试着|尝试|实际).{0,12}(少催促|减少催促|在旁等待|示范问候|共同阅读)`)
	eventFeedback    = regexp.MustCompile(`(减少催促|少催促|在旁等待)后.{0,15}孩子.{0,12}(完成|开始|尝试|自己)`)
)

type eventCandidate struct {
	subject, kind, domains string
	quote                  string
	start, end             int
}

// prototypeEvents extracts a narrow set of explicit reports for fictional testing.
func prototypeEvents(text string) []eventCandidate {
	var events []eventCandidate
	for _, span := range eventSentence.FindAllStringIndex(text, -1) {
		sentence := text[span[0]:span[1]]
		quote := strings.TrimSpace(sentence)
		if quote == "" || len(quote) > 1200 || eventUncertain.MatchString(quote) {
			continue
		}
		candidate := eventCandidate{quote: quote}
		switch {
		case eventFeedback.MatchString(quote):
			candidate.subject, candidate.kind, candidate.domains = "child", "feedback", "C03,P04"
		case eventObservation.MatchString(quote):
			candidate.subject, candidate.kind, candidate.domains = "child", "observation", "C03,C07"
		case eventPractice.MatchString(quote):
			candidate.subject, candidate.kind, candidate.domains = "parent", "practice", "P04"
		default:
			continue
		}
		candidate.start = span[0] + strings.Index(sentence, quote)
		candidate.end = candidate.start + len(quote)
		events = append(events, candidate)
	}
	return events
}

// ExtractEvents commits source-linked observations and queue completion atomically.
func ExtractEvents(ctx context.Context, db *sql.DB, claim Claim) error {
	var payload struct {
		SourceID string `json:"sourceId"`
		Revision int64  `json:"revision"`
	}
	if err := json.Unmarshal(claim.Payload, &payload); err != nil || !sourceID.MatchString(payload.SourceID) || payload.Revision < 1 {
		return errors.New("invalid event source payload")
	}
	var text, from, to string
	var epoch int64
	err := db.QueryRowContext(ctx, `
		SELECT r.body, coalesce(r.occurred_from::text, ''), coalesce(r.occurred_to::text, ''), f.invalidation_epoch
		FROM familyup.sources s
		JOIN familyup.families f ON f.id = s.family_id AND f.status = 'active'
		JOIN familyup.source_revisions r ON r.family_id = s.family_id AND r.source_id = s.id AND r.revision = s.current_revision
		WHERE s.family_id = $1 AND s.id = $2 AND s.current_revision = $3 AND s.status = 'active'
		  AND (($4 = 'extract_diary' AND s.kind = 'diary') OR ($4 = 'extract_message' AND s.kind = 'message'))
		  AND EXISTS (SELECT FROM familyup.consents c WHERE c.family_id = s.family_id AND c.policy_version = $5 AND c.revoked_at IS NULL)
	`, claim.FamilyID, payload.SourceID, payload.Revision, claim.Type, policyVersion).Scan(&text, &from, &to, &epoch)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrStaleSource
	}
	if err != nil {
		return err
	}

	events := prototypeEvents(text)
	return CommitWithCheck(ctx, db, CommitCheck{
		FamilyID: claim.FamilyID, ExpectedEpoch: &epoch, Claim: &claim,
		Sources: []SourceRef{{SourceID: payload.SourceID, Revision: payload.Revision}},
	}, func(tx *sql.Tx) error {
		var granted bool
		err := tx.QueryRowContext(ctx, `
			SELECT EXISTS (SELECT FROM familyup.consents WHERE family_id = $1 AND policy_version = $2 AND revoked_at IS NULL)
		`, claim.FamilyID, policyVersion).Scan(&granted)
		if err != nil {
			return err
		}
		if !granted {
			return ErrStaleSource
		}
		for _, event := range events {
			err := persistEvent(ctx, tx, claim.FamilyID, payload.SourceID, payload.Revision, event, from, to)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func persistEvent(ctx context.Context, tx *sql.Tx, familyID, id string, revision int64, event eventCandidate, from, to string) error {
	_, err := tx.ExecContext(ctx, `
		WITH advance AS (
			UPDATE familyup.families SET input_seq = input_seq + 1
			WHERE id = $1 AND NOT EXISTS (
			  SELECT FROM familyup.event_sources WHERE family_id = $1 AND source_id = $2
			    AND source_revision = $3 AND start_byte = $4
			) RETURNING input_seq
		), inserted AS (
			INSERT INTO familyup.growth_events (family_id, subject, kind, domains, description, occurred_from, occurred_to, input_seq)
			SELECT $1, $5, $6, string_to_array($7, ','), $8, nullif($9, '')::date, nullif($10, '')::date, input_seq
			FROM advance RETURNING id
		)
		INSERT INTO familyup.event_sources (family_id, event_id, source_id, source_revision, start_byte, end_byte)
		SELECT $1, inserted.id, $2, $3, $4, $11 FROM inserted
	`, familyID, id, revision, event.start, event.subject, event.kind, event.domains, event.quote, from, to, event.end)
	return err
}
