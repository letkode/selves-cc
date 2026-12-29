[Index](README.md) · [Español](../es/shim.md)

# shim: optional shim

```bash
selves shim [install|remove|status]
```

Editors and scripts call `claude` without your shell functions, so they use `~/.claude`. The shim is a `claude` in `~/.local/share/selves/shim` that follows the folder too. It only works for programs that have that folder first in `PATH`.

JetBrains remote backends read the login files, so add this at the end of `~/.profile` and restart the backend:

```bash
export PATH="$HOME/.local/share/selves/shim:$PATH"
```
