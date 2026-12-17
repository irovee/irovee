package partnerworker_test

import (
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/partnerworker"
)

func envLookup(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	}
}

func validWorkerEnv() map[string]string {
	return map[string]string{
		partnerworker.EnvEnabled:             "true",
		partnerworker.EnvBillingBaseURL:      "http://127.0.0.1:1",
		partnerworker.EnvBillingToken:        "billing-token",
		partnerworker.EnvSiteBaseURL:         "http://127.0.0.1:2",
		partnerworker.EnvSiteToken:           "site-token",
		partnerworker.EnvControlPlaneBaseURL: "http://127.0.0.1:3",
		partnerworker.EnvControlPlaneToken:   "control-token",
		partnerworker.EnvHTTPTimeout:         "2s",
		partnerworker.EnvPollInterval:        "3s",
		partnerworker.EnvBatchSize:           "7",
		partnerworker.EnvLeaseDuration:       "20s",
		partnerworker.EnvAttemptTimeout:      "5s",
		partnerworker.EnvMaxAttempts:         "4",
		partnerworker.EnvRetryBaseDelay:      "1s",
		partnerworker.EnvRetryMaxDelay:       "10s",
		partnerworker.EnvOwnerID:             "worker-env",
		partnerworker.EnvActorID:             "worker-env-actor",
	}
}

func TestRuntimeConfigFromEnvDisabledEmptyAndValid(t *testing.T) {
	disabled, err := partnerworker.RuntimeConfigFromEnv(envLookup(map[string]string{}))
	if err != nil || disabled.Enabled {
		t.Fatalf("empty env must be disabled with no error: cfg=%+v err=%v", disabled, err)
	}

	values := validWorkerEnv()
	cfg, err := partnerworker.RuntimeConfigFromEnv(envLookup(values))
	if err != nil {
		t.Fatalf("valid env failed: %v", err)
	}
	if !cfg.Enabled || cfg.BillingBaseURL != values[partnerworker.EnvBillingBaseURL] ||
		cfg.SiteBaseURL != values[partnerworker.EnvSiteBaseURL] ||
		cfg.ControlPlaneBaseURL != values[partnerworker.EnvControlPlaneBaseURL] ||
		cfg.HTTPTimeout != 2*time.Second || cfg.PollInterval != 3*time.Second ||
		cfg.BatchSize != 7 || cfg.LeaseDuration != 20*time.Second || cfg.AttemptTimeout != 5*time.Second ||
		cfg.MaxAttempts != 4 || cfg.RetryBaseDelay != time.Second || cfg.RetryMaxDelay != 10*time.Second ||
		cfg.OwnerID != "worker-env" || cfg.ActorID != "worker-env-actor" {
		t.Fatalf("runtime config mismatch: %+v", cfg)
	}
	// Building strict clients must validate configuration without any network
	// calls, even though the URLs point to closed loopback ports.
	start := time.Now()
	ports, err := cfg.Ports()
	if err != nil {
		t.Fatalf("ports: %v", err)
	}
	if time.Since(start) > time.Second {
		t.Fatalf("ports constructor appears to have made a network call")
	}
	if ports.Billing == nil || ports.Site == nil || ports.ControlPlane == nil {
		t.Fatalf("ports incomplete: %+v", ports)
	}

	// Complete participant config without an explicit enable flag is enabled
	// by default and can be explicitly disabled.
	values = validWorkerEnv()
	delete(values, partnerworker.EnvEnabled)
	cfg, err = partnerworker.RuntimeConfigFromEnv(envLookup(values))
	if err != nil || !cfg.Enabled {
		t.Fatalf("complete config without enable flag must enable by default: cfg=%+v err=%v", cfg, err)
	}
	values[partnerworker.EnvEnabled] = "false"
	cfg, err = partnerworker.RuntimeConfigFromEnv(envLookup(values))
	if err != nil || cfg.Enabled {
		t.Fatalf("explicit disable must be respected: cfg=%+v err=%v", cfg, err)
	}
}

func TestRuntimeConfigFromEnvFailsClosedOnPartialOrInvalidConfig(t *testing.T) {
	cases := map[string]func(map[string]string){
		"enabled without endpoints": func(values map[string]string) {
			for key := range values {
				if key != partnerworker.EnvEnabled {
					delete(values, key)
				}
			}
			values[partnerworker.EnvEnabled] = "true"
		},
		"partial billing only": func(values map[string]string) {
			for key := range values {
				delete(values, key)
			}
			values[partnerworker.EnvBillingBaseURL] = "http://127.0.0.1:1"
			values[partnerworker.EnvBillingToken] = "billing-token"
		},
		"missing site token": func(values map[string]string) {
			delete(values, partnerworker.EnvSiteToken)
		},
		"missing control plane token": func(values map[string]string) {
			delete(values, partnerworker.EnvControlPlaneToken)
		},
		"invalid billing scheme": func(values map[string]string) {
			values[partnerworker.EnvBillingBaseURL] = "ftp://billing.test"
		},
		"invalid duration": func(values map[string]string) {
			values[partnerworker.EnvPollInterval] = "not-a-duration"
		},
		"zero duration": func(values map[string]string) {
			values[partnerworker.EnvHTTPTimeout] = "0s"
		},
		"invalid bool": func(values map[string]string) {
			values[partnerworker.EnvEnabled] = "sometimes"
		},
		"invalid batch size": func(values map[string]string) {
			values[partnerworker.EnvBatchSize] = "0"
		},
		"retry max below base": func(values map[string]string) {
			values[partnerworker.EnvRetryBaseDelay] = "10s"
			values[partnerworker.EnvRetryMaxDelay] = "1s"
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			values := validWorkerEnv()
			mutate(values)
			if _, err := partnerworker.RuntimeConfigFromEnv(envLookup(values)); err == nil {
				t.Fatalf("partial/invalid config %s must fail closed", name)
			}
		})
	}
}
