# rds-auditor

[![Build](https://github.com/RajarsiGit/rds-auditor-go/actions/workflows/build.yml/badge.svg)](https://github.com/RajarsiGit/rds-auditor-go/actions/workflows/build.yml)
[![Lint](https://github.com/RajarsiGit/rds-auditor-go/actions/workflows/lint.yml/badge.svg)](https://github.com/RajarsiGit/rds-auditor-go/actions/workflows/lint.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/RajarsiGit/rds-auditor-go)](https://goreportcard.com/report/github.com/RajarsiGit/rds-auditor-go)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](https://www.gnu.org/licenses/gpl-3.0)

A single-binary CLI that audits an RDS fleet across one or more AWS accounts
and regions, flagging stale snapshots, disallowed instance classes, missing
required tags, and orphaned manual snapshots. It's a Go rewrite of an
earlier shell-script auditor, built on [AWS SDK for Go
v2](https://github.com/aws/aws-sdk-go-v2) for testability, single-binary
distribution, and goroutine-based concurrency across accounts/regions
instead of sequential bash loops.

## Contents

- [What it checks](#what-it-checks)
- [Install / build](#install--build)
- [Quick start](#quick-start)
- [Multi-account scanning](#multi-account-scanning)
- [Flags](#flags)
- [Output formats](#output-formats)
- [Exit codes](#exit-codes)
- [AWS permissions](#aws-permissions)
- [Architecture](#architecture)
- [Development](#development)

## What it checks

Every check is opt-in/opt-out via flags and runs independently per
account/region. A finding's `resource_type` is either `db-instance` or
`db-snapshot`.

| Check | `check_name` | Default severity | Trigger |
|---|---|---|---|
| Snapshot recency | `snapshot-age` | `critical` (no snapshot) / `high` (stale) | An instance has no snapshot at all, or its newest snapshot (manual or automated) is older than `--max-snapshot-age` (default 7 days) |
| Instance class allow-list | `instance-class` | `medium` | An instance's class isn't in `--allowed-instance-classes` (check is skipped entirely if the flag is empty) |
| Required tags | `missing-tags` | `low` | An instance is missing one or more of the keys in `--required-tags` (check is skipped entirely if the flag is empty) |
| Orphaned snapshots | `orphaned-snapshot` | `low` | A **manual** snapshot's source `DBInstanceIdentifier` no longer matches any live instance in that account/region (disable with `--skip-orphan-check`) |

Automated snapshots are never flagged as orphaned — RDS manages their
lifecycle automatically. CloudWatch-based checks (e.g. "no recent
connections") are intentionally out of scope.

## Install / build

**Prebuilt binaries**: download the latest release for your platform from
the [Releases page](https://github.com/RajarsiGit/rds-auditor-go/releases)
(Linux, Windows, macOS; amd64/arm64) — no Go toolchain required.

**From source** (requires Go 1.23+):

```sh
cd rds-auditor-go
go build -o rds-auditor .
```

Either path produces a single `rds-auditor` (or `rds-auditor.exe` on
Windows) binary with no runtime dependencies beyond AWS credentials.

## Quick start

Single account, default credential chain, one or more regions:

```sh
./rds-auditor --regions us-east-1,us-west-2
```

```
SEVERITY  ACCOUNT  REGION     TYPE          RESOURCE       CHECK              MESSAGE
high      default  us-east-1  db-instance   orders-db      snapshot-age       latest snapshot is 192h0m0s old, exceeds max age 168h0m0s
low       default  us-east-1  db-instance   orders-db      missing-tags       missing required tag(s): Owner
low       default  us-west-2  db-snapshot   old-manual-01  orphaned-snapshot  manual snapshot's source instance no longer exists

3 findings: 0 critical, 1 high, 0 medium, 2 low
```

Credentials come from the standard AWS SDK v2 chain (environment
variables, shared config/credentials files, EC2/ECS instance role, etc.) —
whatever `aws` CLI commands already use in your shell.

## Multi-account scanning

For more than one account, or per-account assume-role, point
`--accounts-file` at a YAML file instead of using `--regions`:

```yaml
# accounts.yaml
default_regions: [us-east-1]

accounts:
  - name: prod
    profile: prod-profile        # named profile from ~/.aws/config
    regions: [us-east-1, us-west-2]

  - name: staging
    role_arn: arn:aws:iam::123456789012:role/AuditRole
    external_id: "abc123"        # optional
    # regions omitted -> inherits default_regions: [us-east-1]
```

```sh
./rds-auditor --accounts-file accounts.yaml --output json
```

Each account entry must set **exactly one** of `profile` or `role_arn`:

- `profile` — use a named profile from the local AWS config/credentials
  files directly.
- `role_arn` (+ optional `external_id`) — load the default credential
  chain, then assume this role via STS (`sts:AssumeRole`), tagged with
  session name `rds-auditor`.

`regions` on an account overrides `default_regions`; if neither is set for
an account, the tool fails validation before making any AWS calls.

## Flags

```
-accounts-file string
      path to a YAML file listing accounts to scan (profile or role_arn per account);
      if omitted, scans the default credential chain against --regions
-regions string
      comma-separated AWS regions to scan when --accounts-file is not set
      (e.g. us-east-1,us-west-2)
-max-snapshot-age duration
      flag instances whose newest snapshot is older than this (default 168h0m0s)
-allowed-instance-classes string
      comma-separated allowed DB instance classes; empty disables the check
-required-tags string
      comma-separated required tag keys; empty disables the check
-skip-orphan-check
      disable the orphaned-snapshot check
-output string
      output format: table, json, or csv (default "table")
-output-file string
      write output to this file instead of stdout
-fail-on string
      exit non-zero if any finding meets/exceeds this severity:
      none, low, medium, high, critical (default "none")
-concurrency int
      max concurrent account/region scans (default 10)
-timeout duration
      overall scan timeout (default 5m0s)
```

Run `./rds-auditor -h` for this list at any time; durations use Go's
duration syntax (`24h`, `168h`, `30m`, etc.).

## Output formats

**`table`** (default) — human-readable, printed via `tabwriter`, ending
with a one-line severity summary. Prints `No findings.` when the scan is
clean.

**`json`** — a single object:

```json
{
  "generated_at": "2026-08-02T12:00:00Z",
  "summary": { "low": 2, "medium": 0, "high": 1, "critical": 0, "total": 3 },
  "findings": [
    {
      "account": "default",
      "region": "us-east-1",
      "resource_type": "db-instance",
      "resource_id": "orders-db",
      "check_name": "snapshot-age",
      "severity": "high",
      "message": "latest snapshot is 192h0m0s old, exceeds max age 168h0m0s",
      "details": { "latest_snapshot_time": "...", "age": "192h0m0s", "max_age": "168h0m0s" }
    }
  ]
}
```

**`csv`** — one row per finding: `severity,account,region,resource_type,
resource_id,check_name,message,details`, where `details` flattens the
finding's key/value details into `key=value;key=value`.

Use `--output-file` to write to a file instead of stdout (useful for `csv`
reports or archiving JSON output in CI).

## Exit codes

| Code | Meaning |
|---|---|
| `0` | Scan completed; no finding met the `--fail-on` threshold |
| `1` | Scan completed; at least one finding met/exceeded `--fail-on` |
| `2` | One or more account/region scans failed (bad credentials, network error, etc.), or the CLI was invoked with invalid flags |

This separates "the audit ran and found problems" (`1`) from "the audit
itself couldn't run properly" (`2`), so CI pipelines can gate on findings
without masking infrastructure/auth failures. A run with scan errors
always exits `2`, even if `--fail-on` would otherwise have passed —
partial results are still printed, but the run is not considered trustworthy
enough to report as a clean pass.

Example CI usage — fail the build only on high/critical findings:

```sh
./rds-auditor --accounts-file accounts.yaml --fail-on high --output json --output-file report.json
```

## AWS permissions

The scanned principal (default credentials, named profile, or assumed
role) needs read-only RDS access:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "rds:DescribeDBInstances",
        "rds:DescribeDBSnapshots"
      ],
      "Resource": "*"
    }
  ]
}
```

If using `role_arn` in the accounts file, the *base* credentials also need
`sts:AssumeRole` on that role, and the target role's trust policy must
allow the base principal (plus the `external_id` condition, if set).

## Architecture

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

Design notes:

- **Checks are pure functions** over already-fetched `[]DBInstance` /
  `[]DBSnapshot` — no AWS client involved — so `internal/checks` is fully
  unit-tested without mocking AWS at all.
- **`internal/scan` holds only data types.** The orchestration logic lives
  in `internal/runner` instead, specifically to avoid an import cycle
  (`runner` depends on both `scan` and `awsutil`; if that logic lived in
  `scan`, `scan` would import `awsutil`, which itself needs `scan`'s
  types).
- **RDS tags come for free.** `DescribeDBInstances` and
  `DescribeDBSnapshots` both return each resource's `TagList` inline in AWS
  SDK v2, so no separate `ListTagsForResource` call per resource is needed
  — each account/region scan is just two paginated API calls.
- **Partial failure is not total failure.** `internal/runner` runs a
  bounded worker pool (`--concurrency`) over account/region targets; one
  target's error (bad creds, throttling, region outage) is captured per
  target and reported, without aborting or discarding results from the
  rest of the fleet.

## Development

```sh
go build ./...     # compile everything
go vet ./...        # static analysis
go test ./...        # unit tests (checks, config, rdsclient, report — no live AWS calls)
go run . -h            # sanity-check the CLI
```

`internal/rdsclient` is tested against a fake implementing the SDK's
generated `DescribeDBInstancesAPIClient` / `DescribeDBSnapshotsAPIClient`
paginator interfaces, so pagination logic is covered without hitting AWS
or needing a mocking framework.
