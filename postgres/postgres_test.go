package postgres_test

import (
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16/postgres"
)

// migrationName is the name every migration follows: a four-digit number,
// then a name in lower case.
// firstMigration is the number of the first migration.
const firstMigration = 1

var migrationName = regexp.MustCompile(
	`^(?P<number>\d{4})_[a-z0-9_]+\.up\.sql$`,
)

// created finds the name of each object that a migration creates.
var created = regexp.MustCompile(
	`(?i)CREATE\s+(?:UNIQUE\s+)?(?:TABLE|INDEX|TYPE|SEQUENCE)\s+` +
		`(?:IF\s+NOT\s+EXISTS\s+)?([A-Za-z0-9_.]+)`,
)

// TestMigrations checks that the migrations are numbered from 0001 without a
// gap, and that every table, index, type or sequence they create starts
// with the prefix of the engine.
func TestMigrations(t *testing.T) {
	t.Parallel()

	migrations, err := postgres.Migrations()
	if err != nil {
		t.Fatalf("Migrations: %v", err)
	}

	// The first migration comes in M1, so none is allowed for now.
	names, err := fs.Glob(migrations, "*.sql")
	if err != nil {
		t.Fatalf("Glob: %v", err)
	}

	for index, name := range names {
		number := fmt.Sprintf("%04d", index+firstMigration)
		checkMigration(t, migrations, name, number)
	}
}

func checkMigration(
	t *testing.T, migrations fs.FS, name, number string,
) {
	t.Helper()

	match := migrationName.FindStringSubmatch(name)
	if match == nil {
		t.Fatalf("%s: name does not match <number>_<name>.up.sql", name)
	}

	got := match[migrationName.SubexpIndex("number")]
	if got != number {
		t.Errorf("%s: number %s, want %s", name, got, number)
	}

	content, err := fs.ReadFile(migrations, name)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", name, err)
	}

	if strings.Contains(string(content), "CREATE SCHEMA") {
		t.Errorf("%s: creates a schema; use the prefix %s_", name, postgres.Prefix)
	}

	for _, match := range created.FindAllStringSubmatch(string(content), -1) {
		if !strings.HasPrefix(match[1], postgres.Prefix+"_") {
			t.Errorf(
				"%s: %s does not start with %s_", name, match[1], postgres.Prefix,
			)
		}
	}
}
