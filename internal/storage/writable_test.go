package storage

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestCheckWritable(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs Unix permissions that bind the test's own user")
	}

	cases := []struct {
		name         string
		fileMode     os.FileMode
		dirMode      os.FileMode
		wantReadOnly bool
	}{
		{"writable", 0o644, 0o755, false},
		// What an image that ran as root leaves behind for a non-root one.
		{"file not writable", 0o444, 0o755, true},
		// The rollback journal goes next to the database.
		{"directory not writable", 0o644, 0o555, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "data")
			if err := os.Mkdir(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			dbPath := filepath.Join(dir, "parse-dmarc.db")
			created, err := NewStorage(dbPath)
			if err != nil {
				t.Fatal(err)
			}
			if err := created.Close(); err != nil {
				t.Fatal(err)
			}

			if err := os.Chmod(dbPath, tc.fileMode); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(dir, tc.dirMode); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

			s, err := NewStorage(dbPath)
			if err != nil {
				t.Fatalf("open: %v", err)
			}
			t.Cleanup(func() { _ = s.Close() })

			err = s.CheckWritable(t.Context())
			if tc.wantReadOnly {
				if !errors.Is(err, ErrReadOnly) {
					t.Fatalf("CheckWritable = %v, want ErrReadOnly", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("CheckWritable = %v, want nil", err)
			}

			var version int
			if err := s.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
				t.Fatal(err)
			}
			if version != 0 {
				t.Fatalf("user_version = %d after the check, want it rolled back to 0", version)
			}
		})
	}
}
