// Package portfolio: Profile, CV (experience, education, skills), projects and social links (Phase 1).
//
// Layout: domain/ (entities, rules; no infrastructure imports) -> app/ (use cases +
// port interfaces) -> adapters/{postgres,http}/ (port implementations).
// Other modules may import ONLY this package, never portfolio/domain, portfolio/app or portfolio/adapters.
package portfolio

// Module is the public facade of the portfolio module.
type Module struct{}

// New wires the module. Dependencies are added as the module is implemented.
func New() *Module { return &Module{} }
