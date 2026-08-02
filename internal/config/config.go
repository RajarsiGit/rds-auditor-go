// Package config parses CLI flags and the optional accounts YAML file into
// a validated Flags struct used by main to build scan targets.
package config

import (
	"flag"
	"fmt"
	"strings"
	"time"

	"rds-auditor/internal/scan"
)

// OutputFormat selects how findings are rendered.
type OutputFormat string

const (
	// OutputTable renders a human-readable table to the output writer.
	OutputTable OutputFormat = "table"
	// OutputJSON renders findings as a single indented JSON object.
	OutputJSON OutputFormat = "json"
	// OutputCSV renders findings as a CSV with a header row.
	OutputCSV OutputFormat = "csv"
)

// Flags holds all parsed and validated CLI configuration.
type Flags struct {
	// AccountsFile is the path to the optional --accounts-file YAML. Empty
	// means "no accounts file" -- scan the default credential chain
	// against Regions instead.
	AccountsFile string
	// Regions is the set of AWS regions to scan when AccountsFile is not
	// set.
	Regions []string
	// MaxSnapshotAge is the snapshot-age check's staleness threshold.
	MaxSnapshotAge time.Duration
	// AllowedInstanceClasses is the instance-class check's allow-list; the
	// check is disabled when empty.
	AllowedInstanceClasses []string
	// RequiredTags is the missing-tags check's required key set; the check
	// is disabled when empty.
	RequiredTags []string
	// SkipOrphanCheck disables the orphaned-snapshot check when true.
	SkipOrphanCheck bool
	// Output selects the report renderer (table, json, or csv).
	Output OutputFormat
	// OutputFile, if set, is written to instead of stdout.
	OutputFile string
	// FailOn is the minimum severity that causes a non-zero exit code.
	FailOn scan.Severity
	// Concurrency bounds how many account/region targets are scanned in
	// parallel.
	Concurrency int
	// Timeout bounds the overall scan duration.
	Timeout time.Duration
}

// splitCSV splits a comma-separated flag value into trimmed, non-empty
// parts. An empty input yields a nil slice.
func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Parse parses args (typically os.Args[1:]) into a validated Flags.
func Parse(args []string) (*Flags, error) {
	fs := flag.NewFlagSet("rds-auditor", flag.ContinueOnError)

	accountsFile := fs.String("accounts-file", "", "path to a YAML file listing accounts to scan (profile or role_arn per account); if omitted, scans the default credential chain against --regions")
	regions := fs.String("regions", "", "comma-separated AWS regions to scan when --accounts-file is not set (e.g. us-east-1,us-west-2)")
	maxSnapshotAge := fs.Duration("max-snapshot-age", 168*time.Hour, "flag instances whose newest snapshot is older than this")
	allowedClasses := fs.String("allowed-instance-classes", "", "comma-separated allowed DB instance classes; empty disables the check")
	requiredTags := fs.String("required-tags", "", "comma-separated required tag keys; empty disables the check")
	skipOrphanCheck := fs.Bool("skip-orphan-check", false, "disable the orphaned-snapshot check")
	output := fs.String("output", "table", "output format: table, json, or csv")
	outputFile := fs.String("output-file", "", "write output to this file instead of stdout")
	failOn := fs.String("fail-on", "none", "exit non-zero if any finding meets/exceeds this severity: none, low, medium, high, critical")
	concurrency := fs.Int("concurrency", 10, "max concurrent account/region scans")
	timeout := fs.Duration("timeout", 5*time.Minute, "overall scan timeout")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	f := &Flags{
		AccountsFile:           *accountsFile,
		Regions:                splitCSV(*regions),
		MaxSnapshotAge:         *maxSnapshotAge,
		AllowedInstanceClasses: splitCSV(*allowedClasses),
		RequiredTags:           splitCSV(*requiredTags),
		SkipOrphanCheck:        *skipOrphanCheck,
		Output:                 OutputFormat(*output),
		OutputFile:             *outputFile,
		Concurrency:            *concurrency,
		Timeout:                *timeout,
	}

	switch f.Output {
	case OutputTable, OutputJSON, OutputCSV:
	default:
		return nil, fmt.Errorf("invalid --output %q: must be table, json, or csv", *output)
	}

	switch scan.Severity(*failOn) {
	case "none", scan.SeverityLow, scan.SeverityMedium, scan.SeverityHigh, scan.SeverityCritical:
		f.FailOn = scan.Severity(*failOn)
	default:
		return nil, fmt.Errorf("invalid --fail-on %q: must be none, low, medium, high, or critical", *failOn)
	}

	if f.AccountsFile == "" && len(f.Regions) == 0 {
		return nil, fmt.Errorf("either --accounts-file or --regions must be set")
	}

	if f.Concurrency < 1 {
		return nil, fmt.Errorf("--concurrency must be at least 1")
	}

	if f.MaxSnapshotAge <= 0 {
		return nil, fmt.Errorf("--max-snapshot-age must be positive")
	}

	return f, nil
}

// ResolveTargets expands Flags into the concrete list of account/region
// scan targets: either from the accounts file, or a single implicit
// "default" account (using the default credential chain) across
// f.Regions.
func ResolveTargets(f *Flags) ([]scan.ScanTarget, error) {
	if f.AccountsFile == "" {
		targets := make([]scan.ScanTarget, 0, len(f.Regions))
		for _, region := range f.Regions {
			targets = append(targets, scan.ScanTarget{
				Account: "default",
				Region:  region,
			})
		}
		return targets, nil
	}

	af, err := LoadAccountsFile(f.AccountsFile)
	if err != nil {
		return nil, err
	}

	var targets []scan.ScanTarget
	for _, acc := range af.Accounts {
		for _, region := range acc.Regions {
			targets = append(targets, scan.ScanTarget{
				Account:    acc.Name,
				Region:     region,
				Profile:    acc.Profile,
				RoleARN:    acc.RoleARN,
				ExternalID: acc.ExternalID,
			})
		}
	}
	return targets, nil
}
