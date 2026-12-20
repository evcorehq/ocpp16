package postgres

import (
	"embed"
	"io/fs"
)

// Prefix starts the name of every table, index and type of the OCPP 1.6
// engine, followed by an underscore (ADR 0027 in evcorehq/ocpp).
const Prefix = "ocpp16"

// migrations holds migrations/README.md and the .up.sql files. The
// directory pattern keeps the embed valid before the first migration.
//
//go:embed migrations
var migrations embed.FS

// Migrations returns the SQL migrations of the OCPP 1.6 engine, at the root
// of the returned file system. Each file is named <number>_<name>.up.sql,
// and the files run in the order of their names. A runner ignores the other
// files.
func Migrations() (fs.FS, error) {
	// fs.Sub fails only on an invalid path, and "migrations" is a fixed,
	// valid one. Its error is returned as it is.
	return fs.Sub(migrations, "migrations") //nolint:wrapcheck // see above
}
