package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/auth"
	"github.com/cumbersun/familyup/apps/backend/internal/family"
	"github.com/cumbersun/familyup/apps/backend/internal/knowledge"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

func fictionalApprovedScienceLibrary(t *testing.T) *knowledge.Library {
	t.Helper()
	doc := knowledge.Metadata{
		ID:          "fictional-play-guide",
		Version:     "1.0.0",
		Title:       "虚构的 3-5 岁游戏支持资料",
		Summary:     "用于集成测试的虚构游戏与自主发展参考。",
		Keywords:    []string{"游戏", "发展", "自主"},
		MinAge:      3,
		MaxAge:      5,
		Source:      "https://example.test/fictional-play-guide",
		Limitations: "仅用于集成测试，非真实科学发布内容。",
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
		"runtime/index.json":              {Data: index},
		"runtime/fictional-play-guide.md": {Data: []byte("虚构资料正文：支持 3-5 岁儿童自主游戏。")},
	})
	if err != nil {
		t.Fatal(err)
	}
	return lib
}

func TestAdvisorAndDiaryScienceRetrievalAndDegradation(t *testing.T) {
	db := openTestDB(t)
	lib := fictionalApprovedScienceLibrary(t)
	provider := newTestLLMProvider("")

	sessions := auth.New(db)
	mux := http.NewServeMux()
	routes := append(sessions.Routes(), family.Routes(db, sessions)...)
	routes = append(routes, family.AdvisorRoutesWithKnowledge(db, sessions, provider, lib)...)
	routes = append(routes, family.SafetyRoutes(db, sessions, provider)...)
	for _, route := range routes {
		pattern := route.Method + " " + route.Path
		handler := route.Handler
		if strings.Contains(route.Path, ":id") {
			pattern = route.Method + " " + strings.ReplaceAll(route.Path, ":id", "{id}")
			orig := handler
			handler = func(w http.ResponseWriter, r *http.Request) {
				orig(w, pathvar.WithVars(r, map[string]string{"id": r.PathValue("id")}))
			}
		}
		mux.HandleFunc(pattern, handler)
	}

	fixture := newQueueFixture(t, db, provider)
	fixture.mux = mux

	// 1. Advisor must-search query for age 4 retrieves verified citation.
	var conv, msg struct{ ID string }
	fixture.call(t, http.MethodPost, "/advisor/conversations", fixture.token,
		map[string]string{"Idempotency-Key": "sci-conv"}, nil, http.StatusOK, &conv)
	fixture.call(t, http.MethodPost, "/advisor/conversations/"+conv.ID+"/messages", fixture.token,
		map[string]string{"Idempotency-Key": "sci-msg-1"},
		map[string]string{"text": "4岁孩子喜欢自主游戏，游戏对发展有什么科学依据吗？"}, http.StatusOK, &msg)

	type citation struct {
		ID, Version, Source string
	}
	var advisorReply struct {
		State            string     `json:"state"`
		Code             string     `json:"code"`
		Notice           string     `json:"notice"`
		Reply            string     `json:"reply"`
		KnowledgeVersion string     `json:"knowledgeVersion"`
		ScienceCitations []citation `json:"scienceCitations"`
	}
	fixture.call(t, http.MethodPost, "/advisor/messages/"+msg.ID+"/reply", fixture.token, nil, nil, http.StatusOK, &advisorReply)
	if advisorReply.State != "completed" || advisorReply.Code != "" ||
		advisorReply.KnowledgeVersion != "1.0.0" || len(advisorReply.ScienceCitations) != 1 ||
		advisorReply.ScienceCitations[0].ID != "fictional-play-guide" {
		t.Fatalf("expected verified advisor citation, got %+v", advisorReply)
	}

	// 2. Advisor must-search query with no match degrades cleanly.
	var msgNoMatch struct{ ID string }
	fixture.call(t, http.MethodPost, "/advisor/conversations/"+conv.ID+"/messages", fixture.token,
		map[string]string{"Idempotency-Key": "sci-msg-2"},
		map[string]string{"text": "屏幕时间有什么科学依据吗？"}, http.StatusOK, &msgNoMatch)
	advisorReply = struct {
		State            string     `json:"state"`
		Code             string     `json:"code"`
		Notice           string     `json:"notice"`
		Reply            string     `json:"reply"`
		KnowledgeVersion string     `json:"knowledgeVersion"`
		ScienceCitations []citation `json:"scienceCitations"`
	}{}
	fixture.call(t, http.MethodPost, "/advisor/messages/"+msgNoMatch.ID+"/reply", fixture.token, nil, nil, http.StatusOK, &advisorReply)
	if advisorReply.State != "completed" || advisorReply.Code != "science_no_match" ||
		len(advisorReply.ScienceCitations) != 0 || advisorReply.Notice == "" ||
		!strings.HasPrefix(advisorReply.Reply, "可以先记录具体情境") {
		t.Fatalf("expected degraded no-match advisor reply, got %+v", advisorReply)
	}

	// 3. Diary analysis retrieves verified citation for age-applicable must-search diary.
	var diarySource struct{ ID string }
	fixture.call(t, http.MethodPost, "/sources", fixture.token,
		map[string]string{"Idempotency-Key": "sci-diary-1"},
		map[string]string{"entry": "diary", "text": "今天和孩子一起玩积木，想知道游戏对发展有什么科学依据。"}, http.StatusCreated, &diarySource)
	queue := family.Queue{DB: db, LeaseDuration: time.Minute}
	claimType := func(want string) family.Claim {
		t.Helper()
		for range 10 {
			job, err := queue.Claim(t.Context(), "sci-test")
			if err != nil {
				t.Fatalf("claim failed: %v", err)
			}
			if job.Type == want {
				return job
			}
			if job.Type == "extract_message" || job.Type == "extract_diary" {
				if err := family.ExtractEvents(t.Context(), db, job); err != nil {
					t.Fatal(err)
				}
				continue
			}
			t.Fatalf("unexpected job type %q while waiting for %q", job.Type, want)
		}
		t.Fatalf("did not find job type %q", want)
		return family.Claim{}
	}
	extractJob := claimType("extract_diary")
	if err := family.ExtractEvents(t.Context(), db, extractJob); err != nil {
		t.Fatal(err)
	}
	fixture.call(t, http.MethodPost, "/sources/"+diarySource.ID+"/safety", fixture.token, nil, nil, http.StatusOK, nil)
	var status struct {
		State            string     `json:"state"`
		Observation      string     `json:"observation"`
		Notice           string     `json:"notice"`
		KnowledgeVersion string     `json:"knowledgeVersion"`
		ScienceCitations []citation `json:"scienceCitations"`
	}
	fixture.call(t, http.MethodPost, "/diary/"+diarySource.ID+"/analysis", fixture.token,
		map[string]string{"Idempotency-Key": "sci-analyze-1"}, nil, http.StatusOK, &status)
	analyzeJob := claimType("analyze_diary")
	if err := family.AnalyzeDiaryWithKnowledge(t.Context(), db, analyzeJob, provider, lib); err != nil {
		t.Fatal(err)
	}
	fixture.call(t, http.MethodGet, "/diary/"+diarySource.ID+"/analysis", fixture.token, nil, nil, http.StatusOK, &status)
	if status.State != "completed" || status.KnowledgeVersion != "1.0.0" ||
		len(status.ScienceCitations) != 1 || status.ScienceCitations[0].ID != "fictional-play-guide" {
		t.Fatalf("expected verified diary science citation, got %+v", status)
	}

	// 4. Update child age to 6 (outside doc's 3-5 range): advisor must-search degrades cleanly.
	reqBody := `{"ageYears":6,"background":"虚构家庭"}`
	req := httptest.NewRequest(http.MethodPut, "/family/profile", strings.NewReader(reqBody))
	req.Header.Set("Authorization", "Bearer "+fixture.token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	fixture.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("update profile failed: %d %s", rec.Code, rec.Body.String())
	}
	var msgWrongAge struct{ ID string }
	fixture.call(t, http.MethodPost, "/advisor/conversations/"+conv.ID+"/messages", fixture.token,
		map[string]string{"Idempotency-Key": "sci-msg-3"},
		map[string]string{"text": "6岁孩子的游戏对发展有什么科学依据吗？"}, http.StatusOK, &msgWrongAge)
	advisorReply = struct {
		State            string     `json:"state"`
		Code             string     `json:"code"`
		Notice           string     `json:"notice"`
		Reply            string     `json:"reply"`
		KnowledgeVersion string     `json:"knowledgeVersion"`
		ScienceCitations []citation `json:"scienceCitations"`
	}{}
	fixture.call(t, http.MethodPost, "/advisor/messages/"+msgWrongAge.ID+"/reply", fixture.token, nil, nil, http.StatusOK, &advisorReply)
	if advisorReply.State != "completed" || advisorReply.Code != "science_no_match" || len(advisorReply.ScienceCitations) != 0 {
		t.Fatalf("expected wrong-age degradation for 6-year-old, got %+v", advisorReply)
	}
}
