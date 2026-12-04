package cli

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/pflag"
)

// bodyFlags builds a JSON request body from --body and repeated -P flags.
type bodyFlags struct {
	body   string
	params []string
}

func (b *bodyFlags) register(fs *pflag.FlagSet) {
	fs.StringVar(&b.body, "body", "", "base JSON request body: inline JSON, @file, or - for stdin")
	fs.StringArrayVarP(&b.params, "param", "P", nil, "extra body field key=value; value is parsed as JSON when valid (repeatable, dotted keys nest)")
}

// build returns the merged body. Fields from --body come first, -P overrides them.
func (b *bodyFlags) build(stdin io.Reader) (map[string]any, error) {
	body := map[string]any{}
	if b.body != "" {
		raw, err := readValue(b.body, stdin)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			return nil, usagef("--body must be a JSON object: %v", err)
		}
	}
	for _, p := range b.params {
		if err := setParam(body, p); err != nil {
			return nil, err
		}
	}
	return body, nil
}

// readValue reads inline text, @file, or - (stdin).
func readValue(v string, stdin io.Reader) ([]byte, error) {
	switch {
	case v == "-":
		if stdin == nil {
			return nil, usagef("stdin is not available")
		}
		return io.ReadAll(stdin)
	case strings.HasPrefix(v, "@"):
		b, err := os.ReadFile(v[1:])
		if err != nil {
			return nil, usageErr(err)
		}
		return b, nil
	}
	return []byte(v), nil
}

// setParam sets key=value in body. The value is JSON when it parses as JSON
// (numbers, booleans, arrays, objects, quoted strings), otherwise a string.
// Dotted keys such as provider.options.minimax.vol create nested objects.
func setParam(body map[string]any, p string) error {
	key, raw, ok := strings.Cut(p, "=")
	if !ok || key == "" {
		return usagef("invalid -P %q: want key=value", p)
	}
	var val any
	if err := json.Unmarshal([]byte(raw), &val); err != nil {
		val = raw
	}
	parts := strings.Split(key, ".")
	m := body
	for _, part := range parts[:len(parts)-1] {
		next, ok := m[part].(map[string]any)
		if !ok {
			next = map[string]any{}
			m[part] = next
		}
		m = next
	}
	m[parts[len(parts)-1]] = val
	return nil
}

// mediaRef turns a local file path into a data: URI. URLs and data URIs pass through.
func mediaRef(ref string) (string, error) {
	if strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") || strings.HasPrefix(ref, "data:") {
		return ref, nil
	}
	b, err := os.ReadFile(ref)
	if err != nil {
		return "", usagef("%s is neither a URL nor a readable file: %v", ref, err)
	}
	typ := mime.TypeByExtension(strings.ToLower(filepath.Ext(ref)))
	if typ == "" {
		typ = http.DetectContentType(b)
	}
	if i := strings.IndexByte(typ, ';'); i >= 0 {
		typ = typ[:i]
	}
	return fmt.Sprintf("data:%s;base64,%s", typ, base64.StdEncoding.EncodeToString(b)), nil
}

func mediaRefs(refs []string) ([]string, error) {
	out := make([]string, 0, len(refs))
	for _, r := range refs {
		v, err := mediaRef(r)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}
