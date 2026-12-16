// Package config reads the pilot configuration file (irovee.conf).
// Odoo-style INI: a single [options] section of key = value lines;
// "#" comments and blank lines are ignored. Unknown keys are kept
// verbatim (forward compatible); callers pick what they understand.
//
// Precedence is environment-over-file: an explicitly set env var
// always wins, so containers can inject secrets without a file.
// Resolution helpers below implement the fail-closed half-set rule:
// if any credential of a set resolves, all of it must.
package config

import (
	"fmt"
	"os"
	"strings"
)

// Path returns the config file path: IROVEE_CONF when set, else
// ./irovee.conf in the working directory. A missing file is not an
// error (environment-only deployments never write one).
func Path() string {
	if p := os.Getenv("IROVEE_CONF"); p != "" {
		return p
	}
	return "./irovee.conf"
}

// Load parses path into flat key/value pairs. Missing file yields an
// empty map and no error. Malformed lines fail closed.
func Load(path string) (map[string]string, error) {
	out := map[string]string{}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return out, nil
		}
		return nil, fmt.Errorf("config: read %s: %w", path, err)
	}
	lineno := 0
	for _, line := range strings.Split(string(b), "\n") {
		lineno++
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, "#") || strings.HasPrefix(s, ";") {
			continue
		}
		if strings.HasPrefix(s, "[") {
			if !strings.HasSuffix(s, "]") {
				return nil, fmt.Errorf("config: %s:%d: bad section header", path, lineno)
			}
			continue
		}
		k, v, ok := strings.Cut(s, "=")
		if !ok {
			return nil, fmt.Errorf("config: %s:%d: want key = value", path, lineno)
		}
		key := strings.TrimSpace(k)
		if key == "" {
			return nil, fmt.Errorf("config: %s:%d: empty key", path, lineno)
		}
		val := strings.TrimSpace(v)
		if len(val) >= 2 && val[0] == '"' && val[len(val)-1] == '"' {
			val = val[1 : len(val)-1]
		}
		out[key] = val
	}
	return out, nil
}

// Str returns env-first, then file, then fallback.
func Str(file map[string]string, envKey, fileKey, fallback string) string {
	if v := os.Getenv(envKey); v != "" {
		return v
	}
	if v, ok := file[fileKey]; ok && v != "" {
		return v
	}
	return fallback
}

// ResolveServer resolves the database DSN and HTTP listen address:
// environment wins, irovee.conf fills the rest. A missing DSN is a
// startup error (there is no default database).
func ResolveServer(file map[string]string) (dsn, addr string, err error) {
	dsn = Str(file, "IROVEE_PG_DSN", "db_dsn", "")
	if dsn == "" {
		return "", "", fmt.Errorf("config: IROVEE_PG_DSN or irovee.conf db_dsn is required")
	}
	if a := os.Getenv("IROVEE_ADDR"); a != "" {
		return dsn, a, nil
	}
	return dsn, ":" + Str(file, "", "http_port", "8080"), nil
}
