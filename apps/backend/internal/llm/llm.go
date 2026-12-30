package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	ProviderNvidia           = "nvidia"
	ProviderOpenAI           = "openai"
	ProviderOpenAICompatible = "openai_compatible"

	DefaultNvidiaBaseURL = "https://integrate.api.nvidia.com/v1"
	DefaultNvidiaModel   = "meta/llama-3.3-70b-instruct"
	DefaultOpenAIBaseURL = "https://api.openai.com/v1"
	DefaultOpenAIModel   = "gpt-4o-mini"
	DefaultTimeout       = 30 * time.Second
)

var (
	ErrNotConfigured   = errors.New("llm provider not configured")
	ErrInvalidConfig   = errors.New("invalid llm configuration")
	ErrUnauthorized    = errors.New("llm authentication failed")
	ErrRateLimited     = errors.New("llm rate limited")
	ErrTimeout         = errors.New("llm request timed out")
	ErrUnavailable     = errors.New("llm provider unavailable")
	ErrInvalidResponse = errors.New("llm invalid response")
)

type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

type Message struct {
	Role       Role   `json:"role"`
	Content    string `json:"content"`
	ToolCallID string `json:"toolCallId,omitempty"`
}

type ToolDefinition struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
}

type ToolCall struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type Request struct {
	SystemPrompt     string
	Messages         []Message
	Tools            []ToolDefinition
	PromptVersion    string
	KnowledgeVersion string
	MaxTokens        int
	Temperature      *float64
	JSONMode         bool
}

type Usage struct {
	PromptTokens     int `json:"promptTokens"`
	CompletionTokens int `json:"completionTokens"`
	TotalTokens      int `json:"totalTokens"`
}

type Response struct {
	Content          string        `json:"content"`
	ToolCalls        []ToolCall    `json:"toolCalls,omitempty"`
	Provider         string        `json:"provider"`
	Model            string        `json:"model"`
	PromptVersion    string        `json:"promptVersion,omitempty"`
	KnowledgeVersion string        `json:"knowledgeVersion,omitempty"`
	FinishReason     string        `json:"finishReason,omitempty"`
	Usage            Usage         `json:"usage"`
	Latency          time.Duration `json:"latencyMs"`
}

// ProviderError carries sanitized, structured failure metadata without exposing secrets or user content.
type ProviderError struct {
	Kind       error
	Provider   string
	Code       string
	StatusCode int
	RetryAfter time.Duration
	Retryable  bool
}

func (e *ProviderError) Error() string {
	if e.StatusCode > 0 {
		return fmt.Sprintf("llm %s error (%s, status %d)", e.Provider, e.Code, e.StatusCode)
	}
	return fmt.Sprintf("llm %s error (%s)", e.Provider, e.Code)
}

func (e *ProviderError) Unwrap() error {
	return e.Kind
}

type Provider interface {
	Name() string
	Model() string
	Generate(ctx context.Context, req Request) (Response, error)
}

type Config struct {
	Provider      string
	APIKey        string
	BaseURL       string
	Model         string
	NvidiaAPIKey  string
	NvidiaBaseURL string
	NvidiaModel   string
	Timeout       time.Duration
}

// ConfigFromEnv reads server-side LLM configuration from environment variables.
// API keys are never accepted from client requests or exposed in serialized output.
func ConfigFromEnv() (Config, error) {
	cfg := Config{
		Provider:      strings.ToLower(strings.TrimSpace(os.Getenv("FAMILYUP_LLM_PROVIDER"))),
		APIKey:        firstNonEmpty(os.Getenv("FAMILYUP_LLM_API_KEY"), os.Getenv("OPENAI_API_KEY")),
		BaseURL:       firstNonEmpty(os.Getenv("FAMILYUP_LLM_BASE_URL"), os.Getenv("OPENAI_BASE_URL")),
		Model:         firstNonEmpty(os.Getenv("FAMILYUP_LLM_MODEL"), os.Getenv("OPENAI_MODEL")),
		NvidiaAPIKey:  strings.TrimSpace(os.Getenv("NVIDIA_API_KEY")),
		NvidiaBaseURL: strings.TrimSpace(os.Getenv("NVIDIA_BASE_URL")),
		NvidiaModel:   strings.TrimSpace(os.Getenv("NVIDIA_MODEL")),
		Timeout:       DefaultTimeout,
	}
	if cfg.NvidiaBaseURL == "" {
		cfg.NvidiaBaseURL = DefaultNvidiaBaseURL
	}
	if cfg.NvidiaModel == "" {
		cfg.NvidiaModel = DefaultNvidiaModel
	}
	if rawTimeout := strings.TrimSpace(os.Getenv("FAMILYUP_LLM_TIMEOUT")); rawTimeout != "" {
		d, err := time.ParseDuration(rawTimeout)
		if err != nil || d <= 0 {
			return Config{}, fmt.Errorf("%w: invalid FAMILYUP_LLM_TIMEOUT", ErrInvalidConfig)
		}
		cfg.Timeout = d
	}
	return cfg, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

// New constructs a switchable LLM provider from server-side configuration.
// Future non-OpenAI protocols (e.g. Anthropic, Gemini) plug in as additional cases here.
func New(cfg Config) (Provider, error) {
	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	if provider == "" {
		return nil, ErrNotConfigured
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	switch provider {
	case ProviderNvidia:
		baseURL := strings.TrimSpace(cfg.NvidiaBaseURL)
		if baseURL == "" {
			baseURL = DefaultNvidiaBaseURL
		}
		if err := validateEndpointURL(baseURL); err != nil {
			return nil, err
		}
		model := strings.TrimSpace(cfg.NvidiaModel)
		if model == "" {
			model = DefaultNvidiaModel
		}
		if strings.TrimSpace(cfg.NvidiaAPIKey) == "" {
			return nil, fmt.Errorf("%w: NVIDIA_API_KEY is required for nvidia provider", ErrInvalidConfig)
		}
		return NewNvidia(NvidiaConfig{
			APIKey:  cfg.NvidiaAPIKey,
			BaseURL: baseURL,
			Model:   model,
			Timeout: timeout,
		})
	case ProviderOpenAI, ProviderOpenAICompatible:
		baseURL := strings.TrimSpace(cfg.BaseURL)
		if baseURL == "" && provider == ProviderOpenAI {
			baseURL = DefaultOpenAIBaseURL
		}
		if err := validateEndpointURL(baseURL); err != nil {
			return nil, err
		}
		model := strings.TrimSpace(cfg.Model)
		if model == "" && provider == ProviderOpenAI {
			model = DefaultOpenAIModel
		}
		if model == "" {
			return nil, fmt.Errorf("%w: model is required for %s provider", ErrInvalidConfig, provider)
		}
		if strings.TrimSpace(cfg.APIKey) == "" {
			return nil, fmt.Errorf("%w: API key is required for %s provider", ErrInvalidConfig, provider)
		}
		return NewOpenAICompatible(OpenAICompatibleConfig{
			ProviderName: provider,
			APIKey:       cfg.APIKey,
			BaseURL:      baseURL,
			Model:        model,
			Timeout:      timeout,
		})
	default:
		return nil, fmt.Errorf("%w: unsupported provider %q", ErrInvalidConfig, provider)
	}
}

// asciiLower folds only ASCII A-Z to a-z so byte indices remain 1:1 with the original string.
func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + ('a' - 'A')
		}
	}
	return string(b)
}

// StripThinking removes balanced <think>...</think> blocks (ASCII case-insensitive) from model output
// and rejects unclosed or stray thinking tags so internal reasoning never leaks to parents.
func StripThinking(raw string) (string, error) {
	remaining := raw
	var visible strings.Builder
	for {
		lower := asciiLower(remaining)
		openIdx := strings.Index(lower, "<think>")
		closeIdx := strings.Index(lower, "</think>")
		if openIdx == -1 {
			if closeIdx != -1 {
				return "", fmt.Errorf("%w: stray closing think tag", ErrInvalidResponse)
			}
			visible.WriteString(remaining)
			break
		}
		if closeIdx != -1 && closeIdx < openIdx {
			return "", fmt.Errorf("%w: stray closing think tag", ErrInvalidResponse)
		}
		visible.WriteString(remaining[:openIdx])
		afterOpen := remaining[openIdx+len("<think>"):]
		afterOpenLower := asciiLower(afterOpen)
		endRel := strings.Index(afterOpenLower, "</think>")
		if endRel == -1 {
			return "", fmt.Errorf("%w: unclosed think tag", ErrInvalidResponse)
		}
		remaining = afterOpen[endRel+len("</think>"):]
	}
	cleaned := strings.TrimSpace(visible.String())
	cleanedLower := asciiLower(cleaned)
	if strings.Contains(cleanedLower, "<think") || strings.Contains(cleanedLower, "</think") {
		return "", fmt.Errorf("%w: malformed think tag", ErrInvalidResponse)
	}
	return cleaned, nil
}

func validateEndpointURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return fmt.Errorf("%w: invalid endpoint URL", ErrInvalidConfig)
	}
	switch parsed.Scheme {
	case "https":
		return nil
	case "http":
		host := parsed.Hostname()
		if host == "127.0.0.1" || host == "localhost" || host == "::1" {
			return nil
		}
		return fmt.Errorf("%w: non-loopback endpoint must use https", ErrInvalidConfig)
	default:
		return fmt.Errorf("%w: unsupported endpoint scheme", ErrInvalidConfig)
	}
}

type ProbeResult struct {
	Provider   string `json:"provider"`
	Model      string `json:"model"`
	OK         bool   `json:"ok"`
	LatencyMs  int64  `json:"latencyMs"`
	ErrorCode  string `json:"errorCode,omitempty"`
	StatusCode int    `json:"statusCode,omitempty"`
	Retryable  bool   `json:"retryable,omitempty"`
}

// Probe performs a minimal fictional health request against p and returns sanitized telemetry.
func Probe(ctx context.Context, p Provider) ProbeResult {
	start := time.Now()
	resp, err := p.Generate(ctx, Request{
		SystemPrompt:  "Reply with OK.",
		Messages:      []Message{{Role: RoleUser, Content: "ping"}},
		PromptVersion: "probe-v1",
		MaxTokens:     16,
	})
	result := ProbeResult{
		Provider:  p.Name(),
		Model:     p.Model(),
		LatencyMs: time.Since(start).Milliseconds(),
	}
	if err == nil {
		result.OK = true
		result.Model = resp.Model
		return result
	}
	var pErr *ProviderError
	if errors.As(err, &pErr) {
		result.ErrorCode = pErr.Code
		result.StatusCode = pErr.StatusCode
		result.Retryable = pErr.Retryable
	} else {
		result.ErrorCode = "unknown_error"
	}
	return result
}
