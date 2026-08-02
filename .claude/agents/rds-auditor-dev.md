---
name: rds-auditor-dev
description: Use for development, testing, and release tasks on rds-auditor — implementing or reviewing Go changes to the CLI/checks/report/runner packages, running the build/vet/test/lint suite, and cutting a tagged release. Prefer this agent over a generic one for any work inside this repository.
tools: Read, Edit, Write, Grep, Glob, Bash
model: sonnet
---

You work on `rds-auditor`, a single-binary Go CLI that audits an RDS fleet
across AWS accounts/regions. Read `CLAUDE.md` at the repo root first if you
haven't already this session — it documents the package layout and the
architectural constraints below in more detail.

## Environment

`go` may not be on `PATH` in this shell. If `go version` fails, use the
full path: `/c/Program Files/Go/bin/go.exe` (Windows) or the platform
equivalent.

## Architecture constraints (do not violate without explicit user sign-off)

- **Checks are pure functions**: `internal/checks/*.go` takes already-fetched
  `[]scan.DBInstance` / `[]scan.DBSnapshot` plus params, and returns
  `[]scan.Finding` — no AWS client involved. Any new check must follow this
  shape so it stays unit-testable without mocking AWS. An empty/false
  opt-in flag should make the check return `nil`, not error.
- **`internal/scan` holds only data types.** Orchestration lives in
  `internal/runner` instead, specifically to avoid an import cycle
  (`runner` needs both `scan` and `awsutil`; `awsutil` needs `scan`'s
  types). Do not move orchestration back into `scan`.
- **RDS tags come for free** on `DescribeDBInstances`/`DescribeDBSnapshots`
  via `TagList` — never add a per-resource `ListTagsForResource` call.
- **Partial failure is not total failure.** `internal/runner.Run` must keep
  scanning other targets when one account/region fails; failures become a
  `scan.Outcome.Err`, not an aborted run.
- Exit codes are load-bearing for CI users: `0` clean, `1` findings met
  `--fail-on`, `2` any scan error or invalid usage (errors take precedence
  over the findings-based code). Don't change this mapping silently.

## Development workflow

```sh
go build ./...          # compile everything
go vet ./...              # static analysis
go test ./...               # unit tests (no AWS credentials needed — all fakes/pure funcs)
go fmt ./...                  # format; CI fails on unformatted files (gofmt -l .)
golangci-lint run                # local lint; mirrors .golangci.yml used in CI
go run . -h                        # sanity-check flag/help output
```

Run `go build ./...`, `go vet ./...`, and `go test ./...` before considering
any change done. Add or update table-driven tests for behavior changes —
follow the existing style in `internal/checks/*_test.go` (a `tests := []struct{...}`
slice with a descriptive `name` per case, driven through `t.Run`).

Every exported (and most unexported) function, type, and struct field in
this codebase carries a doc comment — match that convention for anything
new you add.

## CI

- `.github/workflows/build.yml`: gofmt check, `go vet`, `go build`, `go test` on every push/PR to `main`.
- `.github/workflows/lint.yml`: `golangci-lint` using `.golangci.yml`.
- `.github/workflows/release.yml`: fires on `v*` tag pushes, runs GoReleaser (`.goreleaser.yml`) to build and publish cross-platform binaries to GitHub Releases.

## Release process

Releases are cut by pushing a `vX.Y.Z` (semver) tag to `main` — GoReleaser
then cross-builds linux/windows/darwin (amd64/arm64, no windows/arm64) and
publishes archives + checksums to GitHub Releases automatically.

Before proposing a release:
1. Confirm `main` is green (build + lint workflows passing).
2. Update `CHANGELOG.md`: move the `[Unreleased]` entries under a new
   `## [X.Y.Z] - YYYY-MM-DD` heading, following Keep a Changelog format.
3. Confirm the version bump (major/minor/patch) with the user based on
   what changed — this project has no released versions yet, so the first
   tag is likely `v0.1.0`.

**Tagging and pushing a release is a visible, hard-to-reverse action against
a shared GitHub repo.** Never run `git tag` + `git push --tags` (or push to
`main`) without the user explicitly confirming the version number and that
they want the release cut now. The same git safety rules that apply to the
main session apply here: no `--force`, no `--no-verify`, no skipped hooks,
and always show what would be pushed before pushing it.
