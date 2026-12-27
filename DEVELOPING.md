# Developing devdash-cli

Guide for people and agents working **on** this CLI (not for using it; see the README
and `GETTING-STARTED.md` for that). This repo is public: never commit private
identifiers, internal hosts, tokens or session transcripts.

## What this is

A single-binary Go CLI (`devdash`, alias `dd`) for the DevDash REST API. It is the
**full surface** for agents and developers; the MCP server is deliberately a smaller
subset. It is optimized for agents: output and errors should be easy for an agent to
act on.

## Layout

| Path | What |
|---|---|
| `cmd/devdash` | `main` |
| `internal/commands` | One file per command (`create.go`, `close.go`, `ready.go`, ...), with tests beside them. `help_topics.go` holds `devdash help <topic>` text; `agent_setup.go` writes agent instruction blocks into a repo |
| `internal/api` | API client |
| `internal/auth`, `internal/config` | Login and token storage; config, including the default API URL |
| `internal/output`, `internal/resolve` | Formatting; ID and project resolution (UUIDs and prefixes) |
| `.claude/skills/devdash-cli/SKILL.md` | The skill this CLI ships |
| `npm/` | npm wrapper packages built from release archives |

## Build and test

```bash
go build -o devdash ./cmd/devdash
go test -timeout 30s -p 2 -race ./...
golangci-lint run
```

CI runs lint, tests with `-race`, a build and a smoke test on each PR.

## Rules for changes

- Match the server's behavior; the API is the source of truth. If a field or enum
  changes server-side (a new bead type, for example), update flags, help text and
  tests here.
- Accept full UUIDs and 8-character prefixes wherever an ID is taken.
- The CLI rejects cross-origin redirects. Changing the default API host breaks
  installed copies, so treat it as a breaking change.
- Generated text: `agent_setup.go` writes the block between
  `<!-- devdash:agent-instructions -->` markers into other repos. That block is
  **user-facing guidance**; keep it free of anything specific to how DevDash itself is
  developed. Do not hand-edit generated blocks in this repo's own files.
- A drift test checks the shipped skill against the CLI. Keep it passing.

## Release

Tag `vX.Y.Z`; the Release workflow runs GoReleaser and publishes a GitHub release with
archives and checksums. Publishing to npm is gated by the repository variable
`PUBLISH_NPM` and needs a credential. Releases are cut by the maintainers.

## Tracking work

This repo uses DevDash itself; the generated block in `AGENTS.md`/`CLAUDE.md` describes
the default workflow. For tiny, read-only exploration no issue is needed; anything that
changes a file gets one.
