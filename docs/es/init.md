[Índice](README.md) · [English](../en/init.md)

# init: integración con la shell

```bash
selves init <bash|zsh|fish|powershell> [--no-wrapper]
```

Añade a `~/.bashrc` (usa `zsh` en `~/.zshrc`):

```bash
[ -x "$HOME/.local/bin/selves" ] && eval "$("$HOME/.local/bin/selves" init bash)"
```

Define `claude` (sigue la carpeta) y `claude-<name>` para cada perfil.

fish, en `config.fish`:

```fish
test -x ~/.local/bin/selves; and ~/.local/bin/selves init fish | source
```

PowerShell, en `$PROFILE`:

```powershell
selves init powershell | Out-String | Invoke-Expression
```
