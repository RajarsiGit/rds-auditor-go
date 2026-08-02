package checks

import (
	"rds-auditor/internal/scan"
)

// CheckOrphanedSnapshots flags manual snapshots whose source instance no
// longer exists in the current instance set. Automated snapshots are
// excluded since they're always tied to a live instance's backup retention
// and are cleaned up automatically by RDS.
func CheckOrphanedSnapshots(instances []scan.DBInstance, snapshots []scan.DBSnapshot) []scan.Finding {
	live := make(map[string]struct{}, len(instances))
	for _, inst := range instances {
		live[inst.Identifier] = struct{}{}
	}

	var findings []scan.Finding
	for _, snap := range snapshots {
		if snap.SnapshotType != "manual" {
			continue
		}
		if _, ok := live[snap.SourceInstanceID]; ok {
			continue
		}
		findings = append(findings, scan.Finding{
			ResourceType: "db-snapshot",
			ResourceID:   snap.Identifier,
			CheckName:    "orphaned-snapshot",
			Severity:     scan.SeverityLow,
			Message:      "manual snapshot's source instance no longer exists",
			Details: map[string]string{
				"source_instance_id": snap.SourceInstanceID,
				"create_time":        snap.CreateTime.Format("2006-01-02T15:04:05Z07:00"),
			},
		})
	}
	return findings
}
