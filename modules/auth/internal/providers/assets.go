package providers

// Shared asset-key safety helpers used by both filesystem and S3-compatible
// stores. Keys are slash-separated object keys (as produced by ceremony:
// "<owner>/branding/<kind>/<digest><ext>"). Every segment is validated before
// any path or URL construction.

import (
	"context"
	"io"
	"strings"
)

const maxObjectKeyLength = 1024

func validateObjectSegment(segment string) error {
	if segment == "" || segment == "." || segment == ".." {
		return validationError("assets", "key", "object key contains an invalid path segment", nil)
	}
	if len(segment) > 255 {
		return validationError("assets", "key", "object key segment is too long", nil)
	}
	for _, r := range segment {
		if r == '\\' || r == 0 || r < 0x20 || r == 0x7f {
			return validationError("assets", "key", "object key contains an invalid character", nil)
		}
	}
	return nil
}

func validateObjectKey(operation, key string) ([]string, error) {
	if key == "" || len(key) > maxObjectKeyLength {
		return nil, validationError("assets", operation, "object key is empty or too long", nil)
	}
	if strings.HasPrefix(key, "/") || strings.HasSuffix(key, "/") || strings.Contains(key, "//") {
		return nil, validationError("assets", operation, "object key has an invalid path shape", nil)
	}
	segments := strings.Split(key, "/")
	for _, segment := range segments {
		if err := validateObjectSegment(segment); err != nil {
			return nil, validationError("assets", operation, "object key has an invalid path segment", err)
		}
	}
	return segments, nil
}

func validateOwnerKey(operation, owner, key string) ([]string, error) {
	if owner == "" {
		return nil, validationError("assets", operation, "asset owner is required", nil)
	}
	if strings.Contains(owner, "/") {
		return nil, validationError("assets", operation, "asset owner is invalid", nil)
	}
	if err := validateObjectSegment(owner); err != nil {
		return nil, validationError("assets", operation, "asset owner is invalid", err)
	}
	segments, err := validateObjectKey(operation, key)
	if err != nil {
		return nil, err
	}
	if segments[0] != owner {
		return nil, validationError("assets", operation, "object key does not belong to owner", nil)
	}
	return segments, nil
}

func validateAssetMediaType(operation, mediaType string) (string, error) {
	mediaType = strings.TrimSpace(mediaType)
	if mediaType == "" || len(mediaType) > 255 {
		return "", validationError("assets", operation, "content type is required", nil)
	}
	for _, r := range mediaType {
		if r < 0x20 || r == 0x7f || r == ';' || r == ',' {
			return "", validationError("assets", operation, "content type is invalid", nil)
		}
	}
	return mediaType, nil
}

func validateDeclaredSize(operation string, size, maxBytes int64) error {
	if size < 0 {
		return validationError("assets", operation, "declared content size is invalid", nil)
	}
	if size > maxBytes {
		return validationError("assets", operation, "content exceeds maximum asset size", nil)
	}
	return nil
}

func readBoundedBody(ctx context.Context, operation string, body io.Reader, declaredSize, maxBytes int64) ([]byte, error) {
	if body == nil {
		return nil, validationError("assets", operation, "content body is required", nil)
	}
	if err := validateDeclaredSize(operation, declaredSize, maxBytes); err != nil {
		return nil, err
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			kind, retryable := classifyWindowError(ctx, ctx, err)
			return nil, &ProviderError{
				Provider:  "assets",
				Operation: operation,
				Kind:      kind,
				Retryable: retryable,
				Message:   "request canceled",
				Err:       err,
			}
		}
	}
	data, err := io.ReadAll(io.LimitReader(body, maxBytes+1))
	if err != nil {
		return nil, providerError("assets", operation, KindNetwork, "read asset content failed", err)
	}
	if int64(len(data)) > maxBytes {
		return nil, validationError("assets", operation, "content exceeds maximum asset size", nil)
	}
	if int64(len(data)) != declaredSize {
		return nil, validationError("assets", operation, "declared content size does not match body", nil)
	}
	return data, nil
}
