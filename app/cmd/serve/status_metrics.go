package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	authmod "github.com/irovee/irovee/modules/auth"
)

const (
	// envStatusMetricsEnabled explicitly toggles the opt-in status metrics
	// endpoint. It defaults to true when a token is configured and false when
	// neither key is set. Explicit false disables the endpoint even when a
	// token is present. Malformed values fail closed.
	envStatusMetricsEnabled = "IROVEE_STATUS_METRICS_ENABLED"
	// envStatusMetricsToken is the bearer/header token required to read the
	// status metrics endpoint. A token alone enables the endpoint.
	envStatusMetricsToken = "IROVEE_STATUS_METRICS_TOKEN"
	// statusMetricsPath is the exact opt-in metrics snapshot path.
	statusMetricsPath = "/status/metrics"
)

// statusMetricsConfig is the resolved status metrics endpoint configuration.
// Token holds a secret and must never be logged or included in snapshots.
type statusMetricsConfig struct {
	Enabled bool
	Token   string
}

// statusMetricsSummary is the redacted config-check summary (no token value).
type statusMetricsSummary struct {
	Enabled         bool
	TokenConfigured bool
}

func resolveStatusMetricsConfig(file map[string]string, lookup func(string) (string, bool)) (statusMetricsConfig, error) {
	var cfg statusMetricsConfig
	token := checkSetting(file, lookup, envStatusMetricsToken, "status_metrics_token")
	if err := validateStatusMetricsToken(token); err != nil {
		return statusMetricsConfig{}, err
	}
	cfg.Token = token

	enabledRaw := checkSetting(file, lookup, envStatusMetricsEnabled, "status_metrics_enabled")
	if enabledRaw != "" {
		parsed, err := strconv.ParseBool(strings.ToLower(enabledRaw))
		if err != nil {
			return statusMetricsConfig{}, fmt.Errorf("status metrics config: %s must be a boolean (got %q)", envStatusMetricsEnabled, enabledRaw)
		}
		cfg.Enabled = parsed
	} else {
		cfg.Enabled = token != ""
	}
	if cfg.Enabled && token == "" {
		return statusMetricsConfig{}, fmt.Errorf("status metrics config: %s requires %s (or irovee.conf status_metrics_token)", envStatusMetricsEnabled, envStatusMetricsToken)
	}
	return cfg, nil
}

func validateStatusMetricsToken(token string) error {
	if token == "" {
		return nil
	}
	if len(token) > 4096 {
		return fmt.Errorf("status metrics config: token must be at most 4096 characters")
	}
	for i := 0; i < len(token); i++ {
		b := token[i]
		if b < 0x21 || b > 0x7e {
			return fmt.Errorf("status metrics config: token must contain only printable non-space ASCII characters")
		}
	}
	return nil
}

type statusHTTPRouteMetric struct {
	Method          string `json:"method"`
	Path            string `json:"path"`
	Status          int    `json:"status"`
	Count           uint64 `json:"count"`
	DurationMsTotal int64  `json:"duration_ms_total"`
	DurationMsMax   int64  `json:"duration_ms_max"`
	Bytes           uint64 `json:"bytes"`
}

type statusHTTPMetricsSnapshot struct {
	TotalRequests   uint64                  `json:"total_requests"`
	TotalErrors     uint64                  `json:"total_errors"`
	DurationMsTotal int64                   `json:"duration_ms_total"`
	DurationMsMax   int64                   `json:"duration_ms_max"`
	Routes          []statusHTTPRouteMetric `json:"routes"`
}

type statusMetricsSnapshot struct {
	HTTP      statusHTTPMetricsSnapshot              `json:"http"`
	RateLimit authmod.PublicRateLimitMetricsSnapshot `json:"rate_limit"`
}

// snapshotHTTPMetrics returns the zero HTTP observability snapshot for the OSS
// serving binary, which does not wrap requests in the EE observability chain.
// The shape matches cmd/ee so dashboards parse both binaries identically.
func snapshotHTTPMetrics() statusHTTPMetricsSnapshot {
	return statusHTTPMetricsSnapshot{Routes: []statusHTTPRouteMetric{}}
}

func snapshotRateLimitMetrics(metrics *authmod.PublicRateLimitMetrics) authmod.PublicRateLimitMetricsSnapshot {
	var snap authmod.PublicRateLimitMetricsSnapshot
	if metrics != nil {
		snap = metrics.Snapshot()
	}
	if snap.Routes == nil {
		snap.Routes = map[string]authmod.PublicRateLimitRouteCounters{}
	}
	return snap
}

func buildStatusMetricsSnapshot(rateMetrics *authmod.PublicRateLimitMetrics) statusMetricsSnapshot {
	return statusMetricsSnapshot{
		HTTP:      snapshotHTTPMetrics(),
		RateLimit: snapshotRateLimitMetrics(rateMetrics),
	}
}

func statusMetricsTokenMatches(candidate, token string) bool {
	if candidate == "" || token == "" {
		return false
	}
	got := sha256.Sum256([]byte(candidate))
	want := sha256.Sum256([]byte(token))
	return subtle.ConstantTimeCompare(got[:], want[:]) == 1
}

func statusMetricsAuthorized(r *http.Request, token string) bool {
	if r == nil || token == "" {
		return false
	}
	var authorized int
	if raw := r.Header.Get("Authorization"); raw != "" {
		if len(raw) >= 7 && strings.EqualFold(raw[:7], "Bearer ") {
			if statusMetricsTokenMatches(strings.TrimSpace(raw[7:]), token) {
				authorized = 1
			}
		}
	}
	if raw := r.Header.Get("X-Metrics-Token"); raw != "" {
		if statusMetricsTokenMatches(strings.TrimSpace(raw), token) {
			authorized = 1
		}
	}
	return authorized == 1
}

func writeStatusMetricsJSON(w io.Writer, snap statusMetricsSnapshot) error {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(snap); err != nil {
		return err
	}
	_, err := w.Write(buf.Bytes())
	return err
}

func writeStatusMetricsText(w io.Writer, snap statusMetricsSnapshot, rateMetrics *authmod.PublicRateLimitMetrics) error {
	var buf bytes.Buffer
	if rateMetrics != nil {
		if err := rateMetrics.ExportText(&buf); err != nil {
			return err
		}
	} else {
		buf.WriteString("auth_rate_limit_requests_total 0\n")
		buf.WriteString("auth_rate_limit_limited_total 0\n")
		buf.WriteString("auth_rate_limit_errors_total 0\n")
	}
	fmt.Fprintf(&buf, "http_requests_total %d\n", snap.HTTP.TotalRequests)
	fmt.Fprintf(&buf, "http_errors_total %d\n", snap.HTTP.TotalErrors)
	fmt.Fprintf(&buf, "http_request_duration_ms_total %d\n", snap.HTTP.DurationMsTotal)
	fmt.Fprintf(&buf, "http_request_duration_ms_max %d\n", snap.HTTP.DurationMsMax)
	_, err := w.Write(buf.Bytes())
	return err
}

// statusMetricsMiddleware intercepts the exact opt-in /status/metrics path
// when enabled and authorized. Disabled configs return next untouched so the
// endpoint is not exposed. Missing/invalid credentials return 404 to avoid
// leaking endpoint existence; query-string tokens are never accepted.
func statusMetricsMiddleware(
	next http.Handler,
	cfg statusMetricsConfig,
	rateMetrics *authmod.PublicRateLimitMetrics,
) http.Handler {
	if !cfg.Enabled || cfg.Token == "" {
		return next
	}
	if next == nil {
		next = http.NotFoundHandler()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != statusMetricsPath {
			next.ServeHTTP(w, r)
			return
		}
		if !statusMetricsAuthorized(r, cfg.Token) {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		snap := buildStatusMetricsSnapshot(rateMetrics)
		accept := strings.ToLower(r.Header.Get("Accept"))
		if strings.Contains(accept, "text/plain") && !strings.Contains(accept, "application/json") {
			var buf bytes.Buffer
			if err := writeStatusMetricsText(&buf, snap, rateMetrics); err != nil {
				http.Error(w, "metrics unavailable", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(buf.Bytes())
			return
		}
		var buf bytes.Buffer
		if err := writeStatusMetricsJSON(&buf, snap); err != nil {
			http.Error(w, "metrics unavailable", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())
	})
}
