package ceremony

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"
)

type samlTestSigner struct {
	key     crypto.Signer
	cert    *x509.Certificate
	certPEM string
	alg     samlSignatureAlgorithm
}

func newSAMLTestSigner(t *testing.T, kind, algShort string, notBefore, notAfter time.Time) *samlTestSigner {
	t.Helper()
	var signer crypto.Signer
	var err error
	switch kind {
	case "ec":
		signer, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	default:
		signer, err = rsa.GenerateKey(rand.Reader, 2048)
	}
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	alg, ok := normalizeSAMLSignatureAlgorithm(algShort)
	if !ok {
		t.Fatalf("unknown test signature alg %q", algShort)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: "irovee-saml-test-idp"},
		NotBefore:    notBefore,
		NotAfter:     notAfter,
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, signer.Public(), signer)
	if err != nil {
		t.Fatalf("create cert: %v", err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse cert: %v", err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	return &samlTestSigner{key: signer, cert: cert, certPEM: string(pemBytes), alg: alg}
}

func samlTestPrivateKeyPEM(t *testing.T, signer *samlTestSigner) string {
	t.Helper()
	switch key := signer.key.(type) {
	case *rsa.PrivateKey:
		return string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}))
	case *ecdsa.PrivateKey:
		der, err := x509.MarshalECPrivateKey(key)
		if err != nil {
			t.Fatalf("marshal ec key: %v", err)
		}
		return string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}))
	default:
		t.Fatalf("unsupported test signer key type")
		return ""
	}
}

type samlFixtureConfig struct {
	ResponseID             string
	AssertionID            string
	Issuer                 string
	SPEntityID             string
	ACSURL                 string
	Subject                string
	SubjectFormat          string
	EmailAttribute         string
	EmailVerifiedAttribute string
	DisplayNameAttribute   string
	Email                  string
	EmailVerifiedValue     string
	OmitEmail              bool
	OmitEmailVerified      bool
	DisplayName            string
	InResponseTo           string
	SCDInResponseTo        string
	Destination            string
	Recipient              string
	IssueInstant           time.Time
	NotBefore              *time.Time
	NotOnOrAfter           time.Time
	SCDNotOnOrAfter        time.Time
	AuthnInstant           time.Time
	SessionNotOnOrAfter    *time.Time
	AuthnContext           string
	Audience               string
	AssertionStatus        string
	OmitConditions         bool
	ExtraAssertionXML      string
	ExtraResponseChildren  string
	SignAssertion          bool
	SignResponse           bool
	SignatureAlgOverride   string
	ReferenceURIOverride   string
	DigestAlgOverride      string
	TransformOverride      string
	CanonicalizationMethod string
	Signer                 *samlTestSigner
}

func samlFixtureDefaults(cfg samlFixtureConfig, settings SAMLConnectionSettings, now time.Time) samlFixtureConfig {
	if cfg.ResponseID == "" {
		cfg.ResponseID = "_resp-1"
	}
	if cfg.AssertionID == "" {
		cfg.AssertionID = "_assert-1"
	}
	if cfg.Issuer == "" {
		cfg.Issuer = settings.IdPEntityID
	}
	if cfg.SPEntityID == "" {
		cfg.SPEntityID = settings.SPEntityID
	}
	if cfg.ACSURL == "" {
		cfg.ACSURL = settings.ACSURL
	}
	if cfg.Subject == "" {
		cfg.Subject = "subject-1"
	}
	if cfg.SubjectFormat == "" {
		cfg.SubjectFormat = samlNameIDFormatPersistent
	}
	if cfg.EmailAttribute == "" {
		cfg.EmailAttribute = "email"
	}
	if cfg.EmailVerifiedAttribute == "" {
		cfg.EmailVerifiedAttribute = "email_verified"
	}
	if cfg.DisplayNameAttribute == "" {
		cfg.DisplayNameAttribute = "displayName"
	}
	if cfg.Email == "" && !cfg.OmitEmail {
		cfg.Email = "link@example.test"
	}
	if cfg.EmailVerifiedValue == "" && !cfg.OmitEmailVerified {
		cfg.EmailVerifiedValue = "true"
	}
	if cfg.DisplayName == "" {
		cfg.DisplayName = "Federated User"
	}
	if cfg.Destination == "" {
		cfg.Destination = settings.ACSURL
	}
	if cfg.Recipient == "" {
		cfg.Recipient = settings.ACSURL
	}
	if cfg.IssueInstant.IsZero() {
		cfg.IssueInstant = now
	}
	if cfg.NotOnOrAfter.IsZero() {
		cfg.NotOnOrAfter = now.Add(5 * time.Minute)
	}
	if cfg.SCDNotOnOrAfter.IsZero() {
		cfg.SCDNotOnOrAfter = now.Add(5 * time.Minute)
	}
	if cfg.AuthnInstant.IsZero() {
		cfg.AuthnInstant = now
	}
	if cfg.AuthnContext == "" {
		cfg.AuthnContext = "urn:oasis:names:tc:SAML:2.0:ac:classes:PasswordProtectedTransport"
	}
	if cfg.Audience == "" {
		cfg.Audience = settings.SPEntityID
	}
	return cfg
}

func buildSAMLSignedFixture(t *testing.T, cfg samlFixtureConfig, settings SAMLConnectionSettings, now time.Time) []byte {
	t.Helper()
	cfg = samlFixtureDefaults(cfg, settings, now)
	xmlEscape := func(v string) string {
		var b bytes.Buffer
		writeSAMLXMLEscapedText(&b, v)
		return b.String()
	}
	attrEscape := func(v string) string {
		var b bytes.Buffer
		writeSAMLXMLEscapedAttr(&b, v)
		return b.String()
	}
	issue := cfg.IssueInstant.UTC().Format(time.RFC3339)
	var responseSigPlaceholder, assertionSigPlaceholder string
	if cfg.SignResponse {
		responseSigPlaceholder = `<ds:Signature xmlns:ds="` + samlXMLNSDS + `"><ds:SignedInfo>__RESP_SIGNED_INFO__</ds:SignedInfo><ds:SignatureValue>__RESP_SIG_VALUE__</ds:SignatureValue></ds:Signature>`
	}
	if cfg.SignAssertion {
		assertionSigPlaceholder = `<ds:Signature xmlns:ds="` + samlXMLNSDS + `"><ds:SignedInfo>__ASSERT_SIGNED_INFO__</ds:SignedInfo><ds:SignatureValue>__ASSERT_SIG_VALUE__</ds:SignatureValue></ds:Signature>`
	}
	var conditionsXML string
	if !cfg.OmitConditions {
		var condAttrs strings.Builder
		if cfg.NotBefore != nil {
			condAttrs.WriteString(` NotBefore="` + attrEscape(cfg.NotBefore.UTC().Format(time.RFC3339)) + `"`)
		}
		condAttrs.WriteString(` NotOnOrAfter="` + attrEscape(cfg.NotOnOrAfter.UTC().Format(time.RFC3339)) + `"`)
		conditionsXML = `<saml:Conditions` + condAttrs.String() + `><saml:AudienceRestriction><saml:Audience>` + xmlEscape(cfg.Audience) + `</saml:Audience></saml:AudienceRestriction></saml:Conditions>`
	}
	var attrsXML string
	if !cfg.OmitEmail || !cfg.OmitEmailVerified || cfg.DisplayName != "" {
		var items strings.Builder
		if !cfg.OmitEmail {
			items.WriteString(`<saml:Attribute Name="` + attrEscape(cfg.EmailAttribute) + `"><saml:AttributeValue>` + xmlEscape(cfg.Email) + `</saml:AttributeValue></saml:Attribute>`)
		}
		if !cfg.OmitEmailVerified {
			items.WriteString(`<saml:Attribute Name="` + attrEscape(cfg.EmailVerifiedAttribute) + `"><saml:AttributeValue>` + xmlEscape(cfg.EmailVerifiedValue) + `</saml:AttributeValue></saml:Attribute>`)
		}
		if cfg.DisplayName != "" {
			items.WriteString(`<saml:Attribute Name="` + attrEscape(cfg.DisplayNameAttribute) + `"><saml:AttributeValue>` + xmlEscape(cfg.DisplayName) + `</saml:AttributeValue></saml:Attribute>`)
		}
		attrsXML = `<saml:AttributeStatement>` + items.String() + `</saml:AttributeStatement>`
	}
	scdAttrs := ` Recipient="` + attrEscape(cfg.Recipient) + `"` +
		` InResponseTo="` + attrEscape(cfg.SCDInResponseTo) + `"` +
		` NotOnOrAfter="` + attrEscape(cfg.SCDNotOnOrAfter.UTC().Format(time.RFC3339)) + `"`
	authnAttrs := ` AuthnInstant="` + attrEscape(cfg.AuthnInstant.UTC().Format(time.RFC3339)) + `"`
	if cfg.SessionNotOnOrAfter != nil {
		authnAttrs += ` SessionNotOnOrAfter="` + attrEscape(cfg.SessionNotOnOrAfter.UTC().Format(time.RFC3339)) + `"`
	}
	statusValue := samlStatusSuccess
	if cfg.AssertionStatus != "" {
		statusValue = cfg.AssertionStatus
	}
	responseAttrs := ` ID="` + attrEscape(cfg.ResponseID) + `" Version="2.0" IssueInstant="` + attrEscape(issue) + `" Destination="` + attrEscape(cfg.Destination) + `"`
	if cfg.InResponseTo != "" {
		responseAttrs += ` InResponseTo="` + attrEscape(cfg.InResponseTo) + `"`
	}
	if cfg.SCDInResponseTo == "" && cfg.InResponseTo != "" {
		cfg.SCDInResponseTo = cfg.InResponseTo
		scdAttrs = ` Recipient="` + attrEscape(cfg.Recipient) + `"` +
			` InResponseTo="` + attrEscape(cfg.SCDInResponseTo) + `"` +
			` NotOnOrAfter="` + attrEscape(cfg.SCDNotOnOrAfter.UTC().Format(time.RFC3339)) + `"`
	}
	assertionXML := `<saml:Assertion ID="` + attrEscape(cfg.AssertionID) + `" Version="2.0" IssueInstant="` + attrEscape(issue) + `">` +
		assertionSigPlaceholder +
		`<saml:Issuer>` + xmlEscape(cfg.Issuer) + `</saml:Issuer>` +
		`<saml:Subject><saml:NameID Format="` + attrEscape(cfg.SubjectFormat) + `">` + xmlEscape(cfg.Subject) + `</saml:NameID>` +
		`<saml:SubjectConfirmation Method="` + samlBearerMethod + `"><saml:SubjectConfirmationData` + scdAttrs + `/></saml:SubjectConfirmation></saml:Subject>` +
		conditionsXML +
		`<saml:AuthnStatement` + authnAttrs + `><saml:AuthnContext><saml:AuthnContextClassRef>` + xmlEscape(cfg.AuthnContext) + `</saml:AuthnContextClassRef></saml:AuthnContext></saml:AuthnStatement>` +
		attrsXML +
		`</saml:Assertion>`
	if cfg.ExtraAssertionXML != "" {
		assertionXML += cfg.ExtraAssertionXML
	}
	responseXML := `<samlp:Response xmlns:samlp="` + samlXMLNSProtocol + `" xmlns:saml="` + samlXMLNSAssertion + `"` + responseAttrs + `>` +
		responseSigPlaceholder +
		`<saml:Issuer>` + xmlEscape(cfg.Issuer) + `</saml:Issuer>` +
		`<samlp:Status><samlp:StatusCode Value="` + attrEscape(statusValue) + `"/></samlp:Status>` +
		assertionXML +
		cfg.ExtraResponseChildren +
		`</samlp:Response>`

	signatureAlg := samlAlgRSASHA256
	digestAlg := samlAlgDigestSHA256
	if cfg.Signer != nil {
		signatureAlg = cfg.Signer.alg.uri
		if cfg.Signer.alg.hash == crypto.SHA384 {
			digestAlg = samlAlgDigestSHA384
		} else if cfg.Signer.alg.hash == crypto.SHA512 {
			digestAlg = samlAlgDigestSHA512
		}
	}
	if cfg.SignatureAlgOverride != "" {
		signatureAlg = cfg.SignatureAlgOverride
	}
	if cfg.DigestAlgOverride != "" {
		digestAlg = cfg.DigestAlgOverride
	}
	signOne := func(fullXML string, isResponse bool) string {
		doc, err := parseSAMLXML([]byte(fullXML), samlXMLLimits{MaxBytes: maxSAMLXMLMaxBytes, MaxDepth: 128, MaxElements: 8192, MaxAttrs: 256})
		if err != nil {
			t.Fatalf("parse fixture for signing: %v", err)
		}
		signed := doc.Root
		if !isResponse {
			children := doc.Root.directChildren(samlXMLNSAssertion, "Assertion")
			if len(children) != 1 {
				t.Fatalf("fixture assertion count %d", len(children))
			}
			signed = children[0]
		}
		var sigNode *samlXMLNode
		for _, child := range signed.childElements() {
			if isSAMLDSSignature(child) {
				sigNode = child
				break
			}
		}
		if sigNode == nil {
			t.Fatalf("fixture signature placeholder missing")
		}
		signedID, hasID := signed.attr("ID")
		if !hasID || signedID == "" {
			t.Fatalf("fixture signed element has no ID")
		}
		referenceURI := "#" + signedID
		if cfg.ReferenceURIOverride != "" {
			referenceURI = cfg.ReferenceURIOverride
		}
		canonical := canonicalizeSAMLExclusive(signed, sigNode)
		digestHash := cfg.Signer.alg.hash
		if h, ok := samlDigestHash(digestAlg); ok {
			digestHash = h
		}
		hashBytes, err := digestSAMLBytes(digestHash, canonical)
		if err != nil {
			t.Fatalf("digest fixture: %v", err)
		}
		digestB64 := base64.StdEncoding.EncodeToString(hashBytes)
		transformAlg := samlAlgEnvelopedSig
		transformXML := `<ds:Transforms><ds:Transform Algorithm="` + transformAlg + `"/><ds:Transform Algorithm="` + samlAlgExcC14N + `"/></ds:Transforms>`
		if cfg.TransformOverride != "" {
			transformXML = cfg.TransformOverride
		}
		c14nAlg := samlAlgExcC14N
		if cfg.CanonicalizationMethod != "" {
			c14nAlg = cfg.CanonicalizationMethod
		}
		signedInfoInner := `<ds:CanonicalizationMethod Algorithm="` + c14nAlg + `"/><ds:SignatureMethod Algorithm="` + signatureAlg + `"/><ds:Reference URI="` + referenceURI + `">` + transformXML + `<ds:DigestMethod Algorithm="` + digestAlg + `"/><ds:DigestValue>` + digestB64 + `</ds:DigestValue></ds:Reference>`
		// Canonicalize SignedInfo exactly as it appears in the Signature
		// (ds prefix visibly utilized, declaration emitted at apex).
		wrapped := `<wrap xmlns:ds="` + samlXMLNSDS + `"><ds:SignedInfo>` + signedInfoInner + `</ds:SignedInfo></wrap>`
		doc2, err := parseSAMLXML([]byte(wrapped), samlXMLLimits{MaxBytes: maxSAMLXMLMaxBytes, MaxDepth: 32, MaxElements: 1024, MaxAttrs: 64})
		if err != nil {
			t.Fatalf("parse signedinfo fixture: %v", err)
		}
		signedInfoCanonical := canonicalizeSAMLExclusive(doc2.Root.childElements()[0], nil)
		signAlg := cfg.Signer.alg
		if cfg.SignatureAlgOverride != "" {
			if alg, ok := samlSignatureAlgorithmByURI(cfg.SignatureAlgOverride); ok {
				signAlg = alg
			}
		}
		signDigest, err := digestSAMLBytes(signAlg.hash, signedInfoCanonical)
		if err != nil {
			t.Fatalf("digest signedinfo fixture: %v", err)
		}
		var sigBytes []byte
		switch key := cfg.Signer.key.(type) {
		case *rsa.PrivateKey:
			sigBytes, err = rsa.SignPKCS1v15(rand.Reader, key, signAlg.hash, signDigest)
		case *ecdsa.PrivateKey:
			sigBytes, err = ecdsa.SignASN1(rand.Reader, key, signDigest)
		default:
			t.Fatalf("unsupported signer key")
		}
		if err != nil {
			t.Fatalf("sign fixture: %v", err)
		}
		sigB64 := base64.StdEncoding.EncodeToString(sigBytes)
		if isResponse {
			fullXML = strings.Replace(fullXML, "__RESP_SIGNED_INFO__", signedInfoInner, 1)
			fullXML = strings.Replace(fullXML, "__RESP_SIG_VALUE__", sigB64, 1)
		} else {
			fullXML = strings.Replace(fullXML, "__ASSERT_SIGNED_INFO__", signedInfoInner, 1)
			fullXML = strings.Replace(fullXML, "__ASSERT_SIG_VALUE__", sigB64, 1)
		}
		return fullXML
	}
	if cfg.SignAssertion && cfg.Signer != nil {
		responseXML = signOne(responseXML, false)
	}
	if cfg.SignResponse && cfg.Signer != nil {
		responseXML = signOne(responseXML, true)
	}
	return []byte(responseXML)
}
