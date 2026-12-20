package parser

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// reportLargerThan returns a valid report of more than size bytes and the
// number of records it holds.
func reportLargerThan(size int) ([]byte, int) {
	var report bytes.Buffer
	report.WriteString(`<?xml version="1.0"?><feedback><report_metadata><org_name>example.com</org_name>` +
		`<report_id>large</report_id></report_metadata>`)
	recordCount := 0
	for report.Len() <= size {
		fmt.Fprintf(&report, `<record><row><source_ip>192.0.2.%d</source_ip><count>1</count>`+
			`<policy_evaluated><disposition>none</disposition><dkim>pass</dkim><spf>pass</spf></policy_evaluated>`+
			`</row><identifiers><header_from>example.com</header_from></identifiers><auth_results><spf>`+
			`<domain>example.com</domain><result>pass</result></spf></auth_results></record>`, recordCount%256)
		recordCount++
	}
	report.WriteString(`</feedback>`)
	return report.Bytes(), recordCount
}

// A gzip report over the default cap, as large receivers send for busy
// domains, is rejected by default and parses whole once the caller raises the
// cap.
func TestRaisedCapParsesReportOverDefault(t *testing.T) {
	report, recordCount := reportLargerThan(defaultMaxReportSize)
	data := gzipBytes(t, report)

	if _, err := ParseReport(data); !errors.Is(err, errReportTooLarge) {
		t.Fatalf("want %v under the default cap, got %v", errReportTooLarge, err)
	}

	feedback, err := ParseReportWithMaxSize(data, 2*defaultMaxReportSize)
	if err != nil {
		t.Fatalf("want the report parsed under a raised cap, got %v", err)
	}
	if len(feedback.Records) != recordCount {
		t.Fatalf("want %d records, got %d", recordCount, len(feedback.Records))
	}
}

// A cap below the default rejects a report the default accepts, and a report
// exactly at the cap still parses. The report is large enough that its gzip
// and zip forms are smaller than it, so the cap meets the decompressed size.
func TestLowerCapRejectsReportOverIt(t *testing.T) {
	report, _ := reportLargerThan(64 * 1024)
	reportSize := int64(len(report))
	cases := map[string][]byte{
		"raw":  report,
		"gzip": gzipBytes(t, report),
		"zip":  zipBytes(t, report, len(report)),
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := ParseReportWithMaxSize(data, reportSize-1)
			if !errors.Is(err, errReportTooLarge) {
				t.Fatalf("want %v one byte over the cap, got %v", errReportTooLarge, err)
			}
			if wantCap := fmt.Sprintf("of %d bytes", reportSize-1); !strings.Contains(err.Error(), wantCap) {
				t.Fatalf("want the error to name the cap %q, got %q", wantCap, err)
			}

			if _, err := ParseReportWithMaxSize(data, reportSize); err != nil {
				t.Fatalf("want a report exactly at the cap parsed, got %v", err)
			}
		})
	}
}

// A cap of zero or less falls back to the default instead of rejecting every
// report or lifting the cap.
func TestCapOfZeroOrLessMeansDefault(t *testing.T) {
	for _, maxSize := range []int64{0, -1} {
		t.Run(fmt.Sprint(maxSize), func(t *testing.T) {
			if _, err := ParseReportWithMaxSize([]byte(sampleReport), maxSize); err != nil {
				t.Fatalf("want a small report parsed, got %v", err)
			}

			_, err := ParseReportWithMaxSize(make([]byte, defaultMaxReportSize+1), maxSize)
			if !errors.Is(err, errReportTooLarge) {
				t.Fatalf("want %v over the default cap, got %v", errReportTooLarge, err)
			}
		})
	}
}
