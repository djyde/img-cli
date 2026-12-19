// Package protocols holds the built-in API formats: widely copied public
// APIs that many providers implement, so a provider file can name them
// (api = "openai-images") instead of writing templates. Import it for its
// side effect of registering them with package gen.
//
// They are Go code because they need what templates cannot express:
// multipart uploads and binary responses.
package protocols

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/djyde/img-cli/internal/engine"
	"github.com/djyde/img-cli/internal/gen"
	"github.com/djyde/img-cli/internal/httpx"
	"github.com/djyde/img-cli/internal/tmpl"
)

func init() {
	gen.Register("openai-images", openAIImages{})
	gen.Register("openai-videos", openAIVideos{})
	gen.Register("openai-speech", openAISpeech{})
	gen.Register("gemini", gemini{})
}

// jsonBody encodes v without HTML escaping and without empty fields.
func jsonBody(v map[string]any) []byte {
	for k, x := range v {
		if x == nil || x == "" {
			delete(v, k)
		}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
}

func intOrNil(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

// multipartBody writes fields and files. Remote files are downloaded first.
type part struct {
	field string
	value string
	media *gen.Media
}

func multipartBody(ctx context.Context, c *httpx.Client, parts []part) ([]byte, string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, p := range parts {
		if p.media == nil {
			if p.value != "" {
				_ = w.WriteField(p.field, p.value)
			}
			continue
		}
		data, err := mediaBytes(ctx, c, p.media)
		if err != nil {
			return nil, "", err
		}
		h := make(map[string][]string)
		h["Content-Disposition"] = []string{fmt.Sprintf(`form-data; name=%q; filename=%q`, p.field, p.media.Name())}
		h["Content-Type"] = []string{p.media.MIME()}
		fw, err := w.CreatePart(h)
		if err != nil {
			return nil, "", err
		}
		if _, err := fw.Write(data); err != nil {
			return nil, "", err
		}
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), w.FormDataContentType(), nil
}

func mediaBytes(ctx context.Context, c *httpx.Client, m *gen.Media) ([]byte, error) {
	if m.Local() {
		return m.Bytes()
	}
	if c.DryRun {
		return []byte{}, nil
	}
	resp, err := c.Open(ctx, m.URL, false)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", m.URL, err)
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func done(outputs []gen.Output, errMsg string) *gen.Task {
	t := &gen.Task{Status: gen.StatusSucceeded, Outputs: outputs}
	if len(outputs) == 0 {
		t.Status = gen.StatusFailed
		t.Error = errMsg
	}
	return t
}

// openAIImages is POST /v1/images/generations, or /v1/images/edits as a
// multipart upload when there are reference images. Synchronous. --aspect is
// the aspect_ratio extension that gateways such as xAI's accept, and a model
// can rename the size field with fields.size, such as "resolution".
type openAIImages struct{}

func (openAIImages) Params() []string {
	return []string{gen.ParamAspect, gen.ParamSize, gen.ParamN, gen.ParamRef}
}

func (openAIImages) Submit(ctx context.Context, c *httpx.Client, in *gen.Input) (*gen.Task, error) {
	req := httpx.Request{Method: http.MethodPost, Path: "/v1/images/generations"}
	size := in.Fields["size"]
	if size == "" {
		size = "size"
	}
	if len(in.Refs) == 0 {
		req.Body = jsonBody(map[string]any{"model": in.Model, "prompt": in.Prompt, "n": intOrNil(in.N), "aspect_ratio": in.Aspect, size: in.Size})
	} else {
		parts := []part{{field: "model", value: in.Model}, {field: "prompt", value: in.Prompt}, {field: "aspect_ratio", value: in.Aspect}, {field: size, value: in.Size}}
		if in.N != nil {
			parts = append(parts, part{field: "n", value: strconv.Itoa(*in.N)})
		}
		for _, r := range in.Refs {
			parts = append(parts, part{field: "image[]", media: r})
		}
		body, ct, err := multipartBody(ctx, c, parts)
		if err != nil {
			return nil, err
		}
		req.Path, req.Body, req.ContentType = "/v1/images/edits", body, ct
	}
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	v, err := tmpl.Decode(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	var outs []gen.Output
	for _, d := range tmpl.Extract(v, "data[]") {
		if u := tmpl.Str(d, "url"); u != "" {
			outs = append(outs, gen.Output{URL: u})
		} else if o, ok := engine.DecodeInline(tmpl.Str(d, "b64_json")); ok {
			outs = append(outs, o)
		}
	}
	return done(outs, "the response has no image"), nil
}

func (openAIImages) Poll(_ context.Context, _ *httpx.Client, t *gen.Task) (*gen.Task, error) {
	return t, nil
}

// openAIVideos is POST /v1/videos, polled at /v1/videos/{id}; the file is at
// /v1/videos/{id}/content unless the response links it.
type openAIVideos struct{}

func (openAIVideos) Params() []string {
	return []string{gen.ParamDuration, gen.ParamResolution, gen.ParamFirstFrame}
}

func (openAIVideos) Submit(ctx context.Context, c *httpx.Client, in *gen.Input) (*gen.Task, error) {
	if in.Resolution != "" && !strings.Contains(in.Resolution, "x") {
		return nil, gen.Usagef("this API takes --resolution as WIDTHxHEIGHT, such as 1280x720")
	}
	seconds := ""
	if in.Duration != nil {
		seconds = strconv.Itoa(*in.Duration)
	}
	req := httpx.Request{Method: http.MethodPost, Path: "/v1/videos"}
	if in.FirstFrame == nil {
		req.Body = jsonBody(map[string]any{"model": in.Model, "prompt": in.Prompt, "seconds": seconds, "size": in.Resolution})
	} else {
		body, ct, err := multipartBody(ctx, c, []part{
			{field: "model", value: in.Model}, {field: "prompt", value: in.Prompt},
			{field: "seconds", value: seconds}, {field: "size", value: in.Resolution},
			{field: "input_reference", media: in.FirstFrame},
		})
		if err != nil {
			return nil, err
		}
		req.Body, req.ContentType = body, ct
	}
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return readVideo(c, resp.Body, &gen.Task{})
}

func (openAIVideos) Poll(ctx context.Context, c *httpx.Client, t *gen.Task) (*gen.Task, error) {
	resp, err := c.Do(ctx, httpx.Request{Method: http.MethodGet, Path: "/v1/videos/" + url.PathEscape(t.RemoteID)})
	if err != nil {
		return nil, err
	}
	next := *t
	next.Outputs, next.Error = nil, ""
	return readVideo(c, resp.Body, &next)
}

func readVideo(c *httpx.Client, body []byte, t *gen.Task) (*gen.Task, error) {
	v, err := tmpl.Decode(body)
	if err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if id := tmpl.Str(v, "id"); id != "" {
		t.RemoteID = id
	}
	if t.RemoteID == "" {
		return nil, fmt.Errorf("no video id in the response")
	}
	switch tmpl.Str(v, "status") {
	case "completed", "succeeded":
		t.Status = gen.StatusSucceeded
		if u := tmpl.Str(v, "video_url"); u != "" {
			t.Outputs = []gen.Output{{URL: u}}
		} else {
			u, err := c.URL("/v1/videos/" + url.PathEscape(t.RemoteID) + "/content")
			if err != nil {
				return nil, err
			}
			t.Outputs = []gen.Output{{URL: u, Auth: true, MIME: "video/mp4"}}
		}
	case "failed", "cancelled", "canceled":
		t.Status = gen.StatusFailed
		t.Error = tmpl.Str(v, "error.message")
		if t.Error == "" {
			t.Error = tmpl.Str(v, "error")
		}
	default:
		t.Status = gen.StatusRunning
	}
	return t, nil
}

// openAISpeech is POST /v1/audio/speech; the response body is the audio.
type openAISpeech struct{}

func (openAISpeech) Params() []string {
	return []string{gen.ParamVoice, gen.ParamSpeed, gen.ParamFormat}
}

func (openAISpeech) Submit(ctx context.Context, c *httpx.Client, in *gen.Input) (*gen.Task, error) {
	body := map[string]any{"model": in.Model, "input": in.Prompt, "voice": in.Voice, "response_format": in.Format}
	if in.Speed != nil {
		body["speed"] = *in.Speed
	}
	resp, err := c.Do(ctx, httpx.Request{Method: http.MethodPost, Path: "/v1/audio/speech", Body: jsonBody(body)})
	if err != nil {
		return nil, err
	}
	mime := strings.SplitN(resp.Header.Get("Content-Type"), ";", 2)[0]
	if mime == "application/json" || len(resp.Body) == 0 {
		return done(nil, "the response has no audio: "+string(resp.Body)), nil
	}
	return done([]gen.Output{{Data: resp.Body, MIME: mime}}, ""), nil
}

func (openAISpeech) Poll(_ context.Context, _ *httpx.Client, t *gen.Task) (*gen.Task, error) {
	return t, nil
}

// gemini is POST /v1beta/models/{model}:generateContent with an image
// response. Synchronous; images come back inline as base64.
type gemini struct{}

func (gemini) Params() []string {
	return []string{gen.ParamAspect, gen.ParamSize, gen.ParamBackground, gen.ParamFormat, gen.ParamRef, gen.ParamMask, gen.ParamUpscale, gen.ParamLayers}
}

func (gemini) Submit(ctx context.Context, c *httpx.Client, in *gen.Input) (*gen.Task, error) {
	svg := strings.EqualFold(in.Format, "svg")
	if in.Format != "" && !svg {
		return nil, gen.Usagef("gemini only supports --format svg")
	}
	if in.Mask != nil {
		if err := checkGeminiMask(in); err != nil {
			return nil, err
		}
	}
	if in.Upscale != "" && in.Fields["upscale"] == "single" && len(in.Refs) != 1 {
		return nil, gen.Usagef("this provider upscales one image per request")
	}
	var parts []any
	if in.Mask == nil && in.Upscale == "" && in.Layers == 0 {
		parts = append(parts, map[string]any{"text": in.Prompt})
	}
	for i, r := range in.AllMedia() {
		if svg && !slices.Contains([]string{"image/png", "image/jpeg", "image/webp"}, r.MIME()) {
			return nil, gen.Usagef("--format svg requires PNG, JPEG, or WebP reference images, got %s", r.MIME())
		}
		if in.Upscale != "" {
			if err := checkGeminiUpscale(r, in.Upscale); err != nil {
				return nil, err
			}
		}
		part := map[string]any{}
		if r.Local() {
			data, err := r.Base64()
			if err != nil {
				return nil, err
			}
			part["inlineData"] = map[string]any{"mimeType": r.MIME(), "data": data}
		} else {
			part["fileData"] = map[string]any{"mimeType": r.MIME(), "fileUri": r.URL}
		}
		if in.Mask != nil {
			switch {
			case i == 0:
				part["imageMetadata"] = map[string]string{"referenceType": "BASE_IMAGE"}
			case r == in.Mask:
				part["imageMetadata"] = map[string]string{"referenceType": "MASK"}
			}
		}
		parts = append(parts, part)
	}
	if in.Mask != nil {
		parts = append(parts, map[string]any{"text": in.Prompt})
	}
	imageConfig := map[string]any{"aspectRatio": in.Aspect, "imageSize": in.Size, "background": strings.ToUpper(in.Background)}
	config := map[string]any{"responseModalities": []string{"IMAGE"}}
	if in.Layers > 0 {
		parts = append(parts, map[string]any{"text": in.LayerPrompt()})
		config["thinkingConfig"] = map[string]string{"thinkingLevel": "HIGH"}
	}
	if in.Upscale != "" {
		imageConfig["task"] = "UPSCALE"
		imageConfig["imageSize"] = in.Upscale
	}
	if svg {
		imageConfig["task"] = "SVG_LAYERING"
	}
	if svg || in.Mask != nil || in.Layers > 0 {
		config["responseModalities"] = []string{"TEXT", "IMAGE"}
	}
	jsonBody(imageConfig) // drop empty values
	if len(imageConfig) > 0 {
		config["imageConfig"] = imageConfig
	}
	body := jsonBody(map[string]any{
		"contents":         []any{map[string]any{"role": "user", "parts": parts}},
		"generationConfig": config,
	})
	resp, err := c.Do(ctx, httpx.Request{Method: http.MethodPost, Path: "/v1beta/models/" + url.PathEscape(in.Model) + ":generateContent", Body: body})
	if err != nil {
		return nil, err
	}
	v, err := tmpl.Decode(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	var outs []gen.Output
	for _, p := range tmpl.Extract(v, "candidates[].content.parts[]") {
		if tmpl.First(p, "thought") == true {
			continue
		}
		if o, ok := engine.DecodeInline(tmpl.Str(p, "inlineData.data")); ok && len(o.Data) > 0 {
			if m := tmpl.Str(p, "inlineData.mimeType"); m != "" {
				o.MIME = m
			}
			outs = append(outs, o)
		}
	}
	if in.Upscale != "" && len(outs) > 0 && len(outs) != len(in.Refs) {
		return &gen.Task{
			Status:  gen.StatusFailed,
			Outputs: outs,
			Error:   fmt.Sprintf("expected %d upscaled images, received %d", len(in.Refs), len(outs)),
		}, nil
	}
	// The requested file comes first. Gemini may return only a preview if SVG assembly fails.
	if svg && len(outs) > 0 {
		i := slices.IndexFunc(outs, func(o gen.Output) bool { return o.MIME == "image/svg+xml" })
		if i < 0 {
			return done(nil, "the response has a preview but no layered SVG"), nil
		}
		outs[0], outs[i] = outs[i], outs[0]
	}
	why := tmpl.Str(v, "promptFeedback")
	if why == "" {
		why = "finish reason " + tmpl.Str(v, "candidates[].finishReason")
	}
	return done(outs, "the response has no image ("+why+")"), nil
}

func (gemini) Poll(_ context.Context, _ *httpx.Client, t *gen.Task) (*gen.Task, error) {
	return t, nil
}
