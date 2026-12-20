package storage

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

const reportsTableWithUniqueID = `
	DROP TABLE reports;
	CREATE TABLE reports (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		report_id TEXT UNIQUE NOT NULL,
		org_name TEXT NOT NULL,
		email TEXT,
		domain TEXT NOT NULL,
		date_begin INTEGER NOT NULL,
		date_end INTEGER NOT NULL,
		created_at INTEGER NOT NULL,
		policy_p TEXT,
		policy_sp TEXT,
		policy_pct INTEGER,
		total_messages INTEGER,
		compliant_messages INTEGER,
		raw_report TEXT NOT NULL
	);
	DROP INDEX IF EXISTS idx_reports_report_id;`

// --serve-only and the MCP server only read the database. One from an earlier
// release that the process cannot write still opens, with its reports, and
// the rebuild waits for a process that can write.
func TestNewStorage_DatabaseItCannotWrite(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs Unix permissions that bind the test's own user")
	}

	tests := []struct {
		name          string
		fileMode      os.FileMode
		wantRebuilt   bool
		wantLeftAsIs  bool
		wantUniqueIDs int
	}{
		{name: "writable", fileMode: 0o644, wantRebuilt: true},
		{name: "read-only", fileMode: 0o444, wantLeftAsIs: true, wantUniqueIDs: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "db.sqlite")
			store, err := NewStorage(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := store.db.Exec(reportsTableWithUniqueID); err != nil {
				t.Fatal(err)
			}
			saveReportXML(t, store, reportSentByServerA)
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(path, tt.fileMode); err != nil {
				t.Fatal(err)
			}

			store, err = NewStorage(path)
			if err != nil {
				t.Fatalf("open: %v", err)
			}
			defer func() { _ = store.Close() }()

			if store.RebuiltReports() != tt.wantRebuilt || store.SchemaLeftAsIs() != tt.wantLeftAsIs {
				t.Errorf("rebuilt %t, schema left as is %t; want %t and %t",
					store.RebuiltReports(), store.SchemaLeftAsIs(), tt.wantRebuilt, tt.wantLeftAsIs)
			}
			checkTotals(t, store, 1, 3)

			var uniqueIDs int
			if err := store.db.QueryRow(`SELECT COUNT(*) FROM pragma_index_list('reports') WHERE origin = 'u'`).Scan(&uniqueIDs); err != nil {
				t.Fatal(err)
			}
			if uniqueIDs != tt.wantUniqueIDs {
				t.Errorf("got %d unique constraints on reports, want %d", uniqueIDs, tt.wantUniqueIDs)
			}
		})
	}
}

// A new database that cannot be created is still an error.
func TestNewStorage_NewDatabaseItCannotWrite(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs Unix permissions that bind the test's own user")
	}
	path := filepath.Join(t.TempDir(), "db.sqlite")
	if err := os.WriteFile(path, nil, 0o444); err != nil {
		t.Fatal(err)
	}
	if store, err := NewStorage(path); err == nil {
		_ = store.Close()
		t.Fatal("want an error from an empty database the process cannot write")
	}
}
