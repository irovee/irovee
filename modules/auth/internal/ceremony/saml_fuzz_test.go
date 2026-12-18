package ceremony

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"testing"
	"time"
)

func FuzzSAMLStrictXMLParser(f *testing.F) {
	seeds := []string{
		`<Response xmlns="urn:oasis:names:tc:SAML:2.0:protocol" ID="_1"/>`,
		`<samlp:Response xmlns:samlp="urn:oasis:names:tc:SAML:2.0:protocol"><samlp:Status/></samlp:Response>`,
		`<!DOCTYPE foo [<!ENTITY xxe SYSTEM "file:///etc/passwd">]><Response/>`,
		`<?evil test?><Response/>`,
		`<Response><!-- c --></Response>`,
		`<Response a="1" a="2"/>`,
		`<Response xmlns:p="urn:p"><p:Child></p:Child></Response>`,
		`<Response xmlns="urn:d"><Plain xmlns=""></Plain></Response>`,
		`<Response><unclosed>`,
		`<Response>&unknown;</Response>`,
		`<Response ID="_1"><Other ID="_1"/></Response>`,
		"",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		doc, err := parseSAMLXML([]byte(input), samlXMLLimits{
			MaxBytes: 4096, MaxDepth: 16, MaxElements: 128, MaxAttrs: 32,
		})
		if err != nil {
			return
		}
		// Successful parses must canonicalize without panicking.
		_ = canonicalizeSAMLExclusive(doc.Root, nil)
		_ = rejectSAMLForbiddenElements(doc)
	})
}

func fuzzSAMLTestSettings(f *testing.F) SAMLConnectionSettings {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		f.Fatalf("generate fuzz RSA key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "fuzz-idp"},
		NotBefore:    samlTestNow.Add(-time.Hour),
		NotAfter:     samlTestNow.Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		f.Fatalf("create fuzz cert: %v", err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	return SAMLConnectionSettings{
		IdPEntityID:            "https://idp.example.test",
		SSOURL:                 "https://idp.example.test/sso",
		CertificatePEM:         string(certPEM),
		SPEntityID:             "https://sp.example.test/saml/metadata",
		ACSURL:                 "https://sp.example.test/saml/acs",
		NameIDFormat:           samlNameIDFormatPersistent,
		RedirectOrigins:        []string{"https://app.example.test"},
		EmailLinking:           "verified_existing_user_only",
		EmailAttribute:         "email",
		EmailVerifiedAttribute: "email_verified",
	}
}

func FuzzSAMLResponseValidation(f *testing.F) {
	settings := fuzzSAMLTestSettings(f)
	normalized, err := normalizeSAMLSettings(settings)
	if err != nil {
		f.Fatalf("normalize fuzz settings: %v", err)
	}
	seeds := []string{
		"<Response/>",
		`<samlp:Response xmlns:samlp="urn:oasis:names:tc:SAML:2.0:protocol"></samlp:Response>`,
		`<?xml version="1.0"?><samlp:Response xmlns:samlp="urn:oasis:names:tc:SAML:2.0:protocol" xmlns:saml="urn:oasis:names:tc:SAML:2.0:assertion" ID="_r" Version="2.0" IssueInstant="2026-12-18T12:00:00Z" Destination="https://sp.example.test/saml/acs" InResponseTo="_req-1"><saml:Issuer>https://idp.example.test</saml:Issuer></samlp:Response>`,
		`<!DOCTYPE x [<!ENTITY y "z">]><Response/>`,
		string([]byte{0xff, 0xfe, 0x00, '<', '>'}),
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		if len(raw) > 8192 {
			return
		}
		doc, err := parseSAMLXML([]byte(raw), samlXMLLimits{
			MaxBytes: 4096, MaxDepth: 32, MaxElements: 512, MaxAttrs: 64,
		})
		if err != nil {
			return
		}
		_, _ = validateSAMLResponseDoc(doc, normalized, "_req-1", "example.test", samlTestNow, defaultSAMLClockSkew)
	})
}

func FuzzSAMLBase64Strict(f *testing.F) {
	for _, seed := range []string{"", "eA==", "====", "YR==", "PD94bWwg", "!!!!", "AAAA", "AA=A", "\nAA=="} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		if len(raw) > 4096 {
			return
		}
		_, _ = decodeSAMLBase64Strict(raw, 1024)
		_, _ = decodeSAMLResponseFormValue(raw, 1024)
	})
}

func FuzzSAMLURLValidation(f *testing.F) {
	for _, seed := range []string{
		"https://idp.example.test/sso", "http://127.0.0.1:8080/sso", "http://example.test/sso",
		"https://user:pass@idp.example.test", "https://idp.example.test/#frag", "//missing-scheme",
		"Example.Test.", "https://sp.example.test/saml/acs",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		if len(raw) > 8192 {
			return
		}
		_, _ = NormalizeFederationDomain(raw)
		_, _ = normalizeRedirectOrigin(raw)
		_ = validateFederationProviderURL(raw)
	})
}
