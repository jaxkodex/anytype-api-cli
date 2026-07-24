package output

import (
	"bytes"
	"strings"
	"testing"
)

func render(t *testing.T, fn func(w *bytes.Buffer) error) string {
	t.Helper()
	var buf bytes.Buffer
	if err := fn(&buf); err != nil {
		t.Fatalf("render: %v", err)
	}
	return buf.String()
}

func TestParseFormat(t *testing.T) {
	cases := map[string]Format{
		"":      FormatTOON,
		"toon":  FormatTOON,
		"TOON":  FormatTOON,
		" json": FormatJSON,
		"table": FormatTable,
	}
	for in, want := range cases {
		got, err := ParseFormat(in)
		if err != nil {
			t.Fatalf("ParseFormat(%q): %v", in, err)
		}
		if got != want {
			t.Errorf("ParseFormat(%q) = %q, want %q", in, got, want)
		}
	}

	if _, err := ParseFormat("yaml"); err == nil {
		t.Fatal("expected error for unknown format")
	}
}

func TestRenderListTOON(t *testing.T) {
	list := List{
		Name:   "spaces",
		Fields: []string{"name", "network", "id"},
		Rows: [][]string{
			{"My space", "local", "bafyone"},
			{"Notes, drafts", "local", "bafytwo"},
		},
		Total:        5,
		HasMore:      true,
		NextPageHint: "--offset 2",
	}
	out := render(t, func(w *bytes.Buffer) error {
		return RenderList(w, list, nil, Options{Format: FormatTOON})
	})

	if !strings.Contains(out, "spaces[2]{name,network,id}:") {
		t.Errorf("missing typed header:\n%s", out)
	}
	// Cell containing a comma must be quoted.
	if !strings.Contains(out, `"Notes, drafts"`) {
		t.Errorf("comma cell not quoted:\n%s", out)
	}
	if !strings.Contains(out, "count: 2 of 5 total") {
		t.Errorf("missing aggregate:\n%s", out)
	}
	if !strings.Contains(out, "--offset 2") {
		t.Errorf("missing pagination suggestion:\n%s", out)
	}
}

func TestRenderListTOONEmpty(t *testing.T) {
	list := List{Name: "spaces", Fields: []string{"name", "id"}}
	out := render(t, func(w *bytes.Buffer) error {
		return RenderList(w, list, nil, Options{Format: FormatTOON})
	})
	if !strings.Contains(out, "spaces[0]{name,id}:") {
		t.Errorf("missing empty header:\n%s", out)
	}
	if !strings.Contains(out, "count: 0 of 0 total") {
		t.Errorf("missing definitive empty aggregate:\n%s", out)
	}
	if strings.Contains(out, "help[") {
		t.Errorf("empty result should not suggest a next page:\n%s", out)
	}
}

func TestRenderDetailTOONTruncation(t *testing.T) {
	long := strings.Repeat("x", 250)
	d := Detail{Name: "space", Fields: []Field{
		{Key: "name", Value: "My space"},
		{Key: "description", Value: long},
	}}

	out := render(t, func(w *bytes.Buffer) error {
		return RenderDetail(w, d, nil, Options{Format: FormatTOON})
	})
	if !strings.Contains(out, "truncated, 250 chars total") {
		t.Errorf("long value not truncated:\n%s", out)
	}
	if !strings.Contains(out, "--full") {
		t.Errorf("missing --full hint:\n%s", out)
	}

	full := render(t, func(w *bytes.Buffer) error {
		return RenderDetail(w, d, nil, Options{Format: FormatTOON, Full: true})
	})
	if strings.Contains(full, "truncated") {
		t.Errorf("--full should not truncate:\n%s", full)
	}
}

func TestRenderDetailTOONNotFound(t *testing.T) {
	out := render(t, func(w *bytes.Buffer) error {
		return RenderDetail(w, Detail{Name: "space"}, nil, Options{Format: FormatTOON})
	})
	if !strings.Contains(out, "space: not found") {
		t.Errorf("missing definitive empty state:\n%s", out)
	}
}

func TestQuoteScalar(t *testing.T) {
	cases := map[string]string{
		"local":    "local",
		"1":        `"1"`,
		"":         `""`,
		"a,b":      `"a,b"`,
		" pad":     `" pad"`,
		`say "hi"`: `"say ""hi"""`,
	}
	for in, want := range cases {
		if got := quoteScalar(in); got != want {
			t.Errorf("quoteScalar(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRenderListJSONIsRaw(t *testing.T) {
	raw := map[string]any{"data": []any{map[string]any{"name": "x"}}}
	out := render(t, func(w *bytes.Buffer) error {
		return RenderList(w, List{Name: "spaces"}, raw, Options{Format: FormatJSON})
	})
	if !strings.Contains(out, `"data"`) {
		t.Errorf("JSON format should emit the raw object:\n%s", out)
	}
}
