package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/djyde/vibetoken-cli/internal/api"
)

// Exit codes. They are part of the CLI's contract for scripts and agents.
const (
	ExitOK                 = 0
	ExitError              = 1
	ExitUsage              = 2
	ExitAuth               = 3
	ExitNotFound           = 4
	ExitRateLimited        = 5
	ExitInsufficientCredit = 6
	ExitGenerationFailed   = 7
	ExitWaitTimeout        = 8
	ExitNetwork            = 9
	ExitInterrupted        = 130
)

type usageError struct{ err error }

func (e *usageError) Error() string { return e.err.Error() }
func (e *usageError) Unwrap() error { return e.err }

func usageErr(err error) error { return &usageError{err} }

func usagef(format string, args ...any) error { return usageErr(fmt.Errorf(format, args...)) }

// generationFailedError reports a generation that finished with status failed.
type generationFailedError struct{ gen *api.Generation }

func (e *generationFailedError) Error() string {
	msg := e.gen.ErrorMessage
	if msg == "" {
		msg = "no error message"
	}
	return fmt.Sprintf("generation %s %s: %s", e.gen.ID, e.gen.Status, msg)
}

// waitTimeoutError reports a wait that ended before the generation finished.
type waitTimeoutError struct {
	kind        api.Kind
	id          string
	interrupted bool
}

func (e *waitTimeoutError) Error() string {
	why := "timed out waiting for"
	if e.interrupted {
		why = "stopped waiting for"
	}
	return fmt.Sprintf("%s generation %s; it keeps running on the server. Resume with: vibetoken %s wait %s", why, e.id, e.kind.Name, e.id)
}

func exitCode(err error) int {
	var (
		ue  *usageError
		ae  *api.APIError
		aue *api.AuthError
		ne  *api.NetworkError
		gfe *generationFailedError
		wte *waitTimeoutError
	)
	switch {
	case errors.As(err, &wte):
		if wte.interrupted {
			return ExitInterrupted
		}
		return ExitWaitTimeout
	case errors.Is(err, context.Canceled):
		return ExitInterrupted
	case errors.As(err, &ue), isCobraUsageError(err):
		return ExitUsage
	case errors.As(err, &aue):
		return ExitAuth
	case errors.As(err, &gfe):
		return ExitGenerationFailed
	case errors.As(err, &ae):
		switch {
		case ae.Status == http.StatusUnauthorized || ae.Status == http.StatusForbidden:
			return ExitAuth
		case ae.Status == http.StatusNotFound:
			return ExitNotFound
		case ae.Status == http.StatusTooManyRequests:
			return ExitRateLimited
		case ae.Status == http.StatusPaymentRequired || ae.Code == "insufficient_quota":
			return ExitInsufficientCredit
		case ae.Status == 501:
			return ExitGenerationFailed
		case ae.Status == http.StatusBadRequest || ae.Status == http.StatusUnprocessableEntity:
			return ExitUsage
		}
		return ExitError
	case errors.As(err, &ne), errors.Is(err, context.DeadlineExceeded):
		return ExitNetwork
	}
	return ExitError
}

// isCobraUsageError matches argument errors cobra returns without a type.
func isCobraUsageError(err error) bool {
	msg := err.Error()
	return strings.HasPrefix(msg, "required flag(s)") || strings.HasPrefix(msg, "unknown command") ||
		strings.HasPrefix(msg, "if any flags in the group")
}

func (a *App) reportError(err error) int {
	if errors.Is(err, api.ErrDryRun) {
		return ExitOK
	}
	code := exitCode(err)
	if a.printer != nil && a.printer.IsJSON() {
		body := map[string]any{"message": err.Error(), "exit_code": code}
		var ae *api.APIError
		if errors.As(err, &ae) {
			body["status"] = ae.Status
			for k, v := range map[string]string{"type": ae.Type, "code": ae.Code, "request_id": ae.RequestID, "generation_id": ae.GenerationID} {
				if v != "" {
					body[k] = v
				}
			}
		}
		var gfe *generationFailedError
		if errors.As(err, &gfe) {
			body["generation_id"] = gfe.gen.ID
			body["status"] = gfe.gen.Status
		}
		var wte *waitTimeoutError
		if errors.As(err, &wte) {
			body["generation_id"] = wte.id
		}
		enc := json.NewEncoder(a.Err)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(map[string]any{"error": body})
		return code
	}
	fmt.Fprintf(a.Err, "error: %v\n", err)
	if hint := hintFor(err); hint != "" {
		fmt.Fprintf(a.Err, "hint: %s\n", hint)
	}
	return code
}

func hintFor(err error) string {
	var ae *api.APIError
	if !errors.As(err, &ae) {
		return ""
	}
	switch {
	case ae.Status == http.StatusUnauthorized:
		return "check your API key: vibetoken auth status"
	case ae.Status == http.StatusForbidden:
		return "the key is disabled, expired, over its credit limit, or not allowed on this route (management keys sk-rb-prov-… cannot generate)"
	case ae.Status == http.StatusPaymentRequired:
		return "top up at https://vibetoken.cn/billing, or check your key's credit limit: vibetoken auth status"
	case ae.Status == http.StatusTooManyRequests:
		return "rate limited (default 20 requests per 10s per key); wait and retry"
	case ae.Status == http.StatusBadRequest || ae.Status == http.StatusUnprocessableEntity:
		return "see the model's accepted parameters: vibetoken models schema <model>"
	}
	return ""
}
