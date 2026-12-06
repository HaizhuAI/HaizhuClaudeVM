import { useEffect, useState } from 'react';
import {
  AlertTriangle,
  Bot,
  CheckCircle2,
  Download,
  Eye,
  FileUp,
  History,
  Loader2,
  PlugZap,
  Plus,
  Radar,
  RotateCcw,
  Send,
  Server,
  ShieldAlert,
  Sparkles,
  Terminal as TerminalIcon,
  Trash2,
  Wrench,
} from 'lucide-react';
import type { AuditReport, FixPlan, ProxyNode, RegionPreset, ServerClaudeStatus, SSHHost } from '../types';
import { api } from '../api';
import { CodeViewer, EmptyState, Modal, ScoreRing, StatusBadge } from '../components/UI';
import { WebTerminal } from '../components/WebTerminal';

export function SSHPage({
  hosts,
  nodes,
  regions,
  onReload,
  onToast,
}: {
  hosts: SSHHost[];
  nodes: ProxyNode[];
  regions: RegionPreset[];
  onReload: () => Promise<void>;
  onToast: (level: 'success' | 'error' | 'warn' | 'info', msg: string) => void;
}) {
  const [selectedId, setSelectedId] = useState<string>(hosts[0]?.id || '');
  const [detailTab, setDetailTab] = useState<'audit' | 'claude' | 'terminal' | 'snapshots'>('audit');

  // Add/Edit Modal
  const [addOpen, setAddOpen] = useState(false);
  const [fName, setFName] = useState('');
  const [fHost, setFHost] = useState('');
  const [fPort, setFPort] = useState(22);
  const [fUser, setFUser] = useState('root');
  const [fAuth, setFAuth] = useState<'password' | 'key'>('password');
  const [fPass, setFPass] = useState('');
  const [fKey, setFKey] = useState('');
  const [fPassphrase, setFPassphrase] = useState('');
  const [fProxyCmd, setFProxyCmd] = useState('');
  const [fHostFP, setFHostFP] = useState('');
  const [fRegion, setFRegion] = useState('');
  const [fNotes, setFNotes] = useState('');
  const [savingHost, setSavingHost] = useState(false);

  // Import ~/.ssh/config Modal
  const [impOpen, setImpOpen] = useState(false);
  const [impText, setImpText] = useState('');
  const [impReadKeys, setImpReadKeys] = useState(false);

  // Audit & Fix states
  const [overrideRegion, setOverrideRegion] = useState('');
  const [auditing, setAuditing] = useState(false);
  const [testing, setTesting] = useState(false);
  const [selectedFixes, setSelectedFixes] = useState<string[]>([]);
  const [fixPlan, setFixPlan] = useState<FixPlan | null>(null);
  const [applyingFix, setApplyingFix] = useState(false);
  const [lastFixLog, setLastFixLog] = useState<{ before: number; after: number; snapshot: string; log: string } | null>(null);
  const [statusFilter, setStatusFilter] = useState<'all' | 'issue'>('all');

  // Claude remote manager states
  const [claudeStatus, setClaudeStatus] = useState<ServerClaudeStatus | null>(null);
  const [loadingClaude, setLoadingClaude] = useState(false);
  const [installingClaude, setInstallingClaude] = useState(false);
  const [installLog, setInstallLog] = useState('');
  const [installMethod, setInstallMethod] = useState<'npm' | 'native'>('npm');
  const [cfgModel, setCfgModel] = useState('');
  const [cfgBaseURL, setCfgBaseURL] = useState('');
  const [cfgAPIKey, setCfgAPIKey] = useState('');
  const [cfgProxyURL, setCfgProxyURL] = useState('');
  const [deployNodeId, setDeployNodeId] = useState('');
  const [deployCore, setDeployCore] = useState('mihomo');
  const [deployPort, setDeployPort] = useState(17890);

  const selectedHost = hosts.find((h) => h.id === selectedId) || hosts[0] || null;

  useEffect(() => {
    if (!selectedId && hosts.length > 0) {
      setSelectedId(hosts[0].id);
    }
  }, [hosts, selectedId]);

  useEffect(() => {
    if (selectedHost?.last_audit) {
      const fixIds = Array.from(
        new Set(
          selectedHost.last_audit.checks
            .filter((c) => c.fixable && c.status !== 'pass' && c.fix_id && c.fix_id !== 'proxy_env')
            .map((c) => c.fix_id!),
        ),
      );
      setSelectedFixes(fixIds);
    } else {
      setSelectedFixes([]);
    }
    setOverrideRegion(selectedHost?.target_region || '');
    setLastFixLog(null);
    setClaudeStatus(null);
    setInstallLog('');
  }, [selectedHost?.id]);

  const handleCreateHost = async () => {
    if (!fHost.trim()) {
      onToast('warn', '请输入服务器主机名或 IP');
      return;
    }
    setSavingHost(true);
    try {
      const created = await api.createSSH({
        name: fName.trim() || fHost.trim(),
        host: fHost.trim(),
        port: fPort,
        username: fUser.trim() || 'root',
        auth_type: fAuth,
        password: fAuth === 'password' ? fPass : undefined,
        private_key: fAuth === 'key' ? fKey : undefined,
        passphrase: fAuth === 'key' ? fPassphrase : undefined,
        proxy_command: fProxyCmd.trim() || undefined,
        host_key_fingerprint: fHostFP.trim() || undefined,
        target_region: fRegion || undefined,
        notes: fNotes.trim() || undefined,
      });
      setAddOpen(false);
      setFName('');
      setFHost('');
      setFPass('');
      setFKey('');
      setFProxyCmd('');
      setFHostFP('');
      setSelectedId(created.id);
      await onReload();
      onToast('success', `已加密导入 SSH 服务器「${created.name}」`);
    } catch (e) {
      onToast('error', (e as Error).message);
    } finally {
      setSavingHost(false);
    }
  };

  const handleTest = async (host: SSHHost) => {
    setTesting(true);
    try {
      const res = await api.testSSH(host.id);
      await onReload();
      if (res.status) setClaudeStatus(res.status);
      onToast('success', `SSH 连接成功：${res.status?.os_pretty || host.name}`);
    } catch (e) {
      await onReload();
      onToast('error', `连接失败：${(e as Error).message}`);
    } finally {
      setTesting(false);
    }
  };

  const handleAudit = async (host: SSHHost) => {
    setAuditing(true);
    try {
      const rep = await api.auditSSH(host.id, overrideRegion);
      await onReload();
      const fixIds = Array.from(
        new Set(rep.checks.filter((c) => c.fixable && c.status !== 'pass' && c.fix_id && c.fix_id !== 'proxy_env').map((c) => c.fix_id!)),
      );
      setSelectedFixes(fixIds);
      onToast('info', `14 项环境体检完成：${rep.score}/100 (${rep.grade}) · 可修复 ${fixIds.length} 项`);
    } catch (e) {
      onToast('error', (e as Error).message);
    } finally {
      setAuditing(false);
    }
  };

  const openDryRun = async (items: string[]) => {
    if (!selectedHost) return;
    if (items.length === 0) {
      onToast('warn', '请至少勾选一项要修复的项目');
      return;
    }
    try {
      const plan = await api.fixPlanSSH(selectedHost.id, { items, target_region: overrideRegion });
      setFixPlan(plan);
    } catch (e) {
      onToast('error', (e as Error).message);
    }
  };

  const executeFix = async (items: string[]) => {
    if (!selectedHost) return;
    setApplyingFix(true);
    try {
      const res = await api.fixApplySSH(selectedHost.id, { items, target_region: overrideRegion });
      setFixPlan(null);
      setLastFixLog({ before: res.before_score, after: res.after_score, snapshot: res.snapshot_id, log: res.log });
      await onReload();
      onToast(
        res.success ? 'success' : 'warn',
        `修复完成！评分 ${res.before_score} → ${res.after_score}（快照 ${res.snapshot_id}）`,
      );
    } catch (e) {
      onToast('error', (e as Error).message);
    } finally {
      setApplyingFix(false);
    }
  };

  const loadClaude = async (host: SSHHost) => {
    setLoadingClaude(true);
    try {
      const st = await api.inspectSSHClaude(host.id);
      setClaudeStatus(st);
      const settings = st.settings_json || {};
      setCfgModel(String(settings.model || ''));
      const env = (settings.env as Record<string, string>) || {};
      setCfgBaseURL(env.ANTHROPIC_BASE_URL || '');
      setCfgProxyURL(env.HTTPS_PROXY || env.HTTP_PROXY || '');
    } catch (e) {
      onToast('error', (e as Error).message);
    } finally {
      setLoadingClaude(false);
    }
  };

  const toggleFix = (fixId: string) => {
    setSelectedFixes((prev) => (prev.includes(fixId) ? prev.filter((x) => x !== fixId) : [...prev, fixId]));
  };

  const audit: AuditReport | undefined = selectedHost?.last_audit;
  const visibleChecks = (audit?.checks || []).filter((c) => (statusFilter === 'issue' ? c.status !== 'pass' : true));

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-lg font-bold tracking-tight">SSH 服务器 · Claude 运维与指纹体检</h1>
          <p className="text-xs text-[var(--text-secondary)]">
            导入自有 VPS（支持直连、私钥、跳板机与 Cloudflare Tunnel <code className="font-mono">ProxyCommand</code>），一键安装 Claude Code、14 项环境一致性检测与快照回滚修复
          </p>
        </div>
        <div className="flex items-center gap-2">
          <button type="button" onClick={() => setImpOpen(true)} className="btn-ghost px-3 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer">
            <FileUp className="w-3.5 h-3.5" /> 导入 ssh config
          </button>
          <button type="button" onClick={() => setAddOpen(true)} className="btn-accent px-3.5 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer">
            <Plus className="w-3.5 h-3.5" /> 添加 SSH 服务器
          </button>
        </div>
      </div>

      {hosts.length === 0 ? (
        <EmptyState
          icon={<Server className="w-6 h-6" />}
          title="尚未导入 SSH 服务器"
          description="添加你的 Linux VPS（支持密码 / OpenSSH 私钥 / cloudflared ProxyCommand），即可执行类似 Claude Cage 的全维度时区、IP 出口、DNS、系统语言、字体、Node Intl、WebRTC 策略检测并一键修复不一致项。"
          action={
            <button type="button" onClick={() => setAddOpen(true)} className="btn-accent px-4 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer">
              <Plus className="w-3.5 h-3.5" /> 添加首台服务器
            </button>
          }
        />
      ) : (
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-5">
          {/* Left Server List */}
          <div className="lg:col-span-3 space-y-2.5">
            {hosts.map((h) => {
              const active = selectedHost?.id === h.id;
              return (
                <button
                  key={h.id}
                  type="button"
                  onClick={() => setSelectedId(h.id)}
                  className={`w-full text-left rounded-2xl p-3.5 transition-all cursor-pointer border ${
                    active
                      ? 'surface border-[#D97757]/55 ring-1 ring-[#D97757]/25'
                      : 'surface hover:border-[var(--border-strong)]'
                  }`}
                >
                  <div className="flex items-start justify-between gap-2">
                    <div className="min-w-0">
                      <div className="text-xs font-semibold truncate">{h.name}</div>
                      <div className="text-[11px] font-mono text-[var(--text-muted)] truncate mt-0.5">
                        {h.username}@{h.host}:{h.port}
                      </div>
                    </div>
                    <StatusBadge status={h.status} />
                  </div>
                  <div className="flex items-center justify-between gap-2 mt-2.5 text-[11px]">
                    <span className="text-[var(--text-secondary)] truncate">
                      {h.proxy_command ? '⚡ ProxyCommand' : h.os_info || '待检测'}
                    </span>
                    {h.last_audit && (
                      <span
                        className={`font-mono font-bold tabular-nums px-1.5 py-0.5 rounded ${
                          h.last_audit.score >= 85
                            ? 'bg-emerald-500/15 text-emerald-400'
                            : h.last_audit.score >= 65
                              ? 'bg-amber-500/15 text-amber-400'
                              : 'bg-rose-500/15 text-rose-400'
                        }`}
                      >
                        {h.last_audit.score} {h.last_audit.grade}
                      </span>
                    )}
                  </div>
                </button>
              );
            })}
          </div>

          {/* Right Workbench */}
          {selectedHost && (
            <div className="lg:col-span-9 space-y-4">
              {/* Server Header */}
              <div className="surface rounded-2xl p-4 flex flex-wrap items-center justify-between gap-3">
                <div className="space-y-0.5 min-w-0">
                  <div className="flex items-center gap-2 flex-wrap">
                    <h2 className="text-base font-bold">{selectedHost.name}</h2>
                    <StatusBadge status={selectedHost.status} />
                    {selectedHost.claude_version && (
                      <span className="px-2 py-0.5 rounded-full text-[11px] font-mono bg-[var(--accent-soft)] text-[var(--accent)]">
                        {selectedHost.claude_version}
                      </span>
                    )}
                  </div>
                  <div className="text-xs font-mono text-[var(--text-secondary)] truncate">
                    {selectedHost.username}@{selectedHost.host}:{selectedHost.port}
                    {selectedHost.os_info ? ` · ${selectedHost.os_info}` : ''}
                    {selectedHost.proxy_command ? ` · ProxyCommand: ${selectedHost.proxy_command}` : ''}
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  <button
                    type="button"
                    disabled={testing}
                    onClick={() => handleTest(selectedHost)}
                    className="btn-ghost px-3 py-1.5 text-xs inline-flex items-center gap-1.5 cursor-pointer"
                  >
                    {testing ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <PlugZap className="w-3.5 h-3.5 text-emerald-400" />}
                    测试连接
                  </button>
                  <button
                    type="button"
                    disabled={auditing}
                    onClick={() => {
                      setDetailTab('audit');
                      handleAudit(selectedHost);
                    }}
                    className="btn-accent px-3 py-1.5 text-xs inline-flex items-center gap-1.5 cursor-pointer"
                  >
                    {auditing ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Radar className="w-3.5 h-3.5" />}
                    14 项环境体检
                  </button>
                  <button
                    type="button"
                    onClick={async () => {
                      if (window.confirm(`确定删除 SSH 服务器「${selectedHost.name}」吗？`)) {
                        await api.deleteSSH(selectedHost.id);
                        setSelectedId('');
                        await onReload();
                      }
                    }}
                    className="p-1.5 rounded-lg text-[var(--text-muted)] hover:text-rose-400 hover:bg-rose-500/10 cursor-pointer"
                    title="删除服务器"
                  >
                    <Trash2 className="w-4 h-4" />
                  </button>
                </div>
              </div>

              {/* Tabs */}
              <div className="flex flex-wrap gap-1.5 surface rounded-2xl p-1.5 w-fit text-xs">
                {[
                  { id: 'audit', label: '指纹体检 & 一键修复', icon: <ShieldAlert className="w-3.5 h-3.5" /> },
                  { id: 'claude', label: 'Claude 安装与配置', icon: <Bot className="w-3.5 h-3.5" /> },
                  { id: 'terminal', label: 'Web SSH 终端', icon: <TerminalIcon className="w-3.5 h-3.5" /> },
                  { id: 'snapshots', label: `备份快照 (${selectedHost.snapshots?.length || 0})`, icon: <History className="w-3.5 h-3.5" /> },
                ].map((t) => (
                  <button
                    key={t.id}
                    type="button"
                    onClick={() => {
                      setDetailTab(t.id as typeof detailTab);
                      if (t.id === 'claude' && !claudeStatus) loadClaude(selectedHost);
                    }}
                    className={`px-3 py-1.5 rounded-xl inline-flex items-center gap-1.5 cursor-pointer transition-colors ${
                      detailTab === t.id
                        ? 'bg-[var(--accent-soft)] text-[var(--accent)] font-medium'
                        : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
                    }`}
                  >
                    {t.icon} {t.label}
                  </button>
                ))}
              </div>

              {/* TAB 1: 14-Point Audit & One-Click Fix */}
              {detailTab === 'audit' && (
                <div className="space-y-4">
                  {/* Controls */}
                  <div className="surface rounded-2xl p-3.5 flex flex-wrap items-center justify-between gap-3">
                    <div className="flex items-center gap-2 text-xs">
                      <span className="text-[var(--text-secondary)]">目标对齐地区:</span>
                      <select
                        value={overrideRegion}
                        onChange={(e) => setOverrideRegion(e.target.value)}
                        className="input-base py-1 text-xs"
                      >
                        <option value="">自动匹配出口 IP GeoIP</option>
                        {regions.map((r) => (
                          <option key={r.region_code} value={r.region_code}>
                            {r.flag} {r.region_code} · {r.timezone} ({r.locale})
                          </option>
                        ))}
                      </select>
                    </div>
                    {audit && (
                      <div className="flex flex-wrap items-center gap-2">
                        <button
                          type="button"
                          onClick={() => setStatusFilter(statusFilter === 'all' ? 'issue' : 'all')}
                          className="btn-ghost px-2.5 py-1.5 text-xs cursor-pointer"
                        >
                          {statusFilter === 'all' ? '仅看异常项' : '显示全部 14 项'}
                        </button>
                        <a
                          href={`/api/v1/ssh/${encodeURIComponent(selectedHost.id)}/audit/markdown`}
                          className="btn-ghost px-2.5 py-1.5 text-xs inline-flex items-center gap-1"
                        >
                          <Download className="w-3.5 h-3.5" /> 导出 MD
                        </a>
                        <button
                          type="button"
                          onClick={() => openDryRun(selectedFixes)}
                          disabled={selectedFixes.length === 0}
                          className="btn-ghost px-3 py-1.5 text-xs inline-flex items-center gap-1 cursor-pointer"
                        >
                          <Eye className="w-3.5 h-3.5 text-sky-400" /> Dry-Run 预览 ({selectedFixes.length})
                        </button>
                        <button
                          type="button"
                          onClick={() => openDryRun(selectedFixes.length > 0 ? selectedFixes : ['all'])}
                          className="btn-accent px-3 py-1.5 text-xs inline-flex items-center gap-1 cursor-pointer"
                        >
                          <Sparkles className="w-3.5 h-3.5" /> 一键修复不一致项
                        </button>
                      </div>
                    )}
                  </div>

                  {/* Last fix before/after banner */}
                  {lastFixLog && (
                    <div className="surface rounded-2xl p-4 border-emerald-500/35 space-y-2">
                      <div className="flex items-center justify-between text-xs">
                        <div className="flex items-center gap-2 text-emerald-400 font-semibold">
                          <CheckCircle2 className="w-4 h-4" />
                          <span>
                            修复完成 · 一致性评分 {lastFixLog.before} → {lastFixLog.after}（快照 {lastFixLog.snapshot}）
                          </span>
                        </div>
                        <button type="button" onClick={() => setLastFixLog(null)} className="text-[var(--text-muted)] cursor-pointer">关闭</button>
                      </div>
                      <CodeViewer code={lastFixLog.log} maxHeight="180px" />
                    </div>
                  )}

                  {!audit ? (
                    <EmptyState
                      icon={<Radar className="w-6 h-6" />}
                      title="尚未对此服务器执行环境体检"
                      description="点击右上角「14 项环境体检」，将通过只读 SSH 探针实时校验公网 IPv4/IPv6、DNS 泄露、系统时区、时钟偏移、Locale、LC_* 格式、原生字体、键盘布局、主机名、WebRTC 策略、Node.js Intl 指纹与 Anthropic API 连通性。"
                      action={
                        <button type="button" onClick={() => handleAudit(selectedHost)} disabled={auditing} className="btn-accent px-4 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer">
                          {auditing ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Radar className="w-3.5 h-3.5" />} 立即体检
                        </button>
                      }
                    />
                  ) : (
                    <>
                      {/* Score summary strip */}
                      <div className="surface rounded-2xl p-4 flex flex-wrap items-center gap-5">
                        <ScoreRing score={audit.score} grade={audit.grade} size={82} />
                        <div className="flex-1 min-w-[240px] space-y-1.5">
                          <div className="flex items-center gap-2 flex-wrap">
                            <span className="text-lg">{audit.target_locale.flag}</span>
                            <span className="text-sm font-semibold">目标基准：{audit.target_locale.country_name} ({audit.target_region})</span>
                            <span className="text-[11px] font-mono px-2 py-0.5 rounded surface-elevated text-[var(--text-secondary)]">
                              {audit.target_locale.timezone} · {audit.target_locale.locale}
                            </span>
                          </div>
                          {audit.exit_geo && (
                            <p className="text-xs font-mono text-[var(--text-secondary)]">
                              实测出口: {audit.exit_geo.ip} · {audit.exit_geo.country_code}/{audit.exit_geo.city || audit.exit_geo.region} · {audit.exit_geo.asn} ({audit.exit_geo.isp || audit.exit_geo.org}) · 类型 {audit.exit_geo.ip_type}
                            </p>
                          )}
                          <div className="flex flex-wrap items-center gap-4 text-xs pt-0.5">
                            <span className="text-emerald-400 font-medium">✓ 通过 {audit.pass_count}</span>
                            <span className="text-amber-400 font-medium">⚠ 警告 {audit.warn_count}</span>
                            <span className="text-rose-400 font-medium">✕ 失败 {audit.fail_count}</span>
                            <span className="text-[var(--text-muted)]">跳过 {audit.skip_count}</span>
                            <span className="text-[var(--accent)] font-medium">🔧 可一键修复 {audit.fixable_count}</span>
                            <span className="text-[11px] font-mono text-[var(--text-muted)] ml-auto">
                              {new Date(audit.checked_at).toLocaleString()} ({audit.duration_ms}ms)
                            </span>
                          </div>
                        </div>
                      </div>

                      {/* 14-point diff matrix */}
                      <div className="surface rounded-2xl divide-y divide-[var(--border-subtle)] overflow-hidden">
                        {visibleChecks.map((c) => {
                          const canCheck = Boolean(c.fixable && c.status !== 'pass' && c.fix_id && c.fix_id !== 'proxy_env');
                          const checked = Boolean(canCheck && selectedFixes.includes(c.fix_id!));
                          return (
                            <div key={c.id} className="p-3.5 hover:bg-white/[0.018] flex items-start gap-3">
                              <div className="pt-0.5 w-4 shrink-0">
                                {canCheck && (
                                  <input
                                    type="checkbox"
                                    checked={checked}
                                    onChange={() => toggleFix(c.fix_id!)}
                                    className="accent-[#D97757] cursor-pointer"
                                  />
                                )}
                              </div>
                              <div className="flex-1 min-w-0 space-y-1.5">
                                <div className="flex flex-wrap items-center justify-between gap-2">
                                  <div className="flex items-center gap-2">
                                    <StatusBadge status={c.status} />
                                    <span className="text-xs font-semibold">{c.title}</span>
                                    <span className="text-[10px] uppercase tracking-wider px-1.5 py-0.5 rounded bg-white/5 text-[var(--text-muted)]">
                                      {c.category}
                                    </span>
                                  </div>
                                  {canCheck && (
                                    <button
                                      type="button"
                                      onClick={() => openDryRun([c.fix_id!])}
                                      className="btn-ghost px-2 py-0.5 text-[11px] inline-flex items-center gap-1 text-[var(--accent)] cursor-pointer"
                                    >
                                      <Wrench className="w-3 h-3" /> 单项修复
                                    </button>
                                  )}
                                </div>
                                <div className="grid grid-cols-1 md:grid-cols-2 gap-2 text-[11px] font-mono">
                                  <div className="surface-elevated rounded-lg px-2.5 py-1.5 truncate" title={c.current}>
                                    <span className="text-[var(--text-muted)] font-sans mr-1.5">当前:</span>
                                    <span className={c.status === 'fail' ? 'text-rose-400' : c.status === 'warn' ? 'text-amber-300' : 'text-emerald-400'}>
                                      {c.current}
                                    </span>
                                  </div>
                                  <div className="surface-elevated rounded-lg px-2.5 py-1.5 truncate" title={c.expected}>
                                    <span className="text-[var(--text-muted)] font-sans mr-1.5">期望:</span>
                                    <span className="text-[var(--text-primary)]">{c.expected}</span>
                                  </div>
                                </div>
                                <p className="text-[11px] text-[var(--text-secondary)]">{c.detail}</p>
                              </div>
                            </div>
                          );
                        })}
                      </div>
                    </>
                  )}
                </div>
              )}

              {/* TAB 2: Claude Install & Config */}
              {detailTab === 'claude' && (
                <div className="space-y-4">
                  <div className="surface rounded-2xl p-4 space-y-4">
                    <div className="flex items-center justify-between">
                      <h3 className="text-sm font-semibold">远端运行环境与 Claude Code CLI</h3>
                      <button type="button" onClick={() => loadClaude(selectedHost)} disabled={loadingClaude} className="btn-ghost px-2.5 py-1 text-xs cursor-pointer">
                        {loadingClaude ? '刷新中…' : '刷新状态'}
                      </button>
                    </div>
                    {claudeStatus && (
                      <div className="grid grid-cols-2 sm:grid-cols-4 gap-2.5 text-xs">
                        <StatBox label="系统" value={claudeStatus.os_pretty || '—'} />
                        <StatBox label="规格" value={`${claudeStatus.cpus}C · ${claudeStatus.mem_total_mb}MB · 盘余 ${claudeStatus.disk_free}`} />
                        <StatBox label="Node / Git" value={`${claudeStatus.node_version || '未安装'} · ${claudeStatus.git_version || '-'}`} />
                        <StatBox label="Claude CLI" value={claudeStatus.claude_installed ? claudeStatus.claude_version : '未安装'} ok={claudeStatus.claude_installed} />
                      </div>
                    )}
                    <div className="flex flex-wrap items-center gap-2.5 pt-1">
                      <select value={installMethod} onChange={(e) => setInstallMethod(e.target.value as 'npm' | 'native')} className="input-base py-1.5 text-xs">
                        <option value="npm">npm 全局安装 (自动补装 Node.js 22 LTS)</option>
                        <option value="native">官方 Native Installer (claude.ai/install.sh)</option>
                      </select>
                      <button
                        type="button"
                        disabled={installingClaude}
                        onClick={async () => {
                          setInstallingClaude(true);
                          try {
                            const res = await api.installSSHClaude(selectedHost.id, installMethod, cfgProxyURL);
                            setClaudeStatus(res.status);
                            setInstallLog(res.stdout + (res.stderr ? '\n' + res.stderr : ''));
                            await onReload();
                            onToast(res.success ? 'success' : 'warn', res.success ? 'Claude Code 安装/升级完成' : '安装过程有警告，请查看日志');
                          } catch (e) {
                            onToast('error', (e as Error).message);
                          } finally {
                            setInstallingClaude(false);
                          }
                        }}
                        className="btn-accent px-3.5 py-1.5 text-xs inline-flex items-center gap-1.5 cursor-pointer"
                      >
                        {installingClaude ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Bot className="w-3.5 h-3.5" />}
                        一键安装 / 升级 Claude Code
                      </button>
                    </div>
                    {installLog && <CodeViewer title="安装输出日志" code={installLog} maxHeight="220px" />}
                  </div>

                  {/* ~/.claude/settings.json visual editor */}
                  <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                    <div className="surface rounded-2xl p-4 space-y-3 text-xs">
                      <h3 className="text-sm font-semibold">~/.claude/settings.json 配置</h3>
                      <div>
                        <label className="text-[var(--text-secondary)] block mb-1">默认模型 (model)</label>
                        <input value={cfgModel} onChange={(e) => setCfgModel(e.target.value)} placeholder="如 claude-sonnet-4-5" className="input-base w-full font-mono" />
                      </div>
                      <div>
                        <label className="text-[var(--text-secondary)] block mb-1">ANTHROPIC_BASE_URL (可选)</label>
                        <input value={cfgBaseURL} onChange={(e) => setCfgBaseURL(e.target.value)} placeholder="https://api.anthropic.com" className="input-base w-full font-mono" />
                      </div>
                      <div>
                        <label className="text-[var(--text-secondary)] block mb-1">ANTHROPIC_API_KEY (留空则保留原值)</label>
                        <input type="password" value={cfgAPIKey} onChange={(e) => setCfgAPIKey(e.target.value)} placeholder="sk-ant-..." className="input-base w-full font-mono" />
                      </div>
                      <div>
                        <label className="text-[var(--text-secondary)] block mb-1">Claude 进程代理 URL</label>
                        <input value={cfgProxyURL} onChange={(e) => setCfgProxyURL(e.target.value)} placeholder="http://127.0.0.1:17890 或 socks5h://127.0.0.1:1080" className="input-base w-full font-mono" />
                      </div>
                      <button
                        type="button"
                        onClick={async () => {
                          try {
                            const r = await api.configSSHClaude(selectedHost.id, {
                              model: cfgModel.trim(),
                              base_url: cfgBaseURL.trim(),
                              api_key: cfgAPIKey.trim(),
                              proxy_url: cfgProxyURL.trim(),
                            });
                            setCfgAPIKey('');
                            onToast('success', r.message);
                          } catch (e) {
                            onToast('error', (e as Error).message);
                          }
                        }}
                        className="btn-accent px-4 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer"
                      >
                        保存至远端 settings.json
                      </button>
                    </div>

                    {/* Push Proxy Node safely */}
                    <div className="surface rounded-2xl p-4 space-y-3 text-xs">
                      <h3 className="text-sm font-semibold">下发代理节点（安全回环模式）</h3>
                      <p className="text-[11px] text-[var(--text-secondary)] leading-relaxed">
                        将已导入节点以 <strong>127.0.0.1 回环端口 + systemd 服务</strong> 写入远端服务器，并创建 <code className="font-mono">/usr/local/bin/claude-proxied</code> 启动器，<strong>绝不劫持 SSH 22 端口</strong>防止失联。
                      </p>
                      <div>
                        <label className="text-[var(--text-secondary)] block mb-1">选择代理节点</label>
                        <select value={deployNodeId} onChange={(e) => setDeployNodeId(e.target.value)} className="input-base w-full">
                          <option value="">-- 选择已导入节点 --</option>
                          {nodes.map((n) => (
                            <option key={n.id} value={n.id}>{n.name} [{n.protocol.toUpperCase()}]</option>
                          ))}
                        </select>
                      </div>
                      <div className="grid grid-cols-2 gap-3">
                        <div>
                          <label className="text-[var(--text-secondary)] block mb-1">代理核心</label>
                          <select value={deployCore} onChange={(e) => setDeployCore(e.target.value)} className="input-base w-full">
                            <option value="mihomo">Mihomo</option>
                            <option value="sing-box">sing-box</option>
                          </select>
                        </div>
                        <div>
                          <label className="text-[var(--text-secondary)] block mb-1">远端监听端口</label>
                          <input type="number" value={deployPort} onChange={(e) => setDeployPort(Number(e.target.value))} className="input-base w-full font-mono" />
                        </div>
                      </div>
                      <button
                        type="button"
                        disabled={!deployNodeId}
                        onClick={async () => {
                          try {
                            const r = await api.deploySSHProxy(selectedHost.id, { node_id: deployNodeId, core: deployCore, listen_port: deployPort });
                            onToast('success', r.message);
                          } catch (e) {
                            onToast('error', (e as Error).message);
                          }
                        }}
                        className="btn-ghost px-4 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer"
                      >
                        <Send className="w-3.5 h-3.5 text-[#DF7D5D]" /> 下发配置并创建 claude-proxied
                      </button>
                    </div>
                  </div>
                </div>
              )}

              {/* TAB 3: Real WebSocket SSH PTY Terminal */}
              {detailTab === 'terminal' && <WebTerminal hostId={selectedHost.id} hostName={`${selectedHost.username}@${selectedHost.host}`} />}

              {/* TAB 4: Snapshots & Rollback */}
              {detailTab === 'snapshots' && (
                <div className="space-y-3">
                  {(selectedHost.snapshots || []).length === 0 ? (
                    <EmptyState
                      icon={<History className="w-6 h-6" />}
                      title="暂无修复快照"
                      description="每次执行「一键修复」前，系统都会自动将所有受影响的系统配置文件备份至远端 /var/backups/haizhu-claude-vm/<id>/，并生成一键还原脚本 restore.sh。"
                    />
                  ) : (
                    selectedHost.snapshots!.map((snap) => (
                      <div key={snap.snapshot_id} className="surface rounded-2xl p-4 space-y-2.5 text-xs">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                          <div className="flex items-center gap-2">
                            <span className="font-mono font-semibold">{snap.snapshot_id}</span>
                            <span className="px-2 py-0.5 rounded bg-white/5 font-mono text-[11px]">{snap.region_code}</span>
                            <span className="text-emerald-400 font-mono">
                              {snap.before_score} → {snap.after_score}
                            </span>
                            {snap.rolled_back && <StatusBadge status="warn" label="已回滚" />}
                          </div>
                          <button
                            type="button"
                            onClick={async () => {
                              if (!window.confirm(`确定回滚到快照 ${snap.snapshot_id} 之前的系统配置吗？`)) return;
                              try {
                                await api.fixRollbackSSH(selectedHost.id, snap.snapshot_id);
                                await onReload();
                                onToast('success', `快照 ${snap.snapshot_id} 回滚成功并已重新体检`);
                              } catch (e) {
                                onToast('error', (e as Error).message);
                              }
                            }}
                            className="btn-ghost px-3 py-1 text-xs inline-flex items-center gap-1 text-amber-400 cursor-pointer"
                          >
                            <RotateCcw className="w-3 h-3" /> 一键回滚
                          </button>
                        </div>
                        <div className="text-[11px] text-[var(--text-secondary)] font-mono">
                          路径: {snap.backup_dir} · 修复项: {snap.items.join(', ')}
                        </div>
                        {snap.log && <CodeViewer code={snap.log} maxHeight="160px" />}
                      </div>
                    ))
                  )}
                </div>
              )}
            </div>
          )}
        </div>
      )}

      {/* Dry-Run Fix Plan Preview Modal */}
      <Modal
        open={Boolean(fixPlan)}
        onClose={() => setFixPlan(null)}
        title="一键修复 Dry-Run 预览"
        subtitle={fixPlan ? `目标: ${fixPlan.region_code} (${fixPlan.timezone} · ${fixPlan.locale}) · 自动备份至 ${fixPlan.backup_dir}` : undefined}
        maxWidth="max-w-4xl"
        footer={
          fixPlan && (
            <>
              <button type="button" onClick={() => setFixPlan(null)} className="btn-ghost px-4 py-2 text-xs cursor-pointer">取消</button>
              <button
                type="button"
                disabled={applyingFix}
                onClick={() => executeFix(fixPlan.actions.map((a) => a.id))}
                className="btn-accent px-5 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer"
              >
                {applyingFix ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Sparkles className="w-3.5 h-3.5" />}
                确认备份并执行修复 ({fixPlan.actions.length} 项)
              </button>
            </>
          )
        }
      >
        {fixPlan && (
          <div className="space-y-4">
            <div className="space-y-2">
              {fixPlan.actions.map((a) => (
                <div key={a.id} className="surface-elevated rounded-xl p-3 text-xs space-y-1">
                  <div className="flex items-center justify-between">
                    <span className="font-semibold">{a.title}</span>
                    <span className={`text-[10px] uppercase px-1.5 py-0.5 rounded font-mono ${a.risk === 'high' ? 'bg-rose-500/20 text-rose-400' : a.risk === 'medium' ? 'bg-amber-500/20 text-amber-400' : 'bg-emerald-500/15 text-emerald-400'}`}>
                      risk: {a.risk}
                    </span>
                  </div>
                  <p className="text-[11px] text-[var(--text-secondary)]">{a.description}</p>
                  <div className="text-[10px] font-mono text-[var(--text-muted)]">涉及文件: {a.files.join(', ')}</div>
                  {a.warning && (
                    <div className="text-[11px] text-amber-300 flex items-center gap-1.5 pt-1">
                      <AlertTriangle className="w-3.5 h-3.5 shrink-0" /> {a.warning}
                    </div>
                  )}
                </div>
              ))}
            </div>
            <CodeViewer title={`将要执行的完整脚本 (含自动快照与 restore.sh)`} code={fixPlan.full_script} maxHeight="300px" />
          </div>
        )}
      </Modal>

      {/* Add SSH Host Modal */}
      <Modal
        open={addOpen}
        onClose={() => setAddOpen(false)}
        title="添加自定义 SSH 服务器"
        subtitle="密码与私钥均采用 AES-256-GCM 加密存储于本地状态库，API 自动脱敏"
        footer={
          <>
            <button type="button" onClick={() => setAddOpen(false)} className="btn-ghost px-4 py-2 text-xs cursor-pointer">取消</button>
            <button type="button" onClick={handleCreateHost} disabled={savingHost} className="btn-accent px-5 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer">
              {savingHost && <Loader2 className="w-3.5 h-3.5 animate-spin" />} 保存服务器
            </button>
          </>
        }
      >
        <div className="grid grid-cols-2 gap-3 text-xs">
          <div>
            <label className="text-[var(--text-secondary)] block mb-1">显示名称</label>
            <input value={fName} onChange={(e) => setFName(e.target.value)} placeholder="如：US-West-VPS" className="input-base w-full" />
          </div>
          <div>
            <label className="text-[var(--text-secondary)] block mb-1">目标地区预设 (留空自动)</label>
            <select value={fRegion} onChange={(e) => setFRegion(e.target.value)} className="input-base w-full">
              <option value="">自动匹配出口 IP</option>
              {regions.map((r) => (
                <option key={r.region_code} value={r.region_code}>{r.flag} {r.region_code} ({r.locale})</option>
              ))}
            </select>
          </div>
          <div>
            <label className="text-[var(--text-secondary)] block mb-1">主机名 / IP *</label>
            <input value={fHost} onChange={(e) => setFHost(e.target.value)} placeholder="1.2.3.4 或 ssh.example.com" className="input-base w-full font-mono" />
          </div>
          <div className="grid grid-cols-2 gap-2">
            <div>
              <label className="text-[var(--text-secondary)] block mb-1">端口</label>
              <input type="number" value={fPort} onChange={(e) => setFPort(Number(e.target.value))} className="input-base w-full font-mono" />
            </div>
            <div>
              <label className="text-[var(--text-secondary)] block mb-1">用户名</label>
              <input value={fUser} onChange={(e) => setFUser(e.target.value)} className="input-base w-full font-mono" />
            </div>
          </div>

          <div className="col-span-2 flex gap-4 pt-1">
            <label className="inline-flex items-center gap-1.5 cursor-pointer">
              <input type="radio" checked={fAuth === 'password'} onChange={() => setFAuth('password')} className="accent-[#D97757]" /> 密码认证
            </label>
            <label className="inline-flex items-center gap-1.5 cursor-pointer">
              <input type="radio" checked={fAuth === 'key'} onChange={() => setFAuth('key')} className="accent-[#D97757]" /> OpenSSH 私钥
            </label>
          </div>

          {fAuth === 'password' ? (
            <div className="col-span-2">
              <label className="text-[var(--text-secondary)] block mb-1">SSH 密码</label>
              <input type="password" value={fPass} onChange={(e) => setFPass(e.target.value)} className="input-base w-full font-mono" />
            </div>
          ) : (
            <>
              <div className="col-span-2">
                <label className="text-[var(--text-secondary)] block mb-1">私钥内容 (PEM / OpenSSH)</label>
                <textarea rows={4} value={fKey} onChange={(e) => setFKey(e.target.value)} placeholder="-----BEGIN OPENSSH PRIVATE KEY-----" className="input-base w-full font-mono text-[11px]" />
              </div>
              <div className="col-span-2">
                <label className="text-[var(--text-secondary)] block mb-1">私钥口令 Passphrase (可选)</label>
                <input type="password" value={fPassphrase} onChange={(e) => setFPassphrase(e.target.value)} className="input-base w-full font-mono" />
              </div>
            </>
          )}

          <div className="col-span-2">
            <label className="text-[var(--text-secondary)] block mb-1">ProxyCommand (可选，如 Cloudflare Tunnel)</label>
            <input
              value={fProxyCmd}
              onChange={(e) => setFProxyCmd(e.target.value)}
              placeholder="cloudflared access ssh --hostname %h"
              className="input-base w-full font-mono text-[11px]"
            />
          </div>
          <div className="col-span-2">
            <label className="text-[var(--text-secondary)] block mb-1">SSH 主机密钥指纹固定 (可选，SHA256:...)</label>
            <input value={fHostFP} onChange={(e) => setFHostFP(e.target.value)} placeholder="SHA256:..." className="input-base w-full font-mono text-[11px]" />
          </div>
          <div className="col-span-2">
            <label className="text-[var(--text-secondary)] block mb-1">备注</label>
            <input value={fNotes} onChange={(e) => setFNotes(e.target.value)} className="input-base w-full" />
          </div>
        </div>
      </Modal>

      {/* Import ~/.ssh/config Modal */}
      <Modal
        open={impOpen}
        onClose={() => setImpOpen(false)}
        title="从 OpenSSH Config 批量导入"
        subtitle="支持 Host / HostName / User / Port / ProxyCommand / IdentityFile"
        footer={
          <>
            <button type="button" onClick={() => setImpOpen(false)} className="btn-ghost px-4 py-2 text-xs cursor-pointer">取消</button>
            <button
              type="button"
              onClick={async () => {
                try {
                  const r = await api.importSSHConfig({ from_local_config: true, read_identity_files: impReadKeys });
                  setImpOpen(false);
                  await onReload();
                  onToast('success', `已从本机 ~/.ssh/config 导入 ${r.imported} 台主机`);
                } catch (e) {
                  onToast('error', (e as Error).message);
                }
              }}
              className="btn-ghost px-3.5 py-2 text-xs cursor-pointer"
            >
              直接读取本机 ~/.ssh/config
            </button>
            <button
              type="button"
              disabled={!impText.trim()}
              onClick={async () => {
                try {
                  const r = await api.importSSHConfig({ content: impText, read_identity_files: impReadKeys });
                  setImpOpen(false);
                  setImpText('');
                  await onReload();
                  onToast('success', `已解析导入 ${r.imported} 台主机`);
                } catch (e) {
                  onToast('error', (e as Error).message);
                }
              }}
              className="btn-accent px-4 py-2 text-xs cursor-pointer"
            >
              解析粘贴内容
            </button>
          </>
        }
      >
        <div className="space-y-3 text-xs">
          <textarea
            rows={9}
            value={impText}
            onChange={(e) => setImpText(e.target.value)}
            placeholder={`Host my-us-vps\n  HostName 203.0.113.10\n  User root\n  Port 22\n  ProxyCommand cloudflared access ssh --hostname %h`}
            className="input-base w-full font-mono text-xs"
          />
          <label className="inline-flex items-center gap-2 cursor-pointer text-[var(--text-secondary)]">
            <input type="checkbox" checked={impReadKeys} onChange={(e) => setImpReadKeys(e.target.checked)} className="accent-[#D97757]" />
            <span>同时读取 IdentityFile 对应的本机私钥并加密存入 Vault</span>
          </label>
        </div>
      </Modal>
    </div>
  );
}

function StatBox({ label, value, ok }: { label: string; value: string; ok?: boolean }) {
  return (
    <div className="surface-elevated rounded-xl p-2.5">
      <div className="text-[10px] text-[var(--text-muted)]">{label}</div>
      <div className={`text-xs font-mono truncate mt-0.5 ${ok === true ? 'text-emerald-400' : ok === false ? 'text-amber-400' : ''}`} title={value}>
        {value}
      </div>
    </div>
  );
}
