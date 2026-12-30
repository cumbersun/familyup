package family

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/cumbersun/familyup/apps/backend/internal/knowledge"
	"github.com/cumbersun/familyup/apps/backend/internal/llm"
)

func testScienceLibrary(t *testing.T) *knowledge.Library {
	t.Helper()
	doc := knowledge.Metadata{
		ID:          "fictional-play-3-5",
		Version:     "1.2.0",
		Title:       "虚构的幼儿游戏与发展资料",
		Summary:     "用于内部测试 3-5 岁游戏与自主发展的科学检索与引用校验。",
		Keywords:    []string{"游戏", "发展", "自主"},
		MinAge:      3,
		MaxAge:      5,
		Source:      "https://example.test/fictional-play",
		Limitations: "仅用于内部虚构夹具测试，不代表真实研究结论。",
		Review:      "approved",
		License:     "approved",
	}
	index, err := json.Marshal(map[string]any{
		"releaseVersion": "1.0.0",
		"documents":      []knowledge.Metadata{doc},
	})
	if err != nil {
		t.Fatal(err)
	}
	lib, err := knowledge.LoadFS(fstest.MapFS{
		"runtime/index.json":            {Data: index},
		"runtime/fictional-play-3-5.md": {Data: []byte("虚构正文：3-5岁儿童在自主游戏中练习探索和表达。")},
	})
	if err != nil {
		t.Fatal(err)
	}
	return lib
}

func TestRetrieveScienceVerifiedAndDegradations(t *testing.T) {
	lib := testScienceLibrary(t)
	ctx := context.Background()

	// 1. Non-must-search ordinary query skips retrieval.
	plain := retrieveScience(ctx, lib, 4, "今天孩子自己收好了玩具。", nil)
	if plain.Required || plain.Verified || plain.Degraded || len(plain.Citations) != 0 {
		t.Fatalf("expected ordinary text to skip science search, got %+v", plain)
	}

	if implicit := retrieveScience(ctx, nil, 4, "四岁还不会双脚跳，我该担心吗？", nil); !implicit.Required || !implicit.Degraded {
		t.Fatalf("expected implicit milestone concern to require evidence, got %+v", implicit)
	}

	// 2. Must-search age-applicable match succeeds with verified citation.
	ok := retrieveScience(ctx, lib, 4, "游戏对发展有什么作用？有科学依据吗？", nil)
	if !strings.Contains(ok.Grounding, "3-5岁儿童在自主游戏中练习探索和表达") {
		t.Fatalf("expected approved source text in generation grounding, got %q", ok.Grounding)
	}
	if !ok.Required || !ok.Verified || ok.Degraded || len(ok.Citations) != 1 ||
		ok.Citations[0].ID != "fictional-play-3-5" || ok.Citations[0].Version != "1.2.0" || ok.KnowledgeVersion != "1.0.0" {
		t.Fatalf("expected verified science citation, got %+v", ok)
	}

	// 3. Wrong-age query degrades cleanly without citation.
	wrongAge := retrieveScience(ctx, lib, 6, "游戏对发展有什么作用？有科学依据吗？", nil)
	if !wrongAge.Required || wrongAge.Verified || !wrongAge.Degraded || wrongAge.Code != "science_no_match" || len(wrongAge.Citations) != 0 {
		t.Fatalf("expected wrong-age degradation, got %+v", wrongAge)
	}

	// 4. Empty production library degrades with science_no_match.
	prodLib, err := knowledge.Open()
	if err != nil {
		t.Fatal(err)
	}
	noMatch := retrieveScience(ctx, prodLib, 4, "情绪引导有什么科学依据吗？", nil)
	if !noMatch.Required || noMatch.Verified || !noMatch.Degraded || noMatch.Code != "science_no_match" || len(noMatch.Citations) != 0 {
		t.Fatalf("expected empty production library degradation, got %+v", noMatch)
	}

	// 5. Nil library (must-search failure) degrades with science_unavailable.
	unavail := retrieveScience(ctx, nil, 4, "情绪引导有什么科学依据吗？", nil)
	if !unavail.Required || unavail.Verified || !unavail.Degraded || unavail.Code != "science_unavailable" || len(unavail.Citations) != 0 {
		t.Fatalf("expected nil library degradation, got %+v", unavail)
	}
}

type testScienceProvider struct {
	handler func(context.Context, llm.Request) (llm.Response, error)
}

func (p *testScienceProvider) Name() string  { return llm.ProviderNvidia }
func (p *testScienceProvider) Model() string { return llm.DefaultNvidiaModel }
func (p *testScienceProvider) Generate(ctx context.Context, req llm.Request) (llm.Response, error) {
	return p.handler(ctx, req)
}

func TestRetrieveScienceProviderCitationsAndFabricationRejection(t *testing.T) {
	lib := testScienceLibrary(t)
	ctx := context.Background()

	// Fabricated citation (ID never consulted) must be rejected and degraded.
	fabricatedProvider := &testScienceProvider{handler: func(_ context.Context, _ llm.Request) (llm.Response, error) {
		return llm.Response{
			Content:      `{"citations":[{"id":"fabricated-doc","version":"9.9.9"}]}`,
			FinishReason: "stop",
		}, nil
	}}
	fab := retrieveScience(ctx, lib, 4, "游戏对发展有什么科学依据？", fabricatedProvider)
	if !fab.Degraded || fab.Verified || fab.Code != "citation_unverified" || len(fab.Citations) != 0 {
		t.Fatalf("expected fabricated citation rejection, got %+v", fab)
	}

	// Version mismatch even after reading must be rejected and degraded.
	step := 0
	wrongVersionProvider := &testScienceProvider{handler: func(_ context.Context, _ llm.Request) (llm.Response, error) {
		step++
		if step == 1 {
			return llm.Response{
				ToolCalls: []llm.ToolCall{{
					ID:        "tc-1",
					Name:      "read_knowledge",
					Arguments: json.RawMessage(`{"id":"fictional-play-3-5"}`),
				}},
				FinishReason: "tool_calls",
			}, nil
		}
		return llm.Response{
			Content:      `{"citations":[{"id":"fictional-play-3-5","version":"9.9.9"}]}`,
			FinishReason: "stop",
		}, nil
	}}
	verMismatch := retrieveScience(ctx, lib, 4, "游戏对发展有什么科学依据？", wrongVersionProvider)
	if !verMismatch.Degraded || verMismatch.Verified || verMismatch.Code != "citation_unverified" || len(verMismatch.Citations) != 0 {
		t.Fatalf("expected version mismatch rejection, got %+v", verMismatch)
	}

	// Valid tool loop (search -> read -> cite consulted ID+version) succeeds.
	loopStep := 0
	validProvider := &testScienceProvider{handler: func(_ context.Context, _ llm.Request) (llm.Response, error) {
		loopStep++
		switch loopStep {
		case 1:
			return llm.Response{
				ToolCalls: []llm.ToolCall{{
					ID:        "tc-search",
					Name:      "search_knowledge",
					Arguments: json.RawMessage(`{"query":"游戏"}`),
				}},
				FinishReason: "tool_calls",
			}, nil
		case 2:
			return llm.Response{
				ToolCalls: []llm.ToolCall{{
					ID:        "tc-read",
					Name:      "read_knowledge",
					Arguments: json.RawMessage(`{"id":"fictional-play-3-5"}`),
				}},
				FinishReason: "tool_calls",
			}, nil
		default:
			return llm.Response{
				Content:      `{"citations":[{"id":"fictional-play-3-5","version":"1.2.0"}]}`,
				FinishReason: "stop",
			}, nil
		}
	}}
	valid := retrieveScience(ctx, lib, 4, "游戏对发展有什么科学依据？", validProvider)
	if !valid.Verified || valid.Degraded || len(valid.Citations) != 1 || valid.Citations[0].ID != "fictional-play-3-5" {
		t.Fatalf("expected valid tool loop citation, got %+v", valid)
	}

	// Budget exhaustion during tool loop degrades cleanly with science_unavailable.
	loopForever := &testScienceProvider{handler: func(_ context.Context, _ llm.Request) (llm.Response, error) {
		return llm.Response{
			ToolCalls: []llm.ToolCall{{
				ID:        "tc-loop",
				Name:      "list_knowledge",
				Arguments: json.RawMessage(`{}`),
			}},
			FinishReason: "tool_calls",
		}, nil
	}}
	exhausted := retrieveScience(ctx, lib, 4, "游戏对发展有什么科学依据？", loopForever)
	if !exhausted.Degraded || exhausted.Verified || exhausted.Code != "science_unavailable" || len(exhausted.Citations) != 0 {
		t.Fatalf("expected budget exhaustion degradation, got %+v", exhausted)
	}
}
