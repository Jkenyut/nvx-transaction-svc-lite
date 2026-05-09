package postgres

import (
	"context"
	"fmt"
	"log"
	"quest1/config"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PoolManager mengelola lifecycle koneksi tanpa variabel global
type PoolManager struct {
	pool *pgxpool.Pool
	cfg  config.SQL
	mu   sync.RWMutex
}

func NewPoolManager(ctx context.Context, cfg config.SQL) (*PoolManager, error) {
	if !cfg.Enable {
		return nil, nil
	}

	m := &PoolManager{cfg: cfg}

	if err := m.reconnect(ctx); err != nil {
		return nil, err
	}

	if m.pool.Ping(ctx) == nil {
		log.Println("DB connected: ", cfg.Host)
	} else {
		log.Fatal("DB connection failed: ", cfg.Host)
	}

	go m.startMonitor(ctx)

	return m, nil
}

func (m *PoolManager) reconnect(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.pool != nil {
		m.pool.Close()
	}

	cfg, err := pgxpool.ParseConfig(buildDSN(m.cfg))
	if err != nil {
		log.Fatal("failed to parse db config: ", err)
	}

	cfg.MaxConns = int32(m.cfg.MaxConn)
	cfg.MinConns = int32(m.cfg.MinConn)
	cfg.MaxConnLifetime = time.Duration(m.cfg.MaxConnLifetime) * time.Minute
	cfg.MaxConnIdleTime = time.Duration(m.cfg.MaxConnIdleTime) * time.Minute
	cfg.HealthCheckPeriod = time.Duration(m.cfg.HealthCheckPeriodSeconds) * time.Second
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return err
	}

	m.pool = pool
	return nil
}

func buildDSN(cfg config.SQL) string {
	base := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.Database)
	if cfg.Options != "" {
		return base + "?" + cfg.Options
	}
	return base
}

func (m *PoolManager) GetDB() *pgxpool.Pool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.pool
}

func (m *PoolManager) startMonitor(ctx context.Context) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if m.pool == nil || m.pool.Ping(ctx) != nil {
				log.Println("DB connection lost, reconnecting...")
				if err := m.reconnect(ctx); err != nil {
					log.Printf("Reconnect failed: %v", err)
				}
			}
		}
	}
}
