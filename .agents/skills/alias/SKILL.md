---
name: alias
description: |-
  Host command aliases a deployment's stack declares: `charly alias install/add/list/remove/uninstall` and the wrapper scripts that run a command through `charly cmd <deployment>`.
---

# Alias — host command aliases

## Overview

`charly alias` writes and manages host wrapper scripts for the command aliases a deployment's stack
declares (D-CANDY-12). A candy's `alias:` maps a name to a command of a deployment of the box that
composes it; the names of a stack merge per key, and `command` defaults to the alias's own name.
Installing one is an explicit act on a host: the wrapper runs its command through
`charly cmd <deployment> <command>` (D-CLI-3). No build and no deployment installs one.

## Commands

| Command | What it does |
|---|---|
| `charly alias install <deployment> [--dest DIR]` | Read the deployment from the local document, merge its stack's `alias:` maps, and write one wrapper per alias |
| `charly alias add <name> <deployment> <command> [--dest DIR]` | Write one explicit wrapper for a command of a deployment |
| `charly alias list [--dest DIR]` | List the installed wrappers (name, deployment, command) |
| `charly alias remove <name> [--dest DIR]` | Remove one wrapper that carries the `# charly-alias` marker |
| `charly alias uninstall <deployment> [--dest DIR]` | Remove every wrapper installed for a deployment |

`--dest` defaults to `~/.local/bin`. Every row prints JSON when `--format json` is asked (D-CLI-4).

## Wrapper script

`install` and `add` write one POSIX shell script to the destination:

```sh
#!/bin/sh
# charly-alias
# deployment: web
# command: ollama
exec charly cmd web ollama "$@"
```

- `# charly-alias` lets `list`, `remove` and `uninstall` tell the wrappers apart from other files.
- `# deployment:` and `# command:` carry the metadata `list` reads.
- Every argument is forwarded to `charly cmd` as typed; `charly cmd <deployment>` reaches the tool
  inside the deployment (D-CLI-3).

## Where the aliases come from

`install` reads the machine's local document through the host `local_document` store (D-PROTO-19) to
find the deployment node, and the candy nodes of the call's load through the host `node` store
(D-PROTO-21). It walks the deployment's stack in D-CANDY-2 order — `from:` chain, required candies,
inner candies, own fields — and merges the `alias:` maps per key (D-CANDY-12). `add` checks that the
deployment exists in the local document. The plugin never reads an image label and never runs
`charly shell`.

## Declaring aliases

In a candy:

```yaml
ollama-host:
    description: A model server whose command line is reachable from the host.
    from: arch.arch-image
    package: [ollama]
    alias:
        ollama: {}
        ollama-run: {command: ollama}
```

## When to use this skill

When a task involves `charly alias`, host command aliases, or the wrapper scripts that run commands
through `charly cmd`.
