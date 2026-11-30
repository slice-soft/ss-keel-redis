package redis

import (
	"time"

	"github.com/slice-soft/ss-keel-core/contracts"
)

// PoolConfig controls the go-redis connection pool behaviour.
type PoolConfig struct {
	MaxActiveConns  int           `keel:"redis.pool.max-active-conns"`
	MinIdleConns    int           `keel:"redis.pool.min-idle-conns"`
	MaxIdleConns    int           `keel:"redis.pool.max-idle-conns"`
	ConnMaxIdleTime time.Duration `keel:"redis.pool.conn-max-idle-time"` // e.g. 5m
	ConnMaxLifetime time.Duration `keel:"redis.pool.conn-max-lifetime"`  // e.g. 30m
}

// Config is passed to New to configure the Redis client.
type Config struct {
	// URL is the Redis connection string.
	// Format: redis://[:password@]host[:port][/db-number]
	// Default: redis://localhost:6379
	URL      string `keel:"redis.url,required"`
	SkipPing bool
	// DisableTracing turns off the OpenTelemetry span emitted per command.
	// Spans go to the global tracer provider (set by ss-keel-otel); with no
	// provider installed they are no-ops.
	DisableTracing bool `keel:"redis.disable-tracing"`
	Pool           PoolConfig
	Logger         contracts.Logger
}

func (cfg *Config) withDefaults() {
	if cfg.URL == "" {
		cfg.URL = "redis://localhost:6379"
	}

	cfg.Pool.withDefaults()
}

func (p *PoolConfig) withDefaults() {
	if p.MaxActiveConns <= 0 {
		p.MaxActiveConns = 10
	}

	if p.MinIdleConns <= 0 {
		p.MinIdleConns = 2
	}

	if p.MaxIdleConns <= 0 {
		p.MaxIdleConns = 5
	}

	if p.ConnMaxIdleTime <= 0 {
		p.ConnMaxIdleTime = 5 * time.Minute
	}

	if p.ConnMaxLifetime <= 0 {
		p.ConnMaxLifetime = 30 * time.Minute
	}
}
