# Install

Linux and macOS. Put the binary of your system in `~/.local/bin`:

```bash
os=$(uname -s | tr A-Z a-z); arch=$(uname -m); case $arch in x86_64) arch=amd64 ;; aarch64) arch=arm64 ;; esac
base=https://github.com/letkode/selves-cc/releases/latest/download
curl -fLO "$base/selves_${os}_${arch}" -O "$base/SHA256SUMS"
grep " selves_${os}_${arch}$" SHA256SUMS | shasum -a 256 -c -
install -D -m 755 "selves_${os}_${arch}" ~/.local/bin/selves
```

Then:

```bash
selves create work
selves run work            # log in once, then /exit
selves default work        # optional
cd ~/work && selves bind work
```

Add the line of [init](init.md) to your startup file, and check with `selves doctor`.
