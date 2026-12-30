package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

const passwordRecordSize = 49

var accountName = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{2,31}$`)

type Service struct {
	db            *sql.DB
	passwordSlots chan struct{}
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func New(db *sql.DB) *Service {
	return &Service{db: db, passwordSlots: make(chan struct{}, 4)}
}

func (s *Service) Routes() []rest.Route {
	return []rest.Route{
		{Method: http.MethodPost, Path: "/auth/register", Handler: s.withCredentials(s.register)},
		{Method: http.MethodPost, Path: "/auth/login", Handler: s.withCredentials(s.login)},
		{Method: http.MethodGet, Path: "/auth/session", Handler: s.WithIdentity(s.session)},
		{Method: http.MethodPost, Path: "/auth/logout", Handler: withSession(s.logout)},
	}
}

func reject(w http.ResponseWriter, r *http.Request, status int, code string) {
	httpx.WriteJsonCtx(r.Context(), w, status, map[string]string{"code": code})
}

func (s *Service) withCredentials(next func(http.ResponseWriter, *http.Request, credentials)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var input credentials
		if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
			reject(w, r, http.StatusBadRequest, "invalid_input")
			return
		}
		input.Username = strings.ToLower(strings.TrimSpace(input.Username))
		if !accountName.MatchString(input.Username) || utf8.RuneCountInString(input.Password) < 12 || len(input.Password) > 512 {
			reject(w, r, http.StatusBadRequest, "invalid_input")
			return
		}
		select {
		case s.passwordSlots <- struct{}{}:
			defer func() { <-s.passwordSlots }()
		default:
			reject(w, r, http.StatusTooManyRequests, "try_again")
			return
		}
		next(w, r, input)
	}
}

// Version 1 stores a 16-byte random salt followed by a 32-byte PBKDF2-SHA256 hash.
func passwordKey(password string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, 600_000, 32)
}

func (s *Service) register(w http.ResponseWriter, r *http.Request, input credentials) {
	saltBytes := make([]byte, 16)
	if _, err := rand.Read(saltBytes); err != nil {
		reject(w, r, http.StatusInternalServerError, "internal")
		return
	}
	key, err := passwordKey(input.Password, saltBytes)
	if err != nil {
		reject(w, r, http.StatusInternalServerError, "internal")
		return
	}
	record := append(append([]byte{1}, saltBytes...), key...)
	_, err = s.db.ExecContext(r.Context(), `
		WITH new_user AS (
			INSERT INTO familyup.users (auth_subject, password_hash) VALUES ($1, $2)
			RETURNING id
		)
		INSERT INTO familyup.families (owner_id) SELECT id FROM new_user
	`, input.Username, record)
	var pgErr *pgconn.PgError
	switch {
	case errors.As(err, &pgErr) && pgErr.Code == "23505":
		reject(w, r, http.StatusConflict, "account_exists")
	case err != nil:
		reject(w, r, http.StatusServiceUnavailable, "unavailable")
	default:
		w.WriteHeader(http.StatusCreated)
	}
}

func (s *Service) verifyCredentials(w http.ResponseWriter, r *http.Request, input credentials) (string, bool) {
	var userID string
	var stored []byte
	err := s.db.QueryRowContext(r.Context(), "SELECT id, password_hash FROM familyup.users WHERE auth_subject = $1 AND status = 'active'", input.Username).Scan(&userID, &stored)
	if errors.Is(err, sql.ErrNoRows) {
		stored = make([]byte, passwordRecordSize)
	} else if err != nil {
		reject(w, r, http.StatusServiceUnavailable, "unavailable")
		return "", false
	}
	if len(stored) != passwordRecordSize {
		reject(w, r, http.StatusInternalServerError, "internal")
		return "", false
	}
	key, err := passwordKey(input.Password, stored[1:17])
	if err != nil || subtle.ConstantTimeCompare(key, stored[17:]) != 1 || stored[0] != 1 {
		reject(w, r, http.StatusUnauthorized, "invalid_credentials")
		return "", false
	}
	return userID, true
}

// WithReauthenticatedIdentity requires both the live session and credentials for that account.
func (s *Service) WithReauthenticatedIdentity(next func(http.ResponseWriter, *http.Request, Identity)) http.HandlerFunc {
	return s.WithIdentity(func(w http.ResponseWriter, r *http.Request, identity Identity) {
		s.withCredentials(func(w http.ResponseWriter, r *http.Request, input credentials) {
			if input.Username != identity.Username {
				reject(w, r, http.StatusUnauthorized, "invalid_credentials")
				return
			}
			userID, verified := s.verifyCredentials(w, r, input)
			if !verified {
				return
			}
			if userID != identity.UserID {
				reject(w, r, http.StatusUnauthorized, "invalid_credentials")
				return
			}
			next(w, r, identity)
		})(w, r)
	})
}

func (s *Service) login(w http.ResponseWriter, r *http.Request, input credentials) {
	userID, verified := s.verifyCredentials(w, r, input)
	if !verified {
		return
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		reject(w, r, http.StatusInternalServerError, "internal")
		return
	}
	digest := sha256.Sum256(raw)
	_, err := s.db.ExecContext(r.Context(), `
		INSERT INTO familyup.sessions (token_hash, user_id, expires_at)
		VALUES ($1, $2, now() + interval '24 hours')
	`, digest[:], userID)
	if err != nil {
		reject(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.OkJsonCtx(r.Context(), w, map[string]string{"token": hex.EncodeToString(raw), "username": input.Username})
}

func withSession(next func(http.ResponseWriter, *http.Request, []byte)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || len(token) != 64 {
			reject(w, r, http.StatusUnauthorized, "invalid_session")
			return
		}
		raw, err := hex.DecodeString(token)
		if err != nil {
			reject(w, r, http.StatusUnauthorized, "invalid_session")
			return
		}
		digest := sha256.Sum256(raw)
		next(w, r, digest[:])
	}
}

type Identity struct {
	UserID   string
	Username string
}

// WithIdentity resolves the current account from a live session.
func (s *Service) WithIdentity(next func(http.ResponseWriter, *http.Request, Identity)) http.HandlerFunc {
	return withSession(func(w http.ResponseWriter, r *http.Request, digest []byte) {
		var identity Identity
		err := s.db.QueryRowContext(r.Context(), `
			SELECT u.id, u.auth_subject FROM familyup.sessions s JOIN familyup.users u ON u.id = s.user_id
			WHERE s.token_hash = $1 AND s.expires_at > now() AND u.status = 'active'
		`, digest).Scan(&identity.UserID, &identity.Username)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			reject(w, r, http.StatusUnauthorized, "invalid_session")
		case err != nil:
			reject(w, r, http.StatusServiceUnavailable, "unavailable")
		default:
			next(w, r, identity)
		}
	})
}

func (s *Service) session(w http.ResponseWriter, r *http.Request, identity Identity) {
	httpx.OkJsonCtx(r.Context(), w, map[string]string{"username": identity.Username})
}

func (s *Service) logout(w http.ResponseWriter, r *http.Request, digest []byte) {
	result, err := s.db.ExecContext(r.Context(), `
		DELETE FROM familyup.sessions s USING familyup.users u
		WHERE s.token_hash = $1 AND s.expires_at > now() AND u.id = s.user_id AND u.status = 'active'
	`, digest)
	if err != nil {
		reject(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	count, err := result.RowsAffected()
	switch {
	case err != nil:
		reject(w, r, http.StatusServiceUnavailable, "unavailable")
	case count == 0:
		reject(w, r, http.StatusUnauthorized, "invalid_session")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
