// Package app defines the PaymentProvider port. New gateways are added as adapters
// implementing it; no other module changes (Phase 4 skeleton).
package app

import (
	"context"

	"github.com/vuduyviet067/king-s_blog/backend/internal/modules/payment/domain"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/money"
)

// Request asks a provider how the customer should pay for an order.
type Request struct {
	OrderCode string
	Amount    money.VND
}

// BankAccount is shown to the customer for manual transfers.
type BankAccount struct {
	BankName      string
	BankBIN       string
	AccountNumber string
	AccountName   string
}

// Instruction tells the customer what to do next.
type Instruction struct {
	Method domain.Method
	// TransferNote must be included in the bank transfer so the admin can match it.
	TransferNote string
	BankAccount  *BankAccount
	// QRPayload is the EMVCo/VietQR string to render as a QR code (empty for COD).
	QRPayload string
}

// PaymentProvider is implemented by each payment method adapter.
type PaymentProvider interface {
	Method() domain.Method
	Instruct(ctx context.Context, req Request) (Instruction, error)
}
