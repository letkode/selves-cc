# Instalar

Linux y macOS ([Windows](#windows) más abajo). Pon el binario de tu sistema en `~/.local/bin`:

```bash
os=$(uname -s | tr A-Z a-z); arch=$(uname -m); case $arch in x86_64) arch=amd64 ;; aarch64) arch=arm64 ;; esac
base=https://github.com/letkode/selves-cc/releases/latest/download
curl -fLO "$base/selves_${os}_${arch}" -O "$base/SHA256SUMS"
grep " selves_${os}_${arch}$" SHA256SUMS | shasum -a 256 -c -
install -D -m 755 "selves_${os}_${arch}" ~/.local/bin/selves
```

Luego:

```bash
selves create work
selves run work            # inicia sesión una vez y /exit
selves default work        # opcional
cd ~/work && selves bind work
```

Añade la línea de [init](init.md) a tu archivo de inicio y compruébalo con `selves doctor`.

## Windows

Descarga `selves_windows_amd64.exe` (o `arm64`) y `SHA256SUMS` de las [versiones](https://github.com/letkode/selves-cc/releases), compara `Get-FileHash` con su línea, renómbralo a `selves.exe` y ponlo en una carpeta de tu `PATH`. Luego añade la [línea de PowerShell](init.md).

Las carpetas compartidas son junctions, que no requieren permisos. Un archivo compartido como `CLAUDE.md` solo se enlaza con el Modo de desarrollador; si no, se copia, y `relink` actualiza la copia. El shim no está disponible en Windows.
