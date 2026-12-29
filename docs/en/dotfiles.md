[Index](README.md) · [Español](../es/dotfiles.md)

# dotfiles: back up and rebuild

```bash
selves dotfiles export [dir]
selves dotfiles install [dir] [--no-init]
selves dotfiles backup-history [file]
selves dotfiles restore-history <file>
```

`export` writes your setup to a folder (default `~/selves-dotfiles`) to keep in a **private** git repository; `install` rebuilds it on another machine. Credentials, `.claude.json`, history and sessions are never exported. The export carries this program, built for the machine that exported.

History holds code and conversations: keep its archive private and out of git.
