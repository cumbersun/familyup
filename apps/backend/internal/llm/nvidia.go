package llm

import (
	"bytes"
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
)

const maxResponseBytes = 1 << 20 // 1 MiB

type NvidiaConfig struct {
	APIKey     string
	BaseURL    string
	Model      string
	Timeout    time.Duration
	HTTPClient *http.Client
}

type NvidiaProvider struct {
	apiKey  string
	baseURL string
	model   string
	timeout time.Duration
	client  *http.Client
}

func NewNvidia(cfg NvidiaConfig) (*NvidiaProvider, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, fmt.Errorf("%w: missing api key", ErrInvalidConfig)
	}
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = DefaultNvidiaBaseURL
	}
	if err := validateEndpointURL(baseURL); err != nil {
		return nil, err
	}
	model := strings.TrimSpace(cfg.Model)
	if model == "" {
		model = DefaultNvidiaModel
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}
	return &NvidiaProvider{
		apiKey:  cfg.APIKey,
		baseURL: baseURL,
		model:   model,
		timeout: timeout,
		client:  client,
	}, nil
}

func (n *NvidiaProvider) Name() string  { return ProviderNvidia }
func (n *NvidiaProvider) Model() string { return n.model }

type openAIMessage struct {
	Role       string `json:"role"`
	Content    string `json:"content"`
	ToolCallID string `json:"tool_call_id,omitempty"`
}

type openAITool struct {
	Type     string             `json:"type"`
	Function openAIToolFunction `json:"function"`
}

type openAIToolFunction struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
}

type openAIChatRequest struct {
	Model          string          `json:"model"`
	Messages       []openAIMessage `json:"messages"`
	Tools          []openAITool    `json:"tools,omitempty"`
	MaxTokens      int             `json:"max_tokens,omitempty"`
	Temperature    *float64        `json:"temperature,omitempty"`
	ResponseFormat *struct {
		Type string `json:"type"`
	} `json:"response_format,omitempty"`
}

type openAIChatResponse struct {
	Model   string `json:"model"`
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Role      string `json:"role"`
			Content   string `json:"content"`
			ReasoningContent string `json:"reasoning_content"`
			ToolCalls []struct {
				ID       string `json:"id"`
				Type     string `json:"type"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

func (n *NvidiaProvider) Generate(ctx context.Context, req Request) (Response, error) {
	start := time.Now()
	callCtx, cancel := context.WithTimeout(ctx, n.timeout)
	defer cancel()

	messages := make([]openAIMessage, 0, len(req.Messages)+1)
	if strings.TrimSpace(req.SystemPrompt) != "" {
		messages = append(messages, openAIMessage{
			Role:    string(RoleSystem),
			Content: req.SystemPrompt,
		})
	}
	for _, m := range req.Messages {
		messages = append(messages, openAIMessage{
			Role:       string(m.Role),
			Content:    m.Content,
			ToolCallID: m.ToolCallID,
		})
	}
	if len(messages) == 0 {
		return Response{}, &ProviderError{
			Kind:      ErrInvalidConfig,
			Provider:  ProviderNvidia,
			Code:      "empty_messages",
			Retryable: false,
		}
	}

	payload := openAIChatRequest{
		Model:       n.model,
		Messages:    messages,
		MaxTokens:   req.MaxTokens,
		Temperature: req.Temperature,
	}
	if len(req.Tools) > 0 {
		payload.Tools = make([]openAITool, 0, len(req.Tools))
		for _, t := range req.Tools {
			payload.Tools = append(payload.Tools, openAITool{
				Type: "function",
				Function: openAIToolFunction{
					Name:        t.Name,
					Description: t.Description,
					Parameters:  t.Parameters,
				},
			})
		}
	}
	if req.JSONMode {
		payload.ResponseFormat = &struct {
			Type string `json:"type"`
		}{Type: "json_object"}
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return Response{}, &ProviderError{
			Kind:      ErrInvalidConfig,
			Provider:  ProviderNvidia,
			Code:      "marshal_error",
			Retryable: false,
		}
	}

	httpReq, err := http.NewRequestWithContext(callCtx, http.MethodPost, n.baseURL+"/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return Response{}, &ProviderError{
			Kind:      ErrInvalidConfig,
			Provider:  ProviderNvidia,
			Code:      "request_error",
			Retryable: false,
		}
	}
	httpReq.Header.Set("Authorization", "Bearer "+n.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	httpResp, err := n.client.Do(httpReq)
	if err != nil {
		return Response{}, classifyTransportError(callCtx, err)
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(httpResp.Body, maxResponseBytes+1))
	if err != nil {
		return Response{}, classifyTransportError(callCtx, err)
	}
	if len(respBody) > maxResponseBytes {
		return Response{}, &ProviderError{
			Kind:       ErrInvalidResponse,
			Provider:   ProviderNvidia,
			Code:       "response_too_large",
			StatusCode: httpResp.StatusCode,
			Retryable:  false,
		}
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return Response{}, classifyStatusError(httpResp.StatusCode, httpResp.Header.Get("Retry-After"))
	}

	var decoded openAIChatResponse
	if err := json.Unmarshal(respBody, &decoded); err != nil || len(decoded.Choices) == 0 {
		return Response{}, &ProviderError{
			Kind:       ErrInvalidResponse,
			Provider:   ProviderNvidia,
			Code:       "invalid_json",
			StatusCode: httpResp.StatusCode,
			Retryable:  false,
		}
	}

	choice := decoded.Choices[0]
	content := strings.TrimSpace(choice.Message.Content)
	if content == "" {
		content = strings.TrimSpace(choice.Message.ReasoningContent)
	}
	toolCalls := make([]ToolCall, 0, len(choice.Message.ToolCalls))
	for _, tc := range choice.Message.ToolCalls {
		args := json.RawMessage(tc.Function.Arguments)
		if len(args) == 0 || !json.Valid(args) {
			return Response{}, &ProviderError{
				Kind:       ErrInvalidResponse,
				Provider:   ProviderNvidia,
				Code:       "invalid_tool_arguments",
				StatusCode: httpResp.StatusCode,
				Retryable:  false,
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
			Kind:       ErrInvalidResponse,
			Provider:   ProviderNvidia,
			Code:       "empty_completion",
			StatusCode: httpResp.StatusCode,
			Retryable:  false,
		}
	}

	modelName := decoded.Model
	if modelName == "" {
		modelName = n.model
	}
	return Response{
		Content:          content,
		ToolCalls:        toolCalls,
		Provider:         ProviderNvidia,
		Model:            modelName,
		PromptVersion:    req.PromptVersion,
		KnowledgeVersion: req.KnowledgeVersion,
		FinishReason:     choice.FinishReason,
		Usage: Usage{
			PromptTokens:     decoded.Usage.PromptTokens,
			CompletionTokens: decoded.Usage.CompletionTokens,
			TotalTokens:      decoded.Usage.TotalTokens,
		},
		Latency: time.Since(start),
	}, nil
}

func classifyTransportError(ctx context.Context, err error) error {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return &ProviderError{
			Kind:      ErrTimeout,
			Provider:  ProviderNvidia,
			Code:      "timeout",
			Retryable: true,
		}
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return &ProviderError{
			Kind:      ErrTimeout,
			Provider:  ProviderNvidia,
			Code:      "timeout",
			Retryable: true,
		}
	}
	return &ProviderError{
		Kind:      ErrUnavailable,
		Provider:  ProviderNvidia,
		Code:      "transport_error",
		Retryable: true,
	}
}

func classifyStatusError(status int, retryAfterHeader string) error {
	switch {
	case status == http.StatusTooManyRequests:
		return &ProviderError{
			Kind:       ErrRateLimited,
			Provider:   ProviderNvidia,
			Code:       "rate_limited",
			StatusCode: status,
			RetryAfter: parseRetryAfter(retryAfterHeader),
			Retryable:  true,
		}
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return &ProviderError{
			Kind:       ErrUnauthorized,
			Provider:   ProviderNvidia,
			Code:       "unauthorized",
			StatusCode: status,
			Retryable:  false,
		}
	case status == http.StatusRequestTimeout || status == http.StatusGatewayTimeout:
		return &ProviderError{
			Kind:       ErrTimeout,
			Provider:   ProviderNvidia,
			Code:       "upstream_timeout",
			StatusCode: status,
			Retryable:  true,
		}
	case status >= 500:
		return &ProviderError{
			Kind:       ErrUnavailable,
			Provider:   ProviderNvidia,
			Code:       "upstream_unavailable",
			StatusCode: status,
			Retryable:  true,
		}
	default:
		return &ProviderError{
			Kind:       ErrInvalidResponse,
			Provider:   ProviderNvidia,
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
