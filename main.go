// Command rds-auditor audits an RDS fleet across one or more AWS
// accounts/regions for stale snapshots, disallowed instance classes,
// missing required tags, and orphaned manual snapshots.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"rds-auditor/internal/checks"
	"rds-auditor/internal/config"
	"rds-auditor/internal/report"
	"rds-auditor/internal/runner"
	"rds-auditor/internal/scan"
)

// Exit codes:
//
//	0 - clean scan, no gating findings
//	1 - scan completed but findings met/exceeded --fail-on
//	2 - one or more account/region scans failed, or invalid usage
const (
	exitOK          = 0
	exitFindings    = 1
	exitScanFailure = 2
)

func main() {
	os.Exit(run(os.Args[1:]))
}

// run parses args, resolves scan targets, runs the audit, renders the
// report, and returns the process exit code (see exitOK/exitFindings/
// exitScanFailure above). Kept separate from main so it's testable without
// calling os.Exit.
func run(args []string) int {
	f, err := config.Parse(args)
	if err != nil {
		if err == flag.ErrHelp {
			return exitOK
		}
		fmt.Fprintln(os.Stderr, "error:", err)
		return exitScanFailure
	}

	targets, err := config.ResolveTargets(f)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return exitScanFailure
	}

	ctx, cancel := context.WithTimeout(context.Background(), f.Timeout)
	defer cancel()

	outcomes := runner.Run(ctx, targets, f.Concurrency, buildChecks(f))

	var findings []scan.Finding
	var scanErrs []error
	for _, o := range outcomes {
		if o.Err != nil {
			scanErrs = append(scanErrs, fmt.Errorf("%s/%s: %w", o.Target.Account, o.Target.Region, o.Err))
			continue
		}
		findings = append(findings, o.Findings...)
	}

	out := os.Stdout
	if f.OutputFile != "" {
		file, err := os.Create(f.OutputFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error: creating output file:", err)
			return exitScanFailure
		}
		defer file.Close()
		if err := report.Write(file, report.Format(f.Output), findings); err != nil {
			fmt.Fprintln(os.Stderr, "error: writing report:", err)
			return exitScanFailure
		}
	} else {
		if err := report.Write(out, report.Format(f.Output), findings); err != nil {
			fmt.Fprintln(os.Stderr, "error: writing report:", err)
			return exitScanFailure
		}
	}

	for _, e := range scanErrs {
		fmt.Fprintln(os.Stderr, "scan error:", e)
	}

	if len(scanErrs) > 0 {
		return exitScanFailure
	}
	if report.MaxSeverityMeets(findings, f.FailOn) {
		return exitFindings
	}
	return exitOK
}

// buildChecks assembles the list of checks to run for this invocation,
// binding each one to its relevant flags (and a shared "now" so
// snapshot-age evaluation is consistent across every target in the scan).
// The orphaned-snapshot check is omitted entirely when
// f.SkipOrphanCheck is set.
func buildChecks(f *config.Flags) []runner.CheckFunc {
	now := time.Now()
	checkFuncs := []runner.CheckFunc{
		func(d scan.RegionData) []scan.Finding {
			return checks.CheckSnapshotAge(d.Instances, d.Snapshots, f.MaxSnapshotAge, now)
		},
		func(d scan.RegionData) []scan.Finding {
			return checks.CheckInstanceClass(d.Instances, f.AllowedInstanceClasses)
		},
		func(d scan.RegionData) []scan.Finding {
			return checks.CheckRequiredTags(d.Instances, f.RequiredTags)
		},
	}
	if !f.SkipOrphanCheck {
		checkFuncs = append(checkFuncs, func(d scan.RegionData) []scan.Finding {
			return checks.CheckOrphanedSnapshots(d.Instances, d.Snapshots)
		})
	}
	return checkFuncs
}
