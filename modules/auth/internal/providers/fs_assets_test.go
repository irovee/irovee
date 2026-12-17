package providers

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestFSAssetStorePutGetRoundTrip(t *testing.T) {
	store, err := NewFSAssetStore(FSAssetStoreConfig{Root: t.TempDir(), MaxBytes: 1024})
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	ctx := context.Background()
	key := "tenant-1/branding/logo_light/deadbeef.png"
	payload := []byte("fake-png-bytes")
	if err := store.Put(ctx, key, bytes.NewReader(payload), "image/png", int64(len(payload)), "deadbeef"); err != nil {
		t.Fatalf("put: %v", err)
	}
	reader, mediaType, size, err := store.Get(ctx, "tenant-1", key)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer reader.Close()
	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("payload mismatch: got %q", got)
	}
	if mediaType != "image/png" {
		t.Fatalf("media type = %q", mediaType)
	}
	if size != int64(len(payload)) {
		t.Fatalf("size = %d", size)
	}
	// Overwrite is allowed and replaces metadata.
	replacement := []byte("new")
	if err := store.Put(ctx, key, bytes.NewReader(replacement), "image/webp", int64(len(replacement)), ""); err != nil {
		t.Fatalf("overwrite: %v", err)
	}
	reader, mediaType, size, err = store.Get(ctx, "tenant-1", key)
	if err != nil {
		t.Fatalf("get overwritten: %v", err)
	}
	defer reader.Close()
	got, _ = io.ReadAll(reader)
	if string(got) != "new" || mediaType != "image/webp" || size != 3 {
		t.Fatalf("got=%q media=%q size=%d", got, mediaType, size)
	}
}

func TestFSAssetStoreRejectsUnsafeKeysAndWrongOwner(t *testing.T) {
	store, err := NewFSAssetStore(FSAssetStoreConfig{Root: t.TempDir(), MaxBytes: 1024})
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	badKeys := []string{
		"", "/leading", "trailing/", "owner//empty", "../escape", "owner/../escape",
		"owner/./x", "owner\\x", "owner/x/", "owner/\x00x", strings.Repeat("a", maxObjectKeyLength+1),
	}
	for _, key := range badKeys {
		err := store.Put(context.Background(), key, strings.NewReader("x"), "image/png", 1, "")
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("put key %q err=%v, want validation", key, err)
		}
	}
	if err := store.Put(context.Background(), "owner-1/branding/logo_light/a.png", strings.NewReader("x"), "image/png", 1, ""); err != nil {
		t.Fatalf("put valid: %v", err)
	}
	if _, _, _, err := store.Get(context.Background(), "owner-2", "owner-1/branding/logo_light/a.png"); !errors.Is(err, ErrValidation) {
		t.Fatalf("wrong owner get err=%v, want validation", err)
	}
	if _, _, _, err := store.Get(context.Background(), "owner-1", "owner-2/branding/logo_light/a.png"); !errors.Is(err, ErrValidation) {
		t.Fatalf("wrong key owner get err=%v, want validation", err)
	}
	if _, _, _, err := store.Get(context.Background(), "", "owner-1/branding/logo_light/a.png"); !errors.Is(err, ErrValidation) {
		t.Fatalf("empty owner get err=%v, want validation", err)
	}
	if _, _, _, err := store.Get(context.Background(), "owner-1", "owner-1/missing.png"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing get err=%v, want not found", err)
	}
	if _, err := NewFSAssetStore(FSAssetStoreConfig{}); !errors.Is(err, ErrConfig) {
		t.Fatalf("empty root err=%v, want config", err)
	}
}

func TestFSAssetStoreSizeAndContentTypeLimits(t *testing.T) {
	store, err := NewFSAssetStore(FSAssetStoreConfig{Root: t.TempDir(), MaxBytes: 4})
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	ctx := context.Background()
	cases := []struct {
		name      string
		body      string
		size      int64
		mediaType string
	}{
		{name: "declared too large", body: "abcde", size: 5, mediaType: "image/png"},
		{name: "body too large", body: "abcde", size: 4, mediaType: "image/png"},
		{name: "declared mismatch", body: "abc", size: 2, mediaType: "image/png"},
		{name: "negative size", body: "abc", size: -1, mediaType: "image/png"},
		{name: "empty media type", body: "abc", size: 3, mediaType: ""},
		{name: "newline media type", body: "abc", size: 3, mediaType: "image/png\r\nX-Evil: 1"},
	}
	for _, tc := range cases {
		err := store.Put(ctx, "owner/a", strings.NewReader(tc.body), tc.mediaType, tc.size, "")
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("%s: err=%v, want validation", tc.name, err)
		}
	}
	if err := store.Put(ctx, "owner/a", strings.NewReader("abcd"), "image/png", 4, ""); err != nil {
		t.Fatalf("boundary put: %v", err)
	}
	// A smaller limit on a reopened store rejects an already stored object.
	smaller, err := NewFSAssetStore(FSAssetStoreConfig{Root: store.root, MaxBytes: 2})
	if err != nil {
		t.Fatalf("smaller store: %v", err)
	}
	if _, _, _, err := smaller.Get(ctx, "owner", "owner/a"); !errors.Is(err, ErrValidation) {
		t.Fatalf("oversized stored get err=%v, want validation", err)
	}
}

func TestFSAssetStoreContextCanceled(t *testing.T) {
	store, err := NewFSAssetStore(FSAssetStoreConfig{Root: t.TempDir(), MaxBytes: 1024})
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := store.Put(ctx, "owner/a", strings.NewReader("x"), "image/png", 1, ""); !errors.Is(err, ErrCanceled) {
		t.Fatalf("put canceled err=%v, want canceled", err)
	}
	if _, _, _, err := store.Get(ctx, "owner", "owner/a"); !errors.Is(err, ErrCanceled) {
		t.Fatalf("get canceled err=%v, want canceled", err)
	}
}
