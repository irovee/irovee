package api_test

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irovee/starter-base/httpx"

	authmod "github.com/irovee/irovee/modules/auth"
	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

var protocolAPIEnvKeys = []string{
	"IROVEE_AUTH_FEDERATION_SAML_ENABLED", "IROVEE_AUTH_FEDERATION_SAML_ALLOWED_CONNECTIONS",
	"IROVEE_AUTH_FEDERATION_SAML_SP_ENTITY_ID", "IROVEE_AUTH_FEDERATION_SAML_ACS_URL",
	"IROVEE_AUTH_FEDERATION_SAML_SSO_URL", "IROVEE_AUTH_FEDERATION_SAML_IDP_CERTIFICATE_PEM",
	"IROVEE_AUTH_FEDERATION_SAML_NAME_ID_FORMAT", "IROVEE_AUTH_FEDERATION_SAML_REDIRECT_ORIGINS",
	"IROVEE_AUTH_FEDERATION_SAML_EMAIL_LINKING", "IROVEE_AUTH_FEDERATION_SAML_JIT_PROVISIONING",
	"IROVEE_AUTH_FEDERATION_SAML_EMAIL_ATTRIBUTE", "IROVEE_AUTH_FEDERATION_SAML_EMAIL_VERIFIED_ATTRIBUTE",
	"IROVEE_AUTH_FEDERATION_SAML_DISPLAY_NAME_ATTRIBUTE", "IROVEE_AUTH_FEDERATION_SAML_SIGNATURE_ALGORITHM",
	"IROVEE_AUTH_FEDERATION_SAML_SP_PRIVATE_KEY_SECRET_REF", "IROVEE_AUTH_FEDERATION_SAML_REQUEST_SIGNING_ALGORITHM",
	"IROVEE_AUTH_FEDERATION_LDAP_ENABLED", "IROVEE_AUTH_FEDERATION_LDAP_GATEWAY_URL",
	"IROVEE_AUTH_FEDERATION_LDAP_TIMEOUT", "IROVEE_AUTH_FEDERATION_LDAP_MAX_REQUEST_BYTES",
	"IROVEE_AUTH_FEDERATION_LDAP_MAX_RESPONSE_BYTES", "IROVEE_AUTH_FEDERATION_LDAP_CREDENTIAL_SECRET_REF",
	"IROVEE_AUTH_FEDERATION_LDAP_ALLOWED_CONNECTIONS", "IROVEE_AUTH_FEDERATION_LDAP_ALLOWED_APPLICATIONS",
	"IROVEE_AUTH_FEDERATION_LDAP_PROFILE", "IROVEE_AUTH_FEDERATION_LDAP_SEARCH_BASE",
	"IROVEE_AUTH_FEDERATION_LDAP_FILTER_KEY", "IROVEE_AUTH_FEDERATION_LDAP_STABLE_IDENTIFIER",
	"IROVEE_AUTH_FEDERATION_LDAP_ATTRIBUTES", "IROVEE_AUTH_FEDERATION_LDAP_GROUP_ALLOWLIST",
	"IROVEE_AUTH_FEDERATION_LDAP_EMAIL_LINKING", "IROVEE_AUTH_FEDERATION_LDAP_JIT_PROVISIONING",
	"IROVEE_AUTH_FEDERATION_LDAP_REDIRECT_ORIGINS",
	"IROVEE_AUTH_FEDERATION_SCIM_ENABLED", "IROVEE_AUTH_FEDERATION_SCIM_ALLOWED_CONNECTIONS",
	"IROVEE_AUTH_TOKEN_SECRET", "IROVEE_AUTH_PEPPER", "IROVEE_BOOTSTRAP_PEPPER",
	"IROVEE_AUTH_FEDERATION_TIMEOUT", "IROVEE_AUTH_FEDERATION_MAX_RESPONSE_BYTES",
	"IROVEE_AUTH_FEDERATION_JWKS_CACHE_TTL", "IROVEE_AUTH_FEDERATION_ID_TOKEN_CLOCK_SKEW",
	"IROVEE_AUTH_FEDERATION_REQUIRE_VERIFIED_EMAIL", "IROVEE_AUTH_FEDERATION_METADATA_URL",
	"IROVEE_AUTH_FEDERATION_JWKS_URI", "IROVEE_AUTH_FEDERATION_CLIENT_ID",
	"IROVEE_AUTH_FEDERATION_CLIENT_SECRET", "IROVEE_FEDERATION_SECRETS_DIR",
	"IROVEE_FEDERATION_VAULT_BASE_URL", "IROVEE_FEDERATION_VAULT_TOKEN",
	"IROVEE_FEDERATION_VAULT_TIMEOUT", "IROVEE_FEDERATION_VAULT_MAX_RESPONSE_BYTES",
}

func clearProtocolAPIEnv(t *testing.T) {
	t.Helper()
	for _, key := range protocolAPIEnvKeys {
		t.Setenv(key, "")
	}
}

func protocolAPIBuildRoutes(t *testing.T, st *store.Store, file map[string]string) http.Handler {
	t.Helper()
	cfg, err := authmod.RuntimeAuthConfigFrom(file)
	if err != nil {
		t.Fatalf("runtime auth config: %v", err)
	}
	opts, err := authmod.BuildWave5MountOptions(cfg)
	if err != nil {
		t.Fatalf("build wave5 options: %v", err)
	}
	return api.NewWithConfig(st, cfg.Ceremony, cfg.WebAuthn, cfg.Issuer).WithWave5MountOptions(opts).Routes()
}

func protocolAPIJSONRequest(method, target, body string) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	return req
}

func protocolAPIErrorCode(t *testing.T, body string) string {
	t.Helper()
	var payload struct {
		Code  string          `json:"code"`
		Error json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("decode error body %q: %v", body, err)
	}
	if strings.TrimSpace(payload.Code) != "" {
		return payload.Code
	}
	var nested struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(payload.Error, &nested); err == nil && nested.Code != "" {
		return nested.Code
	}
	var text string
	_ = json.Unmarshal(payload.Error, &text)
	if text != "" {
		return text
	}
	return ""
}

func protocolAPICreateDomainConnection(t *testing.T, st *store.Store, key, protocol, issuer, domain string) *ceremony.IdentityConnectionView {
	t.Helper()
	svc, err := ceremony.NewIdentityConnectionService(st, ceremony.Config{TokenSecret: fedAPISecret})
	if err != nil {
		t.Fatal(err)
	}
	actor := ceremony.FederationActor{
		TenantID: fedAPITenant, ApplicationID: fedAPIApp, RealmID: fedAPIRealm, Subject: fedAPISubject,
	}
	conn, err := svc.CreateIdentityConnection(context.Background(), actor, ceremony.IdentityConnectionCreateRequest{
		ConnectionKey: key, Protocol: protocol, Issuer: issuer, ClientID: fedAPIClient, Status: "active",
	})
	if err != nil {
		t.Fatalf("create identity connection %s: %v", key, err)
	}
	dom, err := svc.AddIdentityConnectionDomain(context.Background(), actor, conn.ID, domain)
	if err != nil {
		t.Fatalf("add identity connection domain: %v", err)
	}
	if _, err := svc.VerifyIdentityConnectionDomain(context.Background(), actor, conn.ID, dom.ID, dom.VerificationToken); err != nil {
		t.Fatalf("verify identity connection domain: %v", err)
	}
	return conn
}

func TestFederationProtocolRoutesDisabledFailClosed(t *testing.T) {
	clearProtocolAPIEnv(t)
	_, st := fedAPIPool(t)
	routes := protocolAPIBuildRoutes(t, st, map[string]string{"auth_token_secret": fedAPISecret})

	for _, path := range []string{
		"/v1/federation/saml/login",
		"/v1/federation/saml/start",
		"/v1/federation/saml/acs",
		"/v1/federation/ldap/login",
		"/v1/federation/ldap/authenticate",
	} {
		rec := fedAPIServe(routes, protocolAPIJSONRequest(http.MethodPost, path, `{}`))
		if rec.Code != http.StatusForbidden || protocolAPIErrorCode(t, rec.Body.String()) != "federation.protocol_disabled" {
			t.Fatalf("disabled %s = %d body=%s", path, rec.Code, rec.Body.String())
		}
	}
	rec := fedAPIServe(routes, httptest.NewRequest(http.MethodGet, "/v1/scim/v2/0198f1a4-7c0e-7f31-8f31-8f318f318f31/Users", nil))
	if rec.Code != http.StatusForbidden || protocolAPIErrorCode(t, rec.Body.String()) != ceremony.SCIMCodeFeatureDisabled {
		t.Fatalf("disabled SCIM users = %d body=%s", rec.Code, rec.Body.String())
	}
	// SCIM admin routes stay permission-wrapped and fail closed without claims.
	adminPath := "/v1/scim/connections/0198f1a4-7c0e-7f31-8f31-8f318f318f31"
	rec = fedAPIServe(routes, httptest.NewRequest(http.MethodGet, adminPath, nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("SCIM admin without claims = %d body=%s", rec.Code, rec.Body.String())
	}
	claimsWith := func(permissions ...string) *httpx.Claims {
		claims := &httpx.Claims{
			TenantID: fedAPITenant, AppID: fedAPIApp, RealmID: fedAPIRealm, ScopeType: "tenant",
			Permissions: append([]string(nil), permissions...),
		}
		claims.Subject = fedAPISubject
		return claims
	}
	req := httptest.NewRequest(http.MethodGet, adminPath, nil)
	req = req.WithContext(httpx.WithClaims(req.Context(), claimsWith(api.PermissionSCIMManage)))
	rec = fedAPIServe(routes, req)
	if rec.Code != http.StatusForbidden || protocolAPIErrorCode(t, rec.Body.String()) != "auth.permission_denied" {
		t.Fatalf("SCIM admin read with manage-only = %d body=%s", rec.Code, rec.Body.String())
	}
	req = httptest.NewRequest(http.MethodPut, adminPath, strings.NewReader(`{`))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(httpx.WithClaims(req.Context(), claimsWith(api.PermissionSCIMRead)))
	rec = fedAPIServe(routes, req)
	if rec.Code != http.StatusForbidden || protocolAPIErrorCode(t, rec.Body.String()) != "auth.permission_denied" {
		t.Fatalf("SCIM admin write with read-only = %d body=%s", rec.Code, rec.Body.String())
	}
}

type protocolSAMLSigner struct {
	key     *rsa.PrivateKey
	certPEM string
}

func newProtocolSAMLSigner(t *testing.T) *protocolSAMLSigner {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(now.UnixNano()),
		Subject:      pkix.Name{CommonName: "protocol-api-saml-idp"},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(2 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return &protocolSAMLSigner{
		key:     key,
		certPEM: string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})),
	}
}

type protocolSAMLResponseParams struct {
	RequestID   string
	Issuer      string
	SPEntityID  string
	ACSURL      string
	Subject     string
	Email       string
	DisplayName string
	AssertionID string
	ResponseID  string
	Now         time.Time
	Signed      bool
	Signer      *protocolSAMLSigner
}

func samlTestAttrEscape(value string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", "\"", "&quot;", "\t", "&#x9;", "\n", "&#xA;", "\r", "&#xD;")
	return replacer.Replace(value)
}

func samlTestTextEscape(value string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\r", "&#xD;")
	return replacer.Replace(value)
}

// buildProtocolSAMLResponse constructs one signed SAML Response using the
// exact exclusive-c14n serialization expected by the ceremony validator.
func buildProtocolSAMLResponse(t *testing.T, p protocolSAMLResponseParams) string {
	t.Helper()
	const (
		nsProtocol  = "urn:oasis:names:tc:SAML:2.0:protocol"
		nsAssertion = "urn:oasis:names:tc:SAML:2.0:assertion"
		nsDS        = "http://www.w3.org/2000/09/xmldsig#"
		nsC14N      = "http://www.w3.org/2001/10/xml-exc-c14n#"
		nsEnveloped = "http://www.w3.org/2000/09/xmldsig#enveloped-signature"
		nsRSA256    = "http://www.w3.org/2001/04/xmldsig-more#rsa-sha256"
		nsSHA256    = "http://www.w3.org/2001/04/xmlenc#sha256"
		nameIDFmt   = "urn:oasis:names:tc:SAML:2.0:nameid-format:persistent"
		bearer      = "urn:oasis:names:tc:SAML:2.0:cm:bearer"
		statusOK    = "urn:oasis:names:tc:SAML:2.0:status:Success"
		authnCtx    = "urn:oasis:names:tc:SAML:2.0:ac:classes:PasswordProtectedTransport"
	)
	now := p.Now.UTC()
	if now.IsZero() {
		now = time.Now().UTC()
	}
	issue := now.Format(time.RFC3339)
	expiry := now.Add(5 * time.Minute).Format(time.RFC3339)
	if p.AssertionID == "" {
		p.AssertionID = "_assert-" + big.NewInt(time.Now().UnixNano()).String()
	}
	if p.ResponseID == "" {
		p.ResponseID = "_resp-" + big.NewInt(time.Now().UnixNano()).String()
	}
	if p.Subject == "" {
		p.Subject = "saml-api-subject"
	}
	if p.DisplayName == "" {
		p.DisplayName = "SAML API User"
	}
	attr := samlTestAttrEscape
	text := samlTestTextEscape
	canonicalAssertion := `<saml:Assertion xmlns:saml="` + nsAssertion + `" ID="` + attr(p.AssertionID) + `" IssueInstant="` + attr(issue) + `" Version="2.0">` +
		`<saml:Issuer>` + text(p.Issuer) + `</saml:Issuer>` +
		`<saml:Subject><saml:NameID Format="` + nameIDFmt + `">` + text(p.Subject) + `</saml:NameID>` +
		`<saml:SubjectConfirmation Method="` + bearer + `"><saml:SubjectConfirmationData InResponseTo="` + attr(p.RequestID) + `" NotOnOrAfter="` + expiry + `" Recipient="` + attr(p.ACSURL) + `"></saml:SubjectConfirmationData></saml:SubjectConfirmation></saml:Subject>` +
		`<saml:Conditions NotOnOrAfter="` + expiry + `"><saml:AudienceRestriction><saml:Audience>` + text(p.SPEntityID) + `</saml:Audience></saml:AudienceRestriction></saml:Conditions>` +
		`<saml:AuthnStatement AuthnInstant="` + issue + `"><saml:AuthnContext><saml:AuthnContextClassRef>` + authnCtx + `</saml:AuthnContextClassRef></saml:AuthnContext></saml:AuthnStatement>` +
		`<saml:AttributeStatement>` +
		`<saml:Attribute Name="email"><saml:AttributeValue>` + text(p.Email) + `</saml:AttributeValue></saml:Attribute>` +
		`<saml:Attribute Name="email_verified"><saml:AttributeValue>true</saml:AttributeValue></saml:Attribute>` +
		`<saml:Attribute Name="displayName"><saml:AttributeValue>` + text(p.DisplayName) + `</saml:AttributeValue></saml:Attribute>` +
		`</saml:AttributeStatement>` +
		`</saml:Assertion>`
	actualAssertion := canonicalAssertion
	if p.Signed && p.Signer != nil {
		digest := sha256.Sum256([]byte(canonicalAssertion))
		digestB64 := base64.StdEncoding.EncodeToString(digest[:])
		signedInfoInner := `<ds:CanonicalizationMethod Algorithm="` + nsC14N + `"></ds:CanonicalizationMethod>` +
			`<ds:SignatureMethod Algorithm="` + nsRSA256 + `"></ds:SignatureMethod>` +
			`<ds:Reference URI="#` + attr(p.AssertionID) + `"><ds:Transforms>` +
			`<ds:Transform Algorithm="` + nsEnveloped + `"></ds:Transform>` +
			`<ds:Transform Algorithm="` + nsC14N + `"></ds:Transform></ds:Transforms>` +
			`<ds:DigestMethod Algorithm="` + nsSHA256 + `"></ds:DigestMethod>` +
			`<ds:DigestValue>` + digestB64 + `</ds:DigestValue></ds:Reference>`
		canonicalSignedInfo := `<ds:SignedInfo xmlns:ds="` + nsDS + `">` + signedInfoInner + `</ds:SignedInfo>`
		hash := sha256.Sum256([]byte(canonicalSignedInfo))
		sig, err := rsa.SignPKCS1v15(rand.Reader, p.Signer.key, crypto.SHA256, hash[:])
		if err != nil {
			t.Fatalf("sign SAML fixture: %v", err)
		}
		sigXML := `<ds:Signature xmlns:ds="` + nsDS + `"><ds:SignedInfo>` + signedInfoInner + `</ds:SignedInfo><ds:SignatureValue>` + base64.StdEncoding.EncodeToString(sig) + `</ds:SignatureValue></ds:Signature>`
		idx := strings.Index(canonicalAssertion, ">")
		actualAssertion = canonicalAssertion[:idx+1] + sigXML + canonicalAssertion[idx+1:]
	}
	return `<samlp:Response xmlns:samlp="` + nsProtocol + `" xmlns:saml="` + nsAssertion + `" ID="` + attr(p.ResponseID) + `" Version="2.0" IssueInstant="` + issue + `" Destination="` + attr(p.ACSURL) + `" InResponseTo="` + attr(p.RequestID) + `">` +
		`<saml:Issuer>` + text(p.Issuer) + `</saml:Issuer>` +
		`<samlp:Status><samlp:StatusCode Value="` + statusOK + `"></samlp:StatusCode></samlp:Status>` +
		actualAssertion +
		`</samlp:Response>`
}

func TestFederationProtocolRoutesSAMLStartACSAndReplay(t *testing.T) {
	clearProtocolAPIEnv(t)
	_, st := fedAPIPool(t)
	signer := newProtocolSAMLSigner(t)
	conn := protocolAPICreateDomainConnection(t, st, "api-saml", "saml", "https://idp.saml.example.test", "example.test")
	routes := protocolAPIBuildRoutes(t, st, map[string]string{
		"auth_token_secret":                           fedAPISecret,
		"auth_federation_saml_enabled":                "true",
		"auth_federation_saml_allowed_connections":    conn.ID,
		"auth_federation_saml_sp_entity_id":           "https://sp.example.test/saml/metadata",
		"auth_federation_saml_acs_url":                "https://sp.example.test/saml/acs",
		"auth_federation_saml_sso_url":                "https://idp.saml.example.test/sso",
		"auth_federation_saml_idp_certificate_pem":    signer.certPEM,
		"auth_federation_saml_redirect_origins":       "https://app.example.test",
		"auth_federation_saml_email_linking":          "verified_existing_user_only",
		"auth_federation_saml_jit_provisioning":       "false",
		"auth_federation_saml_display_name_attribute": "displayName",
	})
	loginBody := `{"connection_id":"api-saml","domain":"example.test","redirect_uri":"https://app.example.test/callback","client_id":"` + fedAPIClient + `"}`
	rec := fedAPIServe(routes, protocolAPIJSONRequest(http.MethodPost, "/v1/federation/saml/login", loginBody))
	if rec.Code != http.StatusOK {
		t.Fatalf("SAML start = %d body=%s", rec.Code, rec.Body.String())
	}
	start := routeMountDecode(t, rec)
	relayState, _ := start["relay_state"].(string)
	requestID, _ := start["request_id"].(string)
	authURL, _ := start["authorization_url"].(string)
	if relayState == "" || requestID == "" || !strings.HasPrefix(authURL, "https://idp.saml.example.test/sso?") ||
		!strings.Contains(authURL, "SAMLRequest=") || !strings.Contains(authURL, "RelayState=") {
		t.Fatalf("SAML start body = %v", start)
	}
	if rec.Header().Get("cache-control") != "no-store" {
		t.Fatalf("SAML start must be no-store: %q", rec.Header().Get("cache-control"))
	}
	signedXML := buildProtocolSAMLResponse(t, protocolSAMLResponseParams{
		RequestID: requestID, Issuer: "https://idp.saml.example.test",
		SPEntityID: "https://sp.example.test/saml/metadata", ACSURL: "https://sp.example.test/saml/acs",
		Email: "apiuser@example.test", Signed: true, Signer: signer,
	})
	form := url.Values{}
	form.Set("SAMLResponse", base64.StdEncoding.EncodeToString([]byte(signedXML)))
	form.Set("RelayState", relayState)
	acsReq := httptest.NewRequest(http.MethodPost, "/v1/federation/saml/acs", strings.NewReader(form.Encode()))
	acsReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = fedAPIServe(routes, acsReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("SAML ACS = %d body=%s", rec.Code, rec.Body.String())
	}
	body := routeMountDecode(t, rec)
	if body["status"] != "authenticated" || body["account_id"] != fedAPIAccount ||
		body["linked"] != true || body["session_token"] == "" {
		t.Fatalf("SAML ACS body = %v", body)
	}
	if strings.Contains(rec.Body.String(), fedAPISecret) || strings.Contains(rec.Body.String(), "SAMLResponse") {
		t.Fatalf("SAML ACS leaked secret/assertion: %s", rec.Body.String())
	}
	// Replaying the same RelayState fails closed.
	replayReq := httptest.NewRequest(http.MethodPost, "/v1/federation/saml/acs", strings.NewReader(form.Encode()))
	replayReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = fedAPIServe(routes, replayReq)
	if rec.Code != http.StatusConflict || protocolAPIErrorCode(t, rec.Body.String()) != "federation.state_replayed" {
		t.Fatalf("SAML replay = %d body=%s", rec.Code, rec.Body.String())
	}

	// Unsigned assertion is rejected after consuming fresh state.
	rec = fedAPIServe(routes, protocolAPIJSONRequest(http.MethodPost, "/v1/federation/saml/start", loginBody))
	if rec.Code != http.StatusOK {
		t.Fatalf("SAML second start = %d body=%s", rec.Code, rec.Body.String())
	}
	start = routeMountDecode(t, rec)
	unsignedXML := buildProtocolSAMLResponse(t, protocolSAMLResponseParams{
		RequestID: start["request_id"].(string), Issuer: "https://idp.saml.example.test",
		SPEntityID: "https://sp.example.test/saml/metadata", ACSURL: "https://sp.example.test/saml/acs",
		Email: "apiuser@example.test", Signed: false,
	})
	form.Set("SAMLResponse", base64.StdEncoding.EncodeToString([]byte(unsignedXML)))
	form.Set("RelayState", start["relay_state"].(string))
	unsignedReq := httptest.NewRequest(http.MethodPost, "/v1/federation/saml/acs", strings.NewReader(form.Encode()))
	unsignedReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = fedAPIServe(routes, unsignedReq)
	if rec.Code != http.StatusBadRequest || protocolAPIErrorCode(t, rec.Body.String()) != "federation.saml_signature_invalid" {
		t.Fatalf("unsigned SAML assertion = %d body=%s", rec.Code, rec.Body.String())
	}
	// Authority query selectors are rejected on SAML routes.
	rec = fedAPIServe(routes, httptest.NewRequest(http.MethodPost, "/v1/federation/saml/login?tenant_id="+fedAPITenant, strings.NewReader(loginBody)))
	if rec.Code != http.StatusBadRequest || protocolAPIErrorCode(t, rec.Body.String()) != "federation.invalid_request" {
		t.Fatalf("SAML start authority selector = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestFederationProtocolRoutesLDAPGatewayLogin(t *testing.T) {
	clearProtocolAPIEnv(t)
	const (
		gatewayToken = "ldap-gateway-token-secret-value"
		userPassword = "ldap-directory-P@ssw0rd-secret"
	)
	t.Setenv("IROVEE_FEDERATION_SECRET_LDAP_GATEWAY", gatewayToken)
	_, st := fedAPIPool(t)
	var mu sync.Mutex
	var calls int
	var lastAuth, lastBody string
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != ceremony.LDAPGatewayAuthenticatePath {
			http.NotFound(w, r)
			return
		}
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		mu.Lock()
		calls++
		lastAuth = r.Header.Get("Authorization")
		lastBody = string(raw)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Bearer "+gatewayToken || !strings.Contains(string(raw), "apiuser@example.test") ||
			!strings.Contains(string(raw), userPassword) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid-credentials"}`))
			return
		}
		_, _ = w.Write([]byte(`{"bind_identity":"apiuser@example.test","subject":"ldap-api-subject","dn":"uid=apiuser,ou=people,dc=example,dc=test","email":"apiuser@example.test","email_verified":true,"display_name":"LDAP API User","groups":[],"account_status":"active"}`))
	}))
	defer gateway.Close()
	conn := protocolAPICreateDomainConnection(t, st, "api-ldap", "ldap", "https://ldap.example.test", "example.test")
	routes := protocolAPIBuildRoutes(t, st, map[string]string{
		"auth_token_secret":                          fedAPISecret,
		"auth_federation_ldap_enabled":               "true",
		"auth_federation_ldap_gateway_url":           gateway.URL,
		"auth_federation_ldap_timeout":               "2s",
		"auth_federation_ldap_credential_secret_ref": "env:IROVEE_FEDERATION_SECRET_LDAP_GATEWAY",
		"auth_federation_ldap_allowed_connections":   conn.ID,
		"auth_federation_ldap_allowed_applications":  fedAPIApp,
		"auth_federation_ldap_profile":               "ldap",
		"auth_federation_ldap_search_base":           "ou=people,dc=example,dc=test",
		"auth_federation_ldap_filter_key":            "uid",
		"auth_federation_ldap_stable_identifier":     "entryUUID",
		"auth_federation_ldap_attributes":            "dn,entryUUID,uid,mail,displayName,memberOf",
		"auth_federation_ldap_redirect_origins":      "https://app.example.test",
		"auth_federation_ldap_email_linking":         "verified_existing_user_only",
		"auth_federation_ldap_jit_provisioning":      "false",
	})
	loginBody := `{"connection_id":"api-ldap","domain":"example.test","client_id":"` + fedAPIClient + `","redirect_uri":"https://app.example.test/callback","identity":"APIUser@Example.Test","password":"` + userPassword + `"}`
	rec := fedAPIServe(routes, protocolAPIJSONRequest(http.MethodPost, "/v1/federation/ldap/login", loginBody))
	if rec.Code != http.StatusOK {
		t.Fatalf("LDAP login = %d body=%s", rec.Code, rec.Body.String())
	}
	body := routeMountDecode(t, rec)
	if body["status"] != "authenticated" || body["account_id"] != fedAPIAccount ||
		body["linked"] != true || body["session_token"] == "" {
		t.Fatalf("LDAP login body = %v", body)
	}
	methods, _ := body["auth_methods"].([]any)
	if len(methods) != 2 || methods[0] != "federation" || methods[1] != "ldap" {
		t.Fatalf("LDAP auth_methods = %v", body["auth_methods"])
	}
	if strings.Contains(rec.Body.String(), userPassword) || strings.Contains(rec.Body.String(), gatewayToken) {
		t.Fatalf("LDAP login leaked credential: %s", rec.Body.String())
	}
	mu.Lock()
	if calls != 1 || lastAuth != "Bearer "+gatewayToken || !strings.Contains(lastBody, `"search_base":"ou=people,dc=example,dc=test"`) {
		t.Fatalf("gateway calls=%d auth=%q body=%s", calls, lastAuth, lastBody)
	}
	mu.Unlock()

	// Wrong password fails closed without leaking the password/token.
	wrongBody := strings.Replace(loginBody, userPassword, "wrong-directory-password", 1)
	rec = fedAPIServe(routes, protocolAPIJSONRequest(http.MethodPost, "/v1/federation/ldap/authenticate", wrongBody))
	if rec.Code != http.StatusUnauthorized || protocolAPIErrorCode(t, rec.Body.String()) != "federation.directory_credentials_invalid" {
		t.Fatalf("LDAP wrong password = %d body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "wrong-directory-password") || strings.Contains(rec.Body.String(), gatewayToken) {
		t.Fatalf("LDAP failure leaked credential: %s", rec.Body.String())
	}
}

func TestFederationProtocolRoutesSCIMProvisioningAndAdminLifecycle(t *testing.T) {
	clearProtocolAPIEnv(t)
	f := scimAPISetup(t)
	routes := protocolAPIBuildRoutes(t, f.st, map[string]string{
		"auth_token_secret":                        scimAPISecret,
		"auth_federation_scim_enabled":             "true",
		"auth_federation_scim_allowed_connections": scimAPIConn + "," + scimAPIConn2,
	})
	const ct = "application/scim+json"
	scimReq := func(method, path, body, token, ifMatch string) *http.Request {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", ct)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if ifMatch != "" {
			req.Header.Set("If-Match", ifMatch)
		}
		return req
	}
	usersPath := "/v1/scim/v2/" + scimAPIConn + "/Users"
	groupsPath := "/v1/scim/v2/" + scimAPIConn + "/Groups"
	// Provisioning credential authenticates without any edge bearer.
	rec := fedAPIServe(routes, scimReq(http.MethodPost, usersPath,
		`{"schemas":["urn:ietf:params:scim:schemas:core:2.0:User"],"externalId":"ext-1","userName":"alice@example.test","displayName":"Alice","emails":[{"value":"alice@example.test","primary":true}],"active":true}`,
		f.token, ""))
	if rec.Code != http.StatusCreated {
		t.Fatalf("SCIM create user via route = %d body=%s", rec.Code, rec.Body.String())
	}
	created := scimAPIDecode(t, rec)
	userID, _ := created["id"].(string)
	etag := rec.Header().Get("ETag")
	if userID == "" || etag == "" {
		t.Fatalf("SCIM create user response = %v etag=%q", created, etag)
	}
	rec = fedAPIServe(routes, scimReq(http.MethodGet, usersPath+"?filter="+url.QueryEscape(`userName eq "alice@example.test"`), "", f.token, ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), userID) {
		t.Fatalf("SCIM list users via route = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = fedAPIServe(routes, scimReq(http.MethodPost, groupsPath,
		`{"schemas":["urn:ietf:params:scim:schemas:core:2.0:Group"],"displayName":"engineering","members":[{"value":"`+userID+`"}]}`,
		f.token, ""))
	if rec.Code != http.StatusCreated {
		t.Fatalf("SCIM create group via route = %d body=%s", rec.Code, rec.Body.String())
	}
	// Deprovision the user: active=false with ETag If-Match.
	deactivate := `{"schemas":["urn:ietf:params:scim:api:messages:2.0:PatchOp"],"Operations":[{"op":"replace","path":"active","value":false}]}`
	rec = fedAPIServe(routes, scimReq(http.MethodPatch, usersPath+"/"+userID, deactivate, f.token, etag))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"active":false`) {
		t.Fatalf("SCIM deprovision via route = %d body=%s", rec.Code, rec.Body.String())
	}

	// SCIM admin configuration/credential lifecycle routes are permission-wrapped.
	claimsFor := func(permissions ...string) *httpx.Claims {
		claims := &httpx.Claims{
			TenantID: scimAPITenant, AppID: scimAPIApp, RealmID: scimAPIRealm, ScopeType: "tenant",
			Permissions: append([]string(nil), permissions...),
		}
		claims.Subject = scimAPISubject
		return claims
	}
	adminPath := "/v1/scim/connections/" + scimAPIConn
	adminReq := func(method, path, body string, permissions ...string) *http.Request {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		return req.WithContext(httpx.WithClaims(req.Context(), claimsFor(permissions...)))
	}
	rec = fedAPIServe(routes, adminReq(http.MethodGet, adminPath, "", api.PermissionSCIMRead))
	if rec.Code != http.StatusOK {
		t.Fatalf("SCIM admin get config = %d body=%s", rec.Code, rec.Body.String())
	}
	view := routeMountDecode(t, rec)
	if view["connection_id"] != scimAPIConn || view["enabled"] != true {
		t.Fatalf("SCIM admin config view = %v", view)
	}
	rec = fedAPIServe(routes, adminReq(http.MethodPut, adminPath,
		`{"enabled":true,"group_role_mappings":{"engineering":["member"]}}`, api.PermissionSCIMManage))
	if rec.Code != http.StatusOK {
		t.Fatalf("SCIM admin configure = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = fedAPIServe(routes, adminReq(http.MethodPost, adminPath+"/rotate-credential", "", api.PermissionSCIMManage))
	if rec.Code != http.StatusOK {
		t.Fatalf("SCIM admin rotate = %d body=%s", rec.Code, rec.Body.String())
	}
	rotation := routeMountDecode(t, rec)
	newToken, _ := rotation["credential_token"].(string)
	if newToken == "" || newToken == f.token {
		t.Fatalf("SCIM admin rotation view = %v", rotation)
	}
	// Old credential is rejected; the rotated credential authenticates.
	rec = fedAPIServe(routes, scimReq(http.MethodGet, usersPath, "", f.token, ""))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("SCIM old credential after rotate = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = fedAPIServe(routes, scimReq(http.MethodGet, usersPath, "", newToken, ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("SCIM rotated credential = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = fedAPIServe(routes, adminReq(http.MethodPost, adminPath+"/revoke-credential", "", api.PermissionSCIMManage))
	if rec.Code != http.StatusOK {
		t.Fatalf("SCIM admin revoke = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = fedAPIServe(routes, scimReq(http.MethodGet, usersPath, "", newToken, ""))
	if rec.Code != http.StatusUnauthorized || protocolAPIErrorCode(t, rec.Body.String()) != ceremony.SCIMCodeCredentialRevoked {
		t.Fatalf("SCIM revoked credential = %d body=%s", rec.Code, rec.Body.String())
	}
	// Cross-connection credential use stays denied.
	rec = fedAPIServe(routes, scimReq(http.MethodGet, "/v1/scim/v2/"+scimAPIConn2+"/Users", "", newToken, ""))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("SCIM cross-connection credential = %d body=%s", rec.Code, rec.Body.String())
	}

	// Disabled feature flag fails closed even with a valid credential.
	disabledRoutes := protocolAPIBuildRoutes(t, f.st, map[string]string{"auth_token_secret": scimAPISecret})
	rec = fedAPIServe(disabledRoutes, scimReq(http.MethodGet, usersPath, "", f.token2, ""))
	if rec.Code != http.StatusForbidden || protocolAPIErrorCode(t, rec.Body.String()) != ceremony.SCIMCodeFeatureDisabled {
		t.Fatalf("disabled SCIM route = %d body=%s", rec.Code, rec.Body.String())
	}
}
