package config

import (
	"testing"
	"time"
)

func TestParseDefaults(t *testing.T) {
	f, err := Parse([]string{"--regions", "us-east-1,us-west-2"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(f.Regions) != 2 || f.Regions[0] != "us-east-1" || f.Regions[1] != "us-west-2" {
		t.Errorf("Regions = %v", f.Regions)
	}
	if f.Output != OutputTable {
		t.Errorf("Output = %v, want table", f.Output)
	}
	if f.MaxSnapshotAge != 168*time.Hour {
		t.Errorf("MaxSnapshotAge = %v, want 168h", f.MaxSnapshotAge)
	}
	if f.Concurrency != 10 {
		t.Errorf("Concurrency = %v, want 10", f.Concurrency)
	}
}

func TestParseRequiresRegionsOrAccountsFile(t *testing.T) {
	_, err := Parse([]string{})
	if err == nil {
		t.Fatal("expected error when neither --regions nor --accounts-file is set")
	}
}

func TestParseInvalidOutput(t *testing.T) {
	_, err := Parse([]string{"--regions", "us-east-1", "--output", "xml"})
	if err == nil {
		t.Fatal("expected error for invalid --output")
	}
}

func TestParseInvalidFailOn(t *testing.T) {
	_, err := Parse([]string{"--regions", "us-east-1", "--fail-on", "extreme"})
	if err == nil {
		t.Fatal("expected error for invalid --fail-on")
	}
}

func TestParseCommaListTrimsAndDropsEmpty(t *testing.T) {
	f, err := Parse([]string{"--regions", "us-east-1", "--required-tags", " Environment ,,Owner"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"Environment", "Owner"}
	if len(f.RequiredTags) != len(want) {
		t.Fatalf("RequiredTags = %v, want %v", f.RequiredTags, want)
	}
	for i := range want {
		if f.RequiredTags[i] != want[i] {
			t.Errorf("RequiredTags[%d] = %q, want %q", i, f.RequiredTags[i], want[i])
		}
	}
}

func TestResolveTargetsDefaultAccount(t *testing.T) {
	f, err := Parse([]string{"--regions", "us-east-1,us-west-2"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	targets, err := ResolveTargets(f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(targets) != 2 {
		t.Fatalf("got %d targets, want 2", len(targets))
	}
	for _, tgt := range targets {
		if tgt.Account != "default" {
			t.Errorf("Account = %q, want default", tgt.Account)
		}
	}
}
