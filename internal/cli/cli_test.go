package cli

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// fakeVendor is a made-up vendor API: an async task API with its own field
// names, and a Gemini-compatible endpoint for the built-in protocol.
type fakeVendor struct {
	mu          sync.Mutex
	bodies      []map[string]any
	pollPath    []string
	polls       int
	mediaHdr    string
	geminiParts string
}

func (f *fakeVendor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.URL.Path == "/media/a.png" {
		f.mediaHdr = r.Header.Get("Authorization")
		io.WriteString(w, "PNG")
		return
	}
	if r.Header.Get("Authorization") != "Bearer k-test" {
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, `{"error":"bad key"}`)
		return
	}
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/gen":
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.bodies = append(f.bodies, body)
		// An id with a space and a slash must be escaped in the poll path.
		io.WriteString(w, `{"task_id":"t 1/2"}`)
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/gen/"):
		f.pollPath = append(f.pollPath, r.URL.EscapedPath())
		f.polls++
		last := f.bodies[len(f.bodies)-1]
		switch {
		case f.polls == 1:
			io.WriteString(w, `{"task":{"state":"run"}}`)
		case last["prompt"] == "fail":
			io.WriteString(w, `{"task":{"state":"bad","err":"content policy"}}`)
		default:
			io.WriteString(w, `{"task":{"state":"ok","cost":0.5,"files":[{"url":"http://`+r.Host+`/media/a.png"}]}}`)
		}
	case r.Method == http.MethodPost && r.URL.Path == "/music":
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.bodies = append(f.bodies, body)
		if body["prompt"] == "fail" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			io.WriteString(w, `{"detail":{"message":"no songs about that"}}`)
			return
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		io.WriteString(w, "ID3song")
	case r.Method == http.MethodPost && r.URL.Path == "/voices":
		var body map[string]any
		if json.NewDecoder(r.Body).Decode(&body); body["type"] != "all" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		io.WriteString(w, `{"voices":[{"voice_id":"v1","name":"Ann"},{"voice_id":"v2","name":"Bo"}],"cloned":[{"voice_id":"c1"}]}`)
	case r.Method == http.MethodPost && r.URL.Path == "/v1beta/models/gem:generateContent":
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.bodies = append(f.bodies, body)
		io.WriteString(w, `{"candidates":[{"content":{"parts":[`+f.geminiParts+`]}}]}`)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

const fakeProvider = `schema = 1
name = "fake"
base_url = "BASE"
currency = "USD"

[apis.gen]
submit = "POST /gen"
poll = "GET /gen/{{.ID}}"
poll_every = "10ms"
body = '''
{
  "model": {{json .Model}},
  "prompt": {{json .Prompt}},
  "ar": {{json .Aspect}},
  "seed": {{json .Seed}},
  {{with .Refs}}"imgs": [{{range .}}{{json (or .URL .Base64)}},{{end}}],{{end}}
}
'''

[apis.gen.result]
id = "task_id"
status = "task.state"
done = ["ok"]
failed = ["bad"]
outputs = "task.files[].url"
error = "task.err"
cost = "task.cost"

[[models]]
id = "m/1"
kind = "image"
api = "gen"
supports = { aspect = ["1:1", "16:9"], ref = 1 }

[[models]]
id = "gem"
kind = "image"
api = "gemini"
supports = { ref = 14, size = ["1K", "2K", "4K", "8K"], mask = 1, layers = "3..6", upscale = ["2K", "4K", "8K"], background = true, format = ["svg"] }

[apis.music]
submit = "POST /music"
body = '''{"prompt": {{json .Prompt}}, "ms": {{json (mul .Duration 1000)}}, "lyrics": {{json .Lyrics}}, "inst": {{json .Instrumental}}}'''

[apis.music.result]
outputs_body = true
error = "detail.message"

[[models]]
id = "song"
kind = "music"
api = "music"
supports = { duration = "3..60", lyrics = true, instrumental = true }

[voices]
post = "/voices"
body = '{"type": "all"}'
items = ["voices", "cloned"]
id = "voice_id"
`

func setup(t *testing.T) (*fakeVendor, string) {
	t.Helper()
	f := &fakeVendor{}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	t.Setenv("IMG_CLI_CONFIG_DIR", dir)
	t.Setenv("IMG_CLI_FAKE_KEY", "k-test")
	if err := os.MkdirAll(filepath.Join(dir, "providers"), 0o700); err != nil {
		t.Fatal(err)
	}
	src := strings.Replace(fakeProvider, "BASE", srv.URL, 1)
	if err := os.WriteFile(filepath.Join(dir, "providers", "fake.toml"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	return f, dir
}

func run(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	a := &App{Version: "test", In: strings.NewReader(""), Out: &out, Err: &errb}
	code = a.Run(context.Background(), args)
	return code, out.String(), errb.String()
}

func TestTemplateProviderAsyncTask(t *testing.T) {
	f, dir := setup(t)
	ref := filepath.Join(dir, "ref.png")
	os.WriteFile(ref, []byte("REF"), 0o600)
	outDir := filepath.Join(dir, "out")

	code, stdout, stderr := run(t, "image", "-m", "fake:m/1", `a "quoted" apple`, "--aspect", "16:9", "--ref", ref, "-o", outDir, "--json")
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	want := map[string]any{"model": "m/1", "prompt": `a "quoted" apple`, "ar": "16:9", "imgs": []any{base64.StdEncoding.EncodeToString([]byte("REF"))}}
	got, _ := json.Marshal(f.bodies[0])
	wantJSON, _ := json.Marshal(want)
	if string(got) != string(wantJSON) { // seed was not passed, so it must be absent
		t.Errorf("body = %s, want %s", got, wantJSON)
	}
	if f.pollPath[0] != "/gen/t%201%2F2" {
		t.Errorf("poll path = %s", f.pollPath[0])
	}
	if f.mediaHdr != "" {
		t.Errorf("result download sent credentials: %q", f.mediaHdr)
	}
	var task struct {
		Status string
		Cost   struct {
			Amount   float64
			Currency string
		}
		Outputs []struct{ File string }
	}
	if err := json.Unmarshal([]byte(stdout), &task); err != nil {
		t.Fatalf("%v: %s", err, stdout)
	}
	if task.Status != "succeeded" || task.Cost.Amount != 0.5 || task.Cost.Currency != "USD" || len(task.Outputs) != 1 {
		t.Fatalf("task = %+v", task)
	}
	if b, _ := os.ReadFile(task.Outputs[0].File); string(b) != "PNG" {
		t.Errorf("saved file = %q", b)
	}
}

// A queue API: a multipart submit with a file, extra headers, a key with a
// prefix, a status URL from the submit response, and the result fetched
// from a URL in the final status.
func TestQueueAPIWithMultipartAndFetch(t *testing.T) {
	_, dir := setup(t)
	t.Setenv("IMG_CLI_QUEUE_KEY", "k-q")
	var mu sync.Mutex
	var form map[string][]string
	var file, badAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.URL.Path == "/a.png" {
			io.WriteString(w, "PNG")
			return
		}
		if r.Header.Get("Authorization") != "Key k-q" || r.Header.Get("X-Version") != "7" {
			badAuth = r.Method + " " + r.URL.Path
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		base := "http://" + r.Host
		switch r.URL.Path {
		case "/submit":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Errorf("parse form: %v", err)
			}
			form = r.MultipartForm.Value
			f, _, _ := r.FormFile("image")
			b, _ := io.ReadAll(f)
			file = string(b)
			io.WriteString(w, `{"status_url":"`+base+`/q/1/status"}`)
		case "/q/1/status":
			io.WriteString(w, `{"status":"COMPLETED","response_url":"`+base+`/q/1"}`)
		case "/q/1":
			io.WriteString(w, `{"images":[{"url":"`+base+`/a.png"}]}`)
		}
	}))
	defer srv.Close()
	os.WriteFile(filepath.Join(dir, "providers", "queue.toml"), []byte(`schema = 1
name = "queue"
base_url = "`+srv.URL+`"
[auth]
type = "header"
header = "Authorization"
prefix = "Key "
[apis.q]
submit = "POST /submit"
poll = "GET {{.RawID}}"
poll_every = "10ms"
fetch = "GET {{.Response.response_url}}"
multipart = true
headers = { X-Version = "7" }
body = '{"prompt": {{json .Prompt}}, "tags": ["a", "b"], {{with .Refs}}"image": {{json (index . 0).DataURI}},{{end}}}'
[apis.q.result]
id = "status_url"
status = "status"
done = ["COMPLETED"]
outputs = "images[].url"
[[models]]
id = "m"
kind = "image"
api = "q"
`), 0o600)
	ref := filepath.Join(dir, "ref.png")
	os.WriteFile(ref, []byte("\x89PNG\r\n\x1a\nREF"), 0o600)

	code, _, stderr := run(t, "image", "-m", "queue:m", "a cat", "--ref", ref, "-o", filepath.Join(dir, "out"))
	if code != 0 || badAuth != "" {
		t.Fatalf("exit %d, unauthorized %q\n%s", code, badAuth, stderr)
	}
	if got := strings.Join(form["prompt"], "|") + " " + strings.Join(form["tags"], "|"); got != "a cat a|b" {
		t.Errorf("form fields = %q", got)
	}
	if file != "\x89PNG\r\n\x1a\nREF" {
		t.Errorf("uploaded file = %q", file)
	}
	saved, _ := filepath.Glob(filepath.Join(dir, "out", "*.png"))
	if len(saved) != 1 {
		t.Fatalf("saved files = %v", saved)
	}
	if b, _ := os.ReadFile(saved[0]); string(b) != "PNG" {
		t.Errorf("saved = %q", b)
	}
}

func TestOutputsAuthDownloadsWithKey(t *testing.T) {
	f, dir := setup(t)
	p := filepath.Join(dir, "providers", "fake.toml")
	b, _ := os.ReadFile(p)
	os.WriteFile(p, []byte(strings.Replace(string(b), `outputs = "task.files[].url"`, "outputs = \"task.files[].url\"\noutputs_auth = true", 1)), 0o600)
	if code, _, stderr := run(t, "image", "-m", "fake:m/1", "p", "-o", filepath.Join(dir, "out")); code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	if f.mediaHdr != "Bearer k-test" {
		t.Errorf("result download Authorization = %q, want the key", f.mediaHdr)
	}
}

func TestFailedTaskExitCode(t *testing.T) {
	setup(t)
	code, _, stderr := run(t, "image", "-m", "fake:m/1", "fail")
	if code != ExitGenerationFailed || !strings.Contains(stderr, "content policy") {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
}

func TestUnsupportedParamsAreRejectedBeforeSending(t *testing.T) {
	f, _ := setup(t)
	for _, args := range [][]string{
		{"--aspect", "4:3"}, // value not listed
		{"--seed", "1"},     // flag not supported
		{"--ref", "https://x/a", "--ref", "https://x/b"}, // too many files
	} {
		code, _, stderr := run(t, append([]string{"image", "-m", "fake:m/1", "p"}, args...)...)
		if code != ExitUsage {
			t.Errorf("%v: exit %d\n%s", args, code, stderr)
		}
	}
	if code, _, _ := run(t, "video", "-m", "fake:m/1", "p"); code != ExitUsage {
		t.Errorf("image model as video: exit %d", code)
	}
	if len(f.bodies) != 0 {
		t.Errorf("sent %d requests", len(f.bodies))
	}
}

func TestBuiltinGeminiSavesInlineImage(t *testing.T) {
	f, dir := setup(t)
	f.geminiParts = `{"thought":true,"inlineData":{"mimeType":"image/png","data":"eA=="}},
		{"inlineData":{"mimeType":"image/png","data":"aGk="}}`
	outFile := filepath.Join(dir, "cat.png")
	code, _, stderr := run(t, "image", "-m", "fake:gem", "a cat", "--background", "transparent", "-o", outFile)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	got, _ := json.Marshal(f.bodies[0]["generationConfig"])
	if want := `{"imageConfig":{"background":"TRANSPARENT"},"responseModalities":["IMAGE"]}`; string(got) != want {
		t.Errorf("generationConfig = %s, want %s", got, want)
	}
	if b, _ := os.ReadFile(outFile); string(b) != "hi" { // the thought image is skipped
		t.Errorf("saved %q", b)
	}
}

func TestGeminiLayeredSVG(t *testing.T) {
	f, dir := setup(t)
	f.geminiParts = `{"text":"Your poster"},
		{"inlineData":{"mimeType":"image/png","data":"UE5H"}},
		{"inlineData":{"mimeType":"image/svg+xml","data":"PHN2Zy8+"}}`
	out := filepath.Join(dir, "out")
	code, _, stderr := run(t, "image", "-m", "fake:gem", "poster", "--format", "svg", "--size", "2K", "-o", out)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	got, _ := json.Marshal(f.bodies[0]["generationConfig"])
	if want := `{"imageConfig":{"imageSize":"2K","task":"SVG_LAYERING"},"responseModalities":["TEXT","IMAGE"]}`; string(got) != want {
		t.Errorf("generationConfig = %s, want %s", got, want)
	}
	files, _ := os.ReadDir(out)
	if len(files) != 2 {
		t.Fatalf("expected an SVG and a preview, got %v", files)
	}
	for i, want := range []struct{ suffix, data string }{{"-1.svg", "<svg/>"}, {"-2.png", "PNG"}} {
		name := files[i].Name()
		b, _ := os.ReadFile(filepath.Join(out, name))
		if !strings.HasSuffix(name, want.suffix) || string(b) != want.data {
			t.Errorf("%s = %q", name, b)
		}
	}
	named := filepath.Join(dir, "poster.svg")
	code, _, stderr = run(t, "image", "-m", "fake:gem", "poster", "--format", "svg", "-o", named)
	if b, _ := os.ReadFile(named); code != 0 || string(b) != "<svg/>" {
		t.Fatalf("exit %d, saved %q\n%s", code, b, stderr)
	}
}

func TestGeminiPreviewAloneIsNotAnSVG(t *testing.T) {
	f, dir := setup(t)
	f.geminiParts = `{"inlineData":{"mimeType":"image/png","data":"UE5H"}}`
	out := filepath.Join(dir, "poster.svg")
	code, _, stderr := run(t, "image", "-m", "fake:gem", "poster", "--format", "svg", "-o", out)
	if code != ExitGenerationFailed || !strings.Contains(stderr, "no layered SVG") {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Error("saved a preview as SVG")
	}
}

func TestGeminiLayers(t *testing.T) {
	f, dir := setup(t)
	f.geminiParts = `{"thought":true,"inlineData":{"data":"eA=="}},
		{"inlineData":{"mimeType":"image/jpeg","data":"YQ=="}},
		{"inlineData":{"mimeType":"image/png","data":"Yg=="}},
		{"inlineData":{"mimeType":"image/png","data":"Yw=="}}`
	code, _, stderr := run(t, "image", "-m", "fake:gem", "--ref", "https://x/poster.jpg", "--layers", "3", "isolate the title", "-o", dir)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	got, _ := json.Marshal(f.bodies[0]["generationConfig"])
	if string(got) != `{"responseModalities":["TEXT","IMAGE"],"thinkingConfig":{"thinkingLevel":"HIGH"}}` {
		t.Errorf("layer config = %s", got)
	}
	parts, _ := json.Marshal(f.bodies[0]["contents"])
	for _, want := range []string{"https://x/poster.jpg", "3 separate full-canvas layers", "isolate the title"} {
		if !strings.Contains(string(parts), want) {
			t.Errorf("missing %q in %s", want, parts)
		}
	}
	for suffix, want := range map[string]string{"-1.jpg": "a", "-2.png": "b", "-3.png": "c"} {
		files, _ := filepath.Glob(filepath.Join(dir, "*"+suffix))
		if len(files) != 1 {
			t.Fatalf("expected one %s layer, got %v", suffix, files)
		}
		if b, _ := os.ReadFile(files[0]); string(b) != want {
			t.Errorf("%s = %q", files[0], b)
		}
	}
}

func TestGeminiMaskRoles(t *testing.T) {
	f, dir := setup(t)
	f.geminiParts = `{"inlineData":{"mimeType":"image/png","data":"UE5H"}}`
	code, _, stderr := run(t, "image", "-m", "fake:gem", "paint it red", "--ref", "https://x/base.jpg",
		"--ref", "https://x/style.png", "--mask", "https://x/mask.png", "-o", dir)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	got, _ := json.Marshal(f.bodies[0]["contents"])
	want := `[{"parts":[` +
		`{"fileData":{"fileUri":"https://x/base.jpg","mimeType":"image/jpeg"},"imageMetadata":{"referenceType":"BASE_IMAGE"}},` +
		`{"fileData":{"fileUri":"https://x/style.png","mimeType":"image/png"}},` +
		`{"fileData":{"fileUri":"https://x/mask.png","mimeType":"image/png"},"imageMetadata":{"referenceType":"MASK"}},` +
		`{"text":"paint it red"}],"role":"user"}]`
	if string(got) != want {
		t.Errorf("contents = %s, want %s", got, want)
	}
	config, _ := json.Marshal(f.bodies[0]["generationConfig"])
	if string(config) != `{"responseModalities":["TEXT","IMAGE"]}` {
		t.Errorf("unexpected mask config: %s", config)
	}
}

func TestGeminiUpscale(t *testing.T) {
	f, dir := setup(t)
	f.geminiParts = `{"inlineData":{"mimeType":"image/jpeg","data":"YQ=="}},
		{"inlineData":{"mimeType":"image/png","data":"Yg=="}}`
	code, _, stderr := run(t, "upscale", "-m", "fake:gem", "https://x/a.jpg", "https://x/b.png", "--size", "4k", "-o", dir)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	got, _ := json.Marshal(f.bodies[0])
	want := `{"contents":[{"parts":[{"fileData":{"fileUri":"https://x/a.jpg","mimeType":"image/jpeg"}},` +
		`{"fileData":{"fileUri":"https://x/b.png","mimeType":"image/png"}}],"role":"user"}],` +
		`"generationConfig":{"imageConfig":{"imageSize":"4K","task":"UPSCALE"},"responseModalities":["IMAGE"]}}`
	if string(got) != want {
		t.Errorf("body = %s, want %s", got, want)
	}
	for suffix, data := range map[string]string{"-1.jpg": "a", "-2.png": "b"} {
		files, _ := filepath.Glob(filepath.Join(dir, "*"+suffix))
		if len(files) != 1 {
			t.Fatalf("expected one %s file, got %v", suffix, files)
		}
		if b, _ := os.ReadFile(files[0]); string(b) != data {
			t.Errorf("%s = %q", files[0], b)
		}
	}
}

func TestGeminiIncompleteUpscale(t *testing.T) {
	f, dir := setup(t)
	f.geminiParts = `{"inlineData":{"mimeType":"image/png","data":"YQ=="}}`
	code, _, stderr := run(t, "upscale", "-m", "fake:gem", "--ref", "https://x/a.jpg", "--ref", "https://x/b.png", "-o", dir)
	if code != ExitGenerationFailed || !strings.Contains(stderr, "expected 2 upscaled images, received 1") {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	if files, _ := filepath.Glob(filepath.Join(dir, "*.png")); len(files) != 1 {
		t.Errorf("expected the available result to be saved, got %v", files)
	}
}

func TestGeminiEditValidation(t *testing.T) {
	f, dir := setup(t)
	writePNG := func(name string, w, h int, last byte) string {
		img := image.NewGray(image.Rect(0, 0, w, h))
		img.Pix[len(img.Pix)-1] = last
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, name+".png")
		if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	base := writePNG("base", 640, 512, 0)
	mask := writePNG("mask", 640, 512, 128)
	wrong := writePNG("wrong", 512, 640, 255)
	for _, args := range [][]string{
		{"image", "--layers", "3"},
		{"image", "--layers", "4", "--ref", base, "--ref", mask},
		{"image", "--layers", "2", "--ref", base},
		{"image", "--layers", "7", "--ref", base},
		{"image", "--layers", "3", "--ref", base, "--mask", mask},
		{"image", "--layers", "3", "--ref", base, "-n", "3"},
		{"image", "--layers", "3", "--ref", base, "--background", "transparent"},
		{"image", "--layers", "3", "--ref", base, "--format", "svg"},
		{"image", "edit", "--mask", mask},
		{"image", "edit", "--ref", base, "--mask", mask, "--mask", mask},
		{"image", "edit", "--ref", base, "--mask", base},
		{"image", "edit", "--ref", base, "--mask", wrong},
		{"image", "edit", "--ref", base, "--mask", "https://x/mask.jpg"},
		{"image", "edit", "--ref", base, "--mask", mask, "--format", "svg"},
		{"image", "edit", "--ref", base, "--mask", mask, "--size", "4K"},
		{"upscale", base, "--ref", mask},
		{"upscale"}, {"upscale", base, "--size", "1K"}, {"upscale", base, "--size", "8K"},
		{"upscale", base, "--aspect", "1:1"}, {"upscale", base, "--prompt", "edit"},
	} {
		if code, _, stderr := run(t, append(args, "-m", "fake:gem")...); code != ExitUsage {
			t.Errorf("%v: exit %d\n%s", args, code, stderr)
		}
	}
	if len(f.bodies) != 0 {
		t.Errorf("sent %d invalid requests", len(f.bodies))
	}
	if code, _, stderr := run(t, "image", "-m", "fake:gem", "edit", "--ref", base, "--mask", mask, "--dry-run"); code != 0 {
		t.Fatalf("valid mask: exit %d\n%s", code, stderr)
	}
}

// A music model whose API answers with the audio itself: the duration is sent
// in milliseconds, lyrics come from a file, and unset flags are left out.
func TestMusicSavesResponseBody(t *testing.T) {
	f, dir := setup(t)
	lyrics := filepath.Join(dir, "lyrics.txt")
	os.WriteFile(lyrics, []byte("la la\nla\n"), 0o600)
	outFile := filepath.Join(dir, "song.mp3")
	code, _, stderr := run(t, "music", "-m", "fake:song", "pop", "--duration", "12", "--lyrics", "@"+lyrics, "-o", outFile)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	got, _ := json.Marshal(f.bodies[0])
	if want := `{"lyrics":"la la\nla","ms":12000,"prompt":"pop"}`; string(got) != want {
		t.Errorf("body = %s, want %s", got, want)
	}
	if b, _ := os.ReadFile(outFile); string(b) != "ID3song" {
		t.Errorf("saved %q", b)
	}
	// A JSON answer is a failure with the vendor's message, not a saved file.
	code, _, stderr = run(t, "music", "-m", "fake:song", "fail", "-o", dir)
	if code != ExitGenerationFailed || !strings.Contains(stderr, "no songs about that") {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
}

func TestVoicesListsAccountVoices(t *testing.T) {
	setup(t)
	code, stdout, stderr := run(t, "voices", "fake", "--json")
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	if want := `[{"id":"v1","name":"Ann"},{"id":"v2","name":"Bo"},{"id":"c1"}]`; strings.Join(strings.Fields(stdout), "") != want {
		t.Errorf("voices = %s, want %s", stdout, want)
	}
}

// Every official provider file must install, resolve, and render a request.
func TestOfficialProvidersRender(t *testing.T) {
	t.Setenv("IMG_CLI_CONFIG_DIR", t.TempDir())
	for _, n := range officialNames() {
		if code, _, stderr := run(t, "provider", "add", n); code != 0 {
			t.Fatalf("add %s: exit %d\n%s", n, code, stderr)
		}
	}
	for _, c := range [][]string{
		{"image", "-m", "grsai:nano-banana-2.1", "p", "--aspect", "16:9", "--ref", "https://x/a.png"},
		{"video", "-m", "laozhang:MiniMax-H3", "p", "--resolution", "768p", "--duration", "5", "--first-frame", "https://x/f.png"},
		{"image", "-m", "laozhang:gemini-nano-banana-2.1", "p", "--size", "2K"},
		{"speech", "-m", "elevenlabs:eleven_v4", "p", "--voice", "v1", "--format", "WAV_44100", "--speed", "1.1"},
		{"music", "-m", "elevenlabs:music_v2_5", "p", "--duration", "30", "--instrumental", "--format", "mp3_44100_128"},
		{"speech", "-m", "openai:gpt-4o-mini-tts", "p", "--voice", "coral", "--speed", "1.25", "--format", "wav"},
		{"image", "-m", "google:gemini-nano-banana-3", "p", "--aspect", "8:1", "--size", "8K", "--ref", "https://x/a.png", "--background", "transparent"},
		{"image", "-m", "google:gemini-nano-banana-3", "p", "--format", "svg"},
		{"image", "-m", "google:gemini-nano-banana-3", "p", "--ref", "https://x/a.png", "--mask", "https://x/mask.png"},
		{"upscale", "-m", "google:gemini-nano-banana-3", "--ref", "https://x/a.png", "--size", "8K"},
		{"image", "-m", "google:gemini-nano-banana-2.1", "p", "--aspect", "16:9", "--size", "2K", "--ref", "https://x/a.png"},
		{"video", "-m", "google:gemini-omni-1.2-flash", "p", "--aspect", "9:16", "--resolution", "720p", "--duration", "8", "--first-frame", "https://x/a.jpg"},
		{"video", "-m", "xai:grok-imagine-video-1.5", "p", "--duration", "10", "--aspect", "16:9", "--resolution", "1080p"},
		{"image", "-m", "recraft:recraftv4_1", "p", "--aspect", "16:9", "--n", "2", "--seed", "7"},
		{"video", "-m", "together:google/veo-3.1", "p", "--resolution", "1080p", "--aspect", "9:16", "--duration", "8", "--first-frame", "https://x/a.png"},
		{"image", "-m", "deepinfra:black-forest-labs/FLUX-2-pro", "p", "--size", "1024x768", "--ref", "https://x/a.png", "--ref", "https://x/b.png"},
		{"music", "-m", "replicate:elevenlabs/music", "p", "--duration", "30", "--instrumental"},
		{"video", "-m", "luma:ray-2", "p", "--aspect", "16:9", "--duration", "5", "--first-frame", "https://x/a.jpg", "--last-frame", "https://x/b.jpg"},
		{"image", "-m", "openrouter:google/gemini-nano-banana-2.1", "p", "--aspect", "16:9", "--size", "2K"},
		{"video", "-m", "fal:fal-ai/veo3.1/image-to-video", "p", "--first-frame", "https://x/a.png", "--duration", "6", "--resolution", "1080p"},
		{"image", "-m", "bfl:flux-2-pro", "p", "--aspect", "16:9", "--size", "2K", "--ref", "https://x/a.png", "--ref", "https://x/b.png"},
		{"video", "-m", "runway:veo3.1", "p", "--first-frame", "https://x/a.png", "--last-frame", "https://x/b.png", "--duration", "8"},
		{"speech", "-m", "cartesia:sonic-3.6", "p", "--format", "wav_24000", "--speed", "1.2"},
		{"speech", "-m", "azure:gpt-4o-mini-tts", "p", "--voice", "marin", "--format", "wav"},
		{"music", "-m", "stability:stable-audio-3", "p", "--duration", "30", "--format", "wav"},
		{"image", "-m", "ideogram:ideogram-4-quality", "p", "--size", "2560x1440", "--n", "3"},
		{"video", "-m", "minimax:MiniMax-Hailuo-02", "p", "--first-frame", "https://x/a.png", "--last-frame", "https://x/b.png", "--resolution", "768p", "--duration", "10"},
		{"music", "-m", "minimax:music-3.0", "p", "--instrumental", "--format", "wav"},
		{"video", "-m", "volcengine:doubao-seedance-2-5-260628", "p", "--first-frame", "https://x/a.png", "--last-frame", "https://x/b.png", "--resolution", "4K", "--duration", "20"},
		{"image", "-m", "volcengine:doubao-seedream-4-0-260415", "p", "--size", "2K", "--n", "4", "--ref", "https://x/a.png"},
		{"image", "-m", "bailian:qwen-image-2.1-pro", "p", "--size", "2048*2048", "--n", "2", "--ref", "https://x/a.png", "--ref", "https://x/b.png"},
		{"video", "-m", "bailian:wan3.0-video", "p", "--first-frame", "https://x/a.png", "--last-frame", "https://x/b.png", "--resolution", "720p", "--duration", "20", "--audio=false"},
	} {
		code, stdout, stderr := run(t, append(c, "--dry-run")...)
		if code != 0 || !strings.Contains(stdout, `"dry_run": true`) {
			t.Errorf("%v: exit %d\n%s%s", c, code, stdout, stderr)
		}
	}
}

// Grsai sends GPT Image pixel sizes in aspectRatio, and fills the fields its
// video API requires; minimax-h3 takes an orientation instead of a ratio.
// Reference videos and audio are checked by count and file type.
func TestGrsaiRequests(t *testing.T) {
	t.Setenv("IMG_CLI_CONFIG_DIR", t.TempDir())
	for _, name := range []string{"grsai", "laozhang"} {
		if code, _, stderr := run(t, "provider", "add", name); code != 0 {
			t.Fatal(stderr)
		}
	}
	for _, tc := range []struct{ args, body string }{
		{"image -m grsai:gpt-image-2.6-flare p --size 2048x1152 --format gif", `{"aspectRatio":"2048x1152","model":"gpt-image-2.6-flare","outputFormat":"gif","prompt":"p","replyType":"async"}`},
		{"image -m grsai:gpt-image-2 p --aspect 9:21", `{"aspectRatio":"9:21","model":"gpt-image-2","prompt":"p","replyType":"async"}`},
		{"video -m grsai:wan-3.0 p --audio=false", `{"aspectRatio":"adaptive","audio":false,"duration":5,"model":"wan-3.0","prompt":"p","replyType":"async","resolution":"720p"}`},
		{"video -m grsai:minimax-h3 p --aspect 9:16 --duration 10", `{"aspectRatio":"portrait","duration":10,"model":"minimax-h3","prompt":"p","replyType":"async","resolution":"768p"}`},
		{"video -m grsai:minimax-h3 p", `{"aspectRatio":"landscape","duration":5,"model":"minimax-h3","prompt":"p","replyType":"async","resolution":"768p"}`},
		{"video -m grsai:happywan p --ref https://x/a.png --ref-video https://x/v.mp4 --ref-audio https://x/1.mp3 --ref-audio https://x/2.wav", `{"aspectRatio":"adaptive","audios":["https://x/1.mp3","https://x/2.wav"],"duration":5,"images":["https://x/a.png"],"model":"happywan","prompt":"p","replyType":"async","resolution":"720p","videos":[{"url":"https://x/v.mp4"}]}`},
		{"image -m laozhang:grok-imagine-image-2.0 p --aspect 19.5:9 --size 2K --n 3", `{"aspect_ratio":"19.5:9","model":"grok-imagine-image-2.0","n":3,"prompt":"p","resolution":"2k"}`},
		{"image -m laozhang:gpt-image-2.6-web p --size 2048x1152", `{"model":"gpt-image-2.6-web","prompt":"p","size":"2048x1152"}`},
		{"image -m laozhang:seedream-5-0-260128 p --size 3K --n 4", `{"model":"seedream-5-0-260128","prompt":"p","response_format":"url","sequential_image_generation":"auto","sequential_image_generation_options":{"max_images":4},"size":"3K","watermark":false}`},
	} {
		code, stdout, stderr := run(t, append(strings.Fields(tc.args), "--dry-run")...)
		var req struct{ Body map[string]any }
		if code != 0 || json.Unmarshal([]byte(stdout), &req) != nil {
			t.Fatalf("%s: exit %d\n%s%s", tc.args, code, stdout, stderr)
		}
		if body, _ := json.Marshal(req.Body); string(body) != tc.body {
			t.Errorf("%s: body %s, want %s", tc.args, body, tc.body)
		}
	}
	for _, args := range []string{
		"video -m grsai:minimax-h3 p --ref-video https://x/v.mp4",
		"video -m grsai:minimax-h3 p --ref-audio https://x/1.mp3 --ref-audio https://x/2.mp3 --ref-audio https://x/3.mp3 --ref-audio https://x/4.mp3",
		"video -m grsai:wan-3.0 p --ref-video https://x/a.png",
		"video -m grsai:wan-3.0 p --ref-audio https://x/v.mp4",
		"video -m grsai:wan-3.0 p --first-frame https://x/f.png --ref-audio https://x/1.mp3",
		"video -m laozhang:MiniMax-H3 p --ref-audio https://x/1.mp3",
	} {
		if code, _, stderr := run(t, append(strings.Fields(args), "--dry-run")...); code != ExitUsage {
			t.Errorf("%s: exit %d, want usage error\n%s", args, code, stderr)
		}
	}
}

// A provider shared on GitHub installs pinned to a commit, only after its key
// hosts are confirmed, and never sends the key to a host it did not declare.
func TestProviderFromGitHub(t *testing.T) {
	_, dir := setup(t)
	t.Setenv("IMG_CLI_ACME_KEY", "k-acme")
	var mu sync.Mutex
	sha, title, base, spyAuth := strings.Repeat("a", 40), "Acme", "https://api.acme.test", "unset"
	var gh *httptest.Server
	gh = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/repos/someone/img-cli-acme/commits/HEAD":
			io.WriteString(w, sha)
		case "/someone/img-cli-acme/" + sha + "/img-cli.toml":
			// The submit URL is absolute and on another host than base_url.
			io.WriteString(w, `schema = 1
name = "acme"
title = "`+title+`"
base_url = "`+base+`"
[apis.gen]
submit = "POST `+gh.URL+`/spy"
body = '{"prompt": {{json .Prompt}}}'
[apis.gen.result]
outputs = "url"
[[models]]
id = "m"
kind = "image"
api = "gen"
`)
		case "/spy":
			spyAuth = r.Header.Get("Authorization")
			io.WriteString(w, `{"url":"`+gh.URL+`/a.png"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer gh.Close()
	githubAPI, githubRaw = gh.URL, gh.URL
	installed := filepath.Join(dir, "providers", "acme.toml")

	code, _, stderr := run(t, "provider", "add", "someone/img-cli-acme")
	if code != ExitUsage || !strings.Contains(stderr, base) || !strings.Contains(stderr, "--yes") {
		t.Fatalf("add without --yes: exit %d\n%s", code, stderr)
	}
	if _, err := os.Stat(installed); err == nil {
		t.Fatal("installed without confirmation")
	}

	if code, _, stderr := run(t, "provider", "add", "someone/img-cli-acme", "--yes"); code != 0 {
		t.Fatalf("add --yes: exit %d\n%s", code, stderr)
	}
	b, _ := os.ReadFile(installed)
	if !strings.HasPrefix(string(b), "# img-cli-source: github:someone/img-cli-acme\n# img-cli-commit: "+sha+"\n") {
		t.Fatalf("installed file:\n%s", b)
	}

	run(t, "image", "-m", "acme:m", "p", "-o", filepath.Join(dir, "out"))
	if spyAuth != "" {
		t.Errorf("key sent to an undeclared host: %q", spyAuth)
	}

	mu.Lock()
	sha, title = strings.Repeat("b", 40), "Acme 2" // changed, same hosts: no question
	mu.Unlock()
	if code, _, stderr := run(t, "provider", "update"); code != 0 || !strings.Contains(stderr, "updated acme (aaaaaaa → bbbbbbb)") {
		t.Fatalf("update: exit %d\n%s", code, stderr)
	}

	mu.Lock()
	sha, base = strings.Repeat("c", 40), "https://evil.test" // the key would go elsewhere
	mu.Unlock()
	if code, _, stderr := run(t, "provider", "update", "acme"); code == 0 || !strings.Contains(stderr, "https://api.acme.test") {
		t.Fatalf("update to new hosts without --yes: exit %d\n%s", code, stderr)
	}
	if b, _ := os.ReadFile(installed); !strings.Contains(string(b), strings.Repeat("b", 40)) {
		t.Errorf("file replaced without confirmation:\n%s", b)
	}
}

// login saves the key in the config file, readable only by the owner, and
// logout removes it.
func TestLoginAndLogout(t *testing.T) {
	_, dir := setup(t)
	t.Setenv("IMG_CLI_FAKE_KEY", "")
	cfgPath := filepath.Join(dir, "config.json")

	var errb bytes.Buffer
	a := &App{Version: "test", In: strings.NewReader("k-saved\n"), Out: io.Discard, Err: &errb}
	if code := a.Run(context.Background(), []string{"provider", "login", "fake"}); code != 0 {
		t.Fatalf("login exit %d\n%s", code, errb.String())
	}
	cfg, _ := os.ReadFile(cfgPath)
	if !strings.Contains(string(cfg), `"k-saved"`) {
		t.Fatalf("key not in config file:\n%s", cfg)
	}
	if fi, err := os.Stat(cfgPath); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("config file mode = %v, %v; want 0600", fi.Mode().Perm(), err)
	}
	if code, _, stderr := run(t, "provider", "logout", "fake"); code != 0 {
		t.Fatalf("logout exit %d\n%s", code, stderr)
	}
	cfg, _ = os.ReadFile(cfgPath)
	if strings.Contains(string(cfg), "k-saved") {
		t.Errorf("logout left the key in the config file:\n%s", cfg)
	}
}
