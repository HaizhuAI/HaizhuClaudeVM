#!/usr/bin/env bash
# Build complete Linux Desktop + CLI applications (.deb installer + x86_64/arm64 .tar.gz bundles)
set -euo pipefail
umask 022
cd "$(dirname "$0")/.."

version="$(tr -d '\r\n' < VERSION)"
deb_version="${version/-/\~}"
dist_dir="$PWD/_output/dist"
mkdir -p "$dist_dir"

echo "[Haizhu Linux Packager] 1/5 Building Web UI, Embedded VM Assets & Go Backends (amd64 + arm64)..."
node scripts/build-haizhu.mjs

lima_ver="$(tr -d '\r\n' < internal/limaembed/lima-version)"
tags="yq_noxml,yq_nolua,yq_noini,yq_nohcl,yq_notoml,yq_noprops,yq_nocsv,yq_nouri,yq_nobase64,yq_nosh,yq_noshell"
ldflags="-s -w -X github.com/Lee-xeo/Claude-Cage/internal/version.Version=${version} -X github.com/lima-vm/lima/v2/pkg/version.Version=${lima_ver}"
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -tags "$tags" -ldflags "$ldflags" -o _output/bin/haizhu-vm-linux-arm64 ./cmd/cage

echo "[Haizhu Linux Packager] 2/5 Compiling Native GTK3 + WebKit2GTK Desktop Window (cage-desktop)..."
mkdir -p _output/linux-amd64/app/licenses/mihomo
cc -std=c11 -O2 -Wall -Wextra -Wno-deprecated-declarations \
  "-DCAGE_VERSION=\"$version\"" desktop/linux/cage-desktop.c \
  $(pkg-config --cflags --libs gtk+-3.0 webkit2gtk-4.1 json-glib-1.0) \
  -o _output/linux-amd64/app/cage-desktop

echo "[Haizhu Linux Packager] 3/5 Bundling Mihomo Proxy Core (amd64 + arm64), Cloud Kit & Licenses..."
bash scripts/fetch-linux-proxy-core.sh
bash scripts/fetch-linux-proxy-core.sh --arch arm64

install -m 755 _output/bin/cage _output/linux-amd64/app/cage
install -m 755 _output/bin/cage _output/linux-amd64/app/haizhu-vm
install -m 755 _output/linux-deps/mihomo _output/linux-amd64/app/mihomo
cp _output/linux-deps/{LICENSE,NOTICE} _output/linux-amd64/app/licenses/mihomo/
node scripts/bundle-cloud-kit.mjs _output/linux-amd64/app
node scripts/collect-app-licenses.mjs _output/linux-amd64/app/licenses
printf '%s\n' "$version" > _output/linux-amd64/app/VERSION
cp README.md LICENSE NOTICE _output/linux-amd64/app/

_output/linux-amd64/app/cage-desktop --version
_output/linux-amd64/app/mihomo -v

echo "[Haizhu Linux Packager] 4/5 Packaging Debian/Ubuntu .deb Installer..."
stage="$(mktemp -d "$PWD/_output/linux-amd64/deb.XXXXXX")"
trap 'rm -rf "$stage"' EXIT
mkdir -p "$stage"/{DEBIAN,usr/bin,usr/lib/claude-cage,usr/share/applications,usr/share/icons/hicolor/512x512/apps,usr/share/doc/claude-cage}
cp -a _output/linux-amd64/app/. "$stage/usr/lib/claude-cage/"
ln -sf ../lib/claude-cage/cage "$stage/usr/bin/claude-cage"
ln -sf ../lib/claude-cage/haizhu-vm "$stage/usr/bin/haizhu-vm"
ln -sf ../lib/claude-cage/cage-desktop "$stage/usr/bin/cage-desktop"

cat > "$stage/usr/share/applications/io.github.haizhuai.HaizhuClaudeVM.desktop" <<'DESKTOP'
[Desktop Entry]
Type=Application
Name=HaizhuClaudeVM
Comment=Multi-Country Isolated Claude VM Sandbox & SSH Fingerprint Workbench
Exec=/usr/bin/cage-desktop
Icon=io.github.lee_xeo.Cage
Terminal=false
Categories=Development;Utility;Virtualization;
StartupWMClass=io.github.lee_xeo.Cage
DESKTOP
install -m 644 packaging/linux/io.github.lee_xeo.Cage.desktop "$stage/usr/share/applications/"
install -m 644 logo.png "$stage/usr/share/icons/hicolor/512x512/apps/io.github.lee_xeo.Cage.png"
install -m 644 README.md "$stage/usr/share/doc/claude-cage/README.md"
install -m 755 packaging/linux/install-update "$stage/usr/lib/claude-cage/install-update"
install -m 755 packaging/linux/preinst "$stage/DEBIAN/preinst"
install -m 755 packaging/linux/preinst "$stage/DEBIAN/prerm"

installed_size="$(du -sk "$stage/usr" | cut -f1)"
cat > "$stage/DEBIAN/control" <<EOF
Package: haizhu-claude-vm
Provides: claude-cage
Conflicts: claude-cage
Replaces: claude-cage
Version: $deb_version
Installed-Size: $installed_size
Section: devel
Priority: optional
Architecture: amd64
Maintainer: HaizhuAI <noreply@github.com>
Depends: libc6, libgtk-3-0t64 | libgtk-3-0, libwebkit2gtk-4.1-0 (>= 2.40), libjson-glib-1.0-0, libglib2.0-bin, ca-certificates
Recommends: qemu-system-x86, qemu-utils, ovmf, openssh-client, fonts-noto-core, fonts-noto-cjk
Homepage: https://github.com/HaizhuAI/HaizhuClaudeVM
Description: HaizhuClaudeVM — Multi-Country Pure VM Sandbox & SSH Fingerprint Suite
 Deeply customized from Claude-Cage. Combines isolated Linux & multi-language
 Windows QEMU VMs, exit-node native OS localization, zero-leak networking, and
 14-point SSH server consistency audit with snapshot-backed remediation.
EOF

chmod -R u+rwX,go+rX,go-w "$stage"
deb_out="$dist_dir/HaizhuClaudeVM-${version}-linux-amd64.deb"
dpkg-deb --root-owner-group --build "$stage" "$deb_out"

echo "[Haizhu Linux Packager] 5/5 Packaging Portable Linux amd64 & arm64 .tar.gz Bundles..."
tar_amd64_dir="$PWD/_output/linux-amd64/HaizhuClaudeVM-${version}-linux-amd64"
rm -rf "$tar_amd64_dir"
cp -a _output/linux-amd64/app "$tar_amd64_dir"
cat > "$tar_amd64_dir/start-desktop.sh" <<'SH'
#!/usr/bin/env bash
DIR="$(cd "$(dirname "$0")" && pwd)"
exec "$DIR/cage-desktop" "$@"
SH
chmod +x "$tar_amd64_dir/start-desktop.sh"
tar -czf "$dist_dir/HaizhuClaudeVM-${version}-linux-amd64.tar.gz" -C "$PWD/_output/linux-amd64" "HaizhuClaudeVM-${version}-linux-amd64"

tar_arm64_dir="$PWD/_output/linux-arm64/HaizhuClaudeVM-${version}-linux-arm64"
rm -rf "$tar_arm64_dir"
mkdir -p "$tar_arm64_dir/licenses/mihomo"
install -m 755 _output/bin/haizhu-vm-linux-arm64 "$tar_arm64_dir/haizhu-vm"
ln -sf haizhu-vm "$tar_arm64_dir/cage"
install -m 755 _output/linux-deps/arm64/mihomo "$tar_arm64_dir/mihomo"
cp _output/linux-deps/arm64/{LICENSE,NOTICE} "$tar_arm64_dir/licenses/mihomo/"
cp README.md LICENSE NOTICE "$tar_arm64_dir/"
printf '%s\n' "$version" > "$tar_arm64_dir/VERSION"
tar -czf "$dist_dir/HaizhuClaudeVM-${version}-linux-arm64.tar.gz" -C "$PWD/_output/linux-arm64" "HaizhuClaudeVM-${version}-linux-arm64"

ls -lh "$dist_dir"
