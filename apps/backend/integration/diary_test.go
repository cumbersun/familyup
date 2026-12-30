package integration

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/family"
	"github.com/cumbersun/familyup/apps/backend/internal/llm"
)

func TestDiaryOrderAndOriginalIntegrity(t *testing.T) {
	db := openTestDB(t)
	provider := newTestLLMProvider("")
	owner := newQueueFixture(t, db, provider)
	other := newQueueFixture(t, db, provider)
	type diary struct {
		ID, Text string
		Revision int
	}
	create := func(key, entry, text string) diary {
		var result diary
		owner.call(t, http.MethodPost, "/sources", owner.token, map[string]string{"Idempotency-Key": key},
			map[string]string{"entry": entry, "text": text}, http.StatusCreated, &result)
		return result
	}
	first := create("diary-first", "diary", "孩子今天在画画")
	second := create("diary-second", "diary", "我感觉快要伤害孩子了")
	create("advisor-excluded", "advisor", "咨询记录")
	path := "/sources/" + first.ID
	owner.call(t, http.MethodPatch, path, owner.token, nil,
		map[string]any{"text": "无效日期", "occurredFrom": "2030-02-31", "occurredTo": "2030-02-31", "expectedRevision": 1}, http.StatusBadRequest, nil)
	var unchanged diary
	owner.call(t, http.MethodGet, path, owner.token, nil, nil, http.StatusOK, &unchanged)
	if unchanged != first {
		t.Fatal("invalid edit changed original")
	}
	var edited diary
	owner.call(t, http.MethodPatch, path, owner.token, nil,
		map[string]any{"text": "孩子今天在用水彩画画", "expectedRevision": 1}, http.StatusOK, &edited)
	if edited.Revision != 2 || edited.ID != first.ID {
		t.Fatal("edit did not create a new revision of the same original")
	}
	var invalidated bool
	if err := db.QueryRowContext(t.Context(), `
		SELECT EXISTS (SELECT FROM familyup.invalidations WHERE family_id = $1 AND target_id = $2 AND target_revision = 1)
	`, owner.familyID, first.ID).Scan(&invalidated); err != nil || !invalidated {
		t.Fatal("edit did not invalidate the prior revision")
	}
	var list []diary
	owner.call(t, http.MethodGet, "/diary", owner.token, nil, nil, http.StatusOK, &list)
	if len(list) != 2 || list[0].ID != second.ID || list[1] != edited {
		t.Fatal("diary list included other sources or reordered an edited entry")
	}
	owner.call(t, http.MethodGet, "/diary?before="+second.ID, owner.token, nil, nil, http.StatusOK, &list)
	if len(list) != 1 || list[0] != edited {
		t.Fatal("incorrect diary page")
	}
	other.call(t, http.MethodGet, "/diary", other.token, nil, nil, http.StatusOK, &list)
	if len(list) != 0 {
		t.Fatal("other household's entries were returned")
	}
	var risk struct{ Code, Reply string }
	owner.call(t, http.MethodPost, "/sources/"+second.ID+"/safety", owner.token, nil, nil, http.StatusOK, &risk)
	if risk.Code != "urgent" || risk.Reply != "" {
		t.Fatal("record-only diary did not route to safety check")
	}
}

func TestDiaryAnalysisRetryAndContinuation(t *testing.T) {
	db := openTestDB(t)
	var prompt []llm.Message
	valid := newTestLLMProvider("观察到孩子尝试独立穿衣，可以在下次给孩子留出充足时间并鼓励他的努力。")
	provider := newTestLLMProviderFunc(func(ctx context.Context, req llm.Request) (llm.Response, error) {
		prompt = req.Messages
		return valid.Generate(ctx, req)
	})
	owner := newQueueFixture(t, db, provider)
	other := newQueueFixture(t, db)
	var stored struct{ ID string }
	const original = "孩子第一次自己穿衣。"
	owner.call(t, http.MethodPost, "/sources", owner.token, map[string]string{"Idempotency-Key": "analysis-diary"},
		map[string]string{"entry": "diary", "text": original}, http.StatusCreated, &stored)
	queue := family.Queue{DB: db, LeaseDuration: time.Minute}
	claim := func(kind string) family.Claim {
		t.Helper()
		job, err := queue.Claim(t.Context(), "diary-analysis-test")
		if err != nil || job.Type != kind {
			t.Fatalf("want %s job: %s %v", kind, job.Type, err)
		}
		return job
	}
	if err := family.ExtractEvents(t.Context(), db, claim("extract_diary")); err != nil {
		t.Fatal(err)
	}
	path := "/diary/" + stored.ID + "/analysis"
	type status struct {
		State, Code, Notice, Observation, SafetyState, Risk, Delivery string
		Revision                                                      int
	}
	var result status
	owner.call(t, http.MethodGet, path, owner.token, nil, nil, http.StatusOK, &result)
	if result.State != "idle" {
		t.Fatalf("expected record-only save, got %s", result.State)
	}
	other.call(t, http.MethodGet, path, other.token, nil, nil, http.StatusNotFound, nil)
	start := func(key string) {
		t.Helper()
		owner.call(t, http.MethodPost, path, owner.token, map[string]string{"Idempotency-Key": key}, nil, http.StatusOK, &result)
		if result.State != "pending" {
			t.Fatalf("expected pending analysis, got %s", result.State)
		}
	}
	start("failed-analysis")
	start("failed-analysis")
	failed := claim("analyze_diary")
	owner.call(t, http.MethodGet, path, owner.token, nil, nil, http.StatusOK, &result)
	if result.State != "running" {
		t.Fatalf("expected running analysis, got %s", result.State)
	}
	if err := family.AnalyzeDiary(t.Context(), db, failed, nil); err != nil {
		t.Fatal(err)
	}
	owner.call(t, http.MethodGet, path, owner.token, nil, nil, http.StatusOK, &result)
	if result.State != "failed" || result.Code != "feature_coming_soon" || result.Notice != "即将开放" || result.Observation != "" {
		t.Fatalf("unconfigured provider did not return coming soon state: %+v", result)
	}
	for _, key := range []string{"retry-analysis", "new-analysis"} {
		start(key)
		if err := family.AnalyzeDiary(t.Context(), db, claim("analyze_diary"), provider); err != nil {
			t.Fatal(err)
		}
		owner.call(t, http.MethodGet, path, owner.token, nil, nil, http.StatusOK, &result)
		if key == "retry-analysis" {
			if result.State != "completed" || result.Observation != "" || result.Delivery != "withheld" ||
				result.SafetyState != "unchecked" || result.Risk != "unknown" {
				t.Fatalf("analysis was available before safety checking: %+v", result)
			}
			owner.call(t, http.MethodPost, "/sources/"+stored.ID+"/safety", owner.token, nil, nil, http.StatusOK, nil)
			if _, err := db.ExecContext(t.Context(), `
				UPDATE familyup.diary_safety_checks SET state = 'failed', risk = 'unknown'
				WHERE family_id = $1 AND source_id = $2
			`, owner.familyID, stored.ID); err != nil {
				t.Fatal(err)
			}
			owner.call(t, http.MethodGet, path, owner.token, nil, nil, http.StatusOK, &result)
			if result.Observation != "" || result.Delivery != "withheld" || result.SafetyState != "failed" {
				t.Fatalf("failed safety check published analysis: %+v", result)
			}
			owner.call(t, http.MethodPost, "/sources/"+stored.ID+"/safety", owner.token, nil, nil, http.StatusOK, nil)
			owner.call(t, http.MethodGet, path, owner.token, nil, nil, http.StatusOK, &result)
		}
		if result.State != "completed" || result.Observation == "" || result.Revision != 1 ||
			result.Delivery != "available" || result.Risk != "allowed" {
			t.Fatalf("verified analysis was not available: %+v", result)
		}
	}
	var diary struct {
		Text     string
		Revision int
	}
	owner.call(t, http.MethodGet, "/sources/"+stored.ID, owner.token, nil, nil, http.StatusOK, &diary)
	if diary.Text != original || diary.Revision != 1 {
		t.Fatal("analysis changed the original")
	}
	var first, second, message struct{ ID string }
	continuation := "/diary/" + stored.ID + "/conversation"
	owner.call(t, http.MethodPost, continuation, owner.token, nil, nil, http.StatusOK, &first)
	owner.call(t, http.MethodPost, continuation, owner.token, nil, nil, http.StatusOK, &second)
	if first.ID == "" || first.ID != second.ID {
		t.Fatal("same diary revision produced multiple conversations")
	}
	owner.call(t, http.MethodPost, "/advisor/conversations/"+first.ID+"/messages", owner.token,
		map[string]string{"Idempotency-Key": "continued-question"}, map[string]string{"text": "继续这条记录"}, http.StatusOK, &message)
	owner.call(t, http.MethodPost, "/advisor/messages/"+message.ID+"/reply", owner.token, nil, nil, http.StatusOK, nil)
	if len(prompt) != 2 || prompt[0].Content != "家长原文："+original {
		t.Fatal("linked diary source missing from advisor context")
	}
	owner.call(t, http.MethodPatch, "/sources/"+stored.ID, owner.token, nil,
		map[string]any{"text": "虚构日记的后续修改：怀疑孩子遭遇体罚。", "expectedRevision": 1}, http.StatusOK, nil)
	owner.call(t, http.MethodGet, path, owner.token, nil, nil, http.StatusOK, &result)
	if result.State != "idle" || result.Revision != 2 || result.Risk != "unknown" || result.Delivery != "withheld" {
		t.Fatal("editing published a stale analysis")
	}
	owner.call(t, http.MethodPost, "/sources/"+stored.ID+"/safety", owner.token, nil, nil, http.StatusOK, nil)
	result = status{}
	owner.call(t, http.MethodGet, path, owner.token, nil, nil, http.StatusOK, &result)
	if result.SafetyState != "completed" || result.Risk != "response_required" ||
		result.Delivery != "withheld" || result.Observation != "" {
		t.Fatalf("check completion incorrectly authorized release: %+v", result)
	}
}

func TestMVPOptionalTitlesAndRequiredBody(t *testing.T) {
	db := openTestDB(t)
	owner := newQueueFixture(t, db, newTestLLMProvider(""))
	longTitle := strings.Repeat("标", 121)
	var diary, sameDiary struct{ ID, Title, Text string }
	diaryKey := map[string]string{"Idempotency-Key": "mvp-optional-diary-title"}
	owner.call(t, http.MethodPost, "/sources", owner.token, diaryKey,
		map[string]string{"entry": "diary", "title": "仅有标题", "text": "  "}, http.StatusBadRequest, nil)
	owner.call(t, http.MethodPost, "/sources", owner.token, diaryKey,
		map[string]string{"entry": "diary", "title": longTitle, "text": "虚构日记原文"}, http.StatusBadRequest, nil)
	owner.call(t, http.MethodPost, "/sources", owner.token, diaryKey,
		map[string]string{"entry": "diary", "title": "  假日  ", "text": "虚构日记原文"}, http.StatusCreated, &diary)
	owner.call(t, http.MethodPost, "/sources", owner.token, diaryKey,
		map[string]string{"entry": "diary", "title": "假日", "text": "虚构日记原文"}, http.StatusOK, &sameDiary)
	if diary.Title != "假日" || diary.Text != "虚构日记原文" || diary != sameDiary {
		t.Fatalf("unexpected diary record: %+v / %+v", diary, sameDiary)
	}
	owner.call(t, http.MethodPatch, "/sources/"+diary.ID, owner.token, nil,
		map[string]any{"text": "旧客户端编辑", "expectedRevision": 1}, http.StatusOK, &diary)
	if diary.Title != "假日" {
		t.Fatal("legacy edit omitted the title and erased it")
	}
	owner.call(t, http.MethodPatch, "/sources/"+diary.ID, owner.token, nil,
		map[string]any{"title": longTitle, "text": "超长标题", "expectedRevision": 2}, http.StatusBadRequest, nil)
	var cleared struct{ ID, Title, Text string }
	owner.call(t, http.MethodPatch, "/sources/"+diary.ID, owner.token, nil,
		map[string]any{"title": "   ", "text": "清空标题编辑", "expectedRevision": 2}, http.StatusOK, &cleared)
	if cleared.Title != "" {
		t.Fatalf("whitespace-only title was not normalized to empty: %q", cleared.Title)
	}
	diary = cleared
	var diaries []struct{ ID, Title, Text string }
	owner.call(t, http.MethodGet, "/diary", owner.token, nil, nil, http.StatusOK, &diaries)
	if len(diaries) != 1 || diaries[0] != diary {
		t.Fatalf("list does not match saved diary: %+v", diaries)
	}

	const conversations = "/advisor/conversations"
	titleKey := map[string]string{"Idempotency-Key": "mvp-optional-advisor-title"}
	var conversation, same struct{ ID, Title string }
	owner.call(t, http.MethodPost, conversations, owner.token, titleKey,
		map[string]string{"title": longTitle}, http.StatusBadRequest, nil)
	owner.call(t, http.MethodPost, conversations, owner.token, titleKey,
		map[string]string{"title": "  虚构咨询  "}, http.StatusOK, &conversation)
	owner.call(t, http.MethodPost, conversations, owner.token, titleKey,
		map[string]string{"title": "虚构咨询"}, http.StatusOK, &same)
	if conversation.Title != "虚构咨询" || conversation != same {
		t.Fatal("titled conversation was not saved idempotently")
	}
	owner.call(t, http.MethodPost, conversations, owner.token, titleKey,
		map[string]string{"title": "不同标题"}, http.StatusConflict, nil)
	owner.call(t, http.MethodPost, conversations+"/"+conversation.ID+"/messages", owner.token,
		map[string]string{"Idempotency-Key": "mvp-advisor-body"}, map[string]string{"text": " "}, http.StatusBadRequest, nil)
	var items []struct{ ID, Title string }
	owner.call(t, http.MethodGet, conversations, owner.token, nil, nil, http.StatusOK, &items)
	if len(items) != 1 || items[0] != conversation {
		t.Fatalf("list does not match saved conversation: %+v", items)
	}
}
