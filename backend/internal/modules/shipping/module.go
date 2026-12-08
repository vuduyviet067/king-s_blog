// Package shipping: ShippingCalculator port with a flat-fee-per-zone adapter. Skeleton only until Phase 4.
//
// Its HTTP routes are not registered until Phase 4 (see SHOP_ENABLED).
//
// Layout: domain/ (entities, rules; no infrastructure imports) -> app/ (use cases +
// port interfaces) -> adapters/{postgres,http}/ (port implementations).
// Other modules may import ONLY this package, never shipping/domain, shipping/app or shipping/adapters.
package shipping

// Module is the public facade of the shipping module.
type Module struct{}

// New wires the module. Dependencies are added as the module is implemented.
func New() *Module { return &Module{} }
