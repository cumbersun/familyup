package integration

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/cumbersun/familyup/apps/backend/internal/family"
	"github.com/cumbersun/familyup/apps/backend/internal/llm"
)

func TestAdvisorHistoryAndRetry(t *testing.T) {
	db := openTestDB(t)
	calls := 0
	valid := llm.NewMock(llm.MockOptions{Reply: "模拟回复：可以先记录发生的情境和孩子的反应，下次再一起回顾。"})
	provider := llm.NewMock(llm.MockOptions{Handler: func(ctx context.Context, req llm.Request) (llm.Response, error) {
		calls++
		if calls == 1 {
			return llm.Response{}, llm.ErrUnavailable
		}
		if calls == 3 && (len(req.Messages) != 2 || req.Messages[0].Content != "第一条虚构咨询") {
			t.Fatal("second turn did not receive history")
		}
		return valid.Generate(ctx, req)
	}})
	owner := newQueueFixture(t, db, provider)
	other := newQueueFixture(t, db, provider)
	const conversations = "/advisor/conversations"
	startKey := map[string]string{"Idempotency-Key": "advisor-history"}
	var started, replay struct{ ID string }
	owner.call(t, http.MethodPost, conversations, owner.token, startKey, nil, http.StatusOK, &started)
	owner.call(t, http.MethodPost, conversations, owner.token, startKey, nil, http.StatusOK, &replay)
	if started.ID == "" || replay.ID != started.ID {
		t.Fatal("conversation replay created a new conversation")
	}
	path := conversations + "/" + started.ID + "/messages"
	other.call(t, http.MethodGet, path, other.token, nil, nil, http.StatusNotFound, nil)

	type result struct{ State, Reply string }
	type item struct {
		ID, Text string
		Result   result
	}
	var first, repeated, second item
	key := map[string]string{"Idempotency-Key": "first-message"}
	body := map[string]string{"text": "第一条虚构咨询"}
	owner.call(t, http.MethodPost, path, owner.token, key, body, http.StatusOK, &first)
	owner.call(t, http.MethodPost, path, owner.token, key, body, http.StatusOK, &repeated)
	if first.ID == "" || repeated.ID != first.ID {
		t.Fatal("message replay duplicated original")
	}
	replyPath := "/advisor/messages/" + first.ID + "/reply"
	other.call(t, http.MethodPost, replyPath, other.token, nil, nil, http.StatusNotFound, nil)
	var reply result
	owner.call(t, http.MethodPost, replyPath, owner.token, nil, nil, http.StatusOK, &reply)
	if reply.State != "failed" || reply.Reply != "" {
		t.Fatalf("unexpected failure state: %+v", reply)
	}
	var messages []item
	owner.call(t, http.MethodGet, path, owner.token, nil, nil, http.StatusOK, &messages)
	if len(messages) != 1 || messages[0].Text != body["text"] || messages[0].Result.State != "failed" {
		t.Fatal("failed generation did not retain the original")
	}
	for range 2 {
		owner.call(t, http.MethodPost, replyPath, owner.token, nil, nil, http.StatusOK, &reply)
		if reply.State != "completed" || reply.Reply == "" {
			t.Fatalf("retry did not complete: %+v", reply)
		}
	}
	owner.call(t, http.MethodPost, path, owner.token, map[string]string{"Idempotency-Key": "second-message"},
		map[string]string{"text": "第二条虚构咨询"}, http.StatusOK, &second)
	owner.call(t, http.MethodPost, "/advisor/messages/"+second.ID+"/reply", owner.token, nil, nil, http.StatusOK, &reply)
	owner.call(t, http.MethodGet, path, owner.token, nil, nil, http.StatusOK, &messages)
	if calls != 3 || len(messages) != 2 || messages[0].ID != second.ID || messages[1].ID != first.ID {
		t.Fatal("history, idempotency, or turn order incorrect")
	}
	var history []struct{ ID, Title string }
	owner.call(t, http.MethodGet, conversations, owner.token, nil, nil, http.StatusOK, &history)
	if len(history) != 1 || history[0].ID != started.ID || history[0].Title != body["text"] {
		t.Fatal("conversation history incorrect")
	}
}

func TestAdvisorUsesOnlyRelevantEffectiveWholeContext(t *testing.T) {
	db := openTestDB(t)
	var prompt []llm.Message
	valid := llm.NewMock(llm.MockOptions{Reply: "模拟回复：可以先记录发生的情境和孩子的反应，下次再一起回顾。"})
	provider := llm.NewMock(llm.MockOptions{Handler: func(ctx context.Context, req llm.Request) (llm.Response, error) {
		prompt = req.Messages
		return valid.Generate(ctx, req)
	}})
	owner := newQueueFixture(t, db, provider)
	other := newQueueFixture(t, db)
	save := func(f queueFixture, key, text string) string {
		t.Helper()
		var result struct{ ID string }
		f.call(t, http.MethodPost, "/sources", f.token, map[string]string{"Idempotency-Key": key},
			map[string]string{"entry": "diary", "text": text}, http.StatusCreated, &result)
		return result.ID
	}
	const relevant = "孩子今天在家自己尝试穿衣。"
	relevantID := save(owner, "context-relevant", relevant)
	save(owner, "context-unrelated", "昨天在小区遇到一只猫。")
	save(other, "context-other", "其他家庭的儿童在家自己尝试穿衣。")
	tooLong := "穿衣" + strings.Repeat("长", 2400)
	save(owner, "context-long", tooLong)
	withdrawn := save(owner, "context-withdraw", "孩子当天在公园穿衣。")
	owner.call(t, http.MethodDelete, "/sources/"+withdrawn, owner.token, nil, nil, http.StatusNoContent, nil)
	old := save(owner, "context-old", "上周尝试自己穿衣。")
	if _, err := db.ExecContext(t.Context(), `
		UPDATE familyup.source_revisions SET saved_at = now() - interval '7 days' WHERE source_id = $1
	`, old); err != nil {
		t.Fatal(err)
	}
	var conversation, message struct{ ID string }
	const question = "孩子在家穿衣时，我应该如何回应？"
	owner.call(t, http.MethodPost, "/advisor/conversations", owner.token, map[string]string{"Idempotency-Key": "context-chat"}, nil, http.StatusOK, &conversation)
	owner.call(t, http.MethodPost, "/advisor/conversations/"+conversation.ID+"/messages", owner.token,
		map[string]string{"Idempotency-Key": "context-message"}, map[string]string{"text": question}, http.StatusOK, &message)
	var result struct {
		State          string
		ContextSources []struct {
			ID       string
			Revision int
		}
	}
	owner.call(t, http.MethodPost, "/advisor/messages/"+message.ID+"/reply", owner.token, nil, nil, http.StatusOK, &result)
	if len(prompt) != 2 || prompt[0].Content != "家长原文："+relevant || prompt[1].Content != question {
		t.Fatalf("unexpected whole source context or source leak: %d messages", len(prompt))
	}
	if result.State != "completed" || len(result.ContextSources) != 1 || result.ContextSources[0].ID != relevantID ||
		result.ContextSources[0].Revision != 1 {
		t.Fatal("advisor result did not carry its verified source revision")
	}
}

func TestAdvisorSuggestionAndPracticeFeedback(t *testing.T) {
	db := openTestDB(t)
	owner := newQueueFixture(t, db, family.PrototypeProvider(""))
	other := newQueueFixture(t, db)
	var source struct{ ID string }
	owner.call(t, http.MethodPost, "/sources", owner.token, map[string]string{"Idempotency-Key": "practice-diary"},
		map[string]string{"entry": "diary", "text": "孩子今天在家自己尝试穿衣。"}, http.StatusCreated, &source)
	var conversation, another struct{ ID string }
	const list = "/advisor/conversations"
	owner.call(t, http.MethodPost, list, owner.token, map[string]string{"Idempotency-Key": "practice-conversation"}, nil, http.StatusOK, &conversation)
	owner.call(t, http.MethodPost, list, owner.token, map[string]string{"Idempotency-Key": "practice-another"}, nil, http.StatusOK, &another)
	path := list + "/" + conversation.ID + "/messages"
	type message struct {
		ID, Text, FeedbackFor string
		Result                struct{ Reply string }
	}
	var question, feedback, replay message
	owner.call(t, http.MethodPost, path, owner.token, map[string]string{"Idempotency-Key": "practice-question"},
		map[string]string{"text": "孩子在家穿衣时，我该怎么回应？"}, http.StatusOK, &question)
	var result struct {
		Reply          string
		ContextSources []struct {
			ID       string
			Revision int
		}
	}
	owner.call(t, http.MethodPost, "/advisor/messages/"+question.ID+"/reply", owner.token, nil, nil, http.StatusOK, &result)
	if !strings.HasPrefix(result.Reply, "模拟建议：") || len(result.ContextSources) != 1 || result.ContextSources[0].ID != source.ID ||
		result.ContextSources[0].Revision != 1 {
		t.Fatal("expected a grounded suggestion with a source revision")
	}

	key := map[string]string{"Idempotency-Key": "practice-feedback"}
	body := map[string]string{"text": "我试着减少催促。", "feedbackFor": question.ID}
	owner.call(t, http.MethodPost, list+"/"+another.ID+"/messages", owner.token, key, body, http.StatusConflict, nil)
	other.call(t, http.MethodPost, path, other.token, key, body, http.StatusNotFound, nil)
	owner.call(t, http.MethodPost, path, owner.token, key, body, http.StatusOK, &feedback)
	owner.call(t, http.MethodPost, path, owner.token, key, body, http.StatusOK, &replay)
	if replay.ID != feedback.ID || feedback.FeedbackFor != question.ID || feedback.Text != body["text"] {
		t.Fatal("feedback linkage, original text, or idempotency incorrect")
	}
	var history []message
	owner.call(t, http.MethodGet, path, owner.token, nil, nil, http.StatusOK, &history)
	if len(history) != 2 || history[0].FeedbackFor != question.ID || history[1].FeedbackFor != "" ||
		history[1].Result.Reply != result.Reply || history[0].Result.Reply != "" {
		t.Fatal("history did not distinguish parent feedback from the prototype suggestion")
	}
}

func TestAdvisorCancellationAndInvalidatedHistory(t *testing.T) {
	db := openTestDB(t)
	var duringGeneration func()
	mock := llm.NewMock(llm.MockOptions{Reply: "模拟回复：可以先记录发生的情境和孩子的反应，下次再一起回顾。"})
	provider := llm.NewMock(llm.MockOptions{Handler: func(ctx context.Context, req llm.Request) (llm.Response, error) {
		if duringGeneration != nil {
			duringGeneration()
		}
		return mock.Generate(ctx, req)
	}})
	owner := newQueueFixture(t, db, provider)
	other := newQueueFixture(t, db, provider)
	var conversation, message struct{ ID string }
	owner.call(t, http.MethodPost, "/advisor/conversations", owner.token, map[string]string{"Idempotency-Key": "cancel-chat"},
		nil, http.StatusOK, &conversation)
	messages := "/advisor/conversations/" + conversation.ID + "/messages"
	const original = "孩子今天在搭积木。"
	owner.call(t, http.MethodPost, messages, owner.token, map[string]string{"Idempotency-Key": "cancel-message"},
		map[string]string{"text": original}, http.StatusOK, &message)
	reply := "/advisor/messages/" + message.ID + "/reply"
	early := map[string]string{"Idempotency-Key": "cancel-before-generate"}
	current := map[string]string{"Idempotency-Key": "cancel-while-generating"}
	var state struct{ State, Reply string }
	other.call(t, http.MethodPost, reply+"/cancel", other.token, early, nil, http.StatusNotFound, nil)
	owner.call(t, http.MethodPost, reply+"/cancel", owner.token, early, nil, http.StatusOK, &state)
	if state.State != "cancelled" {
		t.Fatalf("early cancellation did not persist: %+v", state)
	}
	owner.call(t, http.MethodPost, reply, owner.token, early, nil, http.StatusOK, &state)
	if state.State != "cancelled" || state.Reply != "" {
		t.Fatalf("cancelled request restarted: %+v", state)
	}

	duringGeneration = func() {
		owner.call(t, http.MethodPost, reply+"/cancel", owner.token, current, nil, http.StatusOK, &state)
		if state.State != "cancelled" {
			t.Fatalf("in-flight cancellation failed: %+v", state)
		}
	}
	owner.call(t, http.MethodPost, reply, owner.token, current, nil, http.StatusConflict, nil)
	duringGeneration = nil
	type listed struct {
		ID, Text string
		Result   struct{ State, Reply string }
	}
	var items []listed
	owner.call(t, http.MethodGet, messages, owner.token, nil, nil, http.StatusOK, &items)
	if len(items) != 1 || items[0].Text != original || items[0].Result.State != "cancelled" || items[0].Result.Reply != "" {
		t.Fatalf("cancelled history did not preserve the original: %+v", items)
	}
	next := map[string]string{"Idempotency-Key": "fresh-reply"}
	owner.call(t, http.MethodPost, reply, owner.token, next, nil, http.StatusOK, &state)
	if state.State != "completed" || state.Reply == "" {
		t.Fatalf("fresh attempt did not finish: %+v", state)
	}
	owner.call(t, http.MethodPatch, "/sources/"+message.ID, owner.token, nil,
		map[string]any{"text": "孩子后来整理了积木。", "expectedRevision": 1}, http.StatusOK, nil)
	items = nil
	owner.call(t, http.MethodGet, messages, owner.token, nil, nil, http.StatusOK, &items)
	if len(items) != 1 || items[0].Text != "孩子后来整理了积木。" ||
		items[0].Result.State != "invalidated" || items[0].Result.Reply != "" {
		t.Fatalf("historical reply exposed old content or lost the current original: %+v", items)
	}
	state.Reply = ""
	owner.call(t, http.MethodPost, reply, owner.token, next, nil, http.StatusOK, &state)
	if state.State != "invalidated" || state.Reply != "" {
		t.Fatalf("old request key replayed previous reply: %+v", state)
	}
}
