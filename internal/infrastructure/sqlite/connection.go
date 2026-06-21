// Package sqlite is the persistence adapter: it opens the database, runs
// migrations, seeds initial data, and implements the deployment repository port
// on top of the sqlc-generated query code.
package sqlite

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	// modernc.org/sqlite is a pure-Go driver, so there's no CGO and no C
	// toolchain needed to build. It registers itself as "sqlite".
	_ "modernc.org/sqlite"
)

// Open returns a ready connection pool for the SQLite database at path, creating
// the file and its parent directory if they don't exist. WAL mode keeps readers
// from blocking on a writer, and a busy timeout smooths over brief lock
// contention instead of failing immediately.
func Open(path string) (*sql.DB, error) {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create db directory %q: %w", dir, err)
		}
	}

	dsn := fmt.Sprintf(
		"file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)",
		path,
	)

	pool, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", path, err)
	}

	// SQLite handles one writer at a time; capping the pool avoids "database is
	// locked" surprises under concurrent writes.
	pool.SetMaxOpenConns(1)

	if err := pool.Ping(); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping sqlite %q: %w", path, err)
	}

	return pool, nil
}
