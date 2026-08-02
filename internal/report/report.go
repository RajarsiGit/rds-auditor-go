// Package report renders findings as a human table, JSON, or CSV, and
// computes the severity summary used for exit-code gating.
package report

import (
	"fmt"
	"io"

	"rds-auditor/internal/scan"
)

// Format selects the output renderer.
type Format string

const (
	// FormatTable renders a human-readable table via text/tabwriter.
	FormatTable Format = "table"
	// FormatJSON renders a single indented JSON object.
	FormatJSON Format = "json"
	// FormatCSV renders a CSV with a header row.
	FormatCSV Format = "csv"
)

// Summary counts findings by severity.
type Summary struct {
	// Low is the count of SeverityLow findings.
	Low int `json:"low"`
	// Medium is the count of SeverityMedium findings.
	Medium int `json:"medium"`
	// High is the count of SeverityHigh findings.
	High int `json:"high"`
	// Critical is the count of SeverityCritical findings.
	Critical int `json:"critical"`
	// Total is the count of all findings, across every severity.
	Total int `json:"total"`
}

// Summarize tallies findings by severity.
func Summarize(findings []scan.Finding) Summary {
	var s Summary
	for _, f := range findings {
		switch f.Severity {
		case scan.SeverityLow:
			s.Low++
		case scan.SeverityMedium:
			s.Medium++
		case scan.SeverityHigh:
			s.High++
		case scan.SeverityCritical:
			s.Critical++
		}
		s.Total++
	}
	return s
}

// MaxSeverityMeets reports whether any finding's severity meets or exceeds
// threshold. A threshold of "none" (or any unrecognized value) never
// triggers.
func MaxSeverityMeets(findings []scan.Finding, threshold scan.Severity) bool {
	thresholdOrdinal := threshold.Ordinal()
	if thresholdOrdinal == 0 {
		return false
	}
	for _, f := range findings {
		if f.Severity.Ordinal() >= thresholdOrdinal {
			return true
		}
	}
	return false
}

// Write renders findings to w in the given format.
func Write(w io.Writer, format Format, findings []scan.Finding) error {
	switch format {
	case FormatTable:
		return writeTable(w, findings)
	case FormatJSON:
		return writeJSON(w, findings)
	case FormatCSV:
		return writeCSV(w, findings)
	default:
		return fmt.Errorf("unknown output format %q", format)
	}
}
