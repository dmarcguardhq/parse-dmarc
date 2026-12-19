package parser

import (
	"strings"
	"testing"
)

const rfc9990Report = `<?xml version="1.0" encoding="UTF-8"?>
<feedback xmlns="urn:ietf:params:xml:ns:dmarc-2.0">
  <version>1.0</version>
  <report_metadata>
    <org_name>Mail.Receiver.example</org_name>
    <email>dmarc-reports@mail.receiver.example</email>
    <report_id> 3v98abbp8ya9n3va8yr8oa3ya </report_id>
    <date_range><begin>1763337600</begin><end>1763424000</end></date_range>
    <generator>Example DMARC Aggregate Reporter v1.2</generator>
  </report_metadata>
  <policy_published>
    <domain>Example.COM</domain>
    <p>quarantine</p><sp>none</sp><np>reject</np>
    <adkim>r</adkim><aspf>r</aspf>
    <discovery_method>treewalk</discovery_method>
    <testing>n</testing>
  </policy_published>
  <record>
    <row>
      <source_ip>192.0.2.123</source_ip>
      <count>123</count>
      <policy_evaluated>
        <disposition>Pass</disposition><dkim>PASS</dkim><spf>fail</spf>
        <reason><type>local_policy</type><comment>allowlisted</comment></reason>
      </policy_evaluated>
    </row>
    <identifiers><header_from>Example.com</header_from></identifiers>
    <auth_results>
      <dkim><domain>example.com</domain><selector>abc123</selector><result>pass</result></dkim>
      <spf><domain>Bounce.Example.org</domain><scope>mfrom</scope><result>fail</result><human_result>no match</human_result></spf>
    </auth_results>
  </record>
</feedback>`

func TestParseRFC9990Report(t *testing.T) {
	f, err := ParseReport([]byte(rfc9990Report))
	if err != nil {
		t.Fatal(err)
	}
	if f.ReportMetadata.ReportID != "3v98abbp8ya9n3va8yr8oa3ya" || f.ReportMetadata.Generator == "" {
		t.Errorf("metadata: %+v", f.ReportMetadata)
	}
	pp := f.PolicyPublished
	if pp.Domain != "example.com" || pp.NP != "reject" || pp.DiscoveryMethod != "treewalk" || pp.Testing != "n" {
		t.Errorf("policy: %+v", pp)
	}
	rec := f.Records[0]
	if pe := rec.Row.PolicyEvaluated; pe.Disposition != "pass" || pe.DKIM != "pass" || pe.Reason[0].Type != "local_policy" {
		t.Errorf("policy evaluated not normalized: %+v", pe)
	}
	if rec.Identifiers.HeaderFrom != "example.com" {
		t.Errorf("header_from = %q", rec.Identifiers.HeaderFrom)
	}
	if rec.Identifiers.EnvelopeFrom != "" {
		t.Errorf("envelope_from = %q", rec.Identifiers.EnvelopeFrom)
	}
	if rec.AuthResults.SPF[0].HumanResult != "no match" {
		t.Errorf("SPF human_result = %q", rec.AuthResults.SPF[0].HumanResult)
	}
	if f.GetDMARCCompliantCount() != 123 {
		t.Errorf("compliant = %d, want 123 (upper-case PASS)", f.GetDMARCCompliantCount())
	}
}

func TestParseDMARCEnvelopeFrom(t *testing.T) {
	for _, tc := range []struct{ name, element, want string }{
		{"null reverse path", "<envelope_from/>", ""},
		{"reported sender", "<envelope_from>Sender.Example</envelope_from>", "sender.example"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := strings.Replace(rfc9990Report, "</identifiers>", tc.element+"</identifiers>", 1)
			doc = strings.Replace(doc, "<scope>mfrom</scope>", "<scope>helo</scope>", 1)
			f, err := ParseReport([]byte(doc))
			if err != nil {
				t.Fatal(err)
			}
			got := f.Records[0].Identifiers.EnvelopeFrom
			if got != tc.want {
				t.Errorf("envelope_from = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestParseDMARCReportID(t *testing.T) {
	doc := strings.Replace(rfc9990Report, "3v98abbp8ya9n3va8yr8oa3ya", "&lt;report@example.org&gt;", 1)
	f, err := ParseReport([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	got := f.ReportMetadata.ReportID
	if got != "<report@example.org>" {
		t.Errorf("report_id = %q", got)
	}
}

func TestParseDMARCOrgFromEmail(t *testing.T) {
	doc := strings.Replace(rfc9990Report, "<org_name>Mail.Receiver.example</org_name>", "", 1)
	f, err := ParseReport([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	if f.ReportMetadata.OrgName != "mail.receiver.example" {
		t.Errorf("org_name = %q", f.ReportMetadata.OrgName)
	}
}
