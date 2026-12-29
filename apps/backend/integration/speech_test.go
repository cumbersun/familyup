package integration

import (
	"encoding/base64"
	"net/http"
	"testing"

	"github.com/cumbersun/familyup/apps/backend/internal/auth"
	"github.com/cumbersun/familyup/apps/backend/internal/family"
	"github.com/cumbersun/familyup/apps/backend/internal/stt"
)

func TestDiarySpeechTranscribeDoesNotPersistAudioOrDiary(t *testing.T) {
	db := openTestDB(t)
	provider, err := stt.New(stt.Config{Provider: stt.ProviderMock})
	if err != nil {
		t.Fatal(err)
	}
	sessions := auth.New(db)
	fixture := newQueueFixture(t, db)
	for _, route := range family.SpeechRoutes(db, sessions, provider) {
		fixture.mux.HandleFunc(route.Method+" "+route.Path, route.Handler)
	}

	// Unauthenticated request rejected.
	fixture.call(t, http.MethodPost, "/diary/transcribe", "", nil,
		map[string]string{"audioBase64": base64.StdEncoding.EncodeToString([]byte("audio")), "mimeType": "audio/m4a"},
		http.StatusUnauthorized, nil)

	// Invalid MIME rejected.
	fixture.call(t, http.MethodPost, "/diary/transcribe", fixture.token, nil,
		map[string]string{"audioBase64": base64.StdEncoding.EncodeToString([]byte("audio")), "mimeType": "text/plain"},
		http.StatusBadRequest, nil)

	// Valid fictional audio returns editable transcript without creating any diary entry in DB.
	var res struct {
		Text      string `json:"text"`
		Provider  string `json:"provider"`
		Simulated bool   `json:"simulated"`
		Notice    string `json:"notice"`
	}
	fixture.call(t, http.MethodPost, "/diary/transcribe", fixture.token, nil,
		map[string]string{
			"audioBase64": base64.StdEncoding.EncodeToString([]byte("fictional-audio-payload")),
			"mimeType":    "audio/m4a",
			"language":    "zh",
		}, http.StatusOK, &res)
	if res.Text == "" || !res.Simulated || res.Provider != stt.ProviderMock {
		t.Fatalf("unexpected transcribe response: %+v", res)
	}

	var list []struct{ ID string }
	fixture.call(t, http.MethodGet, "/diary", fixture.token, nil, nil, http.StatusOK, &list)
	if len(list) != 0 {
		t.Fatalf("transcribe must not auto-save diary entry, found %d", len(list))
	}
}
