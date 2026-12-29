# Reference

## Environment variables

| Variable | Effect |
|---|---|
| `SELVES_LANG` | `en` or `es` |
| `SELVES_CONFIG_DIR` | Folder of `config.toml` and the default profile |
| `SELVES_CLAUDE_BIN` | Claude Code to run |
| `SELVES_SHARED` | Items shared with every profile (default `CLAUDE.md skills rules agents commands`) |
| `SELVES_ENTRIES` | Items that new profiles share entry by entry |
| `SELVES_SHIM_DIR` | Folder of the shim |
| `SELVES_DOTFILES_ROOTS`, `SELVES_DOTFILES_DEPTH` | Where `dotfiles export` looks for folder bindings |
| `SELVES_GITHUB_TOKEN` | Token for `update`, only if GitHub limits you |
| `SELVES_QUIET` | Fewer messages at launch |
| `NO_COLOR` | No colors |

## Exit codes

`0` ok · `1` error · `2` wrong usage · `3` `doctor` found something.
