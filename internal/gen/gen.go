// Package gen defines what every provider call takes and returns: the fixed
// Input the CLI builds from its flags, and the Task it gets back. Templates
// and built-in protocols translate between these and a vendor's API.
package gen

import (
	"context"
	"encoding/base64"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/djyde/img-cli/internal/httpx"
)

// Kinds of generation.
const (
	KindImage  = "image"
	KindVideo  = "video"
	KindSpeech = "speech"
	KindMusic  = "music"
)

// Kinds lists the kinds in order.
var Kinds = []string{KindImage, KindVideo, KindSpeech, KindMusic}

// Input is what a template or protocol receives. Empty and nil fields were
// not passed by the user.
type Input struct {
	Kind     string
	Model    string
	Prompt   string // the text to speak, for speech
	Negative string

	Aspect     string
	Size       string
	Layers     int
	Upscale    string // target size for the prompt-free upscale command
	Background string
	Resolution string
	Duration   *int
	N          *int
	Seed       *int
	Audio      *bool

	Voice  string
	Speed  *float64
	Format string

	Lyrics       string
	Instrumental *bool

	Refs       []*Media
	RefVideos  []*Media
	RefAudios  []*Media
	Mask       *Media
	FirstFrame *Media
	LastFrame  *Media

	// Fields maps a parameter to the vendor's field name for this model,
	// when models of one API name a field differently.
	Fields map[string]string

	// ID is the remote task id, path-escaped, in poll templates.
	ID string
	// RawID is the remote task id as returned, for query strings.
	RawID string
	// Response is the decoded poll response, in fetch templates.
	Response any
}

// LayerPrompt is for APIs that request decomposition through text rather than a count field.
func (in *Input) LayerPrompt() string {
	return strings.TrimSpace(fmt.Sprintf("Decompose this image into exactly %d separate full-canvas layers. Return the clean, inpainted background first, then each foreground group on a transparent PNG at its original position and scale. Do not crop or recenter.\n%s", in.Layers, in.Prompt))
}

// Go's built-in table has no audio or video types, and system tables differ,
// so a file's type does not depend on the machine.
func init() {
	for ext, t := range map[string]string{
		".mp4": "video/mp4", ".mov": "video/quicktime", ".webm": "video/webm",
		".mp3": "audio/mpeg", ".wav": "audio/wav", ".m4a": "audio/mp4", ".aac": "audio/aac",
		".ogg": "audio/ogg", ".flac": "audio/flac",
	} {
		_ = mime.AddExtensionType(ext, t)
	}
}

// Media is an input file: a remote URL or a local file. Its data is read
// only when a template asks for it.
type Media struct {
	URL  string // remote URL; empty for a local file
	Path string // local file

	data []byte
	mime string
}

// NewMedia accepts a URL, a data: URI, or a local file path.
func NewMedia(ref string) (*Media, error) {
	if strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") {
		return &Media{URL: ref}, nil
	}
	if strings.HasPrefix(ref, "data:") {
		head, payload, ok := strings.Cut(ref, ",")
		if !ok || !strings.HasSuffix(head, ";base64") {
			return nil, fmt.Errorf("unsupported data URI: want data:<type>;base64,<data>")
		}
		b, err := base64.StdEncoding.DecodeString(payload)
		if err != nil {
			return nil, fmt.Errorf("data URI: %w", err)
		}
		return &Media{Path: "data-uri", data: b, mime: strings.TrimSuffix(strings.TrimPrefix(head, "data:"), ";base64")}, nil
	}
	if _, err := os.Stat(ref); err != nil {
		return nil, fmt.Errorf("%s is neither a URL nor a readable file: %w", ref, err)
	}
	return &Media{Path: ref}, nil
}

// Local reports whether the media is a local file.
func (m *Media) Local() bool { return m.URL == "" }

// Bytes returns the file data. Remote media is not downloaded.
func (m *Media) Bytes() ([]byte, error) {
	if m.data == nil {
		if m.Local() {
			b, err := os.ReadFile(m.Path)
			if err != nil {
				return nil, err
			}
			m.data = b
		} else {
			return nil, fmt.Errorf("%s is a URL; this API needs the file itself", m.URL)
		}
	}
	return m.data, nil
}

// MIME is the media type, from the file name or its contents.
func (m *Media) MIME() string {
	if m.mime != "" {
		return m.mime
	}
	name := m.Path
	if !m.Local() {
		name = strings.SplitN(m.URL, "?", 2)[0]
	}
	t := mime.TypeByExtension(strings.ToLower(filepath.Ext(name)))
	if t == "" && m.Local() {
		if b, err := m.Bytes(); err == nil {
			t = http.DetectContentType(b)
		}
	}
	if i := strings.IndexByte(t, ';'); i >= 0 {
		t = t[:i]
	}
	if t == "" {
		t = "application/octet-stream"
	}
	m.mime = t
	return t
}

// Base64 is the file data in base64.
func (m *Media) Base64() (string, error) {
	b, err := m.Bytes()
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

// DataURI is the file as a data: URI.
func (m *Media) DataURI() (string, error) {
	b, err := m.Base64()
	if err != nil {
		return "", err
	}
	return "data:" + m.MIME() + ";base64," + b, nil
}

// Name is a file name for uploads.
func (m *Media) Name() string {
	if m.Local() {
		return filepath.Base(m.Path)
	}
	return filepath.Base(strings.SplitN(m.URL, "?", 2)[0])
}

// AllMedia returns every input file.
func (in *Input) AllMedia() []*Media {
	var all []*Media
	if in.FirstFrame != nil {
		all = append(all, in.FirstFrame)
	}
	if in.LastFrame != nil {
		all = append(all, in.LastFrame)
	}
	all = append(all, in.Refs...)
	all = append(all, in.RefVideos...)
	all = append(all, in.RefAudios...)
	if in.Mask != nil {
		all = append(all, in.Mask)
	}
	return all
}

// Task statuses.
const (
	StatusRunning   = "running"
	StatusSucceeded = "succeeded"
	StatusFailed    = "failed"
)

// Task is one generation.
type Task struct {
	ID       string    `json:"id"` // local id
	Provider string    `json:"provider"`
	Model    string    `json:"model"`
	Kind     string    `json:"kind"`
	API      string    `json:"api"`
	RemoteID string    `json:"remote_id,omitempty"`
	Status   string    `json:"status"`
	Layers   int       `json:"layers,omitempty"` // requested count, also checked after task wait
	Outputs  []Output  `json:"outputs,omitempty"`
	Cost     *Cost     `json:"cost,omitempty"`
	Error    string    `json:"error,omitempty"`
	Created  time.Time `json:"created"`
	Updated  time.Time `json:"updated"`
	// Host is the provider host the task was submitted to, when not the default.
	Host string `json:"host,omitempty"`
}

// Done reports whether the task reached a final status.
func (t *Task) Done() bool { return t.Status == StatusSucceeded || t.Status == StatusFailed }

// Output is one result file. A remote result has URL; an inline result has
// Data until it is saved to File.
type Output struct {
	URL string `json:"url,omitempty"`
	// Auth means downloading URL needs the provider's credentials.
	Auth bool   `json:"auth,omitempty"`
	MIME string `json:"mime,omitempty"`
	File string `json:"file,omitempty"`
	Data []byte `json:"-"`
}

// Cost is what a task cost, as the provider reported it.
type Cost struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency,omitempty"`
}

// Protocol is a built-in API format, such as an industry-standard images
// endpoint. Submit returns a finished task for synchronous APIs.
type Protocol interface {
	// Params lists the parameters the protocol can send, besides the
	// prompt; any other parameter the user passes is an error.
	Params() []string
	Submit(ctx context.Context, c *httpx.Client, in *Input) (*Task, error)
	// Poll fetches the current state of an asynchronous task.
	Poll(ctx context.Context, c *httpx.Client, t *Task) (*Task, error)
}

var protocols = map[string]Protocol{}

// Register adds a built-in protocol. It is called from init functions.
func Register(name string, p Protocol) { protocols[name] = p }

// Builtin returns the built-in protocol with name.
func Builtin(name string) (Protocol, bool) {
	p, ok := protocols[name]
	return p, ok
}

// BuiltinNames lists the built-in protocols.
func BuiltinNames() []string {
	var names []string
	for n := range protocols {
		names = append(names, n)
	}
	return names
}

// Param names, shared by flags, supports declarations, and validation.
const (
	ParamAspect       = "aspect"
	ParamSize         = "size"
	ParamLayers       = "layers"
	ParamUpscale      = "upscale"
	ParamBackground   = "background"
	ParamResolution   = "resolution"
	ParamDuration     = "duration"
	ParamN            = "n"
	ParamSeed         = "seed"
	ParamNegative     = "negative"
	ParamAudio        = "audio"
	ParamVoice        = "voice"
	ParamSpeed        = "speed"
	ParamFormat       = "format"
	ParamLyrics       = "lyrics"
	ParamInstrumental = "instrumental"
	ParamRef          = "ref"
	ParamRefVideo     = "ref_video"
	ParamRefAudio     = "ref_audio"
	ParamMask         = "mask"
	ParamFirstFrame   = "first_frame"
	ParamLastFrame    = "last_frame"
)

// ParamLabel is the CLI spelling shown in model listings and errors.
func ParamLabel(name string) string {
	if name == ParamUpscale {
		return "upscale --size"
	}
	return "--" + strings.ReplaceAll(name, "_", "-")
}

// Given lists the parameters set on in with their values, in a fixed order.
// Media parameters report how many files were passed.
func (in *Input) Given() []ParamValue {
	var out []ParamValue
	add := func(name string, set bool, v any) {
		if set {
			out = append(out, ParamValue{name, v})
		}
	}
	add(ParamAspect, in.Aspect != "", in.Aspect)
	add(ParamSize, in.Size != "", in.Size)
	add(ParamLayers, in.Layers != 0, in.Layers)
	add(ParamUpscale, in.Upscale != "", in.Upscale)
	add(ParamBackground, in.Background != "", in.Background)
	add(ParamResolution, in.Resolution != "", in.Resolution)
	add(ParamDuration, in.Duration != nil, deref(in.Duration))
	add(ParamN, in.N != nil, deref(in.N))
	add(ParamSeed, in.Seed != nil, deref(in.Seed))
	add(ParamNegative, in.Negative != "", in.Negative)
	add(ParamAudio, in.Audio != nil, in.Audio != nil && *in.Audio)
	add(ParamVoice, in.Voice != "", in.Voice)
	add(ParamSpeed, in.Speed != nil, derefF(in.Speed))
	add(ParamFormat, in.Format != "", in.Format)
	add(ParamLyrics, in.Lyrics != "", in.Lyrics)
	add(ParamInstrumental, in.Instrumental != nil, in.Instrumental != nil && *in.Instrumental)
	add(ParamRef, len(in.Refs) > 0, len(in.Refs))
	add(ParamRefVideo, len(in.RefVideos) > 0, len(in.RefVideos))
	add(ParamRefAudio, len(in.RefAudios) > 0, len(in.RefAudios))
	add(ParamMask, in.Mask != nil, 1)
	add(ParamFirstFrame, in.FirstFrame != nil, 1)
	add(ParamLastFrame, in.LastFrame != nil, 1)
	return out
}

// SetString replaces the value of a text parameter.
func (in *Input) SetString(name, v string) {
	switch name {
	case ParamAspect:
		in.Aspect = v
	case ParamSize:
		in.Size = v
	case ParamUpscale:
		in.Upscale = v
	case ParamBackground:
		in.Background = v
	case ParamResolution:
		in.Resolution = v
	case ParamVoice:
		in.Voice = v
	case ParamFormat:
		in.Format = v
	}
}

// ParamValue is one parameter the user passed.
type ParamValue struct {
	Name  string
	Value any
}

func deref(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func derefF(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}

// UsageError is a problem with what the user asked for. Nothing was sent.
type UsageError struct{ Msg string }

func (e *UsageError) Error() string { return e.Msg }

// Usagef returns a *UsageError.
func Usagef(format string, args ...any) error {
	return &UsageError{Msg: fmt.Sprintf(format, args...)}
}
