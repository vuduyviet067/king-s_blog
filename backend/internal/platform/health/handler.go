// Package health implements the liveness and readiness probes from api/openapi.yaml.
package health

import (
	"context"
	"time"

	"github.com/vuduyviet067/king-s_blog/backend/internal/oapi"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/logger"
)

// Checker reports whether a dependency is usable.
type Checker interface {
	Check(ctx context.Context) error
}

// CheckerFunc adapts a function to Checker.
type CheckerFunc func(ctx context.Context) error

// Check calls f.
func (f CheckerFunc) Check(ctx context.Context) error { return f(ctx) }

// Handler serves /healthz and /readyz.
type Handler struct {
	db      Checker
	timeout time.Duration
}

// NewHandler returns a Handler that probes db for readiness.
func NewHandler(db Checker) *Handler {
	return &Handler{db: db, timeout: 2 * time.Second}
}

// GetHealthz implements oapi.StrictServerInterface.
func (h *Handler) GetHealthz(context.Context, oapi.GetHealthzRequestObject) (oapi.GetHealthzResponseObject, error) {
	return oapi.GetHealthz200JSONResponse{Status: oapi.Ok}, nil
}

// GetReadyz implements oapi.StrictServerInterface.
func (h *Handler) GetReadyz(ctx context.Context, _ oapi.GetReadyzRequestObject) (oapi.GetReadyzResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, h.timeout)
	defer cancel()

	if err := h.db.Check(ctx); err != nil {
		logger.FromContext(ctx).Warn("readiness check failed", "dependency", "database", "error", err)
		return oapi.GetReadyz503JSONResponse{Code: "dependency_unavailable", Message: "database unavailable"}, nil
	}
	return oapi.GetReadyz200JSONResponse{Status: oapi.Ok}, nil
}
