import { copyFileSync, mkdirSync, readdirSync } from "node:fs";
import { execFileSync } from "node:child_process";
import { join } from "node:path";

// The vendored tree has only regular files and directories. Avoid recursive
// fs.cpSync, which can crash older Node 24 builds on Windows.
function copyVendor(source, target) {
  mkdirSync(target, { recursive: true });
  for (const entry of readdirSync(source, { withFileTypes: true })) {
    const from = join(source, entry.name);
    const to = join(target, entry.name);
    if (entry.isDirectory()) copyVendor(from, to);
    else if (entry.isFile()) copyFileSync(from, to);
    else throw new Error(`Unexpected noVNC vendor entry: ${from}`);
  }
}
copyVendor("vendor/novnc", ".generated/novnc");
function runNovncPatch() {
  const candidates = [
    ["python3", ["../internal/cage/novnc-patch.py", ".generated/novnc"]],
    ["python", ["../internal/cage/novnc-patch.py", ".generated/novnc"]],
    ["py", ["-3", "../internal/cage/novnc-patch.py", ".generated/novnc"]],
    ["uv", ["run", "python", "../internal/cage/novnc-patch.py", ".generated/novnc"]],
  ];
  for (const [bin, args] of candidates) {
    try {
      execFileSync(bin, args, { stdio: "inherit" });
      return;
    } catch (error) {
      if (error.code === "ENOENT") continue;
      throw error;
    }
  }
  console.error("Neither python3/python nor uv was found on PATH to run novnc-patch.py.");
  process.exitCode = 1;
}
runNovncPatch();
