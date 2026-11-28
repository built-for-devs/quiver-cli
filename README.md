# quiver

Command-line client for [Quiver](https://quivergtm.dev). A thin, deterministic
wrapper over the same tools the Quiver MCP server exposes: noun-verb
subcommands, `--json` on everything, and exit codes you can rely on in CI.

## Install

```sh
brew install --cask built-for-devs/tap/quiver
```

Or download a binary for macOS, Linux, or Windows from
[Releases](https://github.com/built-for-devs/quiver-cli/releases) for your OS and
architecture. Extract the archive and move `quiver` (Windows: `quiver.exe`) to a
directory on `PATH`, then run `quiver --version`. To try it without changing
`PATH`, run `./quiver --version` from the extracted directory (PowerShell:
`.\quiver.exe --version`).

To build from a source checkout, install [Go](https://go.dev/dl/) 1.27.1 or later.
Run `make build`, then `./quiver --version` (on Windows without Make, use
`go build -o quiver.exe .`). Go names the binary installed by `go install`
`quiver-cli` (`quiver-cli.exe` on Windows), not `quiver`.

## Connect to Quiver Hosted

The CLI reuses workspace API tokens with the `mcp` scope (Settings → API
tokens). The workspace slug selects the endpoint,
`https://<workspace>.quivergtm.dev/api/mcp`.

```sh
quiver config set workspace your-workspace
quiver auth login --token -            # reads the token from stdin
quiver auth whoami
quiver context show
```

Replace `your-workspace` with the lowercase slug from your workspace URL. At login, paste the token and press Enter. This keeps it out of shell history, but the terminal echoes the paste on screen. To avoid showing the token, pipe it from your secret manager or, on macOS, run `pbpaste | quiver auth login --token -` after copying it. The token is stored in the CLI config file; don't share or commit it.

`auth whoami` verifies the connection and shows the effective endpoint. `context show` is a read-only check against your workspace.

### CI or a self-hosted server

In CI, skip `auth login` and inject `QUIVER_TOKEN` from your CI secret store. Set `QUIVER_WORKSPACE` for Quiver Hosted.

To connect to [self-hosted Quiver](https://github.com/built-for-devs/quiver#mcp-server), set `QUIVER_API_URL` to the full URL ending in `/api/mcp` and inject the server's `MCP_AUTH_SECRET` as `QUIVER_TOKEN`. No workspace slug is required. `auth login` only accepts hosted `qvr_` tokens, so use the environment variable for your self-hosted secret. Start with `quiver tools ls` to see which tools the server supports; some dedicated commands require tools available only in Quiver Hosted.

On a self-hosted `401 Unauthorized`, ignore the CLI's generic suggestion to run `quiver auth login`. Check that `QUIVER_API_URL` points to your deployment's `/api/mcp` and that `QUIVER_TOKEN` matches its `MCP_AUTH_SECRET`.

| Variable           | Purpose                                  |
|--------------------|------------------------------------------|
| `QUIVER_TOKEN`     | Hosted `qvr_` API token or self-hosted MCP bearer secret |
| `QUIVER_WORKSPACE` | workspace slug                           |
| `QUIVER_API_URL`   | override the endpoint (e.g. local dev)   |
| `QUIVER_CONFIG`    | config file path (default `~/.quiver/config`) |

For a given setting, precedence is flag, then environment, then config file. An explicit API URL overrides the derived workspace URL. If the CLI connects to the wrong server, run `quiver config ls` to see each effective setting and where it came from; it masks the token.

## Commands

```
quiver dashboard
quiver context    show [--field] | history | propose <field> | apply <field> | restore <version>
quiver campaign   ls | get | create | update | status <id> <state> | delete
quiver artifact   ls | get | save | update | status <id> <state> | archive | delete
quiver content    ls | calendar | get | metrics | log-metrics | distribute | archive | delete
                  pull | push | check
quiver research   ls | get | add | update | delete | quotes | linear <entry-id>
                  quote update | quote delete
quiver perf       log | ls | queue | proposals | proposal <id> --approve|--reject
quiver task       ls | add | update | done <id>
quiver session    ls | get | delete
quiver competitor ls | get | intel | add | update | remove | scan | cadence <off|monthly|weekly>
quiver tools      ls | describe <tool> | call <tool>
```

`quiver <command> --help` shows flags and examples. `quiver tools call` reaches
any tool without a dedicated command.

Arguments that name a record accept an ID or a name: `quiver campaign get
"Q3 launch"` and `--campaign "Q3 launch"` work as well as UUIDs. Enum flags
(`--status`, `--type`, `--channel`, ...) are checked locally and tab-complete
once shell completion is installed (`quiver completion --help`).

## Editing context

Context changes are made one field at a time and replace the whole field.
Export the field, edit it, and propose the complete new value for review in
the Quiver UI:

```sh
quiver context show --field messagingPillars > pillars.yaml   # lists and objects as YAML
$EDITOR pillars.yaml
quiver context propose messagingPillars -f pillars.yaml -r "Acme call feedback"
```

Text fields (e.g. `positioningStatement`) are exported and proposed as plain text.

## Content as files

`pull` writes content as markdown with SEO and Open Graph metadata in YAML
frontmatter. `push` syncs edits back. Quiver stays the source of truth.

```sh
quiver content pull --all --dir posts
$EDITOR posts/launch-post.md
quiver content check posts/          # offline validation, for CI
quiver content push posts/ --dry-run
quiver content push posts/
```

- Keys are written in a fixed order, so repeated pulls produce identical files.
- The `quiver:` block records server state at pull time. Don't edit it.
- `push` sends only changed fields and skips unchanged files, so it is safe to
  run on every merge.
- If an item changed on the server since you pulled it, `push` stops with exit
  code 7. Pull again, or pass `--force` to overwrite.
- Files remember the piece they were pulled from (`quiver.id`), so push always
  updates that piece. Slugs can't be renamed from the CLI.
- Removing a field in the file clears it on the server.
- New slugs are created as drafts. The CLI cannot publish; that happens in the
  Quiver UI.

## Guardrails

`context propose` is the default way to change workspace context.

These commands prompt on a terminal and refuse to run in scripts without
`--yes`:

- Changing the context immediately: `context apply`, `context restore`,
  `perf proposal --approve`
- Permanent deletes: `campaign delete`, `artifact delete`, `content delete`,
  `research delete`, `research quote delete`, `session delete`,
  `competitor remove`
- Taking content off the public site: `content archive`
- Spending model tokens: `competitor scan`, and `competitor cadence` with any
  value other than `off`

## Output and exit codes

`--json` output is the stable contract; human output may change. With
`--json`, errors are written to stderr as
`{"error": {"code": 4, "kind": "not_found", "message": "..."}}`.

| Code | Kind          | Meaning                                         |
|------|---------------|-------------------------------------------------|
| 0    | ok            | success                                         |
| 1    | error         | unexpected failure                              |
| 2    | usage         | bad flags or arguments, missing config, refused guarded action |
| 3    | auth          | missing, invalid, or under-scoped token         |
| 4    | not_found     | resource does not exist                         |
| 5    | validation    | server rejected input, or `content check` failed |
| 6    | unavailable   | network error, timeout, or server 5xx           |
| 7    | conflict      | remote changed since the local copy was pulled  |

## GitHub Actions

This repo is also a GitHub Action. It installs a checksum-verified release
binary and runs any quiver command, with results in the job summary and
errors annotated on the affected files.

```yaml
- uses: built-for-devs/quiver-cli@v0
  with:
    args: content push posts
    workspace: your-workspace
    token: ${{ secrets.QUIVER_TOKEN }}
    commit-state: "true"
```

| Input            | Default   | Description |
|------------------|-----------|-------------|
| `args`           | required  | quiver arguments; `--json` is added |
| `workspace`      |           | workspace slug |
| `token`          |           | API token with the `mcp` scope (from a secret) |
| `api-url`        |           | override the endpoint |
| `version`        | `latest`  | release tag, `latest`, or `source` to build from the action checkout |
| `fail-on-error`  | `true`    | fail the step on a non-zero exit; `"false"` to branch on `exit-code` instead |
| `commit-state`   | `false`   | commit files the command modified back to the branch |
| `commit-message` | `Sync Quiver state [skip ci]` | message for that commit |

Outputs: `exit-code`, `json` (path to the `--json` output), `committed`.
The exit code is also exported as `QUIVER_EXIT_CODE` for later steps. To act
on a specific code (e.g. 7 for a conflict) without failing the job, set
`fail-on-error: "false"` and branch on `exit-code`.

[`examples/quiver-content.yml`](examples/quiver-content.yml) is a complete
workflow for a content repo: pull requests run `content check` and a
`push --dry-run` preview; merges to `main` run `content push`.

Use `commit-state: "true"` on the push job. `push` records each post's new
server version in its file; without committing that back, the next merge of
the same post fails with a false conflict. The push job needs
`permissions: contents: write`, and branch protection must allow
`github-actions[bot]` to push.

## Releasing

Tag a version and push the tag:

```sh
git tag v1.0.0 && git push origin v1.0.0
```

The release workflow builds archives for macOS, Linux, and Windows (amd64,
arm64) with GoReleaser, publishes them with checksums, and moves the major
version tag (`v0` until 1.0, then `v1`) so `built-for-devs/quiver-cli@v0` picks up
the release. It also commits the
updated Homebrew cask to
[built-for-devs/homebrew-tap](https://github.com/built-for-devs/homebrew-tap),
using the `HOMEBREW_TAP_GITHUB_TOKEN` secret; without the secret the cask step
is skipped. Tags with a suffix (`v0.2.0-rc.1`) are marked as prereleases and don't
move the major tag or the cask.

`make snapshot` builds the same archives locally into `dist/`.

## Development

```sh
make test
make lint           # gofmt + go vet
make lint-actions   # actionlint on workflows
make build
```

Tool argument keys and enums live in `cmd/commands.go` (and the content field
table in `internal/content/doc.go`). Tests check them against a snapshot of
the live schemas in `cmd/testdata/tools.json`, and the test server rejects
calls the real server would reject. When the server's tools change, refresh
the snapshot and fix whatever fails:

```sh
quiver tools ls --json | jq '[.[] | {name, inputSchema}] | sort_by(.name)' > cmd/testdata/tools.json
make test
```

## License

[MIT](LICENSE)
