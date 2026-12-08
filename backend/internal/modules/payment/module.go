// Package payment: PaymentProvider port with cod and bank_transfer_vietqr adapters. Skeleton only until Phase 4.
//
// Its HTTP routes are not registered until Phase 4 (see SHOP_ENABLED).
//
// Layout: domain/ (entities, rules; no infrastructure imports) -> app/ (use cases +
// port interfaces) -> adapters/{postgres,http}/ (port implementations).
// Other modules may import ONLY this package, never payment/domain, payment/app or payment/adapters.
package payment

// Module is the public facade of the payment module.
type Module struct{}

// New wires the module. Dependencies are added as the module is implemented.
func New() *Module { return &Module{} }
