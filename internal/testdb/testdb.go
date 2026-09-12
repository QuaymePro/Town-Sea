// Package testdb resolves the integration-test database URL with one
// hard rule: tests must NEVER silently run against the dev database.
//
// Resolution order:
//  1. TEST_DATABASE_URL when set (local runs, CI overrides).
//  2. Otherwise a safe localhost default (townandsea_test).
//
// DATABASE_URL (the dev database) is only ever read to REFUSE a run:
// if the resolved test database names the same database as the dev URL
// — or the conventional dev name "townandsea" when no dev URL is set —
// the test fails immediately with a clear message instead of wiping
// real data. Imported by integration test setups only; never by
// application code.
package testdb

import (
	"net/url"
	"os"
	"strings"
	"testing"
)

// DefaultTestURL is used when TEST_DATABASE_URL is unset. Local setup:
// CREATE DATABASE townandsea_test (once), then run migrations against it.
const DefaultTestURL = "postgres://postgres@localhost:5432/townandsea_test?sslmode=disable"

// URL returns the integration-test database URL for t.
func URL(t *testing.T) string {
	t.Helper()
	if v := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL")); v != "" {
		refuseIfDev(t, v)
		return v
	}
	if dev := strings.TrimSpace(os.Getenv("DATABASE_URL")); dev != "" && dbName(dev) == dbName(DefaultTestURL) {
		t.Fatalf("testdb: refusing to run integration tests: DATABASE_URL names the test database %q; use a different dev database", DefaultTestURL)
	}
	return DefaultTestURL
}

// refuseIfDev fails the test when testURL names the dev database.
func refuseIfDev(t *testing.T, testURL string) {
	t.Helper()
	testName := dbName(testURL)
	dev := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dev != "" {
		if devName := dbName(dev); testName == devName {
			t.Fatalf("testdb: refusing to run integration tests: TEST_DATABASE_URL names the dev database %q (DATABASE_URL); point tests at a separate database", testName)
		}
		return
	}
	// No dev URL configured: still refuse the conventional dev name so an
	// explicit TEST_DATABASE_URL=.../townandsea can never wipe dev data.
	if testName == "townandsea" {
		t.Fatalf("testdb: refusing to run integration tests: TEST_DATABASE_URL names %q with no dev database configured; use townandsea_test", testName)
	}
}

// dbName extracts the database name from a postgres URL (path without the
// query string). Unparseable input compares raw so equality still refuses.
func dbName(raw string) string {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Path == "" || u.Path == "/" {
		return raw
	}
	name := strings.Trim(u.Path, "/")
	if i := strings.Index(name, "/"); i >= 0 {
		name = name[:i]
	}
	return name
}
