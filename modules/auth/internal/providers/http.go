package providers

// Shared strict HTTP client helpers for provider adapters. Redirects are
// never followed, error response bodies are read with a hard byte cap, and
// logs carry only a truncated raw snippet so secrets or huge payloads cannot
// leak into logs.

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	defaultHTTPTimeout = 15 * time.Second
	maxErrorBodyRead   = 4096
	maxErrorBodyStored = 512
	maxSuccessDrain    = 64 << 10
)

func newStrictHTTPClient(injected *http.Client, timeout time.Duration) *http.Client {
	noRedirect := func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	if timeout <= 0 {
		timeout = defaultHTTPTimeout
	}
	if injected != nil {
		clone := *injected
		if clone.Timeout <= 0 {
			clone.Timeout = timeout
		}
		clone.CheckRedirect = noRedirect
		return &clone
	}
	return &http.Client{Timeout: timeout, CheckRedirect: noRedirect}
}

func withRequestTimeout(parent context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	if timeout <= 0 {
		return context.WithCancel(parent)
	}
	return context.WithTimeout(parent, timeout)
}

func transportError(parent, requestCtx context.Context, provider, operation string, err error) *ProviderError {
	kind, retryable := classifyWindowError(parent, requestCtx, err)
	return &ProviderError{
		Provider:  provider,
		Operation: operation,
		Kind:      kind,
		Retryable: retryable,
		Message:   "transport request failed",
		Err:       err,
	}
}

func truncateLogValue(raw string, max int) string {
	if max <= 0 {
		return ""
	}
	if len(raw) <= max {
		return raw
	}
	cut := max
	for cut > 0 && !utf8.RuneStart(raw[cut]) {
		cut--
	}
	return raw[:cut] + "...<truncated>"
}

func readErrorBodySnippet(body io.Reader) string {
	if body == nil {
		return ""
	}
	raw, err := io.ReadAll(io.LimitReader(body, maxErrorBodyRead+1))
	if err != nil && len(raw) == 0 {
		return ""
	}
	if len(raw) > maxErrorBodyRead {
		raw = raw[:maxErrorBodyRead]
	}
	return truncateLogValue(string(raw), maxErrorBodyStored)
}

func httpStatusError(resp *http.Response, parent, requestCtx context.Context, provider, operation string, logger *slog.Logger) *ProviderError {
	kind, retryable := classifyHTTPStatus(resp.StatusCode)
	body := ""
	if resp.Body != nil {
		body = readErrorBodySnippet(resp.Body)
		_ = resp.Body.Close()
	}
	if logger == nil {
		logger = slog.Default()
	}
	if logger != nil {
		logger.Warn(provider+" request failed",
			"provider", provider,
			"operation", operation,
			"status", resp.StatusCode,
			"body", body,
		)
	}
	return &ProviderError{
		Provider:   provider,
		Operation:  operation,
		Kind:       kind,
		StatusCode: resp.StatusCode,
		Retryable:  retryable,
		Message:    formatStatusMessage(resp.StatusCode),
		Body:       body,
	}
}

func drainAndClose(body io.ReadCloser) {
	if body == nil {
		return
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(body, maxSuccessDrain))
	_ = body.Close()
}

func tokenHasControlChars(token string) bool {
	if token == "" {
		return false
	}
	if strings.TrimSpace(token) != token {
		return true
	}
	for _, r := range token {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

func isContextError(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
