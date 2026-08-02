package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Account describes one AWS account to scan: either via a named CLI
// profile, or by assuming a role from the process's default credentials.
type Account struct {
	// Name identifies the account in findings and log output.
	Name string `yaml:"name"`
	// Profile is a named profile from the local AWS config/credentials
	// files. Mutually exclusive with RoleARN.
	Profile string `yaml:"profile"`
	// RoleARN, if set, is assumed via STS from the default credential
	// chain. Mutually exclusive with Profile.
	RoleARN string `yaml:"role_arn"`
	// ExternalID is an optional STS external ID condition to pass when
	// assuming RoleARN.
	ExternalID string `yaml:"external_id"`
	// Regions to scan for this account. Falls back to
	// AccountsFile.DefaultRegions when empty.
	Regions []string `yaml:"regions"`
}

// AccountsFile is the schema for the optional --accounts-file YAML.
type AccountsFile struct {
	// DefaultRegions is used for any Account that doesn't set its own
	// Regions.
	DefaultRegions []string `yaml:"default_regions"`
	// Accounts is the list of AWS accounts to scan. Must be non-empty.
	Accounts []Account `yaml:"accounts"`
}

// LoadAccountsFile reads and validates an accounts YAML file, merging
// DefaultRegions into any account that doesn't specify its own Regions.
func LoadAccountsFile(path string) (*AccountsFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading accounts file: %w", err)
	}

	var af AccountsFile
	if err := yaml.Unmarshal(data, &af); err != nil {
		return nil, fmt.Errorf("parsing accounts file: %w", err)
	}

	if len(af.Accounts) == 0 {
		return nil, fmt.Errorf("accounts file %s defines no accounts", path)
	}

	for i, acc := range af.Accounts {
		if acc.Name == "" {
			return nil, fmt.Errorf("account at index %d is missing a name", i)
		}
		if acc.Profile == "" && acc.RoleARN == "" {
			return nil, fmt.Errorf("account %q must set either profile or role_arn", acc.Name)
		}
		if acc.Profile != "" && acc.RoleARN != "" {
			return nil, fmt.Errorf("account %q must set only one of profile or role_arn", acc.Name)
		}
		if len(acc.Regions) == 0 {
			af.Accounts[i].Regions = af.DefaultRegions
		}
		if len(af.Accounts[i].Regions) == 0 {
			return nil, fmt.Errorf("account %q has no regions (set account.regions or default_regions)", acc.Name)
		}
	}

	return &af, nil
}
