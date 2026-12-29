[Español](README.es.md)

# selves

Folder-aware profiles for Claude Code: the right account in every project, side by side.

A `.selves` file in a project folder decides which profile `claude` uses there, like `.nvmrc` does for Node. selves only sets `CLAUDE_CONFIG_DIR` for the process it launches: it never replaces, moves or links `~/.claude` or `~/.claude.json`, so several accounts run at the same time.

**Status: no release yet.** Until the first one, use the bash edition, [selves-lite](https://github.com/letkode/selves-cc-lite).

## Five-minute setup

[Install](docs/en/install.md), then:

```bash
selves create work
selves run work            # log in once, then /exit
selves default work        # optional
cd ~/work && selves bind work
eval "$(selves init bash)" # add to ~/.bashrc
```

## Two ways to use base

- **As an account:** log in with plain `claude`; `~/.claude` is one more profile, named `base`.
- **As a shared layer only:** never log in there; keep in it what every profile shares.

## Shared and isolated

Shared from `~/.claude`: `CLAUDE.md`, `skills`, `rules`, `agents`, `commands`. Isolated in each profile: login, history, settings, plugins and MCP servers.

Editors start Claude Code without your shell functions, so they use `base` unless you install the [shim](docs/en/shim.md).

## What it does not do

- It never reads, copies or sends credentials.
- It does not proxy or change API traffic. No telemetry; only `update` uses the network.
- It does not manage API keys or other model providers.
- It is not a way around usage limits: each account keeps its terms and its organization's policies.

## Documentation

The [full guide](docs/en/README.md) has one page per command. Linux and macOS; Windows support is not finished.

## Development

Only Docker is needed.

```bash
DEV_UID=$(id -u) DEV_GID=$(id -g) docker compose build
docker compose run --rm dev make build test lint vuln
```

## License

[MIT](LICENSE). Independent project, not affiliated with Anthropic.
