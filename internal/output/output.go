// Package output renders command results in agent- and human-friendly forms.
//
// It implements the output-facing subset of the AXI (Agent eXperience
// Interface) principles (https://axi.md): a token-efficient TOON default,
// minimal list schemas with a --full escape hatch, pre-computed aggregates,
// definitive empty states, and contextual next-step suggestions.
//
// Three formats are supported:
//
//   - toon  (default) agent-optimized TOON, minimal fields, truncation,
//     aggregates and next-step suggestions.
//   - table human-friendly aligned columns.
//   - json  the raw API object, unabridged, for scripting.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// Format selects how a result is rendered.
type Format string

const (
	FormatTOON  Format = "toon"
	FormatTable Format = "table"
	FormatJSON  Format = "json"
)

// maxFieldRunes bounds a detail value before truncation kicks in (AXI
// principle 3). Overridden per call by Options.Full.
const maxFieldRunes = 200

// ParseFormat resolves a user-supplied format name. An empty string selects
// the TOON default. Unknown values fail loud, listing the alternatives
// (AXI principle 6).
func ParseFormat(s string) (Format, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "toon":
		return FormatTOON, nil
	case "table":
		return FormatTable, nil
	case "json":
		return FormatJSON, nil
	default:
		return "", fmt.Errorf("unknown format %q: valid formats are toon, table, json", s)
	}
}

// Options controls rendering behavior shared across formats.
type Options struct {
	Format Format
	// Full disables truncation of long values (AXI principle 3).
	Full bool
	// Suggestions are next-step hints shown after TOON output (principle 9).
	// Use <id> style placeholders for dynamic values.
	Suggestions []string
}

// List is an agent-friendly view over a homogeneous collection.
type List struct {
	// Name is the collection name, e.g. "spaces".
	Name string
	// Fields are the column names, minimal by default (AXI principle 2).
	Fields []string
	// Rows holds one cell slice per row, aligned to Fields.
	Rows [][]string
	// Total is the number of items available across all pages, for the
	// pre-computed "N of M" aggregate (AXI principle 4).
	Total int
	// HasMore reports whether further pages remain.
	HasMore bool
	// NextPageHint is the flag to fetch the next page, e.g. "--offset 100".
	NextPageHint string
}

// Field is a single key/value pair in a Detail view.
type Field struct {
	Key   string
	Value string
}

// Detail is an agent-friendly view over a single object.
type Detail struct {
	// Name is the object kind, e.g. "space".
	Name   string
	Fields []Field
}

// RenderList writes a collection. raw is the original API value, used verbatim
// for the JSON format so scripting consumers get the unabridged object.
func RenderList(w io.Writer, list List, raw any, opts Options) error {
	switch opts.Format {
	case FormatJSON:
		return encodeJSON(w, raw)
	case FormatTable:
		return renderListTable(w, list)
	default:
		return renderListTOON(w, list, opts)
	}
}

// RenderDetail writes a single object. raw is used verbatim for JSON.
func RenderDetail(w io.Writer, d Detail, raw any, opts Options) error {
	switch opts.Format {
	case FormatJSON:
		return encodeJSON(w, raw)
	case FormatTable:
		return renderDetailTable(w, d, opts)
	default:
		return renderDetailTOON(w, d, opts)
	}
}

func encodeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// renderListTable preserves the human-friendly aligned-column output.
func renderListTable(w io.Writer, list List) error {
	if len(list.Rows) == 0 {
		fmt.Fprintf(w, "No %s found.\n", list.Name)
		return nil
	}

	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, strings.ToUpper(strings.Join(list.Fields, "\t")))
	for _, row := range list.Rows {
		fmt.Fprintln(tw, strings.Join(row, "\t"))
	}
	if err := tw.Flush(); err != nil {
		return err
	}

	fmt.Fprintf(w, "\nShowing %d of %d", len(list.Rows), list.Total)
	if list.HasMore && list.NextPageHint != "" {
		fmt.Fprintf(w, " (use %s for more)", list.NextPageHint)
	}
	fmt.Fprintln(w)
	return nil
}

func renderDetailTable(w io.Writer, d Detail, opts Options) error {
	if len(d.Fields) == 0 {
		fmt.Fprintf(w, "%s not found.\n", strings.Title(d.Name))
		return nil
	}
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	for _, f := range d.Fields {
		val, _ := maybeTruncate(f.Value, opts.Full)
		fmt.Fprintf(tw, "%s:\t%s\n", strings.Title(f.Key), orDash(val))
	}
	return tw.Flush()
}

// maybeTruncate shortens s past the field cap unless full is set. It reports
// whether truncation occurred so callers can surface a --full hint.
func maybeTruncate(s string, full bool) (string, bool) {
	if full {
		return s, false
	}
	runes := []rune(s)
	if len(runes) <= maxFieldRunes {
		return s, false
	}
	return fmt.Sprintf("%s … (truncated, %d chars total)", string(runes[:maxFieldRunes]), len(runes)), true
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
