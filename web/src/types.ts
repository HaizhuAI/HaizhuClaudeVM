export interface VersionInfo {
  app_name: string;
  version: string;
  commit: string;
  build_date: string;
  go_version: string;
  os: string;
  arch: string;
  repo_url: string;
}

export interface GeoInfo {
  ip: string;
  ipv6?: string;
  country_code: string;
  country_name: string;
  region?: string;
  region_code?: string;
  city?: string;
  timezone?: string;
  latitude?: number;
  longitude?: number;
  asn?: string;
  isp?: string;
  org?: string;
  ip_type?: string;
  source?: string;
  policy_state?: 'pass' | 'warn' | 'block' | 'unknown';
  policy_reason?: string;
  checked_at?: string;
}

export interface ProxyNode {
  id: string;
  name: string;
  group?: string;
  protocol: string;
  server: string;
  port: number;
  username?: string;
  password?: string;
  uuid?: string;
  cipher?: string;
  flow?: string;
  network?: string;
  tls?: boolean;
  sni?: string;
  alpn?: string[];
  fingerprint?: string;
  skip_cert_verify?: boolean;
  reality_public_key?: string;
  reality_short_id?: string;
  ws_path?: string;
  ws_host?: string;
  grpc_service_name?: string;
  relay_node_id?: string;
  hint_region?: string;
  latency_ms: number;
  status: 'untested' | 'online' | 'degraded' | 'offline' | 'blocked';
  geo?: GeoInfo;
  last_error?: string;
  last_checked_at?: string;
  has_secret?: boolean;
  created_at: string;
  updated_at: string;
}

export interface LocaleConfig {
  region_code: string;
  country_code: string;
  country_name: string;
  native_name: string;
  flag: string;
  timezone: string;
  locale: string;
  language_env: string;
  lc_time: string;
  lc_monetary: string;
  lc_numeric: string;
  lc_paper: string;
  keyboard_layout: string;
  keyboard_variant?: string;
  accept_language: string;
  browser_lang: string;
  ntp_servers: string[];
  apt_mirror: string;
  font_packages: string[];
  locale_packages: string[];
  dns_upstream: string[];
}

export interface RegionPreset extends LocaleConfig {
  city: string;
  latitude: number;
  longitude: number;
  timezones: string[];
  hostname_prefix: string[];
  username_pool: string[];
  claude_supported: boolean;
  notes?: string;
}

export interface GuestFingerprint {
  seed: string;
  os_family: string;
  arch: string;
  hostname: string;
  username: string;
  machine_id: string;
  mac_address: string;
  cpu_cores: number;
  device_memory_gb: number;
  display_width: number;
  display_height: number;
  device_scale_factor: number;
  browser_width: number;
  browser_height: number;
  gpu_vendor: string;
  gpu_renderer: string;
  audio_model: string;
  audio_description: string;
  user_agent: string;
  sec_ch_ua: string;
  sec_ch_ua_platform: string;
  webrtc_mode: string;
  canvas_mode: string;
  webgl_mode: string;
  audio_mode: string;
  client_rects_mode: string;
  do_not_track: boolean;
  geolocation_mode: string;
  latitude: number;
  longitude: number;
  geo_accuracy_m: number;
  block_quic: boolean;
  block_ipv6: boolean;
  block_lan: boolean;
  fail_closed: boolean;
  match_native_fonts: boolean;
  remove_conflict_fonts: boolean;
}

export interface AccountMeta {
  label?: string;
  email?: string;
  tier?: string;
  auth_mode?: string;
  base_url?: string;
  api_key?: string;
  has_api_key?: boolean;
  default_model?: string;
  notes?: string;
}

export interface Box {
  id: string;
  name: string;
  group?: string;
  color?: string;
  tags?: string[];
  description?: string;
  driver: string;
  proxy_core: string;
  node_id: string;
  relay_node_id?: string;
  local_proxy_port: number;
  cpus: number;
  memory_mb: number;
  disk_gb: number;
  shared_folders?: string[];
  auto_sync_locale: boolean;
  preinstall_claude: boolean;
  preinstall_browser: boolean;
  locale: LocaleConfig;
  fingerprint: GuestFingerprint;
  account: AccountMeta;
  status: 'draft' | 'provisioned' | 'running' | 'stopped' | 'error';
  bundle_dir?: string;
  last_error?: string;
  last_audit_score: number;
  last_audit_grade?: string;
  created_at: string;
  updated_at: string;
}

export interface AuditCheck {
  id: string;
  category: string;
  title: string;
  title_en: string;
  status: 'pass' | 'warn' | 'fail' | 'skip';
  severity: string;
  weight: number;
  current: string;
  expected: string;
  detail: string;
  fixable: boolean;
  fix_id?: string;
  fix_summary?: string;
  fix_warning?: string;
}

export interface AuditReport {
  id: string;
  target_type: string;
  target_id: string;
  target_name: string;
  target_region: string;
  target_locale: LocaleConfig;
  exit_geo?: GeoInfo;
  score: number;
  grade: string;
  pass_count: number;
  warn_count: number;
  fail_count: number;
  skip_count: number;
  fixable_count: number;
  checks: AuditCheck[];
  raw_summary?: Record<string, string>;
  duration_ms: number;
  checked_at: string;
}

export interface RemediationRecord {
  snapshot_id: string;
  backup_dir: string;
  items: string[];
  region_code: string;
  before_score: number;
  after_score: number;
  success: boolean;
  rolled_back?: boolean;
  log?: string;
  applied_at: string;
}

export interface SSHHost {
  id: string;
  name: string;
  group?: string;
  tags?: string[];
  notes?: string;
  host: string;
  port: number;
  username: string;
  auth_type: 'password' | 'key';
  password?: string;
  private_key?: string;
  passphrase?: string;
  has_password?: boolean;
  has_private_key?: boolean;
  proxy_command?: string;
  host_key_fingerprint?: string;
  jump_host_id?: string;
  proxy_node_id?: string;
  connect_via_proxy?: boolean;
  target_region?: string;
  sudo_mode?: string;
  status: 'untested' | 'online' | 'offline' | 'error';
  os_info?: string;
  arch?: string;
  kernel?: string;
  claude_version?: string;
  node_version?: string;
  last_error?: string;
  last_connected_at?: string;
  last_audit?: AuditReport;
  snapshots?: RemediationRecord[];
  created_at: string;
  updated_at: string;
}

export interface FixAction {
  id: string;
  title: string;
  description: string;
  files: string[];
  commands: string;
  risk: 'low' | 'medium' | 'high';
  warning?: string;
}

export interface FixPlan {
  snapshot_id: string;
  backup_dir: string;
  region_code: string;
  timezone: string;
  locale: string;
  actions: FixAction[];
  full_script: string;
}

export interface ToolCapability {
  name: string;
  available: boolean;
  path?: string;
  version?: string;
  category: string;
  note?: string;
}

export interface HostCapabilities {
  os: string;
  arch: string;
  hostname: string;
  recommended_driver: string;
  tools: ToolCapability[];
}

export interface ExitPolicyConfig {
  fail_closed: boolean;
  blocked_countries: string[];
  allowed_countries?: string[];
  deny_datacenter_warn: boolean;
  block_ipv6: boolean;
  block_quic: boolean;
  block_lan: boolean;
  enforce_remote_dns: boolean;
  protect_ssh_port: boolean;
  max_clock_drift_sec: number;
}

export interface AppSettings {
  language: 'zh-CN' | 'en-US';
  theme: 'dark' | 'light';
  default_driver: string;
  default_proxy_core: string;
  default_region: string;
  mihomo_path?: string;
  singbox_path?: string;
  chromium_path?: string;
  qemu_path?: string;
  lima_path?: string;
  base_proxy_port: number;
  geoip_timeout_sec: number;
}

export interface ActivityEvent {
  id: string;
  level: 'info' | 'success' | 'warn' | 'error';
  category: string;
  title: string;
  detail?: string;
  target_id?: string;
  created_at: string;
}

export interface Subscription {
  id: string;
  name: string;
  url: string;
  node_count: number;
  last_updated_at?: string;
  last_error?: string;
  created_at: string;
}

export interface DashboardData {
  version: VersionInfo;
  stats: {
    total_boxes: number;
    running_boxes: number;
    provisioned_boxes: number;
    total_nodes: number;
    online_nodes: number;
    blocked_nodes: number;
    total_ssh_hosts: number;
    online_ssh_hosts: number;
    audited_hosts: number;
    avg_audit_score: number;
    region_presets: number;
    active_cores: number;
  };
  capabilities: HostCapabilities;
  policy: ExitPolicyConfig;
  cores: Array<{ box_id: string; core: string; port: number; pid: number; running: boolean }>;
  activities: ActivityEvent[];
}

export interface BundleFile {
  path: string;
  size: number;
  content: string;
}

export interface ServerClaudeStatus {
  os_pretty: string;
  arch: string;
  kernel: string;
  hostname: string;
  cpus: string;
  mem_total_mb: string;
  disk_free: string;
  node_version: string;
  npm_version: string;
  git_version: string;
  claude_installed: boolean;
  claude_version: string;
  claude_path: string;
  settings_json?: Record<string, unknown>;
  proxy_service: string;
  active_proxy_env: string;
  has_docker: boolean;
  has_chromium: boolean;
}
