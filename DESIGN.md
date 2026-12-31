# DESIGN.md — plugin-alias: the word `alias`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the word `alias`, which this repository serves. Its rules have ids of their own, `D-ALIAS-<n>`, and cite the
umbrella's ids where a general rule answers too.

**D-ALIAS-1 A box may declare aliases:** an `alias:` map from a name to a command of a deployment of the box
that composes it — the name itself where no `command` is written. The alias maps of a stack merge per key.

**D-ALIAS-2 Only the `alias` command installs an alias, on the machine.** `alias install <deployment>` resolves
the deployment from the local document and its stack's `alias:` maps, and writes one wrapper for each to
`~/.local/bin` (or `--dest`); each wrapper runs the command through `charly cmd <deployment> <command>`.
`alias add` writes one explicit alias for a deployment; `list`, `remove` and `uninstall` manage the wrappers.
