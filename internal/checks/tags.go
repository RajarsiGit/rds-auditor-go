package checks

import (
	"sort"
	"strings"

	"rds-auditor/internal/scan"
)

// CheckRequiredTags flags instances missing one or more of the required
// tag keys. An empty required set disables the check.
func CheckRequiredTags(instances []scan.DBInstance, required []string) []scan.Finding {
	if len(required) == 0 {
		return nil
	}

	var findings []scan.Finding
	for _, inst := range instances {
		var missing []string
		for _, key := range required {
			if _, ok := inst.Tags[key]; !ok {
				missing = append(missing, key)
			}
		}
		if len(missing) == 0 {
			continue
		}
		sort.Strings(missing)
		findings = append(findings, scan.Finding{
			ResourceType: "db-instance",
			ResourceID:   inst.Identifier,
			CheckName:    "missing-tags",
			Severity:     scan.SeverityLow,
			Message:      "missing required tag(s): " + strings.Join(missing, ", "),
			Details: map[string]string{
				"missing_tags": strings.Join(missing, ","),
			},
		})
	}
	return findings
}
