import { useEffect, useMemo, useState } from 'react';
import {
  Box as BoxIcon,
  Chrome,
  Copy as CopyIcon,
  Download,
  FileCode2,
  Fingerprint,
  LayoutGrid,
  List,
  Loader2,
  Play,
  Plus,
  RefreshCw,
  Search,
  Shuffle,
  Square,
  Trash2,
} from 'lucide-react';
import type { Box, BundleFile, GuestFingerprint, LocaleConfig, ProxyNode, RegionPreset } from '../types';
import { api } from '../api';
import { CodeViewer, EmptyState, Modal, StatusBadge } from '../components/UI';

const ACCOUNT_TIERS = ['Free', 'Pro', 'Max5x', 'Max20x', 'Team', 'API'];
const DRIVERS = [
  { id: 'auto', label: 'Auto (自动推荐)' },
  { id: 'docker', label: 'Docker 双容器隔离' },
  { id: 'wsl2', label: 'WSL2 独立发行版' },
  { id: 'lima', label: 'Lima 轻量 VM' },
  { id: 'qemu', label: 'QEMU 完整虚拟机' },
  { id: 'bundle', label: 'Bundle 仅生成预装包' },
];

export function BoxesPage({
  boxes,
  nodes,
  regions,
  onReload,
  onToast,
  initialRegionCode,
  onClearInitialRegion,
}: {
  boxes: Box[];
  nodes: ProxyNode[];
  regions: RegionPreset[];
  onReload: () => Promise<void>;
  onToast: (level: 'success' | 'error' | 'warn' | 'info', msg: string) => void;
  initialRegionCode?: string;
  onClearInitialRegion?: () => void;
}) {
  const [viewMode, setViewMode] = useState<'grid' | 'table'>('grid');
  const [query, setQuery] = useState('');
  const [statusFilter, setStatusFilter] = useState('all');
  const [busyId, setBusyId] = useState<string | null>(null);

  // Create / Wizard state
  const [createOpen, setCreateOpen] = useState(Boolean(initialRegionCode));
  const [name, setName] = useState('');
  const [group, setGroup] = useState('Production');
  const [nodeId, setNodeId] = useState('');
  const [relayNodeId, setRelayNodeId] = useState('');
  const [regionCode, setRegionCode] = useState(initialRegionCode || 'US-CA');
  const [driver, setDriver] = useState('auto');
  const [proxyCore, setProxyCore] = useState('mihomo');
  const [osFamily, setOsFamily] = useState('debian13');
  const [cpus, setCpus] = useState(2);
  const [memoryMB, setMemoryMB] = useState(2048);
  const [diskGB, setDiskGB] = useState(20);
  const [accountLabel, setAccountLabel] = useState('');
  const [accountTier, setAccountTier] = useState('Pro');
  const [accountEmail, setAccountEmail] = useState('');
  const [preinstallClaude, setPreinstallClaude] = useState(true);
  const [preinstallBrowser, setPreinstallBrowser] = useState(true);
  const [previewLocale, setPreviewLocale] = useState<LocaleConfig | null>(null);
  const [previewFP, setPreviewFP] = useState<GuestFingerprint | null>(null);
  const [saving, setSaving] = useState(false);

  // Bundle Explorer state
  const [bundleBox, setBundleBox] = useState<Box | null>(null);
  const [bundleFiles, setBundleFiles] = useState<BundleFile[]>([]);
  const [bundleDir, setBundleDir] = useState('');
  const [selectedFile, setSelectedFile] = useState<string>('provision-guest.sh');
  const [loadingBundle, setLoadingBundle] = useState(false);

  const nodeMap = useMemo(() => new Map(nodes.map((n) => [n.id, n])), [nodes]);

  useEffect(() => {
    if (initialRegionCode) {
      setRegionCode(initialRegionCode);
      setCreateOpen(true);
      refreshPreview('', initialRegionCode, osFamily);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [initialRegionCode]);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    return boxes.filter((b) => {
      if (statusFilter !== 'all' && b.status !== statusFilter) return false;
      if (!q) return true;
      return (
        b.name.toLowerCase().includes(q) ||
        b.locale.region_code.toLowerCase().includes(q) ||
        b.locale.locale.toLowerCase().includes(q) ||
        b.fingerprint.hostname.toLowerCase().includes(q) ||
        (b.account.label || '').toLowerCase().includes(q) ||
        (b.group || '').toLowerCase().includes(q)
      );
    });
  }, [boxes, query, statusFilter]);

  const refreshPreview = async (nextNodeId: string, nextRegion: string, nextOS: string, seed = '') => {
    try {
      const res = await api.previewFingerprint({
        seed,
        node_id: nextNodeId || undefined,
        region_code: nextRegion || undefined,
        os_family: nextOS,
      });
      setPreviewLocale(res.locale);
      setPreviewFP(res.fingerprint);
      if (!nextRegion && res.locale.region_code) {
        setRegionCode(res.locale.region_code);
      }
    } catch {
      // ignore preview error
    }
  };

  const openWizard = async (presetCode?: string) => {
    const targetRegion = presetCode || regionCode || 'US-CA';
    setName('');
    setNodeId('');
    setRelayNodeId('');
    setRegionCode(targetRegion);
    setAccountLabel('');
    setAccountEmail('');
    setCreateOpen(true);
    await refreshPreview('', targetRegion, osFamily);
  };

  const handleSelectNode = async (id: string) => {
    setNodeId(id);
    const n = nodeMap.get(id);
    const inferredRegion = n?.geo?.country_code ? '' : n?.hint_region || regionCode;
    if (n?.hint_region && !n?.geo?.country_code) {
      setRegionCode(n.hint_region);
    }
    await refreshPreview(id, inferredRegion, osFamily);
  };

  const handleCreate = async () => {
    if (!name.trim()) {
      onToast('warn', '请输入魔盒名称');
      return;
    }
    setSaving(true);
    try {
      await api.createBox({
        name: name.trim(),
        group,
        node_id: nodeId,
        relay_node_id: relayNodeId,
        driver,
        proxy_core: proxyCore,
        cpus,
        memory_mb: memoryMB,
        disk_gb: diskGB,
        auto_sync_locale: true,
        preinstall_claude: preinstallClaude,
        preinstall_browser: preinstallBrowser,
        locale: previewLocale || ({ region_code: regionCode } as LocaleConfig),
        fingerprint: previewFP || ({ os_family: osFamily } as GuestFingerprint),
        account: {
          label: accountLabel.trim(),
          email: accountEmail.trim(),
          tier: accountTier,
        },
      });
      setCreateOpen(false);
      onClearInitialRegion?.();
      await onReload();
      onToast('success', `魔盒「${name.trim()}」已创建并自动生成全套地区契合预装包`);
    } catch (e) {
      onToast('error', (e as Error).message);
    } finally {
      setSaving(false);
    }
  };

  const openBundle = async (box: Box) => {
    setBundleBox(box);
    setLoadingBundle(true);
    try {
      const res = await api.boxBundle(box.id);
      setBundleFiles(res.files.sort((a, b) => a.path.localeCompare(b.path)));
      setBundleDir(res.bundle_dir);
      if (res.files.length > 0) {
        const pref = res.files.find((f) => f.path === 'provision-guest.sh') || res.files[0];
        setSelectedFile(pref.path);
      }
    } catch (e) {
      onToast('error', (e as Error).message);
    } finally {
      setLoadingBundle(false);
    }
  };

  const runAction = async (id: string, fn: () => Promise<unknown>, okMsg: string) => {
    setBusyId(id);
    try {
      const res = await fn();
      await onReload();
      const msg = (res as { message?: string })?.message || okMsg;
      onToast('success', msg);
    } catch (e) {
      onToast('error', (e as Error).message);
    } finally {
      setBusyId(null);
    }
  };

  const activeBundleFile = bundleFiles.find((f) => f.path === selectedFile);

  return (
    <div className="space-y-5">
      {/* Toolbar */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-lg font-bold tracking-tight">Claude 环境魔盒</h1>
          <p className="text-xs text-[var(--text-secondary)]">
            仿 AdsPower 多账号隔离矩阵 · 独立地区语言系统、确定性硬件指纹、强制走指定代理节点（Fail-Closed）
          </p>
        </div>
        <button type="button" onClick={() => openWizard()} className="btn-accent px-3.5 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer">
          <Plus className="w-3.5 h-3.5" /> 新建魔盒
        </button>
      </div>

      {/* Filters */}
      <div className="surface rounded-2xl p-3 flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2.5 flex-1 min-w-[220px]">
          <div className="relative flex-1 max-w-xs">
            <Search className="w-3.5 h-3.5 absolute left-3 top-1/2 -translate-y-1/2 text-[var(--text-muted)]" />
            <input
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="搜索名称 / 地区 / Locale / 主机名 / 账号..."
              className="input-base w-full pl-8 py-1.5 text-xs"
            />
          </div>
          <select value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)} className="input-base py-1.5 text-xs">
            <option value="all">全部状态 ({boxes.length})</option>
            <option value="running">运行中</option>
            <option value="provisioned">已预装</option>
            <option value="stopped">已停止</option>
            <option value="error">异常</option>
          </select>
        </div>
        <div className="flex items-center gap-1 surface-elevated p-0.5 rounded-lg">
          <button
            type="button"
            onClick={() => setViewMode('grid')}
            className={`p-1.5 rounded-md cursor-pointer ${viewMode === 'grid' ? 'bg-[var(--accent-soft)] text-[var(--accent)]' : 'text-[var(--text-muted)]'}`}
            title="卡片视图"
          >
            <LayoutGrid className="w-3.5 h-3.5" />
          </button>
          <button
            type="button"
            onClick={() => setViewMode('table')}
            className={`p-1.5 rounded-md cursor-pointer ${viewMode === 'table' ? 'bg-[var(--accent-soft)] text-[var(--accent)]' : 'text-[var(--text-muted)]'}`}
            title="表格矩阵视图"
          >
            <List className="w-3.5 h-3.5" />
          </button>
        </div>
      </div>

      {/* Box List */}
      {filtered.length === 0 ? (
        <EmptyState
          icon={<BoxIcon className="w-6 h-6" />}
          title="尚未创建 Claude 隔离环境魔盒"
          description="点击「新建魔盒」，选择任意导入的代理节点（或目标国家地区），系统将自动生成匹配当地语言、时区、字体、键盘、Chromium 防泄露策略以及 Docker / WSL2 / Lima / QEMU / cloud-init 完整预装包。"
          action={
            <button type="button" onClick={() => openWizard()} className="btn-accent px-4 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer">
              <Plus className="w-3.5 h-3.5" /> 创建首个环境魔盒
            </button>
          }
        />
      ) : viewMode === 'grid' ? (
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
          {filtered.map((b) => {
            const boundNode = nodeMap.get(b.node_id);
            const busy = busyId === b.id;
            return (
              <div key={b.id} className="surface rounded-2xl p-4 flex flex-col justify-between gap-4 hover:border-[var(--border-strong)] transition-colors">
                <div className="space-y-3">
                  <div className="flex items-start justify-between gap-2">
                    <div className="flex items-center gap-2.5 min-w-0">
                      <span className="text-2xl leading-none">{b.locale.flag || '🌐'}</span>
                      <div className="min-w-0">
                        <h3 className="text-sm font-semibold truncate">{b.name}</h3>
                        <div className="text-[11px] text-[var(--text-muted)] font-mono truncate">
                          {b.id} · {b.group || 'Default'}
                        </div>
                      </div>
                    </div>
                    <StatusBadge status={b.status} />
                  </div>

                  {/* Account badge */}
                  {(b.account.label || b.account.email || b.account.tier) && (
                    <div className="flex items-center gap-2 text-[11px]">
                      <span className="px-2 py-0.5 rounded-md bg-[var(--accent-soft)] text-[var(--accent)] font-medium">
                        Claude {b.account.tier || 'Pro'}
                      </span>
                      <span className="text-[var(--text-secondary)] truncate">{b.account.label || b.account.email}</span>
                    </div>
                  )}

                  {/* Bound Node & Region details */}
                  <div className="surface-elevated rounded-xl p-3 space-y-1.5 text-[11px]">
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-[var(--text-muted)]">出口节点</span>
                      <span className="font-mono truncate max-w-[190px]">
                        {boundNode ? `${boundNode.name} (${boundNode.protocol.toUpperCase()})` : '未绑定 (使用预设地区)'}
                      </span>
                    </div>
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-[var(--text-muted)]">实测出口 IP</span>
                      <span className="font-mono text-emerald-400">
                        {boundNode?.geo?.ip ? `${boundNode.geo.ip} · ${boundNode.geo.country_code}` : `127.0.0.1:${b.local_proxy_port}`}
                      </span>
                    </div>
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-[var(--text-muted)]">系统语言 / 时区</span>
                      <span className="font-mono truncate">
                        {b.locale.locale} · {b.locale.timezone}
                      </span>
                    </div>
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-[var(--text-muted)]">合成指纹</span>
                      <span className="font-mono truncate">
                        {b.fingerprint.hostname} · {b.fingerprint.display_width}×{b.fingerprint.display_height}
                      </span>
                    </div>
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-[var(--text-muted)]">驱动 / 核心</span>
                      <span className="font-mono">
                        {b.driver} · {b.proxy_core} · {b.cpus}C/{Math.round(b.memory_mb / 1024)}G
                      </span>
                    </div>
                  </div>
                </div>

                {/* Action strip */}
                <div className="flex flex-wrap items-center gap-1.5 pt-2 border-t border-[var(--border-subtle)]">
                  {b.status === 'running' ? (
                    <button
                      type="button"
                      disabled={busy}
                      onClick={() => runAction(b.id, () => api.stopBox(b.id), '魔盒已停止')}
                      className="btn-ghost px-2.5 py-1.5 text-xs inline-flex items-center gap-1 text-rose-400 cursor-pointer"
                    >
                      {busy ? <Loader2 className="w-3 h-3 animate-spin" /> : <Square className="w-3 h-3" />} 停止
                    </button>
                  ) : (
                    <button
                      type="button"
                      disabled={busy}
                      onClick={() => runAction(b.id, () => api.startBox(b.id), '魔盒已启动')}
                      className="btn-accent px-2.5 py-1.5 text-xs inline-flex items-center gap-1 cursor-pointer"
                    >
                      {busy ? <Loader2 className="w-3 h-3 animate-spin" /> : <Play className="w-3 h-3" />} 启动
                    </button>
                  )}
                  <button
                    type="button"
                    disabled={busy}
                    onClick={() => runAction(b.id, () => api.launchBrowser(b.id), '隔离浏览器已启动')}
                    className="btn-ghost px-2.5 py-1.5 text-xs inline-flex items-center gap-1 cursor-pointer"
                    title="启动绑定此代理端口与语言策略的隔离浏览器"
                  >
                    <Chrome className="w-3.5 h-3.5 text-sky-400" /> 浏览器
                  </button>
                  <button
                    type="button"
                    onClick={() => openBundle(b)}
                    className="btn-ghost px-2.5 py-1.5 text-xs inline-flex items-center gap-1 cursor-pointer"
                    title="查看 / 下载完整 VM 预装配置包"
                  >
                    <FileCode2 className="w-3.5 h-3.5 text-[#DF7D5D]" /> 预装包
                  </button>
                  <div className="ml-auto flex items-center gap-1">
                    {b.node_id && (
                      <button
                        type="button"
                        disabled={busy}
                        onClick={() => runAction(b.id, () => api.syncNodeRegion(b.id), '已按绑定节点同步地区语言')}
                        className="p-1.5 rounded-lg text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-white/5 cursor-pointer"
                        title="按出口节点 GeoIP 重新同步地区语言"
                      >
                        <RefreshCw className="w-3.5 h-3.5" />
                      </button>
                    )}
                    <button
                      type="button"
                      disabled={busy}
                      onClick={() => runAction(b.id, () => api.resetFingerprint(b.id), '已重置合成指纹并刷新预装包')}
                      className="p-1.5 rounded-lg text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-white/5 cursor-pointer"
                      title="一键随机重置指纹"
                    >
                      <Fingerprint className="w-3.5 h-3.5" />
                    </button>
                    <button
                      type="button"
                      disabled={busy}
                      onClick={() => runAction(b.id, () => api.cloneBox(b.id), '已克隆魔盒并生成全新指纹')}
                      className="p-1.5 rounded-lg text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-white/5 cursor-pointer"
                      title="克隆环境（新指纹）"
                    >
                      <CopyIcon className="w-3.5 h-3.5" />
                    </button>
                    <button
                      type="button"
                      disabled={busy}
                      onClick={() => {
                        if (window.confirm(`确定删除魔盒「${b.name}」及其本地预装包吗？`)) {
                          runAction(b.id, () => api.deleteBox(b.id), '已删除魔盒');
                        }
                      }}
                      className="p-1.5 rounded-lg text-[var(--text-secondary)] hover:text-rose-400 hover:bg-rose-500/10 cursor-pointer"
                      title="删除魔盒"
                    >
                      <Trash2 className="w-3.5 h-3.5" />
                    </button>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      ) : (
        <div className="surface rounded-2xl overflow-x-auto">
          <table className="w-full min-w-[860px] text-xs text-left">
            <thead className="border-b border-[var(--border-subtle)] text-[var(--text-muted)] bg-[var(--bg-elevated)]/40">
              <tr>
                <th className="px-4 py-3 font-medium">环境魔盒</th>
                <th className="px-4 py-3 font-medium">地区 / 语言 / 时区</th>
                <th className="px-4 py-3 font-medium">绑定节点 / 端口</th>
                <th className="px-4 py-3 font-medium">主机名 / 屏幕</th>
                <th className="px-4 py-3 font-medium">账号</th>
                <th className="px-4 py-3 font-medium">状态</th>
                <th className="px-4 py-3 font-medium text-right">操作</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[var(--border-subtle)]">
              {filtered.map((b) => {
                const bn = nodeMap.get(b.node_id);
                return (
                  <tr key={b.id} className="hover:bg-white/[0.02]">
                    <td className="px-4 py-3">
                      <div className="font-medium flex items-center gap-2">
                        <span>{b.locale.flag}</span>
                        <span>{b.name}</span>
                      </div>
                      <div className="text-[11px] font-mono text-[var(--text-muted)]">{b.id}</div>
                    </td>
                    <td className="px-4 py-3 font-mono text-[11px]">
                      <div>{b.locale.region_code} · {b.locale.locale}</div>
                      <div className="text-[var(--text-muted)]">{b.locale.timezone}</div>
                    </td>
                    <td className="px-4 py-3 font-mono text-[11px]">
                      <div>{bn ? bn.name : '未绑定'}</div>
                      <div className="text-[var(--text-muted)]">127.0.0.1:{b.local_proxy_port}</div>
                    </td>
                    <td className="px-4 py-3 font-mono text-[11px]">
                      <div>{b.fingerprint.hostname}</div>
                      <div className="text-[var(--text-muted)]">{b.fingerprint.display_width}×{b.fingerprint.display_height} @{b.fingerprint.device_scale_factor}x</div>
                    </td>
                    <td className="px-4 py-3 text-[11px]">
                      <span className="px-1.5 py-0.5 rounded bg-[var(--accent-soft)] text-[var(--accent)]">{b.account.tier || 'Pro'}</span>{' '}
                      <span className="text-[var(--text-secondary)]">{b.account.label || '—'}</span>
                    </td>
                    <td className="px-4 py-3"><StatusBadge status={b.status} /></td>
                    <td className="px-4 py-3 text-right space-x-1.5 whitespace-nowrap">
                      <button type="button" onClick={() => openBundle(b)} className="btn-ghost px-2 py-1 text-[11px] cursor-pointer">预装包</button>
                      <button type="button" onClick={() => runAction(b.id, () => api.launchBrowser(b.id), '已启动浏览器')} className="btn-ghost px-2 py-1 text-[11px] cursor-pointer">浏览器</button>
                      <button type="button" onClick={() => runAction(b.id, () => api.startBox(b.id), '已启动')} className="btn-accent px-2 py-1 text-[11px] cursor-pointer">启动</button>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}

      {/* Create Box Wizard Modal */}
      <Modal
        open={createOpen}
        onClose={() => {
          setCreateOpen(false);
          onClearInitialRegion?.();
        }}
        title="新建 Claude 隔离环境魔盒"
        subtitle="自动按出口节点地区预装匹配语言/时区/字体/键盘的独立 Linux 系统与防泄露代理配置"
        maxWidth="max-w-4xl"
        footer={
          <>
            <button type="button" onClick={() => setCreateOpen(false)} className="btn-ghost px-4 py-2 text-xs cursor-pointer">取消</button>
            <button type="button" onClick={handleCreate} disabled={saving} className="btn-accent px-5 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer">
              {saving && <Loader2 className="w-3.5 h-3.5 animate-spin" />}
              创建并生成预装包
            </button>
          </>
        }
      >
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-5">
          {/* Form Left */}
          <div className="lg:col-span-7 space-y-4">
            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="text-xs text-[var(--text-secondary)] block mb-1">魔盒名称 *</label>
                <input value={name} onChange={(e) => setName(e.target.value)} placeholder="如：JP-Tokyo-Max主号" className="input-base w-full" />
              </div>
              <div>
                <label className="text-xs text-[var(--text-secondary)] block mb-1">分组标签</label>
                <input value={group} onChange={(e) => setGroup(e.target.value)} placeholder="Production / Dev / Team" className="input-base w-full" />
              </div>
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="text-xs text-[var(--text-secondary)] block mb-1">绑定落地出口节点</label>
                <select value={nodeId} onChange={(e) => handleSelectNode(e.target.value)} className="input-base w-full">
                  <option value="">-- 暂不绑定（仅按目标地区预装）--</option>
                  {nodes.map((n) => (
                    <option key={n.id} value={n.id}>
                      {n.name} [{n.protocol.toUpperCase()}] {n.geo ? `(${n.geo.country_code} ${n.geo.ip})` : ''}
                    </option>
                  ))}
                </select>
              </div>
              <div>
                <label className="text-xs text-[var(--text-secondary)] block mb-1">前置中转节点 (可选链式代理)</label>
                <select value={relayNodeId} onChange={(e) => setRelayNodeId(e.target.value)} className="input-base w-full">
                  <option value="">-- 直连出口节点 --</option>
                  {nodes
                    .filter((n) => n.id !== nodeId)
                    .map((n) => (
                      <option key={n.id} value={n.id}>
                        {n.name} [{n.protocol.toUpperCase()}]
                      </option>
                    ))}
                </select>
              </div>
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="text-xs text-[var(--text-secondary)] block mb-1">目标本地化操作系统地区</label>
                <select
                  value={regionCode}
                  onChange={(e) => {
                    setRegionCode(e.target.value);
                    refreshPreview(nodeId, e.target.value, osFamily);
                  }}
                  className="input-base w-full"
                >
                  {regions.map((r) => (
                    <option key={r.region_code} value={r.region_code}>
                      {r.flag} {r.region_code} · {r.country_name} ({r.locale})
                    </option>
                  ))}
                </select>
              </div>
              <div>
                <label className="text-xs text-[var(--text-secondary)] block mb-1">预装 Guest 系统镜像</label>
                <select
                  value={osFamily}
                  onChange={(e) => {
                    setOsFamily(e.target.value);
                    refreshPreview(nodeId, regionCode, e.target.value, previewFP?.seed);
                  }}
                  className="input-base w-full"
                >
                  <option value="debian13">Debian 13 (Trixie · 推荐)</option>
                  <option value="debian12">Debian 12 (Bookworm LTS)</option>
                  <option value="ubuntu24">Ubuntu 24.04 LTS</option>
                </select>
              </div>
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="text-xs text-[var(--text-secondary)] block mb-1">虚拟化驱动</label>
                <select value={driver} onChange={(e) => setDriver(e.target.value)} className="input-base w-full">
                  {DRIVERS.map((d) => (
                    <option key={d.id} value={d.id}>{d.label}</option>
                  ))}
                </select>
              </div>
              <div>
                <label className="text-xs text-[var(--text-secondary)] block mb-1">Fail-Closed 代理核心</label>
                <select value={proxyCore} onChange={(e) => setProxyCore(e.target.value)} className="input-base w-full">
                  <option value="mihomo">Mihomo (Clash Meta · TUN/fake-ip)</option>
                  <option value="sing-box">sing-box (TUN/remote-dns)</option>
                </select>
              </div>
            </div>

            <div className="grid grid-cols-3 gap-3">
              <div>
                <label className="text-xs text-[var(--text-secondary)] block mb-1">CPU 核数</label>
                <input type="number" min={1} max={16} value={cpus} onChange={(e) => setCpus(Number(e.target.value))} className="input-base w-full font-mono" />
              </div>
              <div>
                <label className="text-xs text-[var(--text-secondary)] block mb-1">内存 (MB)</label>
                <input type="number" min={512} step={512} max={32768} value={memoryMB} onChange={(e) => setMemoryMB(Number(e.target.value))} className="input-base w-full font-mono" />
              </div>
              <div>
                <label className="text-xs text-[var(--text-secondary)] block mb-1">磁盘 (GB)</label>
                <input type="number" min={10} max={256} value={diskGB} onChange={(e) => setDiskGB(Number(e.target.value))} className="input-base w-full font-mono" />
              </div>
            </div>

            <div className="grid grid-cols-3 gap-3">
              <div>
                <label className="text-xs text-[var(--text-secondary)] block mb-1">Claude 订阅等级</label>
                <select value={accountTier} onChange={(e) => setAccountTier(e.target.value)} className="input-base w-full">
                  {ACCOUNT_TIERS.map((t) => (
                    <option key={t} value={t}>{t}</option>
                  ))}
                </select>
              </div>
              <div>
                <label className="text-xs text-[var(--text-secondary)] block mb-1">账号备注</label>
                <input value={accountLabel} onChange={(e) => setAccountLabel(e.target.value)} placeholder="工作主号" className="input-base w-full" />
              </div>
              <div>
                <label className="text-xs text-[var(--text-secondary)] block mb-1">绑定邮箱 (仅记录)</label>
                <input value={accountEmail} onChange={(e) => setAccountEmail(e.target.value)} placeholder="dev@example.com" className="input-base w-full" />
              </div>
            </div>

            <div className="flex flex-wrap gap-5 pt-1 text-xs">
              <label className="inline-flex items-center gap-2 cursor-pointer">
                <input type="checkbox" checked={preinstallClaude} onChange={(e) => setPreinstallClaude(e.target.checked)} className="accent-[#D97757]" />
                <span>自动预装 Node.js 22 + Claude Code CLI</span>
              </label>
              <label className="inline-flex items-center gap-2 cursor-pointer">
                <input type="checkbox" checked={preinstallBrowser} onChange={(e) => setPreinstallBrowser(e.target.checked)} className="accent-[#D97757]" />
                <span>预装 Chromium + WebRTC/语言 Managed Policy</span>
              </label>
            </div>
          </div>

          {/* Live Fingerprint Preview Right */}
          <div className="lg:col-span-5 surface-elevated rounded-2xl p-4 space-y-3 text-xs">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-1.5 font-semibold">
                <Fingerprint className="w-4 h-4 text-[var(--accent)]" />
                <span>合成系统与指纹预览</span>
              </div>
              <button
                type="button"
                onClick={() => refreshPreview(nodeId, regionCode, osFamily)}
                className="btn-ghost px-2 py-1 text-[11px] inline-flex items-center gap-1 cursor-pointer"
              >
                <Shuffle className="w-3 h-3" /> 换一组指纹
              </button>
            </div>
            <p className="text-[11px] text-[var(--text-muted)]">
              绝不复制宿主机真实硬件 ID；基于 Seed 确定性生成与出口地区一致的 OS 身份与浏览器画像。
            </p>
            {previewLocale && previewFP ? (
              <div className="space-y-2 text-[11px] font-mono pt-1">
                <Row k="地区" v={`${previewLocale.flag} ${previewLocale.region_code} · ${previewLocale.native_name}`} />
                <Row k="时区" v={previewLocale.timezone} />
                <Row k="Locale" v={previewLocale.locale} />
                <Row k="Accept-Lang" v={previewLocale.accept_language} />
                <Row k="键盘 / 镜像" v={`${previewLocale.keyboard_layout} · ${previewLocale.apt_mirror.replace(/^https?:\/\//, '')}`} />
                <Row k="原生字体" v={previewLocale.font_packages.join(', ')} />
                <div className="border-t border-[var(--border-subtle)] my-2" />
                <Row k="Hostname" v={previewFP.hostname} />
                <Row k="Linux 用户" v={previewFP.username} />
                <Row k="MAC 地址" v={previewFP.mac_address} />
                <Row k="Machine-ID" v={`${previewFP.machine_id.slice(0, 16)}…`} />
                <Row k="屏幕 / 窗口" v={`${previewFP.display_width}×${previewFP.display_height} (@${previewFP.device_scale_factor}x) / ${previewFP.browser_width}×${previewFP.browser_height}`} />
                <Row k="GPU / Audio" v={`${previewFP.gpu_vendor} · ${previewFP.audio_model}`} />
                <Row k="WebRTC" v={previewFP.webrtc_mode} highlight />
                <Row k="防泄露" v="Fail-Closed · No IPv6 · No QUIC · Remote DNS" highlight />
                <Row k="经纬度" v={`${previewFP.latitude}, ${previewFP.longitude} (±${previewFP.geo_accuracy_m}m)`} />
              </div>
            ) : (
              <div className="py-12 text-center text-[var(--text-muted)]">加载预览中…</div>
            )}
          </div>
        </div>
      </Modal>

      {/* Bundle Explorer Modal */}
      <Modal
        open={Boolean(bundleBox)}
        onClose={() => setBundleBox(null)}
        title={bundleBox ? `预装配置包 · ${bundleBox.name}` : '预装配置包'}
        subtitle={bundleDir ? `目录: ${bundleDir}（预览视图已自动脱敏密钥）` : undefined}
        maxWidth="max-w-5xl"
        footer={
          bundleBox && (
            <>
              <button
                type="button"
                onClick={async () => {
                  await api.provisionBox(bundleBox.id);
                  await openBundle(bundleBox);
                  onToast('success', '已重新生成全套预装配置');
                }}
                className="btn-ghost px-3.5 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer"
              >
                <RefreshCw className="w-3.5 h-3.5" /> 重新生成
              </button>
              <a
                href={`/api/v1/boxes/${encodeURIComponent(bundleBox.id)}/bundle.zip`}
                className="btn-accent px-4 py-2 text-xs inline-flex items-center gap-1.5"
              >
                <Download className="w-3.5 h-3.5" /> 下载完整 ZIP 预装包
              </a>
            </>
          )
        }
      >
        {loadingBundle ? (
          <div className="py-16 flex items-center justify-center gap-2 text-xs text-[var(--text-secondary)]">
            <Loader2 className="w-4 h-4 animate-spin" /> 读取预装文件…
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-12 gap-4">
            <div className="md:col-span-4 space-y-1 max-h-[460px] overflow-y-auto pr-1">
              {bundleFiles.map((f) => (
                <button
                  key={f.path}
                  type="button"
                  onClick={() => setSelectedFile(f.path)}
                  className={`w-full text-left px-3 py-2 rounded-lg text-xs font-mono flex items-center justify-between gap-2 cursor-pointer transition-colors ${
                    selectedFile === f.path
                      ? 'bg-[var(--accent-soft)] text-[var(--accent)] border border-[#D97757]/30'
                      : 'hover:bg-white/5 text-[var(--text-secondary)]'
                  }`}
                >
                  <span className="truncate">{f.path}</span>
                  <span className="text-[10px] opacity-60 shrink-0 tabular-nums">{f.size}B</span>
                </button>
              ))}
            </div>
            <div className="md:col-span-8">
              {activeBundleFile && <CodeViewer title={activeBundleFile.path} code={activeBundleFile.content} maxHeight="440px" />}
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
}

function Row({ k, v, highlight }: { k: string; v: string; highlight?: boolean }) {
  return (
    <div className="flex items-start justify-between gap-3">
      <span className="text-[var(--text-muted)] shrink-0 font-sans">{k}</span>
      <span className={`text-right break-all ${highlight ? 'text-emerald-400' : 'text-[var(--text-primary)]'}`}>{v}</span>
    </div>
  );
}
