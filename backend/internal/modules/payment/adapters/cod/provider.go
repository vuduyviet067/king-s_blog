// Package cod implements cash-on-delivery: nothing to pay up front.
package cod

import (
	"context"

	"github.com/vuduyviet067/king-s_blog/backend/internal/modules/payment/app"
	"github.com/vuduyviet067/king-s_blog/backend/internal/modules/payment/domain"
)

// Provider is the COD payment provider.
type Provider struct{}

var _ app.PaymentProvider = Provider{}

// Method implements app.PaymentProvider.
func (Provider) Method() domain.Method { return domain.MethodCOD }

// Instruct implements app.PaymentProvider.
func (Provider) Instruct(context.Context, app.Request) (app.Instruction, error) {
	return app.Instruction{Method: domain.MethodCOD}, nil
}
