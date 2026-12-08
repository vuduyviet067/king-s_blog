// Package media: Image upload, resizing (WebP/AVIF) and storage behind platform/storage (Phase 2).
//
// Layout: domain/ (entities, rules; no infrastructure imports) -> app/ (use cases +
// port interfaces) -> adapters/{postgres,http}/ (port implementations).
// Other modules may import ONLY this package, never media/domain, media/app or media/adapters.
package media

// Module is the public facade of the media module.
type Module struct{}

// New wires the module. Dependencies are added as the module is implemented.
func New() *Module { return &Module{} }
