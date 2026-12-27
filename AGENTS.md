# AGENTS.md — plugin-alias

Standalone plugin repo owning the `charly alias` command (`subcommand:alias`). The plugin is the
Go module `github.com/opencharly/plugin-alias` at the repository root, and the root `charly.yml` is
its plugin candy: `module:`, `provide:` and the `step:` checks (DESIGN §4.1).

Canonical files:

- `charly.yml` — the `plugin-alias:` plugin candy (`module:`, `provide:`, `need:`, `step:`) and the
  `alias` skill node.
- `plugin.go` — `NewMeta()` / `NewServer()` and the `run` row of `subcommand:alias`.
- `command.go` — the five command rows (`add`, `install`, `list`, `remove`, `uninstall`).
- `alias.go` — wrapper generation and the `~/.local/bin` scan.
- `stack.go` — the deployment and stack read through the host `local_document` and `node` stores.
- `schema/alias.cue` — `#AliasSubcommand`, the command's typed definition (D-CLI-8).
- `.agents/skills/alias/SKILL.md` — the `charly alias` reference.
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.
- `README.md` — user overview only; never agent guidance.

## Load these skills first (R0)

- `/charly-automation:alias` — the host command-alias surface: the commands and the wrapper model.
  Load before changing any handler.
- `/charly-internals:plugin` — the plugin authoring reference: the plugin candy (`module:`,
  `provide:`), the method table, the host stores. Load before touching the server or the manifest.
- `/charly-internals:git-workflow` — before any git/PR action.

## Build / validate / test

- `go build ./...` at the repo root — compile the plugin module.
- `go test ./...` at the repo root — the plugin's Go tests.
- `charly box validate` at the repo root — the structural check (the candy and its schema).
- The merge gate is the **org-wide** `charly/pr-validator` (required check `validate / validate`,
  defined in `opencharly/.github`); this repo has **no** per-repo candy gate.

## Modify this repo

- One word `alias`: `provide: {subcommand: {alias: {}}}`. Core reads the command line by
  `#AliasSubcommand` from the plugin's CUE module (D-SCH-10).
- `install` and `add` read the host through the `local_document` and `node` stores; the candy lists
  those rows under `need: host:`. No `HostBuild("cli")`, no `charly box labels`, no `charly shell`.
- The wrapper runs `charly cmd <deployment> <command> "$@"` (D-CANDY-12, D-CLI-3).

## Landing

- PR-only. Every change lands through a pull request; the org-required `charly/pr-validator`
  validates the diff and body and arms native auto-merge on PASS. Direct pushes to `main` are blocked.
- History is `git log`: one squash commit per PR, whose message is the PR title and body, at its
  CalVer tag.
- The authoritative rulebook is the umbrella `AGENTS.md` in `opencharly/opencharly` and
  `charly/AGENTS.md` in the charly repo. Do not restate its rules here.
