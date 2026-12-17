package providers

// Strict HTTP branding visual projection publisher. Request shape is fixed
// (exact JSON keys below), redirects are not followed, failures are classified
// by status, and non-2xx response bodies are logged truncated. Success never
// guesses an envelope from the response body.

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

var _ ceremony.BrandingPublisher = (*BrandingPublisher)(nil)

const (
	publisherProvider  = "branding_publisher"
	publisherUserAgent = "irovee-auth-providers/1"
)

// visualProjectionRequest is the fixed JSON request body sent to the
// site-projection webhook. Every key is always present.
type visualProjectionRequest struct {
	Event          string `json:"event"`
	TenantID       string `json:"tenant_id"`
	ScopeType      string `json:"scope_type"`
	SourceScope    string `json:"source_scope"`
	Version        int64  `json:"version"`
	CompanyName    string `json:"company_name"`
	PrimaryColor   string `json:"primary_color"`
	SecondaryColor string `json:"secondary_color"`
	AccentColor    string `json:"accent_color"`
	LogoLightURL   string `json:"logo_light_url"`
	LogoDarkURL    string `json:"logo_dark_url"`
	FaviconURL     string `json:"favicon_url"`
}

type BrandingPublisher struct {
	endpoint *url.URL
	token    string
	timeout  time.Duration
	client   *http.Client
	logger   *slog.Logger
}

func normalizePublisherConfig(cfg BrandingPublisherConfig) (BrandingPublisherConfig, error) {
	endpoint := strings.TrimSpace(cfg.Endpoint)
	if endpoint == "" {
		return BrandingPublisherConfig{}, configError(publisherProvider, "endpoint is required", nil)
	}
	if strings.ContainsAny(endpoint, " \t\r\n") {
		return BrandingPublisherConfig{}, configError(publisherProvider, "endpoint is invalid", nil)
	}
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return BrandingPublisherConfig{}, configError(publisherProvider, "endpoint is invalid", err)
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil || parsed.Fragment != "" {
		return BrandingPublisherConfig{}, configError(publisherProvider, "endpoint must be an absolute http(s) URL without credentials or fragment", nil)
	}
	if tokenHasControlChars(cfg.Token) {
		return BrandingPublisherConfig{}, configError(publisherProvider, "token is invalid", nil)
	}
	timeout, err := normalizeTimeout(cfg.Timeout, defaultPublisherTimeout, publisherProvider)
	if err != nil {
		return BrandingPublisherConfig{}, err
	}
	cfg.Endpoint = endpoint
	cfg.Timeout = timeout
	return cfg, nil
}

// NewBrandingPublisher validates configuration and builds the publisher
// without network activity.
func NewBrandingPublisher(cfg BrandingPublisherConfig) (*BrandingPublisher, error) {
	normalized, err := normalizePublisherConfig(cfg)
	if err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(normalized.Endpoint)
	if err != nil {
		return nil, configError(publisherProvider, "endpoint is invalid", err)
	}
	return &BrandingPublisher{
		endpoint: endpoint,
		token:    normalized.Token,
		timeout:  normalized.Timeout,
		client:   newStrictHTTPClient(normalized.HTTPClient, normalized.Timeout),
		logger:   normalized.Logger,
	}, nil
}

func (p *BrandingPublisher) PublishVisual(ctx context.Context, profile ceremony.BrandingProfile) error {
	const op = "PublishVisual"
	if ctx == nil {
		ctx = context.Background()
	}
	tenantID := strings.TrimSpace(profile.ScopeRef)
	if tenantID == "" {
		return validationError(publisherProvider, op, "profile tenant scope ref is required", nil)
	}
	if tokenHasControlChars(tenantID) {
		return validationError(publisherProvider, op, "profile tenant scope ref is invalid", nil)
	}
	payload := visualProjectionRequest{
		Event:          "branding.visual.updated",
		TenantID:       tenantID,
		ScopeType:      strings.TrimSpace(profile.ScopeType),
		SourceScope:    strings.TrimSpace(profile.SourceScope),
		Version:        profile.Version,
		CompanyName:    profile.CompanyName,
		PrimaryColor:   profile.PrimaryColor,
		SecondaryColor: profile.SecondaryColor,
		AccentColor:    profile.AccentColor,
		LogoLightURL:   profile.LogoLightURL,
		LogoDarkURL:    profile.LogoDarkURL,
		FaviconURL:     profile.FaviconURL,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return providerError(publisherProvider, op, KindProtocol, "encode projection request failed", err)
	}
	if err := checkContext(ctx, publisherProvider, op); err != nil {
		return err
	}
	requestCtx, cancel := withRequestTimeout(ctx, p.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(requestCtx, http.MethodPost, p.endpoint.String(), bytes.NewReader(body))
	if err != nil {
		return providerError(publisherProvider, op, KindProtocol, "build projection request failed", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", publisherUserAgent)
	if p.token != "" {
		req.Header.Set("Authorization", "Bearer "+p.token)
	}
	req.ContentLength = int64(len(body))
	resp, err := p.client.Do(req)
	if err != nil {
		return transportError(ctx, requestCtx, publisherProvider, op, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return httpStatusError(resp, ctx, requestCtx, publisherProvider, op, p.logger)
	}
	drainAndClose(resp.Body)
	return nil
}
