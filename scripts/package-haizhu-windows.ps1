#requires -Version 7.0
# Build complete Windows Desktop GUI Application + QEMU/Mihomo/OpenSSH/ConPTY/WebView2 Runtime + NSIS Setup.exe + Portable .zip
[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'
$repo = Split-Path $PSScriptRoot -Parent
Set-Location $repo

$version = (Get-Content 'VERSION' -Raw).Trim()
$numericVersion = if ($version -match '^(\d+\.\d+\.\d+)') { "$($Matches[1]).0" } else { '1.0.10.0' }
$distDir = Join-Path $repo '_output/dist'
$depsDir = Join-Path $repo '_output/windows-deps'
$stageDir = Join-Path $repo '_output/windows-stage'
$appDir = Join-Path $stageDir 'app'
$resDir = Join-Path $appDir 'resources'

if (Test-Path $stageDir) { Remove-Item -Recurse -Force $stageDir }
New-Item -ItemType Directory -Path $distDir, $depsDir, $resDir, (Join-Path $resDir 'runtime') -Force | Out-Null

Write-Host "[Haizhu Windows Packager] 1/6 Building Web UI, Embedded Lima/Tailnet Assets & Go Backends (x64 + arm64)..."
& node scripts/build-haizhu.mjs
if ($LASTEXITCODE -ne 0) { throw "build-haizhu.mjs failed" }

Copy-Item '_output/bin/cage.exe' (Join-Path $resDir 'cage.exe') -Force
Copy-Item '_output/bin/cage.exe' (Join-Path $resDir 'haizhu-vm.exe') -Force

# Also build Windows ARM64 CLI/Server binary
$limaVer = (Get-Content 'internal/limaembed/lima-version' -Raw).Trim()
$winTags = 'external_hcs,external_wsl2,yq_noxml,yq_nolua,yq_noini,yq_nohcl,yq_notoml,yq_noprops,yq_nocsv,yq_nouri,yq_nobase64,yq_nosh,yq_noshell'
$ldflags = "-s -w -X github.com/Lee-xeo/Claude-Cage/internal/version.Version=$version -X github.com/lima-vm/lima/v2/pkg/version.Version=$limaVer"
$env:GOOS = 'windows'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'
& go build -trimpath -tags $winTags -ldflags $ldflags -o '_output/bin/haizhu-vm-windows-arm64.exe' ./cmd/cage
if ($LASTEXITCODE -ne 0) { throw "go build windows/arm64 failed" }
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue

Write-Host "[Haizhu Windows Packager] 2/6 Publishing Native C#/.NET WebView2 Desktop GUI (Cage.exe / HaizhuClaudeVM.exe)..."
& dotnet publish 'desktop/windows/Cage.Windows.csproj' -c Release -r win-x64 --self-contained true `
  -p:EnableWindowsTargeting=true `
  -p:PublishSingleFile=true `
  -p:RestorePackagesWithLockFile=false `
  -p:RestoreLockedMode=false `
  "-p:Version=$numericVersion" `
  "-p:InformationalVersion=$version" `
  -o $appDir
if ($LASTEXITCODE -ne 0) { throw "dotnet publish Cage.Windows.csproj failed" }
Get-ChildItem -LiteralPath $appDir -File | Where-Object { $_.Extension -in @('.pdb', '.xml') } | Remove-Item -Force
Copy-Item (Join-Path $appDir 'Cage.exe') (Join-Path $appDir 'HaizhuClaudeVM.exe') -Force

Write-Host "[Haizhu Windows Packager] 3/6 Downloading & Verifying Bundled Windows Runtimes (Mihomo, OpenSSH, ConPTY, QEMU, WebView2)..."
$deps = Get-Content 'packaging/windows/dependencies.json' -Raw | ConvertFrom-Json
$sevenZip = (Get-Command '7z.exe', '7z' -ErrorAction Stop | Select-Object -First 1).Source

function Fetch-Pinned([object]$item) {
    $dst = Join-Path $depsDir $item.file
    if (-not (Test-Path $dst)) {
        Write-Host "  Downloading $($item.file)..."
        & curl.exe --fail --location --retry 3 --connect-timeout 20 -o $dst $item.url
        if ($LASTEXITCODE -ne 0) { throw "Failed to download $($item.url)" }
    }
    $alg = if ($item.algorithm) { $item.algorithm } else { 'SHA256' }
    $got = (Get-FileHash -LiteralPath $dst -Algorithm $alg).Hash.ToLowerInvariant()
    if ($got -ne $item.hash.ToLowerInvariant()) {
        throw "Hash mismatch for $($item.file): got $got, expected $($item.hash)"
    }
    return $dst
}

# Mihomo
$mihomoZip = Fetch-Pinned $deps.mihomo
$mihomoTmp = Join-Path $stageDir 'mihomo'
& $sevenZip x -y "-o$mihomoTmp" $mihomoZip | Out-Null
$mihomoExe = Get-ChildItem -Path $mihomoTmp -Filter '*.exe' -Recurse | Select-Object -First 1
Copy-Item $mihomoExe.FullName (Join-Path $resDir 'mihomo.exe') -Force

# OpenSSH client
$sshZip = Fetch-Pinned $deps.openssh
$sshTmp = Join-Path $stageDir 'openssh'
& $sevenZip x -y "-o$sshTmp" $sshZip | Out-Null
$sshTarget = Join-Path $resDir 'runtime/openssh'
Copy-Item (Join-Path $sshTmp 'OpenSSH-Win64') $sshTarget -Recurse -Force
foreach ($srv in @('sshd.exe', 'sshd-session.exe', 'sshd-auth.exe', 'install-sshd.ps1', 'uninstall-sshd.ps1')) {
    Remove-Item (Join-Path $sshTarget $srv) -Force -ErrorAction SilentlyContinue
}

# ConPTY
$conptyPkg = Fetch-Pinned $deps.conpty
$conptyTmp = Join-Path $stageDir 'conpty'
& $sevenZip x -y "-o$conptyTmp" $conptyPkg | Out-Null
$conptyTarget = Join-Path $resDir 'runtime/conpty'
New-Item -ItemType Directory -Path $conptyTarget -Force | Out-Null
Copy-Item (Join-Path $conptyTmp 'runtimes/win-x64/native/conpty.dll') (Join-Path $conptyTarget 'conpty.dll') -Force
Copy-Item (Join-Path $conptyTmp 'build/native/runtimes/x64/OpenConsole.exe') (Join-Path $conptyTarget 'OpenConsole.exe') -Force

# QEMU x86_64 Windows runtime + UEFI firmware
$qemuInstaller = Fetch-Pinned $deps.qemu
$qemuTarget = Join-Path $resDir 'runtime/qemu'
New-Item -ItemType Directory -Path $qemuTarget -Force | Out-Null
& $sevenZip x -y "-o$qemuTarget" $qemuInstaller | Out-Null
Remove-Item (Join-Path $qemuTarget '$PLUGINSDIR') -Recurse -Force -ErrorAction SilentlyContinue
Remove-Item (Join-Path $qemuTarget 'qemu-uninstall.exe') -Force -ErrorAction SilentlyContinue
# Keep x86_64 + i386 QEMU system & qemu-img + UEFI edk2 firmware; prune unused guest arch emulators to keep installer lean
Get-ChildItem -Path $qemuTarget -Filter 'qemu-system-*.exe' | Where-Object { $_.Name -notin @('qemu-system-x86_64.exe', 'qemu-system-x86_64w.exe') } | Remove-Item -Force
Get-ChildItem -Path (Join-Path $qemuTarget 'share') -File -ErrorAction SilentlyContinue |
    Where-Object { $_.Name -match '^edk2-(?:aarch64|arm|loongarch64|riscv)-.*\.fd$' } | Remove-Item -Force

# WebView2 Evergreen Bootstrapper
$wv2 = Fetch-Pinned $deps.webview2
Copy-Item $wv2 (Join-Path $resDir 'runtime/MicrosoftEdgeWebView2RuntimeInstallerX64.exe') -Force

Write-Host "[Haizhu Windows Packager] 4/6 Bundling Cloud Kit, Licenses & Manifest..."
& node scripts/bundle-cloud-kit.mjs $resDir
& node scripts/collect-app-licenses.mjs (Join-Path $resDir 'licenses')
Copy-Item 'packaging/windows/dependencies.json' (Join-Path $resDir 'dependencies.json') -Force
Copy-Item 'README.md' (Join-Path $appDir 'README.md') -Force
Copy-Item 'packaging/windows/README.txt' (Join-Path $appDir 'README.txt') -Force
Copy-Item 'LICENSE' (Join-Path $appDir 'LICENSE.txt') -Force
[IO.File]::WriteAllText((Join-Path $appDir 'Cage.install-id'), 'io.github.lee-xeo.claude-cage')
[IO.File]::WriteAllText((Join-Path $appDir 'version.txt'), $version)
[IO.File]::WriteAllText((Join-Path $appDir 'DEVELOPMENT-BUILD.txt'), "Unsigned community release ($version). Automatic upstream update installation is disabled.`n")

$manifest = Join-Path $appDir 'Cage.install-files.json'
$files = @(Get-ChildItem -LiteralPath $appDir -File -Recurse -Force | Where-Object FullName -ne $manifest)
$ownership = foreach ($f in $files) {
    @{
        path = [IO.Path]::GetRelativePath($appDir, $f.FullName).Replace('\', '/')
        sha256 = (Get-FileHash -LiteralPath $f.FullName -Algorithm SHA256).Hash.ToLowerInvariant()
    }
}
@{ version = 1; files = @($ownership | Sort-Object path) } | ConvertTo-Json -Depth 4 | Set-Content -LiteralPath $manifest -Encoding utf8

Write-Host "[Haizhu Windows Packager] 5/6 Building NSIS Windows Setup Installer (.exe)..."
$makeNSIS = Get-Command 'makensis.exe', 'makensis' -ErrorAction SilentlyContinue | Select-Object -First 1
if (-not $makeNSIS) {
    & (Join-Path $PSScriptRoot 'install-nsis.ps1') -Destination $env:RUNNER_TEMP
    $makeNSIS = Get-Command (Join-Path $env:RUNNER_TEMP 'nsis-3.13/makensis.exe') -ErrorAction Stop
}
$setupOut = Join-Path $distDir "HaizhuClaudeVM-$version-windows-x64-setup.exe"
& $makeNSIS.Source '/V2' '/INPUTCHARSET' 'UTF8' "/DAPP_DIR=$appDir" "/DVERSION=$version" "/DVERSION_NUMERIC=$numericVersion" "/DOUTPUT_FILE=$setupOut" "/DFILE_MANIFEST=$manifest" 'packaging/windows/Cage.nsi'
if ($LASTEXITCODE -ne 0) { throw "makensis failed" }

Write-Host "[Haizhu Windows Packager] 6/6 Creating Portable Windows x64 & ARM64 .zip Archives..."
$portableZip = Join-Path $distDir "HaizhuClaudeVM-$version-windows-x64-portable.zip"
& $sevenZip a -tzip -mx=7 $portableZip "$appDir\*" | Out-Null
if ($LASTEXITCODE -ne 0) { throw "7z portable archive failed" }

$armStage = Join-Path $stageDir "HaizhuClaudeVM-$version-windows-arm64"
$armRes = Join-Path $armStage 'resources'
New-Item -ItemType Directory -Path $armRes -Force | Out-Null
& dotnet publish 'desktop/windows/Cage.Windows.csproj' -c Release -r win-arm64 --self-contained true `
  -p:EnableWindowsTargeting=true `
  -p:PublishSingleFile=true `
  -p:RestorePackagesWithLockFile=false `
  -p:RestoreLockedMode=false `
  "-p:Version=$numericVersion" `
  "-p:InformationalVersion=$version" `
  -o $armStage
if ($LASTEXITCODE -ne 0) { throw "dotnet publish win-arm64 failed" }
Get-ChildItem -LiteralPath $armStage -File | Where-Object { $_.Extension -in @('.pdb', '.xml') } | Remove-Item -Force
Copy-Item (Join-Path $armStage 'Cage.exe') (Join-Path $armStage 'HaizhuClaudeVM.exe') -Force
Copy-Item '_output/bin/haizhu-vm-windows-arm64.exe' (Join-Path $armRes 'cage.exe') -Force
Copy-Item '_output/bin/haizhu-vm-windows-arm64.exe' (Join-Path $armRes 'haizhu-vm.exe') -Force
& node scripts/bundle-cloud-kit.mjs $armRes
Copy-Item (Join-Path $resDir 'licenses') (Join-Path $armRes 'licenses') -Recurse -Force
Copy-Item 'README.md', 'LICENSE', 'NOTICE' $armStage -Force
[IO.File]::WriteAllText((Join-Path $armStage 'version.txt'), $version)
[IO.File]::WriteAllText((Join-Path $armStage 'DEVELOPMENT-BUILD.txt'), "Unsigned community release ($version). Automatic upstream update installation is disabled.`n")
$armZip = Join-Path $distDir "HaizhuClaudeVM-$version-windows-arm64.zip"
& $sevenZip a -tzip -mx=7 $armZip "$armStage\*" | Out-Null
if ($LASTEXITCODE -ne 0) { throw "7z arm64 archive failed" }

Get-ChildItem $distDir | Select-Object Name, @{N='SizeMB';E={[math]::Round($_.Length/1MB, 2)}} | Format-Table -AutoSize
