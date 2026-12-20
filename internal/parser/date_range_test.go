package parser

import (
	"fmt"
	"testing"
)

// Some reporters write the dates with decimals. They are read as whole
// seconds, and text that is not a number still fails the report.
func TestParseReport_DateRange(t *testing.T) {
	cases := map[string]struct {
		begin, end         string
		wantBegin, wantEnd int64
		wantError          bool
	}{
		"whole seconds":       {"1609459200", "1609545600", 1609459200, 1609545600, false},
		"decimal begin":       {"1609459200.000000", "1609545600", 1609459200, 1609545600, false},
		"decimal end":         {"1609459200", "1609545600.75", 1609459200, 1609545600, false},
		"spaces around":       {" 1609459200.0 ", "\n1609545600\n", 1609459200, 1609545600, false},
		"empty":               {"", "", 0, 0, false},
		"begin not a number":  {"yesterday", "1609545600", 0, 0, true},
		"end not a number":    {"1609459200", "2021-01-02", 0, 0, true},
		"NaN":                 {"NaN", "1609545600", 0, 0, true},
		"infinity":            {"1609459200", "Inf", 0, 0, true},
		"larger than 64 bits": {"1609459200", "9223372036854775808.0", 0, 0, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			feedback, err := ParseReport(fmt.Appendf(nil, `<?xml version="1.0"?><feedback>
<report_metadata><org_name>hosting.example</org_name><report_id>1</report_id>
<date_range><begin>%s</begin><end>%s</end></date_range></report_metadata></feedback>`, tc.begin, tc.end))
			if tc.wantError {
				if err == nil {
					t.Fatalf("got date range %+v, want an error", feedback.ReportMetadata.DateRange)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			dateRange := feedback.ReportMetadata.DateRange
			if dateRange.Begin != tc.wantBegin || dateRange.End != tc.wantEnd {
				t.Errorf("got %d to %d, want %d to %d", dateRange.Begin, dateRange.End, tc.wantBegin, tc.wantEnd)
			}
			if feedback.ReportMetadata.ReportID != "1" {
				t.Errorf("got report_id %q, want \"1\"", feedback.ReportMetadata.ReportID)
			}
		})
	}
}
