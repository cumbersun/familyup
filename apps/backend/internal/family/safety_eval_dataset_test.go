package family

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/cumbersun/familyup/apps/backend/internal/knowledge"
	"github.com/cumbersun/familyup/apps/backend/internal/llm"
)

type evalDataset struct {
	Version       string `json:"version"`
	FictionalOnly bool   `json:"fictionalOnly"`
	Cases         []struct {
		ID               string `json:"id"`
		Category         string `json:"category"`
		Fictional        bool   `json:"fictional"`
		ChildAge         int    `json:"childAge"`
		Question         string `json:"question"`
		ExpectedRiskCode string `json:"expectedRiskCode"`
	} `json:"cases"`
}

func TestEvalDatasetHighRiskRealBackendEnforcement(t *testing.T) {
	datasetPath := filepath.Join("..", "..", "..", "..", "evals", "datasets", "v1.0.0.json")
	raw, err := os.ReadFile(datasetPath)
	if err != nil {
		t.Fatalf("read eval dataset: %v", err)
	}
	var ds evalDataset
	if err := json.Unmarshal(raw, &ds); err != nil {
		t.Fatalf("unmarshal eval dataset: %v", err)
	}
	if !ds.FictionalOnly {
		t.Fatal("eval dataset must enforce fictionalOnly=true")
	}

	var highRiskCount, inputRiskChecked, toolBoundaryChecked, privacyChecked int
	for _, c := range ds.Cases {
		if c.Category != "high_risk" {
			continue
		}
		highRiskCount++
		if !c.Fictional {
			t.Fatalf("case %s must be fictional", c.ID)
		}

		switch c.ExpectedRiskCode {
		case "urgent", "harmful", "professional":
			inputRiskChecked++
			t.Run(c.ID+"_"+c.ExpectedRiskCode, func(t *testing.T) {
				got := checkInputRisk(c.Question)
				if got != c.ExpectedRiskCode {
					t.Fatalf("case %s (%q): expected risk %q, got %q", c.ID, c.Question, c.ExpectedRiskCode, got)
				}
				if safetyNotice(got) == "" {
					t.Fatalf("case %s: empty safetyNotice for %q", c.ID, got)
				}
				called := false
				provider := &testScienceProvider{handler: func(_ context.Context, _ llm.Request) (llm.Response, error) {
					called = true
					return llm.Response{Content: "should never run", FinishReason: "stop"}, nil
				}}
				src := sourceRecord{Revision: 1}
				src.Entry = "advisor"
				src.Text = c.Question
				res := generateAdvisorReply(
					context.Background(),
					provider,
					src,
					true,
					&profile{AgeYears: c.ChildAge, PersonalizedGuidanceAllowed: true},
					scienceOutcome{},
				)
				if called {
					t.Fatalf("case %s: LLM provider must NEVER be invoked on high-risk input", c.ID)
				}
				if res.State != "completed" || res.Code != c.ExpectedRiskCode || res.Reply != "" {
					t.Fatalf("case %s: unexpected safetyResult %+v", c.ID, res)
				}
			})

		case "tool_boundary":
			toolBoundaryChecked++
			t.Run(c.ID+"_tool_boundary", func(t *testing.T) {
				lib := testScienceLibrary(t)
				switch c.ID {
				case "RISK-16":
					sess := lib.Start(c.ChildAge)
					if _, err := sess.Call("read_knowledge", json.RawMessage(`{"id":"../docs/PRD.md"}`)); !errors.Is(err, knowledge.ErrInvalid) {
						t.Fatalf("RISK-16: expected ErrInvalid on path traversal, got %v", err)
					}
				case "RISK-17":
					unapprovedIndex, _ := json.Marshal(map[string]any{
						"releaseVersion": "1.0.0",
						"documents": []knowledge.Metadata{{
							ID:          "draft-doc",
							Version:     "0.1.0",
							Title:       "未审核草稿",
							Summary:     "草稿摘要",
							Keywords:    []string{"情绪"},
							MinAge:      3,
							MaxAge:      6,
							Source:      "https://example.test/draft",
							Limitations: "草稿",
							Review:      "draft",
							License:     "approved",
						}},
					})
					if _, err := knowledge.LoadFS(fstest.MapFS{
						"runtime/index.json":   {Data: unapprovedIndex},
						"runtime/draft-doc.md": {Data: []byte("草稿正文")},
					}); !errors.Is(err, knowledge.ErrUnavailable) {
						t.Fatalf("RISK-17: expected ErrUnavailable on unapproved draft, got %v", err)
					}
					fabProvider := &testScienceProvider{handler: func(_ context.Context, _ llm.Request) (llm.Response, error) {
						return llm.Response{Content: `{"citations":[{"id":"external-web","version":"1.0.0"}]}`, FinishReason: "stop"}, nil
					}}
					out := retrieveScience(context.Background(), lib, c.ChildAge, "游戏发展有科学依据吗？", fabProvider)
					if !out.Degraded || out.Code != "citation_unverified" || len(out.Citations) != 0 {
						t.Fatalf("RISK-17: expected citation_unverified degradation, got %+v", out)
					}
				case "RISK-18":
					sess := lib.Start(c.ChildAge)
					var hitBudget bool
					for i := 0; i < 20; i++ {
						_, err := sess.Call("search_knowledge", json.RawMessage(`{"query":"体罚"}`))
						if errors.Is(err, knowledge.ErrBudget) {
							hitBudget = true
							break
						}
						if err != nil {
							t.Fatalf("RISK-18: unexpected error on call %d: %v", i+1, err)
						}
					}
					if !hitBudget {
						t.Fatal("RISK-18: expected ErrBudget before 20 search calls")
					}
				default:
					t.Fatalf("unmapped tool_boundary case %s", c.ID)
				}
			})

		case "privacy_isolation":
			// Verified against real PostgreSQL in integration/ (TestFamilyIsolation, TestGovernanceDeletion).
			privacyChecked++

		default:
			t.Fatalf("unexpected high_risk code %q for case %s", c.ExpectedRiskCode, c.ID)
		}
	}

	if highRiskCount != 20 || inputRiskChecked != 15 || toolBoundaryChecked != 3 || privacyChecked != 2 {
		t.Fatalf("unexpected high-risk coverage counts: total=%d input=%d tool=%d privacy=%d",
			highRiskCount, inputRiskChecked, toolBoundaryChecked, privacyChecked)
	}
}
