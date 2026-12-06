import { useEffect, useState } from 'react';
import { Download, ExternalLink, Lock, Save, Loader2 } from 'lucide-react';
import type { AppSettings, RegionPreset, VersionInfo } from '../types';
import { BrandLogo } from '../components/UI';

export function SettingsPage({
  settings,
  version,
  regions,
  onSave,
  onToast,
}: {
  settings: AppSettings;
  version?: VersionInfo;
  regions: RegionPreset[];
  onSave: (next: AppSettings) => Promise<void>;
  onToast: (level: 'success' | 'error' | 'warn' | 'info', msg: string) => void;
}) {
  const [draft, setDraft] = useState<AppSettings>(settings);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    setDraft(settings);
  }, [settings]);

  const submit = async () => {
    setSaving(true);
    try {
      await onSave(draft);
      onToast('success', '系统设置已保存');
    } catch (e) {
      onToast('error', (e as Error).message);
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="space-y-5 max-w-4xl">
      <div className="flex items-center justify-between gap-3">
        <div>
          <h1 className="text-lg font-bold tracking-tight">系统设置与关于</h1>
          <p className="text-xs text-[var(--text-secondary)]">偏好配置、外部代理核心与虚拟化二进制路径、脱敏诊断导出</p>
        </div>
        <button type="button" onClick={submit} disabled={saving} className="btn-accent px-4 py-2 text-xs inline-flex items-center gap-1.5 cursor-pointer">
          {saving ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Save className="w-3.5 h-3.5" />} 保存设置
        </button>
      </div>

      <div className="surface rounded-2xl p-5 grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
        <div>
          <label className="text-[var(--text-secondary)] block mb-1">界面语言</label>
          <select value={draft.language} onChange={(e) => setDraft({ ...draft, language: e.target.value as 'zh-CN' | 'en-US' })} className="input-base w-full">
            <option value="zh-CN">简体中文</option>
            <option value="en-US">English</option>
          </select>
        </div>
        <div>
          <label className="text-[var(--text-secondary)] block mb-1">界面主题</label>
          <select value={draft.theme} onChange={(e) => setDraft({ ...draft, theme: e.target.value as 'dark' | 'light' })} className="input-base w-full">
            <option value="dark">Obsidian 暗黑工作室</option>
            <option value="light">Studio 明亮极简</option>
          </select>
        </div>
        <div>
          <label className="text-[var(--text-secondary)] block mb-1">默认 VM 驱动</label>
          <select value={draft.default_driver} onChange={(e) => setDraft({ ...draft, default_driver: e.target.value })} className="input-base w-full">
            <option value="auto">auto (自动检测推荐)</option>
            <option value="docker">docker</option>
            <option value="wsl2">wsl2</option>
            <option value="lima">lima</option>
            <option value="qemu">qemu</option>
            <option value="bundle">bundle</option>
          </select>
        </div>
        <div>
          <label className="text-[var(--text-secondary)] block mb-1">默认代理核心</label>
          <select value={draft.default_proxy_core} onChange={(e) => setDraft({ ...draft, default_proxy_core: e.target.value })} className="input-base w-full">
            <option value="mihomo">Mihomo (Clash Meta)</option>
            <option value="sing-box">sing-box</option>
          </select>
        </div>
        <div>
          <label className="text-[var(--text-secondary)] block mb-1">默认地区系统预设</label>
          <select value={draft.default_region} onChange={(e) => setDraft({ ...draft, default_region: e.target.value })} className="input-base w-full">
            {regions.map((r) => (
              <option key={r.region_code} value={r.region_code}>{r.flag} {r.region_code} · {r.country_name}</option>
            ))}
          </select>
        </div>
        <div className="grid grid-cols-2 gap-2">
          <div>
            <label className="text-[var(--text-secondary)] block mb-1">起始代理端口</label>
            <input type="number" value={draft.base_proxy_port} onChange={(e) => setDraft({ ...draft, base_proxy_port: Number(e.target.value) })} className="input-base w-full font-mono" />
          </div>
          <div>
            <label className="text-[var(--text-secondary)] block mb-1">GeoIP 超时 (秒)</label>
            <input type="number" value={draft.geoip_timeout_sec} onChange={(e) => setDraft({ ...draft, geoip_timeout_sec: Number(e.target.value) })} className="input-base w-full font-mono" />
          </div>
        </div>
      </div>

      <div className="surface rounded-2xl p-5 space-y-3 text-xs">
        <h3 className="text-sm font-semibold">外部可执行文件路径（留空则自动搜索 PATH）</h3>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
          <div>
            <label className="text-[var(--text-secondary)] block mb-1">Mihomo 二进制路径</label>
            <input value={draft.mihomo_path || ''} onChange={(e) => setDraft({ ...draft, mihomo_path: e.target.value })} placeholder="例如 /usr/local/bin/mihomo" className="input-base w-full font-mono" />
          </div>
          <div>
            <label className="text-[var(--text-secondary)] block mb-1">sing-box 二进制路径</label>
            <input value={draft.singbox_path || ''} onChange={(e) => setDraft({ ...draft, singbox_path: e.target.value })} placeholder="例如 /usr/local/bin/sing-box" className="input-base w-full font-mono" />
          </div>
          <div>
            <label className="text-[var(--text-secondary)] block mb-1">Chrome / Chromium 路径</label>
            <input value={draft.chromium_path || ''} onChange={(e) => setDraft({ ...draft, chromium_path: e.target.value })} placeholder="自动检测 Chrome / Chromium / Edge" className="input-base w-full font-mono" />
          </div>
          <div>
            <label className="text-[var(--text-secondary)] block mb-1">QEMU / Lima 路径</label>
            <input value={draft.qemu_path || ''} onChange={(e) => setDraft({ ...draft, qemu_path: e.target.value })} placeholder="qemu-system-x86_64" className="input-base w-full font-mono" />
          </div>
        </div>
      </div>

      <div className="surface rounded-2xl p-5 flex flex-wrap items-center justify-between gap-4">
        <div className="flex items-start gap-3">
          <div className="w-9 h-9 rounded-xl bg-emerald-500/12 text-emerald-400 flex items-center justify-center shrink-0">
            <Lock className="w-4 h-4" />
          </div>
          <div className="text-xs space-y-0.5">
            <div className="font-semibold">AES-256-GCM 本地凭据保险库 & 脱敏诊断导出</div>
            <p className="text-[var(--text-secondary)]">SSH 密码、私钥、口令、代理 UUID/密码与 API Key 均在落盘前加密，可通过环境变量 <code className="font-mono">HAIZHU_MASTER_KEY</code> 自定义主密钥。</p>
          </div>
        </div>
        <a href="/api/v1/diagnostics/export" className="btn-ghost px-3.5 py-2 text-xs inline-flex items-center gap-1.5">
          <Download className="w-3.5 h-3.5" /> 导出脱敏诊断包
        </a>
      </div>

      {/* About card */}
      <div className="surface rounded-2xl p-5 flex flex-wrap items-center justify-between gap-4 text-xs">
        <div className="flex items-center gap-3.5">
          <BrandLogo size={42} />
          <div>
            <div className="text-sm font-bold flex items-center gap-2">
              <span>HaizhuClaudeVM</span>
              <span className="font-mono text-[11px] px-2 py-0.5 rounded-full bg-[var(--accent-soft)] text-[var(--accent)]">
                v{version?.version || '1.0.10bate'}
              </span>
            </div>
            <p className="text-[var(--text-secondary)] mt-0.5">
              MIT License · 灵感致谢 <a href="https://github.com/Lee-xeo/Claude-Cage" target="_blank" rel="noreferrer" className="text-[var(--accent)] hover:underline">Lee-xeo/Claude-Cage</a>、Lima 与现代多环境隔离工作台。
            </p>
            {version && (
              <p className="text-[11px] font-mono text-[var(--text-muted)] mt-0.5">
                {version.go_version} · {version.os}/{version.arch} · build {version.commit} ({version.build_date})
              </p>
            )}
          </div>
        </div>
        <a
          href="https://github.com/HaizhuAI/HaizhuClaudeVM"
          target="_blank"
          rel="noreferrer"
          className="btn-ghost px-3 py-1.5 text-xs inline-flex items-center gap-1.5"
        >
          GitHub 仓库 <ExternalLink className="w-3.5 h-3.5" />
        </a>
      </div>
    </div>
  );
}
