package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/llm"
	"github.com/cumbersun/familyup/apps/backend/internal/stt"
)

type stubLLMProvider struct {
	reply   string
	handler func(context.Context, llm.Request) (llm.Response, error)
}

func (s *stubLLMProvider) Name() string  { return llm.ProviderNvidia }
func (s *stubLLMProvider) Model() string { return llm.DefaultNvidiaModel }

func (s *stubLLMProvider) Generate(ctx context.Context, req llm.Request) (llm.Response, error) {
	if s.handler != nil {
		return s.handler(ctx, req)
	}
	reply := s.reply
	if reply == "" {
		reply = "可以先观察发生的情境和孩子的反应，再选择一个温和的小步骤一起尝试。"
	}
	return llm.Response{
		Content:          reply,
		Provider:         s.Name(),
		Model:            s.Model(),
		PromptVersion:    req.PromptVersion,
		KnowledgeVersion: req.KnowledgeVersion,
		FinishReason:     "stop",
	}, nil
}

func newTestLLMProvider(reply string) llm.Provider {
	return &stubLLMProvider{reply: reply}
}

func newTestLLMProviderFunc(handler func(context.Context, llm.Request) (llm.Response, error)) llm.Provider {
	return &stubLLMProvider{handler: handler}
}

// newTestNvidiaProvider creates a real llm.NvidiaProvider backed by a local httptest server.
func newTestNvidiaProvider(t *testing.T, reply string) llm.Provider {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" || r.Method != http.MethodPost {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model": llm.DefaultNvidiaModel,
			"choices": []map[string]any{
				{
					"finish_reason": "stop",
					"message": map[string]any{
						"role":    "assistant",
						"content": reply,
					},
				},
			},
			"usage": map[string]any{
				"prompt_tokens":     24,
				"completion_tokens": 18,
				"total_tokens":      42,
			},
		})
	}))
	t.Cleanup(server.Close)
	p, err := llm.New(llm.Config{
		Provider:      llm.ProviderNvidia,
		NvidiaAPIKey:  "nvapi-test-key",
		NvidiaBaseURL: server.URL,
		NvidiaModel:   llm.DefaultNvidiaModel,
		Timeout:       5 * time.Second,
	})
	if err != nil {
		t.Fatalf("newTestNvidiaProvider: %v", err)
	}
	return p
}

// newTestSTTProvider creates a real openai_compatible stt.Provider backed by a local httptest server.
func newTestSTTProvider(t *testing.T, text string) stt.Provider {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/audio/transcriptions" || r.Method != http.MethodPost {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"text": text})
	}))
	t.Cleanup(server.Close)
	p, err := stt.New(stt.Config{
		Provider: stt.ProviderOpenAICompatible,
		APIKey:   "stt-test-key",
		BaseURL:  server.URL,
		Model:    stt.DefaultModel,
		Timeout:  5 * time.Second,
	})
	if err != nil {
		t.Fatalf("newTestSTTProvider: %v", err)
	}
	return p
}
