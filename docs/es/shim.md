[Índice](README.md) · [English](../en/shim.md)

# shim: shim opcional

```bash
selves shim [install|remove|status]
```

Los editores y scripts llaman a `claude` sin tus funciones de shell, así que usan `~/.claude`. El shim es un `claude` en `~/.local/share/selves/shim` que también sigue la carpeta. Solo vale para programas que tengan esa carpeta primero en el `PATH`.

Los backends remotos de JetBrains leen los archivos de login: añade esto al final de `~/.profile` y reinicia el backend:

```bash
export PATH="$HOME/.local/share/selves/shim:$PATH"
```
