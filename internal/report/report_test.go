package report

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"

	"rds-auditor/internal/scan"
)

// sampleFindings returns a fixed two-finding fixture (one high, one low)
// reused across this file's renderer and summary tests.
func sampleFindings() []scan.Finding {
	return []scan.Finding{
		{Account: "prod", Region: "us-east-1", ResourceType: "db-instance", ResourceID: "db1", CheckName: "snapshot-age", Severity: scan.SeverityHigh, Message: "stale snapshot"},
		{Account: "prod", Region: "us-east-1", ResourceType: "db-instance", ResourceID: "db2", CheckName: "missing-tags", Severity: scan.SeverityLow, Message: "missing tags", Details: map[string]string{"missing_tags": "Owner"}},
	}
}

func TestSummarize(t *testing.T) {
	s := Summarize(sampleFindings())
	if s.Total != 2 || s.High != 1 || s.Low != 1 {
		t.Fatalf("got %+v", s)
	}
}

func TestMaxSeverityMeets(t *testing.T) {
	findings := sampleFindings()

	if MaxSeverityMeets(findings, "none") {
		t.Error("none threshold should never trigger")
	}
	if !MaxSeverityMeets(findings, scan.SeverityMedium) {
		t.Error("expected medium threshold to trigger (a high finding is present)")
	}
	if MaxSeverityMeets(findings, scan.SeverityCritical) {
		t.Error("critical threshold should not trigger (max present is high)")
	}
}

func TestWriteTableEmpty(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, FormatTable, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(buf.String(), "No findings.") {
		t.Errorf("expected 'No findings.', got %q", buf.String())
	}
}

func TestWriteTableNonEmpty(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, FormatTable, sampleFindings()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "db1") || !strings.Contains(out, "db2") {
		t.Errorf("expected both resources in table output, got %q", out)
	}
	if !strings.Contains(out, "2 findings") {
		t.Errorf("expected summary line, got %q", out)
	}
}

func TestWriteJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, FormatJSON, sampleFindings()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var parsed jsonReport
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if len(parsed.Findings) != 2 {
		t.Fatalf("got %d findings, want 2", len(parsed.Findings))
	}
	if parsed.Summary.Total != 2 {
		t.Errorf("Summary.Total = %d, want 2", parsed.Summary.Total)
	}
}

func TestWriteCSV(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, FormatCSV, sampleFindings()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatalf("output is not valid CSV: %v", err)
	}
	if len(rows) != 3 { // header + 2 findings
		t.Fatalf("got %d rows, want 3 (1 header + 2 findings)", len(rows))
	}
	if rows[0][0] != "severity" {
		t.Errorf("header[0] = %q, want severity", rows[0][0])
	}
	if rows[2][7] != "missing_tags=Owner" {
		t.Errorf("details column = %q, want missing_tags=Owner", rows[2][7])
	}
}

func TestWriteUnknownFormat(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, Format("xml"), nil); err == nil {
		t.Fatal("expected error for unknown format")
	}
}
