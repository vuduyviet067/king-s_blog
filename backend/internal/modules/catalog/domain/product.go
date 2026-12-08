// Package domain holds catalog entities: products, variants and stock (Phase 4 skeleton).
package domain

import (
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/apperr"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/money"
)

// ProductStatus controls visibility on the public shop.
type ProductStatus string

const (
	ProductDraft    ProductStatus = "draft"
	ProductActive   ProductStatus = "active"
	ProductArchived ProductStatus = "archived"
)

// ErrInsufficientStock is returned when a reservation exceeds available stock.
var ErrInsufficientStock = apperr.New(apperr.ErrConflict, "catalog_insufficient_stock", "Not enough stock.")

// Product groups sellable variants. Translations (name, description per locale)
// live in the persistence layer.
type Product struct {
	ID       uuid.UUID
	Status   ProductStatus
	Variants []Variant
}

// Variant is a sellable SKU with its own price and stock.
type Variant struct {
	ID    uuid.UUID
	SKU   string
	Price money.VND
	Stock int
}

// NewVariant validates and builds a variant.
func NewVariant(id uuid.UUID, sku string, price money.VND, stock int) (Variant, error) {
	details := map[string]string{}
	if strings.TrimSpace(sku) == "" {
		details["sku"] = "required"
	}
	if price < 0 {
		details["price"] = "must not be negative"
	}
	if stock < 0 {
		details["stock"] = "must not be negative"
	}
	if len(details) > 0 {
		return Variant{}, apperr.Validation("invalid variant", details)
	}
	return Variant{ID: id, SKU: strings.TrimSpace(sku), Price: price, Stock: stock}, nil
}

// Deduct removes qty units from stock (on order confirmation).
func (v *Variant) Deduct(qty int) error {
	if qty <= 0 {
		return apperr.Validation("invalid quantity", map[string]string{"quantity": "must be positive"})
	}
	if qty > v.Stock {
		return fmt.Errorf("sku %s: want %d, have %d: %w", v.SKU, qty, v.Stock, ErrInsufficientStock)
	}
	v.Stock -= qty
	return nil
}

// Restore puts qty units back into stock (on cancellation or return).
func (v *Variant) Restore(qty int) error {
	if qty <= 0 {
		return apperr.Validation("invalid quantity", map[string]string{"quantity": "must be positive"})
	}
	v.Stock += qty
	return nil
}
