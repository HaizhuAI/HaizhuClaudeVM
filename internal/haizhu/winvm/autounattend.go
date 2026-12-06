package winvm

import (
	"fmt"
	"strings"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/iso9660"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
)

type winRegionMeta struct {
	UILang      string
	InputLocale string
	TimeZone    string
	GeoID       int
}

var winRegionTable = map[string]winRegionMeta{
	"US-CA": {"en-US", "0409:00000409", "Pacific Standard Time", 244},
	"US-WA": {"en-US", "0409:00000409", "Pacific Standard Time", 244},
	"US-NY": {"en-US", "0409:00000409", "Eastern Standard Time", 244},
	"US-IL": {"en-US", "0409:00000409", "Central Standard Time", 244},
	"GB":    {"en-GB", "0809:00000809", "GMT Standard Time", 242},
	"CA":    {"en-CA", "1009:00000409", "Eastern Standard Time", 39},
	"CA-QC": {"fr-CA", "0c0c:00011009", "Eastern Standard Time", 39},
	"AU":    {"en-AU", "0c09:00000409", "AUS Eastern Standard Time", 12},
	"NZ":    {"en-NZ", "1409:00000409", "New Zealand Standard Time", 183},
	"SG":    {"en-SG", "4809:00000409", "Singapore Standard Time", 215},
	"JP":    {"ja-JP", "0411:00000411", "Tokyo Standard Time", 122},
	"KR":    {"ko-KR", "0412:00000412", "Korea Standard Time", 134},
	"TW":    {"zh-TW", "0404:00000404", "Taipei Standard Time", 237},
	"DE":    {"de-DE", "0407:00000407", "W. Europe Standard Time", 94},
	"AT":    {"de-AT", "0c07:00000407", "W. Europe Standard Time", 14},
	"CH":    {"de-CH", "0807:00000807", "W. Europe Standard Time", 223},
	"FR":    {"fr-FR", "040c:0000040c", "Romance Standard Time", 84},
	"NL":    {"nl-NL", "0413:00020409", "W. Europe Standard Time", 176},
	"SE":    {"sv-SE", "041d:0000041d", "W. Europe Standard Time", 221},
	"ES":    {"es-ES", "0c0a:0000040a", "Romance Standard Time", 217},
	"IT":    {"it-IT", "0410:00000410", "W. Europe Standard Time", 118},
	"BR":    {"pt-BR", "0416:00010416", "E. South America Standard Time", 32},
	"PT":    {"pt-PT", "0816:00000816", "GMT Standard Time", 193},
	"IN":    {"en-IN", "4009:00004009", "India Standard Time", 113},
	"IE":    {"en-IE", "1809:00001809", "GMT Standard Time", 68},
}

// ResolveWindowsRegion maps a Box's LocaleConfig + optional explicit WindowsLangSKU to Windows unattended settings.
func ResolveWindowsRegion(loc store.LocaleConfig, skuOverride string) (uiLang, sysLocale, inputLocale, winTZ string, geoID int) {
	meta, ok := winRegionTable[strings.ToUpper(loc.RegionCode)]
	if !ok {
		meta, ok = winRegionTable[strings.ToUpper(loc.CountryCode)]
	}
	if !ok {
		meta = winRegionTable["US-CA"]
	}
	uiLang = meta.UILang
	if strings.TrimSpace(skuOverride) != "" {
		uiLang = strings.TrimSpace(skuOverride)
	}
	sysLocale = meta.UILang
	inputLocale = meta.InputLocale
	winTZ = ianaToWindowsTZ(loc.Timezone, meta.TimeZone)
	return uiLang, sysLocale, inputLocale, winTZ, meta.GeoID
}

func ianaToWindowsTZ(iana, fallback string) string {
	table := map[string]string{
		"America/Los_Angeles": "Pacific Standard Time",
		"America/New_York":    "Eastern Standard Time",
		"America/Chicago":     "Central Standard Time",
		"America/Denver":      "Mountain Standard Time",
		"America/Toronto":     "Eastern Standard Time",
		"America/Vancouver":   "Pacific Standard Time",
		"America/Sao_Paulo":   "E. South America Standard Time",
		"Europe/London":       "GMT Standard Time",
		"Europe/Dublin":       "GMT Standard Time",
		"Europe/Berlin":       "W. Europe Standard Time",
		"Europe/Amsterdam":    "W. Europe Standard Time",
		"Europe/Zurich":       "W. Europe Standard Time",
		"Europe/Stockholm":    "W. Europe Standard Time",
		"Europe/Rome":         "W. Europe Standard Time",
		"Europe/Paris":        "Romance Standard Time",
		"Europe/Madrid":       "Romance Standard Time",
		"Asia/Tokyo":          "Tokyo Standard Time",
		"Asia/Seoul":          "Korea Standard Time",
		"Asia/Taipei":         "Taipei Standard Time",
		"Asia/Singapore":      "Singapore Standard Time",
		"Asia/Kolkata":        "India Standard Time",
		"Australia/Sydney":    "AUS Eastern Standard Time",
		"Pacific/Auckland":    "New Zealand Standard Time",
	}
	if v, ok := table[strings.TrimSpace(iana)]; ok {
		return v
	}
	return fallback
}

// BuildSeedISO writes an OEMDRV ISO9660 image containing Autounattend.xml and provision-windows.ps1.
// Windows Setup automatically detects Autounattend.xml on any attached CD-ROM drive root.
func BuildSeedISO(outputISOPath string, box store.Box, sshPubKey string, password string) (string, string, error) {
	if password == "" {
		password = "ClaudeVM!2026"
	}
	xmlText := RenderAutounattendXML(box, password)
	ps1Text := RenderProvisionPS1(box, sshPubKey)
	err := iso9660.WriteISO(outputISOPath, "OEMDRV", []iso9660.FileEntry{
		{Name: "Autounattend.xml", Content: []byte(xmlText)},
		{Name: "provision-windows.ps1", Content: []byte(ps1Text)},
	})
	return xmlText, ps1Text, err
}

// RenderAutounattendXML produces a complete UEFI GPT + VirtIO + TPM-Bypass + Region-Aligned Windows 11/10/Server unattended file.
func RenderAutounattendXML(box store.Box, password string) string {
	uiLang, sysLocale, inputLocale, winTZ, geoID := ResolveWindowsRegion(box.Locale, box.WindowsLangSKU)
	user := box.Fingerprint.Username
	if user == "" {
		user = "claudeuser"
	}
	host := box.Fingerprint.Hostname
	if host == "" {
		host = "WIN-CLAUDEVM"
	}
	if len(host) > 15 {
		host = host[:15]
	}

	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<unattend xmlns="urn:schemas-microsoft-com:unattend" xmlns:wcm="http://schemas.microsoft.com/WMIConfig/2002/State">
  <settings pass="windowsPE">
    <component name="Microsoft-Windows-International-Core-WinPE" processorArchitecture="amd64" publicKeyToken="31bf3856ad364e35" language="neutral" versionScope="nonSxS">
      <SetupUILanguage>
        <UILanguage>%s</UILanguage>
        <WillShowUI>OnError</WillShowUI>
      </SetupUILanguage>
      <InputLocale>%s</InputLocale>
      <SystemLocale>%s</SystemLocale>
      <UILanguage>%s</UILanguage>
      <UILanguageFallback>en-US</UILanguageFallback>
      <UserLocale>%s</UserLocale>
    </component>
    <component name="Microsoft-Windows-PnpCustomizationsWinPE" processorArchitecture="amd64" publicKeyToken="31bf3856ad364e35" language="neutral" versionScope="nonSxS">
      <DriverPaths>
        <PathAndCredentials wcm:action="add" wcm:keyValue="1"><Path>D:\viostor\w11\amd64</Path></PathAndCredentials>
        <PathAndCredentials wcm:action="add" wcm:keyValue="2"><Path>E:\viostor\w11\amd64</Path></PathAndCredentials>
        <PathAndCredentials wcm:action="add" wcm:keyValue="3"><Path>F:\viostor\w11\amd64</Path></PathAndCredentials>
        <PathAndCredentials wcm:action="add" wcm:keyValue="4"><Path>D:\viostor\w10\amd64</Path></PathAndCredentials>
        <PathAndCredentials wcm:action="add" wcm:keyValue="5"><Path>E:\viostor\w10\amd64</Path></PathAndCredentials>
        <PathAndCredentials wcm:action="add" wcm:keyValue="6"><Path>D:\NetKVM\w11\amd64</Path></PathAndCredentials>
        <PathAndCredentials wcm:action="add" wcm:keyValue="7"><Path>E:\NetKVM\w11\amd64</Path></PathAndCredentials>
        <PathAndCredentials wcm:action="add" wcm:keyValue="8"><Path>F:\NetKVM\w11\amd64</Path></PathAndCredentials>
        <PathAndCredentials wcm:action="add" wcm:keyValue="9"><Path>E:\qxldod\w11\amd64</Path></PathAndCredentials>
      </DriverPaths>
    </component>
    <component name="Microsoft-Windows-Setup" processorArchitecture="amd64" publicKeyToken="31bf3856ad364e35" language="neutral" versionScope="nonSxS">
      <RunSynchronous>
        <RunSynchronousCommand wcm:action="add"><Order>1</Order><Path>reg add HKLM\SYSTEM\Setup\LabConfig /v BypassTPMCheck /t REG_DWORD /d 1 /f</Path></RunSynchronousCommand>
        <RunSynchronousCommand wcm:action="add"><Order>2</Order><Path>reg add HKLM\SYSTEM\Setup\LabConfig /v BypassSecureBootCheck /t REG_DWORD /d 1 /f</Path></RunSynchronousCommand>
        <RunSynchronousCommand wcm:action="add"><Order>3</Order><Path>reg add HKLM\SYSTEM\Setup\LabConfig /v BypassRAMCheck /t REG_DWORD /d 1 /f</Path></RunSynchronousCommand>
        <RunSynchronousCommand wcm:action="add"><Order>4</Order><Path>reg add HKLM\SYSTEM\Setup\LabConfig /v BypassStorageCheck /t REG_DWORD /d 1 /f</Path></RunSynchronousCommand>
        <RunSynchronousCommand wcm:action="add"><Order>5</Order><Path>reg add HKLM\SYSTEM\Setup\LabConfig /v BypassCPUCheck /t REG_DWORD /d 1 /f</Path></RunSynchronousCommand>
      </RunSynchronous>
      <DiskConfiguration>
        <Disk wcm:action="add">
          <DiskID>0</DiskID>
          <WillWipeDisk>true</WillWipeDisk>
          <CreatePartitions>
            <CreatePartition wcm:action="add"><Order>1</Order><Type>EFI</Type><Size>260</Size></CreatePartition>
            <CreatePartition wcm:action="add"><Order>2</Order><Type>MSR</Type><Size>16</Size></CreatePartition>
            <CreatePartition wcm:action="add"><Order>3</Order><Type>Primary</Type><Extend>true</Extend></CreatePartition>
          </CreatePartitions>
          <ModifyPartitions>
            <ModifyPartition wcm:action="add"><Order>1</Order><PartitionID>1</PartitionID><Format>FAT32</Format><Label>System</Label></ModifyPartition>
            <ModifyPartition wcm:action="add"><Order>2</Order><PartitionID>2</PartitionID></ModifyPartition>
            <ModifyPartition wcm:action="add"><Order>3</Order><PartitionID>3</PartitionID><Format>NTFS</Format><Label>Windows</Label><Letter>C</Letter></ModifyPartition>
          </ModifyPartitions>
        </Disk>
      </DiskConfiguration>
      <ImageInstall>
        <OSImage>
          <InstallFrom>
            <MetaData wcm:action="add">
              <Key>/IMAGE/INDEX</Key>
              <Value>1</Value>
            </MetaData>
          </InstallFrom>
          <InstallTo><DiskID>0</DiskID><PartitionID>3</PartitionID></InstallTo>
        </OSImage>
      </ImageInstall>
      <UserData>
        <AcceptEula>true</AcceptEula>
        <ProductKey><WillShowUI>Never</WillShowUI></ProductKey>
      </UserData>
    </component>
  </settings>
  <settings pass="specialize">
    <component name="Microsoft-Windows-Shell-Setup" processorArchitecture="amd64" publicKeyToken="31bf3856ad364e35" language="neutral" versionScope="nonSxS">
      <ComputerName>%s</ComputerName>
      <TimeZone>%s</TimeZone>
    </component>
    <component name="Microsoft-Windows-Deployment" processorArchitecture="amd64" publicKeyToken="31bf3856ad364e35" language="neutral" versionScope="nonSxS">
      <RunSynchronous>
        <RunSynchronousCommand wcm:action="add"><Order>1</Order><Path>reg add HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\OOBE /v BypassNRO /t REG_DWORD /d 1 /f</Path></RunSynchronousCommand>
      </RunSynchronous>
    </component>
  </settings>
  <settings pass="oobeSystem">
    <component name="Microsoft-Windows-International-Core" processorArchitecture="amd64" publicKeyToken="31bf3856ad364e35" language="neutral" versionScope="nonSxS">
      <InputLocale>%s</InputLocale>
      <SystemLocale>%s</SystemLocale>
      <UILanguage>%s</UILanguage>
      <UserLocale>%s</UserLocale>
    </component>
    <component name="Microsoft-Windows-Shell-Setup" processorArchitecture="amd64" publicKeyToken="31bf3856ad364e35" language="neutral" versionScope="nonSxS">
      <OOBE>
        <HideEULAPage>true</HideEULAPage>
        <HideLocalAccountScreen>true</HideLocalAccountScreen>
        <HideOEMRegistrationScreen>true</HideOEMRegistrationScreen>
        <HideOnlineAccountScreens>true</HideOnlineAccountScreens>
        <HideWirelessSetupInOOBE>true</HideWirelessSetupInOOBE>
        <ProtectYourPC>3</ProtectYourPC>
      </OOBE>
      <UserAccounts>
        <LocalAccounts>
          <LocalAccount wcm:action="add">
            <Name>%s</Name>
            <Group>Administrators</Group>
            <Password><Value>%s</Value><PlainText>true</PlainText></Password>
          </LocalAccount>
        </LocalAccounts>
      </UserAccounts>
      <AutoLogon>
        <Enabled>true</Enabled>
        <Username>%s</Username>
        <Password><Value>%s</Value><PlainText>true</PlainText></Password>
        <LogonCount>999</LogonCount>
      </AutoLogon>
      <FirstLogonCommands>
        <SynchronousCommand wcm:action="add">
          <Order>1</Order>
          <CommandLine>powershell.exe -NoProfile -ExecutionPolicy Bypass -Command "Get-PSDrive -PSProvider FileSystem | ForEach-Object { $p = Join-Path $_.Root 'provision-windows.ps1'; if (Test-Path $p) { &amp; $p } }; exit 0" &amp; rem GeoID=%d</CommandLine>
        </SynchronousCommand>
      </FirstLogonCommands>
    </component>
  </settings>
</unattend>
`, uiLang, inputLocale, sysLocale, uiLang, sysLocale,
		host, winTZ,
		inputLocale, sysLocale, uiLang, sysLocale,
		user, password, user, password, geoID)
}

// RenderProvisionPS1 configures Fail-Closed guestfwd proxy (10.0.2.100:1080), regional GeoID/Culture,
// Edge/Chrome WebRTC UDP block policy, OpenSSH Server, and Node.js 22 + Claude Code CLI inside Windows Guest.
func RenderProvisionPS1(box store.Box, sshPubKey string) string {
	_, sysLocale, _, winTZ, geoID := ResolveWindowsRegion(box.Locale, box.WindowsLangSKU)
	installClaude := ""
	if box.PreinstallClaude {
		installClaude = `
Write-Host "[4/5] Installing Node.js LTS & @anthropic-ai/claude-code via Fail-Closed proxy..."
$env:HTTP_PROXY = "http://10.0.2.100:1080"
$env:HTTPS_PROXY = "http://10.0.2.100:1080"
try {
    curl.exe -fsSL -x http://10.0.2.100:1080 -o "$env:TEMP\node-lts.msi" "https://nodejs.org/dist/v22.14.0/node-v22.14.0-x64.msi"
    Start-Process msiexec.exe -ArgumentList @("/i", "$env:TEMP\node-lts.msi", "/qn", "/norestart") -Wait
    $env:Path = "$env:ProgramFiles\nodejs;$env:Path"
    & "$env:ProgramFiles\nodejs\npm.cmd" config set proxy http://10.0.2.100:1080
    & "$env:ProgramFiles\nodejs\npm.cmd" config set https-proxy http://10.0.2.100:1080
    & "$env:ProgramFiles\nodejs\npm.cmd" install -g @anthropic-ai/claude-code --no-audit --no-fund
} catch {
    Write-Warning "Node/Claude auto-install deferred: $_"
}
`
	}
	return fmt.Sprintf(`# HaizhuClaudeVM Windows Guest First-Logon Provisioner (v1.0.10bate)
$ErrorActionPreference = "Continue"
Start-Transcript -Path "C:\ProgramData\haizhu-provision.log" -Append

Write-Host "[1/5] Aligning Windows TimeZone (%s), Culture (%s) & GeoID (%d)..."
tzutil /s "%s"
Set-Culture "%s"
Set-WinSystemLocale "%s"
Set-WinHomeLocation -GeoId %d

Write-Host "[2/5] Locking all outbound traffic through QEMU Fail-Closed Proxy Tunnel (10.0.2.100:1080)..."
netsh winhttp set proxy proxy-server="10.0.2.100:1080" bypass-list="localhost;127.0.0.1"
$inet = "HKCU:\Software\Microsoft\Windows\CurrentVersion\Internet Settings"
Set-ItemProperty -Path $inet -Name ProxyEnable -Value 1 -Type DWord
Set-ItemProperty -Path $inet -Name ProxyServer -Value "10.0.2.100:1080" -Type String
Set-ItemProperty -Path $inet -Name ProxyOverride -Value "localhost;127.0.0.1;<local>" -Type String
[Environment]::SetEnvironmentVariable("HTTP_PROXY", "http://10.0.2.100:1080", "Machine")
[Environment]::SetEnvironmentVariable("HTTPS_PROXY", "http://10.0.2.100:1080", "Machine")
[Environment]::SetEnvironmentVariable("ALL_PROXY", "http://10.0.2.100:1080", "Machine")
[Environment]::SetEnvironmentVariable("NO_PROXY", "127.0.0.1,localhost", "Machine")

# Disable IPv6 on all adapters to prevent leak
Get-NetAdapterBinding -ComponentID ms_tcpip6 | Disable-NetAdapterBinding -ComponentID ms_tcpip6 -Confirm:$false

Write-Host "[3/5] Applying Edge & Chrome WebRTC / QUIC / Language Managed Policies..."
foreach ($polPath in @("HKLM:\SOFTWARE\Policies\Microsoft\Edge", "HKLM:\SOFTWARE\Policies\Google\Chrome")) {
    New-Item -Path $polPath -Force | Out-Null
    Set-ItemProperty -Path $polPath -Name "WebRtcIPHandlingPolicy" -Value "disable_non_proxied_udp" -Type String
    Set-ItemProperty -Path $polPath -Name "QuicAllowed" -Value 0 -Type DWord
    Set-ItemProperty -Path $polPath -Name "ApplicationLocaleValue" -Value "%s" -Type String
}
%s
Write-Host "[5/5] Enabling OpenSSH Server for Workbench terminal & inspection..."
try {
    Add-WindowsCapability -Online -Name OpenSSH.Server~~~~0.0.1.0 -ErrorAction SilentlyContinue
    Start-Service sshd -ErrorAction SilentlyContinue
    Set-Service -Name sshd -StartupType Automatic -ErrorAction SilentlyContinue
    $akDir = "C:\ProgramData\ssh"
    New-Item -ItemType Directory -Force -Path $akDir | Out-Null
    Set-Content -Path "$akDir\administrators_authorized_keys" -Value "%s" -Encoding ascii
    icacls.exe "$akDir\administrators_authorized_keys" /inheritance:r /grant "Administrators:F" /grant "SYSTEM:F"
} catch {}

New-Item -ItemType File -Force -Path "C:\ProgramData\haizhu-ready.flag" | Out-Null
Stop-Transcript
`, winTZ, sysLocale, geoID, winTZ, sysLocale, sysLocale, geoID, box.Locale.BrowserLang, installClaude, strings.TrimSpace(sshPubKey))
}
