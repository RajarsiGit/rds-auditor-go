package report

import (
	"fmt"
	"io"
	"text/tabwriter"

	"rds-auditor/internal/scan"
)

// writeTable writes findings to w as a tab-aligned human-readable table,
// followed by a one-line severity summary. Writes "No findings." instead
// when findings is empty.
func writeTable(w io.Writer, findings []scan.Finding) error {
	if len(findings) == 0 {
		_, err := fmt.Fprintln(w, "No findings.")
		return err
	}

	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "SEVERITY\tACCOUNT\tREGION\tTYPE\tRESOURCE\tCHECK\tMESSAGE")
	for _, f := range findings {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			f.Severity, f.Account, f.Region, f.ResourceType, f.ResourceID, f.CheckName, f.Message)
	}
	if err := tw.Flush(); err != nil {
		return err
	}

	s := Summarize(findings)
	_, err := fmt.Fprintf(w, "\n%d findings: %d critical, %d high, %d medium, %d low\n",
		s.Total, s.Critical, s.High, s.Medium, s.Low)
	return err
}
