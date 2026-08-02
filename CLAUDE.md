# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

`rds-auditor` is a single-binary Go CLI that audits an RDS fleet across one
or more AWS accounts/regions for stale snapshots, disallowed instance
classes, missing required tags, and orphaned manual snapshots. It's a Go
rewrite of an earlier shell-script auditor, built on AWS SDK for Go v2, with
goroutine-based concurrency across accounts/regions instead of sequential
bash loops. See `README.md` for full user-facing docs (flags, accounts-file
schema, output formats, exit codes, IAM permissions).

## Commands

Go is not necessarily on `PATH` in every shell on this machine — if `go`
isn't found, use the full path `/c/Program Files/Go/bin/go.exe` (or the
Windows equivalent).

```sh
go build ./...              # compile everything
go vet ./...                 # static analysis
go test ./...                 # run all unit tests
go test ./internal/checks/... -run TestCheckSnapshotAge -v   # single test, verbose
go test ./internal/checks/... -run TestCheckSnapshotAge/snapshot_exactly_at_boundary_is_not_flagged  # single subtest
go fmt ./...                   # format (run before committing; CI-equivalent formatting check)
go run . -h                     # sanity-check the CLI's flag/help output
go build -o rds-auditor .         # produce the distributable binary
golangci-lint run                  # local lint (CI runs the same config via .golangci.yml)
```

CI (`.github/workflows/`) runs `build.yml` (gofmt check, vet, build, test)
and `lint.yml` (golangci-lint) on every push/PR to `main`. Releases are cut
by pushing a `vX.Y.Z` tag, which triggers `release.yml` to run GoReleaser
(`.goreleaser.yml`) and publish cross-platform binaries to GitHub Releases.

There are no live-AWS or integration tests — all tests run against
in-memory fakes/pure functions, so `go test ./...` never needs credentials
and is safe to run unconditionally.

## Architecture

Request flow: `main.go` parses flags (`internal/config`) → resolves them
into scan targets → `internal/runner` fans out across targets with a
bounded worker pool → each target fetches RDS data (`internal/rdsclient`)
using AWS credentials built per-target (`internal/awsutil`) → runs the
pure check functions (`internal/checks`) → results are rendered
(`internal/report`) and mapped to a process exit code.

```
main.go                    CLI entrypoint: flag parsing -> scan -> report -> exit code
internal/
  config/                  CLI flags + accounts YAML parsing/validation
  awsutil/                 Per-target aws.Config: default chain, profile, or STS AssumeRole
  rdsclient/               Paginated DescribeDBInstances/DescribeDBSnapshots -> plain structs
  scan/                    Shared types only (DBInstance, DBSnapshot, Finding, ScanTarget, Outcome)
  runner/                  Worker-pool orchestration across account/region targets
  checks/                  Pure functions: (instances, snapshots, params) -> []Finding
  report/                  table/json/csv renderers + severity summary/gating
```

Key structural decisions to preserve when extending this code:

- **Checks are pure functions** over already-fetched `[]scan.DBInstance` /
  `[]scan.DBSnapshot` (see `internal/checks/*.go`) — no AWS client
  involved. Any new check should follow this shape
  (`func(instances, snapshots, ...params) []scan.Finding`) so it stays
  unit-testable without mocking AWS. Each check's own flag disables it when
  empty/false (see `--allowed-instance-classes`, `--required-tags`,
  `--skip-orphan-check`); an empty/false input should return `nil`
  findings, not error.
- **`internal/scan` holds only data types, deliberately.** The
  orchestration logic lives in `internal/runner` instead of `scan`
  specifically to avoid an import cycle: `runner` depends on both `scan`
  and `awsutil`, and `awsutil` needs `scan`'s types — if the orchestration
  lived in `scan`, `scan` would need to import `awsutil`, which imports
  `scan`. Do not move orchestration code back into `scan`.
- **RDS tags come for free.** `DescribeDBInstances` and
  `DescribeDBSnapshots` both return each resource's `TagList` inline in AWS
  SDK v2, so there's no separate `ListTagsForResource` call per resource —
  each account/region scan is exactly two paginated API calls
  (`internal/rdsclient/client.go`). Preserve this when adding new fetched
  fields; prefer data already present on the Describe* response.
- **Partial failure is not total failure.** `internal/runner.Run` runs a
  bounded worker pool (`--concurrency`) over account/region targets; one
  target's error (bad creds, throttling, region outage) is captured as a
  `scan.Outcome.Err` and reported, without aborting or discarding results
  from the rest of the fleet. `main.go` then maps outcomes to exit codes:
  `0` clean, `1` findings met `--fail-on`, `2` any scan errors or invalid
  usage — scan errors take precedence over the findings-based exit code
  even if `--fail-on` would otherwise pass.
- **`internal/rdsclient`** is tested via a fake implementing the SDK's
  generated `rds.DescribeDBInstancesAPIClient` /
  `rds.DescribeDBSnapshotsAPIClient` paginator interfaces (see
  `client_test.go`) rather than a mocking framework — follow this pattern
  for any new paginated RDS calls.
- **Accounts file** (`internal/config/accounts.go`): each account entry
  must set exactly one of `profile` or `role_arn`; `regions` on an account
  overrides `default_regions`; validation happens before any AWS calls are
  made (`LoadAccountsFile`/`ResolveTargets`), not lazily during the scan.
