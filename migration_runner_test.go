package pgdbtemplategolangmigrate_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/andrei-polukhin/pgdbtemplate"
	pgdbtemplategolangmigrate "github.com/andrei-polukhin/pgdbtemplate-golang-migrate"
	pgdbtemplatepgx "github.com/andrei-polukhin/pgdbtemplate-pgx"
	pgdbtemplatepq "github.com/andrei-polukhin/pgdbtemplate-pq"
	qt "github.com/frankban/quicktest"
)

func TestGolangMigrateMigrationRunnerWithPq(t *testing.T) {
	t.Parallel()
	c := qt.New(t)
	ctx := context.Background()

	c.Run("Basic migration execution with pq", func(c *qt.C) {
		c.Parallel()

		// Create temporary migration directory.
		tempDir := c.TempDir()
		migrationsDir := filepath.Join(tempDir, "migrations")
		err := os.MkdirAll(migrationsDir, 0755)
		c.Assert(err, qt.IsNil)

		// Create a simple migration file.
		migrationSQL := `CREATE TABLE migrate_pq_test_users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT
);`
		migrationFile := filepath.Join(migrationsDir, "000001_create_users.up.sql")
		err = os.WriteFile(migrationFile, []byte(migrationSQL), 0644)
		c.Assert(err, qt.IsNil)

		// Create down migration.
		downSQL := `DROP TABLE migrate_pq_test_users;`
		downFile := filepath.Join(migrationsDir, "000001_create_users.down.sql")
		err = os.WriteFile(downFile, []byte(downSQL), 0644)
		c.Assert(err, qt.IsNil)

		// Create pq connection provider.
		provider := pgdbtemplatepq.NewConnectionProvider(testConnectionStringFunc)

		// Create golang-migrate migration runner using fs.FS.
		migrationsFs := os.DirFS(migrationsDir)
		runner := pgdbtemplategolangmigrate.NewMigrationRunner(migrationsFs)

		// Create template manager.
		config := pgdbtemplate.Config{
			ConnectionProvider: provider,
			MigrationRunner:    runner,
		}

		tm, err := pgdbtemplate.NewTemplateManager(config)
		c.Assert(err, qt.IsNil)

		// Initialize template database.
		err = tm.Initialize(ctx)
		c.Assert(err, qt.IsNil)
		defer tm.Cleanup(ctx)

		// Create test database.
		testDB, dbName, err := tm.CreateTestDatabase(ctx)
		c.Assert(err, qt.IsNil)
		defer testDB.Close()
		defer tm.DropTestDatabase(ctx, dbName)

		// Verify the migration ran by checking if table exists.
		pqConn, ok := testDB.(*pgdbtemplatepq.DatabaseConnection)
		c.Assert(ok, qt.IsTrue, qt.Commentf("expected *pgdbtemplatepq.DatabaseConnection"))

		var tableName string
		err = pqConn.DB.QueryRowContext(ctx, `
			SELECT table_name 
			FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = 'migrate_pq_test_users'
		`).Scan(&tableName)
		c.Assert(err, qt.IsNil)
		c.Assert(tableName, qt.Equals, "migrate_pq_test_users")

		// Verify schema_migrations table was created.
		var schemaMigrationsTable string
		err = pqConn.DB.QueryRowContext(ctx, `
			SELECT table_name 
			FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = 'schema_migrations'
		`).Scan(&schemaMigrationsTable)
		c.Assert(err, qt.IsNil)
		c.Assert(schemaMigrationsTable, qt.Equals, "schema_migrations")
	})

	c.Run("Multiple migrations with pq", func(c *qt.C) {
		c.Parallel()

		// Create temporary migration directory.
		tempDir := c.TempDir()
		migrationsDir := filepath.Join(tempDir, "migrations")
		err := os.MkdirAll(migrationsDir, 0755)
		c.Assert(err, qt.IsNil)

		// Create first migration.
		migration1Up := `CREATE TABLE migrate_pq_products (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    price DECIMAL(10, 2)
);`
		err = os.WriteFile(filepath.Join(migrationsDir, "000001_create_products.up.sql"), []byte(migration1Up), 0644)
		c.Assert(err, qt.IsNil)

		migration1Down := `DROP TABLE migrate_pq_products;`
		err = os.WriteFile(filepath.Join(migrationsDir, "000001_create_products.down.sql"), []byte(migration1Down), 0644)
		c.Assert(err, qt.IsNil)

		// Create second migration.
		migration2Up := `ALTER TABLE migrate_pq_products ADD COLUMN description TEXT;`
		err = os.WriteFile(filepath.Join(migrationsDir, "000002_add_description.up.sql"), []byte(migration2Up), 0644)
		c.Assert(err, qt.IsNil)

		migration2Down := `ALTER TABLE migrate_pq_products DROP COLUMN description;`
		err = os.WriteFile(filepath.Join(migrationsDir, "000002_add_description.down.sql"), []byte(migration2Down), 0644)
		c.Assert(err, qt.IsNil)

		// Create pq connection provider.
		provider := pgdbtemplatepq.NewConnectionProvider(testConnectionStringFunc)

		// Create golang-migrate migration runner using fs.FS.
		migrationsFs := os.DirFS(migrationsDir)
		runner := pgdbtemplategolangmigrate.NewMigrationRunner(migrationsFs)

		// Create template manager.
		config := pgdbtemplate.Config{
			ConnectionProvider: provider,
			MigrationRunner:    runner,
		}

		tm, err := pgdbtemplate.NewTemplateManager(config)
		c.Assert(err, qt.IsNil)

		// Initialize template database.
		err = tm.Initialize(ctx)
		c.Assert(err, qt.IsNil)
		defer tm.Cleanup(ctx)

		// Create test database.
		testDB, dbName, err := tm.CreateTestDatabase(ctx)
		c.Assert(err, qt.IsNil)
		defer testDB.Close()
		defer tm.DropTestDatabase(ctx, dbName)

		// Verify both migrations ran.
		pqConn := testDB.(*pgdbtemplatepq.DatabaseConnection)

		var columnName string
		err = pqConn.DB.QueryRowContext(ctx, `
			SELECT column_name 
			FROM information_schema.columns 
			WHERE table_schema = 'public' 
			AND table_name = 'migrate_pq_products' 
			AND column_name = 'description'
		`).Scan(&columnName)
		c.Assert(err, qt.IsNil)
		c.Assert(columnName, qt.Equals, "description")
	})

	c.Run("Pq with custom options", func(c *qt.C) {
		c.Parallel()

		// Create temporary migration directory.
		tempDir := c.TempDir()
		migrationsDir := filepath.Join(tempDir, "migrations")
		err := os.MkdirAll(migrationsDir, 0755)
		c.Assert(err, qt.IsNil)

		// Create migration.
		migrationSQL := `CREATE TABLE migrate_pq_options_test (
    id SERIAL PRIMARY KEY
);`
		err = os.WriteFile(filepath.Join(migrationsDir, "000001_options_test.up.sql"), []byte(migrationSQL), 0644)
		c.Assert(err, qt.IsNil)

		downSQL := `DROP TABLE migrate_pq_options_test;`
		err = os.WriteFile(filepath.Join(migrationsDir, "000001_options_test.down.sql"), []byte(downSQL), 0644)
		c.Assert(err, qt.IsNil)

		// Create pq connection provider.
		provider := pgdbtemplatepq.NewConnectionProvider(testConnectionStringFunc)

		// Create golang-migrate migration runner with options using fs.FS.
		migrationsFs := os.DirFS(migrationsDir)
		runner := pgdbtemplategolangmigrate.NewMigrationRunner(
			migrationsFs,
			pgdbtemplategolangmigrate.WithMigrationsTable("custom_migrations"),
		)

		// Create template manager.
		config := pgdbtemplate.Config{
			ConnectionProvider: provider,
			MigrationRunner:    runner,
		}

		tm, err := pgdbtemplate.NewTemplateManager(config)
		c.Assert(err, qt.IsNil)

		// Initialize template database.
		err = tm.Initialize(ctx)
		c.Assert(err, qt.IsNil)
		defer tm.Cleanup(ctx)

		// Create test database.
		testDB, dbName, err := tm.CreateTestDatabase(ctx)
		c.Assert(err, qt.IsNil)
		defer testDB.Close()
		defer tm.DropTestDatabase(ctx, dbName)

		// Verify table was created.
		pqConn := testDB.(*pgdbtemplatepq.DatabaseConnection)

		var tableName string
		err = pqConn.DB.QueryRowContext(ctx, `
			SELECT table_name 
			FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = 'migrate_pq_options_test'
		`).Scan(&tableName)
		c.Assert(err, qt.IsNil)
		c.Assert(tableName, qt.Equals, "migrate_pq_options_test")

		// Verify custom migrations table was created.
		var customMigrationsTable string
		err = pqConn.DB.QueryRowContext(ctx, `
			SELECT table_name 
			FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = 'custom_migrations'
		`).Scan(&customMigrationsTable)
		c.Assert(err, qt.IsNil)
		c.Assert(customMigrationsTable, qt.Equals, "custom_migrations")
	})
}

func TestGolangMigrateMigrationRunnerWithPgx(t *testing.T) {
	t.Parallel()
	c := qt.New(t)
	ctx := context.Background()

	c.Run("Basic migration execution with pgx", func(c *qt.C) {
		c.Parallel()

		// Create temporary migration directory.
		tempDir := c.TempDir()
		migrationsDir := filepath.Join(tempDir, "migrations")
		err := os.MkdirAll(migrationsDir, 0755)
		c.Assert(err, qt.IsNil)

		// Create a simple migration file.
		migrationSQL := `CREATE TABLE migrate_pgx_test_users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT
);`
		migrationFile := filepath.Join(migrationsDir, "000001_create_users.up.sql")
		err = os.WriteFile(migrationFile, []byte(migrationSQL), 0644)
		c.Assert(err, qt.IsNil)

		// Create down migration.
		downSQL := `DROP TABLE migrate_pgx_test_users;`
		downFile := filepath.Join(migrationsDir, "000001_create_users.down.sql")
		err = os.WriteFile(downFile, []byte(downSQL), 0644)
		c.Assert(err, qt.IsNil)

		// Create pgx connection provider.
		provider := pgdbtemplatepgx.NewConnectionProvider(testConnectionStringFunc)
		defer provider.Close()

		// Create golang-migrate migration runner using fs.FS.
		migrationsFs := os.DirFS(migrationsDir)
		runner := pgdbtemplategolangmigrate.NewMigrationRunner(migrationsFs)

		// Create template manager.
		config := pgdbtemplate.Config{
			ConnectionProvider: provider,
			MigrationRunner:    runner,
		}

		tm, err := pgdbtemplate.NewTemplateManager(config)
		c.Assert(err, qt.IsNil)

		// Initialize template database.
		err = tm.Initialize(ctx)
		c.Assert(err, qt.IsNil)
		defer tm.Cleanup(ctx)

		// Create test database.
		testDB, dbName, err := tm.CreateTestDatabase(ctx)
		c.Assert(err, qt.IsNil)
		defer testDB.Close()
		defer tm.DropTestDatabase(ctx, dbName)

		// Verify the migration ran by checking if table exists.
		pgxConn, ok := testDB.(*pgdbtemplatepgx.DatabaseConnection)
		c.Assert(ok, qt.IsTrue, qt.Commentf("expected *pgdbtemplatepgx.DatabaseConnection"))

		var tableName string
		err = pgxConn.Pool.QueryRow(ctx, `
			SELECT table_name 
			FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = 'migrate_pgx_test_users'
		`).Scan(&tableName)
		c.Assert(err, qt.IsNil)
		c.Assert(tableName, qt.Equals, "migrate_pgx_test_users")

		// Verify schema_migrations table was created.
		var schemaMigrationsTable string
		err = pgxConn.Pool.QueryRow(ctx, `
			SELECT table_name 
			FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = 'schema_migrations'
		`).Scan(&schemaMigrationsTable)
		c.Assert(err, qt.IsNil)
		c.Assert(schemaMigrationsTable, qt.Equals, "schema_migrations")
	})

	c.Run("Multiple migrations with pgx", func(c *qt.C) {
		c.Parallel()

		// Create temporary migration directory.
		tempDir := c.TempDir()
		migrationsDir := filepath.Join(tempDir, "migrations")
		err := os.MkdirAll(migrationsDir, 0755)
		c.Assert(err, qt.IsNil)

		// Create first migration.
		migration1Up := `CREATE TABLE migrate_pgx_products (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    price DECIMAL(10, 2)
);`
		err = os.WriteFile(filepath.Join(migrationsDir, "000001_create_products.up.sql"), []byte(migration1Up), 0644)
		c.Assert(err, qt.IsNil)

		migration1Down := `DROP TABLE migrate_pgx_products;`
		err = os.WriteFile(filepath.Join(migrationsDir, "000001_create_products.down.sql"), []byte(migration1Down), 0644)
		c.Assert(err, qt.IsNil)

		// Create second migration.
		migration2Up := `ALTER TABLE migrate_pgx_products ADD COLUMN description TEXT;`
		err = os.WriteFile(filepath.Join(migrationsDir, "000002_add_description.up.sql"), []byte(migration2Up), 0644)
		c.Assert(err, qt.IsNil)

		migration2Down := `ALTER TABLE migrate_pgx_products DROP COLUMN description;`
		err = os.WriteFile(filepath.Join(migrationsDir, "000002_add_description.down.sql"), []byte(migration2Down), 0644)
		c.Assert(err, qt.IsNil)

		// Create pgx connection provider.
		provider := pgdbtemplatepgx.NewConnectionProvider(testConnectionStringFunc)
		defer provider.Close()

		// Create golang-migrate migration runner using fs.FS.
		migrationsFs := os.DirFS(migrationsDir)
		runner := pgdbtemplategolangmigrate.NewMigrationRunner(migrationsFs)

		// Create template manager.
		config := pgdbtemplate.Config{
			ConnectionProvider: provider,
			MigrationRunner:    runner,
		}

		tm, err := pgdbtemplate.NewTemplateManager(config)
		c.Assert(err, qt.IsNil)

		// Initialize template database.
		err = tm.Initialize(ctx)
		c.Assert(err, qt.IsNil)
		defer tm.Cleanup(ctx)

		// Create test database.
		testDB, dbName, err := tm.CreateTestDatabase(ctx)
		c.Assert(err, qt.IsNil)
		defer testDB.Close()
		defer tm.DropTestDatabase(ctx, dbName)

		// Verify both migrations ran.
		pgxConn := testDB.(*pgdbtemplatepgx.DatabaseConnection)

		var columnName string
		err = pgxConn.Pool.QueryRow(ctx, `
			SELECT column_name 
			FROM information_schema.columns 
			WHERE table_schema = 'public' 
			AND table_name = 'migrate_pgx_products' 
			AND column_name = 'description'
		`).Scan(&columnName)
		c.Assert(err, qt.IsNil)
		c.Assert(columnName, qt.Equals, "description")
	})

	c.Run("Pgx with custom options", func(c *qt.C) {
		c.Parallel()

		// Create temporary migration directory.
		tempDir := c.TempDir()
		migrationsDir := filepath.Join(tempDir, "migrations")
		err := os.MkdirAll(migrationsDir, 0755)
		c.Assert(err, qt.IsNil)

		// Create migration.
		migrationSQL := `CREATE TABLE migrate_pgx_options_test (
    id SERIAL PRIMARY KEY
);`
		err = os.WriteFile(filepath.Join(migrationsDir, "000001_options_test.up.sql"), []byte(migrationSQL), 0644)
		c.Assert(err, qt.IsNil)

		downSQL := `DROP TABLE migrate_pgx_options_test;`
		err = os.WriteFile(filepath.Join(migrationsDir, "000001_options_test.down.sql"), []byte(downSQL), 0644)
		c.Assert(err, qt.IsNil)

		// Create pgx connection provider.
		provider := pgdbtemplatepgx.NewConnectionProvider(testConnectionStringFunc)
		defer provider.Close()

		// Create golang-migrate migration runner with options using fs.FS.
		migrationsFs := os.DirFS(migrationsDir)
		runner := pgdbtemplategolangmigrate.NewMigrationRunner(
			migrationsFs,
			pgdbtemplategolangmigrate.WithSchemaName("public"),
		)

		// Create template manager.
		config := pgdbtemplate.Config{
			ConnectionProvider: provider,
			MigrationRunner:    runner,
		}

		tm, err := pgdbtemplate.NewTemplateManager(config)
		c.Assert(err, qt.IsNil)

		// Initialize template database.
		err = tm.Initialize(ctx)
		c.Assert(err, qt.IsNil)
		defer tm.Cleanup(ctx)

		// Create test database.
		testDB, dbName, err := tm.CreateTestDatabase(ctx)
		c.Assert(err, qt.IsNil)
		defer testDB.Close()
		defer tm.DropTestDatabase(ctx, dbName)

		// Verify table was created.
		pgxConn := testDB.(*pgdbtemplatepgx.DatabaseConnection)

		var tableName string
		err = pgxConn.Pool.QueryRow(ctx, `
			SELECT table_name 
			FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = 'migrate_pgx_options_test'
		`).Scan(&tableName)
		c.Assert(err, qt.IsNil)
		c.Assert(tableName, qt.Equals, "migrate_pgx_options_test")
	})
}
