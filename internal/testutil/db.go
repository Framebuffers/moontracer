package testutil

import (
	"database/sql"
	"testing"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/driver/sqliteshim"

	"github.com/framebuffers/moontracer/internal/db"
)

/*
NewTestDB creates a fresh in-memory SQLite database and runs migrate on it.

Limited to one connection, like production: each extra connection to ":memory:"
would open its own empty database.

The database is automatically closed when the test completes.
*/
func NewTestDB(t *testing.T, migrate db.MigrateFunc) *bun.DB {
	t.Helper()

	sqldb, err := sql.Open(sqliteshim.ShimName, ":memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("open in-memory db: %v", err)
	}

	sqldb.SetMaxOpenConns(1)

	bunDB := bun.NewDB(sqldb, sqlitedialect.New())

	if err := migrate(bunDB); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	t.Cleanup(func() { bunDB.Close() })

	return bunDB
}
