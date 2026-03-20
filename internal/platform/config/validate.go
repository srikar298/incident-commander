package config

import (
	"fmt"
	"strings"
)

// validate checks configuration for common mistakes.
// Called at startup — fail fast on misconfig.
func validate(cfg *Config) error {
	var errs []string

	// Critical: JWT secret must be set in production
	if cfg.App.IsProduction() {
		if cfg.JWT.Secret == "dev-secret-change-in-production" {
			errs = append(errs, "JWT_SECRET must be changed in production")
		}
		if len(cfg.JWT.Secret) < 32 {
			errs = append(errs, "JWT_SECRET must be at least 32 characters in production")
		}
		if cfg.DB.SSLMode == "disable" {
			errs = append(errs, "DB_SSL_MODE should not be 'disable' in production")
		}
	}

	// Port range check
	if cfg.App.Port < 1 || cfg.App.Port > 65535 {
		errs = append(errs, fmt.Sprintf("APP_PORT %d is out of valid range", cfg.App.Port))
	}

	// Database connection limits
	if cfg.DB.MaxIdleConns > cfg.DB.MaxOpenConns {
		errs = append(errs, "DB_MAX_IDLE_CONNS cannot exceed DB_MAX_OPEN_CONNS")
	}

	if len(errs) > 0 {
		return fmt.Errorf("configuration errors:\n  - %s", strings.Join(errs, "\n  - "))
	}

	return nil
}
