// Package server is the HTTP composition root: it combines every module's handler into
// the single oapi.StrictServerInterface and registers routes. Used by cmd/api and by
// end-to-end tests, so both exercise exactly the same wiring.
package server

import (
	"log/slog"

	"github.com/labstack/echo/v5"

	"github.com/vuduyviet067/king-s_blog/backend/internal/oapi"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/health"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/httpx"
)

// Deps are the already-constructed collaborators the HTTP layer needs.
type Deps struct {
	Logger      *slog.Logger
	HSTS        bool
	DBCheck     health.Checker
	ShopEnabled bool
}

// API implements oapi.StrictServerInterface by embedding each module's handler.
// Add a module's handler here when its operations are added to api/openapi.yaml.
type API struct {
	*health.Handler
}

var _ oapi.StrictServerInterface = (*API)(nil)

// New builds the Echo instance with all routes registered.
func New(d Deps) *echo.Echo {
	e := httpx.New(httpx.Options{Logger: d.Logger, HSTS: d.HSTS})

	api := &API{
		Handler: health.NewHandler(d.DBCheck),
	}
	oapi.RegisterHandlers(e, oapi.NewStrictHandler(api, nil))

	// Shop modules (catalog, order, payment, shipping) are skeleton-only until Phase 4:
	// their routes are intentionally not registered, even when ShopEnabled is true.
	_ = d.ShopEnabled

	return e
}
