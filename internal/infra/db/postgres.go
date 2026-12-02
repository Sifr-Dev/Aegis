package db

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/Sifr-Dev/Aegis/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPostgresPool creates a new high-performance connection pool for PostgreSQL
func NewPostgresPool(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	slog.Info("connecting to PostgreSQL...")

	poolCfg, err := pgxpool.ParseConfig(cfg.DB.URL)
	if err != nil {
		return nil, fmt.Errorf("unable to parse database url: %w", err)
	}

	applyPoolConfig(poolCfg, cfg)

	// Set connection timeouts
	poolCfg.ConnConfig.ConnectTimeout = 5 * time.Second

	dbPool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	// Verify connection
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := dbPool.Ping(pingCtx); err != nil {
		dbPool.Close()
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	slog.Info("successfully connected to PostgreSQL connection pool",
		slog.Int("max_conns", int(cfg.DB.MaxConns)),
		slog.Int("min_conns", int(cfg.DB.MinConns)),
	)

	return dbPool, nil
}

// applyPoolConfig copies explicit pool settings onto a parsed pgxpool config.
// A zero value means "keep the pgxpool default", so callers that build a
// partial config (the administrator command does) still get a usable pool.
func applyPoolConfig(poolCfg *pgxpool.Config, cfg *config.Config) {
	if cfg.DB.MaxConns > 0 {
		poolCfg.MaxConns = cfg.DB.MaxConns
	}
	if cfg.DB.MinConns > 0 {
		poolCfg.MinConns = cfg.DB.MinConns
	}
	if cfg.DB.MaxConnIdleTime > 0 {
		poolCfg.MaxConnIdleTime = cfg.DB.MaxConnIdleTime
	}
	if cfg.DB.MaxConnLifeTime > 0 {
		poolCfg.MaxConnLifetime = cfg.DB.MaxConnLifeTime
	}
}
