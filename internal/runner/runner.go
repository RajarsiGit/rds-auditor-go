// Package runner orchestrates concurrent account/region scans: it builds
// AWS clients, fetches RDS data, and applies checks. It is kept separate
// from internal/scan (which only holds shared data types) to avoid an
// import cycle, since it depends on both internal/awsutil and
// internal/rdsclient.
package runner

import (
	"context"
	"sync"

	"github.com/aws/aws-sdk-go-v2/service/rds"

	"rds-auditor/internal/awsutil"
	"rds-auditor/internal/rdsclient"
	"rds-auditor/internal/scan"
)

// CheckFunc runs one audit check over a target's fetched data and returns
// findings with Account/Region left unset; Run fills those in.
type CheckFunc func(scan.RegionData) []scan.Finding

// Run fans out over targets with at most concurrency workers in flight,
// fetching each target's RDS data and applying checks. A single target's
// failure (bad credentials, network error, etc.) is captured as an
// Outcome.Err and does not abort the rest of the scan.
func Run(ctx context.Context, targets []scan.ScanTarget, concurrency int, checks []CheckFunc) []scan.Outcome {
	if concurrency < 1 {
		concurrency = 1
	}

	targetCh := make(chan scan.ScanTarget)
	resultCh := make(chan scan.Outcome, len(targets))

	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for target := range targetCh {
				resultCh <- scanOne(ctx, target, checks)
			}
		}()
	}

	go func() {
		defer close(targetCh)
		for _, t := range targets {
			select {
			case targetCh <- t:
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	outcomes := make([]scan.Outcome, 0, len(targets))
	for o := range resultCh {
		outcomes = append(outcomes, o)
	}
	return outcomes
}

// scanOne builds credentials for target, fetches its RDS data, and runs
// checks against it, stamping each resulting finding with target's
// Account/Region.
func scanOne(ctx context.Context, target scan.ScanTarget, checks []CheckFunc) scan.Outcome {
	cfg, err := awsutil.ConfigForTarget(ctx, target)
	if err != nil {
		return scan.Outcome{Target: target, Err: err}
	}

	client := rds.NewFromConfig(cfg)
	data, err := rdsclient.Fetch(ctx, client)
	if err != nil {
		return scan.Outcome{Target: target, Err: err}
	}

	var findings []scan.Finding
	for _, check := range checks {
		for _, f := range check(data) {
			f.Account = target.Account
			f.Region = target.Region
			findings = append(findings, f)
		}
	}
	return scan.Outcome{Target: target, Findings: findings}
}
