package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/zalando/go-keyring"

	"github.com/djyde/vibetoken-cli/internal/config"
)

// Tests use an in-memory keyring, never the real system keychain.
func TestMain(m *testing.M) {
	keyring.MockInit()
	os.Exit(m.Run())
}

// fakeAPI is a minimal VibeToken server. Each video generation reports
// pending on its first poll and then finishes with finalStatus.
type fakeAPI struct {
	t           *testing.T
	finalStatus string
	failFirst   int // how many initial POSTs return 429

	mu       sync.Mutex
	posts    []*http.Request
	bodies   []map[string]any
	polls    int
	imageHit int
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer sk-rb-test" && !strings.HasPrefix(r.URL.Path, "/media/") {
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, `{"code":401,"message":"Invalid API key","request_id":"rid-401"}`)
		return
	}
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/v1/videos/generations":
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.posts = append(f.posts, r)
		f.bodies = append(f.bodies, body)
		if len(f.posts) <= f.failFirst {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			io.WriteString(w, `{"error":{"type":"rate_limit_exceeded","message":"Rate limit exceeded","code":429}}`)
			return
		}
		io.WriteString(w, `{"id":"gen-1","object":"video.generation","status":"pending","model":"m","usage":{"cost":null}}`)
	case r.Method == http.MethodGet && r.URL.Path == "/v1/videos/generations/gen-1":
		f.polls++
		if f.polls == 1 {
			io.WriteString(w, `{"id":"gen-1","status":"pending","model":"m"}`)
			return
		}
		if f.finalStatus == "failed" {
			io.WriteString(w, `{"id":"gen-1","status":"failed","model":"m","error_message":"content policy","usage":{"cost":0}}`)
			return
		}
		io.WriteString(w, `{"id":"gen-1","status":"success","model":"m","extra_field":"kept","data":[{"url":"http://`+r.Host+`/media/u/gen-1/0.mp4"}],"usage":{"cost":1.5}}`)
	case r.URL.Path == "/media/u/gen-1/0.mp4":
		io.WriteString(w, "VIDEOBYTES")
	case r.URL.Path == "/v1/key":
		io.WriteString(w, `{"data":{"label":"test-key"}}`)
	case r.URL.Path == "/api/v1/billing/balance":
		w.WriteHeader(http.StatusPaymentRequired)
		io.WriteString(w, `{"code":402,"message":"Insufficient credits"}`)
	default:
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, `{"code":404,"message":"not found"}`)
	}
}

func run(t *testing.T, srv *httptest.Server, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	t.Setenv("VIBETOKEN_CONFIG_DIR", t.TempDir())
	t.Setenv("VIBETOKEN_API_KEY", "sk-rb-test")
	return runIn(srv, "", args...)
}

// runIn runs the CLI with the current environment and stdin.
func runIn(srv *httptest.Server, stdin string, args ...string) (stdout, stderr string, code int) {
	os.Setenv("VIBETOKEN_OUTPUT", "")
	var out, errb bytes.Buffer
	app := &App{Version: "test", In: strings.NewReader(stdin), Out: &out, Err: &errb}
	code = app.Run(context.Background(), append([]string{"--base-url", srv.URL}, args...))
	return out.String(), errb.String(), code
}

func TestVideoCreateWaitsAndDownloads(t *testing.T) {
	fake := &fakeAPI{t: t, finalStatus: "success", failFirst: 1}
	srv := httptest.NewServer(fake)
	defer srv.Close()
	dir := t.TempDir()

	out, stderr, code := run(t, srv, "video", "create", "-m", "m", "a cat", "--duration", "5",
		"-P", "ratio=16:9", "--poll-interval", "1ms", "--dir", dir, "--json")
	if code != ExitOK {
		t.Fatalf("exit %d, stderr: %s", code, stderr)
	}

	// The 429 was retried with the same idempotency key, so the server can
	// replay instead of billing twice.
	if len(fake.posts) != 2 {
		t.Fatalf("got %d POSTs, want 2 (one 429, one retry)", len(fake.posts))
	}
	k1, k2 := fake.posts[0].Header.Get("Idempotency-Key"), fake.posts[1].Header.Get("Idempotency-Key")
	if k1 == "" || k1 != k2 {
		t.Fatalf("idempotency keys %q and %q: want the same non-empty key", k1, k2)
	}
	body := fake.bodies[1]
	if body["prompt"] != "a cat" || body["duration"] != 5.0 || body["ratio"] != "16:9" || body["model"] != "m" {
		t.Fatalf("unexpected body %v", body)
	}
	if _, ok := body["aspect_ratio"]; ok {
		t.Fatalf("unset flag aspect_ratio was sent: %v", body)
	}

	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, out)
	}
	if got["status"] != "success" || got["extra_field"] != "kept" {
		t.Fatalf("JSON output lost API fields: %v", got)
	}
	files, _ := got["downloaded"].([]any)
	if len(files) != 1 {
		t.Fatalf("downloaded = %v, want one file", got["downloaded"])
	}
	want := filepath.Join(dir, "gen-1-0.mp4")
	if files[0] != want {
		t.Fatalf("downloaded %v, want %s", files[0], want)
	}
	if b, _ := os.ReadFile(want); string(b) != "VIDEOBYTES" {
		t.Fatalf("file content %q", b)
	}
}

func TestExitCodes(t *testing.T) {
	srv := httptest.NewServer(&fakeAPI{t: t, finalStatus: "failed"})
	defer srv.Close()

	tests := []struct {
		name string
		args []string
		want int
	}{
		{"generation failed", []string{"video", "create", "-m", "m", "-p", "x", "--poll-interval", "1ms"}, ExitGenerationFailed},
		{"insufficient credits", []string{"billing", "balance"}, ExitInsufficientCredit},
		{"not found", []string{"video", "get", "nope"}, ExitNotFound},
		{"bad key", []string{"video", "get", "gen-1", "--api-key", "sk-rb-wrong"}, ExitAuth},
		{"missing required flag", []string{"image", "create", "-p", "x"}, ExitUsage},
		{"bad param", []string{"image", "create", "-m", "m", "-P", "novalue"}, ExitUsage},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, stderr, code := run(t, srv, tc.args...)
			if code != tc.want {
				t.Fatalf("exit %d, want %d; stderr: %s", code, tc.want, stderr)
			}
		})
	}
}

func TestJSONErrorOnStderr(t *testing.T) {
	srv := httptest.NewServer(&fakeAPI{t: t})
	defer srv.Close()
	out, stderr, code := run(t, srv, "video", "get", "gen-1", "--api-key", "sk-rb-wrong", "--json")
	if code != ExitAuth || out != "" {
		t.Fatalf("exit %d, stdout %q", code, out)
	}
	var e struct {
		Error struct {
			Status    int    `json:"status"`
			RequestID string `json:"request_id"`
			ExitCode  int    `json:"exit_code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stderr), &e); err != nil {
		t.Fatalf("stderr is not JSON: %v\n%s", err, stderr)
	}
	if e.Error.Status != 401 || e.Error.RequestID != "rid-401" || e.Error.ExitCode != ExitAuth {
		t.Fatalf("unexpected error object %+v", e.Error)
	}
}

func TestSetParam(t *testing.T) {
	body := map[string]any{}
	for _, p := range []string{"n=2", "texture=false", "size=2K", `tags=["a","b"]`, "provider.options.minimax.vol=1.5", `quoted="12"`} {
		if err := setParam(body, p); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := json.Marshal(body)
	want := `{"n":2,"provider":{"options":{"minimax":{"vol":1.5}}},"quoted":"12","size":"2K","tags":["a","b"],"texture":false}`
	if string(got) != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestAuthLoginStoresKeyInKeyring(t *testing.T) {
	srv := httptest.NewServer(&fakeAPI{t: t})
	defer srv.Close()
	dir := t.TempDir()
	t.Setenv("VIBETOKEN_CONFIG_DIR", dir)
	t.Setenv("VIBETOKEN_API_KEY", "")
	t.Cleanup(func() { _ = config.KeyringDelete() })

	// A plaintext key left in the config file must be removed once the
	// keyring holds the key.
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"api_key":"sk-rb-old"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	out, stderr, code := runIn(srv, "sk-rb-test\n", "auth", "login")
	if code != ExitOK {
		t.Fatalf("login exit %d: %s", code, stderr)
	}
	if !strings.Contains(out, "test-key") {
		t.Fatalf("login output %q lacks the key label", out)
	}
	if got := config.KeyringGet(); got != "sk-rb-test" {
		t.Fatalf("keyring holds %q", got)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "config.json")); strings.Contains(string(b), "sk-rb") {
		t.Fatalf("config file still holds a key: %s", b)
	}

	// Later commands authenticate with the stored key, without the env var.
	out, stderr, code = runIn(srv, "", "auth", "status")
	if code != ExitOK || !strings.Contains(out, "Keychain") && !strings.Contains(out, "keyring") && !strings.Contains(out, "Credential") {
		t.Fatalf("status exit %d, out %q, stderr %s", code, out, stderr)
	}

	// Logout clears it.
	if _, stderr, code = runIn(srv, "", "auth", "logout"); code != ExitOK {
		t.Fatalf("logout exit %d: %s", code, stderr)
	}
	if _, _, code = runIn(srv, "", "auth", "status"); code != ExitAuth {
		t.Fatalf("status after logout exit %d, want %d", code, ExitAuth)
	}
}

func TestAuthLogin(t *testing.T) {
	srv := httptest.NewServer(&fakeAPI{t: t})
	defer srv.Close()
	tests := []struct {
		name, env, stdin string
		args             []string
		want             int
		stored           string // expected keyring value
		inFile           bool   // key expected in the config file
	}{
		{name: "empty stdin uses env key", env: "sk-rb-test", want: ExitOK, stored: "sk-rb-test"},
		{name: "stdin wins over env", env: "sk-rb-other", stdin: "sk-rb-test", want: ExitOK, stored: "sk-rb-test"},
		{name: "rejected key saves nothing", stdin: "sk-rb-wrong", want: ExitAuth},
		{name: "management key refused", stdin: "sk-rb-prov-abc", want: ExitUsage},
		{name: "not a key", stdin: "hello", want: ExitUsage},
		{name: "no key at all", want: ExitUsage},
		{name: "file storage", stdin: "sk-rb-test", args: []string{"--storage", "file"}, want: ExitOK, inFile: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("VIBETOKEN_CONFIG_DIR", dir)
			t.Setenv("VIBETOKEN_API_KEY", tc.env)
			_ = config.KeyringDelete()
			t.Cleanup(func() { _ = config.KeyringDelete() })

			_, stderr, code := runIn(srv, tc.stdin, append([]string{"auth", "login"}, tc.args...)...)
			if code != tc.want {
				t.Fatalf("exit %d, want %d; stderr: %s", code, tc.want, stderr)
			}
			if got := config.KeyringGet(); got != tc.stored {
				t.Fatalf("keyring holds %q, want %q", got, tc.stored)
			}
			b, _ := os.ReadFile(filepath.Join(dir, "config.json"))
			if strings.Contains(string(b), "sk-rb-test") != tc.inFile {
				t.Fatalf("config file = %q, want key in file: %v", b, tc.inFile)
			}
			if tc.inFile {
				if fi, _ := os.Stat(filepath.Join(dir, "config.json")); fi.Mode().Perm() != 0o600 {
					t.Fatalf("config file mode %v, want 0600", fi.Mode().Perm())
				}
			}
		})
	}
}
