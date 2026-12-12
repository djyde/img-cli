package cli

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/mod/semver"

	"github.com/djyde/img-cli/internal/config"
	"github.com/djyde/img-cli/internal/httpx"
)

func (a *App) newUpgradeCmd() *cobra.Command {
	var check bool
	cmd := &cobra.Command{
		Use:   "upgrade",
		Short: "Upgrade img-cli to the latest stable GitHub release",
		Long: `Download the latest stable release for this platform, verify its SHA-256,
and replace the running executable. Installed providers and settings stay
unchanged. Run img-cli provider update separately to update providers.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			exe, err := os.Executable()
			if err != nil {
				return err
			}
			return a.upgrade(cmd.Context(), exe, check)
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, "check for a newer release without installing it")
	return cmd
}

type releaseAsset struct {
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	Digest string `json:"digest"`
}

type githubRelease struct {
	Tag    string         `json:"tag_name"`
	Assets []releaseAsset `json:"assets"`
}

func (a *App) upgrade(ctx context.Context, exe string, check bool) error {
	c := a.httpClient()
	resp, err := c.Do(ctx, httpx.Request{Method: http.MethodGet, Path: githubAPI + "/repos/djyde/img-cli/releases/latest"})
	if err != nil {
		return fmt.Errorf("check GitHub releases: %w", err)
	}
	var release githubRelease
	if err := json.Unmarshal(resp.Body, &release); err != nil {
		return fmt.Errorf("read GitHub release: %w", err)
	}
	latest := release.Tag
	if !semver.IsValid(latest) || semver.Prerelease(latest) != "" {
		return fmt.Errorf("invalid stable release tag %q", latest)
	}
	// GoReleaser strips the leading v. A git describe build such as
	// v1.0.0-3-gabcdef is newer than v1.0.0, not a prerelease to overwrite.
	current := "v" + strings.TrimPrefix(a.Version, "v")
	var status string
	switch {
	case !semver.IsValid(current) || semver.Prerelease(current) != "":
		if !check {
			return usagef("cannot upgrade development build %s; install the stable release %s instead", a.Version, latest)
		}
		status = "development"
	case semver.Compare(current, latest) >= 0:
		status = "current"
	case check:
		status = "available"
	default:
		a.printer.Infof("downloading img-cli %s for %s/%s", latest, runtime.GOOS, runtime.GOARCH)
		archive, err := release.download(ctx, c)
		if err != nil {
			return err
		}
		if err := replaceExecutable(ctx, exe, archive); err != nil {
			return fmt.Errorf("upgrade %s: %w", exe, err)
		}
		status = "upgraded"
	}
	if a.printer.IsJSON() {
		return a.printer.JSON(map[string]string{"current": a.Version, "latest": latest, "status": status})
	}
	switch status {
	case "current":
		fmt.Fprintf(a.Out, "img-cli %s is up to date\n", a.Version)
	case "development":
		fmt.Fprintf(a.Out, "img-cli %s is a development build; latest stable release: %s\n", a.Version, latest)
	case "available":
		fmt.Fprintf(a.Out, "img-cli %s → %s available; run img-cli upgrade to install it\n", a.Version, latest)
	case "upgraded":
		fmt.Fprintf(a.Out, "upgraded img-cli %s → %s\n", a.Version, latest)
	}
	return nil
}

func (r githubRelease) download(ctx context.Context, c *httpx.Client) ([]byte, error) {
	name := fmt.Sprintf("%s_%s_%s", config.App, runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		name += ".zip"
	} else {
		name += ".tar.gz"
	}
	for _, file := range r.Assets {
		if file.Name != name {
			continue
		}
		if file.URL == "" || !strings.HasPrefix(file.Digest, "sha256:") {
			return nil, fmt.Errorf("missing download URL or SHA-256 for %s", name)
		}
		archive, err := c.Do(ctx, httpx.Request{Method: http.MethodGet, Path: file.URL})
		if err != nil {
			return nil, fmt.Errorf("download %s: %w", name, err)
		}
		if fmt.Sprintf("sha256:%x", sha256.Sum256(archive.Body)) != file.Digest {
			return nil, fmt.Errorf("checksum mismatch for %s", name)
		}
		return archive.Body, nil
	}
	return nil, fmt.Errorf("release %s has no download for %s", r.Tag, name)
}

func replaceExecutable(ctx context.Context, exe string, archive []byte) error {
	target, err := filepath.EvalSymlinks(exe)
	if err != nil {
		return err
	}
	info, err := os.Stat(target)
	if err != nil {
		return err
	}
	// Stage on the same filesystem so a rename can publish the complete file.
	f, err := os.CreateTemp(filepath.Dir(target), ".img-cli-upgrade-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = extractBinary(f, archive, runtime.GOOS == "windows")
	if err == nil {
		err = f.Chmod(info.Mode().Perm())
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		return os.Rename(f.Name(), target)
	}
	// Windows lets us rename a running executable, but not overwrite it.
	backup := f.Name() + ".old"
	if err := os.Rename(target, backup); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), target); err != nil {
		if restoreErr := os.Rename(backup, target); restoreErr != nil {
			return fmt.Errorf("%w; could not restore %s: %v", err, backup, restoreErr)
		}
		return err
	}
	_ = os.Remove(backup)
	return nil
}

// Read only the named executable. Never unpack archive paths into the install directory.
func extractBinary(dst io.Writer, archive []byte, windows bool) error {
	r := bytes.NewReader(archive)
	if windows {
		z, err := zip.NewReader(r, r.Size())
		if err != nil {
			return err
		}
		for _, file := range z.File {
			if file.Name == config.App+".exe" && file.Mode().IsRegular() && file.UncompressedSize64 > 0 {
				src, err := file.Open()
				if err != nil {
					return err
				}
				defer src.Close()
				_, err = io.Copy(dst, src)
				return err
			}
		}
	} else {
		gz, err := gzip.NewReader(r)
		if err != nil {
			return err
		}
		defer gz.Close()
		tr := tar.NewReader(gz)
		for {
			h, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}
			if h.Name == config.App && h.Typeflag == tar.TypeReg && h.Size > 0 {
				_, err = io.Copy(dst, tr)
				return err
			}
		}
	}
	return fmt.Errorf("release archive has no %s executable", config.App)
}
