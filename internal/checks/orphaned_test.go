package checks

import (
	"testing"
	"time"

	"rds-auditor/internal/scan"
)

func TestCheckOrphanedSnapshots(t *testing.T) {
	instances := []scan.DBInstance{{Identifier: "live-db"}}

	t.Run("manual snapshot with a live source is not flagged", func(t *testing.T) {
		snapshots := []scan.DBSnapshot{
			{Identifier: "snap1", SourceInstanceID: "live-db", SnapshotType: "manual", CreateTime: time.Now()},
		}
		got := CheckOrphanedSnapshots(instances, snapshots)
		if len(got) != 0 {
			t.Fatalf("expected no findings, got %+v", got)
		}
	})

	t.Run("manual snapshot with a deleted source is flagged", func(t *testing.T) {
		snapshots := []scan.DBSnapshot{
			{Identifier: "snap-orphan", SourceInstanceID: "deleted-db", SnapshotType: "manual", CreateTime: time.Now()},
		}
		got := CheckOrphanedSnapshots(instances, snapshots)
		assertResourceIDs(t, got, []string{"snap-orphan"})
	})

	t.Run("automated snapshot with a deleted source is not flagged", func(t *testing.T) {
		snapshots := []scan.DBSnapshot{
			{Identifier: "snap-auto", SourceInstanceID: "deleted-db", SnapshotType: "automated", CreateTime: time.Now()},
		}
		got := CheckOrphanedSnapshots(instances, snapshots)
		if len(got) != 0 {
			t.Fatalf("expected no findings, got %+v", got)
		}
	})
}
