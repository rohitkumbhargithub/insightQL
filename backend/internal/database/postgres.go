package database

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DBPools holds separate connection pools for application metadata and target analytics queries.
type DBPools struct {
	mu           sync.RWMutex
	AppPool      *pgxpool.Pool
	ReadOnlyPool *pgxpool.Pool
}

// NewDBPools initializes and pings both PostgreSQL connection pools.
func NewDBPools(ctx context.Context, appURL, readOnlyURL string) (*DBPools, error) {
	appPool, err := connectPool(ctx, appURL, 10)
	if err != nil {
		return nil, fmt.Errorf("app pool connection failed: %w", err)
	}

	roPool, err := connectPool(ctx, readOnlyURL, 15)
	if err != nil {
		appPool.Close()
		return nil, fmt.Errorf("read-only pool connection failed: %w", err)
	}

	return &DBPools{
		AppPool:      appPool,
		ReadOnlyPool: roPool,
	}, nil
}

func connectPool(ctx context.Context, connString string, maxConns int32) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = maxConns
	cfg.MinConns = 1
	cfg.MaxConnLifetime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}

// GetTargetPool returns the active analytics/target pool safely.
func (d *DBPools) GetTargetPool() *pgxpool.Pool {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.ReadOnlyPool
}

// SwapTargetPool connects to newURL, verifies it with Ping, and swaps ReadOnlyPool safely.
func (d *DBPools) SwapTargetPool(ctx context.Context, newURL string) (*pgxpool.Pool, error) {
	newPool, err := connectPool(ctx, newURL, 15)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to target database: %w", err)
	}

	d.mu.Lock()
	oldPool := d.ReadOnlyPool
	d.ReadOnlyPool = newPool
	d.mu.Unlock()

	if oldPool != nil {
		oldPool.Close()
	}
	return newPool, nil
}

// HealthCheck verifies both pools are reachable.
func (d *DBPools) HealthCheck(ctx context.Context) error {
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := d.AppPool.Ping(pingCtx); err != nil {
		return fmt.Errorf("app pool unhealthy: %w", err)
	}
	if err := d.GetTargetPool().Ping(pingCtx); err != nil {
		return fmt.Errorf("target pool unhealthy: %w", err)
	}
	return nil
}

// GetDatabaseName returns the active target PostgreSQL database name.
func (d *DBPools) GetDatabaseName(ctx context.Context) (string, error) {
	queryCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var dbName string
	if err := d.GetTargetPool().QueryRow(queryCtx, "SELECT current_database()").Scan(&dbName); err != nil {
		return "", err
	}
	return dbName, nil
}

// Close gracefully shuts down both connection pools.
func (d *DBPools) Close() {
	if d.AppPool != nil {
		d.AppPool.Close()
	}
	if ro := d.GetTargetPool(); ro != nil {
		ro.Close()
	}
}
