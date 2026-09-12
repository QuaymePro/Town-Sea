package testdb

import "testing"

func TestDBName(t *testing.T) {
	for url, want := range map[string]string{
		"postgres://postgres@localhost:5432/townandsea?sslmode=disable":               "townandsea",
		"postgres://postgres:postgres@localhost:5432/townandsea_test?sslmode=disable": "townandsea_test",
		"postgres://u:p@host:5432/mydb":                                               "mydb",
		"postgres://u:p@host:5432/":                                                   "postgres://u:p@host:5432/",
		"not a url at all":                                                            "not a url at all",
		"":                                                                            "",
	} {
		if got := dbName(url); got != want {
			t.Errorf("dbName(%q) = %q, want %q", url, got, want)
		}
	}
}
