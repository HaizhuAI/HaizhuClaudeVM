package store

import "time"

// GeoInfo describes observed geographic and network attribution for an exit IP.
type GeoInfo struct {
	IP           string  `json:"ip"`
	IPv6         string  `json:"ipv6,omitempty"`
	CountryCode  string  `json:"country_code"`
	CountryName  string  `json:"country_name"`
	Region       string  `json:"region,omitempty"`
	RegionCode   string  `json:"region_code,omitempty"`
	City         string  `json:"city,omitempty"`
	Timezone     string  `json:"timezone,omitempty"`
	Latitude     float64 `json:"latitude,omitempty"`
	Longitude    float64 `json:"longitude,omitempty"`
	ASN          string  `json:"asn,omitempty"`
	ISP          string  `json:"isp,omitempty"`
	Org          string  `json:"org,omitempty"`
	IPType       string  `json:"ip_type,omitempty"` // residential | datacenter | isp | vpn | unknown
	Source       string  `json:"source,omitempty"`
	PolicyState  string  `json:"policy_state,omitempty"` // pass | warn | block | unknown
	PolicyReason string  `json:"policy_reason,omitempty"`
	CheckedAt    string  `json:"checked_at,omitempty"`
}

// ProxyNode represents an imported proxy outbound node.
type ProxyNode struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Group           string            `json:"group,omitempty"`
	Protocol        string            `json:"protocol"` // vless | vmess | trojan | ss | hysteria2 | tuic | socks5 | http | wireguard
	Server          string            `json:"server"`
	Port            int               `json:"port"`
	Username        string            `json:"username,omitempty"`
	Password        string            `json:"password,omitempty"` // encrypted at rest
	UUID            string            `json:"uuid,omitempty"`     // encrypted at rest
	AlterID         int               `json:"alter_id,omitempty"`
	Cipher          string            `json:"cipher,omitempty"`
	Flow            string            `json:"flow,omitempty"`
	Network         string            `json:"network,omitempty"` // tcp | ws | grpc | h2 | httpupgrade
	TLS             bool              `json:"tls,omitempty"`
	SNI             string            `json:"sni,omitempty"`
	ALPN            []string          `json:"alpn,omitempty"`
	Fingerprint     string            `json:"fingerprint,omitempty"` // uTLS fp: chrome, firefox, safari, random
	SkipCertVerify  bool              `json:"skip_cert_verify,omitempty"`
	RealityPubKey   string            `json:"reality_public_key,omitempty"`
	RealityShortID  string            `json:"reality_short_id,omitempty"`
	RealitySpiderX  string            `json:"reality_spider_x,omitempty"`
	WSPath          string            `json:"ws_path,omitempty"`
	WSHost          string            `json:"ws_host,omitempty"`
	GRPCServiceName string            `json:"grpc_service_name,omitempty"`
	Obfs            string            `json:"obfs,omitempty"`
	ObfsPassword    string            `json:"obfs_password,omitempty"` // encrypted at rest
	CongestionCtrl  string            `json:"congestion_control,omitempty"`
	UDPRelayMode    string            `json:"udp_relay_mode,omitempty"`
	UpMbps          int               `json:"up_mbps,omitempty"`
	DownMbps        int               `json:"down_mbps,omitempty"`
	Extra           map[string]string `json:"extra,omitempty"`
	RelayNodeID     string            `json:"relay_node_id,omitempty"` // optional dialer-proxy hop
	SubscriptionURL string            `json:"subscription_url,omitempty"`
	RawURI          string            `json:"raw_uri,omitempty"` // encrypted at rest
	HintRegion      string            `json:"hint_region,omitempty"`
	Tags            []string          `json:"tags,omitempty"`
	LatencyMs       int               `json:"latency_ms"`       // -1 = failed, 0 = untested
	Status          string            `json:"status"`           // untested | online | degraded | offline | blocked
	Geo             *GeoInfo          `json:"geo,omitempty"`
	LastError       string            `json:"last_error,omitempty"`
	LastCheckedAt   *time.Time        `json:"last_checked_at,omitempty"`
	HasSecret       bool              `json:"has_secret,omitempty"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

// GuestFingerprint defines deterministic, host-independent OS/hardware/browser profile traits.
type GuestFingerprint struct {
	Seed                string  `json:"seed"`
	OSFamily            string  `json:"os_family"` // debian13 | debian12 | ubuntu24
	Arch                string  `json:"arch"`      // x86_64 | aarch64
	Hostname            string  `json:"hostname"`
	Username            string  `json:"username"`
	MachineID           string  `json:"machine_id"`
	MACAddress          string  `json:"mac_address"`
	CPUCores            int     `json:"cpu_cores"`
	DeviceMemoryGB      int     `json:"device_memory_gb"`
	DisplayWidth        int     `json:"display_width"`
	DisplayHeight       int     `json:"display_height"`
	DeviceScaleFactor   float64 `json:"device_scale_factor"`
	BrowserWidth        int     `json:"browser_width"`
	BrowserHeight       int     `json:"browser_height"`
	GPUVendor           string  `json:"gpu_vendor"`
	GPURenderer         string  `json:"gpu_renderer"`
	AudioModel          string  `json:"audio_model"`
	AudioDescription    string  `json:"audio_description"`
	UserAgent           string  `json:"user_agent"`
	SecCHUA             string  `json:"sec_ch_ua"`
	SecCHUAPlatform     string  `json:"sec_ch_ua_platform"`
	WebRTCMode          string  `json:"webrtc_mode"`     // disable_non_proxied_udp | proxy_only | disabled
	CanvasMode          string  `json:"canvas_mode"`     // native | noise
	WebGLMode           string  `json:"webgl_mode"`      // native | noise | emulate
	AudioMode           string  `json:"audio_mode"`      // native | noise
	ClientRectsMode     string  `json:"client_rects_mode"`
	DoNotTrack          bool    `json:"do_not_track"`
	GeolocationMode     string  `json:"geolocation_mode"` // match_ip | custom | block
	Latitude            float64 `json:"latitude"`
	Longitude           float64 `json:"longitude"`
	GeoAccuracyM        int     `json:"geo_accuracy_m"`
	BlockQUIC           bool    `json:"block_quic"`
	BlockIPv6           bool    `json:"block_ipv6"`
	BlockLAN            bool    `json:"block_lan"`
	FailClosed          bool    `json:"fail_closed"`
	MatchNativeFonts    bool    `json:"match_native_fonts"`
	RemoveConflictFonts bool    `json:"remove_conflict_fonts"`
}

// LocaleConfig describes the target OS localization baked into a Box or remote host.
type LocaleConfig struct {
	RegionCode     string   `json:"region_code"`
	CountryCode    string   `json:"country_code"`
	CountryName    string   `json:"country_name"`
	NativeName     string   `json:"native_name"`
	Flag           string   `json:"flag"`
	Timezone       string   `json:"timezone"`
	Locale         string   `json:"locale"`       // e.g. en_US.UTF-8
	LanguageEnv    string   `json:"language_env"` // e.g. en_US:en
	LCTime         string   `json:"lc_time"`
	LCMonetary     string   `json:"lc_monetary"`
	LCNumeric      string   `json:"lc_numeric"`
	LCPaper        string   `json:"lc_paper"`
	KeyboardLayout string   `json:"keyboard_layout"`
	KeyboardVar    string   `json:"keyboard_variant,omitempty"`
	AcceptLanguage string   `json:"accept_language"`
	BrowserLang    string   `json:"browser_lang"`
	NTPServers     []string `json:"ntp_servers"`
	APTMirror      string   `json:"apt_mirror"`
	FontPackages   []string `json:"font_packages"`
	LocalePackages []string `json:"locale_packages"`
	DNSUpstream    []string `json:"dns_upstream"`
}

// AccountMeta tracks non-sensitive metadata for Claude multi-account organization.
type AccountMeta struct {
	Label       string `json:"label,omitempty"`
	Email       string `json:"email,omitempty"`
	Tier        string `json:"tier,omitempty"` // Free | Pro | Max5x | Max20x | Team | API
	AuthMode    string `json:"auth_mode,omitempty"` // oauth | api_key
	BaseURL     string `json:"base_url,omitempty"`
	APIKey      string `json:"api_key,omitempty"` // encrypted at rest
	HasAPIKey   bool   `json:"has_api_key,omitempty"`
	DefaultModel string `json:"default_model,omitempty"`
	Notes       string `json:"notes,omitempty"`
}

// Box represents an isolated Claude VM / sandbox profile ("管理魔盒").
type Box struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	Group           string           `json:"group,omitempty"`
	Color           string           `json:"color,omitempty"`
	Tags            []string         `json:"tags,omitempty"`
	Description     string           `json:"description,omitempty"`
	Driver            string           `json:"driver"` // qemu | auto | docker | wsl2 | lima | bundle
	GuestOS           string           `json:"guest_os,omitempty"`          // linux | windows
	ImageID           string           `json:"image_id,omitempty"`          // e.g. alpine-3.21-amd64, debian-13-amd64, ubuntu-24.04-amd64, windows-11-pure-amd64, custom
	ImageMirror       string           `json:"image_mirror,omitempty"`      // official | us | jp | de | cn-ustc ...
	WindowsLangSKU    string           `json:"windows_lang_sku,omitempty"`  // en-US | ja-JP | ko-KR | zh-TW | de-DE ...
	CustomImageURL    string           `json:"custom_image_url,omitempty"`  // user custom ISO/QCOW2/IMG URL
	CustomImageDigest string           `json:"custom_image_digest,omitempty"`
	LocalImagePath    string           `json:"local_image_path,omitempty"`  // local ISO/QCOW2 path
	ProxyCore         string           `json:"proxy_core"`                  // mihomo | sing-box | builtin
	NodeID            string           `json:"node_id"`
	RelayNodeID       string           `json:"relay_node_id,omitempty"`
	LocalProxyPort    int              `json:"local_proxy_port"`
	SSHPort           int              `json:"ssh_port,omitempty"`
	VNCPort           int              `json:"vnc_port,omitempty"`
	VMPID             int              `json:"vm_pid,omitempty"`
	Accel             string           `json:"accel,omitempty"` // kvm | whpx | hvf | tcg
	CPUs            int              `json:"cpus"`
	MemoryMB        int              `json:"memory_mb"`
	DiskGB          int              `json:"disk_gb"`
	SharedFolders   []string         `json:"shared_folders,omitempty"`
	AutoSyncLocale  bool             `json:"auto_sync_locale"`
	PreinstallClaude bool            `json:"preinstall_claude"`
	PreinstallBrowser bool           `json:"preinstall_browser"`
	Locale          LocaleConfig     `json:"locale"`
	Fingerprint     GuestFingerprint `json:"fingerprint"`
	Account         AccountMeta      `json:"account"`
	Status          string           `json:"status"` // draft | provisioned | running | stopped | error
	BundleDir       string           `json:"bundle_dir,omitempty"`
	RuntimeID       string           `json:"runtime_id,omitempty"`
	LastError       string           `json:"last_error,omitempty"`
	LastAuditScore  int              `json:"last_audit_score"`
	LastAuditGrade  string           `json:"last_audit_grade,omitempty"`
	LastAudit       *AuditReport     `json:"last_audit,omitempty"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
}

// SSHHost represents a user-imported remote Linux server managed via SSH.
type SSHHost struct {
	ID              string              `json:"id"`
	Name            string              `json:"name"`
	Group           string              `json:"group,omitempty"`
	Tags            []string            `json:"tags,omitempty"`
	Notes           string              `json:"notes,omitempty"`
	Host            string              `json:"host"`
	Port            int                 `json:"port"`
	Username        string              `json:"username"`
	AuthType        string              `json:"auth_type"` // password | key
	Password        string              `json:"password,omitempty"`        // encrypted at rest
	PrivateKey      string              `json:"private_key,omitempty"`     // encrypted at rest
	Passphrase      string              `json:"passphrase,omitempty"`      // encrypted at rest
	HasPassword     bool                `json:"has_password,omitempty"`
	HasPrivateKey   bool                `json:"has_private_key,omitempty"`
	HasPassphrase   bool                `json:"has_passphrase,omitempty"`
	JumpHostID         string              `json:"jump_host_id,omitempty"`
	ProxyCommand       string              `json:"proxy_command,omitempty"`        // e.g. "cloudflared access ssh --hostname %h"
	HostKeyFingerprint string              `json:"host_key_fingerprint,omitempty"` // optional SHA256:... pin
	ProxyNodeID        string              `json:"proxy_node_id,omitempty"`        // optional proxy bound to Claude on host
	ConnectViaProxy bool                `json:"connect_via_proxy,omitempty"` // dial SSH itself via ProxyNodeID
	TargetRegion    string              `json:"target_region,omitempty"`     // empty = auto match exit IP GeoIP
	SudoMode        string              `json:"sudo_mode,omitempty"`         // auto | root | nopass | password
	Status          string              `json:"status"`                      // untested | online | offline | error
	OSInfo          string              `json:"os_info,omitempty"`
	Arch            string              `json:"arch,omitempty"`
	Kernel          string              `json:"kernel,omitempty"`
	ClaudeVersion   string              `json:"claude_version,omitempty"`
	NodeVersion     string              `json:"node_version,omitempty"`
	LastError       string              `json:"last_error,omitempty"`
	LastConnectedAt *time.Time          `json:"last_connected_at,omitempty"`
	LastAudit       *AuditReport        `json:"last_audit,omitempty"`
	Snapshots       []RemediationRecord `json:"snapshots,omitempty"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
}

// AuditCheck represents one environment/fingerprint consistency check item.
type AuditCheck struct {
	ID          string `json:"id"`
	Category    string `json:"category"` // network | locale | time | fingerprint | browser | claude
	Title       string `json:"title"`
	TitleEn     string `json:"title_en"`
	Status      string `json:"status"`   // pass | warn | fail | skip
	Severity    string `json:"severity"` // critical | high | medium | low
	Weight      int    `json:"weight"`
	Current     string `json:"current"`
	Expected    string `json:"expected"`
	Detail      string `json:"detail"`
	Fixable     bool   `json:"fixable"`
	FixID       string `json:"fix_id,omitempty"`
	FixSummary  string `json:"fix_summary,omitempty"`
	FixWarning  string `json:"fix_warning,omitempty"`
}

// AuditReport summarizes a complete 14-point consistency audit.
type AuditReport struct {
	ID           string       `json:"id"`
	TargetType   string       `json:"target_type"` // ssh | box | local
	TargetID     string       `json:"target_id"`
	TargetName   string       `json:"target_name"`
	TargetRegion string       `json:"target_region"`
	TargetLocale LocaleConfig `json:"target_locale"`
	ExitGeo      *GeoInfo     `json:"exit_geo,omitempty"`
	Score        int          `json:"score"`
	Grade        string       `json:"grade"` // A+ | A | B | C | D | F
	PassCount    int          `json:"pass_count"`
	WarnCount    int          `json:"warn_count"`
	FailCount    int          `json:"fail_count"`
	SkipCount    int          `json:"skip_count"`
	FixableCount int          `json:"fixable_count"`
	Checks       []AuditCheck `json:"checks"`
	RawSummary   map[string]string `json:"raw_summary,omitempty"`
	DurationMs   int64        `json:"duration_ms"`
	CheckedAt    time.Time    `json:"checked_at"`
}

// RemediationRecord logs an applied server fix and its rollback snapshot path.
type RemediationRecord struct {
	SnapshotID  string    `json:"snapshot_id"`
	BackupDir   string    `json:"backup_dir"`
	Items       []string  `json:"items"`
	RegionCode  string    `json:"region_code"`
	BeforeScore int       `json:"before_score"`
	AfterScore  int       `json:"after_score"`
	Success     bool      `json:"success"`
	RolledBack  bool      `json:"rolled_back,omitempty"`
	Log         string    `json:"log,omitempty"`
	AppliedAt   time.Time `json:"applied_at"`
}

// ExitPolicyConfig controls Fail-Closed network egress rules.
type ExitPolicyConfig struct {
	FailClosed         bool     `json:"fail_closed"`
	BlockedCountries   []string `json:"blocked_countries"`
	AllowedCountries   []string `json:"allowed_countries,omitempty"` // empty = allow all non-blocked
	DenyDatacenterWarn bool     `json:"deny_datacenter_warn"`
	BlockIPv6          bool     `json:"block_ipv6"`
	BlockQUIC          bool     `json:"block_quic"`
	BlockLAN           bool     `json:"block_lan"`
	EnforceRemoteDNS   bool     `json:"enforce_remote_dns"`
	ProtectSSHPort     bool     `json:"protect_ssh_port"`
	MaxClockDriftSec   int      `json:"max_clock_drift_sec"`
}

// AppSettings stores user interface and external binary path preferences.
type AppSettings struct {
	Language        string `json:"language"` // zh-CN | en-US
	Theme           string `json:"theme"`    // dark | light
	DefaultDriver   string `json:"default_driver"`
	DefaultCore     string `json:"default_proxy_core"`
	DefaultRegion   string `json:"default_region"`
	MihomoPath      string `json:"mihomo_path,omitempty"`
	SingBoxPath     string `json:"singbox_path,omitempty"`
	ChromiumPath    string `json:"chromium_path,omitempty"`
	QEMUPath        string `json:"qemu_path,omitempty"`
	LimaPath        string `json:"lima_path,omitempty"`
	BaseProxyPort   int    `json:"base_proxy_port"`
	GeoIPTimeoutSec int    `json:"geoip_timeout_sec"`
}

// ActivityEvent tracks audit/operations timeline entries.
type ActivityEvent struct {
	ID        string    `json:"id"`
	Level     string    `json:"level"`    // info | success | warn | error
	Category  string    `json:"category"` // box | node | ssh | audit | fix | system
	Title     string    `json:"title"`
	Detail    string    `json:"detail,omitempty"`
	TargetID  string    `json:"target_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Subscription tracks a remote proxy subscription URL.
type Subscription struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	URL           string     `json:"url"`
	NodeCount     int        `json:"node_count"`
	LastUpdatedAt *time.Time `json:"last_updated_at,omitempty"`
	LastError     string     `json:"last_error,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// Database represents the serialized root document persisted to state.json.
type Database struct {
	SchemaVersion int              `json:"schema_version"`
	Nodes         []ProxyNode      `json:"nodes"`
	Subscriptions []Subscription   `json:"subscriptions"`
	Boxes         []Box            `json:"boxes"`
	SSHHosts      []SSHHost        `json:"ssh_hosts"`
	ExitPolicy    ExitPolicyConfig `json:"exit_policy"`
	Settings      AppSettings      `json:"settings"`
	Activities    []ActivityEvent  `json:"activities"`
}
