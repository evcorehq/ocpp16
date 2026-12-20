//go:build !unit && !integration

package postgres_test

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16/postgres"
)

func TestMigrations(t *testing.T) {
	t.Parallel()

	migrations, err := postgres.Migrations()
	if err != nil {
		t.Fatalf("Migrations() error = %v", err)
	}

	names, err := fs.Glob(migrations, "*.up.sql")
	if err != nil {
		t.Fatal(err)
	}

	first, ok := firstOf(names)
	if !ok {
		t.Fatal("Migrations() holds no migration at its root")
	}

	text, err := fs.ReadFile(migrations, first)
	if err != nil {
		t.Fatal(err)
	}

	want := "CREATE SCHEMA IF NOT EXISTS " + postgres.Schema
	if !strings.Contains(string(text), want) {
		t.Errorf("first migration %s does not create the schema", first)
	}
}

func firstOf(names []string) (string, bool) {
	for _, name := range names {
		return name, true
	}

	return "", false
}
