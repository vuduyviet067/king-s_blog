// Package vietqr implements bank transfer via VietQR. The admin confirms
// receipt manually. Phase 4 will add the EMVCo QR payload; for now only the account
// details and transfer note are returned.
package vietqr

import (
	"context"
	"errors"

	"github.com/vuduyviet067/king-s_blog/backend/internal/modules/payment/app"
	"github.com/vuduyviet067/king-s_blog/backend/internal/modules/payment/domain"
)

// Provider is the VietQR bank transfer provider.
type Provider struct {
	account app.BankAccount
}

var _ app.PaymentProvider = (*Provider)(nil)

// New returns a provider that asks customers to transfer to account.
func New(account app.BankAccount) (*Provider, error) {
	if account.AccountNumber == "" || account.BankBIN == "" {
		return nil, errors.New("vietqr: bank BIN and account number are required")
	}
	return &Provider{account: account}, nil
}

// Method implements app.PaymentProvider.
func (*Provider) Method() domain.Method { return domain.MethodBankTransferVietQR }

// Instruct implements app.PaymentProvider.
func (p *Provider) Instruct(_ context.Context, req app.Request) (app.Instruction, error) {
	acc := p.account
	return app.Instruction{
		Method:       domain.MethodBankTransferVietQR,
		TransferNote: req.OrderCode,
		BankAccount:  &acc,
		// QRPayload: built in Phase 4 (EMVCo merchant-presented QR with amount + note).
	}, nil
}
