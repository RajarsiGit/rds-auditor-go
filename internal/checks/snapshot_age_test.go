package checks

import (
	"testing"
	"time"

	"rds-auditor/internal/scan"
)

func TestCheckSnapshotAge(t *testing.T) {
	now := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	maxAge := 7 * 24 * time.Hour

	tests := []struct {
		name      string
		instances []scan.DBInstance
		snapshots []scan.DBSnapshot
		wantIDs   []string
	}{
		{
			name:      "no snapshot at all",
			instances: []scan.DBInstance{{Identifier: "db1"}},
			snapshots: nil,
			wantIDs:   []string{"db1"},
		},
		{
			name:      "recent snapshot within threshold",
			instances: []scan.DBInstance{{Identifier: "db1"}},
			snapshots: []scan.DBSnapshot{{SourceInstanceID: "db1", CreateTime: now.Add(-24 * time.Hour)}},
			wantIDs:   nil,
		},
		{
			name:      "snapshot exactly at boundary is not flagged",
			instances: []scan.DBInstance{{Identifier: "db1"}},
			snapshots: []scan.DBSnapshot{{SourceInstanceID: "db1", CreateTime: now.Add(-maxAge)}},
			wantIDs:   nil,
		},
		{
			name:      "snapshot older than threshold flagged",
			instances: []scan.DBInstance{{Identifier: "db1"}},
			snapshots: []scan.DBSnapshot{{SourceInstanceID: "db1", CreateTime: now.Add(-8 * 24 * time.Hour)}},
			wantIDs:   []string{"db1"},
		},
		{
			name:      "uses latest of multiple snapshots",
			instances: []scan.DBInstance{{Identifier: "db1"}},
			snapshots: []scan.DBSnapshot{
				{SourceInstanceID: "db1", CreateTime: now.Add(-30 * 24 * time.Hour)},
				{SourceInstanceID: "db1", CreateTime: now.Add(-1 * time.Hour)},
			},
			wantIDs: nil,
		},
		{
			name: "only flags the stale instance among several",
			instances: []scan.DBInstance{
				{Identifier: "fresh"},
				{Identifier: "stale"},
			},
			snapshots: []scan.DBSnapshot{
				{SourceInstanceID: "fresh", CreateTime: now.Add(-1 * time.Hour)},
				{SourceInstanceID: "stale", CreateTime: now.Add(-30 * 24 * time.Hour)},
			},
			wantIDs: []string{"stale"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CheckSnapshotAge(tt.instances, tt.snapshots, maxAge, now)
			assertResourceIDs(t, got, tt.wantIDs)
		})
	}
}

// assertResourceIDs fails the test unless findings' ResourceIDs match want,
// in order. Shared by every table-driven test in this package.
func assertResourceIDs(t *testing.T, findings []scan.Finding, want []string) {
	t.Helper()
	if len(findings) != len(want) {
		t.Fatalf("got %d findings, want %d: %+v", len(findings), len(want), findings)
	}
	for i, f := range findings {
		if f.ResourceID != want[i] {
			t.Errorf("finding[%d].ResourceID = %q, want %q", i, f.ResourceID, want[i])
		}
	}
}
