// Package domain defines payment methods (Phase 4 skeleton).
package domain

// Method identifies how a customer pays.
type Method string

const (
	// MethodCOD is cash on delivery.
	MethodCOD Method = "cod"
	// MethodBankTransferVietQR is a bank transfer via VietQR, confirmed manually by the admin.
	MethodBankTransferVietQR Method = "bank_transfer_vietqr"
)

// Valid reports whether m is a supported method.
func (m Method) Valid() bool {
	switch m {
	case MethodCOD, MethodBankTransferVietQR:
		return true
	default:
		return false
	}
}
