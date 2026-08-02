package checks

import (
	"fmt"

	"rds-auditor/internal/scan"
)

// CheckInstanceClass flags instances whose InstanceClass is not in the
// allowed set. An empty allowed set disables the check (returns no
// findings), since it means the caller didn't opt in.
func CheckInstanceClass(instances []scan.DBInstance, allowed []string) []scan.Finding {
	if len(allowed) == 0 {
		return nil
	}
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, c := range allowed {
		allowedSet[c] = struct{}{}
	}

	var findings []scan.Finding
	for _, inst := range instances {
		if _, ok := allowedSet[inst.InstanceClass]; ok {
			continue
		}
		findings = append(findings, scan.Finding{
			ResourceType: "db-instance",
			ResourceID:   inst.Identifier,
			CheckName:    "instance-class",
			Severity:     scan.SeverityMedium,
			Message:      fmt.Sprintf("instance class %q is not in the allowed list", inst.InstanceClass),
			Details: map[string]string{
				"instance_class": inst.InstanceClass,
			},
		})
	}
	return findings
}
