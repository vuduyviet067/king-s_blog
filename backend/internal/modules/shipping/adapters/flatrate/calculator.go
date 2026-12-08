// Package flatrate implements a flat shipping fee per zone.
package flatrate

import (
	"context"
	"errors"
	"strings"

	"github.com/vuduyviet067/king-s_blog/backend/internal/modules/shipping/app"
	"github.com/vuduyviet067/king-s_blog/backend/internal/modules/shipping/domain"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/money"
)

// Calculator looks up the zone of a province; unknown provinces use the fallback fee.
type Calculator struct {
	feeByProvince map[string]money.VND
	fallback      money.VND
}

var _ app.ShippingCalculator = (*Calculator)(nil)

// New builds a calculator from zones. A province may belong to only one zone.
func New(zones []domain.Zone, fallback money.VND) (*Calculator, error) {
	byProvince := make(map[string]money.VND)
	for _, z := range zones {
		for _, p := range z.Provinces {
			key := strings.ToUpper(strings.TrimSpace(p))
			if _, dup := byProvince[key]; dup {
				return nil, errors.New("flatrate: province " + key + " belongs to more than one zone")
			}
			byProvince[key] = z.Fee
		}
	}
	return &Calculator{feeByProvince: byProvince, fallback: fallback}, nil
}

// Quote implements app.ShippingCalculator.
func (c *Calculator) Quote(_ context.Context, addr domain.Address) (money.VND, error) {
	if fee, ok := c.feeByProvince[strings.ToUpper(strings.TrimSpace(addr.ProvinceCode))]; ok {
		return fee, nil
	}
	return c.fallback, nil
}
