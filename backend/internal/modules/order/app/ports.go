// Package app holds order use cases (checkout, status changes) and their ports (Phase 4 skeleton).
package app

import (
	"context"

	"github.com/google/uuid"

	"github.com/vuduyviet067/king-s_blog/backend/internal/modules/order/domain"
)

// OrderRepository persists orders, their items and status history.
type OrderRepository interface {
	ByID(ctx context.Context, id uuid.UUID) (*domain.Order, error)
	// ByCodeAndPhone supports the public "track my order" lookup.
	ByCodeAndPhone(ctx context.Context, code, phone string) (*domain.Order, error)
	Save(ctx context.Context, o *domain.Order) error
}

// CodeGenerator produces short, human-friendly order codes (e.g. KB-7Q2M9X).
type CodeGenerator interface {
	Next(ctx context.Context) (string, error)
}

// Notifier sends order emails (confirmation, status updates).
type Notifier interface {
	OrderPlaced(ctx context.Context, o *domain.Order) error
}
