// Package app defines the ShippingCalculator port (Phase 4 skeleton).
package app

import (
	"context"

	"github.com/vuduyviet067/king-s_blog/backend/internal/modules/shipping/domain"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/money"
)

// ShippingCalculator quotes the shipping fee for an address. The first adapter is a
// flat fee per zone; carrier APIs can be added later without touching callers.
type ShippingCalculator interface {
	Quote(ctx context.Context, addr domain.Address) (money.VND, error)
}
