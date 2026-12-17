package ceremony

// JWKS serving: read-only projection of the stored signing keys.
// Only public halves of active + retiring keys are exposed (the
// statuses that may still verify tokens); private material never
// leaves the store layer. The document is public and cacheable, and
// needs no tenant context — key selection is by realm, which is a
// routing parameter, not an authority source.

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"strings"

	"github.com/irovee/irovee/modules/auth/store"
)

// JWKSForRealm builds the {"keys": [...]} document for a realm.
// Realms without keys yield an empty key list, not an error.
// Unparseable or non-RSA keys are skipped (fail closed per key,
// never fail the whole document).
func JWKSForRealm(ctx context.Context, st *store.Store, q store.Querier, realmID string) (map[string]any, error) {
	if strings.TrimSpace(realmID) == "" {
		return nil, ErrTokenUnknown
	}
	materials, err := st.ListActiveJWKSKeys(ctx, q, realmID)
	if err != nil {
		return nil, err
	}
	keys := make([]any, 0, len(materials))
	for _, material := range materials {
		key, ok := rsaJWK(material.KID, material.Algorithm, material.PublicKeyPEM)
		if !ok {
			continue
		}
		keys = append(keys, key)
	}
	return map[string]any{"keys": keys}, nil
}

// rsaJWK renders one RSA public key in JWK form. Only RS256-family
// algorithms are served; anything else is skipped.
func rsaJWK(kid, alg, publicPEM string) (map[string]any, bool) {
	alg = strings.ToUpper(strings.TrimSpace(alg))
	if alg != "RS256" {
		return nil, false
	}
	block, _ := pem.Decode([]byte(publicPEM))
	if block == nil {
		return nil, false
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, false
	}
	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, false
	}
	return map[string]any{
		"kty": "RSA",
		"use": "sig",
		"alg": alg,
		"kid": kid,
		"n":   base64.RawURLEncoding.EncodeToString(rsaPub.N.Bytes()),
		"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(rsaPub.E)).Bytes()),
	}, true
}
