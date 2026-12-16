package config_test

import (
	"os"
	"path/filepath"
	"testing"

	iconfig "github.com/irovee/irovee/app/config"
)

func writeConf(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "irovee.conf")
	if err := os.WriteFile(p, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadParsesOptions(t *testing.T) {
	p := writeConf(t, "# comment\n; semicolon\n[options]\ndb_dsn = postgres://x\nhttp_port = 1234\nquoted = \"a=b\"\n")
	m, err := iconfig.Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if m["db_dsn"] != "postgres://x" || m["http_port"] != "1234" || m["quoted"] != "a=b" {
		t.Fatalf("bad parse: %v", m)
	}
}

func TestLoadMissingFileIsEmpty(t *testing.T) {
	m, err := iconfig.Load(filepath.Join(t.TempDir(), "nope.conf"))
	if err != nil {
		t.Fatal(err)
	}
	if len(m) != 0 {
		t.Fatalf("missing file must yield empty map, got %v", m)
	}
}

func TestLoadRejectsMalformed(t *testing.T) {
	for _, body := range []string{"[options\n", "key-without-equals\n", "= novalue\n"} {
		if _, err := iconfig.Load(writeConf(t, body)); err == nil {
			t.Fatalf("must reject %q", body)
		}
	}
}

func TestStrEnvWinsOverFile(t *testing.T) {
	t.Setenv("IROVEE_TEST_X", "from-env")
	file := map[string]string{"k": "from-file"}
	if got := iconfig.Str(file, "IROVEE_TEST_X", "k", "fb"); got != "from-env" {
		t.Fatalf("env must win, got %q", got)
	}
	t.Setenv("IROVEE_TEST_X", "")
	if got := iconfig.Str(file, "IROVEE_TEST_X", "k", "fb"); got != "from-file" {
		t.Fatalf("file must fill, got %q", got)
	}
	if got := iconfig.Str(map[string]string{}, "IROVEE_TEST_X", "k", "fb"); got != "fb" {
		t.Fatalf("fallback must apply, got %q", got)
	}
}

func TestResolveServer(t *testing.T) {
	file := map[string]string{"db_dsn": "postgres://file", "http_port": "9999"}
	t.Setenv("IROVEE_PG_DSN", "")
	t.Setenv("IROVEE_ADDR", "")
	dsn, addr, err := iconfig.ResolveServer(file)
	if err != nil || dsn != "postgres://file" || addr != ":9999" {
		t.Fatalf("file resolution: %q %q %v", dsn, addr, err)
	}
	t.Setenv("IROVEE_PG_DSN", "postgres://env")
	t.Setenv("IROVEE_ADDR", "127.0.0.1:1")
	dsn, addr, err = iconfig.ResolveServer(file)
	if err != nil || dsn != "postgres://env" || addr != "127.0.0.1:1" {
		t.Fatalf("env must override file: %q %q %v", dsn, addr, err)
	}
	t.Setenv("IROVEE_PG_DSN", "")
	if _, _, err = iconfig.ResolveServer(map[string]string{}); err == nil {
		t.Fatal("missing DSN must fail closed")
	}
}
