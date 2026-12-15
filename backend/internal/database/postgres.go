package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DBPools holds separate connection pools for application metadata and read-only analytics.
type DBPools struct {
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

// HealthCheck verifies both pools are reachable.
func (d *DBPools) HealthCheck(ctx context.Context) error {
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := d.AppPool.Ping(pingCtx); err != nil {
		return fmt.Errorf("app pool unhealthy: %w", err)
	}
	if err := d.ReadOnlyPool.Ping(pingCtx); err != nil {
		return fmt.Errorf("read-only pool unhealthy: %w", err)
	}
	return nil
}

// GetDatabaseName returns the active PostgreSQL database name.
func (d *DBPools) GetDatabaseName(ctx context.Context) (string, error) {
	queryCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var dbName string
	if err := d.AppPool.QueryRow(queryCtx, "SELECT current_database()").Scan(&dbName); err != nil {
		return "", err
	}
	return dbName, nil
}

// Close gracefully shuts down both connection pools.
func (d *DBPools) Close() {
	if d.AppPool != nil {
		d.AppPool.Close()
	}
	if d.ReadOnlyPool != nil {
		d.ReadOnlyPool.Close()
	}
}
