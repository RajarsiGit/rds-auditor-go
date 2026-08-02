package report

import (
	"encoding/csv"
	"fmt"
	"io"
	"sort"
	"strings"

	"rds-auditor/internal/scan"
)

// writeCSV writes findings to w as CSV with a header row, flattening each
// finding's Details map into a single "key=value;key=value" column.
func writeCSV(w io.Writer, findings []scan.Finding) error {
	cw := csv.NewWriter(w)
	header := []string{"severity", "account", "region", "resource_type", "resource_id", "check_name", "message", "details"}
	if err := cw.Write(header); err != nil {
		return err
	}
	for _, f := range findings {
		row := []string{
			string(f.Severity), f.Account, f.Region, f.ResourceType, f.ResourceID, f.CheckName, f.Message, flattenDetails(f.Details),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// flattenDetails renders details as "key=value" pairs joined by ";", with
// keys sorted for deterministic output. Returns "" for an empty map.
func flattenDetails(details map[string]string) string {
	if len(details) == 0 {
		return ""
	}
	keys := make([]string, 0, len(details))
	for k := range details {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%s", k, details[k]))
	}
	return strings.Join(parts, ";")
}
