# Changelog

## [Unreleased]

## [1.1.0] - 2026-12-30

### Added

- Windows: junctions for shared folders (copies for files without Developer Mode, with the `COPY_DRIFT` check), session detection, the `WIN_USER_ENV` check and release binaries.
- macOS: session detection and login status from the keychain; `delete` offers to remove the profile's keychain item.
- `list --json`, `doctor --json`, and `init` for fish and PowerShell.

## [1.0.0] - 2026-12-29

### Added

- Project skeleton: `version`, `help`, English and Spanish messages, CI and release build configuration (Linux and macOS binaries).
- Profiles and launching: `create`, `adopt`, `list`, `delete`, `bind`, `unbind`, `which`, `default`, `status`, `run`, `<name>` and `auto`, with `.claude.json` repair before starting.
- Shared layer and diagnostics: `relink`, `unshare`, `entries`, `claim`, `repair`, `doctor` (with the new `IDE_SHIM_PATH` code for JetBrains), `init` for bash and zsh, and `shim`.
- `migrate` from claude-switch and `dotfiles` (export, install, history backup and restore), with the same repository layout as the bash edition.
- `setup`, `update` (signed releases) and `uninstall`; documentation in English and Spanish.
