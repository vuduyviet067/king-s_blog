// Command api is the single Go binary of the modular monolith.
//
// Usage:
//
//	api [serve]                  start the HTTP server (default)
//	api migrate up|down|status   manage the database schema (embedded migrations)
//	api migrate create <name>    create a new SQL migration in db/migrations (dev only)
//	api healthcheck              GET /healthz on the local server; exit 0 if healthy
//
// Dependency injection is done by hand in this file; there is no DI framework.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pressly/goose/v3"

	"github.com/vuduyviet067/king-s_blog/backend/db/migrations"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/config"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/db"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/db/platformdb"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/health"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/httpx"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/logger"
	"github.com/vuduyviet067/king-s_blog/backend/internal/server"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cmd := "serve"
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}

	switch cmd {
	case "healthcheck":
		return healthcheck()
	case "migrate":
		if len(args) > 0 && args[0] == "create" {
			return migrateCreate(args[1:])
		}
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logger.New(os.Stdout, cfg.LogLevel, cfg.IsProduction())
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	switch cmd {
	case "serve":
		return serve(ctx, cfg, log)
	case "migrate":
		return migrate(ctx, cfg, log, args)
	default:
		return fmt.Errorf("unknown command %q (want serve, migrate, healthcheck)", cmd)
	}
}

func serve(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	pool, err := openPool(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()

	if cfg.AutoMigrate {
		if err := migrateUp(ctx, pool, log); err != nil {
			return err
		}
	}

	queries := platformdb.New(pool)
	e := server.New(server.Deps{
		Logger: log,
		HSTS:   cfg.IsProduction(),
		DBCheck: health.CheckerFunc(func(ctx context.Context) error {
			_, err := queries.DatabaseTime(ctx)
			return err
		}),
		ShopEnabled: cfg.ShopEnabled,
	})

	log.Info("starting api", "env", cfg.AppEnv, "shop_enabled", cfg.ShopEnabled)
	if err := httpx.Run(ctx, cfg.HTTPAddr, e, cfg.ShutdownTimeout, log); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("http server: %w", err)
	}
	log.Info("api stopped")
	return nil
}

func migrate(ctx context.Context, cfg config.Config, log *slog.Logger, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: api migrate up|down|status|create <name>")
	}
	pool, err := openPool(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()

	switch args[0] {
	case "up":
		return migrateUp(ctx, pool, log)
	case "down":
		m, err := db.NewMigrator(pool, migrations.FS)
		if err != nil {
			return err
		}
		defer m.Close()
		v, err := m.Down(ctx)
		if err != nil {
			return err
		}
		log.Info("rolled back migration", "version", v)
		return nil
	case "status":
		m, err := db.NewMigrator(pool, migrations.FS)
		if err != nil {
			return err
		}
		defer m.Close()
		ss, err := m.Status(ctx)
		if err != nil {
			return err
		}
		for _, s := range ss {
			state := "pending"
			if s.Applied {
				state = "applied"
			}
			fmt.Printf("%-8s %05d %s\n", state, s.Version, s.Path)
		}
		return nil
	default:
		return fmt.Errorf("unknown migrate subcommand %q", args[0])
	}
}

func migrateUp(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger) error {
	m, err := db.NewMigrator(pool, migrations.FS)
	if err != nil {
		return err
	}
	defer m.Close()
	applied, err := m.Up(ctx)
	if err != nil {
		return err
	}
	log.Info("migrations applied", "count", len(applied), "versions", applied)
	return nil
}

// migrateCreate writes a new sequentially-numbered SQL migration into db/migrations.
// It needs no database connection; run it from the backend/ directory.
func migrateCreate(args []string) error {
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
		return errors.New("usage: api migrate create <module>_<description>")
	}
	goose.SetSequential(true)
	return goose.Create(nil, "db/migrations", args[0], "sql")
}

func openPool(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	return db.NewPool(ctx, db.PoolConfig{
		URL:            cfg.DatabaseURL,
		MaxConns:       cfg.DBMaxConns,
		ConnectTimeout: cfg.DBConnectTimeout,
	})
}

// healthcheck is used as the container HEALTHCHECK (distroless has no curl).
func healthcheck() error {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8081"
	}
	if strings.HasPrefix(addr, ":") {
		addr = "127.0.0.1" + addr
	}
	client := &http.Client{Timeout: 3 * time.Second}
	// Address comes from our own HTTP_ADDR env var and always targets localhost.
	resp, err := client.Get("http://" + addr + "/healthz") //nolint:gosec // G704: not user input
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unhealthy: status %d", resp.StatusCode)
	}
	return nil
}
