#!/usr/bin/env bash
# Build native macOS Cocoa + WebKit .app bundles and .dmg disk images for BOTH Apple Silicon (arm64) and Intel (x86_64)
set -euo pipefail
cd "$(dirname "$0")/.."

if [[ "$(uname -s)" != Darwin ]]; then
  echo "macOS .app and .dmg packages must be built on Darwin." >&2
  exit 1
fi

version="$(tr -d '\r\n' < VERSION)"
short_version="$(printf '%s' "$version" | sed -E 's/^([0-9]+\.[0-9]+\.[0-9]+).*/\1/')"
build_version="${CAGE_BUILD_NUMBER:-1}"
lima_ver="$(tr -d '\r\n' < internal/limaembed/lima-version)"
tags="yq_noxml,yq_nolua,yq_noini,yq_nohcl,yq_notoml,yq_noprops,yq_nocsv,yq_nouri,yq_nobase64,yq_nosh,yq_noshell"
ldflags="-s -w -X github.com/Lee-xeo/Claude-Cage/internal/version.Version=${version} -X github.com/lima-vm/lima/v2/pkg/version.Version=${lima_ver}"

export MACOSX_DEPLOYMENT_TARGET=14.0
# Prevent Spotlight indexing on macOS CI runners from locking temporary DMG mounts ("Resource busy")
sudo mdutil -a -i off >/dev/null 2>&1 || true
dist_dir="$PWD/_output/dist"
mkdir -p "$dist_dir" _output/macos-work

echo "[Haizhu macOS Packager] 1/4 Building Shared Web UI, Embedded Lima Guest Agents, Tailnet & Licenses..."
node scripts/build-haizhu.mjs

mkdir -p _output/macos-work/shared-res/licenses
node scripts/bundle-cloud-kit.mjs _output/macos-work/shared-res
node scripts/collect-app-licenses.mjs _output/macos-work/shared-res/licenses

xcrun swiftc desktop/Icon.swift -o _output/macos-work/cage-icon
_output/macos-work/cage-icon logo.png _output/macos-work/Cage.iconset
iconutil -c icns _output/macos-work/Cage.iconset -o _output/macos-work/Cage.icns

build_one_mac_arch() {
  local go_arch="$1"      # arm64 | amd64
  local swift_arch="$2"   # arm64 | x86_64
  local label="$3"        # arm64 | x64
  local chip_zh="$4"

  echo "[Haizhu macOS Packager] Building macOS ${label} (${swift_arch}) Native App & DMG..."
  local stage
  stage="$(mktemp -d "${TMPDIR:-/tmp}/haizhu-mac-${label}.XXXXXX")"
  local bundle="$stage/HaizhuClaudeVM.app"
  mkdir -p "$bundle/Contents/MacOS" "$bundle/Contents/Resources/licenses/mihomo"

  # 1. Fetch matching Mihomo proxy core (darwin-arm64 or darwin-amd64)
  CAGE_CORE_ARCH="$swift_arch" bash scripts/fetch-proxy-core.sh
  cp _output/proxy-core/mihomo "$bundle/Contents/Resources/mihomo"
  cp _output/proxy-core/LICENSE _output/proxy-core/NOTICE "$bundle/Contents/Resources/licenses/mihomo/"

  # 2. Compile Go + Apple Virtualization.framework (vz CGO) backend for target arch
  GOOS=darwin GOARCH="$go_arch" CGO_ENABLED=1 \
    CC="clang -arch ${swift_arch}" \
    CGO_CFLAGS="-arch ${swift_arch} -mmacosx-version-min=14.0" \
    CGO_LDFLAGS="-arch ${swift_arch} -mmacosx-version-min=14.0" \
    go build -trimpath -tags "$tags" -ldflags "$ldflags" \
    -o "$bundle/Contents/Resources/cage" ./cmd/cage
  ln -sf cage "$bundle/Contents/Resources/haizhu-vm"

  # 3. Compile Native Swift Cocoa + WKWebView Desktop GUI for target arch
  xcrun swiftc -O -target "${swift_arch}-apple-macosx14.0" -parse-as-library \
    -framework Cocoa -framework WebKit -framework Security -framework LocalAuthentication -framework UserNotifications \
    desktop/Cage.swift desktop/InterfaceLanguage.swift desktop/MacKeyboard.swift \
    desktop/NativeInput.swift desktop/Updates.swift desktop/AccountDevice.swift \
    -o "$bundle/Contents/MacOS/Cage"

  xcrun swiftc -O -target "${swift_arch}-apple-macosx14.0" -parse-as-library \
    -framework Cocoa -framework Security \
    desktop/Updates.swift desktop/UpdateInstaller.swift \
    -o "$bundle/Contents/Resources/CageUpdateInstaller"

  # 4. Copy shared cloud-kit, licenses & icns icon
  cp -R _output/macos-work/shared-res/. "$bundle/Contents/Resources/"
  cp _output/macos-work/Cage.icns "$bundle/Contents/Resources/Cage.icns"

  cat > "$bundle/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleName</key><string>HaizhuClaudeVM</string>
<key>CFBundleDisplayName</key><string>HaizhuClaudeVM</string>
<key>CFBundleIdentifier</key><string>io.github.haizhuai.claude-vm</string>
<key>CFBundleVersion</key><string>${build_version}</string>
<key>CFBundleShortVersionString</key><string>${short_version}</string>
<key>CageVersion</key><string>${version}</string>
<key>CFBundleExecutable</key><string>Cage</string>
<key>CFBundleIconFile</key><string>Cage</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>LSMinimumSystemVersion</key><string>14.0</string>
<key>NSHighResolutionCapable</key><true/>
<key>NSMicrophoneUsageDescription</key><string>HaizhuClaudeVM only uses your microphone when an application inside the isolated VM requests audio input.</string>
<key>NSAppTransportSecurity</key><dict><key>NSAllowsLocalNetworking</key><true/></dict>
</dict></plist>
PLIST

  xattr -cr "$bundle" || true
  codesign --force --sign - --entitlements third_party/lima/vz.entitlements "$bundle/Contents/Resources/cage"
  codesign --force --sign - "$bundle/Contents/Resources/mihomo"
  codesign --force --sign - "$bundle/Contents/Resources/CageUpdateInstaller"
  codesign --force --sign - --entitlements packaging/macos/cage-app.entitlements "$bundle/Contents/MacOS/Cage"
  codesign --force --sign - --entitlements packaging/macos/cage-app.entitlements "$bundle"
  codesign --verify --deep --strict "$bundle"

  # 5. Export .app.zip and .dmg installer
  ditto -c -k --keepParent "$bundle" "$dist_dir/HaizhuClaudeVM-${version}-macos-${label}-app.zip"

  local dmg_stage="$stage/dmg"
  mkdir -p "$dmg_stage"
  ditto "$bundle" "$dmg_stage/HaizhuClaudeVM.app"
  ln -s /Applications "$dmg_stage/Applications"
  cat > "$dmg_stage/安装说明 - Read Me.txt" <<EOF
HaizhuClaudeVM (${version}) — 多国纯净版 Claude 隔离虚拟机与 SSH 指纹体检工作台

1. 将 HaizhuClaudeVM.app 拖入 Applications（应用程序）文件夹。
2. 首次打开如遇 macOS 未公证提示，可在终端运行：
   sudo xattr -rd com.apple.quarantine /Applications/HaizhuClaudeVM.app
3. 支持适用设备：${chip_zh}（macOS 14.0 及以上）。
   若需运行多国 x86_64 Linux / Windows 11 QEMU 魔盒，建议同时安装 Homebrew QEMU：brew install qemu

开源仓库：https://github.com/HaizhuAI/HaizhuClaudeVM
EOF

  bash scripts/create-macos-dmg.sh "$dmg_stage" -volname "HaizhuClaudeVM" -ov "$dist_dir/HaizhuClaudeVM-${version}-macos-${label}.dmg"
  rm -rf "$stage"
}

build_one_mac_arch "arm64" "arm64" "arm64" "Apple Silicon (M1/M2/M3/M4) Mac"
build_one_mac_arch "amd64" "x86_64" "x64" "Intel x86_64 Mac"

ls -lh "$dist_dir"
