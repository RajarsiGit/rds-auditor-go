package checks

import (
	"testing"

	"rds-auditor/internal/scan"
)

func TestCheckInstanceClass(t *testing.T) {
	instances := []scan.DBInstance{
		{Identifier: "db1", InstanceClass: "db.t3.micro"},
		{Identifier: "db2", InstanceClass: "db.r6g.xlarge"},
	}

	t.Run("empty allowed list disables the check", func(t *testing.T) {
		got := CheckInstanceClass(instances, nil)
		if len(got) != 0 {
			t.Fatalf("expected no findings, got %+v", got)
		}
	})

	t.Run("flags classes outside the allowed set", func(t *testing.T) {
		got := CheckInstanceClass(instances, []string{"db.t3.micro"})
		assertResourceIDs(t, got, []string{"db2"})
	})

	t.Run("no findings when all classes allowed", func(t *testing.T) {
		got := CheckInstanceClass(instances, []string{"db.t3.micro", "db.r6g.xlarge"})
		if len(got) != 0 {
			t.Fatalf("expected no findings, got %+v", got)
		}
	})
}
