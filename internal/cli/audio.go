package cli

import (
	"fmt"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/spf13/cobra"

	"github.com/djyde/vibetoken-cli/internal/api"
)

func (a *App) newAudioCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "audio",
		Short: "Synthesize speech (/v1/audio/speech)",
		Long: `Synthesize speech. "speech" is synchronous and writes the audio file.
get, wait, and find work with asynchronous audio generations.`,
	}
	cmd.AddCommand(a.newSpeechCmd(), a.newGenGetCmd(api.KindAudio), a.newGenWaitCmd(api.KindAudio), a.newGenFindCmd(api.KindAudio))
	return cmd
}

func (a *App) newSpeechCmd() *cobra.Command {
	var (
		model, voice, format, out, requestID string
		speed                                float64
		body                                 bodyFlags
	)
	cmd := &cobra.Command{
		Use:   "speech [text...]",
		Short: "Turn text into an audio file (POST /v1/audio/speech)",
		Long: `Turn text into an audio file. The text comes from the arguments, or from
stdin when there are none. The audio goes to --out (default speech.<format>);
use --out - to write it to stdout.

MiniMax options go in provider.options.minimax, for example
-P provider.options.minimax.emotion=happy. Insert pauses with <#0.5#>.

The response carries no cost; look it up with "vibetoken generation <id>".`,
		Example: `  vibetoken audio speech -m minimax/speech-2.8-turbo --voice "Chinese (Mandarin)_News_Anchor" "你好，世界！"
  cat script.txt | vibetoken audio speech -m minimax/speech-2.8-hd --voice English_Trustworthy_Man -f wav -O narration.wav`,
		RunE: func(cmd *cobra.Command, args []string) error {
			b, err := body.build(a.In)
			if err != nil {
				return err
			}
			b["model"] = model
			text := strings.Join(args, " ")
			if text == "" && b["input"] == nil {
				if text, err = a.readStdin(); err != nil {
					return err
				}
				if text == "" {
					return usagef("no text: pass it as an argument or pipe it on stdin")
				}
			}
			if text != "" {
				b["input"] = text
			}
			if voice != "" {
				b["voice"] = voice
			}
			if format != "" {
				b["response_format"] = format
			}
			if cmd.Flags().Changed("speed") {
				b["speed"] = speed
			}
			ext := firstNonEmpty(stringField(b, "response_format"), "mp3")
			if ext == "opus" {
				ext = "ogg"
			}
			if out == "" {
				out = "speech." + ext
			}
			key := firstNonEmpty(requestID, uuid.NewString())
			resp, err := a.client.Do(cmd.Context(), api.Request{Method: http.MethodPost, Path: "/v1/audio/speech", Body: b, IdempotencyKey: key})
			if err != nil {
				return err
			}
			genID := resp.Header.Get("X-Generation-Id")
			if out == "-" {
				_, err = a.Out.Write(resp.Body)
				a.printer.Infof("generation_id %s", genID)
				return err
			}
			if err := os.WriteFile(out, resp.Body, 0o644); err != nil {
				return err
			}
			if a.printer.IsJSON() {
				return a.printer.JSON(map[string]any{
					"generation_id": genID, "file": out, "bytes": len(resp.Body),
					"content_type": resp.Header.Get("Content-Type"), "client_request_id": key,
				})
			}
			fmt.Fprintln(a.Out, out)
			a.printer.Infof("wrote %d bytes (generation_id %s; cost: vibetoken generation %s)", len(resp.Body), genID, genID)
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVarP(&model, "model", "m", "", "speech model id, such as minimax/speech-2.8-turbo (required)")
	f.StringVar(&voice, "voice", "", "voice id, such as English_Trustworthy_Man")
	f.StringVarP(&format, "format", "f", "", "audio format: mp3, wav, flac, pcm, or opus (default mp3)")
	f.Float64Var(&speed, "speed", 1, "speaking speed, 0.5-2")
	f.StringVarP(&out, "out", "O", "", "output file, or - for stdout (default speech.<format>)")
	f.StringVar(&requestID, "client-request-id", "", "idempotency key (default: a new UUID); a retry with the same key returns the saved audio")
	body.register(f)
	_ = cmd.MarkFlagRequired("model")
	return cmd
}

func (a *App) newGenerationCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "generation <id>",
		Short: "Show the cost and token counts of any generation (GET /v1/generation)",
		Long: `Show the cost and token counts of a finished generation: an image, video,
audio, or 3D generation id, or the X-Generation-Id of "audio speech".
Returns not found (exit 4) until the generation finishes.`,
		Example: "  vibetoken generation f47ac10b-58cc-4372-a567-0e02b2c3d479 --json",
		Args:    exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var out struct {
				Data map[string]any `json:"data"`
			}
			resp, err := a.client.JSON(cmd.Context(), api.Request{Method: http.MethodGet, Path: "/v1/generation", Query: map[string][]string{"id": {args[0]}}}, &out)
			if err != nil {
				return err
			}
			if a.printer.IsJSON() {
				return a.printer.JSON(resp.Body)
			}
			d := out.Data
			a.printer.KV([][2]string{
				{"id", str(d["id"])}, {"model", str(d["model"])}, {"type", str(d["api_type"])},
				{"status", str(d["status"])}, {"error", str(d["error_message"])}, {"created", str(d["created_at"])},
				{"latency_ms", str(d["latency"])}, {"cost", str(d["total_cost"])},
				{"prompt_tokens", str(d["tokens_prompt"])}, {"completion_tokens", str(d["tokens_completion"])},
				{"cached_tokens", str(d["native_tokens_cached"])}, {"media_files", str(d["num_media_completion"])},
			})
			return nil
		},
	}
}

// formatNumber prints a number without float noise, such as 0.084 instead of
// 0.08399999999999999. Amounts are in CNY; 8 decimals is far below a fen.
func formatNumber(f float64) string {
	return strconv.FormatFloat(math.Round(f*1e8)/1e8, 'f', -1, 64)
}

// str formats a decoded JSON value for text output; nil becomes "".
func str(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case float64:
		return formatNumber(t)
	case bool:
		return fmt.Sprint(t)
	}
	return fmt.Sprint(v)
}
