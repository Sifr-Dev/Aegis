package db

import (
	"testing"
	"time"

	"github.com/Sifr-Dev/Aegis/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApplyPoolConfigKeepsDefaultsForPartialConfig(t *testing.T) {
	poolCfg, err := pgxpool.ParseConfig("postgres://user:password@127.0.0.1:5432/aegis")
	require.NoError(t, err)

	defaults := *poolCfg
	applyPoolConfig(poolCfg, &config.Config{DB: config.DBConfig{MaxConns: 1}})

	assert.Equal(t, int32(1), poolCfg.MaxConns)
	assert.Equal(t, defaults.MinConns, poolCfg.MinConns)
	assert.Equal(t, defaults.MaxConnIdleTime, poolCfg.MaxConnIdleTime)
	assert.Equal(t, defaults.MaxConnLifetime, poolCfg.MaxConnLifetime)
	assert.Greater(t, poolCfg.MaxConnLifetime, time.Duration(0))
}

func TestApplyPoolConfigUsesExplicitValues(t *testing.T) {
	poolCfg, err := pgxpool.ParseConfig("postgres://user:password@127.0.0.1:5432/aegis")
	require.NoError(t, err)

	applyPoolConfig(poolCfg, &config.Config{DB: config.DBConfig{
		MaxConns:        7,
		MinConns:        2,
		MaxConnIdleTime: 5 * time.Minute,
		MaxConnLifeTime: 2 * time.Hour,
	}})

	assert.Equal(t, int32(7), poolCfg.MaxConns)
	assert.Equal(t, int32(2), poolCfg.MinConns)
	assert.Equal(t, 5*time.Minute, poolCfg.MaxConnIdleTime)
	assert.Equal(t, 2*time.Hour, poolCfg.MaxConnLifetime)
}
