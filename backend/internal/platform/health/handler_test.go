package health

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/vuduyviet067/king-s_blog/backend/internal/oapi"
)

func TestGetHealthz(t *testing.T) {
	h := NewHandler(CheckerFunc(func(context.Context) error { return errors.New("not consulted") }))

	resp, err := h.GetHealthz(context.Background(), oapi.GetHealthzRequestObject{})
	require.NoError(t, err)
	assert.Equal(t, oapi.GetHealthz200JSONResponse{Status: oapi.Ok}, resp)
}

func TestGetReadyz(t *testing.T) {
	tests := []struct {
		name  string
		check error
		want  oapi.GetReadyzResponseObject
	}{
		{"database ok", nil, oapi.GetReadyz200JSONResponse{Status: oapi.Ok}},
		{"database down", errors.New("conn refused"), oapi.GetReadyz503JSONResponse{
			Code: "dependency_unavailable", Message: "database unavailable",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(CheckerFunc(func(context.Context) error { return tt.check }))

			resp, err := h.GetReadyz(context.Background(), oapi.GetReadyzRequestObject{})
			require.NoError(t, err)
			assert.Equal(t, tt.want, resp)
		})
	}
}
