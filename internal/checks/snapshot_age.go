package checks

import (
	"fmt"
	"time"

	"rds-auditor/internal/scan"
)

// CheckSnapshotAge flags instances whose most recent snapshot (of either
// type) is older than maxAge, or that have no snapshot at all. now is
// passed explicitly so the check is deterministic in tests.
func CheckSnapshotAge(instances []scan.DBInstance, snapshots []scan.DBSnapshot, maxAge time.Duration, now time.Time) []scan.Finding {
	latest := make(map[string]time.Time, len(instances))
	for _, snap := range snapshots {
		if snap.SourceInstanceID == "" {
			continue
		}
		if t, ok := latest[snap.SourceInstanceID]; !ok || snap.CreateTime.After(t) {
			latest[snap.SourceInstanceID] = snap.CreateTime
		}
	}

	var findings []scan.Finding
	for _, inst := range instances {
		t, ok := latest[inst.Identifier]
		if !ok {
			findings = append(findings, scan.Finding{
				ResourceType: "db-instance",
				ResourceID:   inst.Identifier,
				CheckName:    "snapshot-age",
				Severity:     scan.SeverityCritical,
				Message:      "no snapshot found for instance",
				Details: map[string]string{
					"max_age": maxAge.String(),
				},
			})
			continue
		}

		age := now.Sub(t)
		if age > maxAge {
			findings = append(findings, scan.Finding{
				ResourceType: "db-instance",
				ResourceID:   inst.Identifier,
				CheckName:    "snapshot-age",
				Severity:     scan.SeverityHigh,
				Message:      fmt.Sprintf("latest snapshot is %s old, exceeds max age %s", age.Round(time.Minute), maxAge),
				Details: map[string]string{
					"latest_snapshot_time": t.Format(time.RFC3339),
					"age":                  age.String(),
					"max_age":              maxAge.String(),
				},
			})
		}
	}
	return findings
}
