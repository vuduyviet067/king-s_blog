// Package contact: Contact form: persist messages, email notification, honeypot + Turnstile (Phase 2).
//
// Layout: domain/ (entities, rules; no infrastructure imports) -> app/ (use cases +
// port interfaces) -> adapters/{postgres,http}/ (port implementations).
// Other modules may import ONLY this package, never contact/domain, contact/app or contact/adapters.
package contact

// Module is the public facade of the contact module.
type Module struct{}

// New wires the module. Dependencies are added as the module is implemented.
func New() *Module { return &Module{} }
