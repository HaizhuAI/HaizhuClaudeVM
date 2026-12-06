import { useState } from 'react';
import {
  Activity,
  Box as BoxIcon,
  CheckCircle2,
  Cpu,
  Globe2,
  Network,
  Plus,
  Radar,
  Server,
  ShieldCheck,
  Terminal,
  Upload,
  XCircle,
  Loader2,
} from 'lucide-react';
import type { AuditReport, DashboardData } from '../types';
import { api } from '../api';
import { ScoreRing, StatusBadge } from '../components/UI';

export function OverviewPage({
  data,
  onNavigate,
  onToast,
}: {
  data: DashboardData | null;
  onNavigate: (tab: string) => void;
  onToast: (level: 'success' | 'error' | 'warn' | 'info', msg: string) => void;
}) {
  const [localAudit, setLocalAudit] = useState<AuditReport | null>(null);
  const [auditing, setAuditing] = useState(false);

  const runLocalAudit = async () => {
    setAuditing(true);
    try {
      const rep = await api.localAudit();
      setLocalAudit(rep);
      onToast('info', `本机出口自检完成：${rep.score}/100 (${rep.grade})`);
    } catch (e) {
      onToast('error', (e as Error).message);
    } finally {
      setAuditing(false);
    }
  };

  const s = data?.stats;
  const kpis = [
    {
      label: 'Claude 隔离魔盒',
      value: s?.total_boxes ?? 0,
      sub: `${s?.running_boxes ?? 0} 运行中 · ${s?.provisioned_boxes ?? 0} 已预装`,
      icon: <BoxIcon className="w-4 h-4" />,
      color: 'text-[#DF7D5D] bg-[#DF7D5D]/12',
      tab: 'boxes',
    },
    {
      label: '已导入代理节点',
      value: s?.total_nodes ?? 0,
      sub: `${s?.online_nodes ?? 0} 在线 · ${s?.blocked_nodes ?? 0} 命中拦截`,
      icon: <Network className="w-4 h-4" />,
      color: 'text-sky-400 bg-sky-500/12',
      tab: 'nodes',
    },
    {
      label: '托管 SSH 服务器',
      value: s?.total_ssh_hosts ?? 0,
      sub: `${s?.online_ssh_hosts ?? 0} 在线 · ${s?.audited_hosts ?? 0} 已体检`,
      icon: <Server className="w-4 h-4" />,
      color: 'text-violet-400 bg-violet-500/12',
      tab: 'ssh',
    },
    {
      label: '平均指纹一致分',
      value: s?.audited_hosts ? `${s.avg_audit_score}` : '—',
      sub: s?.audited_hosts ? `基于 ${s.audited_hosts} 台服务器最近检测` : `内置 ${s?.region_presets ?? 30} 套原生地区预设`,
      icon: <ShieldCheck className="w-4 h-4" />,
      color: 'text-emerald-400 bg-emerald-500/12',
      tab: 'regions',
    },
  ];

  return (
    <div className="space-y-6">
      {/* Hero Banner */}
      <div className="surface rounded-2xl p-6 relative overflow-hidden">
        <div
          className="absolute -top-24 -right-24 w-72 h-72 rounded-full pointer-events-none opacity-25 blur-3xl"
          style={{ background: 'radial-gradient(circle, #D97757 0%, transparent 70%)' }}
        />
        <div className="relative flex flex-col lg:flex-row lg:items-center lg:justify-between gap-5">
          <div className="space-y-1.5 max-w-2xl">
            <div className="inline-flex items-center gap-2 px-2.5 py-0.5 rounded-full text-[11px] font-medium bg-[var(--accent-soft)] text-[var(--accent)] border border-[#D97757]/25">
              <span>Fail-Closed 防泄露</span>
              <span>·</span>
              <span className="font-mono">v{data?.version.version || '1.0.10bate'}</span>
            </div>
            <h1 className="text-xl sm:text-2xl font-bold tracking-tight">
              HaizhuClaudeVM · Claude 隔离环境魔盒
            </h1>
            <p className="text-xs sm:text-sm text-[var(--text-secondary)] leading-relaxed">
              自定义导入全协议代理节点，自动按出口 IP 地区生成完全契合当地语言、时区、字体、键盘与 NTP 的轻量化虚拟机 / 隔离浏览器环境；同时支持导入 SSH 服务器一键部署 Claude Code、执行 14 项环境指纹体检与快照回滚式一键修复。
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2.5 shrink-0">
            <button type="button" onClick={() => onNavigate('boxes')} className="btn-accent px-3.5 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer">
              <Plus className="w-3.5 h-3.5" /> 新建魔盒
            </button>
            <button type="button" onClick={() => onNavigate('nodes')} className="btn-ghost px-3.5 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer">
              <Upload className="w-3.5 h-3.5" /> 导入节点
            </button>
            <button type="button" onClick={() => onNavigate('ssh')} className="btn-ghost px-3.5 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer">
              <Terminal className="w-3.5 h-3.5" /> SSH 体检
            </button>
            <button type="button" onClick={runLocalAudit} disabled={auditing} className="btn-ghost px-3.5 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer">
              {auditing ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Radar className="w-3.5 h-3.5 text-[#DF7D5D]" />}
              本机出口自检
            </button>
          </div>
        </div>
      </div>

      {/* KPI Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
        {kpis.map((k) => (
          <button
            key={k.label}
            type="button"
            onClick={() => onNavigate(k.tab)}
            className="surface rounded-2xl p-4 text-left hover:border-[var(--border-strong)] transition-colors cursor-pointer group"
          >
            <div className="flex items-center justify-between mb-3">
              <span className="text-xs font-medium text-[var(--text-secondary)]">{k.label}</span>
              <span className={`w-8 h-8 rounded-xl inline-flex items-center justify-center ${k.color}`}>{k.icon}</span>
            </div>
            <div className="text-2xl font-bold tabular-nums tracking-tight">{k.value}</div>
            <div className="text-[11px] text-[var(--text-muted)] mt-1">{k.sub}</div>
          </button>
        ))}
      </div>

      {/* Local Self-Audit Result Card (if run) */}
      {localAudit && (
        <div className="surface rounded-2xl p-5 space-y-4">
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div className="flex items-center gap-4">
              <ScoreRing score={localAudit.score} grade={localAudit.grade} size={70} />
              <div>
                <div className="flex items-center gap-2">
                  <h3 className="text-sm font-semibold">本机只读出口自检结果</h3>
                  <span className="text-xs font-mono text-[var(--text-secondary)]">
                    {localAudit.target_locale.flag} {localAudit.target_region}
                  </span>
                </div>
                <p className="text-xs text-[var(--text-secondary)] mt-0.5">
                  {localAudit.exit_geo
                    ? `出口 IP: ${localAudit.exit_geo.ip} · ${localAudit.exit_geo.country_code} ${localAudit.exit_geo.city || ''} · ${localAudit.exit_geo.asn || ''} (${localAudit.exit_geo.ip_type || 'unknown'})`
                    : '未能取得本机公网出口 GeoIP'}
                </p>
                <div className="flex items-center gap-3 text-[11px] text-[var(--text-muted)] mt-1">
                  <span className="text-emerald-400">通过 {localAudit.pass_count}</span>
                  <span className="text-amber-400">警告 {localAudit.warn_count}</span>
                  <span className="text-rose-400">失败 {localAudit.fail_count}</span>
                </div>
              </div>
            </div>
            <button type="button" onClick={() => setLocalAudit(null)} className="btn-ghost px-3 py-1.5 text-xs cursor-pointer">
              收起
            </button>
          </div>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-2.5">
            {localAudit.checks.slice(0, 6).map((c) => (
              <div key={c.id} className="surface-elevated rounded-xl p-3 flex items-start justify-between gap-3">
                <div className="min-w-0">
                  <div className="text-xs font-medium truncate">{c.title}</div>
                  <div className="text-[11px] font-mono text-[var(--text-secondary)] truncate mt-0.5">{c.current}</div>
                </div>
                <StatusBadge status={c.status} />
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Main Split: Host Capabilities + Recent Activity */}
      <div className="grid grid-cols-1 lg:grid-cols-12 gap-5">
        <div className="lg:col-span-7 surface rounded-2xl p-5 space-y-4">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2">
              <Cpu className="w-4 h-4 text-[var(--accent)]" />
              <h2 className="text-sm font-semibold">宿主机虚拟化与运行驱动检测</h2>
            </div>
            <span className="text-[11px] font-mono px-2 py-0.5 rounded-md surface-elevated text-[var(--text-secondary)]">
              {data?.capabilities.os}/{data?.capabilities.arch} · 推荐: {data?.capabilities.recommended_driver || 'bundle'}
            </span>
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
            {(data?.capabilities.tools || []).map((t) => (
              <div key={t.name} className="surface-elevated rounded-xl px-3.5 py-2.5 flex items-start gap-2.5">
                {t.available ? (
                  <CheckCircle2 className="w-4 h-4 text-emerald-400 shrink-0 mt-0.5" />
                ) : (
                  <XCircle className="w-4 h-4 text-slate-500 shrink-0 mt-0.5" />
                )}
                <div className="min-w-0 flex-1">
                  <div className="flex items-center justify-between gap-2">
                    <span className="text-xs font-mono font-medium">{t.name}</span>
                    <span className="text-[10px] uppercase tracking-wider text-[var(--text-muted)]">{t.category}</span>
                  </div>
                  <p className="text-[11px] text-[var(--text-secondary)] truncate mt-0.5">{t.version || t.note}</p>
                </div>
              </div>
            ))}
          </div>
          <div className="text-[11px] text-[var(--text-muted)] flex items-center gap-1.5 pt-1">
            <Globe2 className="w-3.5 h-3.5 shrink-0" />
            <span>
              即使本机未安装 Docker / WSL2 / QEMU，仍可生成并导出完整 <code className="text-[var(--text-secondary)]">bundle.zip</code>（含 cloud-init / Dockerfile / Mihomo / sing-box / nftables / 预装脚本），并直接远程管理 SSH 服务器。
            </span>
          </div>
        </div>

        <div className="lg:col-span-5 surface rounded-2xl p-5 flex flex-col">
          <div className="flex items-center justify-between mb-3.5">
            <div className="flex items-center gap-2">
              <Activity className="w-4 h-4 text-[var(--accent)]" />
              <h2 className="text-sm font-semibold">最近操作与审计日志</h2>
            </div>
            <span className="text-[11px] text-[var(--text-muted)] tabular-nums">{data?.activities.length ?? 0} 条</span>
          </div>
          <div className="space-y-2.5 overflow-y-auto max-h-[340px] pr-1">
            {(data?.activities || []).length === 0 ? (
              <p className="text-xs text-[var(--text-muted)] py-10 text-center">暂无操作记录，试着导入代理节点或创建首个魔盒。</p>
            ) : (
              data!.activities.map((ev) => {
                const dot =
                  ev.level === 'success'
                    ? 'bg-emerald-400'
                    : ev.level === 'warn'
                      ? 'bg-amber-400'
                      : ev.level === 'error'
                        ? 'bg-rose-400'
                        : 'bg-sky-400';
                return (
                  <div key={ev.id} className="surface-elevated rounded-xl px-3 py-2.5 flex items-start gap-2.5">
                    <span className={`w-1.5 h-1.5 rounded-full mt-1.5 shrink-0 ${dot}`} />
                    <div className="min-w-0 flex-1">
                      <div className="flex items-center justify-between gap-2">
                        <span className="text-xs font-medium truncate">{ev.title}</span>
                        <span className="text-[10px] font-mono text-[var(--text-muted)] shrink-0">
                          {new Date(ev.created_at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' })}
                        </span>
                      </div>
                      {ev.detail && <p className="text-[11px] text-[var(--text-secondary)] truncate mt-0.5">{ev.detail}</p>}
                    </div>
                  </div>
                );
              })
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
