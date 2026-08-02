package checks

import (
	"testing"

	"rds-auditor/internal/scan"
)

func TestCheckRequiredTags(t *testing.T) {
	required := []string{"Environment", "Owner"}

	t.Run("empty required list disables the check", func(t *testing.T) {
		instances := []scan.DBInstance{{Identifier: "db1", Tags: map[string]string{}}}
		got := CheckRequiredTags(instances, nil)
		if len(got) != 0 {
			t.Fatalf("expected no findings, got %+v", got)
		}
	})

	t.Run("flags instance missing all required tags", func(t *testing.T) {
		instances := []scan.DBInstance{{Identifier: "db1", Tags: map[string]string{}}}
		got := CheckRequiredTags(instances, required)
		assertResourceIDs(t, got, []string{"db1"})
		if got[0].Details["missing_tags"] != "Environment,Owner" {
			t.Errorf("missing_tags = %q, want %q", got[0].Details["missing_tags"], "Environment,Owner")
		}
	})

	t.Run("flags instance missing one required tag", func(t *testing.T) {
		instances := []scan.DBInstance{{Identifier: "db1", Tags: map[string]string{"Environment": "prod"}}}
		got := CheckRequiredTags(instances, required)
		assertResourceIDs(t, got, []string{"db1"})
		if got[0].Details["missing_tags"] != "Owner" {
			t.Errorf("missing_tags = %q, want %q", got[0].Details["missing_tags"], "Owner")
		}
	})

	t.Run("no finding when all required tags present", func(t *testing.T) {
		instances := []scan.DBInstance{{Identifier: "db1", Tags: map[string]string{"Environment": "prod", "Owner": "team-a"}}}
		got := CheckRequiredTags(instances, required)
		if len(got) != 0 {
			t.Fatalf("expected no findings, got %+v", got)
		}
	})
}
