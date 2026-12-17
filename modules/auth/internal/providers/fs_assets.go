package providers

// Filesystem-backed BrandingAssetStore for local/dev environments. Object
// bytes live under <root>/objects/<key>; metadata lives separately under
// <root>/meta/<sha256(key)>.json so metadata can never collide with an object
// key. All paths are validated segment-by-segment and checked for containment
// under the configured root.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

var _ ceremony.BrandingAssetStore = (*FSAssetStore)(nil)

type fsAssetMeta struct {
	MediaType string `json:"media_type"`
	Size      int64  `json:"size"`
	SHA256    string `json:"sha256,omitempty"`
}

type FSAssetStore struct {
	root     string
	objects  string
	meta     string
	maxBytes int64
}

func normalizeFSConfig(cfg FSAssetStoreConfig) (FSAssetStoreConfig, error) {
	root := strings.TrimSpace(cfg.Root)
	if root == "" {
		return FSAssetStoreConfig{}, configError("fs_assets", "root directory is required", nil)
	}
	if strings.ContainsRune(root, 0) {
		return FSAssetStoreConfig{}, configError("fs_assets", "root directory is invalid", nil)
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return FSAssetStoreConfig{}, configError("fs_assets", "resolve root directory failed", err)
	}
	maxBytes, err := normalizeMaxBytes(cfg.MaxBytes)
	if err != nil {
		return FSAssetStoreConfig{}, err
	}
	cfg.Root = abs
	cfg.MaxBytes = maxBytes
	return cfg, nil
}

// NewFSAssetStore validates configuration only; it performs no filesystem
// writes and no network I/O.
func NewFSAssetStore(cfg FSAssetStoreConfig) (*FSAssetStore, error) {
	normalized, err := normalizeFSConfig(cfg)
	if err != nil {
		return nil, err
	}
	root := normalized.Root
	return &FSAssetStore{
		root:     root,
		objects:  filepath.Join(root, "objects"),
		meta:     filepath.Join(root, "meta"),
		maxBytes: normalized.MaxBytes,
	}, nil
}

func (s *FSAssetStore) Put(ctx context.Context, key string, body io.Reader, mediaType string, size int64, digest string) error {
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
	objectPath, err := safeJoin(s.objects, segments)
	if err != nil {
		return validationError("assets", op, "object path escapes store root", err)
	}
	metaPath := filepath.Join(s.meta, sha256Hex(key)+".json")
	metaBytes, err := json.Marshal(fsAssetMeta{
		MediaType: mediaType,
		Size:      int64(len(data)),
		SHA256:    strings.TrimSpace(digest),
	})
	if err != nil {
		return providerError("assets", op, KindProtocol, "encode asset metadata failed", err)
	}
	if err := checkContext(ctx, "assets", op); err != nil {
		return err
	}
	if err := writeFileAtomic(objectPath, data); err != nil {
		return providerError("assets", op, KindNetwork, "write asset object failed", err)
	}
	if err := writeFileAtomic(metaPath, metaBytes); err != nil {
		return providerError("assets", op, KindNetwork, "write asset metadata failed", err)
	}
	return nil
}

func (s *FSAssetStore) Get(ctx context.Context, owner, key string) (io.ReadCloser, string, int64, error) {
	const op = "Get"
	segments, err := validateOwnerKey(op, owner, key)
	if err != nil {
		return nil, "", 0, err
	}
	if err := checkContext(ctx, "assets", op); err != nil {
		return nil, "", 0, err
	}
	objectPath, err := safeJoin(s.objects, segments)
	if err != nil {
		return nil, "", 0, validationError("assets", op, "object path escapes store root", err)
	}
	info, err := os.Lstat(objectPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, "", 0, providerError("assets", op, KindNotFound, "asset object not found", err)
		}
		return nil, "", 0, providerError("assets", op, KindNetwork, "stat asset object failed", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, "", 0, providerError("assets", op, KindProtocol, "asset object is not a regular file", nil)
	}
	if info.Size() > s.maxBytes {
		return nil, "", 0, validationError("assets", op, "stored asset exceeds maximum asset size", nil)
	}
	metaPath := filepath.Join(s.meta, sha256Hex(key)+".json")
	rawMeta, err := os.ReadFile(metaPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, "", 0, providerError("assets", op, KindProtocol, "asset metadata is missing", err)
		}
		return nil, "", 0, providerError("assets", op, KindNetwork, "read asset metadata failed", err)
	}
	var meta fsAssetMeta
	if err := json.Unmarshal(rawMeta, &meta); err != nil {
		return nil, "", 0, providerError("assets", op, KindProtocol, "asset metadata is invalid", err)
	}
	if strings.TrimSpace(meta.MediaType) == "" || meta.Size != info.Size() || meta.Size < 0 || meta.Size > s.maxBytes {
		return nil, "", 0, providerError("assets", op, KindProtocol, "asset metadata does not match stored object", nil)
	}
	file, err := os.Open(objectPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, "", 0, providerError("assets", op, KindNotFound, "asset object not found", err)
		}
		return nil, "", 0, providerError("assets", op, KindNetwork, "open asset object failed", err)
	}
	return file, meta.MediaType, meta.Size, nil
}

func checkContext(ctx context.Context, provider, operation string) error {
	if ctx == nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		kind, retryable := classifyWindowError(ctx, ctx, err)
		return &ProviderError{
			Provider:  provider,
			Operation: operation,
			Kind:      kind,
			Retryable: retryable,
			Message:   "request canceled",
			Err:       err,
		}
	}
	return nil
}

func sha256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func safeJoin(base string, segments []string) (string, error) {
	joined := filepath.Join(append([]string{base}, segments...)...)
	rel, err := filepath.Rel(base, joined)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return "", errors.New("path escapes base directory")
	}
	return joined, nil
}

func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Chmod(0o640); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}
