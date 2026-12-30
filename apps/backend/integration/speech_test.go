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
	provider := newTestSTTProvider(t, "孩子今天在家里主动整理了自己的绘本。")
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

	// Valid audio returns editable transcript without creating any diary entry in DB.
	var res struct {
		Text     string `json:"text"`
		Provider string `json:"provider"`
		Notice   string `json:"notice"`
	}
	fixture.call(t, http.MethodPost, "/diary/transcribe", fixture.token, nil,
		map[string]string{
			"audioBase64": base64.StdEncoding.EncodeToString([]byte("fictional-audio-payload")),
			"mimeType":    "audio/m4a",
			"language":    "zh",
		}, http.StatusOK, &res)
	if res.Text != "孩子今天在家里主动整理了自己的绘本。" || res.Provider != stt.ProviderOpenAICompatible {
		t.Fatalf("unexpected transcribe response: %+v", res)
	}

	var list []struct{ ID string }
	fixture.call(t, http.MethodGet, "/diary", fixture.token, nil, nil, http.StatusOK, &list)
	if len(list) != 0 {
		t.Fatalf("transcribe must not auto-save diary entry, found %d", len(list))
	}
}

func TestDiarySpeechUnconfiguredReturnsComingSoon(t *testing.T) {
	db := openTestDB(t)
	sessions := auth.New(db)
	fixture := newQueueFixture(t, db)
	for _, route := range family.SpeechRoutes(db, sessions, nil) {
		fixture.mux.HandleFunc(route.Method+" "+route.Path, route.Handler)
	}

	var errResp struct {
		Code string `json:"code"`
	}
	fixture.call(t, http.MethodPost, "/diary/transcribe", fixture.token, nil,
		map[string]string{
			"audioBase64": base64.StdEncoding.EncodeToString([]byte("fictional-audio-payload")),
			"mimeType":    "audio/m4a",
		}, http.StatusNotImplemented, &errResp)
	if errResp.Code != "feature_coming_soon" {
		t.Fatalf("expected feature_coming_soon, got %+v", errResp)
	}
}
