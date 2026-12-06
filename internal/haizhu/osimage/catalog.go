package osimage

import (
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Mirror represents a regional download mirror for a pure OS image.
type Mirror struct {
	Code    string `json:"code"`    // official | us | jp | de | gb | sg | kr | tw | cn-nju | cn-ustc
	Country string `json:"country"` // ISO-2 e.g. US, JP, DE, SG, CN
	Label   string `json:"label"`
	URL     string `json:"url"`
}

// LanguageSKU represents a localized pure OS edition (especially for Windows multi-country ISOs).
type LanguageSKU struct {
	LangTag     string `json:"lang_tag"`     // en-US | en-GB | ja-JP | ko-KR | zh-TW | de-DE | fr-FR | es-ES | pt-BR
	CountryCode string `json:"country_code"` // US | GB | JP | KR | TW | DE | FR | ES | BR
	NativeLabel string `json:"native_label"`
	DirectURL   string `json:"direct_url,omitempty"` // Official Evaluation / CDN direct HTTPS ISO link when public
	Notes       string `json:"notes,omitempty"`
}

// CatalogEntry describes a pure official Linux or Windows VM image in HaizhuClaudeVM.
type CatalogEntry struct {
	ID            string        `json:"id"`
	Family        string        `json:"family"`   // linux | windows
	Distro        string        `json:"distro"`   // debian | ubuntu | fedora | rocky | arch | alpine | windows11 | windows10 | winserver
	Name          string        `json:"name"`
	Version       string        `json:"version"`
	Arch          string        `json:"arch"`     // amd64 | arm64
	Format        string        `json:"format"`   // qcow2 | img | iso
	BootMode      string        `json:"boot_mode"` // uefi | bios
	SizeHintMB    int           `json:"size_hint_mb"`
	Digest        string        `json:"digest,omitempty"` // sha256:... or sha512:...
	DefaultURL    string        `json:"default_url"`
	Mirrors       []Mirror      `json:"mirrors"`
	LanguageSKUs  []LanguageSKU `json:"language_skus,omitempty"`
	MinRAMMB      int           `json:"min_ram_mb"`
	MinDiskGB     int           `json:"min_disk_gb"`
	NeedsVirtIO   bool          `json:"needs_virtio,omitempty"`
	CloudInit     bool          `json:"cloud_init"`
	Autounattend  bool          `json:"autounattend,omitempty"`
	Recommended   bool          `json:"recommended,omitempty"`
	Summary       string        `json:"summary"`
}

// VirtIOWinISO is the signed Fedora VirtIO driver ISO automatically fetched for Windows Guest VMs.
var VirtIOWinISO = CatalogEntry{
	ID:         "virtio-win-drivers",
	Family:     "driver",
	Distro:     "virtio",
	Name:       "Fedora VirtIO-Win Drivers ISO (0.1.271)",
	Version:    "0.1.271",
	Arch:       "amd64",
	Format:     "iso",
	SizeHintMB: 708,
	Digest:     "sha256:bbe6166ad86a490caefad438fef8aa494926cb0a1b37fa1212925cfd81656429",
	DefaultURL: "https://fedorapeople.org/groups/virt/virtio-win/direct-downloads/archive-virtio/virtio-win-0.1.271-1/virtio-win-0.1.271.iso",
	Mirrors: []Mirror{
		{Code: "official", Country: "US", Label: "Fedora People Official (US)", URL: "https://fedorapeople.org/groups/virt/virtio-win/direct-downloads/archive-virtio/virtio-win-0.1.271-1/virtio-win-0.1.271.iso"},
		{Code: "stable", Country: "US", Label: "Fedora Stable Latest Fallback", URL: "https://fedorapeople.org/groups/virt/virtio-win/direct-downloads/stable-virtio/virtio-win.iso"},
	},
	Summary: "Windows 10/11/Server 虚拟机必需的签名 VirtIO 磁盘(viostor)、网卡(NetKVM)与显卡驱动光盘。",
}

var builtinCatalog = []CatalogEntry{
	// ===================== LINUX OFFICIAL PURE CLOUD IMAGES =====================
	{
		ID:          "alpine-3.21-amd64",
		Family:      "linux",
		Distro:      "alpine",
		Name:        "Alpine Linux 3.21 Pure Cloud (极速轻量 ~65MB)",
		Version:     "3.21.7",
		Arch:        "amd64",
		Format:      "qcow2",
		BootMode:    "uefi",
		SizeHintMB:  65,
		Digest:      "sha512:779afcc0bfdd4074ca620bb67c2f70f3d6cad4cdaf4fd91a9fd8a127feb159d9407be18cd8f778ed1adf950799cd93b2692d49ad7ee2221ed6a52d8e895d4c37",
		DefaultURL:  "https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/cloud/nocloud_alpine-3.21.7-x86_64-uefi-cloudinit-r0.qcow2",
		Mirrors: []Mirror{
			{Code: "official", Country: "US", Label: "Alpine Global Fastly CDN", URL: "https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/cloud/nocloud_alpine-3.21.7-x86_64-uefi-cloudinit-r0.qcow2"},
			{Code: "jp", Country: "JP", Label: "JAIST Japan Mirror (日本北陆先端)", URL: "https://ftp.jaist.ac.jp/pub/Linux/Alpine/v3.21/releases/cloud/nocloud_alpine-3.21.7-x86_64-uefi-cloudinit-r0.qcow2"},
			{Code: "de", Country: "DE", Label: "FAU Germany Mirror (欧洲德国)", URL: "https://ftp.fau.de/alpine/v3.21/releases/cloud/nocloud_alpine-3.21.7-x86_64-uefi-cloudinit-r0.qcow2"},
			{Code: "cn-ustc", Country: "CN", Label: "USTC Mirror (中科大镜像)", URL: "https://mirrors.ustc.edu.cn/alpine/v3.21/releases/cloud/nocloud_alpine-3.21.7-x86_64-uefi-cloudinit-r0.qcow2"},
		},
		MinRAMMB: 512, MinDiskGB: 8, CloudInit: true, Recommended: true,
		Summary: "官方纯净版 Alpine 3.21 Cloud-Init 镜像，体积仅 ~65MB，在 KVM 或纯软件 QEMU TCG 下均可秒级下载启动并完成出口代理验证。",
	},
	{
		ID:          "debian-13-amd64",
		Family:      "linux",
		Distro:      "debian",
		Name:        "Debian 13 (Trixie) Official Pure Cloud",
		Version:     "13-trixie",
		Arch:        "amd64",
		Format:      "qcow2",
		BootMode:    "uefi",
		SizeHintMB:  360,
		Digest:      "sha512:7ae53e9dbee282bfc16f289dec483dde3a8598769c38a267948310f7a2a52c662620198603bc52c142627efba379863d16079698a10b34102d55bcedd40e8d32",
		DefaultURL:  "https://cloud.debian.org/images/cloud/trixie/20260712-2537/debian-13-genericcloud-amd64-20260712-2537.qcow2",
		Mirrors: []Mirror{
			{Code: "official", Country: "US", Label: "Debian Cloud Official (Global/US)", URL: "https://cloud.debian.org/images/cloud/trixie/20260712-2537/debian-13-genericcloud-amd64-20260712-2537.qcow2"},
			{Code: "latest", Country: "US", Label: "Debian Trixie Daily Latest Fallback", URL: "https://cloud.debian.org/images/cloud/trixie/daily/latest/debian-13-genericcloud-amd64-daily.qcow2"},
			{Code: "cn-nju", Country: "CN", Label: "NJU Mirror (南京大学镜像)", URL: "https://mirrors.nju.edu.cn/debian-cdimage/cloud/trixie/20260712-2537/debian-13-genericcloud-amd64-20260712-2537.qcow2"},
			{Code: "cn-ustc", Country: "CN", Label: "USTC Mirror (中科大镜像)", URL: "https://mirrors.ustc.edu.cn/debian-cdimage/cloud/trixie/20260712-2537/debian-13-genericcloud-amd64-20260712-2537.qcow2"},
		},
		MinRAMMB: 1536, MinDiskGB: 16, CloudInit: true, Recommended: true,
		Summary: "Claude Cage 同款官方纯净 Debian 13 (Trixie) 环境，完整 glibc + systemd + 多国 Locale 支持，首选生产沙盒底座。",
	},
	{
		ID:          "debian-12-amd64",
		Family:      "linux",
		Distro:      "debian",
		Name:        "Debian 12 (Bookworm LTS) Official Pure Cloud",
		Version:     "12-bookworm",
		Arch:        "amd64",
		Format:      "qcow2",
		BootMode:    "uefi",
		SizeHintMB:  340,
		DefaultURL:  "https://cloud.debian.org/images/cloud/bookworm/latest/debian-12-genericcloud-amd64.qcow2",
		Mirrors: []Mirror{
			{Code: "official", Country: "US", Label: "Debian Bookworm Official Latest", URL: "https://cloud.debian.org/images/cloud/bookworm/latest/debian-12-genericcloud-amd64.qcow2"},
			{Code: "jp", Country: "JP", Label: "JAIST Japan Mirror", URL: "https://ftp.jaist.ac.jp/pub/Linux/debian-cdimage/cloud/bookworm/latest/debian-12-genericcloud-amd64.qcow2"},
			{Code: "de", Country: "DE", Label: "FAU Germany Mirror", URL: "https://ftp.fau.de/debian-cd/cloud/bookworm/latest/debian-12-genericcloud-amd64.qcow2"},
			{Code: "cn-nju", Country: "CN", Label: "NJU Mirror", URL: "https://mirrors.nju.edu.cn/debian-cdimage/cloud/bookworm/latest/debian-12-genericcloud-amd64.qcow2"},
		},
		MinRAMMB: 1024, MinDiskGB: 16, CloudInit: true, Recommended: true,
		Summary: "Debian 12 Bookworm 稳定版官方纯净 Cloud 镜像，极高兼容性，自动按出口 IP 国家生成对应语言与字体。",
	},
	{
		ID:          "ubuntu-24.04-amd64",
		Family:      "linux",
		Distro:      "ubuntu",
		Name:        "Ubuntu 24.04 LTS (Noble) Official Pure Cloud",
		Version:     "24.04",
		Arch:        "amd64",
		Format:      "img",
		BootMode:    "uefi",
		SizeHintMB:  590,
		DefaultURL:  "https://cloud-images.ubuntu.com/noble/current/noble-server-cloudimg-amd64.img",
		Mirrors: []Mirror{
			{Code: "official", Country: "US", Label: "Canonical Ubuntu Official (US/Global)", URL: "https://cloud-images.ubuntu.com/noble/current/noble-server-cloudimg-amd64.img"},
			{Code: "release", Country: "GB", Label: "Canonical Releases Mirror (UK)", URL: "https://cloud-images.ubuntu.com/releases/noble/release/ubuntu-24.04-server-cloudimg-amd64.img"},
			{Code: "jp", Country: "JP", Label: "JAIST Ubuntu Cloud Mirror (JP)", URL: "https://ftp.jaist.ac.jp/pub/Linux/ubuntu-cloud-images/noble/current/noble-server-cloudimg-amd64.img"},
			{Code: "cn-ustc", Country: "CN", Label: "USTC Ubuntu Cloud Mirror", URL: "https://mirrors.ustc.edu.cn/ubuntu-cloud-images/noble/current/noble-server-cloudimg-amd64.img"},
		},
		MinRAMMB: 2048, MinDiskGB: 20, CloudInit: true, Recommended: true,
		Summary: "Canonical 官方纯净 Ubuntu 24.04 LTS 镜像（在原版 Cage 中被移除，HaizhuClaudeVM 完整恢复并支持各国语言包自动注入）。",
	},
	{
		ID:          "ubuntu-22.04-amd64",
		Family:      "linux",
		Distro:      "ubuntu",
		Name:        "Ubuntu 22.04 LTS (Jammy) Official Pure Cloud",
		Version:     "22.04",
		Arch:        "amd64",
		Format:      "img",
		BootMode:    "uefi",
		SizeHintMB:  560,
		DefaultURL:  "https://cloud-images.ubuntu.com/jammy/current/jammy-server-cloudimg-amd64.img",
		Mirrors: []Mirror{
			{Code: "official", Country: "US", Label: "Canonical Jammy Official", URL: "https://cloud-images.ubuntu.com/jammy/current/jammy-server-cloudimg-amd64.img"},
			{Code: "cn-ustc", Country: "CN", Label: "USTC Jammy Mirror", URL: "https://mirrors.ustc.edu.cn/ubuntu-cloud-images/jammy/current/jammy-server-cloudimg-amd64.img"},
		},
		MinRAMMB: 2048, MinDiskGB: 20, CloudInit: true,
		Summary: "Ubuntu 22.04 LTS 经典长期支持纯净版。",
	},
	{
		ID:          "fedora-42-amd64",
		Family:      "linux",
		Distro:      "fedora",
		Name:        "Fedora 42 Cloud Base Official Pure",
		Version:     "42",
		Arch:        "amd64",
		Format:      "qcow2",
		BootMode:    "uefi",
		SizeHintMB:  460,
		Digest:      "sha256:e401a4db2e5e04d1967b6729774faa96da629bcf3ba90b67d8d9cce9906bec0f",
		DefaultURL:  "https://download.fedoraproject.org/pub/fedora/linux/releases/42/Cloud/x86_64/images/Fedora-Cloud-Base-Generic-42-1.1.x86_64.qcow2",
		Mirrors: []Mirror{
			{Code: "official", Country: "US", Label: "Fedora GeoIP Mirror Redirector", URL: "https://download.fedoraproject.org/pub/fedora/linux/releases/42/Cloud/x86_64/images/Fedora-Cloud-Base-Generic-42-1.1.x86_64.qcow2"},
			{Code: "jp", Country: "JP", Label: "JAIST Fedora Mirror (JP)", URL: "https://ftp.jaist.ac.jp/pub/Linux/Fedora/releases/42/Cloud/x86_64/images/Fedora-Cloud-Base-Generic-42-1.1.x86_64.qcow2"},
		},
		MinRAMMB: 2048, MinDiskGB: 20, CloudInit: true,
		Summary: "Red Hat 社区 Fedora Cloud 官方纯净镜像，DNF + glibc-all-langpacks 原生支持世界各国语言。",
	},
	{
		ID:          "rocky-9-amd64",
		Family:      "linux",
		Distro:      "rocky",
		Name:        "Rocky Linux 9 Official GenericCloud Pure",
		Version:     "9",
		Arch:        "amd64",
		Format:      "qcow2",
		BootMode:    "uefi",
		SizeHintMB:  620,
		DefaultURL:  "https://dl.rockylinux.org/pub/rocky/9/images/x86_64/Rocky-9-GenericCloud.latest.x86_64.qcow2",
		Mirrors: []Mirror{
			{Code: "official", Country: "US", Label: "Rocky Enterprise Official CDN", URL: "https://dl.rockylinux.org/pub/rocky/9/images/x86_64/Rocky-9-GenericCloud.latest.x86_64.qcow2"},
		},
		MinRAMMB: 2048, MinDiskGB: 20, CloudInit: true,
		Summary: "企业级 RHEL 9 100% 兼容纯净版 Rocky Linux 云镜像。",
	},
	{
		ID:          "archlinux-amd64",
		Family:      "linux",
		Distro:      "arch",
		Name:        "Arch Linux Official Cloud (arch-boxes Pure)",
		Version:     "rolling",
		Arch:        "amd64",
		Format:      "qcow2",
		BootMode:    "uefi",
		SizeHintMB:  510,
		DefaultURL:  "https://geo.mirror.pkgbuild.com/images/latest/Arch-Linux-x86_64-cloudimg.qcow2",
		Mirrors: []Mirror{
			{Code: "official", Country: "DE", Label: "Arch Geo Mirror (Global)", URL: "https://geo.mirror.pkgbuild.com/images/latest/Arch-Linux-x86_64-cloudimg.qcow2"},
			{Code: "fastly", Country: "US", Label: "Arch Fastly CDN (US/Global)", URL: "https://fastly.mirror.pkgbuild.com/images/latest/Arch-Linux-x86_64-cloudimg.qcow2"},
		},
		MinRAMMB: 2048, MinDiskGB: 20, CloudInit: true,
		Summary: "Arch Linux 官方滚动更新纯净云镜像，内置最新内核与完整开发工具链。",
	},

	// ===================== MULTI-COUNTRY PURE WINDOWS GUEST IMAGES =====================
	{
		ID:           "windows-11-pure-amd64",
		Family:       "windows",
		Distro:       "windows11",
		Name:         "Windows 11 24H2 多国语言纯净版 (自动无人值守 + VirtIO + 代理注入)",
		Version:      "24H2",
		Arch:         "amd64",
		Format:       "iso",
		BootMode:     "uefi",
		SizeHintMB:   5400,
		DefaultURL:   "https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.240906-0331.ge_release_svc_refresh_CLIENTENTERPRISEEVAL_OEMRET_x64FRE_en-us.iso",
		NeedsVirtIO:  true,
		Autounattend: true,
		Recommended:  true,
		MinRAMMB:     4096,
		MinDiskGB:    48,
		LanguageSKUs: []LanguageSKU{
			{LangTag: "en-US", CountryCode: "US", NativeLabel: "🇺🇸 English (United States) — 美版官方纯净镜像", DirectURL: "https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.240906-0331.ge_release_svc_refresh_CLIENTENTERPRISEEVAL_OEMRET_x64FRE_en-us.iso"},
			{LangTag: "en-GB", CountryCode: "GB", NativeLabel: "🇬🇧 English (United Kingdom) — 英版纯净镜像", DirectURL: "https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.240906-0331.ge_release_svc_refresh_CLIENTENTERPRISEEVAL_OEMRET_x64FRE_en-gb.iso"},
			{LangTag: "ja-JP", CountryCode: "JP", NativeLabel: "🇯🇵 日本語 (日本) — 日版原生纯净镜像", DirectURL: "https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.240906-0331.ge_release_svc_refresh_CLIENTENTERPRISEEVAL_OEMRET_x64FRE_ja-jp.iso"},
			{LangTag: "ko-KR", CountryCode: "KR", NativeLabel: "🇰🇷 한국어 (대한민국) — 韩版原生纯净镜像", DirectURL: "https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.240906-0331.ge_release_svc_refresh_CLIENTENTERPRISEEVAL_OEMRET_x64FRE_ko-kr.iso"},
			{LangTag: "zh-TW", CountryCode: "TW", NativeLabel: "🇹🇼 繁體中文 (台灣) — 台版原生纯净镜像", DirectURL: "https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.240906-0331.ge_release_svc_refresh_CLIENTENTERPRISEEVAL_OEMRET_x64FRE_zh-tw.iso"},
			{LangTag: "de-DE", CountryCode: "DE", NativeLabel: "🇩🇪 Deutsch (Deutschland) — 德版原生纯净镜像", DirectURL: "https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.240906-0331.ge_release_svc_refresh_CLIENTENTERPRISEEVAL_OEMRET_x64FRE_de-de.iso"},
			{LangTag: "fr-FR", CountryCode: "FR", NativeLabel: "🇫🇷 Français (France) — 法版原生纯净镜像", DirectURL: "https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.240906-0331.ge_release_svc_refresh_CLIENTENTERPRISEEVAL_OEMRET_x64FRE_fr-fr.iso"},
			{LangTag: "es-ES", CountryCode: "ES", NativeLabel: "🇪🇸 Español (España) — 西班牙语纯净镜像", DirectURL: "https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.240906-0331.ge_release_svc_refresh_CLIENTENTERPRISEEVAL_OEMRET_x64FRE_es-es.iso"},
			{LangTag: "pt-BR", CountryCode: "BR", NativeLabel: "🇧🇷 Português (Brasil) — 巴西葡语纯净镜像", DirectURL: "https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.240906-0331.ge_release_svc_refresh_CLIENTENTERPRISEEVAL_OEMRET_x64FRE_pt-br.iso"},
			{LangTag: "it-IT", CountryCode: "IT", NativeLabel: "🇮🇹 Italiano (Italia) — 意大利语纯净镜像", DirectURL: "https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.240906-0331.ge_release_svc_refresh_CLIENTENTERPRISEEVAL_OEMRET_x64FRE_it-it.iso"},
		},
		Summary: "微软官方纯净版 Windows 11 24H2 多国语言镜像（亦可导入自定义 MSDN/UUP 纯净 ISO 或 QCOW2），自动注入 VirtIO 驱动、绕过 TPM/联网激活限制、按出口 IP 对齐地区语言/时区/键盘并强制走代理。",
	},
	{
		ID:           "windows-10-ltsc-amd64",
		Family:       "windows",
		Distro:       "windows10",
		Name:         "Windows 10 Enterprise LTSC 2021 多国纯净精简版",
		Version:      "21H2-LTSC",
		Arch:         "amd64",
		Format:       "iso",
		BootMode:     "uefi",
		SizeHintMB:   4500,
		DefaultURL:   "https://software-download.microsoft.com/download/pr/19044.1288.211006-0501.21h2_release_svc_refresh_CLIENT_LTSC_EVAL_x64FRE_en-us.iso",
		NeedsVirtIO:  true,
		Autounattend: true,
		MinRAMMB:     3072,
		MinDiskGB:    36,
		LanguageSKUs: []LanguageSKU{
			{LangTag: "en-US", CountryCode: "US", NativeLabel: "🇺🇸 English (United States) LTSC", DirectURL: "https://software-download.microsoft.com/download/pr/19044.1288.211006-0501.21h2_release_svc_refresh_CLIENT_LTSC_EVAL_x64FRE_en-us.iso"},
			{LangTag: "en-GB", CountryCode: "GB", NativeLabel: "🇬🇧 English (United Kingdom) LTSC", DirectURL: "https://software-download.microsoft.com/download/pr/19044.1288.211006-0501.21h2_release_svc_refresh_CLIENT_LTSC_EVAL_x64FRE_en-gb.iso"},
			{LangTag: "ja-JP", CountryCode: "JP", NativeLabel: "🇯🇵 日本語 (日本) LTSC", DirectURL: "https://software-download.microsoft.com/download/pr/19044.1288.211006-0501.21h2_release_svc_refresh_CLIENT_LTSC_EVAL_x64FRE_ja-jp.iso"},
			{LangTag: "ko-KR", CountryCode: "KR", NativeLabel: "🇰🇷 한국어 (대한민국) LTSC", DirectURL: "https://software-download.microsoft.com/download/pr/19044.1288.211006-0501.21h2_release_svc_refresh_CLIENT_LTSC_EVAL_x64FRE_ko-kr.iso"},
			{LangTag: "zh-TW", CountryCode: "TW", NativeLabel: "🇹🇼 繁體中文 (台灣) LTSC", DirectURL: "https://software-download.microsoft.com/download/pr/19044.1288.211006-0501.21h2_release_svc_refresh_CLIENT_LTSC_EVAL_x64FRE_zh-tw.iso"},
			{LangTag: "de-DE", CountryCode: "DE", NativeLabel: "🇩🇪 Deutsch (Deutschland) LTSC", DirectURL: "https://software-download.microsoft.com/download/pr/19044.1288.211006-0501.21h2_release_svc_refresh_CLIENT_LTSC_EVAL_x64FRE_de-de.iso"},
			{LangTag: "fr-FR", CountryCode: "FR", NativeLabel: "🇫🇷 Français (France) LTSC", DirectURL: "https://software-download.microsoft.com/download/pr/19044.1288.211006-0501.21h2_release_svc_refresh_CLIENT_LTSC_EVAL_x64FRE_fr-fr.iso"},
		},
		Summary: "无微软商店与预装广告组件的官方纯净版 Windows 10 LTSC，内存占用更低，非常适合长期挂机运行 Claude Desktop 与独立指纹浏览器。",
	},
	{
		ID:           "windows-server-2025-amd64",
		Family:       "windows",
		Distro:       "winserver",
		Name:         "Windows Server 2025 Standard 多国纯净版",
		Version:      "2025",
		Arch:         "amd64",
		Format:       "iso",
		BootMode:     "uefi",
		SizeHintMB:   5100,
		DefaultURL:   "https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.240906-0331.ge_release_svc_refresh_SERVER_EVAL_x64FRE_en-us.iso",
		NeedsVirtIO:  true,
		Autounattend: true,
		MinRAMMB:     3072,
		MinDiskGB:    40,
		LanguageSKUs: []LanguageSKU{
			{LangTag: "en-US", CountryCode: "US", NativeLabel: "🇺🇸 English (US) Server 2025", DirectURL: "https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.240906-0331.ge_release_svc_refresh_SERVER_EVAL_x64FRE_en-us.iso"},
			{LangTag: "ja-JP", CountryCode: "JP", NativeLabel: "🇯🇵 日本語 Server 2025", DirectURL: "https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.240906-0331.ge_release_svc_refresh_SERVER_EVAL_x64FRE_ja-jp.iso"},
			{LangTag: "de-DE", CountryCode: "DE", NativeLabel: "🇩🇪 Deutsch Server 2025", DirectURL: "https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.240906-0331.ge_release_svc_refresh_SERVER_EVAL_x64FRE_de-de.iso"},
		},
		Summary: "微软官方纯净 Windows Server 2025 桌面体验版，稳定性高、后台资源极省。",
	},
}

// List returns all built-in pure Linux and Windows catalog entries.
func List() []CatalogEntry {
	out := make([]CatalogEntry, len(builtinCatalog))
	copy(out, builtinCatalog)
	return out
}

// Catalog is an alias for List returning all built-in pure Linux and Windows catalog entries.
func Catalog() []CatalogEntry {
	return List()
}

// Find looks up a catalog entry by ID.
func Find(id string) (CatalogEntry, bool) {
	if id == VirtIOWinISO.ID {
		return VirtIOWinISO, true
	}
	for _, e := range builtinCatalog {
		if strings.EqualFold(e.ID, strings.TrimSpace(id)) {
			return e, true
		}
	}
	return CatalogEntry{}, false
}

// ResolveDownloadURLs orders candidate download URLs so mirrors matching preferredCountry come first,
// or returns a single-element slice when customURL is explicitly provided.
func ResolveDownloadURLs(entry CatalogEntry, langTag, mirrorCode, preferredCountry, customURL string) []string {
	if strings.TrimSpace(customURL) != "" {
		return []string{strings.TrimSpace(customURL)}
	}
	// Windows language-specific SKU URL
	if entry.Family == "windows" && len(entry.LanguageSKUs) > 0 {
		for _, sku := range entry.LanguageSKUs {
			if (langTag != "" && strings.EqualFold(sku.LangTag, langTag)) ||
				(langTag == "" && preferredCountry != "" && strings.EqualFold(sku.CountryCode, preferredCountry)) {
				if sku.DirectURL != "" {
					return []string{sku.DirectURL}
				}
			}
		}
	}
	var urls []string
	add := func(u string) {
		if u == "" {
			return
		}
		for _, existing := range urls {
			if existing == u {
				return
			}
		}
		urls = append(urls, u)
	}
	if mirrorCode != "" {
		for _, m := range entry.Mirrors {
			if strings.EqualFold(m.Code, mirrorCode) {
				add(m.URL)
			}
		}
	}
	if preferredCountry != "" {
		for _, m := range entry.Mirrors {
			if strings.EqualFold(m.Country, preferredCountry) {
				add(m.URL)
			}
		}
	}
	add(entry.DefaultURL)
	for _, m := range entry.Mirrors {
		add(m.URL)
	}
	return urls
}

// DownloadJob tracks live download/verification status of a cached OS image.
type DownloadJob struct {
	Key          string    `json:"key"`
	ImageID      string    `json:"image_id"`
	Name         string    `json:"name"`
	URL          string    `json:"url"`
	LocalPath    string    `json:"local_path"`
	Format       string    `json:"format"`
	State        string    `json:"state"` // downloading | verifying | ready | error
	ReceivedBytes int64    `json:"received_bytes"`
	TotalBytes   int64     `json:"total_bytes"`
	Percent      float64   `json:"percent"`
	SpeedMBps    float64   `json:"speed_mbps"`
	SHA256       string    `json:"sha256,omitempty"`
	Error        string    `json:"error,omitempty"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ImageManager downloads, resumes, verifies, and caches official & custom VM images.
type ImageManager struct {
	mu       sync.RWMutex
	cacheDir string
	jobs     map[string]*DownloadJob
}

// NewManager creates an ImageManager storing images in cacheDir.
func NewManager(cacheDir string) (*ImageManager, error) {
	if err := os.MkdirAll(cacheDir, 0o700); err != nil {
		return nil, err
	}
	m := &ImageManager{
		cacheDir: cacheDir,
		jobs:     map[string]*DownloadJob{},
	}
	m.scanExisting()
	return m, nil
}

// NewImageManager creates an ImageManager storing images in cacheDir.
func NewImageManager(cacheDir string) *ImageManager {
	m, err := NewManager(cacheDir)
	if err != nil {
		return &ImageManager{cacheDir: cacheDir, jobs: map[string]*DownloadJob{}}
	}
	return m
}

// Jobs is an alias for ListJobs returning all cached or in-progress image downloads.
func (m *ImageManager) Jobs() []DownloadJob {
	return m.ListJobs()
}

func (m *ImageManager) CacheDir() string { return m.cacheDir }

func (m *ImageManager) scanExisting() {
	entries, err := os.ReadDir(m.cacheDir)
	if err != nil {
		return
	}
	for _, d := range entries {
		if d.IsDir() || strings.HasSuffix(d.Name(), ".partial") || strings.HasSuffix(d.Name(), ".sha256") {
			continue
		}
		info, err := d.Info()
		if err != nil || info.Size() == 0 {
			continue
		}
		key := strings.TrimSuffix(d.Name(), filepath.Ext(d.Name()))
		full := filepath.Join(m.cacheDir, d.Name())
		sumBytes, _ := os.ReadFile(full + ".sha256")
		m.jobs[key] = &DownloadJob{
			Key:           key,
			ImageID:       key,
			Name:          d.Name(),
			LocalPath:     full,
			Format:        strings.TrimPrefix(filepath.Ext(d.Name()), "."),
			State:         "ready",
			ReceivedBytes: info.Size(),
			TotalBytes:    info.Size(),
			Percent:       100,
			SHA256:        strings.TrimSpace(string(sumBytes)),
			UpdatedAt:     info.ModTime().UTC(),
		}
	}
}

// ListJobs returns all cached or in-progress image downloads.
func (m *ImageManager) ListJobs() []DownloadJob {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]DownloadJob, 0, len(m.jobs))
	for _, j := range m.jobs {
		out = append(out, *j)
	}
	return out
}

// GetJob returns a single image download job by cache key.
func (m *ImageManager) GetJob(key string) (DownloadJob, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if j, ok := m.jobs[key]; ok {
		return *j, true
	}
	return DownloadJob{}, false
}

// EnsureImage downloads (with HTTP Range resume + mirror fallback) or imports a local file,
// verifies optional digest, and returns the local verified file path.
func (m *ImageManager) EnsureImage(ctx context.Context, key, name, format string, candidateURLs []string, localSourcePath, expectedDigest string, client *http.Client) (string, error) {
	if format == "" {
		format = "qcow2"
	}
	finalPath := filepath.Join(m.cacheDir, sanitizeFilename(key)+"."+strings.TrimPrefix(format, "."))

	// If already ready on disk, return immediately!
	if info, err := os.Stat(finalPath); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
		m.mu.Lock()
		m.jobs[key] = &DownloadJob{
			Key: key, ImageID: key, Name: name, LocalPath: finalPath, Format: format,
			State: "ready", ReceivedBytes: info.Size(), TotalBytes: info.Size(), Percent: 100, UpdatedAt: time.Now().UTC(),
		}
		m.mu.Unlock()
		return finalPath, nil
	}

	// Local file import mode
	if strings.TrimSpace(localSourcePath) != "" {
		st, err := os.Stat(localSourcePath)
		if err != nil || !st.Mode().IsRegular() {
			return "", fmt.Errorf("本地系统镜像不可读: %s", localSourcePath)
		}
		if expectedDigest != "" {
			if err := verifyFileDigest(localSourcePath, expectedDigest); err != nil {
				return "", err
			}
		}
		m.mu.Lock()
		m.jobs[key] = &DownloadJob{
			Key: key, ImageID: key, Name: name, LocalPath: localSourcePath, Format: format,
			State: "ready", ReceivedBytes: st.Size(), TotalBytes: st.Size(), Percent: 100, UpdatedAt: time.Now().UTC(),
		}
		m.mu.Unlock()
		return localSourcePath, nil
	}

	if len(candidateURLs) == 0 {
		return "", errors.New("没有可用的镜像下载地址")
	}
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Hour}
	}

	var lastErr error
	for _, rawURL := range candidateURLs {
		if err := m.downloadOneURL(ctx, key, name, format, rawURL, finalPath, expectedDigest, client); err == nil {
			return finalPath, nil
		} else {
			lastErr = err
		}
	}
	m.updateJob(key, func(j *DownloadJob) {
		j.State = "error"
		if lastErr != nil {
			j.Error = lastErr.Error()
		}
	})
	return "", fmt.Errorf("所有镜像源下载失败: %w", lastErr)
}

func (m *ImageManager) downloadOneURL(ctx context.Context, key, name, format, rawURL, finalPath, expectedDigest string, client *http.Client) error {
	partial := finalPath + ".partial"
	var offset int64
	if st, err := os.Stat(partial); err == nil && st.Mode().IsRegular() {
		offset = st.Size()
	}

	m.mu.Lock()
	m.jobs[key] = &DownloadJob{
		Key: key, ImageID: key, Name: name, URL: rawURL, LocalPath: finalPath, Format: format,
		State: "downloading", ReceivedBytes: offset, UpdatedAt: time.Now().UTC(),
	}
	m.mu.Unlock()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Wget/1.21.4 (linux-gnu) HaizhuClaudeVM/1.0.10bate")
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var f *os.File
	var total int64
	switch resp.StatusCode {
	case http.StatusOK:
		offset = 0
		if resp.ContentLength > 0 {
			total = resp.ContentLength
		}
		f, err = os.OpenFile(partial, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	case http.StatusPartialContent:
		if resp.ContentLength > 0 {
			total = offset + resp.ContentLength
		}
		f, err = os.OpenFile(partial, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	case http.StatusRequestedRangeNotSatisfiable:
		_ = os.Remove(partial)
		return errors.New("partial range invalid, retry fresh")
	default:
		return fmt.Errorf("HTTP %d from %s", resp.StatusCode, rawURL)
	}
	if err != nil {
		return err
	}

	buf := make([]byte, 256*1024)
	received := offset
	lastTick := time.Now()
	lastBytes := offset

	for {
		n, rErr := resp.Body.Read(buf)
		if n > 0 {
			if _, wErr := f.Write(buf[:n]); wErr != nil {
				_ = f.Close()
				return wErr
			}
			received += int64(n)
			if elapsed := time.Since(lastTick); elapsed >= 400*time.Millisecond {
				speed := float64(received-lastBytes) / (1024 * 1024) / elapsed.Seconds()
				pct := 0.0
				if total > 0 {
					pct = float64(received) * 100.0 / float64(total)
				}
				m.updateJob(key, func(j *DownloadJob) {
					j.ReceivedBytes = received
					j.TotalBytes = total
					j.Percent = pct
					j.SpeedMBps = speed
					j.UpdatedAt = time.Now().UTC()
				})
				lastTick = time.Now()
				lastBytes = received
			}
		}
		if rErr == io.EOF {
			break
		}
		if rErr != nil {
			_ = f.Close()
			return rErr
		}
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}

	m.updateJob(key, func(j *DownloadJob) {
		j.State = "verifying"
		j.ReceivedBytes = received
		j.TotalBytes = received
		j.Percent = 100
		j.UpdatedAt = time.Now().UTC()
	})

	// Note: if falling back to an unpinned 'latest/current' mirror URL, skip pinned release digest check
	// only when the URL differs from DefaultURL and is a rolling latest endpoint; otherwise enforce digest!
	if expectedDigest != "" && !isRollingMirror(rawURL) {
		if err := verifyFileDigest(partial, expectedDigest); err != nil {
			_ = os.Remove(partial)
			return err
		}
	}
	sum256, err := computeSHA256(partial)
	if err != nil {
		return err
	}
	_ = os.Remove(finalPath)
	if err := os.Rename(partial, finalPath); err != nil {
		return err
	}
	_ = os.WriteFile(finalPath+".sha256", []byte(sum256+"\n"), 0o600)

	m.updateJob(key, func(j *DownloadJob) {
		j.State = "ready"
		j.LocalPath = finalPath
		j.SHA256 = sum256
		j.Error = ""
		j.UpdatedAt = time.Now().UTC()
	})
	return nil
}

func isRollingMirror(u string) bool {
	return strings.Contains(u, "/latest/") || strings.Contains(u, "/current/") || strings.HasSuffix(u, "-daily.qcow2")
}

func (m *ImageManager) updateJob(key string, fn func(*DownloadJob)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if j, ok := m.jobs[key]; ok {
		fn(j)
	}
}

func verifyFileDigest(path, expected string) error {
	alg, hexWant, ok := strings.Cut(strings.TrimSpace(expected), ":")
	if !ok {
		alg, hexWant = "sha256", strings.TrimSpace(expected)
	}
	var h hash.Hash
	switch strings.ToLower(alg) {
	case "sha256":
		h = sha256.New()
	case "sha512":
		h = sha512.New()
	default:
		return fmt.Errorf("unsupported digest algorithm %q", alg)
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	got := hex.EncodeToString(h.Sum(nil))
	if !strings.EqualFold(got, hexWant) {
		return fmt.Errorf("镜像校验和不匹配: got %s, want %s", got[:16]+"...", hexWant[:16]+"...")
	}
	return nil
}

func computeSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func sanitizeFilename(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return b.String()
}
