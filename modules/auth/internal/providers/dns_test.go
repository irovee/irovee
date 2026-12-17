package providers

import (
	"context"
	"errors"
	"net"
	"reflect"
	"sync"
	"testing"
	"time"
)

type fakeDNSBackend struct {
	mu        sync.Mutex
	calls     []string
	txt       map[string][]string
	cname     map[string]string
	hosts     map[string][]string
	txtFn     func(ctx context.Context, name string) ([]string, error)
	cnameFn   func(ctx context.Context, name string) (string, error)
	hostFn    func(ctx context.Context, name string) ([]string, error)
	fullChain bool
}

func (f *fakeDNSBackend) record(call string) {
	f.mu.Lock()
	f.calls = append(f.calls, call)
	f.mu.Unlock()
}

func (f *fakeDNSBackend) Calls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

func (f *fakeDNSBackend) LookupTXT(ctx context.Context, name string) ([]string, error) {
	f.record("TXT:" + name)
	if f.txtFn != nil {
		return f.txtFn(ctx, name)
	}
	if v, ok := f.txt[name]; ok {
		return append([]string(nil), v...), nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
}

func (f *fakeDNSBackend) LookupCNAME(ctx context.Context, name string) (string, error) {
	f.record("CNAME:" + name)
	if f.cnameFn != nil {
		return f.cnameFn(ctx, name)
	}
	if v, ok := f.cname[name]; ok {
		return v, nil
	}
	return name, nil
}

func (f *fakeDNSBackend) LookupHost(ctx context.Context, name string) ([]string, error) {
	f.record("HOST:" + name)
	if f.hostFn != nil {
		return f.hostFn(ctx, name)
	}
	if v, ok := f.hosts[name]; ok {
		return append([]string(nil), v...), nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
}

func (f *fakeDNSBackend) FullCNAMEChain() bool { return f.fullChain }

func newFakeResolver(t *testing.T, backend DNSBackend, cfg DNSResolverConfig) *DNSResolver {
	t.Helper()
	r, err := NewDNSResolverWithBackend(cfg, backend)
	if err != nil {
		t.Fatalf("new resolver: %v", err)
	}
	return r
}

func TestDNSLookupCNAMEChainFollowing(t *testing.T) {
	backend := &fakeDNSBackend{cname: map[string]string{
		"a.example.test": "b.example.test.",
		"b.example.test": "c.example.test",
		"c.example.test": "c.example.test",
	}}
	resolver := newFakeResolver(t, backend, DNSResolverConfig{Timeout: time.Second})
	got, err := resolver.LookupCNAME(context.Background(), "A.Example.Test.")
	if err != nil {
		t.Fatalf("lookup cname: %v", err)
	}
	if got != "c.example.test" {
		t.Fatalf("got=%q", got)
	}
	wantCalls := []string{"CNAME:a.example.test", "CNAME:b.example.test", "CNAME:c.example.test"}
	if !reflect.DeepEqual(backend.Calls(), wantCalls) {
		t.Fatalf("calls=%v want=%v", backend.Calls(), wantCalls)
	}
}

func TestDNSLookupCNAMEFullChainAndLoopAndMaxHops(t *testing.T) {
	full := &fakeDNSBackend{fullChain: true, cname: map[string]string{
		"a.example.test": "Final.Example.Test.",
	}}
	resolver := newFakeResolver(t, full, DNSResolverConfig{Timeout: time.Second})
	got, err := resolver.LookupCNAME(context.Background(), "a.example.test")
	if err != nil || got != "final.example.test" {
		t.Fatalf("full chain got=%q err=%v", got, err)
	}
	if len(full.Calls()) != 1 {
		t.Fatalf("full chain calls=%v", full.Calls())
	}

	looped := &fakeDNSBackend{cname: map[string]string{
		"a.example.test": "b.example.test",
		"b.example.test": "a.example.test",
	}}
	resolver = newFakeResolver(t, looped, DNSResolverConfig{Timeout: time.Second})
	_, err = resolver.LookupCNAME(context.Background(), "a.example.test")
	if !errors.Is(err, ErrDNSCNAMELoop) || ErrorKindOf(err) != KindDNSCNAMELoop {
		t.Fatalf("loop err=%v kind=%s", err, ErrorKindOf(err))
	}

	long := &fakeDNSBackend{cname: map[string]string{
		"a.example.test": "b.example.test",
		"b.example.test": "c.example.test",
		"c.example.test": "c.example.test",
	}}
	resolver = newFakeResolver(t, long, DNSResolverConfig{Timeout: time.Second, MaxCNAMEHops: 1})
	_, err = resolver.LookupCNAME(context.Background(), "a.example.test")
	if !errors.Is(err, ErrDNSCNAMEChainTooLong) || ErrorKindOf(err) != KindDNSCNAMEChainTooLong {
		t.Fatalf("max hops err=%v kind=%s", err, ErrorKindOf(err))
	}

	empty := &fakeDNSBackend{cnameFn: func(context.Context, string) (string, error) { return "", nil }}
	resolver = newFakeResolver(t, empty, DNSResolverConfig{Timeout: time.Second})
	_, err = resolver.LookupCNAME(context.Background(), "a.example.test")
	if !errors.Is(err, ErrProtocol) {
		t.Fatalf("empty cname err=%v", err)
	}
}

func TestDNSLookupTXTAndHost(t *testing.T) {
	backend := &fakeDNSBackend{
		txt: map[string][]string{
			"challenge.example.test": {"pebblemonk-verification=abc"},
		},
		hosts: map[string][]string{
			"portal.example.test": {"127.0.0.1", "::1"},
		},
	}
	resolver := newFakeResolver(t, backend, DNSResolverConfig{Timeout: time.Second})
	txt, err := resolver.LookupTXT(context.Background(), "Challenge.Example.Test.")
	if err != nil {
		t.Fatalf("lookup txt: %v", err)
	}
	if !reflect.DeepEqual(txt, []string{"pebblemonk-verification=abc"}) {
		t.Fatalf("txt=%v", txt)
	}
	txt[0] = "mutated"
	again, err := resolver.LookupTXT(context.Background(), "challenge.example.test")
	if err != nil || again[0] != "pebblemonk-verification=abc" {
		t.Fatalf("returned slice was not a copy: %v err=%v", again, err)
	}
	hosts, err := resolver.LookupHost(context.Background(), "portal.example.test")
	if err != nil || !reflect.DeepEqual(hosts, []string{"127.0.0.1", "::1"}) {
		t.Fatalf("hosts=%v err=%v", hosts, err)
	}
}

func TestDNSDeterministicErrorClassification(t *testing.T) {
	cases := []struct {
		name      string
		err       error
		wantErr   error
		wantKind  ErrorKind
		wantRetry bool
	}{
		{name: "net not found", err: &net.DNSError{Err: "no such host", IsNotFound: true}, wantErr: ErrDNSNotFound, wantKind: KindDNSNotFound, wantRetry: false},
		{name: "net temp", err: &net.DNSError{Err: "server failure", IsTemporary: true}, wantErr: ErrDNSTemporary, wantKind: KindDNSTemporary, wantRetry: true},
		{name: "net timeout", err: &net.DNSError{Err: "i/o timeout", IsTimeout: true}, wantErr: ErrTimeout, wantKind: KindTimeout, wantRetry: true},
		{name: "sentinel not found", err: ErrDNSNotFound, wantErr: ErrDNSNotFound, wantKind: KindDNSNotFound, wantRetry: false},
		{name: "canceled", err: context.Canceled, wantErr: ErrCanceled, wantKind: KindCanceled, wantRetry: false},
		{name: "deadline", err: context.DeadlineExceeded, wantErr: ErrTimeout, wantKind: KindTimeout, wantRetry: true},
		{name: "generic", err: errors.New("boom"), wantErr: ErrNetwork, wantKind: KindNetwork, wantRetry: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			backend := &fakeDNSBackend{txtFn: func(context.Context, string) ([]string, error) { return nil, tc.err }}
			resolver := newFakeResolver(t, backend, DNSResolverConfig{Timeout: time.Second})
			_, err := resolver.LookupTXT(context.Background(), "example.test")
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err=%v want=%v", err, tc.wantErr)
			}
			if ErrorKindOf(err) != tc.wantKind {
				t.Fatalf("kind=%s want=%s", ErrorKindOf(err), tc.wantKind)
			}
			if Retryable(err) != tc.wantRetry {
				t.Fatalf("retryable=%v want=%v", Retryable(err), tc.wantRetry)
			}
		})
	}
}

func TestDNSInvalidNamesAndTimeoutAndCancellation(t *testing.T) {
	backend := &fakeDNSBackend{}
	resolver := newFakeResolver(t, backend, DNSResolverConfig{Timeout: time.Second})
	badNames := []string{"", " ", "a b.example", "bad/name", "-", ".example", "example..test", "bad:" + string(make([]byte, 2))}
	for _, name := range badNames {
		if _, err := resolver.LookupTXT(context.Background(), name); !errors.Is(err, ErrValidation) {
			t.Fatalf("name=%q err=%v want validation", name, err)
		}
	}
	if len(backend.Calls()) != 0 {
		t.Fatalf("invalid names hit backend: %v", backend.Calls())
	}

	blocking := &fakeDNSBackend{txtFn: func(ctx context.Context, _ string) ([]string, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}}
	timeoutResolver := newFakeResolver(t, blocking, DNSResolverConfig{Timeout: 20 * time.Millisecond})
	if _, err := timeoutResolver.LookupTXT(context.Background(), "example.test"); !errors.Is(err, ErrTimeout) {
		t.Fatalf("timeout err=%v", err)
	}

	cancelCtx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := timeoutResolver.LookupTXT(cancelCtx, "example.test")
		done <- err
	}()
	cancel()
	if err := <-done; !errors.Is(err, ErrCanceled) {
		t.Fatalf("cancel err=%v", err)
	}

	preCanceled, preCancel := context.WithCancel(context.Background())
	preCancel()
	hits := 0
	counting := &fakeDNSBackend{txtFn: func(context.Context, string) ([]string, error) {
		hits++
		return nil, nil
	}}
	resolver = newFakeResolver(t, counting, DNSResolverConfig{Timeout: time.Second})
	if _, err := resolver.LookupTXT(preCanceled, "example.test"); !errors.Is(err, ErrCanceled) {
		t.Fatalf("pre-cancel err=%v", err)
	}
	if hits != 0 {
		t.Fatalf("pre-canceled lookup hit backend")
	}
}

func TestDNSConfigValidationAndEnvLoader(t *testing.T) {
	if _, err := NewDNSResolver(DNSResolverConfig{Timeout: -time.Second}); !errors.Is(err, ErrConfig) {
		t.Fatalf("negative timeout err=%v", err)
	}
	if _, err := NewDNSResolver(DNSResolverConfig{MaxCNAMEHops: -1}); !errors.Is(err, ErrConfig) {
		t.Fatalf("negative hops err=%v", err)
	}
	if _, err := NewDNSResolver(DNSResolverConfig{Servers: []string{"bad server"}}); !errors.Is(err, ErrConfig) {
		t.Fatalf("bad server err=%v", err)
	}
	// Constructor performs no lookup.
	if _, err := NewDNSResolver(DNSResolverConfig{Servers: []string{"127.0.0.1:5353"}, Timeout: time.Second}); err != nil {
		t.Fatalf("constructor err=%v", err)
	}
	t.Setenv(EnvDNSTimeout, "750ms")
	t.Setenv(EnvDNSServers, "127.0.0.1:5353, [::1]:5354")
	t.Setenv(EnvDNSMaxHops, "3")
	cfg, err := LoadDNSResolverConfigFromEnv()
	if err != nil {
		t.Fatalf("load env: %v", err)
	}
	if cfg.Timeout != 750*time.Millisecond || cfg.MaxCNAMEHops != 3 ||
		!reflect.DeepEqual(cfg.Servers, []string{"127.0.0.1:5353", "[::1]:5354"}) {
		t.Fatalf("cfg=%+v", cfg)
	}
}
