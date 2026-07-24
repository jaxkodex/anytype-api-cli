package output

import (
	"fmt"
	"io"
	"strings"
)

// TOON (Token-Oriented Object Notation, https://toonformat.dev) trades JSON's
// punctuation for a tabular header, saving ~40% tokens (AXI principle 1).
//
// A list renders as a typed header followed by comma-separated rows:
//
//	spaces[2]{name,network,id}:
//	  My space,local,bafyre...
//	  Other,local,bafyre...
//	count: 2 of 5 total
//
// A single object renders as indented key/value lines:
//
//	space:
//	  name: My space
//	  id: bafyre...

func renderListTOON(w io.Writer, list List, opts Options) error {
	fmt.Fprintf(w, "%s[%d]{%s}:\n", list.Name, len(list.Rows), strings.Join(list.Fields, ","))
	for _, row := range list.Rows {
		cells := make([]string, len(row))
		for i, c := range row {
			cells[i] = quoteScalar(c)
		}
		fmt.Fprintf(w, "  %s\n", strings.Join(cells, ","))
	}

	// Pre-computed aggregate so agents need no follow-up count (principle 4).
	fmt.Fprintf(w, "count: %d of %d total\n", len(list.Rows), list.Total)

	suggestions := opts.Suggestions
	if list.HasMore && list.NextPageHint != "" {
		suggestions = append(suggestions, fmt.Sprintf("Pass %s to fetch the next page", list.NextPageHint))
	}
	writeSuggestions(w, suggestions)
	return nil
}

func renderDetailTOON(w io.Writer, d Detail, opts Options) error {
	if len(d.Fields) == 0 {
		// Definitive empty state (principle 5).
		fmt.Fprintf(w, "%s: not found\n", d.Name)
		return nil
	}

	fmt.Fprintf(w, "%s:\n", d.Name)
	truncated := false
	for _, f := range d.Fields {
		val, cut := maybeTruncate(f.Value, opts.Full)
		truncated = truncated || cut
		fmt.Fprintf(w, "  %s: %s\n", f.Key, val)
	}

	suggestions := opts.Suggestions
	if truncated {
		suggestions = append(suggestions, "Re-run with --full to see complete values")
	}
	writeSuggestions(w, suggestions)
	return nil
}

// writeSuggestions emits the contextual-disclosure block (principle 9). It is
// omitted entirely when there is nothing to suggest, so output that fully
// answers the query stays terse.
func writeSuggestions(w io.Writer, suggestions []string) {
	if len(suggestions) == 0 {
		return
	}
	fmt.Fprintf(w, "help[%d]:\n", len(suggestions))
	for _, s := range suggestions {
		fmt.Fprintf(w, "  %s\n", s)
	}
}

// quoteScalar wraps a TOON cell in double quotes when its raw form would be
// ambiguous: empty, containing a comma/quote/newline, padded with whitespace,
// or an all-digit string that should stay textual (e.g. an id like "1").
func quoteScalar(s string) string {
	if needsQuoting(s) {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	return s
}

func needsQuoting(s string) bool {
	if s == "" {
		return true
	}
	if s != strings.TrimSpace(s) {
		return true
	}
	if strings.ContainsAny(s, ",\"\n\r") {
		return true
	}
	return isAllDigits(s)
}

func isAllDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
