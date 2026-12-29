package integration

import (
	"net/http"
	"testing"

	"github.com/cumbersun/familyup/apps/backend/internal/family"
)

func TestDiaryOrderAndOriginalIntegrity(t *testing.T) {
	db := openTestDB(t)
	provider := family.PrototypeProvider("")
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
