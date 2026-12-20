package postgres

import (
	"embed"
	"io/fs"
)

// Schema is the PostgreSQL schema that holds every table of the OCPP 1.6
// engine (ADR 0027 in evcorehq/ocpp, a proposal).
const Schema = "ocpp16"

//go:embed migrations/*.sql
var migrations embed.FS

// Migrations returns the SQL migrations of the OCPP 1.6 engine, at the root
// of the returned file system. Each file is named <number>_<name>.up.sql,
// and the files run in the order of their names, in [Schema].
func Migrations() (fs.FS, error) {
	// fs.Sub fails only on an invalid path, and "migrations" is a fixed,
	// valid one. Its error is returned as it is.
	return fs.Sub(migrations, "migrations") //nolint:wrapcheck // see above
}
