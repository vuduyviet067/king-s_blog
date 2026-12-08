// Package order: Cart checkout (guest), orders and the order state machine. Skeleton only until Phase 4.
//
// Its HTTP routes are not registered until Phase 4 (see SHOP_ENABLED).
//
// Layout: domain/ (entities, rules; no infrastructure imports) -> app/ (use cases +
// port interfaces) -> adapters/{postgres,http}/ (port implementations).
// Other modules may import ONLY this package, never order/domain, order/app or order/adapters.
package order

// Module is the public facade of the order module.
type Module struct{}

// New wires the module. Dependencies are added as the module is implemented.
func New() *Module { return &Module{} }
