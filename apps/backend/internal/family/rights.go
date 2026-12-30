package family

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/rest/httpx"
)

type rightsRequest struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

func submitRightsRequest(w http.ResponseWriter, r *http.Request, db *sql.DB, userID, kind, detail string) {
	ctx := r.Context()
	var item rightsRequest
	err := db.QueryRowContext(ctx, `
		INSERT INTO familyup.rights_requests (family_id, kind, detail)
		SELECT id, $2, $3 FROM familyup.families WHERE owner_id = $1
		RETURNING id, kind, status, created_at
	`, userID, kind, detail).Scan(&item.ID, &item.Kind, &item.Status, &item.CreatedAt)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		profileError(w, r, http.StatusNotFound, "family_not_found")
	case err != nil:
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
	default:
		httpx.WriteJsonCtx(ctx, w, http.StatusCreated, item)
	}
}

func submitSupportRequest(w http.ResponseWriter, r *http.Request, db *sql.DB, userID string) {
	var input struct {
		Kind   string `json:"kind"`
		Detail string `json:"detail"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	input.Detail = strings.TrimSpace(input.Detail)
	if (input.Kind != "support" && input.Kind != "report") || input.Detail == "" || len(input.Detail) > 4000 {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	submitRightsRequest(w, r, db, userID, input.Kind, input.Detail)
}

func listRightsRequests(w http.ResponseWriter, r *http.Request, db *sql.DB, userID string) {
	ctx := r.Context()
	rows, err := db.QueryContext(ctx, `
		SELECT request.id, request.kind, request.status, request.created_at
		FROM familyup.rights_requests request
		JOIN familyup.families family ON family.id = request.family_id
		WHERE family.owner_id = $1
		ORDER BY request.created_at DESC, request.id DESC LIMIT 50
	`, userID)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	defer rows.Close()

	result := make([]rightsRequest, 0)
	for rows.Next() {
		var item rightsRequest
		if err := rows.Scan(&item.ID, &item.Kind, &item.Status, &item.CreatedAt); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		result = append(result, item)
	}
	if rows.Err() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.OkJsonCtx(ctx, w, result)
}
