# Critical Rules

## Go

- Use Go 1.27.* (the latest 1.27 patch release).
- Use the Go CLI tools to keep code modernized and safe:
  - `go mod tidy`
  - `goimports -w .`
  - `go build ./...`
  - `go test ./...`
- Run `golangci-lint run`, respecting the repo's `.golangci.yml` config. It must pass before committing.

## Code Style

- Write idiomatic Go.
- Handle all errors; never ignore them (no `_` for errors).
- Wrap errors with context using `%w` (e.g. `fmt.Errorf("doing X: %w", err)`).
- Use `defer` for cleanup immediately after acquiring a resource (file, lock, etc.).
- Do not use `panic` or `os.Exit` outside of `main`.
- Use `log/slog` for logging.
- Use `context.Context` in functions that perform I/O.

## Don't

- Don't commit secrets, keys, or credentials.
- Don't modify files unrelated to the current task.
- Don't run destructive or state-mutating commands without asking.
- Don't leave debug prints or dead code.
- Don't commit build artifacts or binaries (respect `.gitignore`).

## Versioning

- Use monotonic integer versioning, not semantic versioning: v1, v2, v3, ... (strictly incremental, no gaps).
- Each commit increases the version by one.

## Changelog

- `CHANGELOG.md` is generated from git history; do not edit it by hand. Keep commit subjects imperative and descriptive, since they become the changelog bullets.
- At the end of adding a feature, commit the change, run `task changelog`, and amend the commit to include the updated `CHANGELOG.md` (`git add CHANGELOG.md && git commit --amend --no-edit`). Alternatively, run `task tag`, which refreshes the changelog for the next version, amends the commit, and tags it.

## This File

- Do not update this file unless specifically asked to.
