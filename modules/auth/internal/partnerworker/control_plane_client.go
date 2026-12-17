package partnerworker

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

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/internal/partneradapters"
)

const (
	partnerControlPlanePath     = "/v1/internal/partner-onboardings/"
	partnerControlPlaneScope    = "auth.partner_onboarding.execute"
	partnerControlPlaneAudience = "auth-api"
	controlPlaneDefaultTimeout  = 10 * time.Second
	controlPlaneMaxResponse     = int64(1 << 20)
	controlPlaneRawLimit        = 512
)

// WithExpectedVersion attaches the optimistic onboarding run version to the
// context so the strict Auth control-plane HTTP client can include the
// expected_version field on the existing internal endpoint. The ceremony
// PartnerControlPlaneProvisionRequest port intentionally does not carry a
// version; the service already validates it, while the HTTP adapter still
// needs the exact wire contract when it is used as a remote provisioner.
func WithExpectedVersion(ctx context.Context, version int) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, expectedVersionKey{}, version)
}

func expectedVersionFromContext(ctx context.Context) int {
	if ctx == nil {
		return 0
	}
	if value, ok := ctx.Value(expectedVersionKey{}).(int); ok && value > 0 {
		return value
	}
	return 0
}

type expectedVersionKey struct{}

// ControlPlaneHTTPClientConfig configures the strict HTTP implementation of
// ceremony.PartnerControlPlaneProvisioner. BaseURL is the Auth API origin;
// the client calls POST {BaseURL}/v1/internal/partner-onboardings/{id}/control-plane
// with the exact fixed request/response shape used by the pilot Auth API.
type ControlPlaneHTTPClientConfig struct {
	BaseURL          string
	HTTPClient       *http.Client
	Timeout          time.Duration
	MaxResponseBytes int64
	BearerToken      string
	TokenProvider    partneradapters.PartnerBearerTokenProvider
	Audience         string
	Logger           func(format string, args ...any)
}

// ControlPlaneHTTPClient is a local strict HTTP client matching the existing
// fixed internal control-plane wire shape. partneradapters does not yet export
// a control-plane client, so this package owns the strict parsing (unknown
// fields rejected, exactly one JSON value, bounded raw snippets, classified
// partneradapters.PartnerParticipantError failures, no network at
// construction).
type ControlPlaneHTTPClient struct {
	baseURL     string
	client      *http.Client
	timeout     time.Duration
	maxResponse int64
	bearer      string
	tokens      partneradapters.PartnerBearerTokenProvider
	audience    string
	logfn       func(format string, args ...any)
}

// NewControlPlaneHTTPClient validates configuration and builds the strict
// client without any network or token call.
func NewControlPlaneHTTPClient(cfg ControlPlaneHTTPClientConfig) (*ControlPlaneHTTPClient, error) {
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" {
		return nil, controlPlaneErr("configure", partneradapters.PartnerParticipantErrorConfig, 0, "", errors.New("base URL is required"))
	}
	parsed, err := url.Parse(base)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, controlPlaneErr("configure", partneradapters.PartnerParticipantErrorConfig, 0, "", errors.New("base URL must be an absolute http(s) URL"))
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = controlPlaneDefaultTimeout
	}
	maxResponse := cfg.MaxResponseBytes
	if maxResponse <= 0 {
		maxResponse = controlPlaneMaxResponse
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}
	audience := strings.TrimSpace(cfg.Audience)
	if audience == "" {
		audience = partnerControlPlaneAudience
	}
	return &ControlPlaneHTTPClient{
		baseURL: base, client: client, timeout: timeout, maxResponse: maxResponse,
		bearer: strings.TrimSpace(cfg.BearerToken), tokens: cfg.TokenProvider,
		audience: audience, logfn: cfg.Logger,
	}, nil
}

// ProvisionPartnerControlPlane calls the fixed internal Auth control-plane
// endpoint with the exact onboarding ref/digest and expected version carried
// in context.
func (c *ControlPlaneHTTPClient) ProvisionPartnerControlPlane(ctx context.Context, req ceremony.PartnerControlPlaneProvisionRequest) (ceremony.PartnerControlPlaneReceipt, error) {
	var out ceremony.PartnerControlPlaneReceipt
	if c == nil {
		return out, controlPlaneErr("provision", partneradapters.PartnerParticipantErrorConfig, 0, "", errors.New("client is not configured"))
	}
	if strings.TrimSpace(req.OnboardingRef) == "" || !isSHA256Hex(req.OnboardingDigest) ||
		strings.TrimSpace(req.PartnerRef) == "" || strings.TrimSpace(req.PartnerSlug) == "" ||
		strings.TrimSpace(req.PartnerName) == "" || strings.TrimSpace(req.AdminName) == "" ||
		strings.TrimSpace(req.AdminEmail) == "" || strings.TrimSpace(req.BaseDomain) == "" {
		return out, controlPlaneErr("provision", partneradapters.PartnerParticipantErrorContract, 0, "", errors.New("control-plane provisioning request is incomplete"))
	}
	expectedVersion := expectedVersionFromContext(ctx)
	if expectedVersion < 1 {
		return out, controlPlaneErr("provision", partneradapters.PartnerParticipantErrorContract, 0, "", errors.New("expected_version context is required"))
	}
	idempotencyKey := strings.TrimSpace(req.IdempotencyKey)
	if idempotencyKey == "" {
		idempotencyKey = "partner-control-plane:" + req.OnboardingRef + ":" + strings.ToLower(req.OnboardingDigest)
	}
	callCtx := ctx
	var cancel context.CancelFunc
	if c.timeout > 0 {
		callCtx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}
	payload, err := json.Marshal(struct {
		ExpectedVersion int `json:"expected_version"`
	}{ExpectedVersion: expectedVersion})
	if err != nil {
		return out, controlPlaneErr("provision", partneradapters.PartnerParticipantErrorContract, 0, "", fmt.Errorf("encode request: %w", err))
	}
	endpoint := c.baseURL + partnerControlPlanePath + url.PathEscape(strings.TrimSpace(req.OnboardingRef)) + "/control-plane"
	httpReq, err := http.NewRequestWithContext(callCtx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return out, controlPlaneErr("provision", partneradapters.PartnerParticipantErrorConfig, 0, "", err)
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Idempotency-Key", idempotencyKey)
	if token, tokenErr := c.bearerToken(callCtx); tokenErr != nil {
		return out, tokenErr
	} else if token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.client.Do(httpReq)
	if err != nil {
		kind := partneradapters.PartnerParticipantErrorTransport
		if errors.Is(err, context.DeadlineExceeded) {
			kind = partneradapters.PartnerParticipantErrorTimeout
		} else if errors.Is(err, context.Canceled) {
			kind = partneradapters.PartnerParticipantErrorCanceled
		} else {
			var netErr net.Error
			if errors.As(err, &netErr) && netErr.Timeout() {
				kind = partneradapters.PartnerParticipantErrorTimeout
			}
		}
		c.logf("control-plane provision %s: %v", kind, err)
		return out, controlPlaneErr("provision", kind, 0, "", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, c.maxResponse+1))
	if err != nil {
		return out, controlPlaneErr("provision", partneradapters.PartnerParticipantErrorTransport, 0, "", err)
	}
	snippet := truncateRaw(raw)
	if int64(len(raw)) > c.maxResponse {
		return out, controlPlaneErr("provision", partneradapters.PartnerParticipantErrorResponseTooLarge, resp.StatusCode, snippet, fmt.Errorf("response exceeds %d bytes", c.maxResponse))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return out, controlPlaneErr("provision", partneradapters.PartnerParticipantErrorHTTPStatus, resp.StatusCode, snippet, fmt.Errorf("unexpected HTTP status %d", resp.StatusCode))
	}
	var body controlPlaneResponse
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		c.logf("control-plane provision decode failed raw=%s", snippet)
		return out, controlPlaneErr("provision", partneradapters.PartnerParticipantErrorDecode, resp.StatusCode, snippet, fmt.Errorf("decode strict response: %w", err))
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return out, controlPlaneErr("provision", partneradapters.PartnerParticipantErrorDecode, resp.StatusCode, snippet, errors.New("trailing JSON after response object"))
	}
	applicationID := strings.TrimSpace(body.ApplicationID)
	appIDAlias := strings.TrimSpace(body.AppID)
	if applicationID != "" && appIDAlias != "" && !strings.EqualFold(applicationID, appIDAlias) {
		return out, controlPlaneErr("provision", partneradapters.PartnerParticipantErrorContract, resp.StatusCode, snippet, errors.New("control-plane response application id aliases disagree"))
	}
	if applicationID == "" {
		applicationID = appIDAlias
	}
	if strings.TrimSpace(body.OnboardingRef) != strings.TrimSpace(req.OnboardingRef) ||
		!strings.EqualFold(strings.TrimSpace(body.OnboardingDigest), strings.TrimSpace(req.OnboardingDigest)) ||
		applicationID == "" || strings.TrimSpace(body.Status) == "" {
		return out, controlPlaneErr("provision", partneradapters.PartnerParticipantErrorContract, resp.StatusCode, snippet, errors.New("control-plane receipt does not match the pinned onboarding request"))
	}
	out = ceremony.PartnerControlPlaneReceipt{
		OnboardingRef: strings.TrimSpace(body.OnboardingRef), OnboardingDigest: strings.TrimSpace(body.OnboardingDigest),
		ApplicationID: applicationID, OAuthClientID: strings.TrimSpace(body.OAuthClientID),
		ERPHostname: strings.TrimSpace(body.ERPHostname), AdminHostname: strings.TrimSpace(body.AdminHostname),
		Status: strings.TrimSpace(body.Status),
	}
	return out, nil
}

type controlPlaneResponse struct {
	OnboardingRef    string `json:"onboarding_ref"`
	OnboardingDigest string `json:"onboarding_digest"`
	ApplicationID    string `json:"application_id"`
	AppID            string `json:"app_id"`
	OAuthClientID    string `json:"oauth_client_id"`
	ERPHostname      string `json:"erp_hostname"`
	AdminHostname    string `json:"admin_hostname"`
	Status           string `json:"status"`
}

func (c *ControlPlaneHTTPClient) bearerToken(ctx context.Context) (string, error) {
	token := c.bearer
	if c.tokens != nil {
		acquired, err := c.tokens.PartnerBearerToken(ctx, c.audience, []string{partnerControlPlaneScope})
		if err != nil {
			return "", controlPlaneErr("provision", partneradapters.PartnerParticipantErrorAuth, 0, "", fmt.Errorf("acquire bearer token: %w", err))
		}
		token = strings.TrimSpace(acquired)
	}
	return token, nil
}

func (c *ControlPlaneHTTPClient) logf(format string, args ...any) {
	if c != nil && c.logfn != nil {
		c.logfn(format, args...)
	}
}

func controlPlaneErr(operation string, kind partneradapters.PartnerParticipantErrorKind, status int, raw string, err error) error {
	return &partneradapters.PartnerParticipantError{
		Participant: "auth-partner-control-plane", Operation: operation, Kind: kind,
		StatusCode: status, RawResponse: raw, Err: err,
	}
}

func truncateRaw(raw []byte) string {
	value := strings.TrimSpace(string(raw))
	if len(value) <= controlPlaneRawLimit {
		return value
	}
	return value[:controlPlaneRawLimit] + " [truncated]"
}

func isSHA256Hex(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	if len(value) != 64 {
		return false
	}
	for _, c := range value {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

var _ ceremony.PartnerControlPlaneProvisioner = (*ControlPlaneHTTPClient)(nil)
