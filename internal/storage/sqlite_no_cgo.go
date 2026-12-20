//go:build !cgo

package storage

import (
	"context"
	"database/sql"
	"fmt"

	"modernc.org/sqlite"
)

// Use a private driver so the pragma applies only to this store's connections.
const sqliteDriver = "sqlite_parse_dmarc"

func init() {
	driver := &sqlite.Driver{}
	driver.RegisterConnectionHook(func(conn sqlite.ExecQuerierContext, _ string) error {
		_, err := conn.ExecContext(context.Background(), "PRAGMA temp_store = MEMORY", nil)
		return err
	})
	sql.Register(sqliteDriver, driver)
}

// NewStorage creates a new storage instance. Temporary tables and sort
// spills stay in memory, so nothing is written outside the database's
// directory and the root filesystem can be read-only.
func NewStorage(dbPath string) (*Storage, error) {
	db, err := sql.Open(sqliteDriver, dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	storage := &Storage{db: db}
	if err := storage.init(); err != nil {
		return nil, fmt.Errorf("initialize database schema: %w", err)
	}

	return storage, nil
}
