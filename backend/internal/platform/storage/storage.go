// Package storage abstracts binary object storage (uploaded images, CV PDFs).
// Phase 2 adds the local-volume adapter (default) and later a Cloudflare R2/S3 adapter.
package storage

import (
	"context"
	"io"
)

// Object describes a stored file.
type Object struct {
	Key         string // random, e.g. "media/2026/12/9f2c...webp"
	ContentType string
	Size        int64
}

// Storage stores and serves objects by key.
type Storage interface {
	Put(ctx context.Context, key string, r io.Reader, contentType string) (Object, error)
	Open(ctx context.Context, key string) (io.ReadCloser, Object, error)
	Delete(ctx context.Context, key string) error
	// URL returns the public URL for key.
	URL(key string) string
}
