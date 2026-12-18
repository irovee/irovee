package ceremony

// Strict XML Digital Signature verification for SAML responses. Only pinned
// IdP certificates are trusted (KeyInfo is never a trust source). Supported
// algorithms are an explicit allowlist of SHA-2 RSA/ECDSA signature methods and
// SHA-2 digest methods; exclusive XML canonicalization without comments is the
// only canonicalization/transform allowed. Weak algorithms (SHA-1, MD5, HMAC,
// unknown URIs), multiple references, foreign transforms, expired/not-yet-valid
// certificates, duplicate IDs, and signatures over anything other than the
// exact consumed Assertion/Response element fail closed.

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"strings"
	"time"
)

const (
	samlAlgExcC14N       = "http://www.w3.org/2001/10/xml-exc-c14n#"
	samlAlgEnvelopedSig  = "http://www.w3.org/2000/09/xmldsig#enveloped-signature"
	samlAlgRSASHA256     = "http://www.w3.org/2001/04/xmldsig-more#rsa-sha256"
	samlAlgRSASHA384     = "http://www.w3.org/2001/04/xmldsig-more#rsa-sha384"
	samlAlgRSASHA512     = "http://www.w3.org/2001/04/xmldsig-more#rsa-sha512"
	samlAlgECDSASHA256   = "http://www.w3.org/2001/04/xmldsig-more#ecdsa-sha256"
	samlAlgECDSASHA384   = "http://www.w3.org/2001/04/xmldsig-more#ecdsa-sha384"
	samlAlgECDSASHA512   = "http://www.w3.org/2001/04/xmldsig-more#ecdsa-sha512"
	samlAlgDigestSHA256  = "http://www.w3.org/2001/04/xmlenc#sha256"
	samlAlgDigestSHA384  = "http://www.w3.org/2001/04/xmldsig-more#sha384"
	samlAlgDigestSHA512  = "http://www.w3.org/2001/04/xmlenc#sha512"
	samlRefTypeObject    = "http://www.w3.org/2000/09/xmldsig#Object"
	samlRefTypeAssertion = "http://docs.oasis-open.org/wss/oasis-wss-saml-token-profile-1.1#SAMLV2.0"
)

type samlSignatureAlgorithm struct {
	uri      string
	hash     crypto.Hash
	rsa      bool
	ecdsa    bool
	shortKey string
}

func samlSignatureAlgorithms() []samlSignatureAlgorithm {
	return []samlSignatureAlgorithm{
		{samlAlgRSASHA256, crypto.SHA256, true, false, "rsa-sha256"},
		{samlAlgRSASHA384, crypto.SHA384, true, false, "rsa-sha384"},
		{samlAlgRSASHA512, crypto.SHA512, true, false, "rsa-sha512"},
		{samlAlgECDSASHA256, crypto.SHA256, false, true, "ecdsa-sha256"},
		{samlAlgECDSASHA384, crypto.SHA384, false, true, "ecdsa-sha384"},
		{samlAlgECDSASHA512, crypto.SHA512, false, true, "ecdsa-sha512"},
	}
}

func normalizeSAMLSignatureAlgorithm(raw string) (samlSignatureAlgorithm, bool) {
	value := strings.ToLower(strings.TrimSpace(raw))
	if value == "" {
		return samlSignatureAlgorithm{}, false
	}
	for _, candidate := range samlSignatureAlgorithms() {
		if value == candidate.uri || value == candidate.shortKey {
			return candidate, true
		}
	}
	return samlSignatureAlgorithm{}, false
}

func samlSignatureAlgorithmByURI(uri string) (samlSignatureAlgorithm, bool) {
	for _, candidate := range samlSignatureAlgorithms() {
		if uri == candidate.uri {
			return candidate, true
		}
	}
	return samlSignatureAlgorithm{}, false
}

func samlDigestHash(uri string) (crypto.Hash, bool) {
	switch strings.TrimSpace(uri) {
	case samlAlgDigestSHA256:
		return crypto.SHA256, true
	case samlAlgDigestSHA384:
		return crypto.SHA384, true
	case samlAlgDigestSHA512:
		return crypto.SHA512, true
	default:
		return 0, false
	}
}

func digestSAMLBytes(h crypto.Hash, raw []byte) ([]byte, error) {
	if !h.Available() {
		return nil, errors.New("hash algorithm is unavailable")
	}
	switch h {
	case crypto.SHA256:
		sum := sha256.Sum256(raw)
		return sum[:], nil
	case crypto.SHA384:
		sum := sha512.Sum384(raw)
		return sum[:], nil
	case crypto.SHA512:
		sum := sha512.Sum512(raw)
		return sum[:], nil
	default:
		return nil, errors.New("hash algorithm is unsupported")
	}
}

// decodeSAMLBase64Strict decodes canonical standard base64 with no whitespace,
// no control characters, correct padding, and canonical trailing bits.
func decodeSAMLBase64Strict(raw string, maxBytes int) ([]byte, error) {
	if raw == "" {
		return nil, errors.New("base64 value is empty")
	}
	if maxBytes <= 0 {
		maxBytes = defaultSAMLXMLMaxBytes
	}
	if len(raw) > ((maxBytes+2)/3)*4+4 {
		return nil, errors.New("base64 value exceeds size limit")
	}
	if len(raw)%4 != 0 {
		return nil, errors.New("base64 value length is invalid")
	}
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		ok := (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '+' || c == '/'
		if i >= len(raw)-2 && c == '=' {
			ok = true
		}
		if !ok {
			return nil, errors.New("base64 value contains invalid characters")
		}
	}
	if strings.Contains(raw[:len(raw)-2], "=") {
		return nil, errors.New("base64 padding is invalid")
	}
	if raw[len(raw)-2] == '=' && raw[len(raw)-1] != '=' {
		return nil, errors.New("base64 padding is invalid")
	}
	decoded, err := base64.StdEncoding.Strict().DecodeString(raw)
	if err != nil {
		return nil, errors.New("base64 value is malformed")
	}
	if base64.StdEncoding.EncodeToString(decoded) != raw {
		return nil, errors.New("base64 value is not canonical")
	}
	if len(decoded) > maxBytes {
		return nil, errors.New("base64 value exceeds size limit")
	}
	return decoded, nil
}

type samlSignatureState struct {
	AssertionSigned bool
	ResponseSigned  bool
}

func walkSAMLNodes(n *samlXMLNode, fn func(*samlXMLNode) error) error {
	if n == nil {
		return nil
	}
	if err := fn(n); err != nil {
		return err
	}
	for _, c := range n.Children {
		if c.Elem != nil {
			if err := walkSAMLNodes(c.Elem, fn); err != nil {
				return err
			}
		}
	}
	return nil
}

func isSAMLDSSignature(n *samlXMLNode) bool {
	return n != nil && n.Local == "Signature" && n.Space == samlXMLNSDS
}

func verifySAMLSignatures(doc *samlXMLDoc, response, assertion *samlXMLNode, certs []*x509.Certificate, now time.Time, restrictAlg string) (samlSignatureState, error) {
	if doc == nil || response == nil || assertion == nil {
		return samlSignatureState{}, federationErr("federation.saml_signature_invalid", "SAML signature validation context is incomplete")
	}
	var responseSigs, assertionSigs []*samlXMLNode
	err := walkSAMLNodes(doc.Root, func(n *samlXMLNode) error {
		if !isSAMLDSSignature(n) {
			return nil
		}
		if n.Parent == response {
			responseSigs = append(responseSigs, n)
			return nil
		}
		if n.Parent == assertion {
			assertionSigs = append(assertionSigs, n)
			return nil
		}
		return federationErr("federation.saml_signature_invalid", "SAML XML contains a signature outside the consumed assertion or response")
	})
	if err != nil {
		return samlSignatureState{}, err
	}
	if len(responseSigs) > 1 || len(assertionSigs) > 1 {
		return samlSignatureState{}, federationErr("federation.saml_signature_invalid", "SAML XML contains multiple signatures on one element")
	}
	if len(assertionSigs) != 1 {
		return samlSignatureState{}, federationErr("federation.saml_signature_invalid", "SAML assertion signature is required")
	}
	state := samlSignatureState{}
	if len(responseSigs) == 1 {
		if err := verifySAMLXMLSignature(doc, response, responseSigs[0], certs, now, restrictAlg); err != nil {
			return samlSignatureState{}, err
		}
		state.ResponseSigned = true
	}
	if err := verifySAMLXMLSignature(doc, assertion, assertionSigs[0], certs, now, restrictAlg); err != nil {
		return samlSignatureState{}, err
	}
	state.AssertionSigned = true
	return state, nil
}

func samlNodeXMLID(n *samlXMLNode) (string, error) {
	if n == nil {
		return "", federationErr("federation.saml_signature_invalid", "SAML signed element is missing")
	}
	value, ok := n.attr("ID")
	if !ok || strings.TrimSpace(value) == "" {
		return "", federationErr("federation.saml_signature_invalid", "SAML signed element is missing an ID")
	}
	if strings.ContainsAny(value, " \t\r\n") || strings.Contains(value, "#") {
		return "", federationErr("federation.saml_signature_invalid", "SAML signed element ID is invalid")
	}
	return value, nil
}

func verifySAMLXMLSignature(doc *samlXMLDoc, signed, sig *samlXMLNode, certs []*x509.Certificate, now time.Time, restrictAlg string) error {
	if len(certs) == 0 {
		return federationErr("federation.saml_signature_invalid", "SAML IdP signing certificate is not configured")
	}
	if sig.Parent != signed {
		return federationErr("federation.saml_signature_invalid", "SAML signature must be a direct child of the consumed element")
	}
	if _, ok := sig.attr("Id"); ok {
		// Signature Id is discouraged and unused; reject to avoid ambiguity.
		return federationErr("federation.saml_signature_invalid", "SAML signature attributes are not supported")
	}
	signedID, err := samlNodeXMLID(signed)
	if err != nil {
		return err
	}
	target, ok := doc.IDs[signedID]
	if !ok || target != signed {
		return federationErr("federation.saml_signature_invalid", "SAML signature reference ID is not unique to the consumed element")
	}

	if sig.hasNonWhitespaceText() {
		return federationErr("federation.saml_signature_invalid", "SAML signature element has unexpected text")
	}
	var signedInfo, signatureValue, keyInfo *samlXMLNode
	for _, child := range sig.childElements() {
		if child.Space != samlXMLNSDS {
			return federationErr("federation.saml_signature_invalid", "SAML signature contains an unexpected element")
		}
		switch child.Local {
		case "SignedInfo":
			if signedInfo != nil {
				return federationErr("federation.saml_signature_invalid", "SAML signature has duplicate SignedInfo")
			}
			signedInfo = child
		case "SignatureValue":
			if signatureValue != nil {
				return federationErr("federation.saml_signature_invalid", "SAML signature has duplicate SignatureValue")
			}
			signatureValue = child
		case "KeyInfo":
			if keyInfo != nil {
				return federationErr("federation.saml_signature_invalid", "SAML signature has duplicate KeyInfo")
			}
			keyInfo = child
		default:
			return federationErr("federation.saml_signature_invalid", "SAML signature contains an unsupported element")
		}
	}
	if signedInfo == nil || signatureValue == nil {
		return federationErr("federation.saml_signature_invalid", "SAML signature is incomplete")
	}
	if keyInfo != nil {
		// KeyInfo is never trusted; only pinned configured certificates are
		// used. Nested signatures inside KeyInfo are rejected by the
		// document-wide signature scan.
		if len(keyInfo.Attrs) > 0 && hasNonWhitespaceAttrs(keyInfo) {
			return federationErr("federation.saml_signature_invalid", "SAML signature KeyInfo attributes are unsupported")
		}
	}
	if signedInfo.hasNonWhitespaceText() {
		return federationErr("federation.saml_signature_invalid", "SAML SignedInfo has unexpected text")
	}
	var canonMethod, sigMethod, reference *samlXMLNode
	for _, child := range signedInfo.childElements() {
		if child.Space != samlXMLNSDS {
			return federationErr("federation.saml_signature_invalid", "SAML SignedInfo contains an unexpected element")
		}
		switch child.Local {
		case "CanonicalizationMethod":
			if canonMethod != nil {
				return federationErr("federation.saml_signature_invalid", "SAML SignedInfo has duplicate CanonicalizationMethod")
			}
			canonMethod = child
		case "SignatureMethod":
			if sigMethod != nil {
				return federationErr("federation.saml_signature_invalid", "SAML SignedInfo has duplicate SignatureMethod")
			}
			sigMethod = child
		case "Reference":
			if reference != nil {
				return federationErr("federation.saml_signature_invalid", "SAML signature must contain exactly one Reference")
			}
			reference = child
		default:
			return federationErr("federation.saml_signature_invalid", "SAML SignedInfo contains an unsupported element")
		}
	}
	if canonMethod == nil || sigMethod == nil || reference == nil {
		return federationErr("federation.saml_signature_invalid", "SAML SignedInfo is incomplete")
	}
	if err := checkSAMLElementOnlyAttrs(canonMethod, "Algorithm"); err != nil {
		return err
	}
	canonAlg, _ := canonMethod.attr("Algorithm")
	if canonAlg != samlAlgExcC14N {
		return federationErr("federation.saml_signature_invalid", "SAML canonicalization algorithm is not allowed")
	}
	if len(canonMethod.childElements()) != 0 {
		return federationErr("federation.saml_signature_invalid", "SAML canonicalization extension parameters are not supported")
	}
	if err := checkSAMLElementOnlyAttrs(sigMethod, "Algorithm"); err != nil {
		return err
	}
	sigAlgURI, _ := sigMethod.attr("Algorithm")
	sigAlg, ok := samlSignatureAlgorithmByURI(sigAlgURI)
	if !ok {
		return federationErr("federation.saml_signature_invalid", "SAML signature algorithm is not allowed")
	}
	if restrictAlg != "" && sigAlg.uri != restrictAlg {
		return federationErr("federation.saml_signature_invalid", "SAML signature algorithm does not match configured policy")
	}
	if len(sigMethod.childElements()) != 0 {
		return federationErr("federation.saml_signature_invalid", "SAML signature method parameters are not supported")
	}

	if reference.hasNonWhitespaceText() {
		return federationErr("federation.saml_signature_invalid", "SAML Reference has unexpected text")
	}
	for _, a := range reference.Attrs {
		if a.Space != "" || (a.Local != "URI" && a.Local != "Type") {
			return federationErr("federation.saml_signature_invalid", "SAML Reference contains an unsupported attribute")
		}
	}
	uri, hasURI := reference.attr("URI")
	if !hasURI || len(uri) < 2 || uri[0] != '#' {
		return federationErr("federation.saml_signature_invalid", "SAML Reference URI must be a same-document ID reference")
	}
	if refID := uri[1:]; refID != signedID || doc.IDs[refID] != signed {
		return federationErr("federation.saml_signature_invalid", "SAML Reference does not cover the consumed element")
	}
	if refType, hasType := reference.attr("Type"); hasType && refType != samlRefTypeObject && refType != samlRefTypeAssertion {
		return federationErr("federation.saml_signature_invalid", "SAML Reference type is not allowed")
	}
	var transforms, digestMethod, digestValue *samlXMLNode
	for _, child := range reference.childElements() {
		if child.Space != samlXMLNSDS {
			return federationErr("federation.saml_signature_invalid", "SAML Reference contains an unexpected element")
		}
		switch child.Local {
		case "Transforms":
			if transforms != nil {
				return federationErr("federation.saml_signature_invalid", "SAML Reference has duplicate Transforms")
			}
			transforms = child
		case "DigestMethod":
			if digestMethod != nil {
				return federationErr("federation.saml_signature_invalid", "SAML Reference has duplicate DigestMethod")
			}
			digestMethod = child
		case "DigestValue":
			if digestValue != nil {
				return federationErr("federation.saml_signature_invalid", "SAML Reference has duplicate DigestValue")
			}
			digestValue = child
		default:
			return federationErr("federation.saml_signature_invalid", "SAML Reference contains an unsupported element")
		}
	}
	if transforms == nil || digestMethod == nil || digestValue == nil {
		return federationErr("federation.saml_signature_invalid", "SAML Reference is incomplete")
	}
	if transforms.hasNonWhitespaceText() || len(transforms.Attrs) > 0 {
		return federationErr("federation.saml_signature_invalid", "SAML Transforms element is malformed")
	}
	transformNodes := transforms.childElements()
	if len(transformNodes) == 0 || len(transformNodes) > 2 {
		return federationErr("federation.saml_signature_invalid", "SAML Reference transforms are not allowed")
	}
	enveloped := false
	c14nTransform := false
	for i, tn := range transformNodes {
		if tn.Space != samlXMLNSDS || tn.Local != "Transform" || len(tn.childElements()) != 0 || tn.hasNonWhitespaceText() {
			return federationErr("federation.saml_signature_invalid", "SAML Reference transform is unsupported")
		}
		if err := checkSAMLElementOnlyAttrs(tn, "Algorithm"); err != nil {
			return err
		}
		alg, _ := tn.attr("Algorithm")
		switch alg {
		case samlAlgEnvelopedSig:
			if enveloped || i != 0 || (len(transformNodes) == 2 && i > 0) {
				return federationErr("federation.saml_signature_invalid", "SAML enveloped-signature transform is out of order")
			}
			if len(transformNodes) == 2 && i != 0 {
				return federationErr("federation.saml_signature_invalid", "SAML enveloped-signature transform is out of order")
			}
			enveloped = true
		case samlAlgExcC14N:
			if c14nTransform {
				return federationErr("federation.saml_signature_invalid", "SAML canonicalization transform is duplicated")
			}
			if len(transformNodes) == 2 && i != 1 {
				return federationErr("federation.saml_signature_invalid", "SAML canonicalization transform must be last")
			}
			c14nTransform = true
		default:
			return federationErr("federation.saml_signature_invalid", "SAML Reference transform is not allowed")
		}
	}
	if !c14nTransform {
		return federationErr("federation.saml_signature_invalid", "SAML Reference requires exclusive canonicalization")
	}

	if err := checkSAMLElementOnlyAttrs(digestMethod, "Algorithm"); err != nil {
		return err
	}
	digestAlgURI, _ := digestMethod.attr("Algorithm")
	digestHash, ok := samlDigestHash(digestAlgURI)
	if !ok {
		return federationErr("federation.saml_signature_invalid", "SAML digest algorithm is not allowed")
	}
	if len(digestMethod.childElements()) != 0 {
		return federationErr("federation.saml_signature_invalid", "SAML DigestMethod parameters are not supported")
	}
	if len(digestValue.Attrs) != 0 || len(digestValue.childElements()) != 0 {
		return federationErr("federation.saml_signature_invalid", "SAML DigestValue is malformed")
	}
	digestText, err := digestValue.trimmedText()
	if err != nil {
		return federationErr("federation.saml_signature_invalid", "SAML DigestValue is malformed")
	}
	expectedDigest, err := decodeSAMLBase64Strict(digestText, 256)
	if err != nil || len(expectedDigest) == 0 {
		return federationErr("federation.saml_signature_invalid", "SAML DigestValue encoding is invalid")
	}
	var removed *samlXMLNode
	if enveloped {
		removed = sig
	}
	canonicalSigned := canonicalizeSAMLExclusive(signed, removed)
	computedDigest, err := digestSAMLBytes(digestHash, canonicalSigned)
	if err != nil || len(computedDigest) != len(expectedDigest) ||
		subtle.ConstantTimeCompare(computedDigest, expectedDigest) != 1 {
		return federationErr("federation.saml_signature_invalid", "SAML signed content digest does not match")
	}

	if len(signatureValue.Attrs) != 0 || len(signatureValue.childElements()) != 0 {
		return federationErr("federation.saml_signature_invalid", "SAML SignatureValue is malformed")
	}
	sigText, err := signatureValue.trimmedText()
	if err != nil {
		return federationErr("federation.saml_signature_invalid", "SAML SignatureValue is malformed")
	}
	sigBytes, err := decodeSAMLBase64Strict(sigText, 16<<10)
	if err != nil || len(sigBytes) == 0 {
		return federationErr("federation.saml_signature_invalid", "SAML SignatureValue encoding is invalid")
	}
	canonicalSignedInfo := canonicalizeSAMLExclusive(signedInfo, nil)
	signedDigest, err := digestSAMLBytes(sigAlg.hash, canonicalSignedInfo)
	if err != nil {
		return federationErr("federation.saml_signature_invalid", "SAML signature hashing failed")
	}
	verifiedValidCert := false
	verified := false
	for _, cert := range certs {
		if cert == nil {
			continue
		}
		if now.Before(cert.NotBefore) || now.After(cert.NotAfter) {
			continue
		}
		verifiedValidCert = true
		switch {
		case sigAlg.rsa:
			pub, ok := cert.PublicKey.(*rsa.PublicKey)
			if !ok || pub == nil || pub.N.BitLen() < 2048 {
				continue
			}
			if err := rsa.VerifyPKCS1v15(pub, sigAlg.hash, signedDigest, sigBytes); err == nil {
				verified = true
			}
		case sigAlg.ecdsa:
			pub, ok := cert.PublicKey.(*ecdsa.PublicKey)
			if !ok || pub == nil {
				continue
			}
			if ecdsa.VerifyASN1(pub, signedDigest, sigBytes) {
				verified = true
			}
		}
		if verified {
			break
		}
	}
	if !verifiedValidCert {
		return federationErr("federation.saml_signature_invalid", "SAML signing certificate is not valid at the validation time")
	}
	if !verified {
		return federationErr("federation.saml_signature_invalid", "SAML XML signature verification failed")
	}
	return nil
}

func hasNonWhitespaceAttrs(n *samlXMLNode) bool {
	if n == nil {
		return false
	}
	for _, a := range n.Attrs {
		if strings.TrimSpace(a.Value) != "" {
			return true
		}
	}
	return false
}

func checkSAMLElementOnlyAttrs(n *samlXMLNode, allowed ...string) error {
	for _, a := range n.Attrs {
		if a.Space != "" {
			return federationErr("federation.saml_signature_invalid", "SAML signature element contains an unsupported attribute")
		}
		ok := false
		for _, name := range allowed {
			if a.Local == name {
				ok = true
				break
			}
		}
		if !ok {
			return federationErr("federation.saml_signature_invalid", "SAML signature element contains an unsupported attribute")
		}
	}
	return nil
}
