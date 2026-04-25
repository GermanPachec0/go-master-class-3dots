//go:build integration

package db_test

import (
	"embed"
	"os"
	"testing"

	"eats/backend/common/testutils"
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

func TestMain(m *testing.M) {
	testutils.RunMigrations("orders", embedMigrations, "migrations")
	os.Exit(m.Run())
}
