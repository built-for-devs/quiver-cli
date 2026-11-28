# Contributing to quiver

Thanks for helping. The CLI is a thin client over Quiver's MCP tools, so most of the care here is about keeping the commands, the guards and the output contract in step with the server.

## Ground rules

- **Stable output and exit codes.** `--json` output and the exit codes in `internal/apperr/apperr.go` are a public contract that scripts and CI depend on. Do not renumber a code, and do not rename a JSON field. Add new ones instead.
- **Guards stay on.** A command that deletes, changes context immediately, archives published content or spends model tokens must keep its `--yes` guard. Do not let a guarded action run without a terminal or `--json` unless `--yes` is passed.
- **No secrets in output.** Tokens are masked in `config ls`, and never printed in errors or logs.
- **Tool schemas are checked.** Argument keys and enums are tested against `cmd/testdata/tools.json`. When the server's tools change, refresh that snapshot as described in the README.

## Setup

Requires Go 1.27.4 or later.

```sh
make test
make lint           # gofmt and go vet
make build
```

Run `make lint-actions` as well if you change a workflow or `action.yml`. It runs actionlint.

Tests do not call a live Quiver server. They use a test server that rejects calls the real server would reject.

## Making a change

1. Open an issue first for anything that changes a command, a flag, an exit code or the action's inputs.
2. Branch from `main`. Keep one change per pull request.
3. Add or update tests with the change.
4. Run `make lint`, `make test` and `make build`.
5. Use conventional commit messages (`feat:`, `fix:`, `docs:`, `test:`, `chore:`).

## Pull requests

Fill in the pull request template. Say what changed and which checks you ran. Note any change to output, exit codes, guards or the action's inputs.

## Security

Report vulnerabilities privately, not in a public issue. See [SECURITY.md](SECURITY.md).
