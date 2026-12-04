// Package api is a small HTTP client for the VibeToken API
// (https://docs.vibetoken.cn). It handles authentication, JSON encoding,
// retries with backoff, idempotency keys, and error decoding.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ErrDryRun is returned instead of sending a request when DryRun is set.
var ErrDryRun = errors.New("dry run: request not sent")

// Client calls the VibeToken API.
type Client struct {
	BaseURL    string
	APIKey     string // sk-rb-… key
	UserAgent  string
	HTTP       *http.Client
	MaxRetries int

	// DryRun writes each request to DryRunOut as JSON and returns ErrDryRun.
	DryRun    bool
	DryRunOut io.Writer
	// Log, when set, receives one line per request attempt and response.
	Log io.Writer
}

// Auth selects which credential a request carries.
type Auth int

const (
	AuthAPIKey Auth = iota
	AuthNone
	// AuthOptional sends the API key when one is configured. Catalog and
	// pricing endpoints are public.
	AuthOptional
)

// Request describes one API call.
type Request struct {
	Method         string
	Path           string
	Query          url.Values
	Body           any // JSON-encoded when non-nil; []byte and json.RawMessage are sent as is
	Auth           Auth
	IdempotencyKey string
	Accept         string
}

// Response is a fully read API response.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// RequestID returns the x-request-id header.
func (r *Response) RequestID() string { return r.Header.Get("X-Request-Id") }

// Do sends req and reads the whole response. Statuses of 400 and above
// return an *APIError.
func (c *Client) Do(ctx context.Context, req Request) (*Response, error) {
	resp, err := c.send(ctx, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	return &Response{Status: resp.StatusCode, Header: resp.Header, Body: body}, nil
}

// JSON sends req and decodes a JSON response into out (skipped when out is nil).
func (c *Client) JSON(ctx context.Context, req Request, out any) (*Response, error) {
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	if out != nil && len(bytes.TrimSpace(resp.Body)) > 0 {
		if err := json.Unmarshal(resp.Body, out); err != nil {
			return resp, fmt.Errorf("decode response from %s %s: %w", req.Method, req.Path, err)
		}
	}
	return resp, nil
}

func (c *Client) send(ctx context.Context, req Request) (*http.Response, error) {
	u, err := c.url(req.Path, req.Query)
	if err != nil {
		return nil, err
	}
	var body []byte
	switch b := req.Body.(type) {
	case nil:
	case []byte:
		body = b
	case json.RawMessage:
		body = b
	default:
		if body, err = json.Marshal(b); err != nil {
			return nil, fmt.Errorf("encode request: %w", err)
		}
	}
	// A dry run needs no credentials, so check it first.
	if c.DryRun {
		return nil, c.writeDryRun(req, u, body)
	}
	token, err := c.token(req)
	if err != nil {
		return nil, err
	}

	idempotent := req.Method == http.MethodGet || req.Method == http.MethodPut ||
		req.Method == http.MethodDelete || req.IdempotencyKey != ""
	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	for attempt := 0; ; attempt++ {
		hreq, err := http.NewRequestWithContext(ctx, req.Method, u, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		if token != "" {
			hreq.Header.Set("Authorization", "Bearer "+token)
		}
		if body != nil {
			hreq.Header.Set("Content-Type", "application/json")
		}
		if req.IdempotencyKey != "" {
			hreq.Header.Set("Idempotency-Key", req.IdempotencyKey)
		}
		if req.Accept != "" {
			hreq.Header.Set("Accept", req.Accept)
		}
		if c.UserAgent != "" {
			hreq.Header.Set("User-Agent", c.UserAgent)
		}

		c.logf("→ %s %s", req.Method, u)
		start := time.Now()
		resp, err := httpClient.Do(hreq)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if idempotent && attempt < c.MaxRetries {
				wait := backoff(attempt, "")
				c.logf("  network error: %v; retrying in %s", err, wait)
				if err := sleep(ctx, wait); err != nil {
					return nil, err
				}
				continue
			}
			return nil, &NetworkError{Err: err, IdempotencyKey: req.IdempotencyKey}
		}
		c.logf("← %d %s (%s) request_id=%s", resp.StatusCode, http.StatusText(resp.StatusCode),
			time.Since(start).Round(time.Millisecond), resp.Header.Get("X-Request-Id"))
		if resp.StatusCode < 400 {
			return resp, nil
		}

		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		apiErr := parseError(resp.StatusCode, resp.Header, raw)
		if attempt < c.MaxRetries && retryable(resp.StatusCode, idempotent) {
			wait := backoff(attempt, resp.Header.Get("Retry-After"))
			c.logf("  %s; retrying in %s", apiErr.Message, wait)
			if err := sleep(ctx, wait); err != nil {
				return nil, err
			}
			continue
		}
		return nil, apiErr
	}
}

func (c *Client) token(req Request) (string, error) {
	switch req.Auth {
	case AuthNone:
		return "", nil
	case AuthOptional:
		return c.APIKey, nil
	default:
		if c.APIKey == "" {
			return "", &AuthError{Message: "no API key: set VIBETOKEN_API_KEY, pass --api-key, or run `vibetoken auth login`"}
		}
		return c.APIKey, nil
	}
}

func (c *Client) url(path string, q url.Values) (string, error) {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path, nil
	}
	base, err := url.Parse(strings.TrimRight(c.BaseURL, "/"))
	if err != nil {
		return "", fmt.Errorf("invalid base URL %q: %w", c.BaseURL, err)
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	rel, err := url.Parse(path)
	if err != nil {
		return "", fmt.Errorf("invalid path %q: %w", path, err)
	}
	u := base.ResolveReference(rel)
	if len(q) > 0 {
		merged := u.Query()
		for k, vs := range q {
			for _, v := range vs {
				merged.Add(k, v)
			}
		}
		u.RawQuery = merged.Encode()
	}
	return u.String(), nil
}

func (c *Client) writeDryRun(req Request, u string, body []byte) error {
	out := map[string]any{"dry_run": true, "method": req.Method, "url": u}
	headers := map[string]string{}
	if token, err := c.token(req); token != "" {
		headers["Authorization"] = "Bearer <redacted>"
	} else if err != nil {
		headers["Authorization"] = "<missing: " + err.Error() + ">"
	}
	if req.IdempotencyKey != "" {
		headers["Idempotency-Key"] = req.IdempotencyKey
	}
	out["headers"] = headers
	if body != nil {
		out["body"] = json.RawMessage(body)
	}
	w := c.DryRunOut
	if w == nil {
		w = io.Discard
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(out); err != nil {
		return err
	}
	return ErrDryRun
}

func (c *Client) logf(format string, args ...any) {
	if c.Log != nil {
		fmt.Fprintf(c.Log, format+"\n", args...)
	}
}

// retryable reports whether a failed status may be retried. 429 is rejected
// before any work starts, so it is always safe. Server errors are retried only
// for idempotent requests, because the server may have accepted the work.
// 501 (generation failed) and 505 (feature disabled) are final.
func retryable(status int, idempotent bool) bool {
	if status == http.StatusTooManyRequests {
		return true
	}
	if status >= 500 || status == 455 {
		return idempotent && status != 501 && status != 505
	}
	return false
}

func backoff(attempt int, retryAfter string) time.Duration {
	if s, err := strconv.Atoi(strings.TrimSpace(retryAfter)); err == nil && s >= 0 {
		return min(time.Duration(s)*time.Second, time.Minute)
	}
	return min(time.Second<<attempt, 20*time.Second)
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
