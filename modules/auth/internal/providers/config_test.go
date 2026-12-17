package providers

import (
	"errors"
	"testing"
	"time"
)

func TestLoadS3AssetStoreConfigFromEnv(t *testing.T) {
	t.Setenv(EnvS3Endpoint, "https://s3.example.test")
	t.Setenv(EnvS3Bucket, "branding-assets")
	t.Setenv(EnvS3Region, "eu-central-1")
	t.Setenv(EnvS3AccessKeyID, "access-key")
	t.Setenv(EnvS3SecretAccessKey, "super-secret")
	t.Setenv(EnvS3SessionToken, "session")
	t.Setenv(EnvS3VirtualHosted, "true")
	t.Setenv(EnvS3Timeout, "3s")
	t.Setenv(EnvS3MaxBytes, "1234")
	cfg, err := LoadS3AssetStoreConfigFromEnv()
	if err != nil {
		t.Fatalf("load env: %v", err)
	}
	if cfg.Endpoint != "https://s3.example.test" || cfg.Bucket != "branding-assets" ||
		cfg.Region != "eu-central-1" || cfg.AccessKeyID != "access-key" ||
		cfg.SecretAccessKey != "super-secret" || cfg.SessionToken != "session" ||
		!cfg.VirtualHosted || cfg.Timeout != 3*time.Second || cfg.MaxBytes != 1234 {
		t.Fatalf("cfg=%+v", cfg)
	}
	t.Setenv(EnvS3Region, "")
	t.Setenv(EnvS3VirtualHosted, "notbool")
	if _, err := LoadS3AssetStoreConfigFromEnv(); !errors.Is(err, ErrConfig) {
		t.Fatalf("bad bool err=%v", err)
	}
	t.Setenv(EnvS3VirtualHosted, "")
	t.Setenv(EnvS3Timeout, "nope")
	if _, err := LoadS3AssetStoreConfigFromEnv(); !errors.Is(err, ErrConfig) {
		t.Fatalf("bad duration err=%v", err)
	}
	t.Setenv(EnvS3Timeout, "")
	t.Setenv(EnvS3Bucket, "")
	if _, err := LoadS3AssetStoreConfigFromEnv(); !errors.Is(err, ErrConfig) {
		t.Fatalf("missing bucket err=%v", err)
	}
}

func TestLoadS3AssetStoreConfigFromEnvDefaults(t *testing.T) {
	for _, key := range []string{
		EnvS3Endpoint, EnvS3Bucket, EnvS3Region, EnvS3AccessKeyID, EnvS3SecretAccessKey,
		EnvS3SessionToken, EnvS3VirtualHosted, EnvS3Timeout, EnvS3MaxBytes,
	} {
		t.Setenv(key, "")
	}
	t.Setenv(EnvS3Endpoint, "http://127.0.0.1:9000")
	t.Setenv(EnvS3Bucket, "bucket")
	t.Setenv(EnvS3AccessKeyID, "ak")
	t.Setenv(EnvS3SecretAccessKey, "sk")
	cfg, err := LoadS3AssetStoreConfigFromEnv()
	if err != nil {
		t.Fatalf("load defaults: %v", err)
	}
	if cfg.Region != "us-east-1" || cfg.Timeout != DefaultS3Timeout || cfg.MaxBytes != DefaultMaxAssetBytes || cfg.VirtualHosted {
		t.Fatalf("cfg=%+v", cfg)
	}
}

func TestLoadFSAssetStoreConfigFromEnv(t *testing.T) {
	t.Setenv(EnvFSRoot, t.TempDir())
	t.Setenv(EnvFSMaxBytes, "2048")
	cfg, err := LoadFSAssetStoreConfigFromEnv()
	if err != nil {
		t.Fatalf("load fs env: %v", err)
	}
	if cfg.Root == "" || cfg.MaxBytes != 2048 {
		t.Fatalf("cfg=%+v", cfg)
	}
	t.Setenv(EnvFSMaxBytes, "abc")
	if _, err := LoadFSAssetStoreConfigFromEnv(); !errors.Is(err, ErrConfig) {
		t.Fatalf("bad max bytes err=%v", err)
	}
	t.Setenv(EnvFSMaxBytes, "")
	t.Setenv(EnvFSRoot, "")
	if _, err := LoadFSAssetStoreConfigFromEnv(); !errors.Is(err, ErrConfig) {
		t.Fatalf("missing root err=%v", err)
	}
}

func TestProviderErrorClassificationHelpers(t *testing.T) {
	err := validationError("x", "op", "bad", nil)
	if ErrorKindOf(err) != KindValidation {
		t.Fatalf("kind=%s", ErrorKindOf(err))
	}
	if !errors.Is(err, ErrValidation) || Retryable(err) || StatusCodeOf(err) != 0 {
		t.Fatalf("unexpected classification")
	}
	var pe *ProviderError
	if !errors.As(err, &pe) || pe.Provider != "x" || pe.Operation != "op" {
		t.Fatalf("provider error=%+v", pe)
	}
	if ErrorKindOf(errors.New("plain")) != "" || Retryable(errors.New("plain")) {
		t.Fatalf("plain error classified")
	}
	for _, tc := range []struct {
		code      int
		kind      ErrorKind
		retryable bool
	}{
		{400, KindValidation, false}, {403, KindAuth, false}, {404, KindNotFound, false},
		{408, KindTimeout, true}, {409, KindConflict, false}, {429, KindRateLimited, true},
		{418, KindClient, false}, {500, KindServer, true}, {302, KindProtocol, false},
	} {
		kind, retry := classifyHTTPStatus(tc.code)
		if kind != tc.kind || retry != tc.retryable {
			t.Fatalf("status %d => kind=%s retry=%v", tc.code, kind, retry)
		}
	}
}
