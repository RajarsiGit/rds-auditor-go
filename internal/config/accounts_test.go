package config

import (
	"os"
	"path/filepath"
	"testing"
)

// writeTempFile writes content to a temp accounts.yaml and returns its
// path, so LoadAccountsFile can be tested against a real file on disk.
func writeTempFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "accounts.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing temp file: %v", err)
	}
	return path
}

func TestLoadAccountsFileMergesDefaultRegions(t *testing.T) {
	path := writeTempFile(t, `
default_regions: [us-east-1]
accounts:
  - name: prod
    profile: prod-profile
  - name: staging
    role_arn: arn:aws:iam::123456789012:role/AuditRole
    regions: [us-west-2]
`)

	af, err := LoadAccountsFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(af.Accounts) != 2 {
		t.Fatalf("got %d accounts, want 2", len(af.Accounts))
	}
	if got := af.Accounts[0].Regions; len(got) != 1 || got[0] != "us-east-1" {
		t.Errorf("prod regions = %v, want [us-east-1] (inherited from default_regions)", got)
	}
	if got := af.Accounts[1].Regions; len(got) != 1 || got[0] != "us-west-2" {
		t.Errorf("staging regions = %v, want [us-west-2] (own regions, not overridden)", got)
	}
}

func TestLoadAccountsFileRejectsMissingCreds(t *testing.T) {
	path := writeTempFile(t, `
default_regions: [us-east-1]
accounts:
  - name: bad
`)
	if _, err := LoadAccountsFile(path); err == nil {
		t.Fatal("expected error for account with neither profile nor role_arn")
	}
}

func TestLoadAccountsFileRejectsBothCreds(t *testing.T) {
	path := writeTempFile(t, `
default_regions: [us-east-1]
accounts:
  - name: bad
    profile: p
    role_arn: arn:aws:iam::123456789012:role/AuditRole
`)
	if _, err := LoadAccountsFile(path); err == nil {
		t.Fatal("expected error for account with both profile and role_arn")
	}
}

func TestLoadAccountsFileRejectsNoRegions(t *testing.T) {
	path := writeTempFile(t, `
accounts:
  - name: bad
    profile: p
`)
	if _, err := LoadAccountsFile(path); err == nil {
		t.Fatal("expected error for account with no regions and no default_regions")
	}
}

func TestLoadAccountsFileRejectsEmptyAccountList(t *testing.T) {
	path := writeTempFile(t, `default_regions: [us-east-1]`)
	if _, err := LoadAccountsFile(path); err == nil {
		t.Fatal("expected error for accounts file with no accounts")
	}
}
