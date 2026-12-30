package family

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/zeromicro/go-zero/rest/httpx"
)

type diaryRecord struct {
	sourceRecord
	RecordedAt time.Time `json:"recordedAt"`
}

func listDiary(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	before := r.URL.Query().Get("before")
	if before != "" && !sourceID.MatchString(before) {
		profileError(w, r, http.StatusBadRequest, "invalid_cursor")
		return
	}
	rows, err := tx.QueryContext(r.Context(), "SELECT "+sourceProjection+", s.created_at"+sourceFrom+effectiveSourceFilter+`
		AND s.kind = 'diary' AND r.revision = s.current_revision
		AND ($2 = '' OR (s.created_at, s.id) < (
			SELECT created_at, id FROM familyup.sources
			WHERE family_id = $1 AND id = nullif($2, '')::uuid AND kind = 'diary'
		))
		ORDER BY s.created_at DESC, s.id DESC LIMIT 30
	`, familyID, before)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	defer rows.Close()
	result := make([]diaryRecord, 0)
	for rows.Next() {
		var record diaryRecord
		if err := rows.Scan(&record.ID, &record.ReporterID, &record.Entry, &record.Revision, &record.Text, &record.Title,
			&record.OccurredFrom, &record.OccurredTo, &record.SavedAt, &record.RecordedAt); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		record.RecordedAt = record.RecordedAt.UTC()
		record.SavedAt = record.SavedAt.UTC()
		result = append(result, record)
	}
	if rows.Err() != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(r.Context(), w, http.StatusOK, result)
}
