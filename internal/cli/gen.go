package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/djyde/vibetoken-cli/internal/api"
)

var kindTitles = map[string]string{"image": "image", "video": "video", "3d": "3D model", "audio": "audio"}

func withArticle(s string) string {
	if strings.ContainsRune("aeiou", rune(s[0])) {
		return "an " + s
	}
	return "a " + s
}

// waitOpts controls how a command waits for and saves a generation.
type waitOpts struct {
	noWait   bool
	timeout  time.Duration
	interval time.Duration
	dir      string
}

func (w *waitOpts) register(f *pflag.FlagSet, withNoWait bool) {
	if withNoWait {
		f.BoolVar(&w.noWait, "no-wait", false, "return right after submitting, without waiting for the result")
	}
	f.DurationVar(&w.timeout, "timeout", 20*time.Minute, "how long to wait for the result")
	f.DurationVar(&w.interval, "poll-interval", 0, "time between status checks (default 3s for images and audio, 5s for video and 3D)")
	f.StringVarP(&w.dir, "dir", "d", "", "download result files into this directory")
}

func (a *App) newGenCmd(k api.Kind) *cobra.Command {
	title := kindTitles[k.Name]
	cmd := &cobra.Command{
		Use:   k.Name,
		Short: fmt.Sprintf("Generate %ss (%s)", title, k.Path),
		Long: fmt.Sprintf(`Generate %ss. Generation is asynchronous: "create" submits a task and,
by default, waits for it and prints the result URLs. Result files are kept
for 7 days; pass --dir to download them.

Each create sends an Idempotency-Key, so retries never double-bill. If the
connection drops, find the task with "find <client-request-id>".`, title),
	}
	cmd.AddCommand(a.newGenCreateCmd(k), a.newGenGetCmd(k), a.newGenWaitCmd(k), a.newGenFindCmd(k))
	return cmd
}

type genCreateOpts struct {
	model, prompt, negative, aspect, resolution, callback, requestID string
	images                                                           []string
	duration                                                         float64
	n                                                                int
	body                                                             bodyFlags
	wait                                                             waitOpts
}

func (a *App) newGenCreateCmd(k api.Kind) *cobra.Command {
	var o genCreateOpts
	examples := map[string]string{
		"image": `  vibetoken image create -m bytedance/seedream-4.0 "a red apple on a white table" -P size=2K --dir ./out
  vibetoken image create -m bytedance/seedream-4.0-edit -p "make it watercolor" --image ./photo.jpg
  vibetoken image create -m bytedance/seedream-4.0 -p "a fox" --no-wait --json`,
		"video": `  vibetoken video create -m bytedance/seedance-2-t2v -p "a cat playing piano" --duration 5 -P ratio=16:9
  vibetoken video create -m kuaishou/kling-v4-i2v -p "camera slowly zooms out" --image first.png --dir ./out`,
		"3d": `  vibetoken 3d create -m tripo/h3.1-text-to-3d -p "a ceramic teapot, matte blue glaze" --dir ./models
  vibetoken 3d create -m tripo/p1-image-to-3d --image ./bottle.png -P face_limit=5000`,
	}
	cmd := &cobra.Command{
		Use:   "create [prompt...]",
		Short: fmt.Sprintf("Submit %s generation and wait for the result", withArticle(kindTitles[k.Name])),
		Long: fmt.Sprintf(`Submit %s generation and wait for the result.

Options differ by model. Common ones have flags; pass any other field with
-P key=value or --body. See a model's fields with:

  vibetoken models schema <model>

--image accepts URLs or local files (sent inline as data: URIs).`, withArticle(kindTitles[k.Name])),
		Example: examples[k.Name],
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.runGenCreate(cmd, k, args, &o)
		},
	}
	f := cmd.Flags()
	f.StringVarP(&o.model, "model", "m", "", "model id (required)")
	f.StringVarP(&o.prompt, "prompt", "p", "", "text prompt (or pass it as arguments)")
	f.StringArrayVarP(&o.images, "image", "i", nil, "input image for image_urls: URL or local file (repeatable)")
	f.StringVar(&o.negative, "negative-prompt", "", "what to leave out")
	switch k {
	case api.KindImage:
		f.IntVarP(&o.n, "n", "n", 0, "number of images")
		f.StringVar(&o.aspect, "aspect-ratio", "", "aspect ratio, such as 1:1 or 16:9")
		f.StringVar(&o.resolution, "resolution", "", "resolution, such as 1K, 2K or 4K")
	case api.KindVideo:
		f.Float64Var(&o.duration, "duration", 0, "duration in seconds")
		f.StringVar(&o.aspect, "aspect-ratio", "", "aspect ratio, such as 16:9 (Seedance uses -P ratio=...)")
		f.StringVar(&o.resolution, "resolution", "", "resolution, such as 720p or 1080p")
	}
	f.StringVar(&o.callback, "callback-url", "", "HTTPS URL that receives the result when the task finishes")
	f.StringVar(&o.requestID, "client-request-id", "", "idempotency key (default: a new UUID); reuse it to retry safely")
	o.body.register(f)
	o.wait.register(f, true)
	_ = cmd.MarkFlagRequired("model")
	return cmd
}

func (a *App) runGenCreate(cmd *cobra.Command, k api.Kind, args []string, o *genCreateOpts) error {
	body, err := o.body.build(a.In)
	if err != nil {
		return err
	}
	body["model"] = o.model
	prompt := firstNonEmpty(o.prompt, strings.Join(args, " "))
	if prompt == "-" {
		if prompt, err = a.readStdin(); err != nil {
			return err
		}
	}
	if prompt != "" {
		body["prompt"] = prompt
	}
	if len(o.images) > 0 {
		refs, err := mediaRefs(o.images)
		if err != nil {
			return err
		}
		body["image_urls"] = refs
	}
	set := func(flag, key string, v any) {
		if cmd.Flags().Changed(flag) {
			body[key] = v
		}
	}
	set("negative-prompt", "negative_prompt", o.negative)
	set("n", "n", o.n)
	set("aspect-ratio", "aspect_ratio", o.aspect)
	set("resolution", "resolution", o.resolution)
	set("duration", "duration", o.duration)
	set("callback-url", "callback_url", o.callback)

	key := firstNonEmpty(o.requestID, stringField(body, "client_request_id"), uuid.NewString())
	delete(body, "client_request_id") // the header carries it

	g, err := a.client.CreateGeneration(cmd.Context(), k, body, key)
	if err != nil {
		return err
	}
	a.printer.Infof("submitted %s generation %s (client_request_id %s)", k.Name, g.ID, key)
	if o.wait.noWait {
		return a.printGeneration(g, nil)
	}
	return a.finishGeneration(cmd.Context(), k, g, &o.wait)
}

func (a *App) newGenGetCmd(k api.Kind) *cobra.Command {
	var dir string
	cmd := &cobra.Command{
		Use:     "get <id>",
		Short:   fmt.Sprintf("Show %s generation's status and result", withArticle(kindTitles[k.Name])),
		Example: fmt.Sprintf("  vibetoken %s get f47ac10b-58cc-4372-a567-0e02b2c3d479 --json", k.Name),
		Args:    exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			g, err := a.client.GetGeneration(cmd.Context(), k, args[0])
			if err != nil {
				return err
			}
			return a.saveAndPrint(cmd.Context(), g, dir)
		},
	}
	cmd.Flags().StringVarP(&dir, "dir", "d", "", "download result files into this directory when the generation succeeded")
	return cmd
}

func (a *App) newGenWaitCmd(k api.Kind) *cobra.Command {
	var w waitOpts
	cmd := &cobra.Command{
		Use:     "wait <id>",
		Short:   fmt.Sprintf("Wait for %s generation to finish", withArticle(kindTitles[k.Name])),
		Example: fmt.Sprintf("  vibetoken %s wait f47ac10b-58cc-4372-a567-0e02b2c3d479 --dir ./out", k.Name),
		Args:    exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			g, err := a.client.GetGeneration(cmd.Context(), k, args[0])
			if err != nil {
				return err
			}
			return a.finishGeneration(cmd.Context(), k, g, &w)
		},
	}
	w.register(cmd.Flags(), false)
	return cmd
}

func (a *App) newGenFindCmd(k api.Kind) *cobra.Command {
	return &cobra.Command{
		Use:   "find <client-request-id>",
		Short: "Find the generation created with an idempotency key",
		Long: `Find the generation created with an idempotency key (client_request_id),
for example after a dropped connection. Exit code 4 (not found) means the
request never reached VibeToken: retry create with the same --client-request-id.`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			g, err := a.client.FindGeneration(cmd.Context(), k, args[0])
			if err != nil {
				return err
			}
			return a.printGeneration(g, nil)
		},
	}
}

// finishGeneration waits for g, downloads its files, and prints it.
func (a *App) finishGeneration(ctx context.Context, k api.Kind, g *api.Generation, w *waitOpts) error {
	if !g.Done() {
		if !a.flagQuiet {
			a.printer.Infof("waiting for %s (Ctrl-C stops waiting; the task keeps running; resume with `vibetoken %s wait %s`)", g.ID, k.Name, g.ID)
		}
		waitCtx, cancel := context.WithTimeout(ctx, w.timeout)
		defer cancel()
		start := time.Now()
		tty := a.stderrIsTerminal()
		last := g.Status
		var err error
		g, err = a.client.WaitGeneration(waitCtx, k, g, w.interval, func(next *api.Generation) {
			if a.flagQuiet {
				return
			}
			if tty {
				fmt.Fprintf(a.Err, "\r  %s %s", next.Status, time.Since(start).Round(time.Second))
			} else if next.Status != last {
				a.printer.Infof("  %s after %s", next.Status, time.Since(start).Round(time.Second))
			}
			last = next.Status
		})
		if tty && !a.flagQuiet {
			fmt.Fprintln(a.Err)
		}
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
				return &waitTimeoutError{kind: k, id: g.ID}
			}
			if errors.Is(err, context.Canceled) {
				return &waitTimeoutError{kind: k, id: g.ID, interrupted: true}
			}
			return err
		}
	}
	return a.saveAndPrint(ctx, g, w.dir)
}

func (a *App) saveAndPrint(ctx context.Context, g *api.Generation, dir string) error {
	var files []string
	if dir != "" && g.Status == api.StatusSuccess {
		var err error
		if files, err = a.download(ctx, g, dir); err != nil {
			return err
		}
	}
	if err := a.printGeneration(g, files); err != nil {
		return err
	}
	if g.Failed() {
		return &generationFailedError{gen: g}
	}
	return nil
}

// printGeneration prints g. In JSON mode it prints the API's object, adding
// "downloaded" with local paths when files were saved.
func (a *App) printGeneration(g *api.Generation, files []string) error {
	if a.printer.IsJSON() {
		if len(files) == 0 {
			return a.printer.JSON(g.Raw)
		}
		var m map[string]any
		if err := json.Unmarshal(g.Raw, &m); err != nil {
			return err
		}
		m["downloaded"] = files
		return a.printer.JSON(m)
	}
	cost := ""
	if g.Usage != nil && g.Usage.Cost != nil {
		cost = formatNumber(*g.Usage.Cost)
	} else if g.Status == api.StatusSuccess {
		cost = "pending settlement"
	}
	a.printer.KV([][2]string{
		{"id", g.ID},
		{"status", g.Status},
		{"model", g.Model},
		{"cost", cost},
		{"error", g.ErrorMessage},
	})
	for i, f := range g.Data {
		line := f.URL
		if f.Kind != "" {
			line += "  (" + f.Kind + ")"
		}
		if i < len(files) {
			line += "  -> " + files[i]
		}
		fmt.Fprintln(a.Out, line)
	}
	return nil
}

// download saves every result file of g into dir as <id>-<name>.
func (a *App) download(ctx context.Context, g *api.Generation, dir string) ([]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	var paths []string
	for i, f := range g.Data {
		name := f.Name
		if name == "" {
			if u, err := url.Parse(f.URL); err == nil {
				name = path.Base(u.Path)
			}
		}
		if name == "" || name == "/" || name == "." {
			name = strconv.Itoa(i)
		}
		p := filepath.Join(dir, g.ID+"-"+filepath.Base(name))
		if err := downloadFile(ctx, f.URL, p); err != nil {
			return paths, fmt.Errorf("download %s: %w", f.URL, err)
		}
		a.printer.Infof("saved %s", p)
		paths = append(paths, p)
	}
	return paths, nil
}

func downloadFile(ctx context.Context, src, dst string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}
