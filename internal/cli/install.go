package cli

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/djyde/img-cli/internal/config"
	"github.com/djyde/img-cli/internal/provider"
	"github.com/djyde/img-cli/providers"
)

// GitHub endpoints; tests point them at a local server.
var (
	githubAPI = "https://api.github.com"
	githubRaw = "https://raw.githubusercontent.com"
)

// The file a repository shares when add is given only owner/repo.
const repoFile = "img-cli.toml"

var (
	githubRE = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9-]*)/([A-Za-z0-9._-]+)(/[^@\s]+)?(?:@(\S+))?$`)
	shaRE    = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

// An installed file starts with these comments, so update can fetch it again.
const (
	sourceTag = "# img-cli-source: "
	commitTag = "# img-cli-commit: "
)

// sourceSpec turns what was passed to provider add into a source recorded in
// the installed file: official:<name>, file:<abs path>, an http(s) URL, or
// github:owner/repo[/path.toml][@ref].
func sourceSpec(arg string) (string, error) {
	switch {
	case strings.HasPrefix(arg, "https://") || strings.HasPrefix(arg, "http://"):
		return arg, nil
	case isLocalPath(arg):
		abs, err := filepath.Abs(arg)
		return "file:" + abs, err
	case githubRE.MatchString(arg):
		return "github:" + arg, nil
	case !strings.ContainsAny(arg, `/\`):
		if _, err := providers.Files.ReadFile(arg + ".toml"); err != nil {
			return "", usagef("no official provider %q (official: %s); pass owner/repo, a .toml file, or a URL instead", arg, strings.Join(officialNames(), ", "))
		}
		return "official:" + arg, nil
	}
	return "", usagef("%q is not a provider name, owner/repo, .toml file, or URL", arg)
}

// isLocalPath reports an argument that names a file on disk. owner/repo looks
// like a relative path, so a path counts only when it is explicit or exists.
func isLocalPath(arg string) bool {
	if strings.HasPrefix(arg, ".") || filepath.IsAbs(arg) || strings.HasPrefix(arg, "~") {
		return true
	}
	_, err := os.Stat(arg)
	return err == nil
}

func remoteSpec(spec string) bool {
	return strings.HasPrefix(spec, "github:") || strings.HasPrefix(spec, "http")
}

// fetch reads the provider file a source names, with the GitHub commit it
// resolved to, if any.
func (a *App) fetch(ctx context.Context, spec string) (data []byte, commit string, err error) {
	kind, rest, _ := strings.Cut(spec, ":")
	switch kind {
	case "official":
		data, err = providers.Files.ReadFile(rest + ".toml")
		return data, "", err
	case "file":
		data, err = os.ReadFile(rest)
		return data, "", err
	case "github":
		m := githubRE.FindStringSubmatch(rest)
		if m == nil {
			return nil, "", usagef("invalid GitHub source %q", rest)
		}
		owner, repo, file, ref := m[1], m[2], strings.TrimPrefix(m[3], "/"), m[4]
		if file == "" {
			file = repoFile
		} else if !strings.HasSuffix(file, ".toml") {
			file += "/" + repoFile
		}
		if ref == "" {
			ref = "HEAD"
		}
		// Pin the download to a commit. When the API is unreachable or rate
		// limited, fall back to the ref and record no commit.
		at := ref
		if b, err := a.get(ctx, fmt.Sprintf("%s/repos/%s/%s/commits/%s", githubAPI, owner, repo, ref), "application/vnd.github.sha"); err == nil {
			if sha := strings.TrimSpace(string(b)); shaRE.MatchString(sha) {
				at, commit = sha, sha
			}
		}
		data, err = a.get(ctx, fmt.Sprintf("%s/%s/%s/%s/%s", githubRaw, owner, repo, at, file), "")
		if err != nil {
			return nil, "", fmt.Errorf("download %s from github.com/%s/%s at %s: %w", file, owner, repo, ref, err)
		}
		return data, commit, nil
	default:
		data, err = a.get(ctx, spec, "")
		if err != nil {
			return nil, "", fmt.Errorf("download %s: %w", spec, err)
		}
		return data, "", nil
	}
}

func (a *App) get(ctx context.Context, url, accept string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, usageErr(err)
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	hc := a.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}

// readSource returns the source and commit recorded in an installed file.
func readSource(data []byte) (spec, commit string) {
	for _, line := range strings.Split(string(data), "\n") {
		switch {
		case strings.HasPrefix(line, sourceTag):
			spec = strings.TrimSpace(strings.TrimPrefix(line, sourceTag))
		case strings.HasPrefix(line, commitTag):
			commit = strings.TrimSpace(strings.TrimPrefix(line, commitTag))
		case !strings.HasPrefix(line, "#"):
			return spec, commit
		}
	}
	return spec, commit
}

// stripSource removes the recorded source lines from a file.
func stripSource(data []byte) []byte {
	var out []string
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, sourceTag) && !strings.HasPrefix(line, commitTag) {
			out = append(out, line)
		}
	}
	return []byte(strings.Join(out, "\n"))
}

// install fetches spec and writes it to the providers directory. A remote
// file is shown and confirmed first; on update only
// when the hosts that receive the key change. It reports whether the
// installed file changed.
func (a *App) install(ctx context.Context, spec string, yes, update bool) (*provider.Provider, bool, error) {
	data, commit, err := a.fetch(ctx, spec)
	if err != nil {
		return nil, false, err
	}
	data = stripSource(data)
	p, err := provider.Parse(data, spec)
	if err != nil {
		return nil, false, usageErr(err)
	}
	dir, err := config.ProvidersDir()
	if err != nil {
		return nil, false, err
	}
	path := filepath.Join(dir, p.Name+".toml")
	old, _ := os.ReadFile(path)
	var oldHosts []string
	if len(old) > 0 {
		if op, err := provider.Parse(stripSource(old), path); err == nil {
			oldHosts = op.KeyHosts()
		}
	}
	header := sourceTag + spec + "\n"
	if commit != "" {
		header += commitTag + commit + "\n"
	}
	// Same content: still record the new commit, but report no change.
	same := update && bytes.Equal(stripSource(old), data)
	if !same && remoteSpec(spec) && (!update || !slices.Equal(oldHosts, p.KeyHosts())) {
		if err := a.confirmInstall(ctx, p, spec, commit, oldHosts, yes); err != nil {
			return nil, false, err
		}
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, false, err
	}
	if err := os.WriteFile(path, append([]byte(header), data...), 0o600); err != nil {
		return nil, false, err
	}
	if same {
		return p, false, nil
	}
	if cache, err := config.CacheDir(p.Name); err == nil {
		_ = os.RemoveAll(cache)
	}
	return p, true, nil
}

// confirmInstall shows what a third-party file is and where it sends the
// API key, and asks before installing it.
func (a *App) confirmInstall(ctx context.Context, p *provider.Provider, spec, commit string, oldHosts []string, yes bool) error {
	w := a.Err
	from := spec
	if commit != "" {
		from += " (commit " + shortSHA(commit) + ")"
	}
	fmt.Fprintf(w, "Provider %s from %s\n", p.Name, from)
	for _, kv := range [][2]string{{"title", p.Title}, {"description", p.Description}, {"author", p.Author}, {"homepage", p.Homepage}} {
		if kv[1] != "" {
			fmt.Fprintf(w, "  %-12s%s\n", kv[0], kv[1])
		}
	}
	fmt.Fprintf(w, "Your %s API key will be sent only to:\n", p.Name)
	for _, h := range p.KeyHosts() {
		fmt.Fprintf(w, "  %s\n", h)
	}
	if p.BaseURL == "" && p.Extends != "" {
		fmt.Fprintf(w, "  the base URL of %s, which it extends\n", p.Extends)
	}
	if oldHosts != nil && !slices.Equal(oldHosts, p.KeyHosts()) {
		fmt.Fprintf(w, "This replaces the installed %s, which sends its key to: %s\n", p.Name, strings.Join(oldHosts, ", "))
	}
	if yes {
		return nil
	}
	if !a.stdinIsTerminal() {
		return usagef("pass --yes to install %s without being asked", p.Name)
	}
	fmt.Fprint(w, "Install it? [y/N] ")
	line, _ := readPrompt(ctx, func() (string, error) {
		return bufio.NewReader(a.In).ReadString('\n')
	})
	if ctx.Err() != nil {
		fmt.Fprintln(w)
		return ctx.Err()
	}
	if ans := strings.ToLower(strings.TrimSpace(line)); ans != "y" && ans != "yes" {
		return usagef("not installed")
	}
	return nil
}

func shortSHA(s string) string { return s[:min(len(s), 7)] }
