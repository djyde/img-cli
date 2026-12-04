package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"
)

// Kind is an asynchronous generation endpoint family.
type Kind struct {
	Name         string // image, video, 3d, audio
	Path         string // collection path, such as /v1/videos/generations
	PollInterval time.Duration
}

// The asynchronous generation endpoints.
var (
	KindImage = Kind{Name: "image", Path: "/v1/images/generations", PollInterval: 3 * time.Second}
	KindVideo = Kind{Name: "video", Path: "/v1/videos/generations", PollInterval: 5 * time.Second}
	Kind3D    = Kind{Name: "3d", Path: "/v1/3d/generations", PollInterval: 5 * time.Second}
	KindAudio = Kind{Name: "audio", Path: "/v1/audio/generations", PollInterval: 3 * time.Second}
)

// Generation is an image, video, 3D, or audio generation object.
type Generation struct {
	ID           string           `json:"id"`
	Object       string           `json:"object"`
	Status       string           `json:"status"`
	Model        string           `json:"model"`
	Data         []GenerationFile `json:"data"`
	Usage        *Usage           `json:"usage"`
	ErrorMessage string           `json:"error_message"`
	Created      int64            `json:"created"`
	ExpiresAt    int64            `json:"expires_at"`

	// Raw is the response body exactly as the API returned it.
	Raw json.RawMessage `json:"-"`
}

// GenerationFile is one output file.
type GenerationFile struct {
	URL  string `json:"url"`
	Kind string `json:"kind,omitempty"`
	Name string `json:"name,omitempty"`
}

// Usage is the cost and token usage of a generation.
type Usage struct {
	PromptTokens     int      `json:"prompt_tokens"`
	CompletionTokens int      `json:"completion_tokens"`
	TotalTokens      int      `json:"total_tokens"`
	Cost             *float64 `json:"cost"`
}

// Generation statuses.
const (
	StatusPending = "pending"
	StatusSuccess = "success"
	StatusFailed  = "failed"
)

// Done reports whether the generation reached a final status.
func (g *Generation) Done() bool { return g.Status == StatusSuccess || g.Failed() }

// Failed reports whether the generation ended without output. Callbacks
// spell the status "fail"; polling spells it "failed".
func (g *Generation) Failed() bool {
	switch g.Status {
	case StatusFailed, "fail", "error", "cancelled", "canceled":
		return true
	}
	return false
}

func (c *Client) generation(ctx context.Context, req Request) (*Generation, error) {
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	g := &Generation{}
	if err := json.Unmarshal(resp.Body, g); err != nil {
		return nil, err
	}
	g.Raw = resp.Body
	return g, nil
}

// CreateGeneration submits a generation. idempotencyKey makes the call safe
// to retry: the server replays the existing task instead of creating another.
func (c *Client) CreateGeneration(ctx context.Context, k Kind, body map[string]any, idempotencyKey string) (*Generation, error) {
	return c.generation(ctx, Request{Method: http.MethodPost, Path: k.Path, Body: body, IdempotencyKey: idempotencyKey})
}

// GetGeneration fetches a generation by id.
func (c *Client) GetGeneration(ctx context.Context, k Kind, id string) (*Generation, error) {
	return c.generation(ctx, Request{Method: http.MethodGet, Path: k.Path + "/" + url.PathEscape(id)})
}

// FindGeneration fetches the generation created with an idempotency key.
func (c *Client) FindGeneration(ctx context.Context, k Kind, clientRequestID string) (*Generation, error) {
	return c.generation(ctx, Request{Method: http.MethodGet, Path: k.Path, Query: url.Values{"client_request_id": {clientRequestID}}})
}

// WaitGeneration polls until the generation is done or ctx ends. onPoll, when
// set, sees every polled state.
func (c *Client) WaitGeneration(ctx context.Context, k Kind, g *Generation, interval time.Duration, onPoll func(*Generation)) (*Generation, error) {
	if interval <= 0 {
		interval = k.PollInterval
	}
	for !g.Done() {
		if err := sleep(ctx, interval); err != nil {
			return g, err
		}
		next, err := c.GetGeneration(ctx, k, g.ID)
		if err != nil {
			return g, err
		}
		g = next
		if onPoll != nil {
			onPoll(g)
		}
	}
	return g, nil
}
