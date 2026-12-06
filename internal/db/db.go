// Package db opens a Bun DB. Schema lives in supabase/migrations and is
// applied by the Supabase CLI and GitHub integration, not at process start.
package db

import (
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
)

const (
	defaultMaxOpenConns    = 3
	defaultMaxIdleConns    = 1
	defaultConnMaxIdleTime = 30 * time.Second
	defaultConnMaxLifetime = 5 * time.Minute
)

// Config holds the Postgres connection string.
type Config struct {
	DSN string
}

// WithDefaults fills an empty DSN for local Supabase development.
func (c Config) WithDefaults() Config {
	if strings.TrimSpace(c.DSN) == "" {
		c.DSN = "postgresql://postgres:postgres@127.0.0.1:54322/postgres"
	}
	return c
}

// Label is a short value for the listen banner "db" field.
func (c Config) Label() string {
	c = c.WithDefaults()
	if strings.TrimSpace(c.DSN) != "" {
		return redactDSN(c.DSN)
	}
	return "postgres"
}

func redactDSN(dsn string) string {
	// Avoid printing passwords in the listen banner.
	if i := strings.Index(dsn, "@"); i > 0 {
		if scheme := strings.Index(dsn, "://"); scheme >= 0 && scheme < i {
			user := dsn[scheme+3 : i]
			if colon := strings.Index(user, ":"); colon >= 0 {
				return dsn[:scheme+3] + user[:colon] + ":***" + dsn[i:]
			}
		}
	}
	return dsn
}

// Open configures a lazy pgx pool and builds Bun. It does not apply SQL migrations.
func Open(cfg Config) (*bun.DB, error) {
	cfg = cfg.WithDefaults()
	return openPostgres(cfg.DSN)
}

func openPostgres(dsn string) (*bun.DB, error) {
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return nil, fmt.Errorf("postgres dsn is required")
	}
	connConfig, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse postgres dsn: %w", err)
	}
	// Avoid server-side prepared statements so pooled connections work on both
	// Supabase session mode (5432) and transaction mode (6543).
	connConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	sqlDB := stdlib.OpenDB(*connConfig)
	sqlDB.SetMaxOpenConns(defaultMaxOpenConns)
	sqlDB.SetMaxIdleConns(defaultMaxIdleConns)
	sqlDB.SetConnMaxIdleTime(defaultConnMaxIdleTime)
	sqlDB.SetConnMaxLifetime(defaultConnMaxLifetime)

	return bun.NewDB(sqlDB, pgdialect.New()), nil
}
