//go:build !cgo

package storage

import (
	"errors"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// isReadOnly reports SQLITE_READONLY, extended codes included: a file or a
// directory the process may not write.
func isReadOnly(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code()&0xff == sqlite3.SQLITE_READONLY
}
