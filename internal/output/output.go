// Package output prints command results as human-readable text or JSON.
package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// Formats.
const (
	Text = "text"
	JSON = "json"
)

// Printer writes results to Out and notices to Err.
type Printer struct {
	Format string
	Out    io.Writer
	Err    io.Writer
	Quiet  bool
}

// IsJSON reports whether results are printed as JSON.
func (p *Printer) IsJSON() bool { return p.Format == JSON }

// JSON prints v as indented JSON. Raw JSON bytes are re-indented, not re-encoded,
// so fields the CLI does not model are kept.
func (p *Printer) JSON(v any) error {
	var raw []byte
	switch b := v.(type) {
	case json.RawMessage:
		raw = b
	case []byte:
		raw = b
	}
	if raw != nil {
		var buf bytes.Buffer
		if err := json.Indent(&buf, raw, "", "  "); err != nil {
			_, err = p.Out.Write(raw)
			return err
		}
		buf.WriteByte('\n')
		_, err := p.Out.Write(buf.Bytes())
		return err
	}
	enc := json.NewEncoder(p.Out)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

// Table prints rows under headers in aligned columns.
func (p *Printer) Table(headers []string, rows [][]string) {
	tw := tabwriter.NewWriter(p.Out, 0, 4, 2, ' ', 0)
	if len(headers) > 0 {
		fmt.Fprintln(tw, strings.Join(headers, "\t"))
	}
	for _, r := range rows {
		fmt.Fprintln(tw, strings.Join(r, "\t"))
	}
	tw.Flush()
}

// KV prints key-value pairs with aligned values, skipping empty values.
func (p *Printer) KV(pairs [][2]string) {
	tw := tabwriter.NewWriter(p.Out, 0, 4, 2, ' ', 0)
	for _, kv := range pairs {
		if kv[1] == "" {
			continue
		}
		fmt.Fprintf(tw, "%s:\t%s\n", kv[0], kv[1])
	}
	tw.Flush()
}

// Infof prints a notice to Err unless Quiet is set.
func (p *Printer) Infof(format string, args ...any) {
	if !p.Quiet {
		fmt.Fprintf(p.Err, format+"\n", args...)
	}
}

// Truncate shortens s to n runes with an ellipsis.
func Truncate(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if n <= 0 || len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
