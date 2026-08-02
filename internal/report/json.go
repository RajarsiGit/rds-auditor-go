package report

import (
	"encoding/json"
	"io"
	"time"

	"rds-auditor/internal/scan"
)

// jsonReport is the top-level shape written by writeJSON: a timestamp, a
// severity summary, and the raw findings.
type jsonReport struct {
	// GeneratedAt is when the report was rendered, in UTC.
	GeneratedAt time.Time `json:"generated_at"`
	// Summary is the severity tally over Findings.
	Summary Summary `json:"summary"`
	// Findings is the full list of findings from the scan.
	Findings []scan.Finding `json:"findings"`
}

// writeJSON marshals findings as an indented jsonReport to w.
func writeJSON(w io.Writer, findings []scan.Finding) error {
	report := jsonReport{
		GeneratedAt: time.Now().UTC(),
		Summary:     Summarize(findings),
		Findings:    findings,
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(report)
}
