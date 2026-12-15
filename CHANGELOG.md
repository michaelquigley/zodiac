# CHANGELOG

## Unreleased

FEATURE: A completed `bootstrap` draws an ephemeral agent name from built-in word lists or constellation overrides and returns it with the guidance. Use `--named` on the command line or `named: true` over MCP to keep an existing name. The draw records nothing. `check` reports unusable overrides as incomplete checks.

FEATURE: The reading core. zodiac reads an entry point, resolves a link inside the entry point's scope, assembles a bootstrap, and checks an entry point for defects, following the stock rule in `reference/modules/zodiac/v1/zodiac.md`. A missing or ambiguous link is returned as a defect with its candidates, never as an error. Nothing outside the named entry point's scope is returned, and no symbolic link is followed.

FEATURE: `zodiac bootstrap`, `zodiac follow`, and `zodiac check` on the command line, printing for a person by default and JSON with `--json`. `check` with no entry point named sweeps every `bootstrap.md` under the root. Exit status 0 is clean, 1 is a defect, and 2 is a fault or an incomplete check. The root comes from `--root`, then `ZODIAC_ROOT`, then `root` in `~/.config/zodiac/config.yaml`; there is no project-level configuration file.

FEATURE: `zodiac serve`, an MCP server over stdio with the read-only tools `bootstrap`, `follow`, and `check`. Every call names its entry point, `check` included, and the whole-root sweep stays on the command line. The server keeps nothing between calls: each call opens the root and reads the tree afresh, so an edit shows in the next answer. Answers are the same JSON the command line prints with `--json`, and a fault is an error result carrying the command line's message.
