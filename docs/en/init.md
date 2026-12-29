[Index](README.md) · [Español](../es/init.md)

# init: shell integration

```bash
selves init <bash|zsh|fish|powershell> [--no-wrapper]
```

Add to `~/.bashrc` (use `zsh` in `~/.zshrc`):

```bash
[ -x "$HOME/.local/bin/selves" ] && eval "$("$HOME/.local/bin/selves" init bash)"
```

It defines `claude` (follows the folder) and `claude-<name>` for each profile.

fish, in `config.fish`:

```fish
test -x ~/.local/bin/selves; and ~/.local/bin/selves init fish | source
```

PowerShell, in `$PROFILE`:

```powershell
selves init powershell | Out-String | Invoke-Expression
```
