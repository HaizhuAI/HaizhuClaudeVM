import { useMemo, useState } from 'react';
import { Box as BoxIcon, Download, FileCode2, Search } from 'lucide-react';
import type { RegionPreset } from '../types';
import { api } from '../api';
import { CodeViewer, Modal } from '../components/UI';

export function RegionsPage({
  regions,
  onCreateBoxWithRegion,
}: {
  regions: RegionPreset[];
  onCreateBoxWithRegion: (regionCode: string) => void;
}) {
  const [query, setQuery] = useState('');
  const [scriptRegion, setScriptRegion] = useState<RegionPreset | null>(null);
  const [scriptCode, setScriptCode] = useState('');

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return regions;
    return regions.filter(
      (r) =>
        r.region_code.toLowerCase().includes(q) ||
        r.country_name.toLowerCase().includes(q) ||
        r.native_name.toLowerCase().includes(q) ||
        r.locale.toLowerCase().includes(q) ||
        r.timezone.toLowerCase().includes(q) ||
        r.city.toLowerCase().includes(q),
    );
  }, [regions, query]);

  const openScript = async (p: RegionPreset) => {
    setScriptRegion(p);
    setScriptCode('加载中…');
    const code = await api.regionScript(p.region_code);
    setScriptCode(code);
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-lg font-bold tracking-tight">地区原生系统语言预设 ({regions.length})</h1>
          <p className="text-xs text-[var(--text-secondary)]">
            每套预设精确映射 IANA 时区、Locale、LC_* 格式、原生字体包、XKB 键盘、区域 NTP、APT 镜像源与浏览器 Accept-Language
          </p>
        </div>
        <div className="relative w-64">
          <Search className="w-3.5 h-3.5 absolute left-3 top-1/2 -translate-y-1/2 text-[var(--text-muted)]" />
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="搜索国家 / 代码 / 时区 / 语言..."
            className="input-base w-full pl-8 py-1.5 text-xs"
          />
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
        {filtered.map((r) => (
          <div key={r.region_code} className="surface rounded-2xl p-4 flex flex-col justify-between gap-3 hover:border-[var(--border-strong)] transition-colors">
            <div className="space-y-2.5">
              <div className="flex items-start justify-between gap-2">
                <div className="flex items-center gap-2.5 min-w-0">
                  <span className="text-2xl leading-none">{r.flag}</span>
                  <div className="min-w-0">
                    <div className="text-sm font-semibold truncate">{r.country_name}</div>
                    <div className="text-[11px] text-[var(--text-secondary)] truncate">{r.native_name}</div>
                  </div>
                </div>
                <span className="font-mono text-[11px] px-2 py-0.5 rounded-md bg-[var(--accent-soft)] text-[var(--accent)] font-semibold shrink-0">
                  {r.region_code}
                </span>
              </div>

              <div className="surface-elevated rounded-xl p-3 space-y-1 text-[11px] font-mono">
                <KV k="时区" v={r.timezone} />
                <KV k="Locale" v={r.locale} />
                <KV k="Accept-Lang" v={r.accept_language} />
                <KV k="键盘 / 城市" v={`${r.keyboard_layout} · ${r.city}`} />
                <KV k="NTP" v={r.ntp_servers[0] || '-'} />
                <KV k="原生字体" v={r.font_packages.slice(0, 3).join(', ')} />
              </div>
              {r.notes && <p className="text-[11px] text-[var(--text-muted)]">{r.notes}</p>}
            </div>

            <div className="flex items-center gap-2 pt-2 border-t border-[var(--border-subtle)]">
              <button
                type="button"
                onClick={() => onCreateBoxWithRegion(r.region_code)}
                className="btn-accent flex-1 py-1.5 text-xs inline-flex items-center justify-center gap-1.5 cursor-pointer"
              >
                <BoxIcon className="w-3.5 h-3.5" /> 以此地区建魔盒
              </button>
              <button
                type="button"
                onClick={() => openScript(r)}
                className="btn-ghost px-3 py-1.5 text-xs inline-flex items-center gap-1 cursor-pointer"
                title="查看一键 Linux 本地化脚本"
              >
                <FileCode2 className="w-3.5 h-3.5" /> 脚本
              </button>
            </div>
          </div>
        ))}
      </div>

      <Modal
        open={Boolean(scriptRegion)}
        onClose={() => setScriptRegion(null)}
        title={scriptRegion ? `${scriptRegion.flag} ${scriptRegion.country_name} (${scriptRegion.region_code}) 本地化脚本` : ''}
        subtitle="幂等 Debian / Ubuntu 预装与一键对齐脚本（支持时区、Locale、键盘、NTP、原生字体、Chromium 策略）"
        maxWidth="max-w-4xl"
        footer={
          scriptRegion && (
            <a
              href={`/api/v1/regions/${encodeURIComponent(scriptRegion.region_code)}/script?download=1`}
              className="btn-accent px-4 py-2 text-xs inline-flex items-center gap-1.5"
            >
              <Download className="w-3.5 h-3.5" /> 下载 localize-{scriptRegion.region_code.toLowerCase()}.sh
            </a>
          )
        }
      >
        <CodeViewer title={`localize-${scriptRegion?.region_code.toLowerCase()}.sh`} code={scriptCode} maxHeight="440px" />
      </Modal>
    </div>
  );
}

function KV({ k, v }: { k: string; v: string }) {
  return (
    <div className="flex items-center justify-between gap-2">
      <span className="text-[var(--text-muted)] font-sans shrink-0">{k}</span>
      <span className="truncate text-right" title={v}>{v}</span>
    </div>
  );
}
