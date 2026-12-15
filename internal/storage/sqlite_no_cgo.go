//go:build !cgo

package storage

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func NewStorage(dbPath string) (*Storage, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	storage := &Storage{db: db}
	if err := storage.init(); err != nil {
		return nil, fmt.Errorf("initialize database schema: %w", err)
	}

	return storage, nil
}
