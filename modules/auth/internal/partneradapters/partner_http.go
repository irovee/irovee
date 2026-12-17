package partneradapters

// Strict HTTP participant client plumbing shared by the Billing and Site
// onboarding participants and the public signup gateway. Response decoding
// is fixed-shape (unknown fields rejected, exactly one JSON value, no
// envelope guessing), failures are classified, raw response snippets are
// bounded before logging/returning, and every call carries a bounded timeout.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	partnerDefaultHTTPTimeout = 10 * time.Second
	partnerDefaultMaxResponse = int64(1 << 20)
	partnerRawSnippetLimit    = 512
)

// PartnerParticipantErrorKind classifies participant client failures.
type PartnerParticipantErrorKind string

const (
	PartnerParticipantErrorConfig           PartnerParticipantErrorKind = "config"
	PartnerParticipantErrorContract         PartnerParticipantErrorKind = "contract"
	PartnerParticipantErrorTransport        PartnerParticipantErrorKind = "transport"
	PartnerParticipantErrorTimeout          PartnerParticipantErrorKind = "timeout"
	PartnerParticipantErrorCanceled         PartnerParticipantErrorKind = "canceled"
	PartnerParticipantErrorHTTPStatus       PartnerParticipantErrorKind = "http_status"
	PartnerParticipantErrorDecode           PartnerParticipantErrorKind = "decode"
	PartnerParticipantErrorResponseTooLarge PartnerParticipantErrorKind = "response_too_large"
	PartnerParticipantErrorAuth             PartnerParticipantErrorKind = "auth"
)

// PartnerParticipantError is the classified error returned by participant
// clients. RawResponse is bounded and safe to log.
type PartnerParticipantError struct {
	Participant string
	Operation   string
	Kind        PartnerParticipantErrorKind
	StatusCode  int
	RawResponse string
	Err         error
}

func (e *PartnerParticipantError) Error() string {
	if e == nil {
		return "partner participant error"
	}
	parts := []string{fmt.Sprintf("%s %s failed (%s)", e.Participant, e.Operation, e.Kind)}
	if e.StatusCode != 0 {
		parts = append(parts, fmt.Sprintf("status=%d", e.StatusCode))
	}
	if e.RawResponse != "" {
		parts = append(parts, "raw="+e.RawResponse)
	}
	if e.Err != nil {
		parts = append(parts, e.Err.Error())
	}
	return strings.Join(parts, ": ")
}

// Unwrap returns the underlying cause.
func (e *PartnerParticipantError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// PartnerParticipantErrorKindOf reports the classification of err, or empty
// when err is not a participant error.
func PartnerParticipantErrorKindOf(err error) PartnerParticipantErrorKind {
	var participantErr *PartnerParticipantError
	if errors.As(err, &participantErr) && participantErr != nil {
		return participantErr.Kind
	}
	return ""
}

// PartnerBearerTokenProvider supplies a bearer token for participant calls.
type PartnerBearerTokenProvider interface {
	PartnerBearerToken(ctx context.Context, audience string, scopes []string) (string, error)
}

// PartnerBearerTokenFunc adapts a function to PartnerBearerTokenProvider.
type PartnerBearerTokenFunc func(ctx context.Context, audience string, scopes []string) (string, error)

// PartnerBearerToken implements PartnerBearerTokenProvider.
func (fn PartnerBearerTokenFunc) PartnerBearerToken(ctx context.Context, audience string, scopes []string) (string, error) {
	if fn == nil {
		return "", errors.New("partner bearer token provider is not configured")
	}
	return fn(ctx, audience, scopes)
}

// PartnerHTTPClientConfig configures a strict participant HTTP client.
type PartnerHTTPClientConfig struct {
	BaseURL          string
	HTTPClient       *http.Client
	Timeout          time.Duration
	MaxResponseBytes int64
	Audience         string
	BearerToken      string
	TokenProvider    PartnerBearerTokenProvider
	Logger           func(format string, args ...any)
}

type partnerHTTPTransport struct {
	participant string
	baseURL     string
	client      *http.Client
	timeout     time.Duration
	maxResponse int64
	audience    string
	bearer      string
	tokens      PartnerBearerTokenProvider
	logfn       func(format string, args ...any)
}

func newPartnerHTTPTransport(participant string, cfg PartnerHTTPClientConfig) (*partnerHTTPTransport, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		return nil, &PartnerParticipantError{
			Participant: participant, Operation: "configure", Kind: PartnerParticipantErrorConfig,
			Err: errors.New("base URL is required"),
		}
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, &PartnerParticipantError{
			Participant: participant, Operation: "configure", Kind: PartnerParticipantErrorConfig,
			Err: errors.New("base URL must be an absolute http(s) URL"),
		}
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = partnerDefaultHTTPTimeout
	}
	maxResponse := cfg.MaxResponseBytes
	if maxResponse <= 0 {
		maxResponse = partnerDefaultMaxResponse
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}
	return &partnerHTTPTransport{
		participant: participant, baseURL: baseURL, client: client,
		timeout: timeout, maxResponse: maxResponse,
		audience: strings.TrimSpace(cfg.Audience),
		bearer:   strings.TrimSpace(cfg.BearerToken),
		tokens:   cfg.TokenProvider,
		logfn:    cfg.Logger,
	}, nil
}

type partnerCall struct {
	method  string
	path    string
	headers map[string]string
	body    any
	scopes  []string
}

func (t *partnerHTTPTransport) doStrict(ctx context.Context, operation string, call partnerCall, out any) error {
	callCtx := ctx
	var cancel context.CancelFunc
	if t.timeout > 0 {
		callCtx, cancel = context.WithTimeout(ctx, t.timeout)
		defer cancel()
	}
	var bodyReader io.Reader
	if call.body != nil {
		raw, err := json.Marshal(call.body)
		if err != nil {
			return &PartnerParticipantError{
				Participant: t.participant, Operation: operation, Kind: PartnerParticipantErrorContract,
				Err: fmt.Errorf("encode request: %w", err),
			}
		}
		bodyReader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(callCtx, call.method, t.baseURL+call.path, bodyReader)
	if err != nil {
		return &PartnerParticipantError{
			Participant: t.participant, Operation: operation, Kind: PartnerParticipantErrorConfig, Err: err,
		}
	}
	req.Header.Set("Accept", "application/json")
	if call.body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for key, value := range call.headers {
		if strings.TrimSpace(value) != "" {
			req.Header.Set(key, value)
		}
	}
	if err := t.authorize(callCtx, operation, req, call.scopes); err != nil {
		return err
	}
	resp, err := t.client.Do(req)
	if err != nil {
		kind := PartnerParticipantErrorTransport
		if errors.Is(err, context.DeadlineExceeded) {
			kind = PartnerParticipantErrorTimeout
		} else if errors.Is(err, context.Canceled) {
			kind = PartnerParticipantErrorCanceled
		} else {
			var netErr net.Error
			if errors.As(err, &netErr) && netErr.Timeout() {
				kind = PartnerParticipantErrorTimeout
			}
		}
		t.logf("%s %s %s: %v", t.participant, operation, kind, err)
		return &PartnerParticipantError{
			Participant: t.participant, Operation: operation, Kind: kind, Err: err,
		}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, t.maxResponse+1))
	if err != nil {
		t.logf("%s %s read response failed: %v", t.participant, operation, err)
		return &PartnerParticipantError{
			Participant: t.participant, Operation: operation, Kind: PartnerParticipantErrorTransport, Err: err,
		}
	}
	snippet := truncatePartnerRaw(raw)
	if int64(len(raw)) > t.maxResponse {
		t.logf("%s %s response too large raw=%s", t.participant, operation, snippet)
		return &PartnerParticipantError{
			Participant: t.participant, Operation: operation, Kind: PartnerParticipantErrorResponseTooLarge,
			StatusCode:  resp.StatusCode,
			RawResponse: snippet,
			Err:         fmt.Errorf("response exceeds %d bytes", t.maxResponse),
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		t.logf("%s %s HTTP %d raw=%s", t.participant, operation, resp.StatusCode, snippet)
		return &PartnerParticipantError{
			Participant: t.participant, Operation: operation, Kind: PartnerParticipantErrorHTTPStatus,
			StatusCode: resp.StatusCode, RawResponse: snippet,
			Err: fmt.Errorf("unexpected HTTP status %d", resp.StatusCode),
		}
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		t.logf("%s %s decode failed raw=%s", t.participant, operation, snippet)
		return &PartnerParticipantError{
			Participant: t.participant, Operation: operation, Kind: PartnerParticipantErrorDecode,
			StatusCode: resp.StatusCode, RawResponse: snippet,
			Err: fmt.Errorf("decode strict response: %w", err),
		}
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		t.logf("%s %s trailing JSON raw=%s", t.participant, operation, snippet)
		return &PartnerParticipantError{
			Participant: t.participant, Operation: operation, Kind: PartnerParticipantErrorDecode,
			StatusCode: resp.StatusCode, RawResponse: snippet,
			Err: errors.New("trailing JSON after response object"),
		}
	}
	return nil
}

func (t *partnerHTTPTransport) authorize(ctx context.Context, operation string, req *http.Request, scopes []string) error {
	token := t.bearer
	if t.tokens != nil {
		acquired, err := t.tokens.PartnerBearerToken(ctx, t.audience, scopes)
		if err != nil {
			return &PartnerParticipantError{
				Participant: t.participant, Operation: operation, Kind: PartnerParticipantErrorAuth,
				Err: fmt.Errorf("acquire bearer token: %w", err),
			}
		}
		token = strings.TrimSpace(acquired)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return nil
}

func (t *partnerHTTPTransport) logf(format string, args ...any) {
	if t != nil && t.logfn != nil {
		t.logfn(format, args...)
	}
}

func truncatePartnerRaw(raw []byte) string {
	value := strings.TrimSpace(string(raw))
	if len(value) <= partnerRawSnippetLimit {
		return value
	}
	return value[:partnerRawSnippetLimit] + " [truncated]"
}

func participantContractError(participant, operation string, err error) error {
	return &PartnerParticipantError{
		Participant: participant, Operation: operation, Kind: PartnerParticipantErrorContract, Err: err,
	}
}
