// Package identity: Admin authentication: login (argon2id), sessions, TOTP 2FA (Phase 2).
//
// Layout: domain/ (entities, rules; no infrastructure imports) -> app/ (use cases +
// port interfaces) -> adapters/{postgres,http}/ (port implementations).
// Other modules may import ONLY this package, never identity/domain, identity/app or identity/adapters.
package identity

// Module is the public facade of the identity module.
type Module struct{}

// New wires the module. Dependencies are added as the module is implemented.
func New() *Module { return &Module{} }
