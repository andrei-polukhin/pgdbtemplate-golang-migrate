package pgdbtemplategolangmigrate_test

import (
	"os"

	"github.com/andrei-polukhin/pgdbtemplate"
)

var testConnectionString string

func init() {
	testConnectionString = os.Getenv("POSTGRES_CONNECTION_STRING")
	if testConnectionString == "" {
		panic("POSTGRES_CONNECTION_STRING environment variable is required for tests")
	}
}

func testConnectionStringFunc(dbName string) string {
	return pgdbtemplate.ReplaceDatabaseInConnectionString(testConnectionString, dbName)
}
