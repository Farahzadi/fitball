package migrations

import "embed"

// FS contains the ordered goose SQL migrations.
//
//go:embed *.sql
var FS embed.FS
