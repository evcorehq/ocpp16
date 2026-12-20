package postgres_test

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16/postgres"
)

func TestMigrations(t *testing.T) {
	t.Parallel()

	names, err := fs.Glob(postgres.Migrations(), "migrations/*.up.sql")
	if err != nil {
		t.Fatal(err)
	}

	first, ok := firstOf(names)
	if !ok {
		t.Fatal("Migrations() holds no migration")
	}

	text, err := fs.ReadFile(postgres.Migrations(), first)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(text), "CREATE SCHEMA IF NOT EXISTS ocpp16") {
		t.Errorf("first migration %s does not create the schema", first)
	}
}

func firstOf(names []string) (string, bool) {
	for _, name := range names {
		return name, true
	}

	return "", false
}
