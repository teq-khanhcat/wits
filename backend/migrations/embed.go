package migrations

import "embed"

// Files contains the goose schema migrations embedded for server startup and integration tests.
//
//go:embed *.sql
var Files embed.FS
