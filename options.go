package pgdbtemplategolangmigrate

import "time"

// Option configures the migration runner.
type Option func(*MigrationRunner)

// WithMigrationsTable sets the migrations table name.
func WithMigrationsTable(tableName string) Option {
	return func(r *MigrationRunner) {
		r.config.MigrationsTable = tableName
	}
}

// WithSchemaName sets the schema name.
func WithSchemaName(schemaName string) Option {
	return func(r *MigrationRunner) {
		r.config.SchemaName = schemaName
	}
}

// WithStatementTimeout sets the statement timeout.
func WithStatementTimeout(timeout time.Duration) Option {
	return func(r *MigrationRunner) {
		r.config.StatementTimeout = timeout
	}
}

// WithMultiStatementEnabled enables multi-statement migrations.
func WithMultiStatementEnabled(enabled bool) Option {
	return func(r *MigrationRunner) {
		r.config.MultiStatementEnabled = enabled
	}
}

// WithMultiStatementMaxSize sets the max size for multi-statement migrations.
func WithMultiStatementMaxSize(maxSize int) Option {
	return func(r *MigrationRunner) {
		r.config.MultiStatementMaxSize = maxSize
	}
}
