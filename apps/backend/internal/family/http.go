package family

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
	_ "time/tzdata"

	"github.com/cumbersun/familyup/apps/backend/internal/auth"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

type settings struct {
	ID       string `json:"id"`
	Timezone string `json:"timezone"`
}

func Routes(db *sql.DB, sessions *auth.Service) []rest.Route {
	routes := []rest.Route{
		{Method: http.MethodGet, Path: "/family", Handler: sessions.WithIdentity(func(w http.ResponseWriter, r *http.Request, identity auth.Identity) {
			var current settings
			err := db.QueryRowContext(r.Context(), `
				SELECT id, timezone FROM familyup.families WHERE owner_id = $1 AND status = 'active'
			`, identity.UserID).Scan(&current.ID, &current.Timezone)
			writeSettings(w, r, current, err)
		})},
		{Method: http.MethodPatch, Path: "/family", Handler: sessions.WithIdentity(func(w http.ResponseWriter, r *http.Request, identity auth.Identity) {
			var input struct {
				Timezone string `json:"timezone"`
			}
			decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
			decoder.DisallowUnknownFields()
			if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || !validTimezone(input.Timezone) {
				httpx.WriteJsonCtx(r.Context(), w, http.StatusBadRequest, map[string]string{"code": "invalid_input"})
				return
			}
			var current settings
			err := db.QueryRowContext(r.Context(), `
				UPDATE familyup.families SET timezone = $2 WHERE owner_id = $1 AND status = 'active'
				RETURNING id, timezone
			`, identity.UserID, input.Timezone).Scan(&current.ID, &current.Timezone)
			writeSettings(w, r, current, err)
		})},
	}
	routes = append(routes, profileRoutes(db, sessions)...)
	routes = append(routes, governanceRoutes(db, sessions)...)
	return append(routes, sourceRoutes(db, sessions)...)
}

func validTimezone(value string) bool {
	if value == "" || value == "Local" {
		return false
	}
	_, err := time.LoadLocation(value)
	return err == nil
}

func writeSettings(w http.ResponseWriter, r *http.Request, current settings, err error) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		httpx.WriteJsonCtx(r.Context(), w, http.StatusNotFound, map[string]string{"code": "family_not_found"})
	case err != nil:
		httpx.WriteJsonCtx(r.Context(), w, http.StatusServiceUnavailable, map[string]string{"code": "unavailable"})
	default:
		httpx.OkJsonCtx(r.Context(), w, current)
	}
}
