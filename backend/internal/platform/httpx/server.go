// Package httpx builds the Echo instance with shared middleware and error mapping,
// and runs it with graceful shutdown. It contains no business logic.
package httpx

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/logger"
)

// Options configures New.
type Options struct {
	Logger *slog.Logger
	// BodyLimitBytes caps request bodies. Upload routes can override per route.
	BodyLimitBytes int64
	// HSTS enables Strict-Transport-Security (production behind HTTPS only).
	HSTS bool
}

// New returns an Echo instance with request-id, structured logging, panic recovery,
// security headers, body limit and the uniform error handler.
func New(opts Options) *echo.Echo {
	if opts.BodyLimitBytes <= 0 {
		opts.BodyLimitBytes = 1 << 20 // 1 MiB
	}
	base := opts.Logger

	e := echo.New()
	e.Logger = base
	e.HTTPErrorHandler = ErrorHandler(base)

	e.Use(middleware.RequestIDWithConfig(middleware.RequestIDConfig{
		RequestIDHandler: func(c *echo.Context, id string) {
			// Attach a request-scoped logger so every log line carries request_id.
			reqLog := base.With("request_id", id)
			c.SetLogger(reqLog)
			c.SetRequest(c.Request().WithContext(logger.WithContext(c.Request().Context(), reqLog)))
		},
	}))
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogMethod:    true,
		LogURI:       true,
		LogStatus:    true,
		LogLatency:   true,
		LogRemoteIP:  true,
		LogRequestID: true,
		HandleError:  true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			level := slog.LevelInfo
			switch {
			case v.Status >= http.StatusInternalServerError:
				level = slog.LevelError
			case v.Status >= http.StatusBadRequest:
				level = slog.LevelWarn
			}
			c.Logger().LogAttrs(c.Request().Context(), level, "http request",
				slog.String("method", v.Method),
				slog.String("uri", v.URI),
				slog.Int("status", v.Status),
				slog.Duration("latency", v.Latency),
				slog.String("remote_ip", v.RemoteIP),
			)
			return nil
		},
	}))
	e.Use(middleware.Recover())

	secure := middleware.SecureConfig{
		ContentTypeNosniff:    "nosniff",
		XFrameOptions:         "DENY",
		ReferrerPolicy:        "strict-origin-when-cross-origin",
		ContentSecurityPolicy: "default-src 'none'; frame-ancestors 'none'",
	}
	if opts.HSTS {
		secure.HSTSMaxAge = 63072000 // 2 years
	}
	e.Use(middleware.SecureWithConfig(secure))
	e.Use(middleware.BodyLimit(opts.BodyLimitBytes))

	return e
}

// Run serves h on addr until ctx is cancelled, then shuts down gracefully.
func Run(ctx context.Context, addr string, h http.Handler, shutdownTimeout time.Duration, log *slog.Logger) error {
	sc := echo.StartConfig{
		Address:         addr,
		HideBanner:      true,
		HidePort:        true,
		GracefulTimeout: shutdownTimeout,
		BeforeServeFunc: func(s *http.Server) error {
			s.ReadHeaderTimeout = 10 * time.Second
			s.ReadTimeout = 30 * time.Second
			s.WriteTimeout = 60 * time.Second
			s.IdleTimeout = 120 * time.Second
			log.Info("http server listening", "addr", addr)
			return nil
		},
		OnShutdownError: func(err error) {
			log.Error("graceful shutdown failed", "error", err)
		},
	}
	return sc.Start(ctx, h)
}
