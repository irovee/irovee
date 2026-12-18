package ceremony

import (
	"strings"
	"testing"
	"time"
)

var samlTestNow = time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)

func samlTestBaseSettings(signer *samlTestSigner) SAMLConnectionSettings {
	return SAMLConnectionSettings{
		IdPEntityID:            "https://idp.example.test",
		SSOURL:                 "https://idp.example.test/sso",
		CertificatePEM:         signer.certPEM,
		SPEntityID:             "https://sp.example.test/saml/metadata",
		ACSURL:                 "https://sp.example.test/saml/acs",
		NameIDFormat:           samlNameIDFormatPersistent,
		RedirectOrigins:        []string{"https://app.example.test"},
		EmailAttribute:         "email",
		EmailVerifiedAttribute: "email_verified",
		DisplayNameAttribute:   "displayName",
		EmailLinking:           "verified_existing_user_only",
	}
}

func samlValidFixtureCfg(signer *samlTestSigner) samlFixtureConfig {
	return samlFixtureConfig{
		InResponseTo:    "_req-1",
		SCDInResponseTo: "_req-1",
		SignAssertion:   true,
		Signer:          signer,
	}
}

func TestSAMLExclusiveCanonicalizationKnownVector(t *testing.T) {
	raw := []byte(`<Response xmlns="urn:d" xmlns:z="urn:z" ID="_1" z:b="2" b="0" a="1"><z:Child>a &amp; b &lt; c</z:Child><Plain xmlns=""></Plain><saml:Issuer xmlns:saml="urn:a">idp</saml:Issuer></Response>`)
	doc, err := parseSAMLXML(raw, samlXMLLimits{})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	got := string(canonicalizeSAMLExclusive(doc.Root, nil))
	want := `<Response xmlns="urn:d" xmlns:z="urn:z" ID="_1" a="1" b="0" z:b="2"><z:Child>a &amp; b &lt; c</z:Child><Plain xmlns=""></Plain><saml:Issuer xmlns:saml="urn:a">idp</saml:Issuer></Response>`
	if got != want {
		t.Fatalf("canonical output mismatch\n got: %s\nwant: %s", got, want)
	}
}

func TestSAMLSettingsNormalizationAndConfigMapping(t *testing.T) {
	signer := newSAMLTestSigner(t, "rsa", "rsa-sha256", samlTestNow.Add(-time.Hour), samlTestNow.Add(24*time.Hour))
	settings := samlTestBaseSettings(signer)
	settings.CertificatesPEM = []string{signer.certPEM}
	normalized, err := NormalizeSAMLConnectionSettings(settings)
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if normalized.IdPEntityID == "" || normalized.SPEntityID == "" || normalized.NameIDFormat != samlNameIDFormatPersistent ||
		normalized.EmailLinking != "verified_existing_user_only" || normalized.EmailAttribute != "email" {
		t.Fatalf("normalized settings = %+v", normalized)
	}
	// Multiple concatenated certificates are accepted for rotation.
	settings.CertificatePEM = signer.certPEM + "\n" + signer.certPEM
	if _, err := NormalizeSAMLConnectionSettings(settings); err != nil {
		t.Fatalf("multi-cert normalize: %v", err)
	}
	invalid := []struct {
		name string
		mod  func(*SAMLConnectionSettings)
	}{
		{"missing idp", func(s *SAMLConnectionSettings) { s.IdPEntityID = "" }},
		{"missing sp", func(s *SAMLConnectionSettings) { s.SPEntityID = "" }},
		{"http sso", func(s *SAMLConnectionSettings) { s.SSOURL = "http://idp.example.test/sso" }},
		{"userinfo acs", func(s *SAMLConnectionSettings) { s.ACSURL = "https://u:p@sp.example.test/acs" }},
		{"missing cert", func(s *SAMLConnectionSettings) { s.CertificatePEM = ""; s.CertificatesPEM = nil }},
		{"garbage cert", func(s *SAMLConnectionSettings) { s.CertificatePEM = "not-a-cert" }},
		{"private key in cert field", func(s *SAMLConnectionSettings) {
			s.CertificatePEM = samlTestPrivateKeyPEM(t, signer)
			s.CertificatesPEM = nil
		}},
		{"weak signature algorithm", func(s *SAMLConnectionSettings) { s.SignatureAlgorithm = "http://www.w3.org/2000/09/xmldsig#rsa-sha1" }},
		{"bad nameid format", func(s *SAMLConnectionSettings) { s.NameIDFormat = "urn:example:bad" }},
		{"bad email linking", func(s *SAMLConnectionSettings) { s.EmailLinking = "auto" }},
		{"request signing without key", func(s *SAMLConnectionSettings) { s.RequestSigningAlgorithm = "rsa-sha256" }},
		{"bad request signing key", func(s *SAMLConnectionSettings) { s.SPPrivateKeyPEM = "bad-key" }},
	}
	for _, tc := range invalid {
		cfg := settings
		tc.mod(&cfg)
		_, err := NormalizeSAMLConnectionSettings(cfg)
		if FederationErrorCode(err) != "federation.connection_invalid" {
			t.Fatalf("%s: err=%v code=%q", tc.name, err, FederationErrorCode(err))
		}
	}
	mapped, err := SAMLConnectionSettingsFromProviderConfig(SAMLProviderConfig{
		IdPEntityID: "https://idp.example.test", SSOURL: "https://idp.example.test/sso",
		CertificatePEM: signer.certPEM, SPEntityID: "https://sp.example.test/saml/metadata",
		ACSURL: "https://sp.example.test/saml/acs",
	})
	if err != nil || mapped.JITProvisioning || mapped.EmailLinking != "verified_existing_user_only" {
		t.Fatalf("provider config mapping: %+v err=%v", mapped, err)
	}
}

func TestSAMLAuthnRequestXMLAndRedirectURIBuilding(t *testing.T) {
	spSigner := newSAMLTestSigner(t, "rsa", "rsa-sha256", samlTestNow.Add(-time.Hour), samlTestNow.Add(24*time.Hour))
	idpSigner := newSAMLTestSigner(t, "rsa", "rsa-sha256", samlTestNow.Add(-time.Hour), samlTestNow.Add(24*time.Hour))
	settings := samlTestBaseSettings(idpSigner)
	settings.SPPrivateKeyPEM = samlTestPrivateKeyPEM(t, spSigner)
	parsedSettings, err := normalizeSAMLSettings(settings)
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	requestXML := buildSAMLAuthnRequestXML(parsedSettings, "_req-1", samlTestNow)
	doc, err := parseSAMLXML(requestXML, samlXMLLimits{})
	if err != nil {
		t.Fatalf("parse authn request: %v", err)
	}
	root := doc.Root
	if root.Local != "AuthnRequest" || root.Space != samlXMLNSProtocol {
		t.Fatalf("root = %+v", root)
	}
	if id, _ := root.attr("ID"); id != "_req-1" {
		t.Fatalf("ID = %q", id)
	}
	if dest, _ := root.attr("Destination"); dest != settings.SSOURL {
		t.Fatalf("Destination = %q", dest)
	}
	if acs, _ := root.attr("AssertionConsumerServiceURL"); acs != settings.ACSURL {
		t.Fatalf("ACS = %q", acs)
	}
	if binding, _ := root.attr("ProtocolBinding"); binding != samlBindingHTTPPost {
		t.Fatalf("binding = %q", binding)
	}
	if issue, _ := root.attr("IssueInstant"); issue != samlTestNow.Format(time.RFC3339) {
		t.Fatalf("IssueInstant = %q", issue)
	}
	issuerNodes := root.directChildren(samlXMLNSAssertion, "Issuer")
	if len(issuerNodes) != 1 {
		t.Fatalf("issuer nodes = %d", len(issuerNodes))
	}
	if issuer, _ := issuerNodes[0].trimmedText(); issuer != settings.SPEntityID {
		t.Fatalf("issuer = %q", issuer)
	}
	policy := root.directChildren(samlXMLNSProtocol, "NameIDPolicy")
	if len(policy) != 1 {
		t.Fatalf("NameIDPolicy nodes = %d", len(policy))
	}
	if format, _ := policy[0].attr("Format"); format != samlNameIDFormatPersistent {
		t.Fatalf("NameIDPolicy format = %q", format)
	}
	compressed, err := deflateSAMLRequest(requestXML)
	if err != nil {
		t.Fatalf("deflate: %v", err)
	}
	redirectURL, err := buildSAMLAuthnRequestRedirectURL(parsedSettings, compressed, "relay-state")
	if err != nil {
		t.Fatalf("redirect url: %v", err)
	}
	if !strings.HasPrefix(redirectURL, settings.SSOURL+"?") ||
		!strings.Contains(redirectURL, "SAMLRequest=") ||
		!strings.Contains(redirectURL, "RelayState=relay-state") ||
		!strings.Contains(redirectURL, "SigAlg=") ||
		!strings.Contains(redirectURL, "Signature=") {
		t.Fatalf("redirect url = %s", redirectURL)
	}
	// Without SP signing key, no SigAlg/Signature parameters are added.
	plainSettings := settings
	plainSettings.SPPrivateKeyPEM = ""
	plainParsed, err := normalizeSAMLSettings(plainSettings)
	if err != nil {
		t.Fatal(err)
	}
	unsignedURL, err := buildSAMLAuthnRequestRedirectURL(plainParsed, compressed, "relay-state")
	if err != nil {
		t.Fatalf("unsigned redirect url: %v", err)
	}
	if strings.Contains(unsignedURL, "SigAlg=") || strings.Contains(unsignedURL, "Signature=") {
		t.Fatalf("unsigned redirect url unexpectedly signed: %s", unsignedURL)
	}
}

func TestSAMLValidateResponseHappyAndECAndResponseSignedAndRotation(t *testing.T) {
	rsaSigner := newSAMLTestSigner(t, "rsa", "rsa-sha256", samlTestNow.Add(-time.Hour), samlTestNow.Add(24*time.Hour))
	ecSigner := newSAMLTestSigner(t, "ec", "ecdsa-sha256", samlTestNow.Add(-time.Hour), samlTestNow.Add(24*time.Hour))
	expiredSigner := newSAMLTestSigner(t, "rsa", "rsa-sha256", samlTestNow.Add(-3*time.Hour), samlTestNow.Add(-2*time.Hour))

	cases := []struct {
		name string
		cfg  func() (SAMLConnectionSettings, samlFixtureConfig)
	}{
		{"rsa assertion", func() (SAMLConnectionSettings, samlFixtureConfig) {
			settings := samlTestBaseSettings(rsaSigner)
			return settings, samlValidFixtureCfg(rsaSigner)
		}},
		{"ecdsa assertion", func() (SAMLConnectionSettings, samlFixtureConfig) {
			settings := samlTestBaseSettings(ecSigner)
			return settings, samlValidFixtureCfg(ecSigner)
		}},
		{"response and assertion signed", func() (SAMLConnectionSettings, samlFixtureConfig) {
			settings := samlTestBaseSettings(rsaSigner)
			cfg := samlValidFixtureCfg(rsaSigner)
			cfg.SignResponse = true
			return settings, cfg
		}},
		{"cert rotation expired first", func() (SAMLConnectionSettings, samlFixtureConfig) {
			settings := samlTestBaseSettings(ecSigner)
			settings.CertificatePEM = ""
			settings.CertificatesPEM = []string{expiredSigner.certPEM, ecSigner.certPEM}
			return settings, samlValidFixtureCfg(ecSigner)
		}},
		{"rsa-sha512", func() (SAMLConnectionSettings, samlFixtureConfig) {
			sha512Signer := newSAMLTestSigner(t, "rsa", "rsa-sha512", samlTestNow.Add(-time.Hour), samlTestNow.Add(24*time.Hour))
			settings := samlTestBaseSettings(sha512Signer)
			return settings, samlValidFixtureCfg(sha512Signer)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			settings, cfg := tc.cfg()
			raw := buildSAMLSignedFixture(t, cfg, settings, samlTestNow)
			identity, err := ValidateSAMLResponseXML(raw, SAMLResponseValidationParams{
				RequestID: "_req-1", Domain: "example.test", Settings: settings, Now: samlTestNow,
			})
			if err != nil {
				t.Fatalf("validate: %v", err)
			}
			if identity.Subject != "subject-1" || identity.Email != "link@example.test" ||
				!identity.EmailVerified || identity.SubjectFormat != samlNameIDFormatPersistent ||
				identity.AssertionID != "_assert-1" || identity.ResponseID != "_resp-1" ||
				identity.InResponseTo != "_req-1" || !identity.SignedAssertion {
				t.Fatalf("identity = %+v", identity)
			}
			if strings.Contains(tc.name, "response and assertion") && !identity.SignedResponse {
				t.Fatalf("expected signed response evidence")
			}
			if tc.name == "rsa-sha512" {
				if identity.AuthnInstant.IsZero() || identity.NotOnOrAfter.IsZero() {
					t.Fatalf("missing parsed times: %+v", identity)
				}
			}
		})
	}
}

func TestSAMLAdversarialValidationRejections(t *testing.T) {
	signer := newSAMLTestSigner(t, "rsa", "rsa-sha256", samlTestNow.Add(-time.Hour), samlTestNow.Add(24*time.Hour))
	otherSigner := newSAMLTestSigner(t, "rsa", "rsa-sha256", samlTestNow.Add(-time.Hour), samlTestNow.Add(24*time.Hour))
	expiredSigner := newSAMLTestSigner(t, "rsa", "rsa-sha256", samlTestNow.Add(-3*time.Hour), samlTestNow.Add(-2*time.Hour))
	baseSettings := samlTestBaseSettings(signer)

	type mutation func(*samlFixtureConfig)
	type rawMutation func([]byte) []byte
	cases := []struct {
		name    string
		cfgMod  mutation
		rawMod  rawMutation
		params  func(*SAMLResponseValidationParams)
		wantErr string
	}{
		{name: "unsigned assertion", cfgMod: func(c *samlFixtureConfig) { c.SignAssertion = false }, wantErr: "federation.saml_signature_invalid"},
		{name: "response only signed assertion unsigned", cfgMod: func(c *samlFixtureConfig) { c.SignAssertion = false; c.SignResponse = true }, wantErr: "federation.saml_signature_invalid"},
		{name: "tampered email", rawMod: func(raw []byte) []byte {
			return []byte(strings.Replace(string(raw), "link@example.test", "evil@example.test", 1))
		}, wantErr: "federation.saml_signature_invalid"},
		{name: "wrong signing cert", cfgMod: func(c *samlFixtureConfig) { c.Signer = otherSigner }, wantErr: "federation.saml_signature_invalid"},
		{name: "expired signing cert", params: func(p *SAMLResponseValidationParams) {
			p.Settings.CertificatePEM = expiredSigner.certPEM
		}, cfgMod: func(c *samlFixtureConfig) { c.Signer = expiredSigner }, wantErr: "federation.saml_signature_invalid"},
		{name: "weak signature alg sha1", cfgMod: func(c *samlFixtureConfig) {
			c.SignatureAlgOverride = "http://www.w3.org/2000/09/xmldsig#rsa-sha1"
		}, wantErr: "federation.saml_signature_invalid"},
		{name: "weak digest alg sha1", cfgMod: func(c *samlFixtureConfig) {
			c.DigestAlgOverride = "http://www.w3.org/2000/09/xmldsig#sha1"
		}, wantErr: "federation.saml_signature_invalid"},
		{name: "non-exclusive canonicalization", cfgMod: func(c *samlFixtureConfig) {
			c.CanonicalizationMethod = "http://www.w3.org/TR/2001/REC-xml-c14n-20010315"
		}, wantErr: "federation.saml_signature_invalid"},
		{name: "foreign transform", cfgMod: func(c *samlFixtureConfig) {
			c.TransformOverride = `<ds:Transforms><ds:Transform Algorithm="http://www.w3.org/TR/2001/REC-xml-c14n-20010315"/></ds:Transforms>`
		}, wantErr: "federation.saml_signature_invalid"},
		{name: "reference does not cover assertion", cfgMod: func(c *samlFixtureConfig) {
			c.ReferenceURIOverride = "#_resp-1"
		}, wantErr: "federation.saml_signature_invalid"},
		{name: "duplicate ID values", rawMod: func(raw []byte) []byte {
			return []byte(strings.Replace(string(raw), "<saml:Issuer>", `<saml:Issuer ID="_assert-1">`, 1))
		}, wantErr: "federation.saml_response_invalid"},
		{name: "multiple assertions wrapping", rawMod: func(raw []byte) []byte {
			evil := `<saml:Assertion ID="_evil" Version="2.0" IssueInstant="` + samlTestNow.Format(time.RFC3339) + `"><saml:Issuer>` + baseSettings.IdPEntityID + `</saml:Issuer></saml:Assertion>`
			return []byte(strings.Replace(string(raw), `</samlp:Response>`, evil+`</samlp:Response>`, 1))
		}, wantErr: "federation.saml_response_invalid"},
		{name: "extra signature element", rawMod: func(raw []byte) []byte {
			return []byte(strings.Replace(string(raw), `</saml:Assertion>`, `<ds:Signature xmlns:ds="`+samlXMLNSDS+`"></ds:Signature></saml:Assertion>`, 1))
		}, wantErr: "federation.saml_signature_invalid"},
		{name: "expired conditions", cfgMod: func(c *samlFixtureConfig) {
			c.NotOnOrAfter = samlTestNow.Add(-10 * time.Minute)
		}, wantErr: "federation.saml_time_invalid"},
		{name: "not yet valid conditions", cfgMod: func(c *samlFixtureConfig) {
			nb := samlTestNow.Add(10 * time.Minute)
			c.NotBefore = &nb
		}, wantErr: "federation.saml_time_invalid"},
		{name: "expired subject confirmation", cfgMod: func(c *samlFixtureConfig) {
			c.SCDNotOnOrAfter = samlTestNow.Add(-10 * time.Minute)
		}, wantErr: "federation.saml_time_invalid"},
		{name: "issue instant far future", cfgMod: func(c *samlFixtureConfig) {
			c.IssueInstant = samlTestNow.Add(10 * time.Minute)
		}, wantErr: "federation.saml_time_invalid"},
		{name: "session expiry in past", cfgMod: func(c *samlFixtureConfig) {
			expired := samlTestNow.Add(-1 * time.Minute)
			c.SessionNotOnOrAfter = &expired
		}, wantErr: "federation.saml_time_invalid"},
		{name: "wrong issuer", cfgMod: func(c *samlFixtureConfig) {
			c.Issuer = "https://evil-idp.example.test"
		}, wantErr: "federation.saml_issuer_mismatch"},
		{name: "wrong audience", cfgMod: func(c *samlFixtureConfig) {
			c.Audience = "https://other-sp.example.test/metadata"
		}, wantErr: "federation.saml_audience_mismatch"},
		{name: "wrong destination", cfgMod: func(c *samlFixtureConfig) {
			c.Destination = "https://sp.example.test/saml/other"
		}, wantErr: "federation.saml_destination_mismatch"},
		{name: "wrong recipient", cfgMod: func(c *samlFixtureConfig) {
			c.Recipient = "https://sp.example.test/saml/other"
		}, wantErr: "federation.saml_recipient_mismatch"},
		{name: "wrong response inresponseto", cfgMod: func(c *samlFixtureConfig) {
			c.InResponseTo = "_other-request"
			c.SCDInResponseTo = "_other-request"
		}, wantErr: "federation.saml_inresponse_mismatch"},
		{name: "wrong confirmation inresponseto", cfgMod: func(c *samlFixtureConfig) {
			c.SCDInResponseTo = "_other-request"
		}, wantErr: "federation.saml_inresponse_mismatch"},
		{name: "unsolicited response", cfgMod: func(c *samlFixtureConfig) {
			c.InResponseTo = ""
			c.SCDInResponseTo = ""
		}, wantErr: "federation.saml_unsolicited_denied"},
		{name: "status not success", cfgMod: func(c *samlFixtureConfig) {
			c.AssertionStatus = "urn:oasis:names:tc:SAML:2.0:status:AuthnFailed"
		}, wantErr: "federation.saml_response_invalid"},
		{name: "email unverified false", cfgMod: func(c *samlFixtureConfig) { c.EmailVerifiedValue = "false" }, wantErr: "federation.email_unverified"},
		{name: "email verified attribute missing", cfgMod: func(c *samlFixtureConfig) { c.OmitEmailVerified = true }, wantErr: "federation.email_unverified"},
		{name: "email attribute missing", cfgMod: func(c *samlFixtureConfig) { c.OmitEmail = true }, wantErr: "federation.saml_response_invalid"},
		{name: "email domain mismatch", cfgMod: func(c *samlFixtureConfig) { c.Email = "link@elsewhere.test" }, wantErr: "federation.email_domain_mismatch"},
		{name: "dtd rejected", rawMod: func(raw []byte) []byte {
			return []byte(`<!DOCTYPE foo [<!ENTITY xxe SYSTEM "file:///etc/passwd">]>` + string(raw))
		}, wantErr: "federation.saml_response_invalid"},
		{name: "processing instruction rejected", rawMod: func(raw []byte) []byte {
			return []byte(`<?evil instruction?>` + string(raw))
		}, wantErr: "federation.saml_response_invalid"},
		{name: "comment rejected", rawMod: func(raw []byte) []byte {
			return []byte(strings.Replace(string(raw), `<saml:Issuer>`, `<!-- comment --><saml:Issuer>`, 1))
		}, wantErr: "federation.saml_response_invalid"},
		{name: "xml declaration allowed", rawMod: func(raw []byte) []byte {
			return []byte(`<?xml version="1.0" encoding="UTF-8"?>` + string(raw))
		}, wantErr: ""},
		{name: "oversized rejected", params: func(p *SAMLResponseValidationParams) { p.MaxXMLBytes = 256 }, wantErr: "federation.saml_response_invalid"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			settings := baseSettings
			cfg := samlValidFixtureCfg(signer)
			if tc.cfgMod != nil {
				tc.cfgMod(&cfg)
			}
			raw := buildSAMLSignedFixture(t, cfg, settings, samlTestNow)
			if tc.rawMod != nil {
				raw = tc.rawMod(raw)
			}
			params := SAMLResponseValidationParams{
				RequestID: "_req-1", Domain: "example.test", Settings: settings, Now: samlTestNow,
			}
			if tc.params != nil {
				tc.params(&params)
			}
			identity, err := ValidateSAMLResponseXML(raw, params)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("expected success, got %v", err)
				}
				if identity == nil || identity.Email != "link@example.test" {
					t.Fatalf("identity = %+v", identity)
				}
				return
			}
			if identity != nil {
				t.Fatalf("expected rejection, got identity %+v", identity)
			}
			if code := FederationErrorCode(err); code != tc.wantErr {
				t.Fatalf("error code = %q want %q (err=%v)", code, tc.wantErr, err)
			}
		})
	}
}

func TestSAMLBase64AndMalformedResponseFormValues(t *testing.T) {
	tooBig := strings.Repeat("A", 2000)
	cases := []struct {
		name string
		raw  string
		max  int
		want string
	}{
		{"empty", "   ", 1024, "federation.invalid_request"},
		{"whitespace inside", "PD94bWwg dmVyc2lvbj0iMS4wIj8+", 1024, "federation.saml_response_invalid"},
		{"bad chars", "!!!!", 1024, "federation.saml_response_invalid"},
		{"bad length", "abc", 1024, "federation.saml_response_invalid"},
		{"non canonical padding", "YR==", 1024, "federation.saml_response_invalid"},
		{"oversized", tooBig, 512, "federation.saml_response_invalid"},
		{"valid", "eA==", 1024, ""},
	}
	for _, tc := range cases {
		raw, err := decodeSAMLResponseFormValue(tc.raw, tc.max)
		if tc.want == "" {
			if err != nil || string(raw) != "x" {
				t.Fatalf("%s: raw=%q err=%v", tc.name, raw, err)
			}
			continue
		}
		if FederationErrorCode(err) != tc.want {
			t.Fatalf("%s: code=%q want=%q err=%v", tc.name, FederationErrorCode(err), tc.want, err)
		}
	}
}
