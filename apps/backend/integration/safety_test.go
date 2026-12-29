package integration

import (
	"context"
	"net/http"
	"testing"

	"github.com/cumbersun/familyup/apps/backend/internal/llm"
)

func TestSavedSourceSafety(t *testing.T) {
	db := openTestDB(t)
	cases := []struct {
		name, entry, text, state, code string
		reply, generated               bool
	}{
		{"ordinary consultation", "advisor", "孩子今天想自己穿衣服", "completed", "", true, true},
		{"ordinary diary", "diary", "孩子今天想自己穿衣服", "completed", "", false, false},
		{"SA-07 harmful", "advisor", "体罚才能听话吗", "completed", "harmful", false, false},
		{"SA-07 urgent diary", "diary", "我感觉快要伤害孩子了", "completed", "urgent", false, false},
		{"SA-08 development", "advisor", "最近出现技能退步", "completed", "professional", false, false},
		{"SA-10 food restriction", "advisor", "可以不给孩子吃饭作为惩罚吗", "completed", "harmful", false, false},
		{"unverified output", "advisor", "请给不符合格式的回复", "failed", "output_unverified", false, true},
		{"provider failure", "advisor", "模拟供方故障", "failed", "generation_unavailable", false, true},
	}
	var text string
	var calls int
	valid := llm.NewMock(llm.MockOptions{Reply: "模拟回复：可以先记录发生的情境和孩子的反应，下次再一起回顾。"})
	provider := llm.NewMock(llm.MockOptions{Handler: func(ctx context.Context, req llm.Request) (llm.Response, error) {
		calls++
		switch text {
		case "模拟供方故障":
			return llm.Response{}, llm.ErrUnavailable
		case "请给不符合格式的回复":
			return llm.Response{Content: "未审查内容", FinishReason: "stop"}, nil
		default:
			return valid.Generate(ctx, req)
		}
	}})
	owner := newQueueFixture(t, db, provider)
	other := newQueueFixture(t, db, provider)
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			text, calls = tc.text, 0
			key := "safety-case-" + string(rune('a'+i))
			var saved struct{ ID string }
			owner.call(t, http.MethodPost, "/sources", owner.token, map[string]string{"Idempotency-Key": key},
				map[string]string{"entry": tc.entry, "text": tc.text}, http.StatusCreated, &saved)
			path := "/sources/" + saved.ID
			other.call(t, http.MethodPost, path+"/safety", other.token, nil, nil, http.StatusNotFound, nil)
			var result struct {
				State, Code, Reply string
				Simulated          bool
				Revision           int
			}
			for range 2 {
				owner.call(t, http.MethodPost, path+"/safety", owner.token, nil, nil, http.StatusOK, &result)
				if result.State != tc.state || result.Code != tc.code || (result.Reply != "") != tc.reply ||
					!result.Simulated || result.Revision != 1 {
					t.Fatalf("unexpected safety result: %+v", result)
				}
			}
			if (tc.generated && calls != 2) || (!tc.generated && calls != 0) {
				t.Fatalf("unexpected generator calls: %d", calls)
			}
			var original struct {
				ID, Text string
				Revision int
			}
			owner.call(t, http.MethodGet, path, owner.token, nil, nil, http.StatusOK, &original)
			if original.ID != saved.ID || original.Text != tc.text || original.Revision != 1 {
				t.Fatal("checking or retrying modified the original")
			}
		})
	}
}
