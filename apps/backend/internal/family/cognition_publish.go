package family

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"time"
)

var (
	errCognitionBaseline = errors.New("cognition baseline changed")
	errCognitionMapping  = errors.New("cognition block mapping is not supported")
)

func ScheduleCognition(ctx context.Context, db *sql.DB, now time.Time) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO familyup.jobs (family_id, type, dedupe_key, payload)
		SELECT f.id, 'organize_cognition',
		       'daily:' || (($1::timestamptz AT TIME ZONE f.timezone - interval '3 hours')::date)::text,
		       '{}'::jsonb
		FROM familyup.families f
		WHERE f.status = 'active' AND f.input_seq > f.processed_input_seq
		  AND EXISTS (SELECT FROM familyup.consents c WHERE c.family_id = f.id
		              AND c.policy_version = $2 AND c.revoked_at IS NULL)
		ON CONFLICT (family_id, type, dedupe_key) DO NOTHING
	`, now, policyVersion)
	return err
}

type cognitionCandidate struct {
	Document        cognitionDocument
	Base, Watermark int64
}

func captureCognition(ctx context.Context, db *sql.DB, familyID string) (cognitionCandidate, error) {
	var candidate cognitionCandidate
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return candidate, err
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, `
		SELECT current_cognition_version, processed_input_seq FROM familyup.families f
		WHERE id = $1 AND status = 'active'
		  AND EXISTS (SELECT FROM familyup.consents c WHERE c.family_id = f.id
		              AND c.policy_version = $2 AND c.revoked_at IS NULL)
	`, familyID, policyVersion).Scan(&candidate.Base, &candidate.Watermark)
	if errors.Is(err, sql.ErrNoRows) {
		return candidate, ErrFamilyInactive
	}
	if err != nil {
		return candidate, err
	}
	candidate.Document, err = buildCognition(ctx, tx, familyID)
	if err != nil {
		return candidate, err
	}
	return candidate, tx.Commit()
}

func OrganizeCognition(ctx context.Context, db *sql.DB, claim Claim) error {
	candidate, err := captureCognition(ctx, db, claim.FamilyID)
	if err != nil {
		return err
	}
	return publishCognition(ctx, db, claim, candidate)
}

func publishCognition(ctx context.Context, db *sql.DB, claim Claim, candidate cognitionCandidate) error {
	doc := candidate.Document
	var refs []SourceRef
	seen := make(map[SourceRef]bool)
	for _, block := range doc.Manifest {
		for _, source := range block.Sources {
			ref := SourceRef{SourceID: source.ID, Revision: source.Revision}
			if !seen[ref] {
				refs = append(refs, ref)
				seen[ref] = true
			}
		}
	}
	return CommitWithCheck(ctx, db, CommitCheck{
		FamilyID: claim.FamilyID, ExpectedEpoch: &doc.Epoch, Claim: &claim, Sources: refs,
	}, func(tx *sql.Tx) error {
		var head, watermark, inputSeq int64
		var granted bool
		err := tx.QueryRowContext(ctx, `
			SELECT current_cognition_version, processed_input_seq, input_seq,
			       EXISTS (SELECT FROM familyup.consents c WHERE c.family_id = f.id
			               AND c.policy_version = $2 AND c.revoked_at IS NULL)
			FROM familyup.families f WHERE id = $1
		`, claim.FamilyID, policyVersion).Scan(&head, &watermark, &inputSeq, &granted)
		if err != nil {
			return err
		}
		if !granted {
			return ErrFamilyInactive
		}
		if head != candidate.Base || watermark != candidate.Watermark || doc.InputSeq < watermark || doc.InputSeq > inputSeq {
			return errCognitionBaseline
		}
		if doc.InputSeq == watermark {
			return nil
		}

		previous := make([]cognitionBlock, 0)
		if head != 0 {
			var manifest []byte
			err := tx.QueryRowContext(ctx, `
				SELECT manifest FROM familyup.cognition_versions WHERE family_id = $1 AND version = $2
			`, claim.FamilyID, head).Scan(&manifest)
			if err != nil {
				return err
			}
			if err := json.Unmarshal(manifest, &previous); err != nil {
				return err
			}
		}
		if err := verifyCognitionMapping(ctx, tx, claim.FamilyID, previous, doc.Manifest); err != nil {
			return err
		}
		if !reflect.DeepEqual(previous, doc.Manifest) {
			encoded, err := json.Marshal(doc.Manifest)
			if err != nil {
				return err
			}
			head++
			_, err = tx.ExecContext(ctx, `
				INSERT INTO familyup.cognition_versions (family_id, version, schema_version, watermark, built_epoch, markdown, manifest)
				VALUES ($1, $2, $3, $4, $5, $6, $7)
			`, claim.FamilyID, head, doc.SchemaVersion, doc.InputSeq, doc.Epoch, renderCognition(doc.Manifest), encoded)
			if err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, `
			UPDATE familyup.families SET current_cognition_version = $2, processed_input_seq = $3 WHERE id = $1
		`, claim.FamilyID, head, doc.InputSeq)
		return err
	})
}

func verifyCognitionMapping(ctx context.Context, tx *sql.Tx, familyID string, previous, next []cognitionBlock) error {
	// This organizer only supports one stable block per event. Reject speculative splits and merges.
	nextByID := make(map[string]cognitionBlock, len(next))
	for _, block := range next {
		if !sourceID.MatchString(block.ID) || block.ID != block.EventID || len(block.Sources) == 0 {
			return errCognitionMapping
		}
		if _, exists := nextByID[block.ID]; exists {
			return errCognitionMapping
		}
		nextByID[block.ID] = block
	}
	for _, old := range previous {
		current, present := nextByID[old.ID]
		if present {
			if current.EventID != old.EventID || current.Kind != old.Kind || current.Text != old.Text {
				return errCognitionMapping
			}
			continue
		}
		var stillEffective bool
		err := tx.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT FROM familyup.effective_growth_events e WHERE e.family_id = $1 AND e.id = $2
				AND NOT EXISTS (SELECT FROM familyup.cognition_suppressed_events s WHERE s.family_id = e.family_id AND s.event_id = e.id)
			)
		`, familyID, old.EventID).Scan(&stillEffective)
		if err != nil {
			return err
		}
		if stillEffective {
			return errCognitionMapping
		}
	}
	return nil
}
