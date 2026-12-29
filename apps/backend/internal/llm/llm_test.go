package llm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestConfigAndProviderSwitching(t *testing.T) {
	// Default switches to mock.
	p, err := New(Config{})
	if err != nil {
		t.Fatalf("default provider failed: %v", err)
	}
	if p.Name() != ProviderMock || !p.Simulated() {
		t.Fatalf("expected mock simulated provider, got name=%s simulated=%v", p.Name(), p.Simulated())
	}

	// NVIDIA requires server-side API key.
	if _, err := New(Config{Provider: ProviderNvidia}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig when NVIDIA_API_KEY missing, got %v", err)
	}

	// Non-HTTPS non-loopback endpoint must be rejected.
	if _, err := New(Config{
		Provider:      ProviderNvidia,
		NvidiaAPIKey:  "nvapi-fictional-secret-key",
		NvidiaBaseURL: "http://integrate.api.nvidia.com/v1",
	}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for non-HTTPS remote endpoint, got %v", err)
	}

	// Unsupported provider must be rejected.
	if _, err := New(Config{Provider: "unknown"}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for unsupported provider, got %v", err)
	}

	// Valid NVIDIA config switches cleanly and reports Simulated() == false.
	nv, err := New(Config{
		Provider:      ProviderNvidia,
		NvidiaAPIKey:  "nvapi-fictional-secret-key",
		NvidiaBaseURL: "https://integrate.api.nvidia.com/v1",
		NvidiaModel:   "meta/llama-3.3-70b-instruct",
		Timeout:       15 * time.Second,
	})
	if err != nil {
		t.Fatalf("valid nvidia config failed: %v", err)
	}
	if nv.Name() != ProviderNvidia || nv.Simulated() || nv.Model() != "meta/llama-3.3-70b-instruct" {
		t.Fatalf("unexpected nvidia provider metadata: name=%s simulated=%v model=%s", nv.Name(), nv.Simulated(), nv.Model())
	}
}

func TestConfigFromEnv(t *testing.T) {
	t.Setenv("FAMILYUP_LLM_PROVIDER", "nvidia")
	t.Setenv("NVIDIA_API_KEY", "nvapi-env-fictional")
	t.Setenv("NVIDIA_MODEL", "qwen/qwen2.5-72b-instruct")
	t.Setenv("FAMILYUP_LLM_TIMEOUT", "12s")

	cfg, err := ConfigFromEnv()
	if err != nil {
		t.Fatalf("ConfigFromEnv failed: %v", err)
	}
	if cfg.Provider != ProviderNvidia || cfg.NvidiaModel != "qwen/qwen2.5-72b-instruct" || cfg.Timeout != 12*time.Second {
		t.Fatalf("unexpected env config: %+v", cfg)
	}

	t.Setenv("FAMILYUP_LLM_TIMEOUT", "not-a-duration")
	if _, err := ConfigFromEnv(); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for invalid timeout, got %v", err)
	}
}

func TestMockProviderNormalAndFaults(t *testing.T) {
	mock := NewMock(MockOptions{
		Model: "mock-v1",
		Reply: "fictional gentle parenting guidance",
	})
	resp, err := mock.Generate(context.Background(), Request{
		SystemPrompt:     "safety rules",
		Messages:         []Message{{Role: RoleUser, Content: "fictional question"}},
		PromptVersion:    "advisor-v1",
		KnowledgeVersion: "sci-v1",
		JSONMode:         true,
	})
	if err != nil {
		t.Fatalf("mock Generate failed: %v", err)
	}
	if !resp.Simulated || resp.Provider != ProviderMock || resp.PromptVersion != "advisor-v1" || resp.KnowledgeVersion != "sci-v1" {
		t.Fatalf("unexpected mock response metadata: %+v", resp)
	}
	if !json.Valid([]byte(resp.Content)) {
		t.Fatalf("expected valid JSON content in JSONMode, got %q", resp.Content)
	}

	// Simulated rate-limit fault.
	rateLimited := NewMock(MockOptions{
		Fault: &ProviderError{
			Kind:       ErrRateLimited,
			Provider:   ProviderMock,
			Code:       "rate_limited",
			StatusCode: http.StatusTooManyRequests,
			RetryAfter: 5 * time.Second,
			Retryable:  true,
		},
	})
	probe := Probe(context.Background(), rateLimited)
	if probe.OK || !probe.Simulated || probe.ErrorCode != "rate_limited" || probe.StatusCode != 429 || !probe.Retryable {
		t.Fatalf("unexpected mock rate-limit probe: %+v", probe)
	}

	// Simulated timeout via delay + short context deadline.
	slow := NewMock(MockOptions{Delay: 200 * time.Millisecond})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	_, err = slow.Generate(ctx, Request{Messages: []Message{{Role: RoleUser, Content: "ping"}}})
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("expected ErrTimeout, got %v", err)
	}
}

func TestNvidiaAdapterSuccessToolCallsAndErrorHandling(t *testing.T) {
	const fakeSecret = "nvapi-SUPER-SECRET-NEVER-LEAK-987654"

	t.Run("success and tool calls", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/chat/completions" || r.Method != http.MethodPost {
				t.Errorf("unexpected path/method: %s %s", r.Method, r.URL.Path)
			}
			if got := r.Header.Get("Authorization"); got != "Bearer "+fakeSecret {
				t.Errorf("missing or wrong auth header")
			}
			var req openAIChatRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Errorf("decode request failed: %v", err)
			}
			if req.Model != DefaultNvidiaModel || len(req.Messages) != 2 || len(req.Tools) != 1 || req.ResponseFormat == nil {
				t.Errorf("unexpected upstream request: %+v", req)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"model": "meta/llama-3.3-70b-instruct",
				"choices": [{
					"finish_reason": "tool_calls",
					"message": {
						"role": "assistant",
						"content": "",
						"tool_calls": [{
							"id": "call_1",
							"type": "function",
							"function": {
								"name": "search_knowledge",
								"arguments": "{\"query\":\"bedtime\"}"
							}
						}]
					}
				}],
				"usage": {"prompt_tokens": 20, "completion_tokens": 10, "total_tokens": 30}
			}`))
		}))
		defer server.Close()

		nv, err := NewNvidia(NvidiaConfig{
			APIKey:  fakeSecret,
			BaseURL: server.URL,
			Timeout: 2 * time.Second,
		})
		if err != nil {
			t.Fatal(err)
		}
		temp := 0.2
		resp, err := nv.Generate(context.Background(), Request{
			SystemPrompt:     "system",
			Messages:         []Message{{Role: RoleUser, Content: "hello"}},
			Tools:            []ToolDefinition{{Name: "search_knowledge", Description: "search", Parameters: json.RawMessage(`{"type":"object"}`)}},
			PromptVersion:    "p-v1",
			KnowledgeVersion: "k-v1",
			MaxTokens:        128,
			Temperature:      &temp,
			JSONMode:         true,
		})
		if err != nil {
			t.Fatalf("Generate failed: %v", err)
		}
		if resp.Simulated || resp.Provider != ProviderNvidia || resp.Model != DefaultNvidiaModel {
			t.Fatalf("unexpected response metadata: %+v", resp)
		}
		if len(resp.ToolCalls) != 1 || resp.ToolCalls[0].Name != "search_knowledge" || resp.Usage.TotalTokens != 30 {
			t.Fatalf("unexpected tool calls or usage: %+v", resp)
		}
	})

	t.Run("rate limit 429 with Retry-After and no secret leak", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"rate limit exceeded for ` + fakeSecret + `"}`))
		}))
		defer server.Close()

		nv, err := NewNvidia(NvidiaConfig{APIKey: fakeSecret, BaseURL: server.URL, Timeout: 2 * time.Second})
		if err != nil {
			t.Fatal(err)
		}
		_, err = nv.Generate(context.Background(), Request{Messages: []Message{{Role: RoleUser, Content: "ping"}}})
		if !errors.Is(err, ErrRateLimited) {
			t.Fatalf("expected ErrRateLimited, got %v", err)
		}
		if strings.Contains(err.Error(), fakeSecret) {
			t.Fatal("API key leaked in error message")
		}
		var pErr *ProviderError
		if !errors.As(err, &pErr) || pErr.RetryAfter != 7*time.Second || !pErr.Retryable || pErr.StatusCode != 429 {
			t.Fatalf("unexpected rate limit ProviderError: %+v", pErr)
		}
	})

	t.Run("unauthorized 401 never leaks secret", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"detail":"invalid token ` + fakeSecret + `"}`))
		}))
		defer server.Close()

		nv, err := NewNvidia(NvidiaConfig{APIKey: fakeSecret, BaseURL: server.URL, Timeout: 2 * time.Second})
		if err != nil {
			t.Fatal(err)
		}
		probe := Probe(context.Background(), nv)
		encoded, _ := json.Marshal(probe)
		if probe.OK || probe.ErrorCode != "unauthorized" || probe.StatusCode != 401 || probe.Retryable || strings.Contains(string(encoded), fakeSecret) {
			t.Fatalf("unexpected unauthorized probe: %s", string(encoded))
		}
	})

	t.Run("timeout enforced", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(200 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		nv, err := NewNvidia(NvidiaConfig{APIKey: fakeSecret, BaseURL: server.URL, Timeout: 50 * time.Millisecond})
		if err != nil {
			t.Fatal(err)
		}
		_, err = nv.Generate(context.Background(), Request{Messages: []Message{{Role: RoleUser, Content: "ping"}}})
		if !errors.Is(err, ErrTimeout) {
			t.Fatalf("expected ErrTimeout, got %v", err)
		}
	})

	t.Run("server 503 unavailable and invalid JSON", func(t *testing.T) {
		server503 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer server503.Close()

		nv503, _ := NewNvidia(NvidiaConfig{APIKey: fakeSecret, BaseURL: server503.URL, Timeout: 2 * time.Second})
		if _, err := nv503.Generate(context.Background(), Request{Messages: []Message{{Role: RoleUser, Content: "ping"}}}); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("expected ErrUnavailable, got %v", err)
		}

		serverBad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"choices":[]}`))
		}))
		defer serverBad.Close()

		nvBad, _ := NewNvidia(NvidiaConfig{APIKey: fakeSecret, BaseURL: serverBad.URL, Timeout: 2 * time.Second})
		if _, err := nvBad.Generate(context.Background(), Request{Messages: []Message{{Role: RoleUser, Content: "ping"}}}); !errors.Is(err, ErrInvalidResponse) {
			t.Fatalf("expected ErrInvalidResponse, got %v", err)
		}
	})
}
