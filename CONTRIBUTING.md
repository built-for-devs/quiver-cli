# Contributing to quiver

Thanks for helping. The CLI is a thin client over Quiver's MCP tools, so most of the care here is about keeping the commands, the guards and the output contract in step with the server.

## Ground rules

- **Stable output and exit codes.** `--json` output and the exit codes in `internal/apperr/apperr.go` are a public contract that scripts and CI depend on. Do not renumber a code, and do not rename a JSON field. Add new ones instead.
- **Guards stay on.** A dedicated command that deletes, changes context immediately, archives published content or spends model tokens must keep its `--yes` guard. Require `--yes` when stdin is not a terminal or when `--json` is set.
- **No secrets in output.** Tokens are masked in `config ls`, and never printed in errors or logs.
- **Tool schemas are checked.** Argument keys and enums are tested against `cmd/testdata/tools.json`. Refresh the snapshot when the server's tools change.

## Setup

Clone the repository. Install the Go version specified in [`go.mod`](go.mod) or later, and Make to run the following targets:

```sh
git clone https://github.com/built-for-devs/quiver-cli.git
cd quiver-cli
make test
make lint           # gofmt and go vet
make build          # writes ./quiver
```

Run `make lint-actions` if you change a workflow. It runs actionlint on `.github/workflows/*.yml` and `examples/*.yml`, not on `action.yml`. The CI action job exercises the composite action from source on Linux and macOS.

Go tests do not need a Quiver account or token. MCP integration tests use local test servers.

## Package layout

```
cmd/              commands, flags, guards, and the root command
internal/client/  MCP client
internal/config/  settings, precedence and the config file
internal/content/ markdown content: frontmatter, checks, pull and push
internal/apperr/  exit codes and typed errors
internal/output/  human and JSON output
action.yml        the composite GitHub Action
examples/         a sample content repo workflow
```

## Updating tool schemas

Dedicated tool mappings live in [`cmd/commands.go`](cmd/commands.go) and the content field mapping lives in [`internal/content/doc.go`](internal/content/doc.go). To refresh the schema snapshot, build the CLI, [connect it to Quiver Hosted](README.md#quick-start), and use `jq` to generate and review a candidate before replacing the fixture:

```sh
./quiver tools ls --json > tools-live.json &&
  jq '[.[] | {name, inputSchema}] | sort_by(.name)' tools-live.json > tools-candidate.json
```

Review the candidate against `cmd/testdata/tools.json`, then replace the fixture, remove the temporary JSON files, and run `make test`.

## Making a change

1. Open an issue first for anything that changes a command, a flag, an exit code or the action's inputs.
2. Branch from `main`. Keep one change per pull request.
3. Add or update tests with the change.
4. Run `make lint`, `make test` and `make build`.
5. Use conventional commit messages (`feat:`, `fix:`, `docs:`, `test:`, `chore:`).

## Pull requests

Fill in the pull request template. Say what changed and which checks you ran. Note any change to output, exit codes, guards or the action's inputs.

## Releasing (maintainers)

Push a version tag to trigger the [release workflow](.github/workflows/release.yml). GoReleaser publishes the archives and `checksums.txt`. Stable releases also move the matching major tag (for example, `v0`) that consumers can use as their GitHub Action ref. Prerelease tags such as `v0.2.0-rc.1` do not move that ref.

With [GoReleaser](https://goreleaser.com/) installed, run `make snapshot` to build release archives into `dist/` without publishing.

## Security

Report vulnerabilities privately, not in a public issue. See [SECURITY.md](SECURITY.md).
