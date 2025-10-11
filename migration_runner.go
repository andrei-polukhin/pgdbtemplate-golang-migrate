package pgdbtemplategolangmigrate

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"time"

	"github.com/andrei-polukhin/pgdbtemplate"
	pgdbtemplatepgx "github.com/andrei-polukhin/pgdbtemplate-pgx"
	pgdbtemplatepq "github.com/andrei-polukhin/pgdbtemplate-pq"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/stdlib"
)

// Config holds configuration for the migration runner.
type Config struct {
	MigrationsTable       string
	SchemaName            string
	StatementTimeout      time.Duration
	MultiStatementEnabled bool
	MultiStatementMaxSize int
}

// MigrationRunner implements pgdbtemplate.MigrationRunner using golang-migrate.
type MigrationRunner struct {
	migrationsFs fs.FS
	config       Config
}

// NewMigrationRunner creates a new golang-migrate based migration runner.
//
// The migrationsFs parameter accepts any fs.FS implementation containing migration files.
// This provides flexibility to use os.DirFS(), embed.FS, or any custom fs.FS implementation.
//
// Example with filesystem directory:
//
//	migrationsFs := os.DirFS("./migrations")
//	runner := pgdbtemplategolangmigrate.NewMigrationRunner(migrationsFs)
//
// Example with embedded filesystem:
//
//	//go:embed migrations/*.sql
//	var migrationsFS embed.FS
//	runner := pgdbtemplategolangmigrate.NewMigrationRunner(migrationsFS)
func NewMigrationRunner(migrationsFs fs.FS, options ...Option) *MigrationRunner {
	runner := &MigrationRunner{
		migrationsFs: migrationsFs,
	}

	for _, opt := range options {
		opt(runner)
	}
	return runner
}

// RunMigrations implements pgdbtemplate.MigrationRunner.RunMigrations.
//
// It runs all pending golang-migrate migrations on the provided database connection.
// Supports both pgdbtemplate-pq (database/sql) and pgdbtemplate-pgx (pgx/v5).
func (r *MigrationRunner) RunMigrations(ctx context.Context, conn pgdbtemplate.DatabaseConnection) error {
	// Extract *sql.DB from connection.
	db, err := r.extractSQLDB(conn)
	if err != nil {
		return fmt.Errorf("golang-migrate adapter requires database/sql connection: %w", err)
	}

	// Create source driver from fs.FS.
	sourceDriver, err := iofs.New(r.migrationsFs, ".")
	if err != nil {
		return fmt.Errorf("failed to create migration source: %w", err)
	}

	// Create postgres database driver with config.
	pgConfig := &postgres.Config{}
	if r.config.MigrationsTable != "" {
		pgConfig.MigrationsTable = r.config.MigrationsTable
	}
	if r.config.SchemaName != "" {
		pgConfig.SchemaName = r.config.SchemaName
	}
	if r.config.StatementTimeout > 0 {
		pgConfig.StatementTimeout = r.config.StatementTimeout
	}
	if r.config.MultiStatementEnabled {
		pgConfig.MultiStatementEnabled = true
	}
	if r.config.MultiStatementMaxSize > 0 {
		pgConfig.MultiStatementMaxSize = r.config.MultiStatementMaxSize
	}

	databaseDriver, err := postgres.WithInstance(db, pgConfig)
	if err != nil {
		return fmt.Errorf("failed to create database driver: %w", err)
	}

	// Create migrate instance.
	m, err := migrate.NewWithInstance("iofs", sourceDriver, "postgres", databaseDriver)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}
	defer m.Close()

	// Run migrations up to the latest version.
	err = m.Up()
	if err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil
}

// extractSQLDB attempts to extract *sql.DB from the connection.
// Supports both pgdbtemplate-pq and pgdbtemplate-pgx.
func (r *MigrationRunner) extractSQLDB(conn pgdbtemplate.DatabaseConnection) (*sql.DB, error) {
	// Try pgdbtemplate-pq first (embeds *sql.DB).
	if pqConn, ok := conn.(*pgdbtemplatepq.DatabaseConnection); ok {
		return pqConn.DB, nil
	}

	// Try pgdbtemplate-pgx (has Pool field).
	if pgxConn, ok := conn.(*pgdbtemplatepgx.DatabaseConnection); ok {
		// Wrap the pool with stdlib to get *sql.DB.
		db := stdlib.OpenDBFromPool(pgxConn.Pool)
		return db, nil
	}

	return nil, fmt.Errorf("golang-migrate adapter requires pgdbtemplate-pq or pgdbtemplate-pgx connection, got %T", conn)
}
