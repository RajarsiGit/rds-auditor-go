# Contributing

Thanks for considering a contribution to `rds-auditor`.

## Development setup

Requires Go 1.23+ (see `go.mod` for the exact minimum).

```sh
go build ./...     # compile everything
go vet ./...         # static analysis
go test ./...          # unit tests
go fmt ./...             # format
go run . -h                # sanity-check the CLI
```

There are no live-AWS or integration tests — everything runs against
in-memory fakes/pure functions, so `go test ./...` never needs AWS
credentials.

## Before opening a PR

- Run `gofmt -l .` and fix anything it reports — CI enforces this.
- Run `golangci-lint run` if you have it installed locally — CI enforces
  this too (see `.golangci.yml` for the enabled linters).
- Add or update unit tests for any behavior change. See
  `internal/checks/*_test.go` for this project's table-driven test style.
- Keep new checks as pure functions in `internal/checks` — no AWS client
  involved — so they stay unit-testable without mocking AWS. See
  `CLAUDE.md` for this and the other architectural constraints the
  codebase relies on (e.g. why orchestration lives in `internal/runner`
  and not `internal/scan`).

## Commit messages

Describe the *why*, not just the *what*. Keep the subject line under ~70
characters.

## Releasing

Maintainers cut a release by pushing a `vX.Y.Z` tag. GoReleaser then builds
and publishes cross-platform binaries automatically — see
`.github/workflows/release.yml` and `.goreleaser.yml`.
