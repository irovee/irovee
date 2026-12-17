package ceremony

// Wave-3b MFA one-time recovery codes: 10 raw codes shown once, stored
// only as purpose-bound $argon2id-secret$ verifiers in authenticator
// rows of type recovery. Regenerating revokes the previous active set;
// consumption retires exactly one code atomically.

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/store"
)

// MFARecoveryCodesResult is returned only at generation time.
type MFARecoveryCodesResult struct {
	Codes     []string  `json:"codes,omitempty"`
	Count     int       `json:"count"`
	CreatedAt time.Time `json:"created_at"`
}

func mfaRecoveryCode() (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	encoded := strings.ToUpper(base64.RawURLEncoding.EncodeToString(buf))
	return encoded[:5] + "-" + encoded[5:10] + "-" + encoded[10:15], nil
}

// GenerateMFARecoveryCodes revokes active codes and issues a fresh set
// of 10 single-use recovery codes for the tenant member.
func GenerateMFARecoveryCodes(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, tenantID, accountID string, now time.Time) (MFARecoveryCodesResult, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return MFARecoveryCodesResult{}, ErrMisconfigured
	}
	tenantID = strings.TrimSpace(tenantID)
	accountID = strings.TrimSpace(accountID)
	if tenantID == "" || accountID == "" {
		return MFARecoveryCodesResult{}, errors.New("ceremony: tenant and account are required (from token context)")
	}
	authCtx, ok, err := st.ResolveMFAAuthContext(ctx, tx, tenantID, accountID)
	if err != nil {
		return MFARecoveryCodesResult{}, err
	}
	if !ok {
		return MFARecoveryCodesResult{}, ErrAccountInactive
	}
	if err := st.RevokeActiveMFARecoveryCodes(ctx, tx, tenantID, accountID, now); err != nil {
		return MFARecoveryCodesResult{}, err
	}
	codes := make([]string, 0, mfaRecoveryCodeCount)
	seen := map[string]bool{}
	for len(codes) < mfaRecoveryCodeCount {
		code, err := mfaRecoveryCode()
		if err != nil {
			return MFARecoveryCodesResult{}, err
		}
		if seen[code] {
			continue
		}
		seen[code] = true
		hash, err := HashSecret(code)
		if err != nil {
			return MFARecoveryCodesResult{}, err
		}
		id, err := newV7(now)
		if err != nil {
			return MFARecoveryCodesResult{}, err
		}
		rec := &store.MFAAuthenticator{
			ID: id, TenantID: tenantID, AccountID: accountID,
			AuthenticatorType: "recovery", SecretHash: hash,
			ProfileVersion: "recovery-v1", RealmID: authCtx.RealmID,
			Status: mfaRecoveryActive, CreatedBy: accountID, UpdatedBy: accountID,
			CreatedAt: now, UpdatedAt: now,
		}
		if err := st.CreateMFAAuthenticator(ctx, tx, rec); err != nil {
			return MFARecoveryCodesResult{}, err
		}
		codes = append(codes, code)
	}
	return MFARecoveryCodesResult{Codes: codes, Count: len(codes), CreatedAt: now}, nil
}
