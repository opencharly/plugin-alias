# plugin-alias

Host command aliases for OpenCharly — the `charly alias` CLI (`subcommand:alias`).

A candy declares the host aliases a box's stack carries under `alias:` (D-CANDY-12). Installing one is
an explicit act on a host: `charly alias` writes a wrapper script to `~/.local/bin` (or `--dest`) that
runs the alias's command through `charly cmd <deployment> <command>` (D-CLI-3).

## What it provides

| Key | Word | Rows |
|---|---|---|
| `subcommand` | `alias` | `add` · `install` · `list` · `remove` · `uninstall` |

The command's grammar is its own typed definition, `#AliasSubcommand` in `schema/alias.cue` (D-CLI-8);
core reads the command line by it.

## How to use it

```bash
charly alias install <deployment>          # the aliases the deployment's stack declares
charly alias add <name> <deployment> <command>
charly alias list
charly alias remove <name>
charly alias uninstall <deployment>
```

Each wrapper runs `charly cmd <deployment> <command> "$@"`, forwarding every argument as typed.

## Layout

- `charly.yml` — the plugin candy at the repository root (`module:`, `provide:`, `need:`, `step:`).
- `plugin.go` — `NewMeta()` / `NewServer()` and the `run` row of `subcommand:alias`.
- `command.go` — the command rows; `alias.go` — wrapper scripts; `stack.go` — the deployment and stack
  read through the host `local_document` and `node` stores.
- `schema/alias.cue` — `#AliasSubcommand`.
- `.agents/skills/alias/SKILL.md` — the owning skill, projected from the candy's `skill:` node.
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.

## Related

- Owning skill: `/charly-automation:alias`.
- [`opencharly/charly`](https://github.com/opencharly/charly) — the charly CLI.
