package providers

// Strict HTTP client for the optional tenant-domain registry reservation
// port. Contract:
//
//	POST <base>/v1/tenant-domains/actions
//	Content-Type: application/json
//	{"action":"reserve"|"verify"|"release","tenant_id":"...","owner_id":"...","host":"..."}
//
//	200..299 application/json
//	{"status":"reserved"|"verified"|"released","action":"...","host":"..."}
//
// Any non-2xx status, unknown field, missing field, mismatched action/status
// or host, or trailing JSON fails closed. No alternate envelope is guessed.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

var _ ceremony.TenantDomainRegistryPort = (*TenantDomainRegistry)(nil)

const (
	registryProvider         = "tenant_domain_registry"
	registryUserAgent        = "irovee-auth-providers/1"
	registryActionPath       = "/v1/tenant-domains/actions"
	maxRegistryResponseBytes = 64 << 10
	registryActionReserve    = "reserve"
	registryActionVerify     = "verify"
	registryActionRelease    = "release"
	registryStatusReserved   = "reserved"
	registryStatusVerified   = "verified"
	registryStatusReleased   = "released"
)

type registryRequest struct {
	Action   string `json:"action"`
	TenantID string `json:"tenant_id"`
	OwnerID  string `json:"owner_id"`
	Host     string `json:"host"`
}

type registryResponse struct {
	Action string `json:"action"`
	Host   string `json:"host"`
	Status string `json:"status"`
}

type TenantDomainRegistry struct {
	actionURL *url.URL
	token     string
	timeout   time.Duration
	client    *http.Client
	logger    *slog.Logger
}

func normalizeRegistryConfig(cfg TenantDomainRegistryConfig) (TenantDomainRegistryConfig, error) {
	baseURL := strings.TrimSpace(cfg.BaseURL)
	if baseURL == "" {
		return TenantDomainRegistryConfig{}, configError(registryProvider, "base URL is required", nil)
	}
	if strings.ContainsAny(baseURL, " \t\r\n") {
		return TenantDomainRegistryConfig{}, configError(registryProvider, "base URL is invalid", nil)
	}
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return TenantDomainRegistryConfig{}, configError(registryProvider, "base URL is invalid", err)
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil || parsed.Fragment != "" || parsed.RawQuery != "" {
		return TenantDomainRegistryConfig{}, configError(registryProvider, "base URL must be an absolute http(s) URL without credentials, query, or fragment", nil)
	}
	if tokenHasControlChars(cfg.Token) {
		return TenantDomainRegistryConfig{}, configError(registryProvider, "token is invalid", nil)
	}
	timeout, err := normalizeTimeout(cfg.Timeout, defaultRegistryTimeout, registryProvider)
	if err != nil {
		return TenantDomainRegistryConfig{}, err
	}
	cfg.BaseURL = baseURL
	cfg.Timeout = timeout
	return cfg, nil
}

// NewTenantDomainRegistry validates configuration and builds the client with
// no network activity.
func NewTenantDomainRegistry(cfg TenantDomainRegistryConfig) (*TenantDomainRegistry, error) {
	normalized, err := normalizeRegistryConfig(cfg)
	if err != nil {
		return nil, err
	}
	base, err := url.Parse(normalized.BaseURL)
	if err != nil {
		return nil, configError(registryProvider, "base URL is invalid", err)
	}
	actionURL := *base
	actionURL.Path = strings.TrimRight(base.Path, "/") + registryActionPath
	actionURL.RawPath = ""
	actionURL.RawQuery = ""
	actionURL.Fragment = ""
	actionURL.User = nil
	return &TenantDomainRegistry{
		actionURL: &actionURL,
		token:     normalized.Token,
		timeout:   normalized.Timeout,
		client:    newStrictHTTPClient(normalized.HTTPClient, normalized.Timeout),
		logger:    normalized.Logger,
	}, nil
}

func (r *TenantDomainRegistry) Reserve(ctx context.Context, tenantID, ownerID, host string) error {
	return r.call(ctx, registryActionReserve, tenantID, ownerID, host)
}

func (r *TenantDomainRegistry) MarkVerified(ctx context.Context, tenantID, ownerID, host string) error {
	return r.call(ctx, registryActionVerify, tenantID, ownerID, host)
}

func (r *TenantDomainRegistry) Release(ctx context.Context, tenantID, ownerID, host string) error {
	return r.call(ctx, registryActionRelease, tenantID, ownerID, host)
}

func expectedRegistryStatus(action string) string {
	switch action {
	case registryActionReserve:
		return registryStatusReserved
	case registryActionVerify:
		return registryStatusVerified
	case registryActionRelease:
		return registryStatusReleased
	default:
		return ""
	}
}

func normalizeRegistryIdentifier(operation, field, value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || len(trimmed) > 512 || tokenHasControlChars(trimmed) {
		return "", validationError(registryProvider, operation, field+" is invalid", nil)
	}
	return trimmed, nil
}

func normalizeRegistryHost(operation, value string) (string, error) {
	host := strings.ToLower(strings.TrimSpace(value))
	host = strings.TrimSuffix(host, ".")
	if host == "" || len(host) > 253 {
		return "", validationError(registryProvider, operation, "host is invalid", nil)
	}
	labels := strings.Split(host, ".")
	for _, label := range labels {
		if label == "" || len(label) > 63 || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return "", validationError(registryProvider, operation, "host is invalid", nil)
		}
		for _, ch := range label {
			if (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '-' {
				continue
			}
			return "", validationError(registryProvider, operation, "host is invalid", nil)
		}
	}
	return host, nil
}

func (r *TenantDomainRegistry) call(ctx context.Context, action, tenantID, ownerID, host string) error {
	op := actionOperation(action)
	if ctx == nil {
		ctx = context.Background()
	}
	tenantID, err := normalizeRegistryIdentifier(op, "tenant_id", tenantID)
	if err != nil {
		return err
	}
	ownerID, err = normalizeRegistryIdentifier(op, "owner_id", ownerID)
	if err != nil {
		return err
	}
	host, err = normalizeRegistryHost(op, host)
	if err != nil {
		return err
	}
	payload := registryRequest{Action: action, TenantID: tenantID, OwnerID: ownerID, Host: host}
	body, err := json.Marshal(payload)
	if err != nil {
		return providerError(registryProvider, op, KindProtocol, "encode registry request failed", err)
	}
	if err := checkContext(ctx, registryProvider, op); err != nil {
		return err
	}
	requestCtx, cancel := withRequestTimeout(ctx, r.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(requestCtx, http.MethodPost, r.actionURL.String(), bytes.NewReader(body))
	if err != nil {
		return providerError(registryProvider, op, KindProtocol, "build registry request failed", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", registryUserAgent)
	if r.token != "" {
		req.Header.Set("Authorization", "Bearer "+r.token)
	}
	req.ContentLength = int64(len(body))
	resp, err := r.client.Do(req)
	if err != nil {
		return transportError(ctx, requestCtx, registryProvider, op, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return httpStatusError(resp, ctx, requestCtx, registryProvider, op, r.logger)
	}
	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, maxRegistryResponseBytes+1))
	_ = resp.Body.Close()
	if readErr != nil {
		return transportError(ctx, requestCtx, registryProvider, op, readErr)
	}
	if len(raw) > maxRegistryResponseBytes {
		r.logMalformed(op, raw)
		return providerError(registryProvider, op, KindProtocol, "registry response is too large", nil)
	}
	var parsed registryResponse
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&parsed); err != nil {
		r.logMalformed(op, raw)
		return providerError(registryProvider, op, KindProtocol, "registry response is malformed", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		r.logMalformed(op, raw)
		return providerError(registryProvider, op, KindProtocol, "registry response has trailing JSON", err)
	}
	expectedStatus := expectedRegistryStatus(action)
	if parsed.Action != action || parsed.Status != expectedStatus || parsed.Host != host {
		r.logMalformed(op, raw)
		return providerError(registryProvider, op, KindProtocol, "registry response does not match request", errors.New("registry response mismatch"))
	}
	return nil
}

func actionOperation(action string) string {
	switch action {
	case registryActionReserve:
		return "Reserve"
	case registryActionVerify:
		return "MarkVerified"
	case registryActionRelease:
		return "Release"
	default:
		return "Call"
	}
}

func (r *TenantDomainRegistry) logMalformed(operation string, raw []byte) {
	logger := r.logger
	if logger == nil {
		logger = slog.Default()
	}
	if logger == nil {
		return
	}
	logger.Warn("tenant domain registry response rejected",
		"provider", registryProvider,
		"operation", operation,
		"body", truncateLogValue(string(raw), maxErrorBodyStored),
	)
}
