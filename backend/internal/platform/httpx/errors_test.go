package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/vuduyviet067/king-s_blog/backend/internal/oapi"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/apperr"
)

func TestMapError(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"wrapped not found", fmt.Errorf("load post: %w", apperr.ErrNotFound), 404, "not_found"},
		{"conflict", apperr.ErrConflict, 409, "conflict"},
		{"validation with details", apperr.Validation("bad input", map[string]string{"title": "required"}), 422, "validation_failed"},
		{"custom code", apperr.New(apperr.ErrConflict, "post_slug_taken", "Slug already used."), 409, "post_slug_taken"},
		{"unauthorized", apperr.ErrUnauthorized, 401, "unauthorized"},
		{"forbidden", apperr.ErrForbidden, 403, "forbidden"},
		{"echo route not found", echo.ErrNotFound, 404, "not_found"},
		{"echo method not allowed", echo.ErrMethodNotAllowed, 405, "method_not_allowed"},
		{"unknown error hides details", errors.New("pq: secret table broke"), 500, "internal_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := mapError(tt.err)
			assert.Equal(t, tt.wantStatus, m.status)
			assert.Equal(t, tt.wantCode, m.code)
		})
	}
}

func TestErrorHandler_WritesUniformBodyAndHidesInternalErrors(t *testing.T) {
	var logs bytes.Buffer
	e := New(Options{Logger: slog.New(slog.NewTextHandler(&logs, nil))})
	e.GET("/boom", func(*echo.Context) error { return errors.New("db password is hunter2") })
	e.GET("/missing", func(*echo.Context) error { return apperr.NotFoundf("post %q not found", "abc") })

	t.Run("500", func(t *testing.T) {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/boom", nil))

		require.Equal(t, http.StatusInternalServerError, rec.Code)
		var body oapi.Error
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "internal_error", body.Code)
		assert.NotContains(t, rec.Body.String(), "hunter2")
		require.NotNil(t, body.RequestId)
		assert.Equal(t, rec.Header().Get(echo.HeaderXRequestID), *body.RequestId)
		assert.Contains(t, logs.String(), "hunter2", "full error must be logged server-side")
	})

	t.Run("404 from domain", func(t *testing.T) {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/missing", nil))

		require.Equal(t, http.StatusNotFound, rec.Code)
		var body oapi.Error
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "not_found", body.Code)
		assert.Equal(t, `post "abc" not found`, body.Message)
	})

	t.Run("unknown route", func(t *testing.T) {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nope", nil))
		assert.Equal(t, http.StatusNotFound, rec.Code)
		assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	})
}
