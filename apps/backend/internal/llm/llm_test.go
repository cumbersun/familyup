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
	// Unconfigured provider returns ErrNotConfigured (no mock fallback).
	if _, err := New(Config{}); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("expected ErrNotConfigured when provider is empty, got %v", err)
	}

	// Mock provider is no longer supported.
	if _, err := New(Config{Provider: "mock"}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for removed mock provider, got %v", err)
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

	// Valid NVIDIA config initializes cleanly.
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
	if nv.Name() != ProviderNvidia || nv.Model() != "meta/llama-3.3-70b-instruct" {
		t.Fatalf("unexpected nvidia provider metadata: name=%s model=%s", nv.Name(), nv.Model())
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
			var req struct {
				Model          string            `json:"model"`
				Messages       []json.RawMessage `json:"messages"`
				Tools          []json.RawMessage `json:"tools"`
				ResponseFormat map[string]any    `json:"response_format"`
			}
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
		if resp.Provider != ProviderNvidia || resp.Model != DefaultNvidiaModel {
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

func TestThinkingIsolationAndSanitization(t *testing.T) {
	t.Run("reasoning_content never falls back to visible content", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"model": "deepseek-ai/deepseek-r1",
				"choices": [{
					"finish_reason": "stop",
					"message": {
						"role": "assistant",
						"content": "",
						"reasoning_content": "internal hidden chain of thought"
					}
				}]
			}`))
		}))
		defer server.Close()

		p, err := NewNvidia(NvidiaConfig{APIKey: "nvapi-test", BaseURL: server.URL, Timeout: 2 * time.Second})
		if err != nil {
			t.Fatal(err)
		}
		_, err = p.Generate(context.Background(), Request{Messages: []Message{{Role: RoleUser, Content: "hello"}}})
		if !errors.Is(err, ErrInvalidResponse) {
			t.Fatalf("expected ErrInvalidResponse when only reasoning_content is present, got %v", err)
		}
	})

	t.Run("balanced think tags are stripped from visible content", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"model": "deepseek-ai/deepseek-r1",
				"choices": [{
					"finish_reason": "stop",
					"message": {
						"role": "assistant",
						"content": "<think>\n先分析孩子的感受\n</think>\n可以先蹲下来抱抱孩子，再轻声说出他的情绪。"
					}
				}]
			}`))
		}))
		defer server.Close()

		p, err := NewNvidia(NvidiaConfig{APIKey: "nvapi-test", BaseURL: server.URL, Timeout: 2 * time.Second})
		if err != nil {
			t.Fatal(err)
		}
		resp, err := p.Generate(context.Background(), Request{Messages: []Message{{Role: RoleUser, Content: "hello"}}})
		if err != nil {
			t.Fatalf("Generate failed: %v", err)
		}
		if resp.Content != "可以先蹲下来抱抱孩子，再轻声说出他的情绪。" {
			t.Fatalf("unexpected cleaned content: %q", resp.Content)
		}
	})

	t.Run("unclosed think tag is rejected", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"model": "deepseek-ai/deepseek-r1",
				"choices": [{
					"finish_reason": "length",
					"message": {
						"role": "assistant",
						"content": "<think>正在思考但被截断了"
					}
				}]
			}`))
		}))
		defer server.Close()

		p, err := NewNvidia(NvidiaConfig{APIKey: "nvapi-test", BaseURL: server.URL, Timeout: 2 * time.Second})
		if err != nil {
			t.Fatal(err)
		}
		_, err = p.Generate(context.Background(), Request{Messages: []Message{{Role: RoleUser, Content: "hello"}}})
		if !errors.Is(err, ErrInvalidResponse) {
			t.Fatalf("expected ErrInvalidResponse for unclosed think tag, got %v", err)
		}
	})

	t.Run("think-only content becomes empty and is rejected", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"model": "deepseek-ai/deepseek-r1",
				"choices": [{
					"finish_reason": "stop",
					"message": {
						"role": "assistant",
						"content": "<THINK>only internal thought</THINK>   "
					}
				}]
			}`))
		}))
		defer server.Close()

		p, err := NewNvidia(NvidiaConfig{APIKey: "nvapi-test", BaseURL: server.URL, Timeout: 2 * time.Second})
		if err != nil {
			t.Fatal(err)
		}
		_, err = p.Generate(context.Background(), Request{Messages: []Message{{Role: RoleUser, Content: "hello"}}})
		if !errors.Is(err, ErrInvalidResponse) {
			t.Fatalf("expected ErrInvalidResponse for empty post-strip content, got %v", err)
		}
	})

	t.Run("unicode prefix with byte-length-changing casefold does not panic", func(t *testing.T) {
		got, err := StripThinking("İ K <THINK>hidden</THINK> 温和建议")
		if err != nil {
			t.Fatalf("StripThinking failed: %v", err)
		}
		if got != "İ K  温和建议" {
			t.Fatalf("unexpected cleaned string: %q", got)
		}
	})
}

func TestOpenAICompatibleProviderFactory(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"model": "deepseek-chat",
			"choices": [{
				"finish_reason": "stop",
				"message": {"role": "assistant", "content": "温和回应"}
			}]
		}`))
	}))
	defer server.Close()

	p, err := New(Config{
		Provider: ProviderOpenAICompatible,
		APIKey:   "sk-fictional-key",
		BaseURL:  server.URL,
		Model:    "deepseek-chat",
		Timeout:  2 * time.Second,
	})
	if err != nil {
		t.Fatalf("New(openai_compatible) failed: %v", err)
	}
	if p.Name() != ProviderOpenAICompatible || p.Model() != "deepseek-chat" {
		t.Fatalf("unexpected provider metadata: %s / %s", p.Name(), p.Model())
	}
	resp, err := p.Generate(context.Background(), Request{Messages: []Message{{Role: RoleUser, Content: "hi"}}})
	if err != nil || resp.Content != "温和回应" {
		t.Fatalf("unexpected response: resp=%+v err=%v", resp, err)
	}
}
