# pgdbtemplate-golang-migrate

[![Go Reference](https://pkg.go.dev/badge/github.com/andrei-polukhin/pgdbtemplate-golang-migrate.svg)](https://pkg.go.dev/github.com/andrei-polukhin/pgdbtemplate-golang-migrate)
[![CI](https://github.com/andrei-polukhin/pgdbtemplate-golang-migrate/actions/workflows/test.yml/badge.svg)](https://github.com/andrei-polukhin/pgdbtemplate-golang-migrate/actions/workflows/test.yml)
[![Coverage](https://codecov.io/gh/andrei-polukhin/pgdbtemplate-golang-migrate/branch/main/graph/badge.svg)](https://codecov.io/gh/andrei-polukhin/pgdbtemplate-golang-migrate)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](https://github.com/andrei-polukhin/pgdbtemplate-golang-migrate/blob/main/LICENSE)

A [golang-migrate](https://github.com/golang-migrate/migrate) adapter for
[pgdbtemplate](https://github.com/andrei-polukhin/pgdbtemplate).

## Features

- 🔥 **Flexible Driver Support** - Works with both `database/sql` (lib/pq) and `pgx/v5` drivers
- 🚀 **Fast Test Databases** - Leverage pgdbtemplate's template database speed
- 📦 **Most Popular** - golang-migrate has 17.5k+ stars and is used by 23.6k+ projects
- 🔧 **Configurable** - Full access to golang-migrate's configuration options
- 🧪 **Well-tested** - Comprehensive test coverage with real PostgreSQL integration
- 📁 **Standard Migrations** - Use your existing golang-migrate migration files

## Requirements

- **Go 1.20+** - Compatible with older Go versions for legacy projects
- **PostgreSQL 9.5+**
- **Driver**: Either `pgdbtemplate-pq` or `pgdbtemplate-pgx`

## Installation

```bash
go get github.com/andrei-polukhin/pgdbtemplate-golang-migrate
```

## Usage

### With pgdbtemplate-pq (database/sql + lib/pq)

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/andrei-polukhin/pgdbtemplate"
	pgdbtemplatepq "github.com/andrei-polukhin/pgdbtemplate-pq"
	pgdbtemplategolangmigrate "github.com/andrei-polukhin/pgdbtemplate-golang-migrate"
)

func main() {
	ctx := context.Background()

	// Create connection provider (database/sql).
	connStringFunc := func(dbName string) string {
		return fmt.Sprintf("postgres://user:pass@localhost/%s?sslmode=disable", dbName)
	}
	provider := pgdbtemplatepq.NewConnectionProvider(connStringFunc)

	// Create golang-migrate runner.
	migrationRunner := pgdbtemplategolangmigrate.NewMigrationRunner("./migrations")

	// Create template manager.
	config := pgdbtemplate.Config{
		ConnectionProvider: provider,
		MigrationRunner:    migrationRunner,
	}

	tm, err := pgdbtemplate.NewTemplateManager(config)
	if err != nil {
		log.Fatal(err)
	}

	// Initialize template with migrations.
	if err := tm.Initialize(ctx); err != nil {
		log.Fatal(err)
	}
	defer tm.Cleanup(ctx)

	// Create test databases (fast!).
	testDB, dbName, err := tm.CreateTestDatabase(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer testDB.Close()
	defer tm.DropTestDatabase(ctx, dbName)

	log.Printf("Test database %s ready with golang-migrate migrations!", dbName)
}
```

### With pgdbtemplate-pgx (pgx/v5 native)

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/andrei-polukhin/pgdbtemplate"
	pgdbtemplatepgx "github.com/andrei-polukhin/pgdbtemplate-pgx"
	pgdbtemplategolangmigrate "github.com/andrei-polukhin/pgdbtemplate-golang-migrate"
)

func main() {
	ctx := context.Background()

	// Create connection provider (pgx/v5 with pooling).
	connStringFunc := func(dbName string) string {
		return fmt.Sprintf("postgres://user:pass@localhost/%s", dbName)
	}
	provider := pgdbtemplatepgx.NewConnectionProvider(connStringFunc)
	defer provider.Close()

	// Create golang-migrate runner (automatically detects driver).
	migrationRunner := pgdbtemplategolangmigrate.NewMigrationRunner("./migrations")

	// Create template manager.
	config := pgdbtemplate.Config{
		ConnectionProvider: provider,
		MigrationRunner:    migrationRunner,
	}

	tm, err := pgdbtemplate.NewTemplateManager(config)
	if err != nil {
		log.Fatal(err)
	}

	// Initialize template with migrations.
	if err := tm.Initialize(ctx); err != nil {
		log.Fatal(err)
	}
	defer tm.Cleanup(ctx)

	// Create test databases (fast!).
	testDB, dbName, err := tm.CreateTestDatabase(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer testDB.Close()
	defer tm.DropTestDatabase(ctx, dbName)

	log.Printf("Test database %s ready!", dbName)
}
```

## Advanced Configuration

```go
runner := pgdbtemplategolangmigrate.NewMigrationRunner(
	"./migrations",
	pgdbtemplategolangmigrate.WithMigrationsTable("custom_migrations"),
	pgdbtemplategolangmigrate.WithSchemaName("myschema"),
	pgdbtemplategolangmigrate.WithStatementTimeout(60*time.Second),
	pgdbtemplategolangmigrate.WithMultiStatementEnabled(true),
	pgdbtemplategolangmigrate.WithMultiStatementMaxSize(10*1024*1024), // 10MB
)
```

## Migration Files

golang-migrate uses standard migration file format:

```
migrations/
  000001_create_users_table.up.sql
  000001_create_users_table.down.sql
  000002_add_email_column.up.sql
  000002_add_email_column.down.sql
```

Example migration file (`000001_create_users_table.up.sql`):

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);
```

## Why golang-migrate?

- **Most Popular** - 17.5k+ stars, used by 23.6k+ projects
- **Production Ready** - Battle-tested in large-scale applications
- **Flexible** - Supports 20+ databases
- **Two Drivers** - Works with both `database/sql` and `pgx/v5`
- **Rich Features** - Versioning, rollbacks, CLI tools

## Comparison with Other Adapters

| Feature | golang-migrate | goose | dbmate |
|---------|---------------|-------|--------|
| Stars | 17.5k ⭐ | 9.2k | 6.4k |
| Projects Using | 23.6k | 2k | 618 |
| pgx/v5 Support | ✅ Yes | ✅ Yes | ❌ No |
| database/sql Support | ✅ Yes | ✅ Yes | ✅ Yes |
| Up/Down Migrations | ✅ Yes | ✅ Yes | ✅ Yes |
| Go 1.20 Compatible | ✅ Yes | ❌ No (1.21+) | ✅ Yes |

## License

MIT license.
