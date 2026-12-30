package stt

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestConfigUnconfiguredAndRemovedMock(t *testing.T) {
	if _, err := New(Config{}); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("expected ErrNotConfigured when provider is empty, got %v", err)
	}
	if _, err := New(Config{Provider: "mock"}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for removed mock provider, got %v", err)
	}
}

func TestOpenAICompatibleProviderSuccessAndErrors(t *testing.T) {
	const secret = "stt-secret-key-do-not-leak"
	var status int
	var responseBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/audio/transcriptions" || r.Header.Get("Authorization") != "Bearer "+secret {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(responseBody))
	}))
	defer server.Close()

	provider, err := New(Config{
		Provider: ProviderOpenAICompatible,
		APIKey:   secret,
		BaseURL:  server.URL,
		Model:    "whisper-1",
		Timeout:  2 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}

	status, responseBody = http.StatusOK, `{"text":"孩子今天自己穿好了外套"}`
	res, err := provider.Transcribe(context.Background(), Request{
		Audio:    []byte("fictional-audio"),
		MimeType: "audio/m4a",
	})
	if err != nil || res.Text != "孩子今天自己穿好了外套" {
		t.Fatalf("unexpected success result: %+v %v", res, err)
	}
	if _, err := provider.Transcribe(context.Background(), Request{Audio: nil, MimeType: "audio/m4a"}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for empty audio, got %v", err)
	}
	if _, err := provider.Transcribe(context.Background(), Request{Audio: []byte("abc"), MimeType: "text/plain"}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for unsupported mime, got %v", err)
	}
	if _, err := provider.Transcribe(context.Background(), Request{Audio: make([]byte, MaxAudioBytes+1), MimeType: "audio/wav"}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for oversized audio, got %v", err)
	}

	status, responseBody = http.StatusUnauthorized, `{"error":"bad key"}`
	_, err = provider.Transcribe(context.Background(), Request{Audio: []byte("a"), MimeType: "audio/m4a"})
	if !errors.Is(err, ErrUnauthorized) || strings.Contains(err.Error(), secret) {
		t.Fatalf("expected sanitized ErrUnauthorized, got %v", err)
	}

	status, responseBody = http.StatusTooManyRequests, `{}`
	_, err = provider.Transcribe(context.Background(), Request{Audio: []byte("a"), MimeType: "audio/m4a"})
	if !errors.Is(err, ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}

	status, responseBody = http.StatusBadGateway, `{}`
	_, err = provider.Transcribe(context.Background(), Request{Audio: []byte("a"), MimeType: "audio/m4a"})
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("expected ErrUnavailable, got %v", err)
	}
}
