package stt

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	ProviderMock             = "mock"
	ProviderOpenAICompatible = "openai_compatible"

	DefaultModel      = "whisper-1"
	DefaultTimeout    = 30 * time.Second
	MaxAudioBytes     = 5 * 1024 * 1024
	MaxResponseBytes  = 1 * 1024 * 1024
	MockTranscript    = "模拟语音转写：孩子今天在家里主动整理了自己的绘本。"
)

var (
	ErrInvalidConfig = errors.New("invalid stt configuration")
	ErrInvalidInput  = errors.New("invalid stt audio input")
	ErrUnauthorized  = errors.New("stt authentication failed")
	ErrRateLimited   = errors.New("stt rate limited")
	ErrTimeout       = errors.New("stt request timed out")
	ErrUnavailable   = errors.New("stt provider unavailable")
)

var allowedMimeTypes = map[string]string{
	"audio/m4a":  "m4a",
	"audio/mp4":  "m4a",
	"audio/wav":  "wav",
	"audio/mpeg": "mp3",
	"audio/webm": "webm",
	"audio/ogg":  "ogg",
	"audio/aac":  "aac",
}

type Request struct {
	Audio    []byte
	MimeType string
	Language string
}

type Result struct {
	Text      string `json:"text"`
	Provider  string `json:"provider"`
	Simulated bool   `json:"simulated"`
	Notice    string `json:"notice,omitempty"`
}

type Provider interface {
	Name() string
	Simulated() bool
	Transcribe(ctx context.Context, req Request) (Result, error)
}

type Config struct {
	Provider string
	APIKey   string
	BaseURL  string
	Model    string
	Timeout  time.Duration
}

// ConfigFromEnv reads server-side STT configuration from environment variables.
// API keys remain strictly on the server and are never exposed to clients.
func ConfigFromEnv() (Config, error) {
	cfg := Config{
		Provider: strings.ToLower(strings.TrimSpace(os.Getenv("FAMILYUP_STT_PROVIDER"))),
		APIKey:   strings.TrimSpace(os.Getenv("FAMILYUP_STT_API_KEY")),
		BaseURL:  strings.TrimSpace(os.Getenv("FAMILYUP_STT_BASE_URL")),
		Model:    strings.TrimSpace(os.Getenv("FAMILYUP_STT_MODEL")),
		Timeout:  DefaultTimeout,
	}
	if cfg.Provider == "" {
		cfg.Provider = ProviderMock
	}
	if cfg.Model == "" {
		cfg.Model = DefaultModel
	}
	if raw := strings.TrimSpace(os.Getenv("FAMILYUP_STT_TIMEOUT")); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			return Config{}, fmt.Errorf("%w: invalid FAMILYUP_STT_TIMEOUT", ErrInvalidConfig)
		}
		cfg.Timeout = d
	}
	return cfg, nil
}

func New(cfg Config) (Provider, error) {
	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	if provider == "" {
		provider = ProviderMock
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	switch provider {
	case ProviderMock:
		return &mockProvider{}, nil
	case ProviderOpenAICompatible:
		if strings.TrimSpace(cfg.APIKey) == "" {
			return nil, fmt.Errorf("%w: FAMILYUP_STT_API_KEY is required", ErrInvalidConfig)
		}
		if err := validateBaseURL(cfg.BaseURL); err != nil {
			return nil, err
		}
		model := strings.TrimSpace(cfg.Model)
		if model == "" {
			model = DefaultModel
		}
		return &openAICompatibleProvider{
			apiKey:  cfg.APIKey,
			baseURL: strings.TrimRight(cfg.BaseURL, "/"),
			model:   model,
			client:  &http.Client{Timeout: timeout},
		}, nil
	default:
		return nil, fmt.Errorf("%w: unsupported stt provider %q", ErrInvalidConfig, provider)
	}
}

func validateBaseURL(raw string) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" {
		return fmt.Errorf("%w: invalid stt base url", ErrInvalidConfig)
	}
	switch parsed.Scheme {
	case "https":
		return nil
	case "http":
		host := parsed.Hostname()
		if host == "127.0.0.1" || host == "localhost" || host == "::1" {
			return nil
		}
		return fmt.Errorf("%w: non-loopback stt endpoint must use https", ErrInvalidConfig)
	default:
		return fmt.Errorf("%w: unsupported stt endpoint scheme", ErrInvalidConfig)
	}
}

func validateRequest(req Request) (string, error) {
	if len(req.Audio) == 0 || len(req.Audio) > MaxAudioBytes {
		return "", ErrInvalidInput
	}
	mimeType := strings.ToLower(strings.TrimSpace(req.MimeType))
	if idx := strings.Index(mimeType, ";"); idx >= 0 {
		mimeType = strings.TrimSpace(mimeType[:idx])
	}
	ext, ok := allowedMimeTypes[mimeType]
	if !ok {
		return "", ErrInvalidInput
	}
	return ext, nil
}

type mockProvider struct{}

func (m *mockProvider) Name() string    { return ProviderMock }
func (m *mockProvider) Simulated() bool { return true }

func (m *mockProvider) Transcribe(_ context.Context, req Request) (Result, error) {
	if _, err := validateRequest(req); err != nil {
		return Result{}, err
	}
	return Result{
		Text:      MockTranscript,
		Provider:  ProviderMock,
		Simulated: true,
		Notice:    "当前为模拟语音转文字结果，请检查和编辑后再保存。录音仅临时处理，不会长期存储。",
	}, nil
}

type openAICompatibleProvider struct {
	apiKey  string
	baseURL string
	model   string
	client  *http.Client
}

func (p *openAICompatibleProvider) Name() string    { return ProviderOpenAICompatible }
func (p *openAICompatibleProvider) Simulated() bool { return false }

func (p *openAICompatibleProvider) Transcribe(ctx context.Context, req Request) (Result, error) {
	ext, err := validateRequest(req)
	if err != nil {
		return Result{}, err
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "audio."+ext)
	if err != nil {
		return Result{}, ErrUnavailable
	}
	if _, err := part.Write(req.Audio); err != nil {
		return Result{}, ErrUnavailable
	}
	_ = writer.WriteField("model", p.model)
	lang := strings.TrimSpace(req.Language)
	if lang == "" {
		lang = "zh"
	}
	_ = writer.WriteField("language", lang)
	if err := writer.Close(); err != nil {
		return Result{}, ErrUnavailable
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/audio/transcriptions", &body)
	if err != nil {
		return Result{}, ErrUnavailable
	}
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := p.client.Do(httpReq)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || os.IsTimeout(err) {
			return Result{}, ErrTimeout
		}
		return Result{}, ErrUnavailable
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return Result{}, ErrUnauthorized
	case resp.StatusCode == http.StatusTooManyRequests:
		return Result{}, ErrRateLimited
	case resp.StatusCode < 200 || resp.StatusCode >= 300:
		return Result{}, ErrUnavailable
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponseBytes+1))
	if err != nil || len(raw) > MaxResponseBytes {
		return Result{}, ErrUnavailable
	}
	var payload struct {
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &payload) != nil || strings.TrimSpace(payload.Text) == "" {
		return Result{}, ErrUnavailable
	}
	return Result{
		Text:      strings.TrimSpace(payload.Text),
		Provider:  ProviderOpenAICompatible,
		Simulated: false,
	}, nil
}
