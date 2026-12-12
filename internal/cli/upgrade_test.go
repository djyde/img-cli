package cli

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
)

func TestUpgradeCheck(t *testing.T) {
	t.Setenv("IMG_CLI_CONFIG_DIR", t.TempDir())
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/djyde/img-cli/releases/latest" {
			t.Errorf("unexpected request: %s", r.URL)
		}
		io.WriteString(w, `{"tag_name":"v0.10.0"}`)
	}))
	defer gh.Close()
	original := githubAPI
	githubAPI = gh.URL
	defer func() { githubAPI = original }()
	for _, tc := range []struct{ version, status string }{
		{"0.9.9", "available"}, {"0.10.0", "current"}, {"v1.0.0", "current"},
		{"dev", "development"}, {"v0.10.0-2-gace1234", "development"},
	} {
		var stdout, stderr bytes.Buffer
		a := &App{Version: tc.version, Out: &stdout, Err: &stderr}
		args := []string{"upgrade", "--json"}
		if tc.status != "current" {
			args = append(args, "--check")
		}
		code := a.Run(t.Context(), args)
		var got struct{ Current, Latest, Status string }
		if code != 0 || json.Unmarshal(stdout.Bytes(), &got) != nil || got.Current != tc.version || got.Latest != "v0.10.0" || got.Status != tc.status {
			t.Errorf("%s: exit %d\n%s%s", tc.version, code, stdout.String(), stderr.String())
		}
	}
}

func TestUpgradeExecutable(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("IMG_CLI_CONFIG_DIR", dir)
	exe := filepath.Join(dir, "custom-name")
	if err := os.WriteFile(exe, []byte("original"), 0o750); err != nil {
		t.Fatal(err)
	}
	name := "img-cli_" + runtime.GOOS + "_" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".zip"
	} else {
		name += ".tar.gz"
	}
	archive := testReleaseArchive(t, runtime.GOOS == "windows")
	for _, tc := range []struct {
		body, digestOf []byte
		want, failure  string
	}{
		{[]byte("corrupt"), archive, "original", "checksum mismatch"},
		{[]byte("bad archive"), []byte("bad archive"), "original", "upgrade "},
		{archive, archive, "new binary", ""},
	} {
		gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/repos/djyde/img-cli/releases/latest":
				fmt.Fprintf(w, `{"tag_name":"v0.10.0","assets":[{"name":"install.sh"},{"name":%q,"browser_download_url":"http://%s/download","digest":"sha256:%x"}]}`, name, r.Host, sha256.Sum256(tc.digestOf))
			case "/download":
				w.Write(tc.body)
			default:
				http.NotFound(w, r)
			}
		}))
		original := githubAPI
		githubAPI = gh.URL
		a := &App{Version: "0.9.9", Out: io.Discard, Err: io.Discard}
		if err := a.setup(); err != nil {
			t.Fatal(err)
		}
		err := a.upgrade(t.Context(), exe, false)
		githubAPI = original
		gh.Close()
		if (err == nil) != (tc.failure == "") || err != nil && !strings.Contains(err.Error(), tc.failure) {
			t.Fatalf("want failure %q, got %v", tc.failure, err)
		}
		if data, err := os.ReadFile(exe); err != nil || string(data) != tc.want {
			t.Fatalf("executable = %q, %v", data, err)
		}
		if files, err := os.ReadDir(dir); err != nil || len(files) != 1 {
			t.Fatalf("unexpected files: %v, %v", files, err)
		}
	}
	if info, err := os.Stat(exe); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o750 {
		t.Fatalf("permissions changed: %v, %v", info, err)
	}
}

func testReleaseArchive(t *testing.T, windows bool) []byte {
	t.Helper()
	var buf bytes.Buffer
	files := fstest.MapFS{"README.md": {Data: []byte("not the executable")}}
	if windows {
		files["img-cli.exe"] = &fstest.MapFile{Data: []byte("new binary")}
		z := zip.NewWriter(&buf)
		if err := z.AddFS(files); err != nil {
			t.Fatal(err)
		}
		if err := z.Close(); err != nil {
			t.Fatal(err)
		}
	} else {
		files["img-cli"] = &fstest.MapFile{Data: []byte("new binary")}
		gz := gzip.NewWriter(&buf)
		tr := tar.NewWriter(gz)
		if err := tr.AddFS(files); err != nil {
			t.Fatal(err)
		}
		if err := tr.Close(); err != nil {
			t.Fatal(err)
		}
		if err := gz.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return buf.Bytes()
}

func TestWindowsReleaseArchive(t *testing.T) {
	var dst bytes.Buffer
	if err := extractBinary(&dst, testReleaseArchive(t, true), true); err != nil || dst.String() != "new binary" {
		t.Fatalf("Windows executable = %q, %v", dst.String(), err)
	}
}
