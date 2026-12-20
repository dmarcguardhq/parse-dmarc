package storage

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/dmarcguardhq/parse-dmarc/internal/parser"
)

const reportSentByServerA = `<?xml version="1.0"?><feedback>
<report_metadata><org_name>Example Hosting</org_name><email>dmarc@hosting.example</email>
<report_id>example.com.1609459200.1609545600</report_id>
<date_range><begin>1609459200</begin><end>1609545600</end></date_range></report_metadata>
<policy_published><domain>example.com</domain><p>reject</p><pct>100</pct></policy_published>
<record><row><source_ip>192.0.2.1</source_ip><count>2</count>
<policy_evaluated><disposition>none</disposition><dkim>pass</dkim><spf>pass</spf></policy_evaluated></row>
<identifiers><header_from>example.com</header_from></identifiers></record>
<record><row><source_ip>192.0.2.2</source_ip><count>1</count>
<policy_evaluated><disposition>reject</disposition><dkim>fail</dkim><spf>fail</spf></policy_evaluated></row>
<identifiers><header_from>example.com</header_from></identifiers></record>
</feedback>`

// saveReportXML parses one report and saves it, as a fetch cycle does.
func saveReportXML(t *testing.T, store *Storage, reportXML string) {
	t.Helper()
	feedback, err := parser.ParseReport([]byte(reportXML))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveReport(feedback); err != nil {
		t.Fatal(err)
	}
}

// checkTotals compares the number of stored reports and messages.
func checkTotals(t *testing.T, store *Storage, wantReports, wantMessages int) {
	t.Helper()
	stats, err := store.GetStatistics()
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalReports != wantReports || stats.TotalMessages != wantMessages {
		t.Fatalf("got %d reports with %d messages, want %d with %d",
			stats.TotalReports, stats.TotalMessages, wantReports, wantMessages)
	}
}

// Reporters that build the report_id from the domain and the dates send
// different reports under one ID. Each is kept, and the same report read
// again is not counted twice.
func TestSaveReport_SharedReportID(t *testing.T) {
	cases := map[string]struct {
		replacements []string
		wantReports  int
		wantMessages int
	}{
		"same report read again":        {nil, 1, 3},
		"same report, other case":       {[]string{"<disposition>none", "<disposition>None", "<domain>example.com", "<domain>Example.com"}, 1, 3},
		"another organization":          {[]string{"Example Hosting", "Another Hosting"}, 2, 6},
		"another reporter address":      {[]string{"dmarc@hosting.example", "dmarc@mx2.hosting.example"}, 2, 6},
		"another policy domain":         {[]string{"<domain>example.com", "<domain>example.org"}, 2, 6},
		"another end date":              {[]string{"<end>1609545600", "<end>1609545601"}, 2, 6},
		"another begin date":            {[]string{"<begin>1609459200", "<begin>1609459201"}, 2, 6},
		"same sender, another source":   {[]string{"192.0.2.2", "192.0.2.3"}, 2, 6},
		"same sender, another count":    {[]string{"<count>1<", "<count>5<"}, 2, 10},
		"same sender, another outcome":  {[]string{"<disposition>reject", "<disposition>quarantine"}, 2, 6},
		"same sender, another DKIM":     {[]string{"<dkim>fail", "<dkim>pass"}, 2, 6},
		"same sender, another SPF":      {[]string{"<spf>fail", "<spf>pass"}, 2, 6},
		"same sender, another header":   {[]string{"<header_from>example.com", "<header_from>news.example.com"}, 2, 6},
		"same sender, another envelope": {[]string{"<header_from>", "<envelope_from>bounce.example.com</envelope_from><header_from>"}, 2, 6},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			store, err := NewStorage(":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = store.Close() }()

			secondReport := strings.NewReplacer(tc.replacements...).Replace(reportSentByServerA)
			for range 2 {
				saveReportXML(t, store, reportSentByServerA)
				saveReportXML(t, store, secondReport)
			}
			checkTotals(t, store, tc.wantReports, tc.wantMessages)
		})
	}
}

// The order of the records does not make a report a new one.
func TestSaveReport_RecordsInAnotherOrder(t *testing.T) {
	store, err := NewStorage(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()

	feedback, err := parser.ParseReport([]byte(reportSentByServerA))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveReport(feedback); err != nil {
		t.Fatal(err)
	}
	feedback.Records[0], feedback.Records[1] = feedback.Records[1], feedback.Records[0]
	if err := store.SaveReport(feedback); err != nil {
		t.Fatal(err)
	}
	checkTotals(t, store, 1, 3)
}

// A database from a release that kept one report per report_id opens with its
// reports, records and indexes in place, and then accepts a shared ID.
func TestNewStorage_DatabaseWithUniqueReportID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db.sqlite")
	store, err := NewStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.Exec(`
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
		CREATE INDEX idx_reports_date_begin ON reports(date_begin);
		CREATE INDEX idx_reports_domain ON reports(domain);
	`); err != nil {
		t.Fatal(err)
	}
	saveReportXML(t, store, strings.Replace(reportSentByServerA, "<report_id>", "<report_id>first-", 1))
	saveReportXML(t, store, reportSentByServerA)
	storedReports, err := store.GetReports(MaxReportLimit, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	anotherReport := strings.Replace(reportSentByServerA, "Example Hosting", "Another Hosting", 1)
	for range 2 {
		store, err = NewStorage(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, stored := range storedReports {
			feedback, err := store.GetReportByID(stored.ID)
			if err != nil {
				t.Fatal(err)
			}
			if feedback.ReportMetadata.ReportID != stored.ReportID {
				t.Errorf("report %d has report_id %q, want %q", stored.ID, feedback.ReportMetadata.ReportID, stored.ReportID)
			}
		}
		saveReportXML(t, store, reportSentByServerA)
		saveReportXML(t, store, anotherReport)
		checkTotals(t, store, 3, 9)

		var orphanRecords, reportIndexes int
		if err := store.db.QueryRow(`SELECT COUNT(*) FROM records WHERE report_id NOT IN (SELECT id FROM reports)`).Scan(&orphanRecords); err != nil {
			t.Fatal(err)
		}
		if err := store.db.QueryRow(`SELECT COUNT(*) FROM pragma_index_list('reports')`).Scan(&reportIndexes); err != nil {
			t.Fatal(err)
		}
		if orphanRecords != 0 || reportIndexes != 3 {
			t.Errorf("got %d records without a report and %d indexes on reports, want 0 and 3", orphanRecords, reportIndexes)
		}

		var recordsTableSQL string
		if err := store.db.QueryRow(`SELECT sql FROM sqlite_master WHERE name = 'records'`).Scan(&recordsTableSQL); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(recordsTableSQL, "REFERENCES reports(id)") {
			t.Errorf("records no longer references reports: %s", recordsTableSQL)
		}
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
