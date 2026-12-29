# Referencia

## Variables de entorno

| Variable | Efecto |
|---|---|
| `SELVES_LANG` | `en` o `es` |
| `SELVES_CONFIG_DIR` | Carpeta de `config.toml` y del perfil por defecto |
| `SELVES_CLAUDE_BIN` | Claude Code que se ejecuta |
| `SELVES_SHARED` | Lo que se comparte con cada perfil (por defecto `CLAUDE.md skills rules agents commands`) |
| `SELVES_ENTRIES` | Lo que los perfiles nuevos comparten entrada por entrada |
| `SELVES_SHIM_DIR` | Carpeta del shim |
| `SELVES_DOTFILES_ROOTS`, `SELVES_DOTFILES_DEPTH` | Dónde busca `dotfiles export` las carpetas asociadas |
| `SELVES_GITHUB_TOKEN` | Token para `update`, solo si GitHub te limita |
| `SELVES_QUIET` | Menos mensajes al abrir |
| `NO_COLOR` | Sin colores |

## Códigos de salida

`0` bien · `1` error · `2` mal uso · `3` `doctor` encontró algo.
