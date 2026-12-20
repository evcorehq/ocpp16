package postgres

import (
	"embed"
	"io/fs"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Migrations returns the SQL migrations of the OCPP 1.6 engine, in the
// directory "migrations". Each file is named <number>_<name>.up.sql, and the
// files run in the order of their names.
func Migrations() fs.FS {
	return migrations
}
