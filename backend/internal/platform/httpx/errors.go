package httpx

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"

	"github.com/vuduyviet067/king-s_blog/backend/internal/oapi"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/apperr"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/logger"
)

// mapped is the result of translating an error into an HTTP response.
type mapped struct {
	status  int
	code    string
	message string
	details map[string]string
}

// mapError is the ONLY place where domain errors become HTTP status codes.
func mapError(err error) mapped {
	var ae *apperr.Error
	if errors.As(err, &ae) {
		m := kindToHTTP(ae.Kind)
		if ae.Code != "" {
			m.code = ae.Code
		}
		if ae.Message != "" {
			m.message = ae.Message
		}
		m.details = ae.Details
		return m
	}

	for _, kind := range []error{
		apperr.ErrNotFound, apperr.ErrConflict, apperr.ErrValidation,
		apperr.ErrUnauthorized, apperr.ErrForbidden,
	} {
		if errors.Is(err, kind) {
			return kindToHTTP(kind)
		}
	}

	// Errors produced by Echo itself (unknown route, method not allowed, body too large...).
	if status := echo.StatusCode(err); status != 0 && status < http.StatusInternalServerError {
		return mapped{status: status, code: statusCode(status), message: http.StatusText(status)}
	}

	return mapped{
		status:  http.StatusInternalServerError,
		code:    "internal_error",
		message: "An unexpected error occurred.",
	}
}

func kindToHTTP(kind error) mapped {
	switch {
	case errors.Is(kind, apperr.ErrNotFound):
		return mapped{status: http.StatusNotFound, code: "not_found", message: "Resource not found."}
	case errors.Is(kind, apperr.ErrConflict):
		return mapped{status: http.StatusConflict, code: "conflict", message: "Resource conflict."}
	case errors.Is(kind, apperr.ErrValidation):
		return mapped{status: http.StatusUnprocessableEntity, code: "validation_failed", message: "Validation failed."}
	case errors.Is(kind, apperr.ErrUnauthorized):
		return mapped{status: http.StatusUnauthorized, code: "unauthorized", message: "Authentication required."}
	case errors.Is(kind, apperr.ErrForbidden):
		return mapped{status: http.StatusForbidden, code: "forbidden", message: "Access denied."}
	default:
		return mapped{status: http.StatusInternalServerError, code: "internal_error", message: "An unexpected error occurred."}
	}
}

// statusCode turns 404 into "not_found", 405 into "method_not_allowed", etc.
func statusCode(status int) string {
	return strings.ReplaceAll(strings.ToLower(http.StatusText(status)), " ", "_")
}

// ErrorHandler writes every error as the uniform oapi.Error body. 5xx errors are logged
// with full detail; the client only receives a generic message.
func ErrorHandler(base *slog.Logger) echo.HTTPErrorHandler {
	return func(c *echo.Context, err error) {
		if r, _ := echo.UnwrapResponse(c.Response()); r != nil && r.Committed {
			return
		}

		m := mapError(err)
		reqID := c.Response().Header().Get(echo.HeaderXRequestID)

		if m.status >= http.StatusInternalServerError {
			log := logger.FromContext(c.Request().Context())
			if log == slog.Default() {
				log = base
			}
			log.Error("request failed", "error", err, "method", c.Request().Method, "path", c.Request().URL.Path)
		}

		body := oapi.Error{Code: m.code, Message: m.message}
		if reqID != "" {
			body.RequestId = &reqID
		}
		if len(m.details) > 0 {
			body.Details = &m.details
		}

		var writeErr error
		if c.Request().Method == http.MethodHead {
			writeErr = c.NoContent(m.status)
		} else {
			writeErr = c.JSON(m.status, body)
		}
		if writeErr != nil {
			base.Warn("write error response", "error", writeErr)
		}
	}
}
