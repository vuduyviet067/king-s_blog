package server_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/vuduyviet067/king-s_blog/backend/db/migrations"
	"github.com/vuduyviet067/king-s_blog/backend/internal/oapi"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/db"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/db/platformdb"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/health"
	"github.com/vuduyviet067/king-s_blog/backend/internal/server"
)

// postgresImage must match deploy/docker-compose*.yml.
const postgresImage = "postgres:19-alpine"

// TestServer_EndToEnd boots a real PostgreSQL, applies the embedded migrations and
// calls the probes through the full HTTP stack (middleware, generated router, handlers).
func TestServer_EndToEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: needs Docker")
	}
	ctx := context.Background()

	pg, err := tcpostgres.Run(ctx, postgresImage,
		tcpostgres.WithDatabase("app"),
		tcpostgres.WithUsername("app"),
		tcpostgres.WithPassword("app"),
		tcpostgres.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, pg)
	require.NoError(t, err)

	dsn, err := pg.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	pool, err := db.NewPool(ctx, db.PoolConfig{URL: dsn, MaxConns: 4, ConnectTimeout: 5 * time.Second})
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	// Migrations: up applies everything, status reports applied, down/up round-trips.
	m, err := db.NewMigrator(pool, migrations.FS)
	require.NoError(t, err)
	t.Cleanup(func() { _ = m.Close() })

	applied, err := m.Up(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, applied)

	statuses, err := m.Status(ctx)
	require.NoError(t, err)
	for _, s := range statuses {
		assert.True(t, s.Applied, "migration %s should be applied", s.Path)
	}
	_, err = m.Down(ctx)
	require.NoError(t, err)
	_, err = m.Up(ctx)
	require.NoError(t, err)

	var hasUnaccent bool
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'unaccent')`).Scan(&hasUnaccent))
	assert.True(t, hasUnaccent)

	queries := platformdb.New(pool)
	e := server.New(server.Deps{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		DBCheck: health.CheckerFunc(func(ctx context.Context) error {
			_, err := queries.DatabaseTime(ctx)
			return err
		}),
	})
	srv := httptest.NewServer(e)
	t.Cleanup(srv.Close)

	for _, path := range []string{"/healthz", "/readyz"} {
		t.Run(path, func(t *testing.T) {
			resp, err := http.Get(srv.URL + path)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusOK, resp.StatusCode)
			assert.NotEmpty(t, resp.Header.Get("X-Request-Id"))
			var body oapi.HealthStatus
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
			assert.Equal(t, oapi.Ok, body.Status)
		})
	}

	t.Run("readyz reports 503 when database is down", func(t *testing.T) {
		require.NoError(t, pg.Stop(ctx, nil))

		resp, err := http.Get(srv.URL + "/readyz")
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
		var body oapi.Error
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
		assert.Equal(t, "dependency_unavailable", body.Code)
	})
}
