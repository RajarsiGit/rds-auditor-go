# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-08-02

### Added

- Initial Go rewrite of the RDS fleet auditor: CLI entrypoint, multi-account/
  multi-region scanning via a bounded worker pool, and four audit checks
  (snapshot age, instance class allow-list, required tags, orphaned manual
  snapshots).
- Table, JSON, and CSV report output, with severity-based exit code gating
  for CI use.
- Multi-account support via an accounts YAML file (named profile or STS
  assume-role per account).
- Unit test coverage for checks, config parsing, report rendering, and RDS
  pagination — no live AWS calls required.
- GitHub Actions workflows for build/vet/test/gofmt and golangci-lint.
- GoReleaser-based release workflow that publishes cross-platform binaries
  on tag push.

[Unreleased]: https://github.com/RajarsiGit/rds-auditor-go/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/RajarsiGit/rds-auditor-go/releases/tag/v0.1.0
