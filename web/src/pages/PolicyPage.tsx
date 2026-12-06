import { useEffect, useState } from 'react';
import { Loader2, Plus, Radar, Save, ShieldCheck, X } from 'lucide-react';
import type { AuditReport, ExitPolicyConfig } from '../types';
import { api } from '../api';
import { ScoreRing, StatusBadge } from '../components/UI';

export function PolicyPage({
  policy,
  onReload,
  onToast,
}: {
  policy: ExitPolicyConfig | null;
  onReload: () => Promise<void>;
  onToast: (level: 'success' | 'error' | 'warn' | 'info', msg: string) => void;
}) {
  const [draft, setDraft] = useState<ExitPolicyConfig>(
    policy || {
      fail_closed: true,
      blocked_countries: ['CN', 'HK', 'MO', 'RU', 'BY', 'KP', 'IR', 'SY', 'CU', 'AF'],
      allowed_countries: [],
      deny_datacenter_warn: true,
      block_ipv6: true,
      block_quic: true,
      block_lan: true,
      enforce_remote_dns: true,
      protect_ssh_port: true,
      max_clock_drift_sec: 5,
    },
  );
  const [newBlock, setNewBlock] = useState('');
  const [newAllow, setNewAllow] = useState('');
  const [saving, setSaving] = useState(false);
  const [auditing, setAuditing] = useState(false);
  const [report, setReport] = useState<AuditReport | null>(null);

  useEffect(() => {
    if (policy) setDraft(policy);
  }, [policy]);

  const addCode = (field: 'blocked_countries' | 'allowed_countries', value: string, clear: () => void) => {
    const cc = value.trim().toUpperCase();
    if (!/^[A-Z]{2}$/.test(cc)) {
      onToast('warn', '请输入两位 ISO 国家代码，例如 CN、US、JP');
      return;
    }
    const cur = draft[field] || [];
    if (!cur.includes(cc)) {
      setDraft({ ...draft, [field]: [...cur, cc] });
    }
    clear();
  };

  const removeCode = (field: 'blocked_countries' | 'allowed_countries', cc: string) => {
    setDraft({ ...draft, [field]: (draft[field] || []).filter((x) => x !== cc) });
  };

  const save = async () => {
    setSaving(true);
    try {
      await api.savePolicy(draft);
      await onReload();
      onToast('success', 'Fail-Closed 出口与防泄露策略已保存');
    } catch (e) {
      onToast('error', (e as Error).message);
    } finally {
      setSaving(false);
    }
  };

  const runSelfCheck = async () => {
    setAuditing(true);
    try {
      const r = await api.localAudit();
      setReport(r);
      onToast('info', `本机自检完成：${r.score}/100 (${r.grade})`);
    } catch (e) {
      onToast('error', (e as Error).message);
    } finally {
      setAuditing(false);
    }
  };

  const toggles: Array<{ key: keyof ExitPolicyConfig; title: string; desc: string }> = [
    { key: 'fail_closed', title: 'Fail-Closed 故障关闭门禁', desc: '当代理不可用、出口无法确认或命中受限国家时，拒绝一切直连兜底 (无 DIRECT)。' },
    { key: 'block_ipv6', title: '禁绝 IPv6 业务出站', desc: '防止仅支持 IPv4 的代理被系统双栈 IPv6 绕过造成真实位置泄露。' },
    { key: 'block_quic', title: '阻断 UDP/443 (QUIC / HTTP3)', desc: '强制浏览器回落 TLS TCP 隧道，配合 WebRTC 策略避免 UDP 泄露。' },
    { key: 'block_lan', title: '隔离宿主机与 RFC1918 局域网', desc: '禁止沙箱内进程扫描或直连 10.0.0.0/8、172.16.0.0/12、192.168.0.0/16。' },
    { key: 'enforce_remote_dns', title: '强制远端隧道 DNS (fake-ip / DoH)', desc: '所有域名解析经由出口节点完成，杜绝本地 ISP DNS 泄露。' },
    { key: 'deny_datacenter_warn', title: '机房 / 商业 VPN ASN 风险预警', desc: '当检测出口为常见云厂商数据中心或公共 VPN 时标注警告提示。' },
    { key: 'protect_ssh_port', title: '远端服务器 SSH 端口防锁死保护', desc: '生成远程防火墙规则时始终白名单放行已建立连接与 SSH 管理端口。' },
  ];

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-lg font-bold tracking-tight">出口门禁与 NetGuard 防泄露策略</h1>
          <p className="text-xs text-[var(--text-secondary)]">全局应用于节点探测、魔盒 Mihomo/sing-box 配置生成、nftables 规则以及 14 项环境体检</p>
        </div>
        <div className="flex items-center gap-2">
          <button type="button" onClick={runSelfCheck} disabled={auditing} className="btn-ghost px-3 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer">
            {auditing ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Radar className="w-3.5 h-3.5 text-[#DF7D5D]" />} 本机出口体检
          </button>
          <button type="button" onClick={save} disabled={saving} className="btn-accent px-4 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer">
            {saving ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Save className="w-3.5 h-3.5" />} 保存策略
          </button>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-5">
        <div className="lg:col-span-7 surface rounded-2xl divide-y divide-[var(--border-subtle)]">
          {toggles.map((t) => (
            <label key={t.key} className="p-4 flex items-start justify-between gap-4 cursor-pointer hover:bg-white/[0.015]">
              <div>
                <div className="text-xs font-semibold flex items-center gap-1.5">
                  <ShieldCheck className="w-3.5 h-3.5 text-emerald-400" /> {t.title}
                </div>
                <p className="text-[11px] text-[var(--text-secondary)] mt-0.5">{t.desc}</p>
              </div>
              <input
                type="checkbox"
                checked={Boolean(draft[t.key])}
                onChange={(e) => setDraft({ ...draft, [t.key]: e.target.checked })}
                className="w-4 h-4 mt-0.5 accent-[#D97757] shrink-0 cursor-pointer"
              />
            </label>
          ))}
          <div className="p-4 flex items-center justify-between gap-4 text-xs">
            <div>
              <div className="font-semibold">最大允许时钟偏移阈值（秒）</div>
              <p className="text-[11px] text-[var(--text-secondary)]">超过该值触发 NTP 警告，超过 30 秒标记失败</p>
            </div>
            <input
              type="number"
              min={1}
              max={60}
              value={draft.max_clock_drift_sec}
              onChange={(e) => setDraft({ ...draft, max_clock_drift_sec: Number(e.target.value) })}
              className="input-base w-24 font-mono text-center"
            />
          </div>
        </div>

        <div className="lg:col-span-5 space-y-4">
          <div className="surface rounded-2xl p-4 space-y-3">
            <div>
              <h3 className="text-xs font-semibold text-rose-400">禁止出口国家/地区黑名单 (ISO-2)</h3>
              <p className="text-[11px] text-[var(--text-muted)] mt-0.5">命中列表的出口 IP 在探测与审计时会被立即标记为 BLOCK</p>
            </div>
            <div className="flex flex-wrap gap-1.5">
              {(draft.blocked_countries || []).map((cc) => (
                <span key={cc} className="inline-flex items-center gap-1 px-2 py-0.5 rounded-md font-mono text-xs bg-rose-500/12 text-rose-300 border border-rose-500/25">
                  {cc}
                  <button type="button" onClick={() => removeCode('blocked_countries', cc)} className="hover:text-white cursor-pointer">
                    <X className="w-3 h-3" />
                  </button>
                </span>
              ))}
            </div>
            <div className="flex gap-2">
              <input
                value={newBlock}
                onChange={(e) => setNewBlock(e.target.value.toUpperCase())}
                maxLength={2}
                placeholder="如 CN"
                className="input-base w-28 font-mono text-xs"
              />
              <button
                type="button"
                onClick={() => addCode('blocked_countries', newBlock, () => setNewBlock(''))}
                className="btn-ghost px-3 py-1.5 text-xs inline-flex items-center gap-1 cursor-pointer"
              >
                <Plus className="w-3.5 h-3.5" /> 添加
              </button>
            </div>
          </div>

          <div className="surface rounded-2xl p-4 space-y-3">
            <div>
              <h3 className="text-xs font-semibold text-emerald-400">允许出口国家白名单 (留空 = 放行所有非黑名单)</h3>
              <p className="text-[11px] text-[var(--text-muted)] mt-0.5">例如只允许 US / JP / GB / SG 出口</p>
            </div>
            <div className="flex flex-wrap gap-1.5">
              {(draft.allowed_countries || []).length === 0 ? (
                <span className="text-[11px] text-[var(--text-muted)]">未启用白名单（默认黑名单模式）</span>
              ) : (
                draft.allowed_countries!.map((cc) => (
                  <span key={cc} className="inline-flex items-center gap-1 px-2 py-0.5 rounded-md font-mono text-xs bg-emerald-500/12 text-emerald-300 border border-emerald-500/25">
                    {cc}
                    <button type="button" onClick={() => removeCode('allowed_countries', cc)} className="hover:text-white cursor-pointer">
                      <X className="w-3 h-3" />
                    </button>
                  </span>
                ))
              )}
            </div>
            <div className="flex gap-2">
              <input
                value={newAllow}
                onChange={(e) => setNewAllow(e.target.value.toUpperCase())}
                maxLength={2}
                placeholder="如 US"
                className="input-base w-28 font-mono text-xs"
              />
              <button
                type="button"
                onClick={() => addCode('allowed_countries', newAllow, () => setNewAllow(''))}
                className="btn-ghost px-3 py-1.5 text-xs inline-flex items-center gap-1 cursor-pointer"
              >
                <Plus className="w-3.5 h-3.5" /> 添加
              </button>
            </div>
          </div>
        </div>
      </div>

      {report && (
        <div className="surface rounded-2xl p-5 space-y-4">
          <div className="flex items-center gap-4">
            <ScoreRing score={report.score} grade={report.grade} size={74} />
            <div>
              <h3 className="text-sm font-semibold">本机只读出口体检 · {report.target_name}</h3>
              <p className="text-xs font-mono text-[var(--text-secondary)]">
                {report.exit_geo ? `${report.exit_geo.ip} (${report.exit_geo.country_code} · ${report.exit_geo.timezone} · ${report.exit_geo.asn})` : '未取得出口 IP'}
              </p>
            </div>
          </div>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-2.5">
            {report.checks.map((c) => (
              <div key={c.id} className="surface-elevated rounded-xl p-3 flex items-start justify-between gap-2 text-xs">
                <div className="min-w-0">
                  <div className="font-medium">{c.title}</div>
                  <div className="font-mono text-[11px] text-[var(--text-secondary)] truncate mt-0.5">{c.current}</div>
                  <div className="text-[11px] text-[var(--text-muted)] mt-0.5">{c.detail}</div>
                </div>
                <StatusBadge status={c.status} />
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
