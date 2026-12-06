import { useMemo, useState } from 'react';
import {
  Activity,
  FileCode2,
  Globe,
  Link2,
  Loader2,
  Network,
  Plus,
  RefreshCw,
  Search,
  Trash2,
  Upload,
} from 'lucide-react';
import type { ProxyNode, Subscription } from '../types';
import { api } from '../api';
import { CodeViewer, EmptyState, Modal, StatusBadge } from '../components/UI';

const SAMPLE_SNIPPET = `# 支持每行一条分享链接、住宅代理 IP:PORT:USER:PASS，或直接粘贴 Clash/Mihomo YAML / sing-box JSON / Surge / Base64
socks5://user:pass@us-res.example.com:1080#🇺🇸 US-SanJose-Residential
vless://11111111-2222-3333-4444-555555555555@jp.example.com:443?security=reality&sni=www.microsoft.com&fp=chrome&pbk=DEMO_PUBKEY&sid=abcd#🇯🇵 JP-Tokyo-Reality`;

export function NodesPage({
  nodes,
  subscriptions,
  onReload,
  onToast,
}: {
  nodes: ProxyNode[];
  subscriptions: Subscription[];
  onReload: () => Promise<void>;
  onToast: (level: 'success' | 'error' | 'warn' | 'info', msg: string) => void;
}) {
  const [query, setQuery] = useState('');
  const [protoFilter, setProtoFilter] = useState('all');
  const [probingId, setProbingId] = useState<string | null>(null);
  const [probingAll, setProbingAll] = useState(false);

  // Import Modal
  const [importOpen, setImportOpen] = useState(false);
  const [importTab, setImportTab] = useState<'text' | 'sub' | 'manual'>('text');
  const [importText, setImportText] = useState('');
  const [importGroup, setImportGroup] = useState('Default');
  const [subURL, setSubURL] = useState('');
  const [subName, setSubName] = useState('');
  const [importing, setImporting] = useState(false);

  // Manual node fields
  const [mName, setMName] = useState('');
  const [mProto, setMProto] = useState('socks5');
  const [mServer, setMServer] = useState('');
  const [mPort, setMPort] = useState(1080);
  const [mUser, setMUser] = useState('');
  const [mPass, setMPass] = useState('');
  const [mUUID, setMUUID] = useState('');
  const [mSNI, setMSNI] = useState('');
  const [mRelay, setMRelay] = useState('');

  // Config Preview Modal
  const [cfgNode, setCfgNode] = useState<ProxyNode | null>(null);
  const [cfgTab, setCfgTab] = useState<'mihomo' | 'singbox' | 'nftables'>('mihomo');
  const [cfgData, setCfgData] = useState<{ mihomo_yaml: string; singbox_json: string; nftables: string } | null>(null);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    return nodes.filter((n) => {
      if (protoFilter !== 'all' && n.protocol !== protoFilter) return false;
      if (!q) return true;
      return (
        n.name.toLowerCase().includes(q) ||
        n.server.toLowerCase().includes(q) ||
        n.protocol.toLowerCase().includes(q) ||
        (n.geo?.ip || '').includes(q) ||
        (n.geo?.country_code || '').toLowerCase().includes(q) ||
        (n.group || '').toLowerCase().includes(q)
      );
    });
  }, [nodes, query, protoFilter]);

  const handleImport = async () => {
    setImporting(true);
    try {
      if (importTab === 'manual') {
        if (!mServer.trim()) {
          onToast('warn', '请填写服务器地址');
          return;
        }
        await api.createNode({
          name: mName.trim() || `${mProto.toUpperCase()}-${mServer.trim()}`,
          group: importGroup,
          protocol: mProto,
          server: mServer.trim(),
          port: mPort,
          username: mUser.trim(),
          password: mPass,
          uuid: mUUID.trim(),
          sni: mSNI.trim(),
          tls: mProto === 'trojan' || mProto === 'hysteria2' || mProto === 'tuic' || Boolean(mSNI.trim()),
          relay_node_id: mRelay,
        });
        onToast('success', '代理节点已加密保存');
      } else if (importTab === 'sub') {
        const res = await api.importNodes({ subscription_url: subURL.trim(), group: subName.trim() || importGroup, sub_name: subName.trim() });
        onToast('success', `订阅拉取成功：导入 ${res.imported} 个节点 (${res.format})`);
      } else {
        const res = await api.importNodes({ content: importText, group: importGroup });
        onToast('success', `成功导入 ${res.imported} 个节点 (${res.format})`);
      }
      setImportOpen(false);
      setImportText('');
      setSubURL('');
      await onReload();
    } catch (e) {
      onToast('error', (e as Error).message);
    } finally {
      setImporting(false);
    }
  };

  const probeOne = async (n: ProxyNode) => {
    setProbingId(n.id);
    try {
      const res = await api.probeNode(n.id);
      await onReload();
      onToast(res.probe.status === 'online' ? 'success' : res.probe.status === 'blocked' ? 'error' : 'warn', res.probe.message);
    } catch (e) {
      onToast('error', (e as Error).message);
    } finally {
      setProbingId(null);
    }
  };

  const probeAll = async () => {
    setProbingAll(true);
    try {
      await api.probeAllNodes();
      await onReload();
      onToast('success', `全部 ${nodes.length} 个节点检测完成`);
    } catch (e) {
      onToast('error', (e as Error).message);
    } finally {
      setProbingAll(false);
    }
  };

  const openConfig = async (n: ProxyNode) => {
    setCfgNode(n);
    setCfgData(null);
    try {
      const d = await api.nodeConfig(n.id, true);
      setCfgData(d);
    } catch (e) {
      onToast('error', (e as Error).message);
    }
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-lg font-bold tracking-tight">节点与代理管理</h1>
          <p className="text-xs text-[var(--text-secondary)]">
            支持 VLESS / VMess / Trojan / SS / Hysteria2 / TUIC / SOCKS5 / HTTP / WireGuard / Clash YAML / sing-box JSON / 链式代理
          </p>
        </div>
        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={probeAll}
            disabled={probingAll || nodes.length === 0}
            className="btn-ghost px-3 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer"
          >
            {probingAll ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Activity className="w-3.5 h-3.5 text-emerald-400" />}
            全部测速 & GeoIP
          </button>
          <button type="button" onClick={() => setImportOpen(true)} className="btn-accent px-3.5 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer">
            <Upload className="w-3.5 h-3.5" /> 导入节点 / 订阅
          </button>
        </div>
      </div>

      {/* Subscriptions strip */}
      {subscriptions.length > 0 && (
        <div className="surface rounded-2xl p-3.5 space-y-2">
          <div className="text-xs font-semibold text-[var(--text-secondary)] flex items-center gap-1.5">
            <Link2 className="w-3.5 h-3.5 text-[var(--accent)]" /> 已保存订阅 ({subscriptions.length})
          </div>
          <div className="flex flex-wrap gap-2">
            {subscriptions.map((sub) => (
              <div key={sub.id} className="surface-elevated rounded-xl px-3 py-1.5 flex items-center gap-2.5 text-xs">
                <span className="font-medium">{sub.name}</span>
                <span className="text-[11px] font-mono text-[var(--text-muted)]">{sub.node_count} 节点</span>
                <button
                  type="button"
                  onClick={async () => {
                    try {
                      const r = await api.refreshSub(sub.id);
                      await onReload();
                      onToast('success', `订阅「${sub.name}」已更新 ${r.imported} 个节点`);
                    } catch (e) {
                      onToast('error', (e as Error).message);
                    }
                  }}
                  className="text-sky-400 hover:text-sky-300 cursor-pointer"
                  title="刷新订阅"
                >
                  <RefreshCw className="w-3 h-3" />
                </button>
                <button
                  type="button"
                  onClick={async () => {
                    await api.deleteSub(sub.id);
                    await onReload();
                  }}
                  className="text-[var(--text-muted)] hover:text-rose-400 cursor-pointer"
                >
                  <Trash2 className="w-3 h-3" />
                </button>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Search & Protocol filter */}
      <div className="surface rounded-2xl p-3 flex flex-wrap items-center gap-2.5">
        <div className="relative flex-1 min-w-[200px] max-w-xs">
          <Search className="w-3.5 h-3.5 absolute left-3 top-1/2 -translate-y-1/2 text-[var(--text-muted)]" />
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="搜索节点名 / 地址 / 出口 IP / 国家..."
            className="input-base w-full pl-8 py-1.5 text-xs"
          />
        </div>
        <select value={protoFilter} onChange={(e) => setProtoFilter(e.target.value)} className="input-base py-1.5 text-xs">
          <option value="all">全部协议 ({nodes.length})</option>
          {['vless', 'vmess', 'trojan', 'ss', 'hysteria2', 'tuic', 'socks5', 'http', 'wireguard'].map((p) => (
            <option key={p} value={p}>{p.toUpperCase()}</option>
          ))}
        </select>
      </div>

      {/* Nodes Table */}
      {filtered.length === 0 ? (
        <EmptyState
          icon={<Network className="w-6 h-6" />}
          title="尚未导入代理节点"
          description="支持直接粘贴分享链接、住宅 IP:PORT:USER:PASS、Clash/Mihomo YAML、sing-box JSON、Surge 配置或远程订阅 URL。所有密码与 UUID 均通过 AES-256-GCM 加密存储。"
          action={
            <button type="button" onClick={() => setImportOpen(true)} className="btn-accent px-4 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer">
              <Plus className="w-3.5 h-3.5" /> 立即导入节点
            </button>
          }
        />
      ) : (
        <div className="surface rounded-2xl overflow-x-auto">
          <table className="w-full min-w-[860px] text-xs text-left">
            <thead className="border-b border-[var(--border-subtle)] text-[var(--text-muted)] bg-[var(--bg-elevated)]/40">
              <tr>
                <th className="px-4 py-3 font-medium">节点名称</th>
                <th className="px-4 py-3 font-medium">协议</th>
                <th className="px-4 py-3 font-medium">入口地址</th>
                <th className="px-4 py-3 font-medium">实测出口 IP / 归属 / 时区</th>
                <th className="px-4 py-3 font-medium">延迟</th>
                <th className="px-4 py-3 font-medium">状态</th>
                <th className="px-4 py-3 font-medium text-right">操作</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[var(--border-subtle)]">
              {filtered.map((n) => (
                <tr key={n.id} className="hover:bg-white/[0.02]">
                  <td className="px-4 py-3">
                    <div className="font-medium">{n.name}</div>
                    <div className="text-[11px] text-[var(--text-muted)] font-mono">
                      {n.group || 'Default'} {n.hint_region ? `· 预设 ${n.hint_region}` : ''}
                    </div>
                  </td>
                  <td className="px-4 py-3">
                    <span className="px-2 py-0.5 rounded-md font-mono text-[11px] uppercase bg-sky-500/10 text-sky-400 border border-sky-500/20">
                      {n.protocol}
                    </span>
                    {n.reality_public_key && (
                      <span className="ml-1 px-1.5 py-0.5 rounded text-[10px] bg-violet-500/15 text-violet-300">Reality</span>
                    )}
                  </td>
                  <td className="px-4 py-3 font-mono text-[11px] text-[var(--text-secondary)]">
                    {n.server}:{n.port}
                  </td>
                  <td className="px-4 py-3 text-[11px]">
                    {n.geo ? (
                      <div>
                        <div className="font-mono flex items-center gap-1.5">
                          <Globe className="w-3 h-3 text-emerald-400" />
                          <span>{n.geo.ip}</span>
                          <span className="px-1.5 py-0.2 rounded bg-white/5 text-[10px]">{n.geo.country_code}</span>
                          {n.geo.ip_type && (
                            <span
                              className={`text-[10px] px-1.5 rounded ${
                                n.geo.ip_type === 'residential'
                                  ? 'bg-emerald-500/15 text-emerald-400'
                                  : n.geo.ip_type === 'datacenter'
                                    ? 'bg-amber-500/15 text-amber-400'
                                    : 'bg-slate-500/20 text-slate-300'
                              }`}
                            >
                              {n.geo.ip_type}
                            </span>
                          )}
                        </div>
                        <div className="text-[var(--text-muted)] truncate max-w-[260px]">
                          {n.geo.city || n.geo.region} · {n.geo.timezone} · {n.geo.asn}
                        </div>
                      </div>
                    ) : (
                      <span className="text-[var(--text-muted)]">点击检测以校验出口</span>
                    )}
                  </td>
                  <td className="px-4 py-3 font-mono text-[11px] tabular-nums">
                    {n.latency_ms > 0 ? (
                      <span className={n.latency_ms < 150 ? 'text-emerald-400' : n.latency_ms < 350 ? 'text-amber-400' : 'text-rose-400'}>
                        {n.latency_ms} ms
                      </span>
                    ) : n.latency_ms === -1 ? (
                      <span className="text-rose-400">超时</span>
                    ) : (
                      <span className="text-[var(--text-muted)]">—</span>
                    )}
                  </td>
                  <td className="px-4 py-3"><StatusBadge status={n.status} /></td>
                  <td className="px-4 py-3 text-right whitespace-nowrap space-x-1">
                    <button
                      type="button"
                      disabled={probingId === n.id}
                      onClick={() => probeOne(n)}
                      className="btn-ghost px-2 py-1 text-[11px] inline-flex items-center gap-1 cursor-pointer"
                    >
                      {probingId === n.id ? <Loader2 className="w-3 h-3 animate-spin" /> : <Activity className="w-3 h-3" />} 检测
                    </button>
                    <button
                      type="button"
                      onClick={() => openConfig(n)}
                      className="btn-ghost px-2 py-1 text-[11px] inline-flex items-center gap-1 cursor-pointer"
                      title="预览 Fail-Closed Mihomo / sing-box / nftables 配置"
                    >
                      <FileCode2 className="w-3 h-3" /> 配置
                    </button>
                    <button
                      type="button"
                      onClick={async () => {
                        await api.deleteNode(n.id);
                        await onReload();
                        onToast('info', `已删除节点「${n.name}」`);
                      }}
                      className="p-1.5 rounded-lg text-[var(--text-muted)] hover:text-rose-400 cursor-pointer"
                    >
                      <Trash2 className="w-3.5 h-3.5" />
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {/* Import Modal */}
      <Modal
        open={importOpen}
        onClose={() => setImportOpen(false)}
        title="导入自定义代理节点"
        subtitle="自动识别分享链接、住宅 SOCKS5 简写、Clash/Mihomo YAML、sing-box JSON、Surge 与 Base64 订阅"
        footer={
          <>
            <button type="button" onClick={() => setImportOpen(false)} className="btn-ghost px-4 py-2 text-xs cursor-pointer">取消</button>
            <button type="button" onClick={handleImport} disabled={importing} className="btn-accent px-5 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer">
              {importing && <Loader2 className="w-3.5 h-3.5 animate-spin" />} 确认导入
            </button>
          </>
        }
      >
        <div className="space-y-4">
          <div className="flex gap-2 surface-elevated p-1 rounded-xl w-fit text-xs">
            {[
              ['text', '批量粘贴 / YAML / JSON'],
              ['sub', '远程订阅 URL'],
              ['manual', '手动表单'],
            ].map(([id, label]) => (
              <button
                key={id}
                type="button"
                onClick={() => setImportTab(id as 'text' | 'sub' | 'manual')}
                className={`px-3 py-1.5 rounded-lg cursor-pointer ${
                  importTab === id ? 'bg-[var(--accent-soft)] text-[var(--accent)] font-medium' : 'text-[var(--text-secondary)]'
                }`}
              >
                {label}
              </button>
            ))}
          </div>

          {importTab === 'text' && (
            <div className="space-y-3">
              <div className="flex items-center justify-between gap-2">
                <input value={importGroup} onChange={(e) => setImportGroup(e.target.value)} placeholder="分组名称 (默认 Default)" className="input-base text-xs w-56" />
                <button
                  type="button"
                  onClick={() => setImportText(SAMPLE_SNIPPET)}
                  className="text-xs text-[var(--accent)] hover:underline cursor-pointer"
                >
                  填入示例格式
                </button>
              </div>
              <textarea
                rows={10}
                value={importText}
                onChange={(e) => setImportText(e.target.value)}
                placeholder="粘贴 vless:// / vmess:// / trojan:// / ss:// / hy2:// / tuic:// / socks5:// / http:// / IP:PORT:USER:PASS / Clash YAML / sing-box JSON..."
                className="input-base w-full font-mono text-xs leading-relaxed"
              />
            </div>
          )}

          {importTab === 'sub' && (
            <div className="space-y-3">
              <div>
                <label className="text-xs text-[var(--text-secondary)] block mb-1">订阅名称</label>
                <input value={subName} onChange={(e) => setSubName(e.target.value)} placeholder="如：自建机场 / 住宅静态池" className="input-base w-full" />
              </div>
              <div>
                <label className="text-xs text-[var(--text-secondary)] block mb-1">订阅 URL (HTTP/HTTPS)</label>
                <input value={subURL} onChange={(e) => setSubURL(e.target.value)} placeholder="https://example.com/subscribe?token=..." className="input-base w-full font-mono text-xs" />
              </div>
            </div>
          )}

          {importTab === 'manual' && (
            <div className="grid grid-cols-2 gap-3 text-xs">
              <div>
                <label className="text-[var(--text-secondary)] block mb-1">节点名称</label>
                <input value={mName} onChange={(e) => setMName(e.target.value)} placeholder="🇺🇸 US-Home-ISP" className="input-base w-full" />
              </div>
              <div>
                <label className="text-[var(--text-secondary)] block mb-1">协议</label>
                <select value={mProto} onChange={(e) => setMProto(e.target.value)} className="input-base w-full">
                  {['socks5', 'http', 'vless', 'vmess', 'trojan', 'ss', 'hysteria2', 'tuic'].map((p) => (
                    <option key={p} value={p}>{p.toUpperCase()}</option>
                  ))}
                </select>
              </div>
              <div>
                <label className="text-[var(--text-secondary)] block mb-1">服务器地址 *</label>
                <input value={mServer} onChange={(e) => setMServer(e.target.value)} placeholder="127.0.0.1 或 domain.com" className="input-base w-full font-mono" />
              </div>
              <div>
                <label className="text-[var(--text-secondary)] block mb-1">端口 *</label>
                <input type="number" value={mPort} onChange={(e) => setMPort(Number(e.target.value))} className="input-base w-full font-mono" />
              </div>
              <div>
                <label className="text-[var(--text-secondary)] block mb-1">用户名 (SOCKS5/HTTP)</label>
                <input value={mUser} onChange={(e) => setMUser(e.target.value)} className="input-base w-full font-mono" />
              </div>
              <div>
                <label className="text-[var(--text-secondary)] block mb-1">密码 / Auth</label>
                <input type="password" value={mPass} onChange={(e) => setMPass(e.target.value)} className="input-base w-full font-mono" />
              </div>
              <div>
                <label className="text-[var(--text-secondary)] block mb-1">UUID (VLESS/VMess/TUIC)</label>
                <input value={mUUID} onChange={(e) => setMUUID(e.target.value)} className="input-base w-full font-mono" />
              </div>
              <div>
                <label className="text-[var(--text-secondary)] block mb-1">TLS SNI</label>
                <input value={mSNI} onChange={(e) => setMSNI(e.target.value)} className="input-base w-full font-mono" />
              </div>
              <div className="col-span-2">
                <label className="text-[var(--text-secondary)] block mb-1">链式前置中转节点 (可选 dialer-proxy)</label>
                <select value={mRelay} onChange={(e) => setMRelay(e.target.value)} className="input-base w-full">
                  <option value="">-- 无中转，直连此节点 --</option>
                  {nodes.map((n) => (
                    <option key={n.id} value={n.id}>{n.name} ({n.server}:{n.port})</option>
                  ))}
                </select>
              </div>
            </div>
          )}
        </div>
      </Modal>

      {/* Node Generated Config Modal */}
      <Modal
        open={Boolean(cfgNode)}
        onClose={() => setCfgNode(null)}
        title={cfgNode ? `Fail-Closed 防泄露配置 · ${cfgNode.name}` : '配置预览'}
        subtitle="凭据已自动脱敏 · 零 DIRECT 兜底、远端隧道 DNS、阻断 QUIC 与 IPv6 泄露"
        maxWidth="max-w-4xl"
      >
        <div className="space-y-3">
          <div className="flex gap-2 surface-elevated p-1 rounded-xl w-fit text-xs">
            {[
              ['mihomo', 'mihomo.yaml'],
              ['singbox', 'sing-box.json'],
              ['nftables', 'nftables-failclosed.conf'],
            ].map(([id, label]) => (
              <button
                key={id}
                type="button"
                onClick={() => setCfgTab(id as 'mihomo' | 'singbox' | 'nftables')}
                className={`px-3 py-1 rounded-lg font-mono cursor-pointer ${
                  cfgTab === id ? 'bg-[var(--accent-soft)] text-[var(--accent)]' : 'text-[var(--text-secondary)]'
                }`}
              >
                {label}
              </button>
            ))}
          </div>
          {!cfgData ? (
            <div className="py-12 text-center text-xs text-[var(--text-muted)]">生成配置中…</div>
          ) : (
            <CodeViewer
              title={cfgTab === 'mihomo' ? 'mihomo.yaml' : cfgTab === 'singbox' ? 'sing-box.json' : 'nftables-failclosed.conf'}
              code={cfgTab === 'mihomo' ? cfgData.mihomo_yaml : cfgTab === 'singbox' ? cfgData.singbox_json : cfgData.nftables}
              maxHeight="440px"
            />
          )}
        </div>
      </Modal>
    </div>
  );
}
