import type {
  AppSettings,
  AuditReport,
  Box,
  BundleFile,
  DashboardData,
  ExitPolicyConfig,
  FixPlan,
  GuestFingerprint,
  LocaleConfig,
  ProxyNode,
  RegionPreset,
  RemediationRecord,
  ServerClaudeStatus,
  SSHHost,
  Subscription,
} from './types';

async function req<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers || {}),
    },
  });
  const text = await res.text();
  let data: unknown = {};
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = { error: text };
    }
  }
  if (!res.ok) {
    const errObj = data as { error?: string; message?: string };
    throw new Error(errObj?.error || errObj?.message || `HTTP ${res.status}`);
  }
  return data as T;
}

export const api = {
  dashboard: () => req<DashboardData>('/api/v1/dashboard'),
  regions: () => req<{ items: RegionPreset[] }>('/api/v1/regions'),
  regionScript: (code: string) => fetch(`/api/v1/regions/${encodeURIComponent(code)}/script`).then((r) => r.text()),

  // Proxy Nodes
  nodes: () => req<{ items: ProxyNode[] }>('/api/v1/nodes'),
  createNode: (node: Partial<ProxyNode>) => req<ProxyNode>('/api/v1/nodes', { method: 'POST', body: JSON.stringify(node) }),
  updateNode: (id: string, node: Partial<ProxyNode>) => req<ProxyNode>(`/api/v1/nodes/${id}`, { method: 'PUT', body: JSON.stringify(node) }),
  deleteNode: (id: string) => req(`/api/v1/nodes/${id}`, { method: 'DELETE' }),
  importNodes: (payload: { content?: string; subscription_url?: string; group?: string; sub_name?: string }) =>
    req<{ format: string; imported: number; warnings?: string[]; items: ProxyNode[] }>('/api/v1/nodes/import', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  probeNode: (id: string) =>
    req<{ node: ProxyNode; probe: { latency_ms: number; status: string; message: string; error?: string } }>(`/api/v1/nodes/${id}/probe`, {
      method: 'POST',
    }),
  probeAllNodes: () => req<{ items: ProxyNode[] }>('/api/v1/nodes/probe-all', { method: 'POST' }),
  nodeConfig: (id: string, tun = true) =>
    req<{ mihomo_yaml: string; singbox_json: string; nftables: string }>(`/api/v1/nodes/${id}/config?tun=${tun ? 1 : 0}`),
  subscriptions: () => req<{ items: Subscription[] }>('/api/v1/subscriptions'),
  refreshSub: (id: string) => req<{ imported: number }>(`/api/v1/subscriptions/${id}/refresh`, { method: 'POST' }),
  deleteSub: (id: string) => req(`/api/v1/subscriptions/${id}`, { method: 'DELETE' }),

  // Boxes
  boxes: () => req<{ items: Box[] }>('/api/v1/boxes'),
  previewFingerprint: (payload: { seed?: string; region_code?: string; node_id?: string; os_family?: string; arch?: string }) =>
    req<{ locale: LocaleConfig; fingerprint: GuestFingerprint; preset: RegionPreset }>('/api/v1/boxes/preview-fingerprint', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  createBox: (box: Partial<Box>) => req<{ box: Box }>('/api/v1/boxes', { method: 'POST', body: JSON.stringify(box) }),
  updateBox: (id: string, box: Partial<Box>) => req<Box>(`/api/v1/boxes/${id}`, { method: 'PUT', body: JSON.stringify(box) }),
  deleteBox: (id: string) => req(`/api/v1/boxes/${id}`, { method: 'DELETE' }),
  provisionBox: (id: string) => req<{ box: Box }>(`/api/v1/boxes/${id}/provision`, { method: 'POST' }),
  boxBundle: (id: string) => req<{ box_id: string; bundle_dir: string; files: BundleFile[] }>(`/api/v1/boxes/${id}/bundle`),
  startBox: (id: string) => req<{ box: Box; message: string; core_msg?: string }>(`/api/v1/boxes/${id}/start`, { method: 'POST' }),
  stopBox: (id: string) => req<{ box: Box; message: string }>(`/api/v1/boxes/${id}/stop`, { method: 'POST' }),
  launchBrowser: (id: string) => req<{ message: string }>(`/api/v1/boxes/${id}/browser`, { method: 'POST' }),
  cloneBox: (id: string) => req<Box>(`/api/v1/boxes/${id}/clone`, { method: 'POST' }),
  resetFingerprint: (id: string) => req<Box>(`/api/v1/boxes/${id}/reset-fingerprint`, { method: 'POST' }),
  syncNodeRegion: (id: string) => req<Box>(`/api/v1/boxes/${id}/sync-node-region`, { method: 'POST' }),

  // SSH Hosts
  sshHosts: () => req<{ items: SSHHost[] }>('/api/v1/ssh'),
  createSSH: (host: Partial<SSHHost>) => req<SSHHost>('/api/v1/ssh', { method: 'POST', body: JSON.stringify(host) }),
  updateSSH: (id: string, host: Partial<SSHHost>) => req<SSHHost>(`/api/v1/ssh/${id}`, { method: 'PUT', body: JSON.stringify(host) }),
  deleteSSH: (id: string) => req(`/api/v1/ssh/${id}`, { method: 'DELETE' }),
  importSSHConfig: (payload: { content?: string; from_local_config?: boolean; read_identity_files?: boolean }) =>
    req<{ imported: number; items: SSHHost[] }>('/api/v1/ssh/import-config', { method: 'POST', body: JSON.stringify(payload) }),
  testSSH: (id: string) => req<{ ok: boolean; host: SSHHost; status?: ServerClaudeStatus; error?: string }>(`/api/v1/ssh/${id}/test`, { method: 'POST' }),
  inspectSSHClaude: (id: string) => req<ServerClaudeStatus>(`/api/v1/ssh/${id}/claude`),
  installSSHClaude: (id: string, method: 'npm' | 'native', proxy_url = '') =>
    req<{ success: boolean; stdout: string; stderr: string; status: ServerClaudeStatus }>(`/api/v1/ssh/${id}/claude/install`, {
      method: 'POST',
      body: JSON.stringify({ method, proxy_url }),
    }),
  configSSHClaude: (id: string, payload: Record<string, unknown>) =>
    req<{ message: string }>(`/api/v1/ssh/${id}/claude/config`, { method: 'POST', body: JSON.stringify(payload) }),
  deploySSHProxy: (id: string, payload: { node_id: string; core: string; listen_port: number }) =>
    req<{ message: string }>(`/api/v1/ssh/${id}/deploy-proxy`, { method: 'POST', body: JSON.stringify(payload) }),
  auditSSH: (id: string, target_region = '') =>
    req<AuditReport>(`/api/v1/ssh/${id}/audit`, { method: 'POST', body: JSON.stringify({ target_region }) }),
  fixPlanSSH: (id: string, payload: { items: string[]; target_region?: string; custom_hostname?: string }) =>
    req<FixPlan>(`/api/v1/ssh/${id}/fix/plan`, { method: 'POST', body: JSON.stringify(payload) }),
  fixApplySSH: (id: string, payload: { items: string[]; target_region?: string; custom_hostname?: string }) =>
    req<{ snapshot_id: string; success: boolean; log: string; before_score: number; after_score: number; record: RemediationRecord; after_audit?: AuditReport }>(
      `/api/v1/ssh/${id}/fix/apply`,
      { method: 'POST', body: JSON.stringify(payload) },
    ),
  fixRollbackSSH: (id: string, snapshot_id: string) =>
    req<{ message: string; after_audit?: AuditReport }>(`/api/v1/ssh/${id}/fix/rollback`, {
      method: 'POST',
      body: JSON.stringify({ snapshot_id }),
    }),

  // Local Audit, Policy & Settings
  localAudit: (target_region = '') => req<AuditReport>('/api/v1/audit/local', { method: 'POST', body: JSON.stringify({ target_region }) }),
  policy: () => req<ExitPolicyConfig>('/api/v1/policy'),
  savePolicy: (p: ExitPolicyConfig) => req<ExitPolicyConfig>('/api/v1/policy', { method: 'PUT', body: JSON.stringify(p) }),
  settings: () => req<AppSettings>('/api/v1/settings'),
  saveSettings: (s: AppSettings) => req<AppSettings>('/api/v1/settings', { method: 'PUT', body: JSON.stringify(s) }),
};
