# selves

Folder-aware profiles for Claude Code: the right account in every project, side by side.

**Status: in development. There is no release yet.** To use selves today, install the bash edition, [selves-lite](https://github.com/letkode/selves-cc-lite).

This repository is the full edition, written in Go: a single binary for Linux, macOS and Windows, with messages in English and Spanish.

## Development

Only Docker is needed.

```bash
DEV_UID=$(id -u) DEV_GID=$(id -g) docker compose build
docker compose run --rm dev make build test lint vuln
```
