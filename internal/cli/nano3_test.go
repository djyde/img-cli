package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/djyde/img-cli/providers"
)

func TestNanoBananaProviders(t *testing.T) {
	t.Setenv("IMG_CLI_CONFIG_DIR", t.TempDir())
	for _, name := range []string{"fal", "runway", "replicate", "openrouter", "grsai", "laozhang"} {
		if code, _, stderr := run(t, "provider", "add", name); code != 0 {
			t.Fatal(stderr)
		}
	}
	for _, tc := range []struct{ args, path, body string }{
		{"image -m fal:google/nano-banana-3 sticker --background transparent", "/google/nano-banana-3", `{"background":"transparent","output_format":"png","prompt":"sticker"}`},
		{"image -m fal:google/nano-banana-3 edit --ref https://x/a.jpg --mask https://x/m.png", "/edit", `{"image_urls":["https://x/a.jpg"],"mask_url":"https://x/m.png","prompt":"edit"}`},
		{"image -m fal:google/nano-banana-3 logo --format svg", "/svg-layering", `{"prompt":"logo"}`},
		{"upscale -m fal:google/nano-banana-3 https://x/a.jpg https://x/b.png", "/upsample", `{"image_urls":["https://x/a.jpg","https://x/b.png"],"resolution":"2K"}`},
		{"image -m runway:nano_banana_3 logo --size 2k --aspect 9:16 --format svg", "/v1/text_to_image", `{"model":"nano_banana_3","outputFormat":"svg","promptText":"logo","ratio":"1530:2720"}`},
		{"image -m runway:nano_banana_3 edit --ref https://x/a.jpg --mask https://x/m.png", "/v1/text_to_image", `{"maskUri":"https://x/m.png","model":"nano_banana_3","promptText":"edit","referenceImages":[{"uri":"https://x/a.jpg"}]}`},
		{"upscale -m runway:nano_banana_3 https://x/a.jpg --size 4K", "/v1/image_upscale", `{"imageUri":"https://x/a.jpg","model":"nano_banana_3_upscale","resolution":"4k"}`},
		{"image -m replicate:google/nano-banana-3 logo --background transparent", "/predictions", `{"input":{"prompt":"logo","transparent_background":true}}`},
		{"image -m openrouter:google/gemini-nano-banana-3 logo --background transparent --size 8K", "/v1/images", `{"background":"transparent","model":"google/gemini-nano-banana-3","prompt":"logo","resolution":"8K"}`},
		{"image -m grsai:nano-banana-3 logo --background transparent", "/v1/api/generate", `{"model":"nano-banana-3","prompt":"logo\nReturn a PNG with a transparent background.","replyType":"async"}`},
	} {
		code, stdout, stderr := run(t, append(strings.Fields(tc.args), "--dry-run")...)
		var req struct {
			URL  string
			Body map[string]any
		}
		if code != 0 || json.Unmarshal([]byte(stdout), &req) != nil {
			t.Fatalf("%s: exit %d\n%s%s", tc.args, code, stdout, stderr)
		}
		if body, _ := json.Marshal(req.Body); !strings.HasSuffix(req.URL, tc.path) || string(body) != tc.body {
			t.Errorf("%s: got %s %s, want %s %s", tc.args, req.URL, body, tc.path, tc.body)
		}
	}
	for _, args := range []string{
		"image -m grsai:nano-banana-3 logo --size 8K",
		"image -m replicate:google/nano-banana-3 logo --format svg",
		"image -m openrouter:google/gemini-nano-banana-3 --ref https://x/a.png --layers 3",
		"image -m fal:google/nano-banana-3 logo --format svg --ref https://x/a.png --mask https://x/m.png",
		"image -m runway:nano_banana_3 logo --format svg --size 4K",
		"upscale -m runway:nano_banana_3 https://x/a.jpg https://x/b.jpg",
		"upscale -m laozhang:gemini-nano-banana-3 https://x/a.jpg https://x/b.jpg",
	} {
		if code, _, stderr := run(t, append(strings.Fields(args), "--dry-run")...); code != ExitUsage {
			t.Errorf("%s: exit %d\n%s", args, code, stderr)
		}
	}
}

func TestFalLayersResume(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("IMG_CLI_CONFIG_DIR", dir)
	t.Setenv("IMG_CLI_FAL_KEY", "k-test")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		base := "http://" + r.Host
		switch r.URL.Path {
		case "/google/nano-banana-3/layer-decomposition":
			b, _ := io.ReadAll(r.Body)
			if string(b) != `{"image_url":"https://x/a.jpg","num_layers":4}` {
				t.Errorf("body = %s", b)
			}
			io.WriteString(w, `{"status_url":"`+base+`/status"}`)
		case "/status":
			io.WriteString(w, `{"status":"COMPLETED","response_url":"`+base+`/result"}`)
		case "/result":
			io.WriteString(w, `{"layers":[{"url":"`+base+`/bg.png"},{"url":"`+base+`/fg.png"}]}`)
		case "/bg.png", "/fg.png":
			io.WriteString(w, r.URL.Path)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	src, err := providers.Files.ReadFile("fal.toml")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "fal.toml")
	if err := os.WriteFile(file, []byte(strings.Replace(string(src), "https://queue.fal.run", srv.URL, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := run(t, "--provider-file", file, "image", "-m", "fal:google/nano-banana-3", "--ref", "https://x/a.jpg", "--layers", "4", "--no-wait", "--json")
	var task struct{ ID string }
	if code != 0 || json.Unmarshal([]byte(stdout), &task) != nil || task.ID == "" {
		t.Fatalf("exit %d\n%s%s", code, stdout, stderr)
	}
	for _, args := range [][]string{{"wait", task.ID, "--poll-interval", "1ms"}, {"get", task.ID, "-o", dir}} {
		code, _, stderr = run(t, append([]string{"--provider-file", file, "task"}, args...)...)
		if code != ExitGenerationFailed || !strings.Contains(stderr, "expected 4 layers, received 2") {
			t.Fatalf("%v: exit %d\n%s", args, code, stderr)
		}
	}
	for suffix, want := range map[string]string{"-1.png": "/bg.png", "-2.png": "/fg.png"} {
		if b, _ := os.ReadFile(filepath.Join(dir, task.ID+suffix)); string(b) != want {
			t.Errorf("saved %s = %q", suffix, b)
		}
	}
}
