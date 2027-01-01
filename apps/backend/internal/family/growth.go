package family

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

type growthEventSource struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
	Entry    string `json:"entry"`
	Title    string `json:"title,omitempty"`
}

type growthEventItem struct {
	ID                  string              `json:"id"`
	Subject             string              `json:"subject"`
	Kind                string              `json:"kind"`
	Domains             []string            `json:"domains"`
	Description         string              `json:"description"`
	OccurredFrom        string              `json:"occurredFrom,omitempty"`
	OccurredTo          string              `json:"occurredTo,omitempty"`
	TimePrecision       string              `json:"timePrecision"`
	PossibleDuplicateOf string              `json:"possibleDuplicateOf,omitempty"`
	CreatedAt           time.Time           `json:"createdAt"`
	Sources             []growthEventSource `json:"sources"`
}

type growthOverviewResponse struct {
	CognitionVersion int64            `json:"cognitionVersion"`
	RecentBlocks     []cognitionBlock `json:"recentBlocks"`
	PortraitBlocks   []cognitionBlock `json:"portraitBlocks"`
	EventCount       int              `json:"eventCount"`
	UnknownTimeCount int              `json:"unknownTimeCount"`
}

type growthTimelineResponse struct {
	Domains       []string          `json:"domains"`
	KnownEvents   []growthEventItem `json:"knownEvents"`
	UnknownEvents []growthEventItem `json:"unknownEvents"`
}

const growthEventSourcesSubquery = `
	coalesce((
		SELECT jsonb_agg(jsonb_build_object(
			'id', s.id,
			'revision', s.current_revision,
			'entry', CASE s.kind WHEN 'diary' THEN 'diary' ELSE 'advisor' END,
			'title', coalesce(rev.title, '')
		) ORDER BY s.id)
		FROM (
			SELECT DISTINCT ref.source_id, ref.source_revision
			FROM familyup.event_sources ref
			WHERE ref.family_id = e.family_id AND ref.event_id = e.id
		) distinct_ref
		JOIN familyup.sources s ON s.family_id = e.family_id AND s.id = distinct_ref.source_id
			AND s.status = 'active' AND s.current_revision = distinct_ref.source_revision
		JOIN familyup.source_revisions rev ON rev.family_id = s.family_id AND rev.source_id = s.id AND rev.revision = s.current_revision
		WHERE NOT EXISTS (
			SELECT FROM familyup.invalidations inv
			WHERE inv.family_id = s.family_id AND inv.target_kind = 'source' AND inv.target_id = s.id
				AND (inv.target_revision IS NULL OR inv.target_revision = s.current_revision)
		)
	), '[]'::jsonb)::text
`

func readGrowthOverview(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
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
	if err != nil || json.Unmarshal(published, &previous) != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	// Strictly reuse published effective blocks (AT-02 / INV-13: portrait matches cognition)
	portrait := effectivePublishedBlocks(previous, doc.Manifest)

	// Exclude possible duplicates from counts (LR-01)
	var eventCount, unknownCount int
	if err := tx.QueryRowContext(ctx, `
		SELECT count(*), count(*) FILTER (WHERE e.occurred_from IS NULL)
		FROM familyup.effective_growth_events e
		JOIN familyup.growth_events orig ON orig.family_id = e.family_id AND orig.id = e.id
		WHERE e.family_id = $1 AND orig.possible_duplicate_of IS NULL
	`, familyID).Scan(&eventCount, &unknownCount); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	recent := portrait
	if len(recent) > 3 {
		recent = portrait[len(portrait)-3:]
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, growthOverviewResponse{
		CognitionVersion: version,
		RecentBlocks:     recent,
		PortraitBlocks:   portrait,
		EventCount:       eventCount,
		UnknownTimeCount: unknownCount,
	})
}

func readGrowthTimeline(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	ctx := r.Context()
	domainFilter := strings.TrimSpace(r.URL.Query().Get("domain"))
	timePrecision := strings.TrimSpace(r.URL.Query().Get("timePrecision"))
	if timePrecision == "" {
		timePrecision = "all"
	}
	if timePrecision != "all" && timePrecision != "known" && timePrecision != "unknown" {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT e.id, e.subject, e.kind, coalesce(to_json(e.domains), '[]'::json)::text,
		       e.description, e.occurred_from, e.occurred_to, orig.possible_duplicate_of, e.created_at,
		       `+growthEventSourcesSubquery+`
		FROM familyup.effective_growth_events e
		JOIN familyup.growth_events orig ON orig.family_id = e.family_id AND orig.id = e.id
		WHERE e.family_id = $1
		ORDER BY e.occurred_from DESC NULLS LAST, e.created_at DESC, e.id DESC
	`, familyID)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	defer rows.Close()

	domainSet := make(map[string]bool)
	known := make([]growthEventItem, 0)
	unknown := make([]growthEventItem, 0)

	for rows.Next() {
		var item growthEventItem
		var domainsJSON, sourcesJSON string
		var occurredFrom, occurredTo sql.NullTime
		var dupOf sql.NullString
		if err := rows.Scan(
			&item.ID, &item.Subject, &item.Kind, &domainsJSON,
			&item.Description, &occurredFrom, &occurredTo, &dupOf, &item.CreatedAt, &sourcesJSON,
		); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		_ = json.Unmarshal([]byte(domainsJSON), &item.Domains)
		_ = json.Unmarshal([]byte(sourcesJSON), &item.Sources)
		for _, d := range item.Domains {
			domainSet[d] = true
		}
		if dupOf.Valid {
			item.PossibleDuplicateOf = dupOf.String
		}
		if occurredFrom.Valid {
			item.OccurredFrom = occurredFrom.Time.Format("2006-01-02")
			if occurredTo.Valid {
				item.OccurredTo = occurredTo.Time.Format("2006-01-02")
			}
			if item.OccurredFrom == item.OccurredTo {
				item.TimePrecision = "exact"
			} else {
				item.TimePrecision = "approx"
			}
		} else {
			item.TimePrecision = "unknown"
		}

		if domainFilter != "" && domainFilter != "all" {
			matched := false
			for _, d := range item.Domains {
				if d == domainFilter {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		if item.TimePrecision == "unknown" {
			if timePrecision != "known" {
				unknown = append(unknown, item)
			}
		} else {
			if timePrecision != "unknown" {
				known = append(known, item)
			}
		}
	}
	if rows.Err() != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}

	domains := make([]string, 0, len(domainSet))
	for d := range domainSet {
		domains = append(domains, d)
	}
	sort.Strings(domains)
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, growthTimelineResponse{
		Domains:       domains,
		KnownEvents:   known,
		UnknownEvents: unknown,
	})
}

func readGrowthEventDetail(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	eventID := pathvar.Vars(r)["id"]
	if !sourceID.MatchString(eventID) {
		profileError(w, r, http.StatusNotFound, "event_not_found")
		return
	}
	ctx := r.Context()
	var item growthEventItem
	var domainsJSON, sourcesJSON string
	var occurredFrom, occurredTo sql.NullTime
	var dupOf sql.NullString
	err := tx.QueryRowContext(ctx, `
		SELECT e.id, e.subject, e.kind, coalesce(to_json(e.domains), '[]'::json)::text,
		       e.description, e.occurred_from, e.occurred_to, orig.possible_duplicate_of, e.created_at,
		       `+growthEventSourcesSubquery+`
		FROM familyup.effective_growth_events e
		JOIN familyup.growth_events orig ON orig.family_id = e.family_id AND orig.id = e.id
		WHERE e.family_id = $1 AND e.id = $2
	`, familyID, eventID).Scan(
		&item.ID, &item.Subject, &item.Kind, &domainsJSON,
		&item.Description, &occurredFrom, &occurredTo, &dupOf, &item.CreatedAt, &sourcesJSON,
	)
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusNotFound, "event_not_found")
		return
	}
	if err != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	_ = json.Unmarshal([]byte(domainsJSON), &item.Domains)
	_ = json.Unmarshal([]byte(sourcesJSON), &item.Sources)
	if dupOf.Valid {
		item.PossibleDuplicateOf = dupOf.String
	}
	if occurredFrom.Valid {
		item.OccurredFrom = occurredFrom.Time.Format("2006-01-02")
		if occurredTo.Valid {
			item.OccurredTo = occurredTo.Time.Format("2006-01-02")
		}
		if item.OccurredFrom == item.OccurredTo {
			item.TimePrecision = "exact"
		} else {
			item.TimePrecision = "approx"
		}
	} else {
		item.TimePrecision = "unknown"
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, item)
}

func appendEventObservation(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, userID string) {
	eventID := pathvar.Vars(r)["id"]
	if !sourceID.MatchString(eventID) {
		profileError(w, r, http.StatusNotFound, "event_not_found")
		return
	}
	key := r.Header.Get("Idempotency-Key")
	var input struct {
		sourceBody
		Subject string `json:"subject"`
	}
	if !sourceKey.MatchString(key) || !decodeSource(r, &input) || !input.valid() || input.Title != "" ||
		(input.Subject != "child" && input.Subject != "parent" && input.Subject != "family") {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}

	ctx := r.Context()
	reqKey := fmt.Sprintf("event-obs:%x", sha256.Sum256([]byte(eventID+":"+key)))
	record, err := readSource(tx.QueryRowContext(ctx, sourceFields+" AND s.request_key = $2 AND r.revision = 1", familyID, reqKey))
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

	var exists bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM familyup.effective_growth_events WHERE family_id = $1 AND id = $2)
	`, familyID, eventID).Scan(&exists); err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if !exists {
		profileError(w, r, http.StatusNotFound, "event_not_found")
		return
	}

	record, err = persistSource(ctx, tx, familyID, userID, reqKey, sourceCreate{
		Entry:      "diary",
		sourceBody: input.sourceBody,
	})
	writeSource(w, r, tx, http.StatusCreated, record, err)
}
