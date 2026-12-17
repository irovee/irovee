package providers

// S3-compatible BrandingAssetStore. The client is a strict, small HTTP
// adapter with an injectable Signer interface and a stdlib AWS Signature
// Version 4 implementation (service "s3"). Constructors perform no network
// activity. Path-style URLs are used unless VirtualHosted is explicitly set.

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

var _ ceremony.BrandingAssetStore = (*S3AssetStore)(nil)

const (
	s3Provider  = "s3_assets"
	s3EmptyHash = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
)

// Signer signs outbound S3 requests in place. Implementations must set the
// authorization headers; payloadHash is the hex SHA-256 of the request payload.
type Signer interface {
	Sign(req *http.Request, payloadHash string, now time.Time) error
}

// SigV4Signer implements AWS Signature Version 4 for the S3 service.
type SigV4Signer struct {
	region          string
	accessKeyID     string
	secretAccessKey string
	sessionToken    string
	service         string
}

// NewSigV4Signer builds a SigV4 signer for S3. It does not perform I/O.
func NewSigV4Signer(region, accessKeyID, secretAccessKey, sessionToken string) (*SigV4Signer, error) {
	region = strings.TrimSpace(region)
	accessKeyID = strings.TrimSpace(accessKeyID)
	if region == "" {
		return nil, configError(s3Provider, "region is required for sigv4 signing", nil)
	}
	if accessKeyID == "" {
		return nil, configError(s3Provider, "access key id is required for sigv4 signing", nil)
	}
	if strings.TrimSpace(secretAccessKey) == "" {
		return nil, configError(s3Provider, "secret access key is required for sigv4 signing", nil)
	}
	if tokenHasControlChars(sessionToken) {
		return nil, configError(s3Provider, "session token is invalid", nil)
	}
	return &SigV4Signer{
		region:          region,
		accessKeyID:     accessKeyID,
		secretAccessKey: secretAccessKey,
		sessionToken:    sessionToken,
		service:         "s3",
	}, nil
}

func (s *SigV4Signer) Sign(req *http.Request, payloadHash string, now time.Time) error {
	if s == nil {
		return configError(s3Provider, "signer is nil", nil)
	}
	if req == nil || req.URL == nil {
		return providerError(s3Provider, "Sign", KindProtocol, "request is nil", nil)
	}
	if strings.TrimSpace(payloadHash) == "" {
		payloadHash = s3EmptyHash
	}
	if now.IsZero() {
		now = time.Now()
	}
	now = now.UTC()
	amzDate := now.Format("20060102T150405Z")
	shortDate := now.Format("20060102")
	host := req.Host
	if host == "" {
		host = req.URL.Host
	}
	if host == "" {
		return providerError(s3Provider, "Sign", KindProtocol, "request host is missing", nil)
	}
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)
	if s.sessionToken != "" {
		req.Header.Set("X-Amz-Security-Token", s.sessionToken)
	}

	canonicalHeaders, signedHeaders := canonicalS3Headers(req, host)
	canonicalURI := req.URL.EscapedPath()
	if canonicalURI == "" {
		canonicalURI = "/"
	}
	canonicalQuery := canonicalS3Query(req.URL.RawQuery)
	canonicalRequest := strings.Join([]string{
		req.Method,
		canonicalURI,
		canonicalQuery,
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")
	scope := shortDate + "/" + s.region + "/" + s.service + "/aws4_request"
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		scope,
		sha256Hex(canonicalRequest),
	}, "\n")
	signingKey := hmacSHA256([]byte("AWS4"+s.secretAccessKey), shortDate)
	signingKey = hmacSHA256(signingKey, s.region)
	signingKey = hmacSHA256(signingKey, s.service)
	signingKey = hmacSHA256(signingKey, "aws4_request")
	signature := hex.EncodeToString(hmacSHA256(signingKey, stringToSign))
	req.Header.Set("Authorization", fmt.Sprintf(
		"AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		s.accessKeyID, scope, signedHeaders, signature,
	))
	return nil
}

func canonicalS3Headers(req *http.Request, host string) (string, string) {
	values := make(map[string][]string)
	add := func(key, value string) {
		key = strings.ToLower(strings.TrimSpace(key))
		if key == "" {
			return
		}
		value = normalizeHeaderValue(value)
		values[key] = append(values[key], value)
	}
	add("host", host)
	if contentType := req.Header.Get("Content-Type"); contentType != "" {
		add("content-type", contentType)
	}
	for key, vals := range req.Header {
		lower := strings.ToLower(key)
		if !strings.HasPrefix(lower, "x-amz-") {
			continue
		}
		for _, val := range vals {
			add(lower, val)
		}
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		joined := strings.Join(values[key], ",")
		lines = append(lines, key+":"+joined)
	}
	return strings.Join(lines, "\n"), strings.Join(keys, ";")
}

func normalizeHeaderValue(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	return strings.Join(strings.Fields(value), " ")
}

func canonicalS3Query(rawQuery string) string {
	if rawQuery == "" {
		return ""
	}
	values := url.Values{}
	parsed, err := url.ParseQuery(rawQuery)
	if err != nil {
		// Falling back to the raw string keeps signing deterministic for
		// malformed queries; the server will reject them anyway.
		return awsURIEncode(rawQuery, true)
	}
	for key, list := range parsed {
		for _, val := range list {
			values.Add(key, val)
		}
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		vals := append([]string(nil), values[key]...)
		sort.Strings(vals)
		for _, val := range vals {
			parts = append(parts, awsURIEncode(key, true)+"="+awsURIEncode(val, true))
		}
	}
	return strings.Join(parts, "&")
}

func awsURIEncode(value string, encodeSlash bool) string {
	const upperHex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(value); i++ {
		c := value[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '~' || (c == '/' && !encodeSlash) {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(upperHex[c>>4])
		b.WriteByte(upperHex[c&0x0f])
	}
	return b.String()
}

func awsEscapePath(path string) string {
	return awsURIEncode(path, false)
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(data))
	return mac.Sum(nil)
}

type S3AssetStore struct {
	endpoint      *url.URL
	bucket        string
	region        string
	virtualHosted bool
	maxBytes      int64
	timeout       time.Duration
	client        *http.Client
	signer        Signer
	logger        *slog.Logger
	now           func() time.Time
}

func normalizeS3Config(cfg S3AssetStoreConfig) (S3AssetStoreConfig, error) {
	endpoint := strings.TrimSpace(cfg.Endpoint)
	if endpoint == "" {
		return S3AssetStoreConfig{}, configError(s3Provider, "endpoint is required", nil)
	}
	if strings.ContainsAny(endpoint, "\r\n\t ") {
		return S3AssetStoreConfig{}, configError(s3Provider, "endpoint is invalid", nil)
	}
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return S3AssetStoreConfig{}, configError(s3Provider, "endpoint is invalid", err)
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil || parsed.Fragment != "" || parsed.RawQuery != "" {
		return S3AssetStoreConfig{}, configError(s3Provider, "endpoint must be an absolute http(s) URL without credentials, query, or fragment", nil)
	}
	bucket := strings.TrimSpace(cfg.Bucket)
	if err := validateBucketName(bucket); err != nil {
		return S3AssetStoreConfig{}, err
	}
	region := strings.TrimSpace(cfg.Region)
	if region == "" {
		region = "us-east-1"
	}
	if cfg.Signer == nil {
		if strings.TrimSpace(cfg.AccessKeyID) == "" {
			return S3AssetStoreConfig{}, configError(s3Provider, "access key id is required", nil)
		}
		if strings.TrimSpace(cfg.SecretAccessKey) == "" {
			return S3AssetStoreConfig{}, configError(s3Provider, "secret access key is required", nil)
		}
		if tokenHasControlChars(cfg.SessionToken) {
			return S3AssetStoreConfig{}, configError(s3Provider, "session token is invalid", nil)
		}
	}
	timeout, err := normalizeTimeout(cfg.Timeout, DefaultS3Timeout, s3Provider)
	if err != nil {
		return S3AssetStoreConfig{}, err
	}
	maxBytes, err := normalizeMaxBytes(cfg.MaxBytes)
	if err != nil {
		return S3AssetStoreConfig{}, err
	}
	cfg.Endpoint = endpoint
	cfg.Bucket = bucket
	cfg.Region = region
	cfg.Timeout = timeout
	cfg.MaxBytes = maxBytes
	return cfg, nil
}

func validateBucketName(bucket string) error {
	if bucket == "" || len(bucket) > 255 || bucket == "." || bucket == ".." {
		return configError(s3Provider, "bucket is invalid", nil)
	}
	if strings.HasPrefix(bucket, ".") || strings.HasSuffix(bucket, ".") || strings.Contains(bucket, "..") {
		return configError(s3Provider, "bucket is invalid", nil)
	}
	for _, r := range bucket {
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '.' || r == '_' {
			continue
		}
		return configError(s3Provider, "bucket is invalid", nil)
	}
	return nil
}

// NewS3AssetStore validates configuration and builds the adapter without any
// network I/O.
func NewS3AssetStore(cfg S3AssetStoreConfig) (*S3AssetStore, error) {
	normalized, err := normalizeS3Config(cfg)
	if err != nil {
		return nil, err
	}
	parsed, err := url.Parse(normalized.Endpoint)
	if err != nil {
		return nil, configError(s3Provider, "endpoint is invalid", err)
	}
	signer := normalized.Signer
	if signer == nil {
		signer, err = NewSigV4Signer(normalized.Region, normalized.AccessKeyID, normalized.SecretAccessKey, normalized.SessionToken)
		if err != nil {
			return nil, err
		}
	}
	nowFn := normalized.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	return &S3AssetStore{
		endpoint:      parsed,
		bucket:        normalized.Bucket,
		region:        normalized.Region,
		virtualHosted: normalized.VirtualHosted,
		maxBytes:      normalized.MaxBytes,
		timeout:       normalized.Timeout,
		client:        newStrictHTTPClient(normalized.HTTPClient, normalized.Timeout),
		signer:        signer,
		logger:        normalized.Logger,
		now:           nowFn,
	}, nil
}

func (s *S3AssetStore) nowUTC() time.Time {
	if s.now == nil {
		return time.Now().UTC()
	}
	return s.now().UTC()
}

func (s *S3AssetStore) objectURL(segments []string) *url.URL {
	u := *s.endpoint
	host := s.endpoint.Host
	pathSegments := make([]string, 0, len(segments)+2)
	if base := strings.Trim(s.endpoint.Path, "/"); base != "" {
		pathSegments = append(pathSegments, strings.Split(base, "/")...)
	}
	if s.virtualHosted {
		host = s.bucket + "." + host
	} else {
		pathSegments = append(pathSegments, s.bucket)
	}
	pathSegments = append(pathSegments, segments...)
	decodedPath := "/" + strings.Join(pathSegments, "/")
	rawPath := awsEscapePath(decodedPath)
	u.Path = decodedPath
	u.RawPath = rawPath
	u.Host = host
	u.User = nil
	u.RawQuery = ""
	u.Fragment = ""
	return &u
}

func (s *S3AssetStore) Put(ctx context.Context, key string, body io.Reader, mediaType string, size int64, digest string) error {
	const op = "Put"
	segments, err := validateObjectKey(op, key)
	if err != nil {
		return err
	}
	mediaType, err = validateAssetMediaType(op, mediaType)
	if err != nil {
		return err
	}
	data, err := readBoundedBody(ctx, op, body, size, s.maxBytes)
	if err != nil {
		return err
	}
	if err := checkContext(ctx, s3Provider, op); err != nil {
		return err
	}
	payloadHash := sha256HexBytes(data)
	objectURL := s.objectURL(segments)
	requestCtx, cancel := withRequestTimeout(ctx, s.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(requestCtx, http.MethodPut, objectURL.String(), bytes.NewReader(data))
	if err != nil {
		return providerError(s3Provider, op, KindProtocol, "build put request failed", err)
	}
	req.URL = objectURL
	req.ContentLength = int64(len(data))
	req.Header.Set("Content-Type", mediaType)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)
	if err := s.signer.Sign(req, payloadHash, s.nowUTC()); err != nil {
		return providerError(s3Provider, op, KindProtocol, "sign put request failed", err)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return transportError(ctx, requestCtx, s3Provider, op, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return httpStatusError(resp, ctx, requestCtx, s3Provider, op, s.logger)
	}
	drainAndClose(resp.Body)
	return nil
}

func (s *S3AssetStore) Get(ctx context.Context, owner, key string) (io.ReadCloser, string, int64, error) {
	const op = "Get"
	segments, err := validateOwnerKey(op, owner, key)
	if err != nil {
		return nil, "", 0, err
	}
	if err := checkContext(ctx, s3Provider, op); err != nil {
		return nil, "", 0, err
	}
	objectURL := s.objectURL(segments)
	requestCtx, cancel := withRequestTimeout(ctx, s.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(requestCtx, http.MethodGet, objectURL.String(), nil)
	if err != nil {
		return nil, "", 0, providerError(s3Provider, op, KindProtocol, "build get request failed", err)
	}
	req.URL = objectURL
	req.Header.Set("X-Amz-Content-Sha256", s3EmptyHash)
	if err := s.signer.Sign(req, s3EmptyHash, s.nowUTC()); err != nil {
		return nil, "", 0, providerError(s3Provider, op, KindProtocol, "sign get request failed", err)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, "", 0, transportError(ctx, requestCtx, s3Provider, op, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", 0, httpStatusError(resp, ctx, requestCtx, s3Provider, op, s.logger)
	}
	if resp.ContentLength > s.maxBytes {
		_ = resp.Body.Close()
		return nil, "", 0, validationError(s3Provider, op, "stored asset exceeds maximum asset size", nil)
	}
	data, readErr := io.ReadAll(io.LimitReader(resp.Body, s.maxBytes+1))
	_ = resp.Body.Close()
	if readErr != nil {
		return nil, "", 0, transportError(ctx, requestCtx, s3Provider, op, readErr)
	}
	if int64(len(data)) > s.maxBytes {
		return nil, "", 0, validationError(s3Provider, op, "stored asset exceeds maximum asset size", nil)
	}
	mediaType := strings.TrimSpace(resp.Header.Get("Content-Type"))
	if mediaType == "" {
		mediaType = "application/octet-stream"
	}
	return io.NopCloser(bytes.NewReader(data)), mediaType, int64(len(data)), nil
}

func sha256HexBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Compile-time assertion that context is referenced in this file for clarity
// when build tags change.
var _ = errors.Is
