// Package app holds catalog use cases and the ports they depend on (Phase 4 skeleton).
package app

import (
	"context"

	"github.com/google/uuid"

	"github.com/vuduyviet067/king-s_blog/backend/internal/modules/catalog/domain"
)

// ProductRepository persists products and their variants.
type ProductRepository interface {
	ByID(ctx context.Context, id uuid.UUID) (*domain.Product, error)
	Save(ctx context.Context, p *domain.Product) error
}

// StockAdjuster applies stock changes atomically (e.g. SELECT ... FOR UPDATE).
// Implemented by adapters/postgres; driven by order events.
type StockAdjuster interface {
	Deduct(ctx context.Context, variantID uuid.UUID, qty int) error
	Restore(ctx context.Context, variantID uuid.UUID, qty int) error
}
