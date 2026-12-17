package ceremony_test

// Wave-5 branding behavior proofs on isolated scratch Postgres:
// profile draft/publish versioning, platform -> partner -> app -> tenant
// inheritance and override restore, asset metadata/upload via ports, base
// domain challenge/verify/evidence/disable, and provider-port isolation
// (no real network or object-storage calls).

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
	"github.com/irovee/starter-base/httpx"
)

func wave5V7(t *testing.T) string {
	t.Helper()
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatal(err)
	}
	ms := time.Now().UnixMilli()
	b[0], b[1], b[2], b[3], b[4], b[5] = byte(ms>>40), byte(ms>>32), byte(ms>>24), byte(ms>>16), byte(ms>>8), byte(ms)
	b[6] = b[6]&0x0f | 0x70
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func wave5TestPool(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
	t.Helper()
	dsn := harnesstest.IsolatedDSN(t)
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	ctx := context.Background()
	for _, mig := range []string{
		"../../db/migrations/0001_auth_core.up.sql",
		"../../db/migrations/0002_auth_bulk.up.sql",
		"../../db/migrations/0003_fix_auth_bulk_digest_types.up.sql",
	} {
		ddl, err := os.ReadFile(mig)
		if err != nil {
			t.Fatalf("read %s: %v", mig, err)
		}
		if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS auth"); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(ddl)); err != nil {
			t.Fatalf("migrate %s: %v", mig, err)
		}
	}
	return ctx, pool, store.New(pool)
}

func seedWave5RealmAppTenant(t *testing.T, ctx context.Context, pool *pgxpool.Pool, realmID, appID, tenantID, partnerID, slug, name string) {
	t.Helper()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	if realmID != "" {
		exec(`INSERT INTO auth.identity_realms
			(id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by)
			VALUES ($1::uuid, 'local', 'https://auth.example.test', 'Realm', 'example.test', 'Realm', $2, 'active', $1::uuid, $1::uuid)`,
			realmID, "realm-"+strings.ReplaceAll(realmID, "-", "")[:12])
	}
	if appID != "" && realmID != "" {
		if partnerID != "" {
			exec(`INSERT INTO auth.applications
				(id, name, slug, realm_id, status, workspace_mode, signup_mode, partner_id, created_by, updated_by)
				VALUES ($1::uuid, $2, $3, $4::uuid, 'active', 'multitenant', 'disabled', $5::uuid, $1::uuid, $1::uuid)`,
				appID, name+" App", slug+"-app", realmID, partnerID)
		} else {
			exec(`INSERT INTO auth.applications
				(id, name, slug, realm_id, status, workspace_mode, signup_mode, created_by, updated_by)
				VALUES ($1::uuid, $2, $3, $4::uuid, 'active', 'multitenant', 'disabled', $1::uuid, $1::uuid)`,
				appID, name+" App", slug+"-app", realmID)
		}
	}
	if tenantID != "" {
		if partnerID != "" {
			exec(`INSERT INTO auth.tenants
				(id, name, slug, app_id, active, partner_id)
				VALUES ($1::uuid, $2, $3, $4::uuid, true, $5::uuid)`,
				tenantID, name, slug, appID, partnerID)
		} else {
			exec(`INSERT INTO auth.tenants
				(id, name, slug, app_id, active)
				VALUES ($1::uuid, $2, $3, $4::uuid, true)`,
				tenantID, name, slug, appID)
		}
	}
}

func wave5Claims(subject string) *httpx.Claims {
	c := &httpx.Claims{}
	c.Subject = subject
	return c
}

func wave5PlatformClaims(subject string) context.Context {
	claims := wave5Claims(subject)
	claims.PlatformAdmin = true
	return httpx.WithClaims(context.Background(), claims)
}

func wave5PartnerClaims(partnerID, subject string) context.Context {
	claims := wave5Claims(subject)
	claims.PartnerAdmin = true
	claims.PartnerID = partnerID
	return httpx.WithClaims(context.Background(), claims)
}

func wave5AppClaims(appID, subject string) context.Context {
	claims := wave5Claims(subject)
	claims.ScopeType = "app"
	claims.AppID = appID
	return httpx.WithClaims(context.Background(), claims)
}

func wave5TenantClaims(tenantID, subject string) context.Context {
	claims := wave5Claims(subject)
	claims.ScopeType = "tenant"
	claims.TenantID = tenantID
	return httpx.WithClaims(context.Background(), claims)
}

type wave5AssetStore struct {
	objects map[string][]byte
	types   map[string]string
	puts    int
}

func (s *wave5AssetStore) Put(_ context.Context, key string, body io.Reader, mediaType string, _ int64, _ string) error {
	b, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	if s.objects == nil {
		s.objects = map[string][]byte{}
		s.types = map[string]string{}
	}
	s.objects[key] = b
	s.types[key] = mediaType
	s.puts++
	return nil
}

func (s *wave5AssetStore) Get(_ context.Context, _ string, key string) (io.ReadCloser, string, int64, error) {
	b, ok := s.objects[key]
	if !ok {
		return nil, "", 0, fmt.Errorf("missing object %s", key)
	}
	return io.NopCloser(bytes.NewReader(b)), s.types[key], int64(len(b)), nil
}

type wave5Publisher struct {
	profiles []ceremony.BrandingProfile
}

func (p *wave5Publisher) PublishVisual(_ context.Context, profile ceremony.BrandingProfile) error {
	p.profiles = append(p.profiles, profile)
	return nil
}

type wave5DNS struct {
	txt   map[string][]string
	cname map[string]string
	hosts map[string][]string
}

func (d *wave5DNS) LookupTXT(_ context.Context, name string) ([]string, error) {
	return append([]string(nil), d.txt[name]...), nil
}

func (d *wave5DNS) LookupCNAME(_ context.Context, name string) (string, error) {
	if v, ok := d.cname[name]; ok {
		return v, nil
	}
	return "", fmt.Errorf("no cname for %s", name)
}

func (d *wave5DNS) LookupHost(_ context.Context, name string) ([]string, error) {
	if v, ok := d.hosts[name]; ok {
		return append([]string(nil), v...), nil
	}
	return nil, fmt.Errorf("no host for %s", name)
}

func tinyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestBrandingLifecycleInheritanceAndRestore(t *testing.T) {
	ctx, pool, st := wave5TestPool(t)
	realmID, appID, tenantID, partnerID := wave5V7(t), wave5V7(t), wave5V7(t), wave5V7(t)
	seedWave5RealmAppTenant(t, ctx, pool, realmID, appID, tenantID, partnerID, "acme", "Acme")
	publisher := &wave5Publisher{}
	svc := ceremony.NewBrandingService(st, ceremony.BrandingOptions{Publisher: publisher, PublicBase: "https://auth.example.test/"})

	// Platform draft/publish: re-saving a draft updates the same version.
	platformCtx := wave5PlatformClaims("platform-admin")
	view, err := svc.Get(platformCtx)
	if err != nil {
		t.Fatal(err)
	}
	if view.HasOverride || view.Draft != nil || view.Published != nil || view.ScopeType != "platform" {
		t.Fatalf("initial platform view = %+v", view)
	}
	draft, err := svc.SaveDraft(platformCtx, ceremony.BrandingDraftInput{CompanyName: "Platform Co", PrimaryColor: "#111111"})
	if err != nil {
		t.Fatalf("save platform draft: %v", err)
	}
	if draft.Version != 1 || draft.State != "draft" {
		t.Fatalf("platform draft = %+v", draft)
	}
	draft2, err := svc.SaveDraft(platformCtx, ceremony.BrandingDraftInput{CompanyName: "Platform Co 2", PrimaryColor: "#111111"})
	if err != nil {
		t.Fatalf("update platform draft: %v", err)
	}
	if draft2.Version != 1 {
		t.Fatalf("draft update must reuse version 1, got %d", draft2.Version)
	}
	published, err := svc.Publish(platformCtx)
	if err != nil {
		t.Fatalf("publish platform: %v", err)
	}
	if published.Version != 1 || published.State != "published" || published.PublishedAt == nil {
		t.Fatalf("published platform = %+v", published)
	}
	if published.ProjectionStatus != "projected" || len(publisher.profiles) == 0 {
		t.Fatalf("platform publish projection = %q profiles=%d", published.ProjectionStatus, len(publisher.profiles))
	}
	if _, err := svc.Publish(platformCtx); err == nil {
		t.Fatal("publishing without a draft must fail")
	} else if be := asBrandingErrorForTest(err); be == nil || be.Code != "auth.branding.no_draft" {
		t.Fatalf("no-draft publish error = %v", err)
	}

	// Partner overlay.
	partnerCtx := wave5PartnerClaims(partnerID, "partner-admin")
	if _, err := svc.SavePartnerDraft(partnerCtx, partnerID, ceremony.BrandingDraftInput{CompanyName: "Partner Co", AccentColor: "#222222"}); err != nil {
		t.Fatalf("save partner draft: %v", err)
	}
	if _, err := svc.PublishPartner(partnerCtx, partnerID); err != nil {
		t.Fatalf("publish partner: %v", err)
	}

	// App overlay.
	appCtx := wave5AppClaims(appID, "app-admin")
	if _, err := svc.SaveAppDraft(appCtx, appID, ceremony.BrandingDraftInput{CompanyName: "App Co", SecondaryColor: "#333333"}); err != nil {
		t.Fatalf("save app draft: %v", err)
	}
	if _, err := svc.PublishApp(appCtx, appID); err != nil {
		t.Fatalf("publish app: %v", err)
	}

	// Tenant inherits platform -> partner -> app before overriding.
	tenantCtx := wave5TenantClaims(tenantID, "tenant-admin")
	tv, err := svc.Get(tenantCtx)
	if err != nil {
		t.Fatalf("tenant get: %v", err)
	}
	if tv.Effective == nil {
		t.Fatal("tenant view must include effective profile")
	}
	if tv.Effective.CompanyName != "App Co" || tv.Effective.PrimaryColor != "#111111" ||
		tv.Effective.SecondaryColor != "#333333" || tv.Effective.AccentColor != "#222222" ||
		tv.Effective.SourceScope != "app" {
		t.Fatalf("inherited effective = %+v", tv.Effective)
	}
	if tv.HasOverride {
		t.Fatalf("tenant must not have override yet: %+v", tv)
	}
	if _, err := svc.SaveDraft(tenantCtx, ceremony.BrandingDraftInput{CompanyName: "Tenant Co"}); err != nil {
		t.Fatalf("save tenant draft: %v", err)
	}
	if _, err := svc.Publish(tenantCtx); err != nil {
		t.Fatalf("publish tenant: %v", err)
	}
	tv, err = svc.Get(tenantCtx)
	if err != nil {
		t.Fatal(err)
	}
	if tv.Effective == nil || tv.Effective.CompanyName != "Tenant Co" || tv.Effective.PrimaryColor != "#111111" ||
		tv.Effective.SecondaryColor != "#333333" || tv.Effective.AccentColor != "#222222" ||
		tv.Effective.SourceScope != "tenant" {
		t.Fatalf("tenant override effective = %+v", tv.Effective)
	}
	if !tv.HasOverride || tv.Published == nil {
		t.Fatalf("tenant override view = %+v", tv)
	}

	// Restore inherited removes the tenant override and re-projects.
	restored, err := svc.RestoreInherited(tenantCtx)
	if err != nil {
		t.Fatalf("restore inherited: %v", err)
	}
	if restored.CompanyName != "App Co" || restored.SourceScope != "app" || restored.ProjectionStatus != "projected" {
		t.Fatalf("restored effective = %+v", restored)
	}
	tv, err = svc.Get(tenantCtx)
	if err != nil {
		t.Fatal(err)
	}
	if tv.HasOverride || tv.Draft != nil || tv.Published != nil {
		t.Fatalf("override must be removed: %+v", tv)
	}

	// Invalid color rejected before persistence.
	if _, err := svc.SaveDraft(tenantCtx, ceremony.BrandingDraftInput{PrimaryColor: "red"}); err == nil {
		t.Fatal("invalid color must be rejected")
	} else if be := asBrandingErrorForTest(err); be == nil || be.Kind != ceremony.BrandingErrorValidation {
		t.Fatalf("invalid color error = %v", err)
	}
}

func asBrandingErrorForTest(err error) *ceremony.BrandingError {
	var be *ceremony.BrandingError
	if err != nil && assertAs(err, &be) {
		return be
	}
	return nil
}

func assertAs(err error, target **ceremony.BrandingError) bool {
	for err != nil {
		if e, ok := err.(*ceremony.BrandingError); ok {
			*target = e
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

func TestBrandingAssetsUploadPublishAndReferences(t *testing.T) {
	ctx, pool, st := wave5TestPool(t)
	realmID, appID, tenantID := wave5V7(t), wave5V7(t), wave5V7(t)
	seedWave5RealmAppTenant(t, ctx, pool, realmID, appID, tenantID, "", "assets", "Assets")
	assets := &wave5AssetStore{}
	svc := ceremony.NewBrandingService(st, ceremony.BrandingOptions{Assets: assets, PublicBase: "https://auth.example.test"})
	tenantCtx := wave5TenantClaims(tenantID, "tenant-admin")

	body := tinyPNG(t)
	asset, err := svc.Upload(tenantCtx, ceremony.BrandingAssetLogoLight, "logo.png", "image/png", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("upload asset: %v", err)
	}
	if asset.Kind != ceremony.BrandingAssetLogoLight || asset.Status != "draft" || asset.Size != int64(len(body)) {
		t.Fatalf("asset = %+v", asset)
	}
	if !strings.HasPrefix(asset.StoreKey, tenantID+"/branding/logo_light/") || assets.puts != 1 {
		t.Fatalf("asset store key=%q puts=%d", asset.StoreKey, assets.puts)
	}
	if _, err := svc.Upload(tenantCtx, "banner", "x.png", "image/png", bytes.NewReader(body)); err == nil {
		t.Fatal("invalid asset kind must be rejected")
	}
	if _, err := svc.Upload(tenantCtx, ceremony.BrandingAssetFavicon, "x.png", "image/png", bytes.NewReader([]byte("not an image"))); err == nil {
		t.Fatal("invalid image bytes must be rejected")
	}

	// Metadata-only registration validates without touching object storage.
	reg, err := svc.RegisterAsset(tenantCtx, ceremony.BrandingAssetLogoDark, "image/png",
		tenantID+"/branding/logo_dark/abc.png", strings.Repeat("a", 64), 42)
	if err != nil {
		t.Fatalf("register asset metadata: %v", err)
	}
	if reg.ID == "" || reg.Status != "draft" {
		t.Fatalf("registered asset = %+v", reg)
	}

	// Draft may reference an asset owned by the same scope/kind; publish
	// promotes it and the public asset endpoint opens it via the port.
	draft, err := svc.SaveDraft(tenantCtx, ceremony.BrandingDraftInput{
		CompanyName: "Assets Co", LogoLightAsset: asset.ID,
	})
	if err != nil {
		t.Fatalf("save draft with asset: %v", err)
	}
	if !strings.HasSuffix(draft.LogoLightURL, "/v1/public/branding/assets/"+asset.ID) {
		t.Fatalf("decorated logo url = %q", draft.LogoLightURL)
	}
	published, err := svc.Publish(tenantCtx)
	if err != nil {
		t.Fatalf("publish with asset: %v", err)
	}
	if published.LogoLightAsset != asset.ID {
		t.Fatalf("published asset id = %q", published.LogoLightAsset)
	}
	rc, mediaType, size, ok, err := svc.OpenPublishedAsset(ctx, asset.ID)
	if err != nil || !ok {
		t.Fatalf("open published asset ok=%v err=%v", ok, err)
	}
	gotBody, _ := io.ReadAll(rc)
	_ = rc.Close()
	if mediaType != "image/png" || size != int64(len(body)) || !bytes.Equal(gotBody, body) {
		t.Fatalf("asset bytes mismatch media=%q size=%d", mediaType, size)
	}

	// Wrong-scope or wrong-kind references fail validation.
	if _, err := svc.SaveDraft(tenantCtx, ceremony.BrandingDraftInput{CompanyName: "Bad", FaviconAsset: asset.ID}); err == nil {
		t.Fatal("wrong-kind asset reference must be rejected")
	} else if be := asBrandingErrorForTest(err); be == nil || be.Code != "auth.branding.invalid_asset_reference" {
		t.Fatalf("wrong-kind asset error = %v", err)
	}
}

func TestBrandingBaseDomainVerificationEvidenceAndRotate(t *testing.T) {
	ctx, pool, st := wave5TestPool(t)
	realmID, appID, tenantID, partnerID := wave5V7(t), wave5V7(t), wave5V7(t), wave5V7(t)
	seedWave5RealmAppTenant(t, ctx, pool, realmID, appID, tenantID, partnerID, "domains", "Domains")
	dns := &wave5DNS{
		txt:   map[string][]string{},
		cname: map[string]string{},
		hosts: map[string][]string{},
	}
	scopes := ceremony.NewBrandingService(st, ceremony.BrandingOptions{})
	domainSvc := ceremony.NewBrandingDomainService(st, scopes, ceremony.BrandingDomainOptions{
		Resolver: dns,
		Policy:   ceremony.BrandingDomainVerificationPolicy{AddressTargets: []string{"174.138.123.249"}},
	})
	partnerCtx := wave5PartnerClaims(partnerID, "partner-admin")

	// Tenant scope may not manage base domains.
	tenantCtx := wave5TenantClaims(tenantID, "tenant-admin")
	if _, err := domainSvc.Create(tenantCtx, "", "example.com"); err == nil {
		t.Fatal("tenant scope base-domain creation must be rejected")
	} else if be := asBrandingErrorForTest(err); be == nil || be.Code != "auth.branding.base_domain_scope_invalid" {
		t.Fatalf("tenant scope error = %v", err)
	}

	created, err := domainSvc.Create(partnerCtx, "", "Example.COM.")
	if err != nil {
		t.Fatalf("create base domain: %v", err)
	}
	if created.BaseDomain != "example.com" || created.Status != "pending_verification" ||
		created.WildcardReady || created.ChallengeName != "_pebblemonk-brand.example.com" ||
		!strings.HasPrefix(created.ChallengeValue, "pebblemonk-verification=") {
		t.Fatalf("created base domain = %+v", created)
	}
	if _, err := domainSvc.Create(partnerCtx, "", "example.com"); err == nil {
		t.Fatal("duplicate base domain must conflict")
	} else if be := asBrandingErrorForTest(err); be == nil || be.Kind != ceremony.BrandingErrorConflict {
		t.Fatalf("duplicate base domain error = %v", err)
	}
	// Without matching DNS records verification fails closed.
	if _, err := domainSvc.Verify(partnerCtx, "", created.ID); err == nil {
		t.Fatal("verify without DNS evidence must fail")
	} else if be := asBrandingErrorForTest(err); be == nil || be.Code != "auth.branding.dns_challenge_missing" {
		t.Fatalf("verify mismatch error = %v", err)
	}

	// Rotate challenge replaces the one-time secret and resets state.
	rotated, err := domainSvc.RotateChallenge(partnerCtx, "", created.ID, "ownership review")
	if err != nil {
		t.Fatalf("rotate challenge: %v", err)
	}
	if rotated.ChallengeValue == created.ChallengeValue || rotated.Status != "pending_verification" {
		t.Fatalf("rotated = %+v", rotated)
	}
	dns.txt[rotated.ChallengeName] = []string{rotated.ChallengeValue}
	dns.hosts["example.com"] = []string{"174.138.123.249"}
	for _, host := range []string{
		"pebblemonk-routing-check.example.com",
		"pebblemonk-routing-check.site.example.com",
	} {
		dns.hosts[host] = []string{"174.138.123.249"}
	}
	verified, err := domainSvc.Verify(partnerCtx, "", created.ID)
	if err != nil {
		t.Fatalf("verify base domain: %v", err)
	}
	if verified.Status != "verified" || !verified.WildcardReady ||
		verified.VerificationMethod != "txt" || verified.VerifiedAt == nil {
		t.Fatalf("verified base domain = %+v", verified)
	}

	// Evidence requires verified + wildcard-ready and covering hostname.
	ev, err := domainSvc.VerifiedEvidence(partnerCtx, "", created.ID)
	if err != nil || ev.ID != created.ID {
		t.Fatalf("verified evidence = %+v err=%v", ev, err)
	}
	resolved, err := domainSvc.ResolveVerifiedEvidence(partnerCtx, "", "school.example.com")
	if err != nil || resolved.ID != created.ID {
		t.Fatalf("resolved evidence = %+v err=%v", resolved, err)
	}
	if _, err := domainSvc.ResolveVerifiedEvidence(partnerCtx, "", "unrelated.com"); err == nil {
		t.Fatal("unrelated hostname must not resolve evidence")
	}

	// A second verified partner domain that also covers the hostname makes
	// resolution ambiguous (fail closed).
	second, err := domainSvc.Create(partnerCtx, "", "school.example.com")
	if err != nil {
		t.Fatalf("create second base domain: %v", err)
	}
	dns.txt[second.ChallengeName] = []string{second.ChallengeValue}
	dns.hosts["school.example.com"] = []string{"174.138.123.249"}
	for _, host := range []string{
		"pebblemonk-routing-check.school.example.com",
		"pebblemonk-routing-check.site.school.example.com",
	} {
		dns.hosts[host] = []string{"174.138.123.249"}
	}
	if _, err := domainSvc.Verify(partnerCtx, "", second.ID); err != nil {
		t.Fatalf("verify second base domain: %v", err)
	}
	if _, err := domainSvc.ResolveVerifiedEvidence(partnerCtx, "", "api.school.example.com"); err == nil {
		t.Fatal("covering verified domains must fail ambiguous")
	} else if be := asBrandingErrorForTest(err); be == nil || be.Kind != ceremony.BrandingErrorConflict {
		t.Fatalf("ambiguous evidence error = %v", err)
	}

	// Disable is idempotent and removes evidence.
	if err := domainSvc.Disable(partnerCtx, "", created.ID); err != nil {
		t.Fatalf("disable base domain: %v", err)
	}
	if err := domainSvc.Disable(partnerCtx, "", created.ID); err != nil {
		t.Fatalf("disable base domain idempotent: %v", err)
	}
	if _, err := domainSvc.Verify(partnerCtx, "", created.ID); err == nil {
		t.Fatal("disabled base domain must not verify")
	}
}

func TestBrandingReconcilerUpdatesDNSHealth(t *testing.T) {
	ctx, pool, st := wave5TestPool(t)
	realmID, appID, tenantID, partnerID := wave5V7(t), wave5V7(t), wave5V7(t), wave5V7(t)
	seedWave5RealmAppTenant(t, ctx, pool, realmID, appID, tenantID, partnerID, "reconcile", "Reconcile")
	dns := &wave5DNS{txt: map[string][]string{}, cname: map[string]string{}, hosts: map[string][]string{}}
	scopes := ceremony.NewBrandingService(st, ceremony.BrandingOptions{})
	domainSvc := ceremony.NewBrandingDomainService(st, scopes, ceremony.BrandingDomainOptions{
		Resolver: dns,
		Policy:   ceremony.BrandingDomainVerificationPolicy{CNAMETargets: []string{"edge.sites.example.net"}},
	})
	partnerCtx := wave5PartnerClaims(partnerID, "partner-admin")
	created, err := domainSvc.Create(partnerCtx, "", "example.com")
	if err != nil {
		t.Fatal(err)
	}
	reconciler := ceremony.NewBrandingDomainReconciler(st, domainSvc, time.Second, 10)
	reconciler.FailureThreshold = 2
	if err := reconciler.ReconcileOnce(ctx); err != nil {
		t.Fatalf("reconcile pending without records: %v", err)
	}
	// Missing records recur; the second pass crosses the failure threshold
	// and suspends DNS routing for the domain.
	if err := reconciler.ReconcileOnce(ctx); err != nil {
		t.Fatalf("second reconcile: %v", err)
	}
	d, found, err := st.GetBrandingBaseDomain(ctx, st.Pool(), "partner", partnerID, created.ID)
	if err != nil || !found {
		t.Fatalf("load reconciled domain found=%v err=%v", found, err)
	}
	if d.Status != "suspended_dns" || d.WildcardReady || d.DnsFailureCount < 2 {
		t.Fatalf("reconciled domain = %+v", d)
	}
}
