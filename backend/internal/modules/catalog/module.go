// Package catalog: Products, variants, prices and stock. Skeleton only until Phase 4.
//
// Its HTTP routes are not registered until Phase 4 (see SHOP_ENABLED).
//
// Layout: domain/ (entities, rules; no infrastructure imports) -> app/ (use cases +
// port interfaces) -> adapters/{postgres,http}/ (port implementations).
// Other modules may import ONLY this package, never catalog/domain, catalog/app or catalog/adapters.
package catalog

// Module is the public facade of the catalog module.
type Module struct{}

// New wires the module. Dependencies are added as the module is implemented.
func New() *Module { return &Module{} }
