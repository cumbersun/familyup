package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/packages/param"
	"github.com/openai/openai-go/shared"
)

const maxResponseBytes = 1 << 20 // 1 MiB

type OpenAICompatibleConfig struct {
	ProviderName string
	APIKey       string
	BaseURL      string
	Model        string
	Timeout      time.Duration
	HTTPClient   *http.Client
}

// OpenAICompatibleProvider adapts any OpenAI Chat Completions compatible upstream
// (NVIDIA NIM, OpenAI, DeepSeek, etc.) using the official openai-go SDK.
type OpenAICompatibleProvider struct {
	providerName string
	model        string
	timeout      time.Duration
	client       openai.Client
}

// NvidiaConfig keeps backwards-compatible configuration for NVIDIA NIM endpoints.
type NvidiaConfig struct {
	APIKey     string
	BaseURL    string
	Model      string
	Timeout    time.Duration
	HTTPClient *http.Client
}

// NvidiaProvider aliases the shared OpenAI-compatible adapter for NVIDIA NIM.
type NvidiaProvider = OpenAICompatibleProvider

func NewNvidia(cfg NvidiaConfig) (*NvidiaProvider, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = DefaultNvidiaBaseURL
	}
	model := strings.TrimSpace(cfg.Model)
	if model == "" {
		model = DefaultNvidiaModel
	}
	return NewOpenAICompatible(OpenAICompatibleConfig{
		ProviderName: ProviderNvidia,
		APIKey:       cfg.APIKey,
		BaseURL:      baseURL,
		Model:        model,
		Timeout:      cfg.Timeout,
		HTTPClient:   cfg.HTTPClient,
	})
}

func NewOpenAICompatible(cfg OpenAICompatibleConfig) (*OpenAICompatibleProvider, error) {
	providerName := strings.ToLower(strings.TrimSpace(cfg.ProviderName))
	if providerName == "" {
		providerName = ProviderOpenAICompatible
	}
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, fmt.Errorf("%w: missing api key", ErrInvalidConfig)
	}
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("%w: missing base URL", ErrInvalidConfig)
	}
	if err := validateEndpointURL(baseURL); err != nil {
		return nil, err
	}
	model := strings.TrimSpace(cfg.Model)
	if model == "" {
		return nil, fmt.Errorf("%w: missing model", ErrInvalidConfig)
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	baseClient := cfg.HTTPClient
	if baseClient == nil {
		baseClient = &http.Client{Timeout: timeout}
	}
	wrappedClient := *baseClient
	wrappedClient.Transport = &limitedBodyTransport{
		base:     baseClient.Transport,
		maxBytes: maxResponseBytes,
	}

	client := openai.NewClient(
		option.WithAPIKey(cfg.APIKey),
		option.WithBaseURL(baseURL+"/"),
		option.WithHTTPClient(&wrappedClient),
		option.WithMaxRetries(0),
	)

	return &OpenAICompatibleProvider{
		providerName: providerName,
		model:        model,
		timeout:      timeout,
		client:       client,
	}, nil
}

func (p *OpenAICompatibleProvider) Name() string  { return p.providerName }
func (p *OpenAICompatibleProvider) Model() string { return p.model }

func (p *OpenAICompatibleProvider) Generate(ctx context.Context, req Request) (Response, error) {
	start := time.Now()
	callCtx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	messages := make([]openai.ChatCompletionMessageParamUnion, 0, len(req.Messages)+1)
	if strings.TrimSpace(req.SystemPrompt) != "" {
		messages = append(messages, openai.SystemMessage(req.SystemPrompt))
	}
	for _, m := range req.Messages {
		switch m.Role {
		case RoleSystem:
			messages = append(messages, openai.SystemMessage(m.Content))
		case RoleUser:
			messages = append(messages, openai.UserMessage(m.Content))
		case RoleAssistant:
			messages = append(messages, openai.AssistantMessage(m.Content))
		case RoleTool:
			messages = append(messages, openai.ToolMessage(m.Content, m.ToolCallID))
		default:
			return Response{}, &ProviderError{
				Kind:      ErrInvalidConfig,
				Provider:  p.providerName,
				Code:      "invalid_role",
				Retryable: false,
			}
		}
	}
	if len(messages) == 0 {
		return Response{}, &ProviderError{
			Kind:      ErrInvalidConfig,
			Provider:  p.providerName,
			Code:      "empty_messages",
			Retryable: false,
		}
	}

	params := openai.ChatCompletionNewParams{
		Model:    shared.ChatModel(p.model),
		Messages: messages,
	}
	if req.MaxTokens > 0 {
		params.MaxTokens = param.NewOpt(int64(req.MaxTokens))
	}
	if req.Temperature != nil {
		params.Temperature = param.NewOpt(*req.Temperature)
	}
	if len(req.Tools) > 0 {
		tools := make([]openai.ChatCompletionToolParam, 0, len(req.Tools))
		for _, t := range req.Tools {
			fn := shared.FunctionDefinitionParam{
				Name: t.Name,
			}
			if t.Description != "" {
				fn.Description = param.NewOpt(t.Description)
			}
			if len(t.Parameters) > 0 {
				var parsed shared.FunctionParameters
				if err := json.Unmarshal(t.Parameters, &parsed); err != nil {
					return Response{}, &ProviderError{
						Kind:      ErrInvalidConfig,
						Provider:  p.providerName,
						Code:      "invalid_tool_parameters",
						Retryable: false,
					}
				}
				fn.Parameters = parsed
			}
			tools = append(tools, openai.ChatCompletionToolParam{Function: fn})
		}
		params.Tools = tools
	}
	if req.JSONMode {
		jsonObj := shared.NewResponseFormatJSONObjectParam()
		params.ResponseFormat = openai.ChatCompletionNewParamsResponseFormatUnion{
			OfJSONObject: &jsonObj,
		}
	}

	completion, err := p.client.Chat.Completions.New(callCtx, params)
	if err != nil {
		return Response{}, p.classifyError(callCtx, err)
	}
	if completion == nil || len(completion.Choices) == 0 {
		return Response{}, &ProviderError{
			Kind:      ErrInvalidResponse,
			Provider:  p.providerName,
			Code:      "invalid_json",
			Retryable: false,
		}
	}

	choice := completion.Choices[0]
	// Never fall back to reasoning_content; strip any inline <think>...</think> blocks
	// and reject unclosed thinking tags.
	content, err := StripThinking(choice.Message.Content)
	if err != nil {
		return Response{}, &ProviderError{
			Kind:      ErrInvalidResponse,
			Provider:  p.providerName,
			Code:      "unclosed_thinking",
			Retryable: false,
		}
	}

	toolCalls := make([]ToolCall, 0, len(choice.Message.ToolCalls))
	for _, tc := range choice.Message.ToolCalls {
		args := json.RawMessage(tc.Function.Arguments)
		if len(args) == 0 || !json.Valid(args) {
			return Response{}, &ProviderError{
				Kind:      ErrInvalidResponse,
				Provider:  p.providerName,
				Code:      "invalid_tool_arguments",
				Retryable: false,
			}
		}
		toolCalls = append(toolCalls, ToolCall{
			ID:        tc.ID,
			Name:      tc.Function.Name,
			Arguments: args,
		})
	}
	if content == "" && len(toolCalls) == 0 {
		return Response{}, &ProviderError{
			Kind:      ErrInvalidResponse,
			Provider:  p.providerName,
			Code:      "empty_completion",
			Retryable: false,
		}
	}

	modelName := completion.Model
	if modelName == "" {
		modelName = p.model
	}
	return Response{
		Content:          content,
		ToolCalls:        toolCalls,
		Provider:         p.providerName,
		Model:            modelName,
		PromptVersion:    req.PromptVersion,
		KnowledgeVersion: req.KnowledgeVersion,
		FinishReason:     choice.FinishReason,
		Usage: Usage{
			PromptTokens:     int(completion.Usage.PromptTokens),
			CompletionTokens: int(completion.Usage.CompletionTokens),
			TotalTokens:      int(completion.Usage.TotalTokens),
		},
		Latency: time.Since(start),
	}, nil
}

var errResponseTooLarge = errors.New("llm response exceeds maximum size")

type limitedBodyTransport struct {
	base     http.RoundTripper
	maxBytes int64
}

func (t *limitedBodyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	rt := t.base
	if rt == nil {
		rt = http.DefaultTransport
	}
	resp, err := rt.RoundTrip(req)
	if err != nil || resp == nil || resp.Body == nil {
		return resp, err
	}
	resp.Body = &sizeLimitedReadCloser{
		rc:       resp.Body,
		maxBytes: t.maxBytes,
	}
	return resp, nil
}

type sizeLimitedReadCloser struct {
	rc       io.ReadCloser
	read     int64
	maxBytes int64
}

func (s *sizeLimitedReadCloser) Read(p []byte) (int, error) {
	n, err := s.rc.Read(p)
	s.read += int64(n)
	if s.read > s.maxBytes {
		return 0, errResponseTooLarge
	}
	return n, err
}

func (s *sizeLimitedReadCloser) Close() error {
	return s.rc.Close()
}

func (p *OpenAICompatibleProvider) classifyError(ctx context.Context, err error) error {
	if errors.Is(err, errResponseTooLarge) {
		return &ProviderError{
			Kind:      ErrInvalidResponse,
			Provider:  p.providerName,
			Code:      "response_too_large",
			Retryable: false,
		}
	}
	var apiErr *openai.Error
	if errors.As(err, &apiErr) {
		retryAfter := ""
		if apiErr.Response != nil {
			retryAfter = apiErr.Response.Header.Get("Retry-After")
		}
		return classifyStatusError(p.providerName, apiErr.StatusCode, retryAfter)
	}
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &syntaxErr) || errors.As(err, &typeErr) || strings.Contains(strings.ToLower(err.Error()), "content-type") || strings.Contains(strings.ToLower(err.Error()), "content type") {
		return &ProviderError{
			Kind:      ErrInvalidResponse,
			Provider:  p.providerName,
			Code:      "invalid_json",
			Retryable: false,
		}
	}
	return classifyTransportError(p.providerName, ctx, err)
}

func classifyTransportError(provider string, ctx context.Context, err error) error {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return &ProviderError{
			Kind:      ErrTimeout,
			Provider:  provider,
			Code:      "timeout",
			Retryable: true,
		}
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return &ProviderError{
			Kind:      ErrTimeout,
			Provider:  provider,
			Code:      "timeout",
			Retryable: true,
		}
	}
	return &ProviderError{
		Kind:      ErrUnavailable,
		Provider:  provider,
		Code:      "transport_error",
		Retryable: true,
	}
}

func classifyStatusError(provider string, status int, retryAfterHeader string) error {
	switch {
	case status == http.StatusTooManyRequests:
		return &ProviderError{
			Kind:       ErrRateLimited,
			Provider:   provider,
			Code:       "rate_limited",
			StatusCode: status,
			RetryAfter: parseRetryAfter(retryAfterHeader),
			Retryable:  true,
		}
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return &ProviderError{
			Kind:       ErrUnauthorized,
			Provider:   provider,
			Code:       "unauthorized",
			StatusCode: status,
			Retryable:  false,
		}
	case status == http.StatusRequestTimeout || status == http.StatusGatewayTimeout:
		return &ProviderError{
			Kind:       ErrTimeout,
			Provider:   provider,
			Code:       "upstream_timeout",
			StatusCode: status,
			Retryable:  true,
		}
	case status >= 500:
		return &ProviderError{
			Kind:       ErrUnavailable,
			Provider:   provider,
			Code:       "upstream_unavailable",
			StatusCode: status,
			Retryable:  true,
		}
	default:
		return &ProviderError{
			Kind:       ErrInvalidResponse,
			Provider:   provider,
			Code:       "upstream_rejected",
			StatusCode: status,
			Retryable:  false,
		}
	}
}

func parseRetryAfter(raw string) time.Duration {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	if secs, err := strconv.Atoi(raw); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	if when, err := http.ParseTime(raw); err == nil {
		if d := time.Until(when); d > 0 {
			return d
		}
	}
	return 0
}
