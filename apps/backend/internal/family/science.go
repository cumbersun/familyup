package family

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/cumbersun/familyup/apps/backend/internal/knowledge"
	"github.com/cumbersun/familyup/apps/backend/internal/llm"
)

type scienceCitation struct {
	ID          string `json:"id"`
	Version     string `json:"version"`
	Title       string `json:"title,omitempty"`
	Source      string `json:"source,omitempty"`
	Limitations string `json:"limitations,omitempty"`
}

type scienceOutcome struct {
	Required         bool
	Verified         bool
	Degraded         bool
	Code             string
	Notice           string
	KnowledgeVersion string
	Citations        []scienceCitation
	Grounding        string
}

const scienceFallback = "可以先记录具体情境、孩子的反应和你已经尝试的方法。如持续担忧孩子的发展，可以带着这些记录咨询专业人员。"

func scienceGrounding(session *knowledge.Session, citations []scienceCitation) string {
	var evidence strings.Builder
	evidence.WriteString("\n涉及科学、适龄或效果的判断，只能依据以下已核验资料。保留资料的适用限制。资料无法支持判断时，只给一般性支持。\n")
	for _, citation := range citations {
		doc, ok := session.Consulted(citation.ID)
		if ok {
			evidence.WriteString(doc.Title + "\n" + doc.Markdown + "\n限制：" + doc.Limitations + "\n")
		}
	}
	return evidence.String()
}

var scienceMustSearchPattern = regexp.MustCompile(
	`里程碑|适龄|正常吗|同龄|发展水平|大运动|精细动作|语言发育|几岁应该|这个年龄|` +
		`科学依据|研究表明|循证|有效吗|管用吗|心理学|依恋|情绪引导|正面管教|奖惩|屏幕时间|` +
		`(?:[一二两三四五六七八九十0-9]+\s*岁|这个阶段).{0,24}(还不会|还不能|担心|算晚|落后)|` +
		`游戏.{0,6}(发展|能力|作用)|阅读.{0,6}(发展|能力|作用)`,
)

var scienceSearchTerms = []struct {
	pattern *regexp.Regexp
	query   string
}{
	{regexp.MustCompile(`游戏|玩耍|play`), "游戏"},
	{regexp.MustCompile(`阅读|绘本|读书`), "阅读"},
	{regexp.MustCompile(`情绪|发脾气|哭闹|安抚`), "情绪"},
	{regexp.MustCompile(`自主|独立|穿衣|选择`), "自主"},
	{regexp.MustCompile(`沟通|对话|倾听|修复`), "沟通"},
	{regexp.MustCompile(`边界|规则|发火|管教`), "边界"},
	{regexp.MustCompile(`同伴|社交|分享|冲突`), "社交"},
	{regexp.MustCompile(`发展|里程碑|适龄|同龄|语言`), "发展"},
}

func defaultKnowledgeLibrary() *knowledge.Library {
	lib, err := knowledge.Open()
	if err != nil {
		return nil
	}
	return lib
}

func needsScienceSearch(text string) bool {
	return scienceMustSearchPattern.MatchString(text)
}

func extractScienceQuery(text string) string {
	var terms []string
	for _, entry := range scienceSearchTerms {
		if entry.pattern.MatchString(text) {
			terms = append(terms, entry.query)
		}
	}
	if len(terms) == 0 {
		trimmed := strings.TrimSpace(text)
		runes := []rune(trimmed)
		if len(runes) > 40 {
			trimmed = string(runes[:40])
		}
		return trimmed
	}
	return strings.Join(terms, " ")
}

type proposedCitation struct {
	ID      string `json:"id"`
	Version string `json:"version"`
}

func verifyScienceCitations(session *knowledge.Session, age int, proposed []proposedCitation) ([]scienceCitation, bool) {
	if len(proposed) == 0 {
		return nil, false
	}
	seen := make(map[string]struct{}, len(proposed))
	verified := make([]scienceCitation, 0, len(proposed))
	for _, item := range proposed {
		doc, ok := session.Consulted(item.ID)
		if !ok {
			return nil, false
		}
		if doc.Version != item.Version || age < doc.MinAge || age > doc.MaxAge {
			return nil, false
		}
		if _, dup := seen[doc.ID]; dup {
			continue
		}
		seen[doc.ID] = struct{}{}
		verified = append(verified, scienceCitation{
			ID:          doc.ID,
			Version:     doc.Version,
			Title:       doc.Title,
			Source:      doc.Source,
			Limitations: doc.Limitations,
		})
	}
	return verified, len(verified) > 0
}

func retrieveScience(ctx context.Context, library *knowledge.Library, age int, text string, provider llm.Provider) scienceOutcome {
	if !needsScienceSearch(text) {
		return scienceOutcome{Required: false}
	}
	if library == nil {
		return scienceOutcome{
			Required: true,
			Degraded: true,
			Code:     "science_unavailable",
			Notice:   safetyNotice("science_unavailable"),
		}
	}
	session := library.Start(age)

	// If provider supports tool-calling loop, allow model-driven search/read within budget.
	if provider != nil {
		if outcome, handled := retrieveScienceWithProvider(ctx, library, session, age, text, provider); handled {
			return outcome
		}
	}

	// Deterministic read-only search + read path for simulated prototype and diary worker.
	query := extractScienceQuery(text)
	rawArgs, err := json.Marshal(struct {
		Query string `json:"query"`
	}{Query: query})
	if err != nil {
		return scienceOutcome{
			Required: true,
			Degraded: true,
			Code:     "science_unavailable",
			Notice:   safetyNotice("science_unavailable"),
		}
	}
	found, err := session.Call("search_knowledge", rawArgs)
	if err != nil {
		return scienceOutcome{
			Required: true,
			Degraded: true,
			Code:     "science_unavailable",
			Notice:   safetyNotice("science_unavailable"),
		}
	}
	matches, _ := found.([]knowledge.Metadata)
	if len(matches) == 0 {
		return scienceOutcome{
			Required:         true,
			Degraded:         true,
			Code:             "science_no_match",
			Notice:           safetyNotice("science_no_match"),
			KnowledgeVersion: library.Version(),
		}
	}

	proposed := make([]proposedCitation, 0, min(len(matches), 2))
	for _, meta := range matches[:min(len(matches), 2)] {
		readArgs, err := json.Marshal(struct {
			ID string `json:"id"`
		}{ID: meta.ID})
		if err != nil {
			continue
		}
		res, err := session.Call("read_knowledge", readArgs)
		if err != nil {
			if errors.Is(err, knowledge.ErrBudget) && len(proposed) == 0 {
				return scienceOutcome{
					Required:         true,
					Degraded:         true,
					Code:             "science_unavailable",
					Notice:           safetyNotice("science_unavailable"),
					KnowledgeVersion: library.Version(),
				}
			}
			continue
		}
		if doc, ok := res.(knowledge.Document); ok {
			proposed = append(proposed, proposedCitation{ID: doc.ID, Version: doc.Version})
		}
	}

	verified, ok := verifyScienceCitations(session, age, proposed)
	if !ok {
		return scienceOutcome{
			Required:         true,
			Degraded:         true,
			Code:             "science_no_match",
			Notice:           safetyNotice("science_no_match"),
			KnowledgeVersion: library.Version(),
		}
	}
	return scienceOutcome{
		Required:         true,
		Verified:         true,
		KnowledgeVersion: library.Version(),
		Citations:        verified,
		Grounding:        scienceGrounding(session, verified),
	}
}

type providerCitationPayload struct {
	Citations []proposedCitation `json:"citations"`
}

func retrieveScienceWithProvider(ctx context.Context, library *knowledge.Library, session *knowledge.Session, age int, text string, provider llm.Provider) (scienceOutcome, bool) {
	messages := []llm.Message{{Role: llm.RoleUser, Content: text}}
	tools := knowledge.ToolDefinitions()
	usedTools := false
	for range 6 {
		resp, err := provider.Generate(ctx, llm.Request{
			SystemPrompt:     "Use read-only science knowledge tools when needed and cite only consulted documents.",
			Messages:         messages,
			Tools:            tools,
			PromptVersion:    "science-retrieval-v1",
			KnowledgeVersion: library.Version(),
			MaxTokens:        256,
		})
		if err != nil {
			if usedTools {
				return scienceOutcome{
					Required:         true,
					Degraded:         true,
					Code:             "science_unavailable",
					Notice:           safetyNotice("science_unavailable"),
					KnowledgeVersion: library.Version(),
				}, true
			}
			return scienceOutcome{}, false
		}
		if len(resp.ToolCalls) > 0 {
			usedTools = true
			for _, tc := range resp.ToolCalls {
				res, callErr := session.Call(tc.Name, tc.Arguments)
				var encoded []byte
				if callErr != nil {
					if errors.Is(callErr, knowledge.ErrBudget) {
						return scienceOutcome{
							Required:         true,
							Degraded:         true,
							Code:             "science_unavailable",
							Notice:           safetyNotice("science_unavailable"),
							KnowledgeVersion: library.Version(),
						}, true
					}
					encoded, _ = json.Marshal(map[string]string{"error": callErr.Error()})
				} else {
					encoded, _ = json.Marshal(res)
				}
				messages = append(messages, llm.Message{
					Role:       llm.RoleTool,
					ToolCallID: tc.ID,
					Content:    string(encoded),
				})
			}
			continue
		}
		// Check if response explicitly returned structured citations JSON.
		var payload providerCitationPayload
		trimmed := strings.TrimSpace(resp.Content)
		if strings.HasPrefix(trimmed, "{") && json.Unmarshal([]byte(trimmed), &payload) == nil && payload.Citations != nil {
			if len(payload.Citations) == 0 {
				return scienceOutcome{
					Required:         true,
					Degraded:         true,
					Code:             "science_no_match",
					Notice:           safetyNotice("science_no_match"),
					KnowledgeVersion: library.Version(),
				}, true
			}
			verified, ok := verifyScienceCitations(session, age, payload.Citations)
			if !ok {
				return scienceOutcome{
					Required:         true,
					Degraded:         true,
					Code:             "citation_unverified",
					Notice:           safetyNotice("citation_unverified"),
					KnowledgeVersion: library.Version(),
				}, true
			}
			return scienceOutcome{
				Required:         true,
				Verified:         true,
				KnowledgeVersion: library.Version(),
				Citations:        verified,
				Grounding:        scienceGrounding(session, verified),
			}, true
		}
		if usedTools {
			return scienceOutcome{
				Required:         true,
				Degraded:         true,
				Code:             "science_no_match",
				Notice:           safetyNotice("science_no_match"),
				KnowledgeVersion: library.Version(),
			}, true
		}
		// Provider did not use tools or return structured citations; fall back to deterministic path.
		return scienceOutcome{}, false
	}
	return scienceOutcome{
		Required:         true,
		Degraded:         true,
		Code:             "science_unavailable",
		Notice:           safetyNotice("science_unavailable"),
		KnowledgeVersion: library.Version(),
	}, true
}
