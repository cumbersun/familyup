package knowledge

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	maxIndexBytes    = 64 * 1024
	maxDocumentBytes = 12 * 1024
	maxDocumentRunes = 2400
	maxQueryRunes    = 160
	maxResults       = 6
	maxCalls         = 6
	maxReads         = 4
	maxReadRunes     = 6000
)

var (
	documentID     = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,79}$`)
	versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
	ErrUnavailable = errors.New("knowledge library unavailable")
	ErrInvalid     = errors.New("invalid knowledge request")
	ErrBudget      = errors.New("knowledge tool budget exhausted")
	ErrNotFound    = errors.New("no applicable knowledge document")
)

//go:embed runtime
var packaged embed.FS

type Metadata struct {
	ID          string   `json:"id"`
	Version     string   `json:"version"`
	Title       string   `json:"title"`
	Summary     string   `json:"summary"`
	Keywords    []string `json:"keywords"`
	MinAge      int      `json:"minAge"`
	MaxAge      int      `json:"maxAge"`
	Source      string   `json:"source"`
	Limitations string   `json:"limitations"`
	Review      string   `json:"review"`
	License     string   `json:"license"`
}

type Document struct {
	Metadata
	Markdown string `json:"markdown"`
}

type Library struct {
	version   string
	documents map[string]Document
}

func Open() (*Library, error) {
	return load(packaged)
}

func LoadFS(files fs.FS) (*Library, error) {
	return load(files)
}

func (l *Library) Version() string {
	return l.version
}

func load(files fs.FS) (*Library, error) {
	index, err := readBounded(files, "runtime/index.json", maxIndexBytes)
	if err != nil {
		return nil, ErrUnavailable
	}
	var manifest struct {
		ReleaseVersion string     `json:"releaseVersion"`
		Documents      []Metadata `json:"documents"`
	}
	if !decode(index, &manifest) || !versionPattern.MatchString(manifest.ReleaseVersion) || len(manifest.Documents) > 128 {
		return nil, ErrUnavailable
	}
	library := &Library{version: manifest.ReleaseVersion, documents: make(map[string]Document)}
	for _, doc := range manifest.Documents {
		if !documentID.MatchString(doc.ID) || !versionPattern.MatchString(doc.Version) ||
			doc.Review != "approved" || doc.License != "approved" ||
			doc.MinAge < 3 || doc.MaxAge > 6 || doc.MinAge > doc.MaxAge ||
			!boundedText(doc.Title, 120) || !boundedText(doc.Summary, 240) || !boundedText(doc.Limitations, 280) ||
			!strings.HasPrefix(doc.Source, "https://") || !boundedText(doc.Source, 240) ||
			len(doc.Keywords) > 20 {
			return nil, ErrUnavailable
		}
		for _, keyword := range doc.Keywords {
			if !boundedText(keyword, 60) {
				return nil, ErrUnavailable
			}
		}
		if _, exists := library.documents[doc.ID]; exists {
			return nil, ErrUnavailable
		}
		markdown, err := readBounded(files, "runtime/"+doc.ID+".md", maxDocumentBytes)
		if err != nil || !boundedText(string(markdown), maxDocumentRunes) {
			return nil, ErrUnavailable
		}
		library.documents[doc.ID] = Document{Metadata: doc, Markdown: string(markdown)}
	}
	return library, nil
}

func readBounded(files fs.FS, name string, maxBytes int64) ([]byte, error) {
	file, err := files.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil || int64(len(data)) > maxBytes {
		return nil, ErrUnavailable
	}
	return data, nil
}

func boundedText(value string, maxRunes int) bool {
	return strings.TrimSpace(value) != "" && utf8.ValidString(value) && utf8.RuneCountInString(value) <= maxRunes
}

func decode(value []byte, target any) bool {
	decoder := json.NewDecoder(bytes.NewReader(value))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target) == nil && decoder.Decode(new(any)) == io.EOF
}

type Session struct {
	library                 *Library
	age                     int
	calls, reads, runesRead int
	consulted               map[string]Document
}

func (l *Library) Start(age int) *Session {
	return &Session{library: l, age: age, consulted: make(map[string]Document)}
}

func (s *Session) Consulted(id string) (Document, bool) {
	doc, ok := s.consulted[id]
	return doc, ok
}

func (s *Session) Call(tool string, arguments json.RawMessage) (any, error) {
	if s.calls >= maxCalls {
		return nil, ErrBudget
	}
	s.calls++
	trimmed := bytes.TrimSpace(arguments)
	if len(trimmed) == 0 || len(arguments) > 1024 || trimmed[0] != '{' {
		return nil, ErrInvalid
	}
	switch tool {
	case "list_knowledge":
		var input struct{}
		if !decode(arguments, &input) {
			return nil, ErrInvalid
		}
		return s.find(""), nil
	case "search_knowledge":
		var input struct {
			Query string `json:"query"`
		}
		if !decode(arguments, &input) || !boundedText(input.Query, maxQueryRunes) {
			return nil, ErrInvalid
		}
		return s.find(strings.ToLower(strings.TrimSpace(input.Query))), nil
	case "read_knowledge":
		var input struct {
			ID string `json:"id"`
		}
		if !decode(arguments, &input) || !documentID.MatchString(input.ID) {
			return nil, ErrInvalid
		}
		return s.read(input.ID)
	default:
		return nil, ErrInvalid
	}
}

func (s *Session) find(query string) []Metadata {
	type match struct {
		doc   Metadata
		score int
	}
	var matches []match
	for _, doc := range s.library.documents {
		if s.age < doc.MinAge || s.age > doc.MaxAge {
			continue
		}
		index := strings.ToLower(doc.Title + " " + doc.Summary + " " + strings.Join(doc.Keywords, " "))
		score := 0
		for _, term := range strings.Fields(query) {
			if strings.Contains(index, term) {
				score++
			}
		}
		if query == "" || score > 0 {
			matches = append(matches, match{doc.Metadata, score})
		}
	}
	slices.SortFunc(matches, func(a, b match) int {
		if a.score != b.score {
			return b.score - a.score
		}
		return strings.Compare(a.doc.ID, b.doc.ID)
	})
	result := make([]Metadata, 0, min(len(matches), maxResults))
	for _, item := range matches[:min(len(matches), maxResults)] {
		result = append(result, item.doc)
	}
	return result
}

func (s *Session) read(id string) (Document, error) {
	if s.reads >= maxReads {
		return Document{}, ErrBudget
	}
	s.reads++
	doc, ok := s.library.documents[id]
	if !ok || s.age < doc.MinAge || s.age > doc.MaxAge {
		return Document{}, ErrNotFound
	}
	size := utf8.RuneCountInString(doc.Markdown)
	if s.runesRead+size > maxReadRunes {
		return Document{}, ErrBudget
	}
	s.runesRead += size
	s.consulted[id] = doc
	return doc, nil
}
