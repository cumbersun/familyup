package knowledge

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"testing/fstest"
)

func scienceFileSystem(t *testing.T, body string) fstest.MapFS {
	t.Helper()
	doc := Metadata{
		ID: "fictional-example", Version: "1.0.0", Title: "虚构的游戏资料",
		Summary: "内部功能测试夹具", Keywords: []string{"游戏", "play"},
		MinAge: 3, MaxAge: 5, Source: "https://example.test/fictional", Limitations: "仅功能测试",
		Review: "approved", License: "approved",
	}
	index, err := json.Marshal(map[string]any{"releaseVersion": "1.0.0", "documents": []Metadata{doc}})
	if err != nil {
		t.Fatal(err)
	}
	return fstest.MapFS{
		"runtime/index.json":           {Data: index},
		"runtime/fictional-example.md": {Data: []byte(body)},
		"runtime/unlisted.md":          {Data: []byte("未发布的资料")},
	}
}

func TestKnowledgeAllowlistAndAge(t *testing.T) {
	library, err := load(scienceFileSystem(t, "这是用于测试的虚构正文。"))
	if err != nil {
		t.Fatal(err)
	}
	session := library.Start(4)
	results, err := session.Call("search_knowledge", json.RawMessage(`{"query":"游戏"}`))
	if err != nil || len(results.([]Metadata)) != 1 || results.([]Metadata)[0].ID != "fictional-example" {
		t.Fatalf("unexpected search: %v, %v", results, err)
	}
	if _, found := session.Consulted("fictional-example"); found {
		t.Fatal("search result alone counted as reading")
	}
	cases := []struct {
		args string
		want error
	}{
		{`{"id":"unlisted"}`, ErrNotFound},
		{`{"id":"drafts/unlisted"}`, ErrInvalid},
		{`{"id":"fictional-example","path":"unlisted.md"}`, ErrInvalid},
		{`{"id":"fictional-example"}`, nil},
	}
	for _, tc := range cases {
		if _, err := session.Call("read_knowledge", json.RawMessage(tc.args)); !errors.Is(err, tc.want) {
			t.Fatalf("read returned %v, expected %v", err, tc.want)
		}
	}
	if doc, found := session.Consulted("fictional-example"); !found || doc.Version != "1.0.0" {
		t.Fatal("read document lost provenance")
	}
	outside := library.Start(6)
	if _, err := outside.Call("read_knowledge", json.RawMessage(`{"id":"fictional-example"}`)); !errors.Is(err, ErrNotFound) {
		t.Fatal("age-inapplicable document was available")
	}
	if results, err := outside.Call("list_knowledge", json.RawMessage(`{}`)); err != nil || len(results.([]Metadata)) != 0 {
		t.Fatal("age-inapplicable document was listed")
	}
}

func TestKnowledgeLimitsAndFailClosed(t *testing.T) {
	files := scienceFileSystem(t, strings.Repeat("资", 2300))
	library, err := load(files)
	if err != nil {
		t.Fatal(err)
	}
	session := library.Start(4)
	id := json.RawMessage(`{"id":"fictional-example"}`)
	for i := range 3 {
		_, err := session.Call("read_knowledge", id)
		if (i < 2 && err != nil) || (i == 2 && !errors.Is(err, ErrBudget)) {
			t.Fatalf("read budget: %d %v", i, err)
		}
	}
	if _, err := session.Call("search_knowledge", json.RawMessage("  ")); !errors.Is(err, ErrInvalid) {
		t.Fatal("whitespace arguments accepted")
	}
	for range 2 {
		if _, err := session.Call("list_knowledge", json.RawMessage(`{}`)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := session.Call("list_knowledge", json.RawMessage(`{}`)); !errors.Is(err, ErrBudget) {
		t.Fatal("tool call budget was not applied")
	}

	oversized := scienceFileSystem(t, strings.Repeat("资", maxDocumentRunes+1))
	if _, err := load(oversized); !errors.Is(err, ErrUnavailable) {
		t.Fatal("oversized document was loaded")
	}
	files["runtime/index.json"].Data = []byte(strings.Replace(string(files["runtime/index.json"].Data), `"review":"approved"`, `"review":"pending"`, 1))
	if _, err := load(files); !errors.Is(err, ErrUnavailable) {
		t.Fatal("unreviewed manifest did not fail closed")
	}

	short, err := load(scienceFileSystem(t, "短测试材料"))
	if err != nil {
		t.Fatal(err)
	}
	reads := short.Start(4)
	for range maxReads {
		if _, err := reads.Call("read_knowledge", id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := reads.Call("read_knowledge", id); !errors.Is(err, ErrBudget) {
		t.Fatal("document read budget was not applied")
	}
}

func TestOpenProductionManifestAndToolDefinitions(t *testing.T) {
	library, err := Open()
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	if library.Version() != "0.0.0" {
		t.Fatalf("unexpected production releaseVersion: %q", library.Version())
	}
	session := library.Start(4)
	results, err := session.Call("list_knowledge", json.RawMessage(`{}`))
	if err != nil || len(results.([]Metadata)) != 0 {
		t.Fatalf("expected empty production release list, got %v, %v", results, err)
	}
	defs := ToolDefinitions()
	if len(defs) != 3 {
		t.Fatalf("expected 3 tool definitions, got %d", len(defs))
	}
	for _, def := range defs {
		if def.Name == "" || def.Description == "" || !json.Valid(def.Parameters) {
			t.Fatalf("invalid tool definition: %+v", def)
		}
	}
}
