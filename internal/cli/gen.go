package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/djyde/img-cli/internal/config"
	"github.com/djyde/img-cli/internal/engine"
	"github.com/djyde/img-cli/internal/gen"
	"github.com/djyde/img-cli/internal/httpx"
)

// waitOpts controls how a command waits for and saves a task.
type waitOpts struct {
	noWait   bool
	timeout  time.Duration
	interval time.Duration
	out      string
}

func (w *waitOpts) register(f *pflag.FlagSet, withNoWait bool) {
	if withNoWait {
		f.BoolVar(&w.noWait, "no-wait", false, "return right after submitting, without waiting for the result")
	}
	f.DurationVar(&w.timeout, "timeout", 20*time.Minute, "how long to wait for the result")
	f.DurationVar(&w.interval, "poll-interval", 0, "time between status checks (default: the provider's, or 3s for images and 5s for video)")
	f.StringVarP(&w.out, "out", "o", "", "save results into this directory, or to this file when there is one result (default: print URLs; inline results go to the current directory)")
}

type genOpts struct {
	model, prompt, negative, aspect, size, resolution, voice, format, lyrics string
	background, firstFrame, lastFrame, upscale                               string
	refs, refVideos, refAudios, masks                                        []string
	duration, n, seed, layers                                                int
	speed                                                                    float64
	audio, instrumental                                                      bool
	wait                                                                     waitOpts
}

func (a *App) newGenCmds() []*cobra.Command {
	return []*cobra.Command{a.newGenCmd(gen.KindImage), a.newUpscaleCmd(), a.newGenCmd(gen.KindVideo), a.newGenCmd(gen.KindSpeech), a.newGenCmd(gen.KindMusic)}
}

func (a *App) newUpscaleCmd() *cobra.Command {
	var o genOpts
	cmd := &cobra.Command{
		Use:     "upscale [image...]",
		Short:   "Enlarge images without a prompt, preserving their aspect ratios",
		Example: `  ` + config.App + ` upscale -m google:gemini-nano-banana-3 photo.jpg --size 4K -o out/`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 && len(o.refs) > 0 {
				return usagef("pass images as arguments or with --ref, not both")
			}
			o.refs = append(o.refs, args...)
			if len(o.refs) == 0 {
				return usagef("upscale requires at least one image file or URL")
			}
			if o.upscale == "" {
				return usagef("--size cannot be empty")
			}
			return a.runGen(cmd, gen.KindImage, nil, &o)
		},
	}
	f := cmd.Flags()
	f.StringVarP(&o.model, "model", "m", "", "provider:model (required)")
	f.StringArrayVar(&o.refs, "ref", nil, "input image: URL or file (repeatable)")
	f.StringVar(&o.upscale, "size", "2K", "target size: 2K, 4K, or 8K")
	o.wait.register(f, true)
	_ = cmd.MarkFlagRequired("model")
	return cmd
}

func (a *App) newGenCmd(kind string) *cobra.Command {
	var o genOpts
	short := map[string]string{
		gen.KindImage:  "Generate images",
		gen.KindVideo:  "Generate a video",
		gen.KindSpeech: "Turn text into speech",
		gen.KindMusic:  "Compose music",
	}[kind]
	examples := map[string]string{
		gen.KindImage: `  ` + config.App + ` image -m vibetoken:bytedance/seedream-5.0-flash "a red apple" --aspect 16:9 -o out/
  ` + config.App + ` image -m grsai:nano-banana-2.1 "make it watercolor" --ref photo.jpg --size 2K
  ` + config.App + ` image -m google:gemini-nano-banana-3 "replace the mug" --ref desk.jpg --mask mug.png`,
		gen.KindVideo: `  ` + config.App + ` video -m vibetoken:bytedance/seedance-2-t2v "a cat playing piano" --duration 5 --aspect 16:9
  ` + config.App + ` video -m laozhang:MiniMax-H3 "camera zooms out" --first-frame https://example.com/a.png --resolution 768p --duration 6`,
		gen.KindSpeech: `  ` + config.App + ` speech -m vibetoken:minimax/speech-2.8-hd "你好" --voice English_Graceful_Lady -o hello.mp3`,
		gen.KindMusic: `  ` + config.App + ` music -m elevenlabs:music_v2_5 "lofi piano, rainy night" --duration 30 --instrumental -o lofi.mp3
  ` + config.App + ` music -m elevenlabs:music_v2_5 "upbeat synth pop" --lyrics @lyrics.txt -o song.mp3`,
	}[kind]
	cmd := &cobra.Command{
		Use:   kind + " [prompt...]",
		Short: short,
		Long: short + `. The flags are the same for every provider; a model rejects the
ones it does not support before anything is sent. See what a model takes:

  ` + config.App + ` models show <provider>:<model>

Pass the prompt as arguments, with --prompt, or as - to read stdin. Input
files can be URLs or local files.`,
		Example: examples,
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.runGen(cmd, kind, args, &o)
		},
	}
	f := cmd.Flags()
	f.StringVarP(&o.model, "model", "m", "", "provider:model (required)")
	f.StringVarP(&o.prompt, "prompt", "p", "", "prompt, or - for stdin")
	switch kind {
	case gen.KindImage:
		f.StringVar(&o.aspect, "aspect", "", "aspect ratio W:H, such as 16:9, or auto")
		f.StringVar(&o.size, "size", "", "image size: 1K, 2K, 4K, 8K, or WIDTHxHEIGHT")
		f.StringVar(&o.background, "background", "", "image background: auto, transparent, or opaque")
		f.StringVar(&o.format, "format", "", "image output format, such as svg")
		f.IntVar(&o.layers, "layers", 0, "split one --ref into 3 to 6 layers, background first (optional prompt)")
		f.IntVarP(&o.n, "n", "n", 0, "number of images")
		f.IntVar(&o.seed, "seed", 0, "random seed")
		f.StringVar(&o.negative, "negative", "", "what to leave out")
		f.StringArrayVar(&o.refs, "ref", nil, "reference image: URL or file (repeatable)")
		f.StringArrayVar(&o.masks, "mask", nil, "one `PNG` mask matching the first --ref: edit white, keep black")
	case gen.KindVideo:
		f.StringVar(&o.aspect, "aspect", "", "aspect ratio W:H, such as 16:9")
		f.StringVar(&o.resolution, "resolution", "", "resolution: 480p, 720p, 1080p, 2k, 4k")
		f.IntVar(&o.duration, "duration", 0, "length in whole seconds")
		f.IntVar(&o.seed, "seed", 0, "random seed")
		f.StringVar(&o.negative, "negative", "", "what to leave out")
		f.BoolVar(&o.audio, "audio", false, "generate a soundtrack (--audio=false to turn it off)")
		f.StringVar(&o.firstFrame, "first-frame", "", "first frame image: URL or file")
		f.StringVar(&o.lastFrame, "last-frame", "", "last frame image: URL or file")
		f.StringArrayVar(&o.refs, "ref", nil, "reference image: URL or file (repeatable)")
		f.StringArrayVar(&o.refVideos, "ref-video", nil, "reference video: URL or file (repeatable)")
		f.StringArrayVar(&o.refAudios, "ref-audio", nil, "reference audio: URL or file (repeatable)")
	case gen.KindSpeech:
		f.StringVar(&o.voice, "voice", "", "voice id")
		f.Float64Var(&o.speed, "speed", 0, "speaking speed, such as 1.2")
		f.StringVar(&o.format, "format", "", "audio format, such as mp3 or wav")
	case gen.KindMusic:
		f.IntVar(&o.duration, "duration", 0, "length in whole seconds")
		f.StringVar(&o.lyrics, "lyrics", "", "lyrics to sing, or @file to read them from a file")
		f.BoolVar(&o.instrumental, "instrumental", false, "no vocals")
		f.IntVar(&o.seed, "seed", 0, "random seed")
		f.StringVar(&o.format, "format", "", "audio format, such as mp3 or wav")
	}
	o.wait.register(f, kind != gen.KindSpeech)
	_ = cmd.MarkFlagRequired("model")
	return cmd
}

func (a *App) runGen(cmd *cobra.Command, kind string, args []string, o *genOpts) error {
	prov, modelID, err := a.splitModel(o.model)
	if err != nil {
		return err
	}
	in, err := a.buildInput(cmd, kind, args, o)
	if err != nil {
		return err
	}
	e, err := a.engine(prov, false)
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	m, err := e.Model(ctx, modelID)
	if err != nil {
		return err
	}
	if err := e.Validate(m, in); err != nil {
		return err
	}
	if err := a.requireKey(e); err != nil {
		return err
	}
	t, err := e.Submit(ctx, m, in)
	if err != nil {
		return err
	}
	t.ID, t.Created, t.Host = config.NewTaskID(), time.Now().UTC(), a.cfg.Hosts[prov]
	t.Layers = in.Layers
	if !t.Done() {
		a.printer.Infof("submitted %s task %s (remote id %s)", kind, t.ID, t.RemoteID)
	}
	return a.finish(ctx, e, t, &o.wait)
}

func (a *App) buildInput(cmd *cobra.Command, kind string, args []string, o *genOpts) (*gen.Input, error) {
	in := &gen.Input{
		Kind: kind, Negative: o.negative, Aspect: o.aspect, Size: o.size, Background: o.background,
		Resolution: o.resolution, Voice: o.voice, Format: o.format, Upscale: o.upscale,
	}
	prompt := o.prompt
	if prompt == "" {
		prompt = strings.Join(args, " ")
	} else if len(args) > 0 {
		return nil, usagef("pass the prompt as arguments or with --prompt, not both")
	}
	if prompt == "-" {
		b, err := io.ReadAll(a.In)
		if err != nil {
			return nil, fmt.Errorf("read stdin: %w", err)
		}
		prompt = strings.TrimRight(string(b), "\n")
	}
	if cmd.Flags().Changed("layers") {
		if o.layers <= 0 || len(o.refs) != 1 {
			return nil, usagef("--layers requires a positive count and exactly one --ref")
		}
		if len(o.masks) > 0 || o.format != "" || cmd.Flags().Changed("n") || (o.background != "" && !strings.EqualFold(o.background, "auto")) {
			return nil, usagef("--layers cannot be combined with --mask, --format, --n or a forced background")
		}
		in.Layers = o.layers
	} else if in.Upscale == "" && strings.TrimSpace(prompt) == "" {
		return nil, usagef("a prompt is required")
	}
	in.Prompt = prompt
	f := cmd.Flags()
	intFlag := func(name string, v int) *int {
		if f.Changed(name) {
			return &v
		}
		return nil
	}
	in.Duration, in.N, in.Seed = intFlag("duration", o.duration), intFlag("n", o.n), intFlag("seed", o.seed)
	if f.Changed("audio") {
		in.Audio = &o.audio
	}
	if f.Changed("speed") {
		in.Speed = &o.speed
	}
	if f.Changed("instrumental") {
		in.Instrumental = &o.instrumental
	}
	in.Lyrics = o.lyrics
	if name, ok := strings.CutPrefix(o.lyrics, "@"); ok {
		b, err := os.ReadFile(name)
		if err != nil {
			return nil, usagef("--lyrics: %v", err)
		}
		in.Lyrics = strings.TrimSpace(string(b))
	}
	if in.Resolution != "" {
		in.Resolution = strings.ToLower(in.Resolution)
	}
	if in.Aspect != "" && in.Aspect != "auto" && in.Aspect != "adaptive" {
		w, h, ok := strings.Cut(in.Aspect, ":")
		if !ok || w == "" || h == "" {
			return nil, usagef("--aspect must be W:H, such as 16:9")
		}
	}
	for _, d := range []struct {
		name string
		v    *int
	}{{"duration", in.Duration}, {"n", in.N}} {
		if d.v != nil && *d.v <= 0 {
			return nil, usagef("--%s must be positive", d.name)
		}
	}
	media := func(ref string) (*gen.Media, error) {
		if ref == "" {
			return nil, nil
		}
		m, err := gen.NewMedia(ref)
		if err != nil {
			return nil, usageErr(err)
		}
		return m, nil
	}
	var err error
	if in.FirstFrame, err = media(o.firstFrame); err != nil {
		return nil, err
	}
	if in.LastFrame, err = media(o.lastFrame); err != nil {
		return nil, err
	}
	if len(o.masks) > 0 {
		if len(o.masks) != 1 || o.masks[0] == "" {
			return nil, usagef("pass exactly one image with --mask")
		}
		if len(o.refs) == 0 {
			return nil, usagef("--mask requires a base image with --ref")
		}
		if in.Mask, err = media(o.masks[0]); err != nil {
			return nil, err
		}
	}
	for _, r := range o.refs {
		m, err := gen.NewMedia(r)
		if err != nil {
			return nil, usageErr(err)
		}
		in.Refs = append(in.Refs, m)
	}
	for _, r := range []struct {
		flag, kind string
		refs       []string
		dst        *[]*gen.Media
	}{{"--ref-video", "video", o.refVideos, &in.RefVideos}, {"--ref-audio", "audio", o.refAudios, &in.RefAudios}} {
		for _, ref := range r.refs {
			m, err := gen.NewMedia(ref)
			if err != nil {
				return nil, usageErr(err)
			}
			// Catch a swapped flag; a file of unknown type is left to the vendor.
			if t, _, _ := strings.Cut(m.MIME(), "/"); (t == "image" || t == "video" || t == "audio") && t != r.kind {
				return nil, usagef("%s takes %s files, but %s is %s", r.flag, r.kind, ref, m.MIME())
			}
			*r.dst = append(*r.dst, m)
		}
	}
	return in, nil
}

// finish records the task, waits for it unless told not to, saves its
// results, and prints it.
func (a *App) finish(ctx context.Context, e *engine.Engine, t *gen.Task, w *waitOpts) error {
	if err := a.saveInline(t, w.out); err != nil {
		return err
	}
	if err := config.SaveTask(t); err != nil {
		a.printer.Infof("warning: could not record task %s: %v", t.ID, err)
	}
	if !t.Done() && !w.noWait {
		var err error
		if t, err = a.wait(ctx, e, t, w); err != nil {
			return err
		}
	}
	// A later task get -o can still download the layers of an incomplete split.
	if t.Done() && w.out != "" && (t.Status == gen.StatusSucceeded || t.Layers > 0) {
		if err := a.download(ctx, e, t, w.out); err != nil {
			return err
		}
		_ = config.SaveTask(t)
	}
	if t.Status == gen.StatusSucceeded && t.Layers > 0 && len(t.Outputs) != t.Layers {
		t.Status = gen.StatusFailed
		t.Error = fmt.Sprintf("expected %d layers, received %d", t.Layers, len(t.Outputs))
		_ = config.SaveTask(t)
	}
	if err := a.printTask(t); err != nil {
		return err
	}
	if t.Status == gen.StatusFailed {
		return &generationFailedError{t}
	}
	return nil
}

func (a *App) wait(ctx context.Context, e *engine.Engine, t *gen.Task, w *waitOpts) (*gen.Task, error) {
	interval := w.interval
	if interval <= 0 {
		interval = e.PollInterval(t)
	}
	a.printer.Infof("waiting for %s (Ctrl-C stops waiting; the task keeps running; resume with `%s task wait %s`)", t.ID, config.App, t.ID)
	waitCtx, cancel := context.WithTimeout(ctx, w.timeout)
	defer cancel()
	start := time.Now()
	for !t.Done() {
		if err := httpx.Sleep(waitCtx, interval); err != nil {
			return t, a.waitErr(ctx, t, err)
		}
		next, err := e.Poll(waitCtx, t)
		if err != nil {
			if waitCtx.Err() != nil {
				return t, a.waitErr(ctx, t, waitCtx.Err())
			}
			return t, err
		}
		if next.Status != t.Status || next.Done() {
			a.printer.Infof("%s: %s after %s", t.ID, next.Status, time.Since(start).Round(time.Second))
		}
		t = next
		if err := a.saveInline(t, w.out); err != nil {
			return t, err
		}
		_ = config.SaveTask(t)
	}
	return t, nil
}

func (a *App) waitErr(ctx context.Context, t *gen.Task, err error) error {
	if ctx.Err() != nil {
		return &waitTimeoutError{id: t.ID, interrupted: true}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return &waitTimeoutError{id: t.ID}
	}
	return err
}

// saveInline writes results that came back as data, which the task record
// cannot hold, to files.
func (a *App) saveInline(t *gen.Task, out string) error {
	if out == "" {
		out = "."
	}
	// A named SVG selects the editable file; a directory keeps its preview too.
	if len(t.Outputs) == 2 && strings.EqualFold(filepath.Ext(out), ".svg") && isOutputFile(out) {
		for i, o := range t.Outputs {
			if o.MIME == "image/svg+xml" || strings.EqualFold(ext(o.MIME, o.URL), ".svg") {
				t.Outputs = t.Outputs[i : i+1]
				break
			}
		}
	}
	for i := range t.Outputs {
		o := &t.Outputs[i]
		if o.Data == nil {
			continue
		}
		p, err := outPath(out, t, i, len(t.Outputs), ext(o.MIME, ""))
		if err != nil {
			return err
		}
		if err := os.WriteFile(p, o.Data, 0o644); err != nil {
			return err
		}
		o.File, o.Data = p, nil
		a.printer.Infof("saved %s", p)
	}
	return nil
}

func (a *App) download(ctx context.Context, e *engine.Engine, t *gen.Task, out string) error {
	for i := range t.Outputs {
		o := &t.Outputs[i]
		if o.URL == "" || o.File != "" {
			continue
		}
		resp, err := e.Client.Open(ctx, o.URL, o.Auth)
		if err != nil {
			return fmt.Errorf("download %s: %w", o.URL, err)
		}
		mt := o.MIME
		if mt == "" {
			mt = strings.SplitN(resp.Header.Get("Content-Type"), ";", 2)[0]
		}
		p, err := outPath(out, t, i, len(t.Outputs), ext(mt, o.URL))
		if err == nil {
			err = saveBody(p, resp)
		}
		resp.Body.Close()
		if err != nil {
			return err
		}
		o.File = p
		a.printer.Infof("saved %s", p)
	}
	return nil
}

func saveBody(p string, resp *http.Response) error {
	f, err := os.Create(p)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func isOutputFile(out string) bool {
	if filepath.Ext(out) == "" {
		return false
	}
	fi, err := os.Stat(out)
	return err != nil || !fi.IsDir()
}

// outPath is out itself when it names a file and there is one result,
// otherwise <out>/<task>-<i><ext>.
func outPath(out string, t *gen.Task, i, total int, extension string) (string, error) {
	if total == 1 && isOutputFile(out) {
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return "", err
		}
		return out, nil
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return "", err
	}
	name := t.ID
	if total > 1 {
		name += fmt.Sprintf("-%d", i+1)
	}
	return filepath.Join(out, name+extension), nil
}

func ext(mimeType, rawURL string) string {
	if rawURL != "" {
		if e := path.Ext(strings.SplitN(rawURL, "?", 2)[0]); len(e) > 1 && len(e) <= 5 {
			return e
		}
	}
	switch mimeType {
	case "image/jpeg":
		return ".jpg"
	case "video/mp4": // some systems map it to .f4v first
		return ".mp4"
	case "audio/mpeg":
		return ".mp3"
	case "audio/wave", "audio/wav", "audio/x-wav": // audio/wave is what Go sniffs
		return ".wav"
	case "application/ogg", "audio/ogg", "audio/opus":
		return ".ogg"
	}
	if exts, _ := mime.ExtensionsByType(mimeType); len(exts) > 0 {
		return exts[0]
	}
	return ".bin"
}

func (a *App) printTask(t *gen.Task) error {
	if a.printer.IsJSON() {
		return a.printer.JSON(t)
	}
	pairs := [][2]string{{"task", t.ID}, {"provider", t.Provider}, {"model", t.Model}, {"status", t.Status}, {"remote_id", t.RemoteID}}
	if t.Cost != nil {
		pairs = append(pairs, [2]string{"cost", money(fmt.Sprint(t.Cost.Amount)) + " " + t.Cost.Currency})
	}
	pairs = append(pairs, [2]string{"error", t.Error})
	a.printer.KV(pairs)
	for _, o := range t.Outputs {
		switch {
		case o.File != "":
			fmt.Fprintln(a.Out, o.File)
		case o.URL != "":
			fmt.Fprintln(a.Out, o.URL)
		}
	}
	return nil
}

// money trims float noise such as 0.08399999999999999 to 8 decimals.
func money(s string) string {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return s
	}
	return strconv.FormatFloat(math.Round(f*1e8)/1e8, 'f', -1, 64)
}
