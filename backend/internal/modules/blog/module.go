// Package blog: Bilingual posts, categories, tags, series, scheduling and full-text search (Phase 2).
//
// Layout: domain/ (entities, rules; no infrastructure imports) -> app/ (use cases +
// port interfaces) -> adapters/{postgres,http}/ (port implementations).
// Other modules may import ONLY this package, never blog/domain, blog/app or blog/adapters.
package blog

// Module is the public facade of the blog module.
type Module struct{}

// New wires the module. Dependencies are added as the module is implemented.
func New() *Module { return &Module{} }
