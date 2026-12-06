#!/usr/bin/env bash
set -euo pipefail

stage=${1:?Usage: create-macos-dmg.sh STAGING_DIR [hdiutil options] OUTPUT.dmg}
shift
# hdiutil can underestimate the volume needed for Cage.app and its cloud kit.
# Use logical file sizes, round up to MiB, and leave room for filesystem metadata.
stage_kib=$(/usr/bin/du -Ask "$stage" | cut -f1)
image_mib=$(( (stage_kib + 1023) / 1024 + 128 ))

# On GitHub Actions macOS 15 runners, Spotlight (mds) or XProtect can transiently
# hold the temporary mount and return "Resource busy". Retry cleanly with detach.
out_dmg="${!#}"
for attempt in 1 2 3 4 5; do
  rm -f "$out_dmg"
  sync
  if hdiutil create -size "${image_mib}m" -fs HFS+ -srcfolder "$stage" -format UDZO "$@"; then
    exit 0
  fi
  echo "hdiutil create attempt ${attempt} hit transient busy error; detaching stale volumes and retrying..." >&2
  for dev in $(hdiutil info | awk '/\/Volumes\/HaizhuClaudeVM/ {print $1}' || true); do
    hdiutil detach -force "$dev" 2>/dev/null || true
  done
  sleep $(( attempt * 3 ))
done

echo "hdiutil create failed after 5 attempts." >&2
exit 1
