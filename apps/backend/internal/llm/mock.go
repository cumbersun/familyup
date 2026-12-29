package llm

import (
	"context"
	"encoding/json"
	"time"
)

type MockOptions struct {
	Model     string
	Reply     string
	ToolCalls []ToolCall
	Delay     time.Duration
	Fault     error
	Handler   func(context.Context, Request) (Response, error)
}

type MockProvider struct {
	opts MockOptions
}

func NewMock(opts MockOptions) *MockProvider {
	if opts.Model == "" {
		opts.Model = "mock-familyup-v1"
	}
	if opts.Reply == "" {
		opts.Reply = "Simulated response for fictional testing."
	}
	return &MockProvider{opts: opts}
}

func (m *MockProvider) Name() string    { return ProviderMock }
func (m *MockProvider) Model() string   { return m.opts.Model }
func (m *MockProvider) Simulated() bool { return true }

func (m *MockProvider) Generate(ctx context.Context, req Request) (Response, error) {
	start := time.Now()
	if m.opts.Delay > 0 {
		select {
		case <-ctx.Done():
			return Response{}, &ProviderError{
				Kind:      ErrTimeout,
				Provider:  ProviderMock,
				Code:      "timeout",
				Retryable: true,
			}
		case <-time.After(m.opts.Delay):
		}
	}
	if err := ctx.Err(); err != nil {
		return Response{}, &ProviderError{
			Kind:      ErrTimeout,
			Provider:  ProviderMock,
			Code:      "timeout",
			Retryable: true,
		}
	}
	if m.opts.Fault != nil {
		return Response{}, m.opts.Fault
	}
	if m.opts.Handler != nil {
		resp, err := m.opts.Handler(ctx, req)
		if err != nil {
			return Response{}, err
		}
		resp.Provider = ProviderMock
		resp.Simulated = true
		if resp.Model == "" {
			resp.Model = m.opts.Model
		}
		if resp.PromptVersion == "" {
			resp.PromptVersion = req.PromptVersion
		}
		if resp.KnowledgeVersion == "" {
			resp.KnowledgeVersion = req.KnowledgeVersion
		}
		resp.Latency = time.Since(start)
		return resp, nil
	}

	content := m.opts.Reply
	if req.JSONMode && !json.Valid([]byte(content)) {
		encoded, _ := json.Marshal(map[string]any{
			"simulated": true,
			"message":   content,
		})
		content = string(encoded)
	}

	return Response{
		Content:          content,
		ToolCalls:        m.opts.ToolCalls,
		Provider:         ProviderMock,
		Model:            m.opts.Model,
		PromptVersion:    req.PromptVersion,
		KnowledgeVersion: req.KnowledgeVersion,
		Simulated:        true,
		FinishReason:     "stop",
		Usage: Usage{
			PromptTokens:     16,
			CompletionTokens: 12,
			TotalTokens:      28,
		},
		Latency: time.Since(start),
	}, nil
}
