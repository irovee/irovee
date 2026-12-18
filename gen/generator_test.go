package main

import (
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"testing"

	eegen "github.com/irovee/starter-base-ee/gen"
	"github.com/irovee/starter-base/metadata"
	"github.com/irovee/starter-base/resource"

	authresources "github.com/irovee/irovee/modules/auth/resources"
	crmresources "github.com/irovee/irovee/modules/crm/resources"
	notificationresources "github.com/irovee/irovee/modules/notification/resources"
)

func assertGeneratedFileMatches(t *testing.T, generated, relPath string) {
	t.Helper()
	if formatted, err := format.Source([]byte(generated)); err != nil {
		t.Fatalf("%s: generated Go is not parseable: %v", relPath, err)
	} else if string(formatted) != generated {
		t.Fatalf("%s: generated Go is not gofmt-clean", relPath)
	}
	committed, err := os.ReadFile(filepath.FromSlash(relPath))
	if err != nil {
		t.Fatalf("read committed %s: %v", relPath, err)
	}
	if string(committed) != generated {
		t.Fatalf("%s drifted from generator output (regenerate with `go run ./irovee/gen <module>` profile matching the tier)", relPath)
	}
}

func TestCommittedAuthGeneratedAPIsMatchExtensionAwareGenerator(t *testing.T) {
	oss, err := resource.GenerateAPIWithStoreExtension("auth", authresources.All, "github.com/irovee/irovee/modules/auth/store", moduleAPIExtension("auth", "oss"))
	if err != nil {
		t.Fatalf("generate OSS auth API: %v", err)
	}
	assertGeneratedFileMatches(t, oss, "../modules/auth/api/api.gen.go")

	// Generated Auth list permission guard remains wired via the preserved
	// CORSMiddleware wrapper and explicit mapping reminder.
	for _, want := range []string{
		"generatedListRoutePermissions (route_permissions.go)",
		"h.mountWave5(mux)",
		"return h.CORSMiddleware(CORSHTTPOptions{StaticOrigins: h.corsOrigins})(mux)",
	} {
		if !strings.Contains(oss, want) {
			t.Fatalf("generated OSS auth API missing %q", want)
		}
	}
	lastRoute := strings.LastIndex(oss, `mux.HandleFunc("/v1/`)
	mountWave5 := strings.Index(oss, "h.mountWave5(mux)")
	wrapper := strings.Index(oss, "return h.CORSMiddleware(CORSHTTPOptions{StaticOrigins: h.corsOrigins})(mux)")
	if !(lastRoute >= 0 && mountWave5 > lastRoute && wrapper > mountWave5) {
		t.Fatal("auth route mount hooks and CORSMiddleware wrapper must compose after generated list routes")
	}

	ee, err := eegen.GenerateAPIWithBaseAPIExtension("auth", authresources.All, "tenant", "github.com/irovee/irovee/modules/auth/api", moduleAPIExtension("auth", "ee"))
	if err != nil {
		t.Fatalf("generate EE auth API: %v", err)
	}
	assertGeneratedFileMatches(t, ee, "../../irovee-ee/modules/auth/tenant/api.gen.go")
	for _, want := range []string{
		"wave5 = h.mountWave5()",
		"handler = wave5Overlay{base: mux, wave5: wave5}",
		"handler = h.oss.CORSMiddleware(ossapi.CORSHTTPOptions{StaticOrigins: h.authCfg.CORSOrigins})(handler)",
	} {
		if !strings.Contains(ee, want) {
			t.Fatalf("generated EE auth API missing %q", want)
		}
	}
	lastScopedRoute := strings.LastIndex(ee, `mux.HandleFunc("/v1/`)
	overlay := strings.Index(ee, "handler = wave5Overlay{base: mux, wave5: wave5}")
	wrapperEE := strings.Index(ee, "handler = h.oss.CORSMiddleware(ossapi.CORSHTTPOptions{StaticOrigins: h.authCfg.CORSOrigins})(handler)")
	if !(lastScopedRoute >= 0 && overlay > lastScopedRoute && wrapperEE > overlay) {
		t.Fatal("EE auth overlay and shared CORSMiddleware permission wrapper must compose outermost")
	}

	mod, err := resource.GenerateModuleWithExtension("auth", authresources.All, moduleExtension("auth"))
	if err != nil {
		t.Fatalf("generate auth module: %v", err)
	}
	assertGeneratedFileMatches(t, mod, "../modules/auth/module.gen.go")
}

func TestNonAuthGeneratedFilesRemainByteIdentical(t *testing.T) {
	cases := []struct {
		module string
		defs   []metadata.ResourceDefinition
	}{
		{"notification", notificationresources.All},
		{"crm", crmresources.All},
	}
	for _, tc := range cases {
		t.Run(tc.module, func(t *testing.T) {
			oss, err := resource.GenerateAPIWithStoreExtension(tc.module, tc.defs, "github.com/irovee/irovee/modules/"+tc.module+"/store", moduleAPIExtension(tc.module, "oss"))
			if err != nil {
				t.Fatalf("generate OSS API: %v", err)
			}
			assertGeneratedFileMatches(t, oss, "../modules/"+tc.module+"/api/api.gen.go")

			ee, err := eegen.GenerateAPIWithBaseAPIExtension(tc.module, tc.defs, "tenant", "github.com/irovee/irovee/modules/"+tc.module+"/api", moduleAPIExtension(tc.module, "ee"))
			if err != nil {
				t.Fatalf("generate EE API: %v", err)
			}
			assertGeneratedFileMatches(t, ee, "../../irovee-ee/modules/"+tc.module+"/tenant/api.gen.go")

			mod, err := resource.GenerateModuleWithExtension(tc.module, tc.defs, moduleExtension(tc.module))
			if err != nil {
				t.Fatalf("generate module: %v", err)
			}
			assertGeneratedFileMatches(t, mod, "../modules/"+tc.module+"/module.gen.go")
		})
	}
}

func TestValidateAuthListPermissionMappings(t *testing.T) {
	defs := []metadata.ResourceDefinition{
		metadata.BaseResource("Template", "templates", map[string]metadata.FieldDefinition{
			"name": metadata.StringField("Name", "name", ""),
		}),
		metadata.BaseResource("Contact", "contacts", map[string]metadata.FieldDefinition{
			"email": metadata.StringField("Email", "email", ""),
		}),
	}
	dir := t.TempDir()
	full := filepath.Join(dir, "route_permissions.go")
	if err := os.WriteFile(full, []byte(`package api
var generatedListRoutePermissions = map[string]string{
	"/v1/templates": "auth.template.read",
	"/v1/contacts":  "auth.contact.read",
}
`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := validateAuthListPermissionMappings(full, defs, nil); err != nil {
		t.Fatalf("full mapping must pass: %v", err)
	}

	missing := filepath.Join(dir, "missing.go")
	if err := os.WriteFile(missing, []byte(`package api
var generatedListRoutePermissions = map[string]string{
	"/v1/templates": "auth.template.read",
}
`), 0644); err != nil {
		t.Fatal(err)
	}
	err := validateAuthListPermissionMappings(missing, defs, nil)
	if err == nil || !strings.Contains(err.Error(), "/v1/contacts") {
		t.Fatalf("missing mapping must fail closed naming /v1/contacts, got %v", err)
	}

	if err := validateAuthListPermissionMappings("../modules/auth/api/route_permissions.go", authresources.All, moduleAPIExtension("auth", "oss").RouteReplacements); err != nil {
		t.Fatalf("committed auth mapping must cover every generated list route: %v", err)
	}
}
