// Package migrations bundles the versioned SQL migration files into the binary.
// Embedding them means the service can bring a fresh database up to date on its
// own at startup, without shelling out to Atlas or shipping loose .sql files.
package migrations

import "embed"

// FS holds every migration file. Atlas writes them; we only read them here.
//
//go:embed *.sql
var FS embed.FS
