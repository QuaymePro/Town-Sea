//go:build integration

package dbtest_test

import (
	"database/sql"
	"testing"

	_ "github.com/lib/pq"

	"github.com/townandsea/townandsea/internal/testdb"
)

func TestDatabaseConnection(t *testing.T) {
	dbURL := testdb.URL(t)
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	var version string
	if err := db.QueryRow("SELECT version()").Scan(&version); err != nil {
		t.Fatalf("query: %v", err)
	}
	t.Logf("PostgreSQL: %s", version)
}
