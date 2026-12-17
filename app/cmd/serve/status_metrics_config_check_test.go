package main

import (
	"bytes"
	"strings"
	"testing"
)

const testServeConfigCheckMetricsToken = "config-check-serve-metrics-secret-token"

func TestServeConfigCheckStatusMetricsValidAndRedacted(t *testing.T) {
	base := serveConfigCheckValidEnv()

	env := copyServeStatusMetricsEnv(base)
	env[envStatusMetricsToken] = testServeConfigCheckMetricsToken
	report := validateConfig(map[string]string{}, serveConfigCheckLookup(env))
	if report.hasErrors() {
		t.Fatalf("token-only config errors: %+v", report.Errors)
	}
	if !report.Summary.StatusMetrics.Enabled || !report.Summary.StatusMetrics.TokenConfigured {
		t.Fatalf("token-only summary = %+v", report.Summary.StatusMetrics)
	}
	var out bytes.Buffer
	writeConfigReport(&out, report)
	text := out.String()
	for _, needle := range []string{"status_metrics:", "enabled: true", "token_configured: true"} {
		if !strings.Contains(text, needle) {
			t.Fatalf("report missing %q:\n%s", needle, text)
		}
	}
	if strings.Contains(text, testServeConfigCheckMetricsToken) {
		t.Fatalf("config report leaked status metrics token:\n%s", text)
	}

	env = copyServeStatusMetricsEnv(base)
	env[envStatusMetricsEnabled] = "true"
	env[envStatusMetricsToken] = testServeConfigCheckMetricsToken
	report = validateConfig(map[string]string{}, serveConfigCheckLookup(env))
	if report.hasErrors() || !report.Summary.StatusMetrics.Enabled {
		t.Fatalf("enabled+token report errors=%+v summary=%+v", report.Errors, report.Summary.StatusMetrics)
	}

	env = copyServeStatusMetricsEnv(base)
	env[envStatusMetricsEnabled] = "false"
	env[envStatusMetricsToken] = testServeConfigCheckMetricsToken
	report = validateConfig(map[string]string{}, serveConfigCheckLookup(env))
	if report.hasErrors() || report.Summary.StatusMetrics.Enabled || !report.Summary.StatusMetrics.TokenConfigured {
		t.Fatalf("disabled report errors=%+v summary=%+v", report.Errors, report.Summary.StatusMetrics)
	}

	file := map[string]string{
		"status_metrics_enabled": "true",
		"status_metrics_token":   "file-serve-metrics-secret-token",
	}
	report = validateConfig(file, serveConfigCheckLookup(base))
	if report.hasErrors() || !report.Summary.StatusMetrics.Enabled || !report.Summary.StatusMetrics.TokenConfigured {
		t.Fatalf("file config errors=%+v summary=%+v", report.Errors, report.Summary.StatusMetrics)
	}
	out.Reset()
	writeConfigReport(&out, report)
	if strings.Contains(out.String(), "file-serve-metrics-secret-token") {
		t.Fatalf("config report leaked file status metrics token:\n%s", out.String())
	}
	env = copyServeStatusMetricsEnv(base)
	env[envStatusMetricsEnabled] = "false"
	report = validateConfig(file, serveConfigCheckLookup(env))
	if report.hasErrors() || report.Summary.StatusMetrics.Enabled {
		t.Fatalf("env-over-file override errors=%+v summary=%+v", report.Errors, report.Summary.StatusMetrics)
	}
}

func TestServeConfigCheckStatusMetricsRejectsInvalidKeys(t *testing.T) {
	base := serveConfigCheckValidEnv()
	cases := map[string]struct {
		file map[string]string
		env  map[string]string
	}{
		"enabled without token": {
			env: map[string]string{envStatusMetricsEnabled: "true"},
		},
		"file enabled without token": {
			file: map[string]string{"status_metrics_enabled": "true"},
		},
		"malformed enabled": {
			env: map[string]string{envStatusMetricsEnabled: "maybe", envStatusMetricsToken: testServeConfigCheckMetricsToken},
		},
		"token with space": {
			env: map[string]string{envStatusMetricsToken: "bad token"},
		},
		"token with tab": {
			env: map[string]string{envStatusMetricsToken: "bad\ttoken"},
		},
		"token too long": {
			env: map[string]string{envStatusMetricsToken: strings.Repeat("a", 4097)},
		},
	}
	for name, tc := range cases {
		lookup := serveConfigCheckLookup(base)
		if tc.env != nil {
			env := copyServeStatusMetricsEnv(base)
			for k, v := range tc.env {
				env[k] = v
			}
			lookup = serveConfigCheckLookup(env)
		}
		report := validateConfig(tc.file, lookup)
		found := false
		for _, issue := range report.Errors {
			if issue.Code == "status_metrics_config_invalid" {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s: expected status_metrics_config_invalid, got %+v", name, report.Errors)
		}
		var out bytes.Buffer
		writeConfigReport(&out, report)
		for _, secret := range []string{testServeConfigCheckMetricsToken, "bad token"} {
			if strings.Contains(out.String(), secret) {
				t.Fatalf("%s: report leaked %q:\n%s", name, secret, out.String())
			}
		}
	}
}

func copyServeStatusMetricsEnv(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
