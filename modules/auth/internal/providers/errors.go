package providers

// Provider adapter error semantics. Every adapter in this package returns
// *ProviderError for operational failures so callers can classify outcomes
// deterministically without parsing error strings.

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
)

type ErrorKind string

const (
	KindConfig               ErrorKind = "config"
	KindValidation           ErrorKind = "validation"
	KindCanceled             ErrorKind = "canceled"
	KindTimeout              ErrorKind = "timeout"
	KindNetwork              ErrorKind = "network"
	KindAuth                 ErrorKind = "auth"
	KindNotFound             ErrorKind = "not_found"
	KindConflict             ErrorKind = "conflict"
	KindRateLimited          ErrorKind = "rate_limited"
	KindClient               ErrorKind = "client_error"
	KindServer               ErrorKind = "server_error"
	KindProtocol             ErrorKind = "protocol_error"
	KindDNSNotFound          ErrorKind = "dns_not_found"
	KindDNSTemporary         ErrorKind = "dns_temporary"
	KindDNSCNAMEChainTooLong ErrorKind = "dns_cname_chain_too_long"
	KindDNSCNAMELoop         ErrorKind = "dns_cname_loop"
)

// Sentinel errors for errors.Is classification.
var (
	ErrConfig               = errors.New("providers: configuration error")
	ErrValidation           = errors.New("providers: validation error")
	ErrCanceled             = errors.New("providers: canceled")
	ErrTimeout              = errors.New("providers: timeout")
	ErrNetwork              = errors.New("providers: network error")
	ErrAuth                 = errors.New("providers: authentication error")
	ErrNotFound             = errors.New("providers: not found")
	ErrConflict             = errors.New("providers: conflict")
	ErrRateLimited          = errors.New("providers: rate limited")
	ErrClient               = errors.New("providers: client error")
	ErrServer               = errors.New("providers: server error")
	ErrProtocol             = errors.New("providers: protocol error")
	ErrDNSNotFound          = errors.New("providers: dns name not found")
	ErrDNSTemporary         = errors.New("providers: dns temporary failure")
	ErrDNSCNAMEChainTooLong = errors.New("providers: dns cname chain too long")
	ErrDNSCNAMELoop         = errors.New("providers: dns cname loop")
)

// ProviderError describes a classified adapter failure.
type ProviderError struct {
	Provider   string
	Operation  string
	Kind       ErrorKind
	StatusCode int
	Retryable  bool
	Message    string
	// Body holds a bounded, truncated snippet of a raw error response. It is
	// populated only for non-success HTTP responses.
	Body string
	Err  error
}

func (e *ProviderError) Error() string {
	if e == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("providers")
	if e.Provider != "" {
		b.WriteString(".")
		b.WriteString(e.Provider)
	}
	if e.Operation != "" {
		b.WriteString(": ")
		b.WriteString(e.Operation)
	}
	if e.Kind != "" {
		b.WriteString(" [")
		b.WriteString(string(e.Kind))
		if e.StatusCode > 0 {
			b.WriteString(" ")
			b.WriteString(strconv.Itoa(e.StatusCode))
		}
		b.WriteString("]")
	}
	if e.Message != "" {
		b.WriteString(": ")
		b.WriteString(e.Message)
	}
	if e.Err != nil {
		b.WriteString(": ")
		b.WriteString(e.Err.Error())
	}
	return b.String()
}

func (e *ProviderError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// Is maps the classified kind to a sentinel error for errors.Is.
func (e *ProviderError) Is(target error) bool {
	if e == nil {
		return false
	}
	var sentinel error
	switch e.Kind {
	case KindConfig:
		sentinel = ErrConfig
	case KindValidation, KindClient:
		if e.Kind == KindClient {
			sentinel = ErrClient
		} else {
			sentinel = ErrValidation
		}
	case KindCanceled:
		sentinel = ErrCanceled
	case KindTimeout:
		sentinel = ErrTimeout
	case KindNetwork:
		sentinel = ErrNetwork
	case KindAuth:
		sentinel = ErrAuth
	case KindNotFound:
		sentinel = ErrNotFound
	case KindConflict:
		sentinel = ErrConflict
	case KindRateLimited:
		sentinel = ErrRateLimited
	case KindServer:
		sentinel = ErrServer
	case KindProtocol:
		sentinel = ErrProtocol
	case KindDNSNotFound:
		sentinel = ErrDNSNotFound
	case KindDNSTemporary:
		sentinel = ErrDNSTemporary
	case KindDNSCNAMEChainTooLong:
		sentinel = ErrDNSCNAMEChainTooLong
	case KindDNSCNAMELoop:
		sentinel = ErrDNSCNAMELoop
	}
	return sentinel != nil && target == sentinel
}

// ErrorKindOf returns the classified kind for err, or "" when err is not a
// ProviderError.
func ErrorKindOf(err error) ErrorKind {
	var pe *ProviderError
	if errors.As(err, &pe) {
		return pe.Kind
	}
	return ""
}

// Retryable reports whether the classified provider error is safe to retry.
// Non-provider errors are treated as non-retryable.
func Retryable(err error) bool {
	var pe *ProviderError
	if errors.As(err, &pe) {
		return pe.Retryable
	}
	return false
}

// StatusCodeOf returns the HTTP status code carried by a ProviderError, or 0.
func StatusCodeOf(err error) int {
	var pe *ProviderError
	if errors.As(err, &pe) {
		return pe.StatusCode
	}
	return 0
}

func providerError(provider, operation string, kind ErrorKind, message string, err error) *ProviderError {
	return &ProviderError{
		Provider:  provider,
		Operation: operation,
		Kind:      kind,
		Message:   message,
		Retryable: retryableKind(kind),
		Err:       err,
	}
}

func configError(provider, message string, err error) *ProviderError {
	return providerError(provider, "config", KindConfig, message, err)
}

func validationError(provider, operation, message string, err error) *ProviderError {
	return providerError(provider, operation, KindValidation, message, err)
}

func retryableKind(kind ErrorKind) bool {
	switch kind {
	case KindNetwork, KindTimeout, KindRateLimited, KindServer, KindDNSTemporary:
		return true
	default:
		return false
	}
}

func classifyWindowError(parent, requestCtx context.Context, err error) (ErrorKind, bool) {
	if parent != nil && parent.Err() == context.Canceled {
		return KindCanceled, false
	}
	if parent != nil && parent.Err() == context.DeadlineExceeded {
		return KindTimeout, true
	}
	if requestCtx != nil && requestCtx.Err() == context.Canceled {
		return KindCanceled, false
	}
	if requestCtx != nil && requestCtx.Err() == context.DeadlineExceeded {
		return KindTimeout, true
	}
	if errors.Is(err, context.Canceled) {
		return KindCanceled, false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return KindTimeout, true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return KindTimeout, true
	}
	return KindNetwork, true
}

func classifyDNSError(parent, requestCtx context.Context, err error) (ErrorKind, bool, error) {
	switch {
	case err == nil:
		return "", false, nil
	case parent != nil && parent.Err() == context.Canceled:
		return KindCanceled, false, parent.Err()
	case parent != nil && parent.Err() == context.DeadlineExceeded:
		return KindTimeout, true, parent.Err()
	case requestCtx != nil && requestCtx.Err() == context.Canceled:
		return KindCanceled, false, requestCtx.Err()
	case requestCtx != nil && requestCtx.Err() == context.DeadlineExceeded:
		return KindTimeout, true, requestCtx.Err()
	case errors.Is(err, ErrDNSNotFound):
		return KindDNSNotFound, false, err
	case errors.Is(err, ErrDNSTemporary):
		return KindDNSTemporary, true, err
	case errors.Is(err, ErrDNSCNAMEChainTooLong):
		return KindDNSCNAMEChainTooLong, false, err
	case errors.Is(err, ErrDNSCNAMELoop):
		return KindDNSCNAMELoop, false, err
	case errors.Is(err, context.Canceled):
		return KindCanceled, false, err
	case errors.Is(err, context.DeadlineExceeded):
		return KindTimeout, true, err
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		switch {
		case dnsErr.IsTimeout:
			return KindTimeout, true, err
		case dnsErr.IsTemporary:
			return KindDNSTemporary, true, err
		case dnsErr.IsNotFound:
			return KindDNSNotFound, false, err
		default:
			return KindNetwork, true, err
		}
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return KindTimeout, true, err
	}
	return KindNetwork, true, err
}

func classifyHTTPStatus(code int) (ErrorKind, bool) {
	switch {
	case code == 400 || code == 405 || code == 406 || code == 413 || code == 414 || code == 415 || code == 422:
		return KindValidation, false
	case code == 401 || code == 403:
		return KindAuth, false
	case code == 404:
		return KindNotFound, false
	case code == 408:
		return KindTimeout, true
	case code == 409:
		return KindConflict, false
	case code == 429:
		return KindRateLimited, true
	case code >= 400 && code < 500:
		return KindClient, false
	case code >= 500 && code < 600:
		return KindServer, true
	case code >= 300 && code < 400:
		return KindProtocol, false
	default:
		return KindProtocol, false
	}
}

func formatStatusMessage(code int) string {
	return fmt.Sprintf("unexpected HTTP status %d", code)
}

func statusMessageMaybeEmpty(code int) string {
	if code <= 0 {
		return ""
	}
	return formatStatusMessage(code)
}
