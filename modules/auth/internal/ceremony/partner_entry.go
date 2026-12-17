package ceremony

// Wave-5 partner hosted entry and public signup ceremonies.
//
// Security invariants carried from the reference auth module:
//   - Partner identity is resolved only from the exact registered
//     customer_web/admin_web host row (no host suffix/wildcard or payload
//     partner/tenant selector).
//   - OTP codes, email lookup keys, handoff tokens, and signup-session
//     tokens persist only as purpose-bound HMAC-SHA256 hex digests with the
//     exact legacy "scope|part" separator construction.
//   - Email addresses persist only as AES-256-GCM ciphertext under a key
//     derived from the configured secret ("partner-entry-encryption|<secret>").
//   - TTLs and attempt budgets match legacy: challenge 10m (3 requests per
//     15m per partner+email+purpose, 5 wrong guesses locks), signup session
//     15m, login handoff 5m single-use exact-host.
//   - Signup idempotency compares a SHA-256 digest of the normalized
//     request; same key + same digest replays the stored enrollment, same
//     key + different digest conflicts, duplicate customer codes conflict.

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"regexp"
	"strings"
	"time"

	"github.com/irovee/starter-base/hostpolicy"

	"github.com/irovee/irovee/modules/auth/store"
)

var (
	ErrPartnerEntryHostNotFound                = errors.New("ceremony: partner entry host was not found")
	ErrPartnerAdminHostNotFound                = errors.New("ceremony: partner admin host was not found")
	ErrPartnerAdminIdentityNotReady            = errors.New("ceremony: partner admin identity is not ready")
	ErrPartnerEntryInvalidEmail                = errors.New("ceremony: valid email is required")
	ErrPartnerEntryInvalidCode                 = errors.New("ceremony: invalid or expired verification code")
	ErrPartnerEntryRateLimited                 = errors.New("ceremony: too many verification codes were requested")
	ErrPartnerEntryChallengeUsed               = errors.New("ceremony: verification challenge is no longer usable")
	ErrPartnerEntryWorkspaceNotFound           = errors.New("ceremony: customer workspace was not found")
	ErrPartnerEntryInvalidHandoff              = errors.New("ceremony: login handoff is invalid or expired")
	ErrPartnerEntryNotificationTenantMissing   = errors.New("ceremony: partner notification context is not configured")
	ErrPartnerSignupNotConfigured              = errors.New("ceremony: partner signup is not configured")
	ErrPartnerSignupSessionInvalid             = errors.New("ceremony: signup session is invalid or expired")
	ErrPartnerSignupChallengeUsed              = errors.New("ceremony: signup verification challenge is no longer usable")
	ErrPartnerSignupIdempotencyConflict        = errors.New("ceremony: Idempotency-Key was already used for a different signup request")
	ErrPartnerSignupCustomerCodeConflict       = errors.New("ceremony: customer code is already registered")
	ErrPartnerSignupCustomerCodeReserved       = errors.New("ceremony: customer code is reserved")
	ErrPartnerSignupInvalidRequest             = errors.New("ceremony: valid offer, customer name/code, and administrator name are required")
	ErrPartnerSignupNotFound                   = errors.New("ceremony: signup was not found")
	ErrPartnerSignupSellerWorkspaceUnavailable = errors.New("ceremony: partner signup is temporarily unavailable")
)

const (
	partnerChallengeTTL       = 10 * time.Minute
	partnerChallengeWindow    = 15 * time.Minute
	partnerChallengeMaxPerWin = 3
	partnerChallengeMaxTries  = 5
	partnerSignupSessionTTL   = 15 * time.Minute
	partnerLoginHandoffTTL    = 5 * time.Minute
	partnerVerifiedProofHizon = 72 * time.Hour
)

var partnerCustomerCodePattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,61}[a-z0-9]$`)

// PartnerEntryNotifier delivers the raw OTP code out of band. It is an
// interface so the pilot can inject Mailpit/notification adapters without
// embedding HTTP participants in the ceremony or tests.
type PartnerEntryNotifier interface {
	SendPartnerEntryCode(context.Context, PartnerEntryCodeNotification) error
}

// PartnerEntryCodeNotification is the out-of-band code delivery payload.
type PartnerEntryCodeNotification struct {
	ApplicationID string
	PartnerID     string
	PartnerName   string
	Email         string
	Code          string
	ExpiresAt     time.Time
}

// PartnerEntryBootstrap is the public customer-entry bootstrap projection.
type PartnerEntryBootstrap struct {
	PartnerName          string
	PartnerSlug          string
	EntryHost            string
	Branding             map[string]any
	SignupEnabled        bool
	SignupDisabledReason string
}

// PartnerAdminBootstrap is the public partner-admin bootstrap projection.
type PartnerAdminBootstrap struct {
	PartnerRef      string
	PartnerName     string
	PartnerSlug     string
	ApplicationID   string
	ApplicationSlug string
	Host            string
	AuthIssuer      string
	AuthClientID    string
	AuthAudience    string
	Branding        map[string]any
}

// PartnerEntryWorkspace is one discovered active customer workspace.
type PartnerEntryWorkspace struct {
	TenantID string
	Name     string
	Slug     string
	Host     string
	ClientID string
}

// PartnerSignupOffer is the public offer projection returned by the signup
// gateway (commercial data stays owned by the gateway participant).
type PartnerSignupOffer struct {
	OfferVersionRef string           `json:"offer_version_ref"`
	ProductKey      string           `json:"product_key"`
	Name            string           `json:"name"`
	ProductName     string           `json:"product_name"`
	PackageName     string           `json:"package_name"`
	Currency        string           `json:"currency"`
	CommercialModel string           `json:"commercial_model"`
	BillingInterval string           `json:"billing_interval,omitempty"`
	IntervalCount   int              `json:"interval_count"`
	AmountMinor     int64            `json:"amount_minor"`
	TrialDays       int64            `json:"trial_days"`
	Capabilities    []string         `json:"capabilities"`
	Limits          map[string]int64 `json:"limits"`
}

// PartnerSignupEnrollment is the gateway enrollment outcome.
type PartnerSignupEnrollment struct {
	EnrollmentRef string         `json:"enrollment_ref"`
	Status        string         `json:"status"`
	CustomerURL   string         `json:"customer_url,omitempty"`
	Checkout      map[string]any `json:"checkout,omitempty"`
}

// PartnerSignupEnrollmentRequest carries server-derived signup identity to
// the signup gateway. Application/partner/tenant fields are never accepted
// from a browser payload.
type PartnerSignupEnrollmentRequest struct {
	SignupRef          string         `json:"signup_ref"`
	PartnerRef         string         `json:"partner_ref"`
	EntryHost          string         `json:"entry_host"`
	OfferVersionRef    string         `json:"offer_version_ref"`
	CustomerName       string         `json:"customer_name"`
	CustomerCode       string         `json:"customer_code"`
	AdministratorName  string         `json:"administrator_name"`
	AdministratorEmail string         `json:"administrator_email"`
	Branding           map[string]any `json:"branding,omitempty"`
	ApplicationID      string         `json:"-"`
	ApplicationSlug    string         `json:"application_slug,omitempty"`
	BillingTenantID    string         `json:"-"`
}

// PartnerSignupGateway is the in-process participant seam for partner
// signup. The pilot supplies an in-process implementation; no HTTP
// participant is contacted from this package.
type PartnerSignupGateway interface {
	Offers(context.Context, store.PartnerEntryPartner) ([]PartnerSignupOffer, error)
	Enroll(context.Context, PartnerSignupEnrollmentRequest) (PartnerSignupEnrollment, error)
	Status(context.Context, store.PartnerEntryPartner, string) (PartnerSignupEnrollment, error)
}

// InProcessPartnerSignupGateway is the pilot's participant-free gateway. It
// returns configured offers and mints deterministic local enrollment rows
// without calling Billing or Payment over HTTP.
type InProcessPartnerSignupGateway struct {
	OffersList   []PartnerSignupOffer
	EnrollStatus string
	CustomerURL  string
	Checkout     map[string]any
}

// NewInProcessPartnerSignupGateway builds the in-process gateway.
func NewInProcessPartnerSignupGateway(offers ...PartnerSignupOffer) *InProcessPartnerSignupGateway {
	return &InProcessPartnerSignupGateway{OffersList: append([]PartnerSignupOffer(nil), offers...)}
}

func (g *InProcessPartnerSignupGateway) Offers(_ context.Context, _ store.PartnerEntryPartner) ([]PartnerSignupOffer, error) {
	if g == nil {
		return []PartnerSignupOffer{}, nil
	}
	return append([]PartnerSignupOffer(nil), g.OffersList...), nil
}

func (g *InProcessPartnerSignupGateway) Enroll(_ context.Context, req PartnerSignupEnrollmentRequest) (PartnerSignupEnrollment, error) {
	now := time.Now().UTC()
	ref, err := newV7(now)
	if err != nil {
		return PartnerSignupEnrollment{}, err
	}
	status := "provisioning"
	customerURL := ""
	var checkout map[string]any
	if g != nil {
		if strings.TrimSpace(g.EnrollStatus) != "" {
			status = strings.TrimSpace(g.EnrollStatus)
		}
		customerURL = g.CustomerURL
		checkout = g.Checkout
	}
	_ = req
	return PartnerSignupEnrollment{EnrollmentRef: "inproc-" + ref, Status: status, CustomerURL: customerURL, Checkout: checkout}, nil
}

func (g *InProcessPartnerSignupGateway) Status(_ context.Context, _ store.PartnerEntryPartner, enrollmentRef string) (PartnerSignupEnrollment, error) {
	status := "provisioning"
	customerURL := ""
	if g != nil {
		if strings.TrimSpace(g.EnrollStatus) != "" {
			status = strings.TrimSpace(g.EnrollStatus)
		}
		customerURL = g.CustomerURL
	}
	return PartnerSignupEnrollment{EnrollmentRef: enrollmentRef, Status: status, CustomerURL: customerURL}, nil
}

// PartnerEntryService owns partner entry OTP discovery, login handoffs, and
// public signup ceremonies.
type PartnerEntryService struct {
	store    *store.Store
	cfg      Config
	notifier PartnerEntryNotifier
	signups  PartnerSignupGateway
	now      func() time.Time
	code     func() (string, error)
}

// PartnerEntryOption customizes the partner entry service.
type PartnerEntryOption func(*PartnerEntryService)

func WithPartnerEntryNotifier(n PartnerEntryNotifier) PartnerEntryOption {
	return func(s *PartnerEntryService) { s.notifier = n }
}

func WithPartnerSignupGateway(g PartnerSignupGateway) PartnerEntryOption {
	return func(s *PartnerEntryService) { s.signups = g }
}

func WithPartnerEntryClock(now func() time.Time) PartnerEntryOption {
	return func(s *PartnerEntryService) {
		if now != nil {
			s.now = func() time.Time { return now().UTC() }
		}
	}
}

func WithPartnerEntryCodeGenerator(gen func() (string, error)) PartnerEntryOption {
	return func(s *PartnerEntryService) {
		if gen != nil {
			s.code = gen
		}
	}
}

// NewPartnerEntryService builds the partner entry service. An empty
// TokenSecret fails closed.
func NewPartnerEntryService(st *store.Store, cfg Config, opts ...PartnerEntryOption) (*PartnerEntryService, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	cfg = cfg.withDefaults()
	if strings.TrimSpace(cfg.TokenSecret) == "" {
		return nil, ErrMisconfigured
	}
	svc := &PartnerEntryService{
		store: st,
		cfg:   cfg,
		now:   func() time.Time { return time.Now().UTC() },
		code:  func() (string, error) { return partnerNumericCode(6) },
	}
	for _, opt := range opts {
		opt(svc)
	}
	return svc, nil
}

func partnerNumericCode(length int) (string, error) {
	max := big.NewInt(1)
	for i := 0; i < length; i++ {
		max.Mul(max, big.NewInt(10))
	}
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%0*d", length, n.Int64()), nil
}

func partnerNormalizeHost(host string) string {
	host = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	if i := strings.IndexByte(host, ':'); i >= 0 {
		host = host[:i]
	}
	return host
}

// partnerHMACDigest is byte-identical to the reference PartnerEntryService
// digest: HMAC-SHA256(secret, parts joined with "|"), lowercase hex.
func partnerHMACDigest(secret string, parts ...string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	for i, part := range parts {
		if i > 0 {
			mac.Write([]byte{'|'})
		}
		mac.Write([]byte(part))
	}
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *PartnerEntryService) digest(parts ...string) string {
	return partnerHMACDigest(s.cfg.TokenSecret, parts...)
}

func (s *PartnerEntryService) encryptEmail(value string) ([]byte, error) {
	keyInput := append([]byte("partner-entry-encryption|"), []byte(s.cfg.TokenSecret)...)
	key := sha256.Sum256(keyInput)
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, []byte(value), nil), nil
}

func (s *PartnerEntryService) decryptEmail(value []byte) (string, error) {
	keyInput := append([]byte("partner-entry-encryption|"), []byte(s.cfg.TokenSecret)...)
	key := sha256.Sum256(keyInput)
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(value) < gcm.NonceSize() {
		return "", errors.New("invalid ciphertext")
	}
	raw, err := gcm.Open(nil, value[:gcm.NonceSize()], value[gcm.NonceSize():], nil)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// Bootstrap resolves the exact customer_web partner entry host.
func (s *PartnerEntryService) Bootstrap(ctx context.Context, host string) (PartnerEntryBootstrap, error) {
	p, err := s.resolvePartner(ctx, partnerNormalizeHost(host))
	if err != nil {
		return PartnerEntryBootstrap{}, err
	}
	enabled := strings.TrimSpace(p.BillingTenantID) != ""
	reason := ""
	if !enabled {
		reason = "partner_signup.seller_workspace_not_configured"
	}
	return PartnerEntryBootstrap{
		PartnerName: p.Name, PartnerSlug: p.Slug, EntryHost: "app." + p.BaseDomain,
		Branding: p.Branding, SignupEnabled: enabled, SignupDisabledReason: reason,
	}, nil
}

// AdminBootstrap resolves the exact admin_web partner entry host.
func (s *PartnerEntryService) AdminBootstrap(ctx context.Context, host, issuer string) (PartnerAdminBootstrap, error) {
	host = partnerNormalizeHost(host)
	p, err := s.store.ResolvePartnerAdminHost(ctx, s.store.Pool(), host)
	if err != nil {
		return PartnerAdminBootstrap{}, err
	}
	if p == nil {
		return PartnerAdminBootstrap{}, ErrPartnerAdminHostNotFound
	}
	if strings.TrimSpace(p.ApplicationID) == "" || strings.TrimSpace(p.ApplicationSlug) == "" {
		return PartnerAdminBootstrap{}, ErrPartnerAdminIdentityNotReady
	}
	return PartnerAdminBootstrap{
		PartnerRef: p.ID, PartnerName: p.Name, PartnerSlug: p.Slug,
		ApplicationID: p.ApplicationID, ApplicationSlug: p.ApplicationSlug,
		Host: "admin." + p.BaseDomain, AuthIssuer: strings.TrimRight(issuer, "/"),
		AuthClientID: p.AdminClientID, AuthAudience: p.Audience, Branding: p.Branding,
	}, nil
}

func (s *PartnerEntryService) resolvePartner(ctx context.Context, host string) (*store.PartnerEntryPartner, error) {
	p, err := s.store.ResolvePartnerEntryHost(ctx, s.store.Pool(), host)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, ErrPartnerEntryHostNotFound
	}
	return p, nil
}

// RequestCode requests a login-purpose OTP challenge for the exact host.
func (s *PartnerEntryService) RequestCode(ctx context.Context, host, email string) (string, error) {
	return s.requestCode(ctx, host, email, "login")
}

// RequestSignupCode requests a signup-purpose OTP challenge for the exact host.
func (s *PartnerEntryService) RequestSignupCode(ctx context.Context, host, email string) (string, error) {
	return s.requestCode(ctx, host, email, "signup")
}

func (s *PartnerEntryService) requestCode(ctx context.Context, host, email, purpose string) (string, error) {
	host = partnerNormalizeHost(host)
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || !strings.Contains(email, "@") {
		return "", ErrPartnerEntryInvalidEmail
	}
	p, err := s.resolvePartner(ctx, host)
	if err != nil {
		return "", err
	}
	emailHash := s.digest("email", p.ID, purpose, email)
	now := s.now()
	count, err := s.store.CountPartnerEntryChallenges(ctx, s.store.Pool(), p.ID, emailHash, now.Add(-partnerChallengeWindow))
	if err != nil {
		return "", err
	}
	if count >= partnerChallengeMaxPerWin {
		return "", ErrPartnerEntryRateLimited
	}
	code, err := s.code()
	if err != nil {
		return "", err
	}
	encrypted, err := s.encryptEmail(email)
	if err != nil {
		return "", err
	}
	id, err := newV7(now)
	if err != nil {
		return "", err
	}
	challenge := store.PartnerEntryChallenge{
		ID: id, PartnerID: p.ID, EntryHost: host, EmailHash: emailHash,
		EmailCiphertext: encrypted, EncryptionKeyID: "verification-secret-v1",
		CodeHash: s.digest("code", id, code), Status: "active", Purpose: purpose,
		ExpiresAt: now.Add(partnerChallengeTTL),
	}
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return "", err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	if err := s.store.ReplacePartnerEntryChallenge(ctx, tx, challenge, now); err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	committed = true
	if s.notifier != nil {
		if p.ApplicationID == "" || p.BillingTenantID == "" {
			return "", ErrPartnerEntryNotificationTenantMissing
		}
		if err := s.notifier.SendPartnerEntryCode(ctx, PartnerEntryCodeNotification{
			ApplicationID: p.ApplicationID, PartnerID: p.ID, PartnerName: p.Name,
			Email: email, Code: code, ExpiresAt: challenge.ExpiresAt,
		}); err != nil {
			return "", err
		}
	}
	return id, nil
}

func (s *PartnerEntryService) verifyChallenge(ctx context.Context, challengeID, code, purpose string) (*store.PartnerEntryChallenge, error) {
	challengeID = strings.TrimSpace(challengeID)
	code = strings.TrimSpace(code)
	now := s.now()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return nil, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	ch, err := s.store.LoadPartnerEntryChallengeForUpdate(ctx, tx, challengeID)
	if err != nil {
		return nil, err
	}
	if ch == nil {
		return nil, ErrPartnerEntryInvalidCode
	}
	purposeMismatch := ch.Purpose != purpose && !(purpose == "login" && ch.Purpose == "")
	if ch.Status != "active" || purposeMismatch || !ch.ExpiresAt.After(now) {
		return nil, ErrPartnerEntryInvalidCode
	}
	expected := s.digest("code", ch.ID, code)
	if subtle.ConstantTimeCompare([]byte(ch.CodeHash), []byte(expected)) != 1 {
		attempts := ch.AttemptCount + 1
		if err := s.store.RecordPartnerEntryChallengeAttempt(ctx, tx, ch.ID, attempts, attempts >= partnerChallengeMaxTries, now); err != nil {
			return nil, err
		}
		if err := tx.Commit(ctx); err != nil {
			return nil, err
		}
		committed = true
		return nil, ErrPartnerEntryInvalidCode
	}
	ok, err := s.store.MarkPartnerEntryChallengeVerified(ctx, tx, ch.ID, now)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrPartnerEntryInvalidCode
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	committed = true
	ch.Status = "verified"
	ch.VerifiedAt = &now
	ch.UpdatedAt = now
	return ch, nil
}

// Verify consumes a login-purpose OTP challenge and lists the active
// customer workspaces for that verified address under the challenge partner.
func (s *PartnerEntryService) Verify(ctx context.Context, challengeID, code string) ([]PartnerEntryWorkspace, error) {
	verified, err := s.verifyChallenge(ctx, challengeID, code, "login")
	if err != nil {
		return nil, err
	}
	email, err := s.decryptEmail(verified.EmailCiphertext)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListPartnerEntryWorkspaces(ctx, s.store.Pool(), verified.PartnerID, HashAccountIdentifier(s.cfg.TokenSecret, email))
	if err != nil {
		return nil, err
	}
	out := make([]PartnerEntryWorkspace, 0, len(rows))
	for _, row := range rows {
		out = append(out, PartnerEntryWorkspace{
			TenantID: row.TenantID, Name: row.Name, Slug: row.Slug,
			Host: row.Host, ClientID: row.ClientID,
		})
	}
	return out, nil
}

// VerifySignup verifies a signup-purpose OTP for the exact partner host and
// mints a 15-minute host-bound signup session token bound to the verified
// challenge email ciphertext.
func (s *PartnerEntryService) VerifySignup(ctx context.Context, host, challengeID, code string) (string, error) {
	host = partnerNormalizeHost(host)
	p, err := s.resolvePartner(ctx, host)
	if err != nil {
		return "", err
	}
	ch, err := s.verifyChallenge(ctx, challengeID, code, "signup")
	if err != nil {
		return "", err
	}
	if ch.PartnerID != p.ID || ch.EntryHost != host || ch.Status != "verified" {
		return "", ErrPartnerEntryInvalidCode
	}
	raw, err := rawToken()
	if err != nil {
		return "", err
	}
	now := s.now()
	sessionID, err := newV7(now)
	if err != nil {
		return "", err
	}
	session := store.PartnerSignupSession{
		ID: sessionID, ChallengeID: ch.ID, PartnerID: p.ID, EntryHost: host,
		EmailCiphertext: ch.EmailCiphertext, TokenHash: s.digest("signup-session", raw),
		Status: "active", ExpiresAt: now.Add(partnerSignupSessionTTL),
	}
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return "", err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	ok, err := s.store.CreatePartnerSignupSession(ctx, tx, session, now)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", ErrPartnerSignupChallengeUsed
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	committed = true
	return raw, nil
}

// CreateHandoff mints a 5-minute single-use handoff for the exact active
// customer host if it belongs to a workspace discovered for the verified
// challenge email; the challenge transitions to consumed in the same tx.
func (s *PartnerEntryService) CreateHandoff(ctx context.Context, challengeID, customerHost string) (string, error) {
	customerHost = partnerNormalizeHost(customerHost)
	now := s.now()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return "", err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	ch, err := s.store.LoadPartnerEntryChallengeForUpdate(ctx, tx, strings.TrimSpace(challengeID))
	if err != nil {
		return "", err
	}
	if ch == nil {
		return "", ErrPartnerEntryInvalidCode
	}
	if ch.Status != "verified" || !ch.ExpiresAt.After(now) {
		return "", ErrPartnerEntryChallengeUsed
	}
	email, err := s.decryptEmail(ch.EmailCiphertext)
	if err != nil {
		return "", err
	}
	workspaces, err := s.store.ListPartnerEntryWorkspaces(ctx, tx, ch.PartnerID, HashAccountIdentifier(s.cfg.TokenSecret, email))
	if err != nil {
		return "", err
	}
	var selected *store.PartnerEntryWorkspace
	for i := range workspaces {
		if strings.EqualFold(workspaces[i].Host, customerHost) {
			selected = &workspaces[i]
			break
		}
	}
	if selected == nil {
		return "", ErrPartnerEntryWorkspaceNotFound
	}
	raw, err := rawToken()
	if err != nil {
		return "", err
	}
	handoffID, err := newV7(now)
	if err != nil {
		return "", err
	}
	handoff := store.PartnerLoginHandoff{
		ID: handoffID, ChallengeID: ch.ID, PartnerID: ch.PartnerID,
		CustomerTenantID: selected.TenantID, CustomerHost: selected.Host,
		TokenHash: s.digest("handoff", raw), Status: "active",
		ExpiresAt: now.Add(partnerLoginHandoffTTL),
	}
	ok, err := s.store.CreatePartnerLoginHandoff(ctx, tx, handoff, now)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", ErrPartnerEntryChallengeUsed
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	committed = true
	return raw, nil
}

// ConsumeHandoff consumes a single-use handoff bound to the exact customer
// host and returns the decrypted verified email address.
func (s *PartnerEntryService) ConsumeHandoff(ctx context.Context, host, raw string) (string, error) {
	host = partnerNormalizeHost(host)
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ErrPartnerEntryInvalidHandoff
	}
	now := s.now()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return "", err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	ch, _, err := s.store.ConsumePartnerLoginHandoff(ctx, tx, s.digest("handoff", raw), host, now)
	if err != nil {
		return "", err
	}
	if ch == nil {
		return "", ErrPartnerEntryInvalidHandoff
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	committed = true
	email, err := s.decryptEmail(ch.EmailCiphertext)
	if err != nil {
		return "", err
	}
	return email, nil
}

func requirePartnerBillingWorkspace(p *store.PartnerEntryPartner) error {
	if strings.TrimSpace(p.ApplicationID) == "" || strings.TrimSpace(p.BillingTenantID) == "" || p.ApplicationID == p.BillingTenantID {
		return ErrPartnerSignupSellerWorkspaceUnavailable
	}
	return nil
}

// SignupOffers lists public offers from the configured in-process gateway
// after resolving the exact customer_web partner host and seller workspace.
func (s *PartnerEntryService) SignupOffers(ctx context.Context, host string) ([]PartnerSignupOffer, error) {
	p, err := s.resolvePartner(ctx, partnerNormalizeHost(host))
	if err != nil {
		return nil, err
	}
	if err := requirePartnerBillingWorkspace(p); err != nil {
		return nil, err
	}
	if s.signups == nil {
		return nil, ErrPartnerSignupNotConfigured
	}
	return s.signups.Offers(ctx, *p)
}

// CreateSignup consumes a host-bound signup session and creates or replays a
// partner_public_signups row keyed by (partner_id, idempotency_key). The
// request digest is compared for replay/conflict; the gateway enrollment
// result transitions the row from submitted to its enrollment status.
func (s *PartnerEntryService) CreateSignup(ctx context.Context, host, sessionToken, idempotencyKey string, req PartnerSignupEnrollmentRequest) (*store.PartnerPublicSignup, PartnerSignupEnrollment, error) {
	host = partnerNormalizeHost(host)
	p, err := s.resolvePartner(ctx, host)
	if err != nil {
		return nil, PartnerSignupEnrollment{}, err
	}
	if err := requirePartnerBillingWorkspace(p); err != nil {
		return nil, PartnerSignupEnrollment{}, err
	}
	if s.signups == nil {
		return nil, PartnerSignupEnrollment{}, ErrPartnerSignupNotConfigured
	}
	req.CustomerName = strings.TrimSpace(req.CustomerName)
	req.CustomerCode = strings.ToLower(strings.TrimSpace(req.CustomerCode))
	req.AdministratorName = strings.TrimSpace(req.AdministratorName)
	req.OfferVersionRef = strings.TrimSpace(req.OfferVersionRef)
	if req.OfferVersionRef == "" || req.CustomerName == "" || req.AdministratorName == "" || !partnerCustomerCodePattern.MatchString(req.CustomerCode) {
		return nil, PartnerSignupEnrollment{}, ErrPartnerSignupInvalidRequest
	}
	if hostpolicy.IsReservedCustomerLabel(req.CustomerCode) {
		return nil, PartnerSignupEnrollment{}, ErrPartnerSignupCustomerCodeReserved
	}
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if idempotencyKey == "" {
		return nil, PartnerSignupEnrollment{}, fmt.Errorf("%w: Idempotency-Key is required", ErrPartnerSignupInvalidRequest)
	}
	now := s.now()
	session, err := s.store.LoadPartnerSignupSession(ctx, s.store.Pool(), s.digest("signup-session", strings.TrimSpace(sessionToken)), host, p.ID, now)
	if err != nil {
		return nil, PartnerSignupEnrollment{}, err
	}
	if session == nil {
		return nil, PartnerSignupEnrollment{}, ErrPartnerSignupSessionInvalid
	}
	email, err := s.decryptEmail(session.EmailCiphertext)
	if err != nil {
		return nil, PartnerSignupEnrollment{}, err
	}
	branding, err := json.Marshal(req.Branding)
	if err != nil {
		return nil, PartnerSignupEnrollment{}, fmt.Errorf("%w: branding is invalid", ErrPartnerSignupInvalidRequest)
	}
	digestInput, err := json.Marshal(struct {
		OfferVersionRef   string
		CustomerName      string
		CustomerCode      string
		AdministratorName string
		Branding          json.RawMessage
	}{req.OfferVersionRef, req.CustomerName, req.CustomerCode, req.AdministratorName, branding})
	if err != nil {
		return nil, PartnerSignupEnrollment{}, err
	}
	sum := sha256.Sum256(digestInput)
	requestDigest := hex.EncodeToString(sum[:])
	signupID, err := newV7(now)
	if err != nil {
		return nil, PartnerSignupEnrollment{}, err
	}
	signup := &store.PartnerPublicSignup{
		ID: signupID, PartnerID: p.ID, EntryHost: host, SignupSessionID: session.ID,
		IdempotencyKey: idempotencyKey, OfferVersionRef: req.OfferVersionRef,
		CustomerName: req.CustomerName, CustomerCode: req.CustomerCode,
		AdministratorName: req.AdministratorName, BrandingJSON: string(branding),
		Status: "submitted", RequestDigest: requestDigest,
	}
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return nil, PartnerSignupEnrollment{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	existing, created, err := s.store.CreatePartnerPublicSignup(ctx, tx, *signup, idempotencyKey, now)
	if err != nil {
		if constraint := store.PartnerUniqueViolationConstraint(err); strings.Contains(constraint, "customer_code") || strings.Contains(err.Error(), "customer_code") {
			return nil, PartnerSignupEnrollment{}, ErrPartnerSignupCustomerCodeConflict
		}
		return nil, PartnerSignupEnrollment{}, err
	}
	if existing == nil {
		return nil, PartnerSignupEnrollment{}, ErrPartnerSignupSessionInvalid
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, PartnerSignupEnrollment{}, err
	}
	committed = true
	signup = existing
	if !created {
		if signup.RequestDigest != "" && subtle.ConstantTimeCompare([]byte(signup.RequestDigest), []byte(requestDigest)) != 1 {
			return nil, PartnerSignupEnrollment{}, ErrPartnerSignupIdempotencyConflict
		}
		if signup.BillingEnrollmentRef != "" {
			out := PartnerSignupEnrollment{
				EnrollmentRef: signup.BillingEnrollmentRef, Status: signup.Status,
				CustomerURL: signup.CustomerURL,
			}
			if strings.TrimSpace(signup.CheckoutJSON) != "" && signup.CheckoutJSON != "null" {
				_ = json.Unmarshal([]byte(signup.CheckoutJSON), &out.Checkout)
			}
			return signup, out, nil
		}
	}
	enrollReq := req
	enrollReq.SignupRef = signup.ID
	enrollReq.PartnerRef = p.ID
	enrollReq.EntryHost = host
	enrollReq.AdministratorEmail = email
	enrollReq.ApplicationID = p.ApplicationID
	enrollReq.ApplicationSlug = p.ApplicationSlug
	enrollReq.BillingTenantID = p.BillingTenantID
	out, err := s.signups.Enroll(ctx, enrollReq)
	if err != nil {
		return signup, PartnerSignupEnrollment{}, err
	}
	switch out.Status {
	case "submitted", "payment_required", "provisioning", "active", "failed":
	default:
		return signup, out, fmt.Errorf("%w: unsupported enrollment status %q", ErrPartnerSignupInvalidRequest, out.Status)
	}
	checkout, err := json.Marshal(out.Checkout)
	if err != nil {
		return signup, out, err
	}
	if err := s.store.UpdatePartnerSignupEnrollment(ctx, s.store.Pool(), signup.ID, out.EnrollmentRef, out.Status, string(checkout), s.now()); err != nil {
		return signup, out, err
	}
	signup.BillingEnrollmentRef = out.EnrollmentRef
	signup.Status = out.Status
	signup.CheckoutJSON = string(checkout)
	signup.CustomerURL = out.CustomerURL
	return signup, out, nil
}

// SignupStatus returns the exact partner + host scoped signup and its
// enrollment status, refreshing from the gateway when configured.
func (s *PartnerEntryService) SignupStatus(ctx context.Context, host, signupID string) (*store.PartnerPublicSignup, PartnerSignupEnrollment, error) {
	host = partnerNormalizeHost(host)
	p, err := s.resolvePartner(ctx, host)
	if err != nil {
		return nil, PartnerSignupEnrollment{}, err
	}
	if err := requirePartnerBillingWorkspace(p); err != nil {
		return nil, PartnerSignupEnrollment{}, err
	}
	signup, err := s.store.GetPartnerPublicSignup(ctx, s.store.Pool(), signupID, p.ID, host)
	if err != nil {
		return nil, PartnerSignupEnrollment{}, err
	}
	if signup == nil {
		return nil, PartnerSignupEnrollment{}, ErrPartnerSignupNotFound
	}
	out := PartnerSignupEnrollment{
		EnrollmentRef: signup.BillingEnrollmentRef, Status: signup.Status,
		CustomerURL: signup.CustomerURL,
	}
	if s.signups != nil && signup.BillingEnrollmentRef != "" {
		if refreshed, refreshErr := s.signups.Status(ctx, *p, signup.BillingEnrollmentRef); refreshErr == nil {
			out = refreshed
		}
	}
	return signup, out, nil
}

// VerifiedSignupEmail proves the exact partner verified the exact address
// through a signup-purpose challenge whose session created the exact
// customer code, inside the 72h proof horizon. Fail-closed.
func (s *PartnerEntryService) VerifiedSignupEmail(ctx context.Context, partnerID, customerCode, adminEmail string) bool {
	partnerID = strings.TrimSpace(partnerID)
	customerCode = strings.TrimSpace(customerCode)
	adminEmail = strings.ToLower(strings.TrimSpace(adminEmail))
	if s == nil || s.store == nil || partnerID == "" || customerCode == "" || adminEmail == "" || !strings.Contains(adminEmail, "@") {
		return false
	}
	emailHash := s.digest("email", partnerID, "signup", adminEmail)
	ok, err := s.store.HasVerifiedPartnerSignup(ctx, s.store.Pool(), partnerID, customerCode, emailHash, s.now().Add(-partnerVerifiedProofHizon))
	if err != nil || !ok {
		return false
	}
	return true
}
