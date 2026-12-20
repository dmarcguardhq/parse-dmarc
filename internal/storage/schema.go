package storage

import "fmt"

const reportsColumns = `(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		report_id TEXT NOT NULL,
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
	)`

const schema = `
	CREATE TABLE IF NOT EXISTS reports ` + reportsColumns + `;

	CREATE TABLE IF NOT EXISTS records (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		report_id INTEGER NOT NULL,
		source_ip TEXT NOT NULL,
		count INTEGER NOT NULL,
		disposition TEXT,
		dkim_result TEXT,
		spf_result TEXT,
		header_from TEXT,
		envelope_from TEXT,
		dkim_domains TEXT,
		spf_domains TEXT,
		FOREIGN KEY (report_id) REFERENCES reports(id)
	);

	CREATE INDEX IF NOT EXISTS idx_reports_report_id ON reports(report_id);
	CREATE INDEX IF NOT EXISTS idx_reports_date_begin ON reports(date_begin);
	CREATE INDEX IF NOT EXISTS idx_reports_domain ON reports(domain);
	CREATE INDEX IF NOT EXISTS idx_records_report_id ON records(report_id);
	CREATE INDEX IF NOT EXISTS idx_records_source_ip ON records(source_ip);
	`

// init creates the tables and indexes that are missing. A database the
// process cannot write keeps the schema it has: --serve-only and the MCP
// server only read it.
func (s *Storage) init() error {
	err := s.migrate()
	if isReadOnly(err) && s.hasReportsTable() {
		s.schemaLeftAsIs = true
		return nil
	}
	return err
}

func (s *Storage) migrate() error {
	if err := s.removeUniqueReportID(); err != nil {
		return fmt.Errorf("remove the unique constraint on report_id: %w", err)
	}

	if _, err := s.db.Exec(schema); err != nil {
		return fmt.Errorf("exec schema: %w", err)
	}

	return nil
}

func (s *Storage) hasReportsTable() bool {
	var tables int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'reports'`).Scan(&tables)
	return err == nil && tables > 0
}

// RebuiltReports tells whether opening the database rebuilt its reports
// table to remove the unique constraint on report_id.
func (s *Storage) RebuiltReports() bool { return s.rebuiltReports }

// SchemaLeftAsIs tells whether the database could not be written when it was
// opened, so its tables and indexes are those of the release that created it.
func (s *Storage) SchemaLeftAsIs() bool { return s.schemaLeftAsIs }

// removeUniqueReportID rebuilds the reports table of a database created when
// report_id was unique. SQLite cannot drop a column constraint in place. The
// rows keep their id, and init creates the indexes again.
func (s *Storage) removeUniqueReportID() error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var uniqueConstraints int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM pragma_index_list('reports') WHERE origin = 'u'`).Scan(&uniqueConstraints); err != nil {
		return fmt.Errorf("query unique constraints: %w", err)
	}
	if uniqueConstraints == 0 {
		return nil
	}

	if _, err := tx.Exec(`
		CREATE TABLE reports_without_unique_id ` + reportsColumns + `;
		INSERT INTO reports_without_unique_id SELECT * FROM reports;
		DROP TABLE reports;
		ALTER TABLE reports_without_unique_id RENAME TO reports;
	`); err != nil {
		return fmt.Errorf("rebuild reports table: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	s.rebuiltReports = true
	return nil
}
