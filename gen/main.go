// Command irovee-gen emits .gen.go family files for resource definitions.
//
// Usage (from repo root):
//
//	go run github.com/irovee/irovee/gen all
//	go run github.com/irovee/irovee/gen notification
//
// Discovery mirrors monkgen: scan irovee/modules/<module>/domain/*/
// resource_definition.go (no hand-written list), export values via a
// generated helper program (imports domain packages, dumps JSON),
// then emit per-resource artifacts. Adding a resource = adding its
// folder; the next gen run picks it up.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	eegen "github.com/irovee/starter-base-ee/gen"
	"github.com/irovee/starter-base/metadata"
	"github.com/irovee/starter-base/resource"
)

// resourcePkg is one discovered domain package.
type resourcePkg struct {
	module  string
	name    string
	dir     string
	import_ string
}

// discover scans irovee/modules/<scope>/domain/*/resource_definition.go.
func discover(root, scope string) ([]resourcePkg, error) {
	base := filepath.Join(root, "modules")
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil, err
	}
	var out []resourcePkg
	for _, mod := range entries {
		if !mod.IsDir() || (scope != "all" && mod.Name() != scope) {
			continue
		}
		domainDir := filepath.Join(base, mod.Name(), "domain")
		ress, err := os.ReadDir(domainDir)
		if err != nil {
			continue
		}
		for _, res := range ress {
			if !res.IsDir() || res.Name() == "resources" {
				continue
			}
			defPath := filepath.Join(domainDir, res.Name(), "resource_definition.go")
			if _, err := os.Stat(defPath); err != nil {
				continue
			}
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, defPath, nil, parser.PackageClauseOnly)
			if err != nil {
				return nil, fmt.Errorf("gen %s: %w", defPath, err)
			}
			out = append(out, resourcePkg{
				module:  mod.Name(),
				name:    res.Name(),
				dir:     filepath.Join(domainDir, res.Name()),
				import_: fmt.Sprintf("github.com/irovee/irovee/modules/%s/domain/%s", mod.Name(), res.Name()),
			})
			_ = f
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].module != out[j].module {
			return out[i].module < out[j].module
		}
		return out[i].name < out[j].name
	})
	return out, nil
}

// exportJSON mirrors monkgen's helper-program approach: write a temp
// main package importing each domain package by discovered path,
// run it, decode ResourceDefinitions as JSON.
func exportJSON(pkgs []resourcePkg) ([]metadata.ResourceDefinition, error) {
	dir, err := os.MkdirTemp("", "irovee-gen")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	var imports, entries strings.Builder
	for i, p := range pkgs {
		fmt.Fprintf(&imports, "\tresource%d %q\n", i, p.import_)
		fmt.Fprintf(&entries, "\t\t{Module: %q, Resource: resource%d.ResourceDefinition},\n", p.module, i)
	}
	helper := fmt.Sprintf(`package main

import (
	"encoding/json"
	"os"

	"github.com/irovee/starter-base/metadata"
%s
)

type exported struct {
	Module   string
	Resource metadata.ResourceDefinition
}

func main() {
	resources := []exported{
%s	}
	if err := json.NewEncoder(os.Stdout).Encode(resources); err != nil {
		panic(err)
	}
}
`, imports.String(), entries.String())
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(helper), 0644); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module irovee-gen-export\n\ngo 1.25\n"), 0644); err != nil {
		return nil, err
	}
	repoRoot, _ := filepath.Abs(".")
	if _, err := os.Stat(filepath.Join(repoRoot, "irovee", "modules")); err != nil {
		// running from inside irovee/
		repoRoot, _ = filepath.Abs("..")
	}
	cmd := exec.Command("go", "mod", "edit",
		"-replace=github.com/irovee/starter-base="+filepath.Join(repoRoot, "starter-base"),
		"-replace=github.com/irovee/irovee="+filepath.Join(repoRoot, "irovee"))
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("gen replace: %v: %s", err, out)
	}
	for _, p := range pkgs {
		_ = p
	}
	cmd = exec.Command("go", "mod", "tidy")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("gen tidy: %v: %s", out, err)
	}
	cmd = exec.Command("go", "run", ".")
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("gen export: %v: %s", err, stderr.String())
	}
	var exported []struct {
		Module   string
		Resource metadata.ResourceDefinition
	}
	if err := json.Unmarshal(stdout.Bytes(), &exported); err != nil {
		return nil, fmt.Errorf("gen decode: %w", err)
	}
	out := make([]metadata.ResourceDefinition, 0, len(exported))
	for _, e := range exported {
		out = append(out, e.Resource)
	}
	return out, nil
}

func absPath(rel string) string {
	abs, err := filepath.Abs(rel)
	if err != nil {
		return rel
	}
	return abs
}

// emitRegistry writes domain/resources/registry.gen.go aggregating one
// module's definitions — the resources.All equivalent. Imports derived
// from discovery, never hand-listed.
func emitRegistry(module string, pkgs []resourcePkg) error {
	var mod []resourcePkg
	for _, p := range pkgs {
		if p.module == module {
			mod = append(mod, p)
		}
	}
	if len(mod) == 0 {
		return nil
	}
	mod0 := mod[0].dir
	// dir = <root>/modules/<m>/domain/<r> -> <root>/modules/<m>/domain/resources
	dir := filepath.Join(filepath.Dir(filepath.Dir(mod0)), "resources")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("// Code generated by starter-base. DO NOT EDIT.\n")
	fmt.Fprintf(&b, "// Generator: starter-base oss.v1 registry for %s\n", module)
	b.WriteString("package resources\n\nimport (\n")
	b.WriteString("\t\"github.com/irovee/starter-base/metadata\"\n")
	for i, p := range mod {
		fmt.Fprintf(&b, "\tresource%d %q\n", i, p.import_)
	}
	b.WriteString(")\n\nvar All = []metadata.ResourceDefinition{\n")
	for i := range mod {
		fmt.Fprintf(&b, "\tresource%d.ResourceDefinition,\n", i)
	}
	b.WriteString("}\n")
	return os.WriteFile(filepath.Join(dir, "registry.gen.go"), []byte(b.String()), 0644)
}

func main() {
	profile := "oss"
	args := os.Args[1:]
	filtered := args[:0]
	for _, a := range args {
		if strings.HasPrefix(a, "--profile=") {
			profile = strings.TrimPrefix(a, "--profile=")
			continue
		}
		filtered = append(filtered, a)
	}
	args = filtered
	if profile != "oss" && profile != "ee" && profile != "ee-only" {
		fmt.Fprintln(os.Stderr, "gen: unknown --profile (want oss|ee|ee-only):", profile)
		os.Exit(2)
	}
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: irovee-gen [--profile=oss|ee|ee-only] <module>|all")
		os.Exit(2)
	}
	root := "irovee"
	if _, err := os.Stat(root); err != nil {
		// allow running from inside irovee/
		root = "."
	}
	pkgs, err := discover(root, args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
	if len(pkgs) == 0 {
		fmt.Fprintln(os.Stderr, "gen: no resource definitions found")
		os.Exit(1)
	}
	defs, err := exportJSON(pkgs)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
	if len(defs) != len(pkgs) {
		fmt.Fprintln(os.Stderr, "gen: export count mismatch")
		os.Exit(1)
	}
	// ee-only: no OSS tree. Resource definitions under
	// irovee/modules/<mod>/domain/ remain the single source of truth
	// (translator-owned, EE-gen input + pilot base DDL), but no OSS
	// runtime is emitted: no per-resource projections, no registry,
	// no store/api/module wiring, no OSS tests. Only the EE tier
	// (overlays, tenant decorator, EE api) is generated.
	oss := profile != "ee-only"
	count := 0
	if oss {
		seen := map[string]bool{}
		for _, p := range pkgs {
			if !seen[p.module] {
				seen[p.module] = true
				if err := emitRegistry(p.module, pkgs); err != nil {
					fmt.Fprintln(os.Stderr, "gen registry:", err)
					os.Exit(1)
				}
			}
		}
	}
	// Per-resource type projections (entity/field/filter/relations/
	// columns) are shared inputs: the EE store binds them even when no
	// OSS tree exists, so they emit under every profile. Only the
	// registry above and the per-module runtime wiring below are
	// OSS-only.
	for i, p := range pkgs {
		def := defs[i]
		entity, err := resource.GenerateEntity(p.module, def, pkgName(p))
		if err != nil {
			fmt.Fprintln(os.Stderr, "gen entity:", err)
			os.Exit(1)
		}
		fields, err := resource.GenerateFields(p.module, def, pkgName(p))
		if err != nil {
			fmt.Fprintln(os.Stderr, "gen fields:", err)
			os.Exit(1)
		}
		filterPatch, err := resource.GenerateFilterPatch(p.module, def, pkgName(p))
		if err != nil {
			fmt.Fprintln(os.Stderr, "gen filter:", err)
			os.Exit(1)
		}
		relations, err := resource.GenerateRelations(p.module, def, pkgName(p))
		if err != nil {
			fmt.Fprintln(os.Stderr, "gen relations:", err)
			os.Exit(1)
		}
		columns, err := resource.GenerateColumns(p.module, def, pkgName(p))
		if err != nil {
			fmt.Fprintln(os.Stderr, "gen registry:", err)
			os.Exit(1)
		}
		for name, content := range map[string]string{
			"entity.gen.go":       entity,
			"field.gen.go":        fields,
			"filter_patch.gen.go": filterPatch,
			"relations.gen.go":    relations,
			"columns.gen.go":      columns,
		} {
			if err := os.WriteFile(filepath.Join(p.dir, name), []byte(content), 0644); err != nil {
				fmt.Fprintln(os.Stderr, "write", name+":", err)
				os.Exit(1)
			}
		}
		migration, err := resource.GenerateMigration(p.module, def)
		if err != nil {
			fmt.Fprintln(os.Stderr, "gen migration:", err)
			os.Exit(1)
		}
		_ = migration
		count++
	}
	// Per-module grouping (in-memory; needed by both profiles).
	byModule := map[string][]metadata.ResourceDefinition{}
	modOrder := []string{}
	idx := map[string][]resourcePkg{}
	for i, p := range pkgs {
		byModule[p.module] = append(byModule[p.module], defs[i])
		if _, ok := idx[p.module]; !ok {
			modOrder = append(modOrder, p.module)
		}
		idx[p.module] = append(idx[p.module], p)
	}
	_ = idx
	// Auth generated list routes are permission-guarded via the explicit
	// generatedListRoutePermissions table. Fail closed during generation
	// when a newly added Auth resource has no mapping, in addition to the
	// Auth api test that enforces the same invariant at runtime.
	if authDefs, ok := byModule["auth"]; ok {
		permPath := filepath.Join(moduleDir(root, "auth"), "api", "route_permissions.go")
		if err := validateAuthListPermissionMappings(permPath, authDefs, moduleAPIExtension("auth", "oss").RouteReplacements); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if oss {
		// Per-module OSS artifacts: store, api, module wiring.
		for _, mod := range modOrder {
			mdefs := byModule[mod]
			storeSrc, err := resource.GenerateStore(mod, mdefs, "github.com/irovee/irovee/modules/"+mod+"/domain")
			if err != nil {
				fmt.Fprintln(os.Stderr, "gen store:", err)
				os.Exit(1)
			}
			apiSrc, err := resource.GenerateAPIWithStoreExtension(mod, mdefs, "github.com/irovee/irovee/modules/"+mod+"/store", moduleAPIExtension(mod, "oss"))
			if err != nil {
				fmt.Fprintln(os.Stderr, "gen api:", err)
				os.Exit(1)
			}
			modSrc, err := resource.GenerateModuleWithExtension(mod, mdefs, moduleExtension(mod))
			if err != nil {
				fmt.Fprintln(os.Stderr, "gen module:", err)
				os.Exit(1)
			}
			createSrc, err := resource.GenerateCreate(mod, mdefs)
			if err != nil {
				fmt.Fprintln(os.Stderr, "gen create:", err)
				os.Exit(1)
			}
			swaggerSrc, err := resource.GenerateSwagger(mod, mdefs, "api")
			if err != nil {
				fmt.Fprintln(os.Stderr, "gen swagger:", err)
				os.Exit(1)
			}
			modDir := filepath.Join(moduleDir(rootOf(pkgs), mod))
			if err := os.WriteFile(filepath.Join(modDir, "store", "store.gen.go"), []byte(storeSrc), 0644); err != nil {
				fmt.Fprintln(os.Stderr, "write store:", err)
				os.Exit(1)
			}
			if err := os.WriteFile(filepath.Join(modDir, "store", "create.gen.go"), []byte(createSrc), 0644); err != nil {
				fmt.Fprintln(os.Stderr, "write create:", err)
				os.Exit(1)
			}
			if err := os.WriteFile(filepath.Join(modDir, "api", "api.gen.go"), []byte(apiSrc), 0644); err != nil {
				fmt.Fprintln(os.Stderr, "write api:", err)
				os.Exit(1)
			}
			if err := os.WriteFile(filepath.Join(modDir, "module.gen.go"), []byte(modSrc), 0644); err != nil {
				fmt.Fprintln(os.Stderr, "write module:", err)
				os.Exit(1)
			}
			if err := os.WriteFile(filepath.Join(modDir, "api", "swagger.gen.go"), []byte(swaggerSrc), 0644); err != nil {
				fmt.Fprintln(os.Stderr, "write swagger:", err)
				os.Exit(1)
			}
		}
	} // end if oss (ee-only skips all OSS emission)
	if profile == "ee" || profile == "ee-only" {
		if err := emitEE(root, pkgs, defs, byModule, modOrder, profile); err != nil {
			fmt.Fprintln(os.Stderr, "gen ee:", err)
			os.Exit(1)
		}
	}
	fmt.Printf("gen: %d resources\n", count)
}

// emitEE writes the EE tier: per-module overlay SQL files under
// irovee-ee/modules/<mod>/db/overlays/ and the tenant decorator.
// It runs under --profile=ee and --profile=ee-only. OSS output is
// untouched by it: emitEE never writes into irovee/modules.
// Under ee-only it additionally emits the module's store + api into
// the EE tree (no OSS tree exists for these modules) and points the
// decorator at the EE paths.
func emitEE(root string, pkgs []resourcePkg, defs []metadata.ResourceDefinition, byModule map[string][]metadata.ResourceDefinition, modOrder []string, profile string) error {
	for _, mod := range modOrder {
		spec, err := eegen.LoadSpec(eeSpecPath(root, mod), mod)
		if err != nil {
			return err
		}
		tenantSQL, err := eegen.GenerateOverlay(mod, byModule[mod], spec)
		if err != nil {
			return err
		}
		eeModDir := filepath.Join(eeModuleDir(root, mod))
		overDir := filepath.Join(eeModDir, "db", "overlays")
		if err := os.MkdirAll(overDir, 0755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(overDir, "0001_add_tenant.up.sql"), []byte(tenantSQL), 0644); err != nil {
			return err
		}
		partnerSQL, err := eegen.GeneratePartnerOverlay(mod, byModule[mod], spec)
		if err != nil {
			return err
		}
		partnerPath := filepath.Join(overDir, "0002_partner_scope.up.sql")
		if hasPartnerContent(spec) {
			if strings.TrimSpace(partnerSQL) == "" {
				return fmt.Errorf("gen ee: module %s declares partner scoping but generated empty partner overlay", mod)
			}
			if err := os.WriteFile(partnerPath, []byte(partnerSQL), 0644); err != nil {
				return err
			}
		} else if stale, _ := isStaleGenerated(partnerPath); stale {
			// No partner content: remove a previously generated
			// partner file so a removed PartnerScoped table does
			// not leave a stale overlay behind. Hand-written
			// files (no generator marker) are never touched.
			if err := os.Remove(partnerPath); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
		tenantDir := filepath.Join(eeModDir, "tenant")
		if err := os.MkdirAll(tenantDir, 0755); err != nil {
			return err
		}
		storePath := "github.com/irovee/irovee/modules/" + mod + "/store"
		apiPath := "github.com/irovee/irovee/modules/" + mod + "/api"
		if profile == "ee-only" {
			// No OSS tree: host the runtime store + api in the EE tree.
			eeStoreDir := filepath.Join(eeModDir, "store")
			if err := os.MkdirAll(eeStoreDir, 0755); err != nil {
				return err
			}
			storeSrc, err := resource.GenerateStore(mod, byModule[mod], "github.com/irovee/irovee/modules/"+mod+"/domain")
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(eeStoreDir, "store.gen.go"), []byte(storeSrc), 0644); err != nil {
				return err
			}
			createSrc, err := resource.GenerateCreate(mod, byModule[mod])
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(eeStoreDir, "create.gen.go"), []byte(createSrc), 0644); err != nil {
				return err
			}
			eeAPIDir := filepath.Join(eeModDir, "api")
			if err := os.MkdirAll(eeAPIDir, 0755); err != nil {
				return err
			}
			eeStorePath := "github.com/irovee/irovee-ee/modules/" + mod + "/store"
			eeAPIPath := "github.com/irovee/irovee-ee/modules/" + mod + "/api"
			eeAPISrc, err := resource.GenerateAPIWithStoreExtension(mod, byModule[mod], eeStorePath, moduleAPIExtension(mod, "oss"))
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(eeAPIDir, "api.gen.go"), []byte(eeAPISrc), 0644); err != nil {
				return err
			}
			swaggerSrc, err := resource.GenerateSwagger(mod, byModule[mod], "api")
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(eeAPIDir, "swagger.gen.go"), []byte(swaggerSrc), 0644); err != nil {
				return err
			}
			storePath = eeStorePath
			apiPath = eeAPIPath
		}
		decorator, err := eegen.GenerateDecoratorWithStore(mod, byModule[mod], "tenant", spec, storePath)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(tenantDir, "tenant.gen.go"), []byte(decorator), 0644); err != nil {
			return err
		}
		apiSrc, err := eegen.GenerateAPIWithBaseAPIExtension(mod, byModule[mod], "tenant", apiPath, moduleAPIExtension(mod, "ee"))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(tenantDir, "api.gen.go"), []byte(apiSrc), 0644); err != nil {
			return err
		}
		var _ = pkgs
	}
	return nil
}

// eeSpecPath locates the per-module EE spec: irovee-ee/modules/<mod>/ee.spec.yaml,
// resolved from the repo root regardless of CWD (mirrors root detection above).
func eeSpecPath(root, mod string) string {
	base := root
	if b, err := filepath.Abs(root); err == nil {
		base = b
	}
	// root points at irovee/ (or repo root + "/irovee"); EE tree is its sibling.
	eeRoot := filepath.Join(filepath.Dir(strings.TrimSuffix(base, string(filepath.Separator))), "irovee-ee")
	if _, err := os.Stat(filepath.Join(eeRoot, "modules")); err != nil {
		eeRoot = filepath.Join(base, "..", "irovee-ee")
	}
	return filepath.Join(eeRoot, "modules", mod, "ee.spec.yaml")
}

// eeModuleDir resolves irovee-ee/modules/<mod>, mirroring moduleDir.
func eeModuleDir(root, mod string) string {
	base := root
	if b, err := filepath.Abs(root); err == nil {
		base = b
	}
	eeRoot := filepath.Join(filepath.Dir(strings.TrimSuffix(base, string(filepath.Separator))), "irovee-ee")
	if _, err := os.Stat(filepath.Join(eeRoot, "modules")); err != nil {
		eeRoot = filepath.Join(base, "..", "irovee-ee")
	}
	return filepath.Join(eeRoot, "modules", mod)
}

// hasPartnerContent reports whether the EE spec declares any partner
// tier machinery. Without it the module is tenant-only and gets no
// partner overlay file.
func hasPartnerContent(spec eegen.OverlaySpec) bool {
	return len(spec.PartnerScoped) > 0 || len(spec.PartnerUnique) > 0 || len(spec.PartnerComposite) > 0
}

// isStaleGenerated reports whether path exists and carries the
// generator marker. Only generated files may be removed by emitEE.
func isStaleGenerated(path string) (bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	return strings.Contains(string(b), "Code generated by starter-base-ee. DO NOT EDIT."), nil
}

// rootOf derives the tree root from a discovered package dir:
// <root>/modules/<m>/domain/<r> -> <root>.
func rootOf(pkgs []resourcePkg) string {
	d := pkgs[0].dir
	// strip /modules/<m>/domain/<r>
	for i := 0; i < 4; i++ {
		d = filepath.Dir(d)
	}
	return d
}

// moduleDir joins root + modules/<mod>.
func moduleDir(root, mod string) string {
	return filepath.Join(root, "modules", mod)
}

// pkgName derives the Go package name from the directory (matches the
// resource_definition.go package clause by convention).
func pkgName(p resourcePkg) string {
	base := filepath.Base(p.dir)
	// directory name == package name in this tree
	return base
}
