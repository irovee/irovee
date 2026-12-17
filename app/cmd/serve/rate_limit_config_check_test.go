package main

import (
	"bytes"
	"strings"
	"testing"

	authmod "github.com/irovee/irovee/modules/auth"
)

func TestServeConfigCheckCoversAuthRateLimitKeys(t *testing.T) {
	base := serveConfigCheckValidEnv()

	env := make(map[string]string, len(base)+5)
	for k, v := range base {
		env[k] = v
	}
	env[authmod.EnvAuthRateLimitEnabled] = "true"
	env[authmod.EnvAuthRateLimitMaxEntries] = "5000"
	env[authmod.EnvAuthRateLimitEntryTTL] = "3h"
	env[authmod.EnvAuthTrustedProxyCIDRs] = "10.0.0.0/8"
	env[authmod.EnvAuthTrustedClientIPHeaders] = "X-Forwarded-For"
	report := validateConfig(map[string]string{}, serveConfigCheckLookup(env))
	if report.hasErrors() {
		t.Fatalf("valid rate limit config errors: %+v", report.Errors)
	}
	if !report.Summary.RateLimit.Enabled || report.Summary.RateLimit.MaxEntries != 5000 ||
		report.Summary.RateLimit.EntryTTL != "3h0m0s" || report.Summary.RateLimit.TrustedProxies != 1 ||
		report.Summary.RateLimit.TrustedClientIPHeaders != 1 {
		t.Fatalf("rate limit summary = %+v", report.Summary.RateLimit)
	}
	var out bytes.Buffer
	writeConfigReport(&out, report)
	text := out.String()
	for _, needle := range []string{
		"rate_limit:", "enabled: true", "max_entries: 5000", "entry_ttl: 3h0m0s",
		"trusted_proxies: 1", "trusted_client_ip_headers: 1",
	} {
		if !strings.Contains(text, needle) {
			t.Fatalf("report missing %q:\n%s", needle, text)
		}
	}

	disabled := make(map[string]string, len(base)+1)
	for k, v := range base {
		disabled[k] = v
	}
	disabled[authmod.EnvAuthRateLimitEnabled] = "false"
	report = validateConfig(map[string]string{}, serveConfigCheckLookup(disabled))
	if report.hasErrors() || report.Summary.RateLimit.Enabled {
		t.Fatalf("disabled config errors=%+v summary=%+v", report.Errors, report.Summary.RateLimit)
	}

	file := map[string]string{
		"auth_rate_limit_enabled":     "false",
		"auth_rate_limit_max_entries": "2048",
		"auth_rate_limit_entry_ttl":   "4h",
	}
	report = validateConfig(file, serveConfigCheckLookup(base))
	if report.hasErrors() || report.Summary.RateLimit.Enabled || report.Summary.RateLimit.MaxEntries != 2048 ||
		report.Summary.RateLimit.EntryTTL != "4h0m0s" {
		t.Fatalf("file rate limit config errors=%+v summary=%+v", report.Errors, report.Summary.RateLimit)
	}
	envOverride := make(map[string]string, len(base)+1)
	for k, v := range base {
		envOverride[k] = v
	}
	envOverride[authmod.EnvAuthRateLimitMaxEntries] = "4096"
	report = validateConfig(file, serveConfigCheckLookup(envOverride))
	if report.hasErrors() || report.Summary.RateLimit.MaxEntries != 4096 {
		t.Fatalf("env-over-file rate limit errors=%+v summary=%+v", report.Errors, report.Summary.RateLimit)
	}
}

func TestServeConfigCheckRejectsMalformedAuthRateLimitKeys(t *testing.T) {
	base := serveConfigCheckValidEnv()
	cases := map[string]map[string]string{
		"bad enabled": {
			authmod.EnvAuthRateLimitEnabled: "maybe",
		},
		"non-positive max entries": {
			authmod.EnvAuthRateLimitMaxEntries: "0",
		},
		"malformed max entries": {
			authmod.EnvAuthRateLimitMaxEntries: "lots",
		},
		"malformed entry ttl": {
			authmod.EnvAuthRateLimitEntryTTL: "later",
		},
		"entry ttl below preset window": {
			authmod.EnvAuthRateLimitEntryTTL: "30m",
		},
		"invalid trusted proxy": {
			authmod.EnvAuthTrustedProxyCIDRs: "10.0.0.0/8,bad-cidr",
		},
		"trusted header without proxy": {
			authmod.EnvAuthTrustedClientIPHeaders: "X-Forwarded-For",
		},
	}
	for name, override := range cases {
		env := make(map[string]string, len(base)+len(override))
		for k, v := range base {
			env[k] = v
		}
		for k, v := range override {
			env[k] = v
		}
		report := validateConfig(map[string]string{}, serveConfigCheckLookup(env))
		found := false
		for _, issue := range report.Errors {
			if issue.Code == "auth_rate_limit_config_invalid" {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s: expected auth_rate_limit_config_invalid, got %+v", name, report.Errors)
		}
	}
}
