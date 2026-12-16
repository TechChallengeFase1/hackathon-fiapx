// Package migrations embute os scripts SQL do banco no binário.
package migrations

import "embed"

// Files contém as migrations no formato do golang-migrate.
//
//go:embed *.sql
var Files embed.FS
