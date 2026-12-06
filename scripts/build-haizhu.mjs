#!/usr/bin/env node
// Cross-platform HaizhuClaudeVM (Claude-Cage customized) builder for Windows, Linux, and macOS.
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";
import zlib from "node:zlib";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
process.chdir(root);

const args = new Set(process.argv.slice(2));
const skipUI = args.has("--skip-ui");
const crossLinux = args.has("--cross-linux");
const crossWindows = args.has("--cross-windows");

function log(msg) {
  console.log(`\x1b[36m[HaizhuClaudeVM Build]\x1b[0m ${msg}`);
}

function run(cmd, cmdArgs, opts = {}) {
  execFileSync(cmd, cmdArgs, { stdio: "inherit", ...opts });
}

function copyRecursive(src, dst) {
  const st = fs.statSync(src);
  if (st.isDirectory()) {
    fs.mkdirSync(dst, { recursive: true });
    for (const entry of fs.readdirSync(src)) {
      copyRecursive(path.join(src, entry), path.join(dst, entry));
    }
  } else {
    fs.mkdirSync(path.dirname(dst), { recursive: true });
    fs.copyFileSync(src, dst);
  }
}

function gzipFile(src, dst) {
  const raw = fs.readFileSync(src);
  const gz = zlib.gzipSync(raw, { level: 9 });
  fs.mkdirSync(path.dirname(dst), { recursive: true });
  fs.writeFileSync(dst, gz);
}

// 1. Sync VERSION across package manifests
const version = fs.readFileSync("VERSION", "utf8").trim();
log(`Syncing version = ${version}`);
for (const pkgRel of ["package.json", "ui/package.json", "www/package.json"]) {
  if (fs.existsSync(pkgRel)) {
    const pkg = JSON.parse(fs.readFileSync(pkgRel, "utf8"));
    if (pkg.version !== version) {
      pkg.version = version;
      fs.writeFileSync(pkgRel, JSON.stringify(pkg, null, 2) + "\n");
    }
  }
}

// 2. Materialize Git 120000 symlink stubs across Windows checkouts or tarballs
const KNOWN_SYMLINK_PATHS = [
  "third_party/lima/pkg/cidata/cloud-config.yaml",
  "third_party/lima/pkg/limayaml/default.yaml",
  "third_party/lima/templates/_images/fedora.yaml",
  "third_party/lima/templates/_images/freebsd.yaml",
  "third_party/lima/templates/_images/macos.yaml",
  "third_party/lima/templates/_images/opensuse-leap.yaml",
  "third_party/lima/templates/_images/ubuntu-lts.yaml",
  "third_party/lima/templates/_images/ubuntu.yaml",
  "third_party/lima/templates/almalinux.yaml",
  "third_party/lima/templates/alpine.yaml",
  "third_party/lima/templates/centos-stream.yaml",
  "third_party/lima/templates/debian.yaml",
  "third_party/lima/templates/experimental/almalinux-kitten.yaml",
  "third_party/lima/templates/experimental/freebsd-current.yaml",
  "third_party/lima/templates/experimental/ubuntu-next.yaml",
  "third_party/lima/templates/fedora.yaml",
  "third_party/lima/templates/freebsd.yaml",
  "third_party/lima/templates/homebrew-linux.yaml",
  "third_party/lima/templates/macos.yaml",
  "third_party/lima/templates/opensuse-leap.yaml",
  "third_party/lima/templates/opensuse.yaml",
  "third_party/lima/templates/oraclelinux.yaml",
  "third_party/lima/templates/rocky.yaml",
  "third_party/lima/templates/ubuntu-lts.yaml",
  "third_party/lima/templates/ubuntu.yaml",
  "third_party/lima/templates/windows.yaml",
];
{
  let fixed = 0;
  for (const relPath of KNOWN_SYMLINK_PATHS) {
    const srcPath = path.join(root, relPath);
    if (!fs.existsSync(srcPath)) continue;
    const st = fs.lstatSync(srcPath);
    if (st.isSymbolicLink() || st.size > 260) continue;
    const raw = fs.readFileSync(srcPath, "utf8").trim();
    if (raw.includes("\n")) continue;
    const targetAbs = path.resolve(path.dirname(srcPath), raw);
    if (fs.existsSync(targetAbs)) {
      fs.rmSync(srcPath, { recursive: true, force: true });
      copyRecursive(targetAbs, srcPath);
      fixed++;
    }
  }
  if (fixed > 0) log(`Materialized ${fixed} symlink stub(s) for go:embed.`);
}

// 3. Build Workbench UI into internal/workbench/web/
if (!skipUI || !fs.existsSync("internal/workbench/web/index.html")) {
  log("Building Preact/Vite Workbench UI...");
  const npmCmd = process.platform === "win32" ? "npm.cmd" : "npm";
  if (!fs.existsSync("ui/node_modules")) {
    run(npmCmd, ["--prefix", "ui", "install", "--no-audit", "--no-fund"], { shell: process.platform === "win32" });
  }
  run(npmCmd, ["--prefix", "ui", "run", "build"], { shell: process.platform === "win32" });
}

// 4. Build embedded Lima guestagent + templates
const limaVersion = fs.readFileSync("internal/limaembed/lima-version", "utf8").trim();
const limaAssets = path.join(root, "internal/limaembed/assets");
fs.mkdirSync(limaAssets, { recursive: true });

for (const [goarch, guestArch] of [["amd64", "x86_64"], ["arm64", "aarch64"]]) {
  const outBin = path.join(root, "_output/tmp", `lima-guestagent.Linux-${guestArch}`);
  fs.mkdirSync(path.dirname(outBin), { recursive: true });
  log(`Building lima-guestagent (linux/${goarch})...`);
  run(
    "go",
    [
      "build",
      "-trimpath",
      "-ldflags",
      `-s -w -X github.com/lima-vm/lima/v2/pkg/version.Version=${limaVersion}`,
      "-o",
      outBin,
      "github.com/lima-vm/lima/v2/cmd/lima-guestagent",
    ],
    { env: { ...process.env, GOOS: "linux", GOARCH: goarch, CGO_ENABLED: "0" } },
  );
  gzipFile(outBin, path.join(limaAssets, `lima-guestagent.Linux-${guestArch}.gz`));
  fs.rmSync(outBin, { force: true });
}

const dstTemplates = path.join(limaAssets, "templates");
fs.rmSync(dstTemplates, { recursive: true, force: true });
copyRecursive(path.join(root, "third_party/lima/templates"), dstTemplates);

// 5. Build embedded tailnet guest binaries
const tailnetAssets = path.join(root, "internal/tailnetassets/assets");
fs.mkdirSync(tailnetAssets, { recursive: true });
for (const goarch of ["amd64", "arm64"]) {
  const outBin = path.join(root, "_output/tmp", `cage-tailnet-linux-${goarch}`);
  log(`Building cage-tailnet (linux/${goarch})...`);
  run(
    "go",
    ["build", "-trimpath", "-ldflags", "-s -w", "-o", outBin, "."],
    {
      cwd: path.join(root, "tools/tailnet"),
      env: { ...process.env, GOOS: "linux", GOARCH: goarch, CGO_ENABLED: "0" },
    },
  );
  gzipFile(outBin, path.join(tailnetAssets, `cage-tailnet-linux-${goarch}.gz`));
  fs.rmSync(outBin, { force: true });
}

// 6. Compile host binary (and optional Linux binary)
const baseTags = "yq_noxml,yq_nolua,yq_noini,yq_nohcl,yq_notoml,yq_noprops,yq_nocsv,yq_nouri,yq_nobase64,yq_nosh,yq_noshell";
const ldflags = `-s -w -X github.com/Lee-xeo/Claude-Cage/internal/version.Version=${version} -X github.com/lima-vm/lima/v2/pkg/version.Version=${limaVersion}`;

fs.mkdirSync(path.join(root, "_output/bin"), { recursive: true });

if (process.platform === "win32") {
  const winTags = `${baseTags},external_hcs,external_wsl2`;
  log("Building HaizhuClaudeVM Windows amd64 backend (_output/bin/cage.exe & haizhu-vm.exe)...");
  run(
    "go",
    ["build", "-trimpath", "-tags", winTags, "-ldflags", ldflags, "-o", "_output/bin/cage.exe", "./cmd/cage"],
    { env: { ...process.env, GOOS: "windows", GOARCH: "amd64", CGO_ENABLED: "0" } },
  );
  fs.copyFileSync("_output/bin/cage.exe", "_output/bin/haizhu-vm.exe");
  run("_output/bin/cage.exe", ["verify-vm-assets"]);
  run("_output/bin/cage.exe", ["verify-web-assets"]);
} else {
  const cgo = process.platform === "darwin" ? "1" : "0";
  log(`Building HaizhuClaudeVM ${process.platform} backend (_output/bin/cage & haizhu-vm)...`);
  run(
    "go",
    ["build", "-trimpath", "-tags", baseTags, "-ldflags", ldflags, "-o", "_output/bin/cage", "./cmd/cage"],
    { env: { ...process.env, CGO_ENABLED: cgo } },
  );
  if (process.platform === "darwin") {
    run("codesign", ["-f", "--entitlements", "third_party/lima/vz.entitlements", "-s", "-", "_output/bin/cage"]);
  }
  fs.rmSync("_output/bin/haizhu-vm", { force: true });
  fs.copyFileSync("_output/bin/cage", "_output/bin/haizhu-vm");
  if (process.platform === "darwin") {
    run("codesign", ["-f", "--entitlements", "third_party/lima/vz.entitlements", "-s", "-", "_output/bin/haizhu-vm"]);
  }
  run("_output/bin/cage", ["verify-vm-assets"]);
  run("_output/bin/cage", ["verify-web-assets"]);
}

if (crossLinux || process.platform === "win32") {
  log("Cross-compiling HaizhuClaudeVM Linux amd64 backend (_output/bin/haizhu-vm-linux-amd64)...");
  run(
    "go",
    ["build", "-trimpath", "-tags", baseTags, "-ldflags", ldflags, "-o", "_output/bin/haizhu-vm-linux-amd64", "./cmd/cage"],
    { env: { ...process.env, GOOS: "linux", GOARCH: "amd64", CGO_ENABLED: "0" } },
  );
}

if (crossWindows && process.platform !== "win32") {
  const winTags = `${baseTags},external_hcs,external_wsl2`;
  log("Cross-compiling HaizhuClaudeVM Windows amd64 backend (_output/bin/haizhu-vm-windows-amd64.exe)...");
  run(
    "go",
    ["build", "-trimpath", "-tags", winTags, "-ldflags", ldflags, "-o", "_output/bin/haizhu-vm-windows-amd64.exe", "./cmd/cage"],
    { env: { ...process.env, GOOS: "windows", GOARCH: "amd64", CGO_ENABLED: "0" } },
  );
}

log(`Build succeeded! Version: ${version}`);
