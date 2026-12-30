package family

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/cumbersun/familyup/apps/backend/internal/auth"
	"github.com/cumbersun/familyup/apps/backend/internal/stt"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

const maxTranscribeBodyBytes = 7 * 1024 * 1024

type transcribeInput struct {
	AudioBase64 string `json:"audioBase64"`
	MimeType    string `json:"mimeType"`
	Language    string `json:"language,omitempty"`
}

// SpeechRoutes exposes temporary voice-to-text transcription without persisting raw audio.
func SpeechRoutes(db *sql.DB, sessions *auth.Service, provider stt.Provider) []rest.Route {
	return []rest.Route{
		{
			Method: http.MethodPost,
			Path:   "/diary/transcribe",
			Handler: withSourceFamily(db, sessions, func(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
				// Release DB transaction before calling STT provider (no DB lock during external I/O).
				if err := tx.Commit(); err != nil {
					profileError(w, r, http.StatusServiceUnavailable, "unavailable")
					return
				}
				if provider == nil {
					profileError(w, r, http.StatusNotImplemented, "feature_coming_soon")
					return
				}
				var input transcribeInput
				decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxTranscribeBodyBytes))
				decoder.DisallowUnknownFields()
				if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
					profileError(w, r, http.StatusBadRequest, "invalid_audio")
					return
				}
				audio, err := base64.StdEncoding.DecodeString(strings.TrimSpace(input.AudioBase64))
				if err != nil || len(audio) == 0 || len(audio) > stt.MaxAudioBytes {
					profileError(w, r, http.StatusBadRequest, "invalid_audio")
					return
				}
				result, err := provider.Transcribe(r.Context(), stt.Request{
					Audio:    audio,
					MimeType: input.MimeType,
					Language: input.Language,
				})
				switch {
				case errors.Is(err, stt.ErrInvalidInput):
					profileError(w, r, http.StatusBadRequest, "invalid_audio")
				case err != nil:
					profileError(w, r, http.StatusServiceUnavailable, "stt_unavailable")
				default:
					httpx.WriteJsonCtx(r.Context(), w, http.StatusOK, result)
				}
			}),
		},
	}
}
