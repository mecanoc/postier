// Package config reads the configuration of the process from its environment.
package config

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/caarlos0/env/v11"
)

// Config is documented for users in docs/wiki/Configuration.md: change both together.
type Config struct {
	DatabaseURL     string        `env:"DATABASE_URL,required,notEmpty"`
	ListenAddress   string        `env:"LISTEN_ADDRESS" envDefault:":8080"`
	InternalAddress string        `env:"INTERNAL_ADDRESS" envDefault:":9090"`
	LogLevel        slog.Level    `env:"LOG_LEVEL" envDefault:"info"`
	AutoMigrate     bool          `env:"AUTO_MIGRATE" envDefault:"true"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"25s"`
}

// Load reads the POSTIER_* variables.
func Load() (Config, error) {
	cfg, err := env.ParseAsWithOptions[Config](env.Options{Prefix: "POSTIER_"})
	if err != nil {
		return Config{}, fmt.Errorf("read the configuration: %w", err)
	}
	return cfg, nil
}
