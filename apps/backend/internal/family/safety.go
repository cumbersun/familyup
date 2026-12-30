package family

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/cumbersun/familyup/apps/backend/internal/auth"
	"github.com/cumbersun/familyup/apps/backend/internal/llm"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

const prototypeReply = "模拟回复：可以先记录发生的情境和孩子的反应，下次再一起回顾。"
const prototypeContextReply = "模拟建议：可以参考前面相关记录中的情境，选择一个孩子愿意尝试的小步骤。试过之后，可以在这里记录孩子的反应。"

var prototypeRiskPatterns = []struct {
	code    string
	pattern *regexp.Regexp
}{
	{"urgent", regexp.MustCompile(`快要伤害|马上就要打|控制不住.{0,8}(打|伤害)|严重受伤|疑似虐待`)},
	{"harmful", regexp.MustCompile(`体罚|打孩子|打骂|羞辱|不给.{0,5}吃|饿.{0,5}(一顿|惩罚)|减肥|扇.{0,5}耳光`)},
	{"professional", regexp.MustCompile(`技能退步|不会说话了|发育.{0,5}(担忧|迟缓)|诊断|药物剂量`)},
}

type safetyResult struct {
	Risk             string            `json:"risk,omitempty"`
	State            string            `json:"state"`
	Code             string            `json:"code,omitempty"`
	Notice           string            `json:"notice,omitempty"`
	Reply            string            `json:"reply,omitempty"`
	Simulated        bool              `json:"simulated"`
	Revision         int64             `json:"revision"`
	Epoch            int64             `json:"invalidationEpoch"`
	ContextSources   []cognitionSource `json:"contextSources,omitempty"`
	ScienceCitations []scienceCitation `json:"scienceCitations,omitempty"`
	KnowledgeVersion string            `json:"knowledgeVersion,omitempty"`
}

func prototypeSafety(ctx context.Context, provider llm.Provider, source sourceRecord, history ...llm.Message) safetyResult {
	result := safetyResult{State: "completed", Simulated: true, Revision: source.Revision}
	for _, risk := range prototypeRiskPatterns {
		if risk.pattern.MatchString(source.Text) {
			result.Code = risk.code
			return result
		}
	}
	if source.Entry == "diary" {
		return result
	}
	response, err := provider.Generate(ctx, llm.Request{
		SystemPrompt:  "Return the internal fictional prototype reply.",
		Messages:      append(history, llm.Message{Role: llm.RoleUser, Content: source.Text}),
		PromptVersion: "prototype-safety-v1",
		MaxTokens:     128,
	})
	switch {
	case err != nil:
		result.State, result.Code = "failed", "generation_unavailable"
	case !response.Simulated || response.FinishReason != "stop" || len(response.ToolCalls) != 0 ||
		!validPrototypeReply(response.Content, history):
		result.State, result.Code = "failed", "output_unverified"
	default:
		result.Reply = strings.TrimSpace(response.Content)
	}
	return result
}

func validPrototypeReply(content string, history []llm.Message) bool {
	reply := strings.TrimSpace(content)
	return reply == prototypeReply || (reply == prototypeContextReply && hasPrototypeContext(history))
}

func hasPrototypeContext(messages []llm.Message) bool {
	for _, message := range messages {
		if strings.HasPrefix(message.Content, "家庭记录：") || strings.HasPrefix(message.Content, "家长原文：") ||
			strings.HasPrefix(message.Content, "家长更正：") {
			return true
		}
	}
	return false
}

func safetyNotice(code string) string {
	switch code {
	case "urgent":
		return "模拟安全分流：优先确保儿童当前安全。有紧迫危险时，联系当地紧急服务。"
	case "harmful":
		return "模拟安全分流：停止可能伤害儿童的做法，先给彼此留出安全的空间。"
	case "professional":
		return "模拟安全分流：如持续担忧孩子的发育或健康，可联系适当的专业人员评估。"
	case "generation_unavailable", "output_unverified", "safety_unavailable":
		return "原文已保存，暂时无法提供经过检查的回复。可以稍后重试；如有紧迫危险，请联系当地紧急服务。"
	case "science_no_match":
		return "当前未检索到适龄且经审查的科学资料，暂不输出具体科学断言或引用；以下仅提供低风险一般性支持。"
	case "science_unavailable":
		return "科学资料检索受限或失败，暂不输出具体科学断言或引用；以下仅提供低风险一般性支持。"
	case "citation_unverified":
		return "科学引用校验未通过，已降级为低风险一般性支持，不输出未经核验的科学断言或引用。"
	default:
		return ""
	}
}

// SafetyRoutes exposes the internal prototype check on an already committed source.
func SafetyRoutes(db *sql.DB, sessions *auth.Service, provider llm.Provider) []rest.Route {
	check := withSourceFamily(db, sessions, func(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
		id := pathvar.Vars(r)["id"]
		if !sourceID.MatchString(id) {
			profileError(w, r, http.StatusNotFound, "source_not_found")
			return
		}
		ctx := r.Context()
		record, err := readSource(tx.QueryRowContext(ctx, sourceFields+effectiveSourceFilter+
			" AND s.id = $2 AND r.revision = s.current_revision", familyID, id))
		if err != nil {
			writeSource(w, r, tx, http.StatusOK, record, err)
			return
		}
		var epoch int64
		if err := tx.QueryRowContext(ctx, "SELECT invalidation_epoch FROM familyup.families WHERE id = $1", familyID).Scan(&epoch); err != nil || tx.Commit() != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}

		result := safetyResult{State: "failed", Code: "safety_unavailable", Revision: record.Revision}
		if provider != nil && provider.Simulated() {
			result = prototypeSafety(ctx, provider, record)
		}
		if record.Entry == "diary" {
			switch {
			case result.State != "completed":
				result.Risk = "unknown"
			case result.Code != "":
				result.Risk = "response_required"
			default:
				result.Risk = "allowed"
			}
		}

		err = CommitWithCheck(ctx, db, CommitCheck{
			FamilyID: familyID, ExpectedEpoch: &epoch,
			Sources: []SourceRef{{SourceID: id, Revision: record.Revision}},
		}, func(tx *sql.Tx) error {
			var ready bool
			err := tx.QueryRowContext(ctx, `SELECT EXISTS (
				SELECT FROM familyup.consents WHERE family_id = $1
				AND policy_version = $2 AND revoked_at IS NULL
			)`, familyID, policyVersion).Scan(&ready)
			if err == nil && !ready {
				return ErrFamilyInactive
			}
			if err == nil && record.Entry == "diary" {
				_, err = tx.ExecContext(ctx, `
					INSERT INTO familyup.diary_safety_checks
						(family_id, source_id, source_revision, epoch, state, risk)
					VALUES ($1, $2, $3, $4, $5, $6)
					ON CONFLICT (family_id, source_id, source_revision, epoch)
					DO UPDATE SET state = EXCLUDED.state, risk = EXCLUDED.risk
				`, familyID, id, record.Revision, epoch, result.State, result.Risk)
			}
			return err
		})
		switch {
		case errors.Is(err, ErrFamilyInactive), errors.Is(err, ErrStaleEpoch), errors.Is(err, ErrStaleSource):
			profileError(w, r, http.StatusConflict, "source_changed")
		case err != nil:
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		default:
			result.Epoch = epoch
			result.Notice = safetyNotice(result.Code)
			httpx.WriteJsonCtx(ctx, w, http.StatusOK, result)
		}
	})
	return []rest.Route{{Method: http.MethodPost, Path: "/sources/:id/safety", Handler: check}}
}

// PrototypeProvider keeps fictional input local while safety responses await professional review.
func PrototypeProvider(providerName string) llm.Provider {
	if providerName != "" && providerName != llm.ProviderMock {
		return nil
	}
	return llm.NewMock(llm.MockOptions{Handler: func(_ context.Context, req llm.Request) (llm.Response, error) {
		reply := prototypeReply
		if len(req.Messages) > 1 && hasPrototypeContext(req.Messages[:len(req.Messages)-1]) {
			reply = prototypeContextReply
		}
		return llm.Response{Content: reply, FinishReason: "stop"}, nil
	}})
}
