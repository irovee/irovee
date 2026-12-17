package security

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIPExtractorStrictByDefault(t *testing.T) {
	extractor, err := NewIPExtractor(IPExtractorConfig{})
	if err != nil {
		t.Fatalf("NewIPExtractor: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "203.0.113.5:1234"
	req.Header.Set("X-Forwarded-For", "198.51.100.99")
	req.Header.Set("X-Real-IP", "198.51.100.98")
	if got := extractor.String(req); got != "203.0.113.5" {
		t.Fatalf("got %q, want RemoteAddr 203.0.113.5 (untrusted headers ignored)", got)
	}
	// Malformed RemoteAddr fails closed to "unknown" (shared key, no bypass).
	req.RemoteAddr = "not-an-ip"
	if got := extractor.String(req); got != "unknown" {
		t.Fatalf("malformed RemoteAddr = %q, want unknown", got)
	}
}

func TestIPExtractorTrustedProxyChain(t *testing.T) {
	extractor, err := NewIPExtractor(IPExtractorConfig{
		TrustedProxies: []string{"10.0.0.0/8", "192.0.2.10", "2001:db8::/32"},
		TrustedHeaders: []string{"X-Forwarded-For", "X-Real-IP"},
	})
	if err != nil {
		t.Fatalf("NewIPExtractor: %v", err)
	}

	cases := []struct {
		name       string
		remoteAddr string
		headers    map[string]string
		want       string
	}{
		{
			name:       "rightmost untrusted hop wins",
			remoteAddr: "10.1.2.3:443",
			headers:    map[string]string{"X-Forwarded-For": "198.51.100.7, 10.2.3.4"},
			want:       "198.51.100.7",
		},
		{
			name:       "spoofed left value ignored",
			remoteAddr: "10.1.2.3:443",
			headers:    map[string]string{"X-Forwarded-For": "1.2.3.4, 198.51.100.7, 10.2.3.4"},
			want:       "198.51.100.7",
		},
		{
			name:       "all trusted returns leftmost",
			remoteAddr: "10.1.2.3:443",
			headers:    map[string]string{"X-Forwarded-For": "10.0.0.1, 10.0.0.2"},
			want:       "10.0.0.1",
		},
		{
			name:       "untrusted peer ignores headers",
			remoteAddr: "198.51.100.1:9999",
			headers:    map[string]string{"X-Forwarded-For": "203.0.113.8"},
			want:       "198.51.100.1",
		},
		{
			name:       "malformed chain falls back to peer",
			remoteAddr: "10.1.2.3:443",
			headers:    map[string]string{"X-Forwarded-For": "198.51.100.7, not-an-ip"},
			want:       "10.1.2.3",
		},
		{
			name:       "single trusted proxy IP matches exact host",
			remoteAddr: "192.0.2.10:8080",
			headers:    map[string]string{"X-Forwarded-For": "203.0.113.8"},
			want:       "203.0.113.8",
		},
		{
			name:       "x-real-ip used when xff absent",
			remoteAddr: "10.1.2.3:443",
			headers:    map[string]string{"X-Real-IP": "203.0.113.9:5555"},
			want:       "203.0.113.9",
		},
		{
			name:       "malformed x-real-ip falls back to peer",
			remoteAddr: "10.1.2.3:443",
			headers:    map[string]string{"X-Real-IP": "garbage"},
			want:       "10.1.2.3",
		},
		{
			name:       "no forwarding header uses peer",
			remoteAddr: "10.1.2.3:443",
			want:       "10.1.2.3",
		},
		{
			name:       "ipv6 remote and chain",
			remoteAddr: "[2001:db8::1]:443",
			headers:    map[string]string{"X-Forwarded-For": "2001:db9::dead, 2001:db8::1"},
			want:       "2001:db9::dead",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tc.remoteAddr
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			if got := extractor.String(req); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestIPExtractorConfigValidation(t *testing.T) {
	bad := []IPExtractorConfig{
		{TrustedProxies: []string{"not-a-cidr"}},
		{TrustedProxies: []string{"10.0.0.0/99"}},
		{TrustedProxies: []string{""}},
		{TrustedHeaders: []string{"X-Forwarded-For"}},
		{TrustedProxies: []string{"10.0.0.0/8"}, TrustedHeaders: []string{""}},
		{TrustedProxies: []string{"10.0.0.0/8"}, TrustedHeaders: []string{"bad header"}},
		{TrustedProxies: []string{"10.0.0.0/8"}, TrustedHeaders: []string{"bad:header"}},
	}
	for i, cfg := range bad {
		if _, err := NewIPExtractor(cfg); err == nil {
			t.Fatalf("bad config[%d] %+v unexpectedly accepted", i, cfg)
		}
	}
	if _, err := NewIPExtractor(IPExtractorConfig{TrustedProxies: []string{"10.0.0.0/8"}, TrustedHeaders: []string{"X-Forwarded-For"}}); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
}

func TestHashIdentifier(t *testing.T) {
	email := "  Alice@Example.com "
	h1 := HashIdentifier(nil, email)
	h2 := HashIdentifier(nil, "alice@example.com")
	if h1 != h2 {
		t.Fatalf("normalized hashes differ: %q vs %q", h1, h2)
	}
	if len(h1) != 64 {
		t.Fatalf("hash length = %d, want 64 hex", len(h1))
	}
	if strings.Contains(strings.ToLower(h1), "alice") || strings.Contains(h1, "@") {
		t.Fatalf("hash leaked raw identifier: %q", h1)
	}
	if h3 := HashIdentifier([]byte("secret-1"), email); h3 == h1 {
		t.Fatal("secret key must change hash output")
	}
	if h4 := HashIdentifier([]byte("secret-2"), email); h4 == HashIdentifier([]byte("secret-1"), email) {
		t.Fatal("different secrets must produce different hashes")
	}
}

func TestDefaultClientIDExtractor(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/oauth/token?client_id=query-client", strings.NewReader("client_id=body-client"))
	if got := DefaultClientIDExtractor(req); got != "query-client" {
		t.Fatalf("query extraction = %q, want query-client", got)
	}
	// Body must not be consumed by the default extractor.
	body := make([]byte, len("client_id=body-client"))
	if _, err := req.Body.Read(body); err != nil {
		t.Fatalf("body was consumed: %v", err)
	}

	req = httptest.NewRequest(http.MethodPost, "/oauth/token", nil)
	req.SetBasicAuth("basic-client", "secret")
	if got := DefaultClientIDExtractor(req); got != "basic-client" {
		t.Fatalf("basic auth extraction = %q, want basic-client", got)
	}
	req = httptest.NewRequest(http.MethodPost, "/oauth/token", nil)
	if got := DefaultClientIDExtractor(req); got != "" {
		t.Fatalf("empty extraction = %q", got)
	}
}
