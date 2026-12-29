[Índice](README.md) · [English](../en/dotfiles.md)

# dotfiles: respaldar y reconstruir

```bash
selves dotfiles export [dir]
selves dotfiles install [dir] [--no-init]
selves dotfiles backup-history [file]
selves dotfiles restore-history <file>
```

`export` escribe tu instalación en una carpeta (por defecto `~/selves-dotfiles`) para guardarla en un repositorio git **privado**; `install` la reconstruye en otro equipo. Nunca exporta credenciales, `.claude.json`, historial ni sesiones. La exportación lleva este programa, compilado para el equipo que exportó.

El historial tiene código y conversaciones: su archivo debe ser privado y quedar fuera de git.
