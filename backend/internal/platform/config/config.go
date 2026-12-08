// Package config loads application configuration from environment variables (12-factor).
package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

// Env is the deployment environment.
type Env string

const (
	EnvDevelopment Env = "development"
	EnvTest        Env = "test"
	EnvProduction  Env = "production"
)

// Config holds every setting the API process needs. All values come from ENV.
type Config struct {
	AppEnv   Env    `env:"APP_ENV" envDefault:"development"`
	LogLevel string `env:"LOG_LEVEL" envDefault:"info"`

	HTTPAddr        string        `env:"HTTP_ADDR" envDefault:":8081"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"15s"`

	DatabaseURL      string        `env:"DATABASE_URL,required,notEmpty"`
	DBMaxConns       int32         `env:"DB_MAX_CONNS" envDefault:"10"`
	DBConnectTimeout time.Duration `env:"DB_CONNECT_TIMEOUT" envDefault:"5s"`
	// AutoMigrate applies pending migrations on startup. Intended for local dev only;
	// production runs `api migrate up` as an explicit deploy step.
	AutoMigrate bool `env:"AUTO_MIGRATE" envDefault:"false"`

	SiteURL string `env:"SITE_URL" envDefault:"http://localhost:8080"`

	// ShopEnabled gates registration of the shop modules' routes (Phase 4).
	ShopEnabled bool `env:"SHOP_ENABLED" envDefault:"false"`
}

// Load parses the environment into a Config and validates it.
func Load() (Config, error) {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return Config{}, fmt.Errorf("parse env: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// IsProduction reports whether the process runs in production.
func (c Config) IsProduction() bool { return c.AppEnv == EnvProduction }

func (c Config) validate() error {
	switch c.AppEnv {
	case EnvDevelopment, EnvTest, EnvProduction:
	default:
		return fmt.Errorf("invalid APP_ENV %q: want development, test or production", c.AppEnv)
	}
	if c.DBMaxConns < 1 {
		return fmt.Errorf("invalid DB_MAX_CONNS %d: must be >= 1", c.DBMaxConns)
	}
	return nil
}
