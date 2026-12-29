package integration

import (
	"context"
	"net/http"
	"testing"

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
