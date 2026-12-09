package storage

import (
	"net/url"
	"path/filepath"
	"testing"
)

func TestSQLiteTempStoreIsMemory(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "reports #1.sqlite")
	uri := url.URL{Scheme: "file", Path: filepath.ToSlash(dbPath), RawQuery: "mode=rwc&cache=shared"}
	cases := map[string]string{
		"path":                       dbPath,
		"file URI with parameters":   uri.String(),
		"memory URI with parameters": "file::memory:?cache=shared",
		"in-memory database":         ":memory:",
	}
	for name, dsn := range cases {
		t.Run(name, func(t *testing.T) {
			s, err := NewStorage(dsn)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := s.Close(); err != nil {
					t.Error(err)
				}
			})
			ctx := t.Context()
			for range 2 {
				conn, err := s.db.Conn(ctx)
				if err != nil {
					t.Fatal(err)
				}
				// Keep both connections checked out to verify per-connection setup.
				t.Cleanup(func() {
					if err := conn.Close(); err != nil {
						t.Error(err)
					}
				})
				var mode int
				err = conn.QueryRowContext(ctx, "PRAGMA temp_store").Scan(&mode)
				if err != nil {
					t.Fatal(err)
				}
				if mode != 2 {
					t.Fatalf("temp_store = %d, want 2 (MEMORY)", mode)
				}
			}
		})
	}
}
