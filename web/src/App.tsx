import { useCallback, useEffect, useState } from 'react';
import {
  Box as BoxIcon,
  Globe2,
  LayoutDashboard,
  Moon,
  Network,
  RefreshCw,
  Server,
  Settings,
  ShieldCheck,
  Sun,
  Languages,
} from 'lucide-react';
import { api } from './api';
import { messages } from './i18n';
import type {
  AppSettings,
  Box,
  DashboardData,
  ExitPolicyConfig,
  ProxyNode,
  RegionPreset,
  SSHHost,
  Subscription,
} from './types';
import { BrandLogo, ToastHost, type ToastItem } from './components/UI';
import { OverviewPage } from './pages/OverviewPage';
import { BoxesPage } from './pages/BoxesPage';
import { NodesPage } from './pages/NodesPage';
import { SSHPage } from './pages/SSHPage';
import { RegionsPage } from './pages/RegionsPage';
import { PolicyPage } from './pages/PolicyPage';
import { SettingsPage } from './pages/SettingsPage';

type TabID = 'overview' | 'boxes' | 'nodes' | 'ssh' | 'regions' | 'policy' | 'settings';

export default function App() {
  const [tab, setTab] = useState<TabID>('overview');
  const [dashboard, setDashboard] = useState<DashboardData | null>(null);
  const [boxes, setBoxes] = useState<Box[]>([]);
  const [nodes, setNodes] = useState<ProxyNode[]>([]);
  const [subs, setSubs] = useState<Subscription[]>([]);
  const [hosts, setHosts] = useState<SSHHost[]>([]);
  const [regions, setRegions] = useState<RegionPreset[]>([]);
  const [policy, setPolicy] = useState<ExitPolicyConfig | null>(null);
  const [settings, setSettings] = useState<AppSettings>({
    language: 'zh-CN',
    theme: 'dark',
    default_driver: 'auto',
    default_proxy_core: 'mihomo',
    default_region: 'US-CA',
    base_proxy_port: 17890,
    geoip_timeout_sec: 12,
  });
  const [loading, setLoading] = useState(false);
  const [toasts, setToasts] = useState<ToastItem[]>([]);
  const [prefillRegion, setPrefillRegion] = useState<string | undefined>(undefined);

  const pushToast = useCallback((level: ToastItem['level'], message: string) => {
    const id = Math.random().toString(36).slice(2, 9);
    setToasts((prev) => [...prev.slice(-4), { id, level, message }]);
    setTimeout(() => {
      setToasts((prev) => prev.filter((x) => x.id !== id));
    }, 4500);
  }, []);

  const loadAll = useCallback(async () => {
    setLoading(true);
    try {
      const [dash, bx, nd, sb, sh, rg, pl, st] = await Promise.all([
        api.dashboard(),
        api.boxes(),
        api.nodes(),
        api.subscriptions(),
        api.sshHosts(),
        api.regions(),
        api.policy(),
        api.settings(),
      ]);
      setDashboard(dash);
      setBoxes(bx.items);
      setNodes(nd.items);
      setSubs(sb.items);
      setHosts(sh.items);
      setRegions(rg.items);
      setPolicy(pl);
      setSettings(st);
    } catch (e) {
      pushToast('error', `无法连接后端服务: ${(e as Error).message}`);
    } finally {
      setLoading(false);
    }
  }, [pushToast]);

  useEffect(() => {
    loadAll();
  }, [loadAll]);

  useEffect(() => {
    const html = document.documentElement;
    if (settings.theme === 'dark') {
      html.classList.add('dark');
    } else {
      html.classList.remove('dark');
    }
  }, [settings.theme]);

  const updateSettings = async (next: AppSettings) => {
    const saved = await api.saveSettings(next);
    setSettings(saved);
  };

  const t = messages[settings.language] || messages['zh-CN'];

  const navItems: Array<{ id: TabID; label: string; icon: React.ReactNode; badge?: number }> = [
    { id: 'overview', label: t.nav.overview, icon: <LayoutDashboard className="w-4 h-4" /> },
    { id: 'boxes', label: t.nav.boxes, icon: <BoxIcon className="w-4 h-4" />, badge: boxes.length || undefined },
    { id: 'nodes', label: t.nav.nodes, icon: <Network className="w-4 h-4" />, badge: nodes.length || undefined },
    { id: 'ssh', label: t.nav.ssh, icon: <Server className="w-4 h-4" />, badge: hosts.length || undefined },
    { id: 'regions', label: t.nav.regions, icon: <Globe2 className="w-4 h-4" />, badge: regions.length || undefined },
    { id: 'policy', label: t.nav.policy, icon: <ShieldCheck className="w-4 h-4" /> },
    { id: 'settings', label: t.nav.settings, icon: <Settings className="w-4 h-4" /> },
  ];

  return (
    <div className="min-h-screen flex bg-[var(--bg-canvas)] text-[var(--text-primary)]">
      {/* Sidebar */}
      <aside className="w-60 shrink-0 hidden md:flex flex-col border-r border-[var(--border-subtle)] bg-[var(--bg-surface)]">
        <div className="px-4 py-4 flex items-center gap-3 border-b border-[var(--border-subtle)]">
          <BrandLogo size={34} />
          <div className="min-w-0">
            <div className="text-sm font-bold tracking-tight truncate">HaizhuClaudeVM</div>
            <div className="text-[11px] text-[var(--text-muted)] truncate">{t.brandSub}</div>
          </div>
        </div>

        <nav className="flex-1 p-3 space-y-1">
          {navItems.map((item) => {
            const active = tab === item.id;
            return (
              <button
                key={item.id}
                type="button"
                onClick={() => setTab(item.id)}
                className={`w-full flex items-center justify-between gap-2 px-3 py-2 rounded-xl text-xs font-medium transition-colors cursor-pointer ${
                  active
                    ? 'bg-[var(--accent-soft)] text-[var(--accent)] border border-[#D97757]/25'
                    : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-white/[0.04] border border-transparent'
                }`}
              >
                <span className="flex items-center gap-2.5 truncate">
                  {item.icon}
                  <span className="truncate">{item.label}</span>
                </span>
                {item.badge !== undefined && (
                  <span className="font-mono text-[10px] px-1.5 py-0.5 rounded-md bg-black/15 dark:bg-white/8 tabular-nums">
                    {item.badge}
                  </span>
                )}
              </button>
            );
          })}
        </nav>

        <div className="p-3.5 border-t border-[var(--border-subtle)] space-y-2.5">
          <div className="surface-elevated rounded-xl p-2.5 text-[11px] space-y-1">
            <div className="flex items-center justify-between">
              <span className="inline-flex items-center gap-1.5 text-emerald-400 font-medium">
                <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse" />
                {policy?.fail_closed ? 'Fail-Closed ON' : 'Fail-Closed OFF'}
              </span>
              <span className="font-mono text-[10px] text-[var(--text-muted)]">
                v{dashboard?.version.version || '1.0.10bate'}
              </span>
            </div>
            <div className="text-[10px] text-[var(--text-muted)] truncate font-mono">
              AES-256-GCM · {dashboard?.capabilities.recommended_driver || 'bundle'}
            </div>
          </div>
        </div>
      </aside>

      {/* Main content column */}
      <div className="flex-1 flex flex-col min-w-0">
        {/* Top bar */}
        <header className="h-14 px-4 sm:px-6 border-b border-[var(--border-subtle)] bg-[var(--bg-surface)]/80 backdrop-blur-md sticky top-0 z-30 flex items-center justify-between gap-3">
          {/* Mobile nav selector */}
          <div className="flex items-center gap-2.5 md:hidden">
            <BrandLogo size={26} />
            <select value={tab} onChange={(e) => setTab(e.target.value as TabID)} className="input-base py-1 text-xs">
              {navItems.map((i) => (
                <option key={i.id} value={i.id}>{i.label}</option>
              ))}
            </select>
          </div>

          <div className="hidden md:flex items-center gap-2 text-xs text-[var(--text-secondary)]">
            <span className="font-semibold text-[var(--text-primary)]">{navItems.find((x) => x.id === tab)?.label}</span>
            <span>·</span>
            <span className="font-mono text-[11px] text-[var(--text-muted)]">127.0.0.1 Loopback Vault</span>
          </div>

          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={loadAll}
              disabled={loading}
              className="btn-ghost p-2 text-xs cursor-pointer"
              title={t.quick.refresh}
            >
              <RefreshCw className={`w-3.5 h-3.5 ${loading ? 'animate-spin' : ''}`} />
            </button>
            <button
              type="button"
              onClick={() => updateSettings({ ...settings, language: settings.language === 'zh-CN' ? 'en-US' : 'zh-CN' })}
              className="btn-ghost px-2.5 py-1.5 text-xs inline-flex items-center gap-1 cursor-pointer"
              title="切换语言"
            >
              <Languages className="w-3.5 h-3.5" />
              <span>{settings.language === 'zh-CN' ? '中' : 'EN'}</span>
            </button>
            <button
              type="button"
              onClick={() => updateSettings({ ...settings, theme: settings.theme === 'dark' ? 'light' : 'dark' })}
              className="btn-ghost p-2 text-xs cursor-pointer"
              title="切换明暗主题"
            >
              {settings.theme === 'dark' ? <Sun className="w-3.5 h-3.5" /> : <Moon className="w-3.5 h-3.5" />}
            </button>
          </div>
        </header>

        <main className="flex-1 p-4 sm:p-6 max-w-[1440px] w-full mx-auto">
          {tab === 'overview' && (
            <OverviewPage data={dashboard} onNavigate={(next) => setTab(next as TabID)} onToast={pushToast} />
          )}
          {tab === 'boxes' && (
            <BoxesPage
              boxes={boxes}
              nodes={nodes}
              regions={regions}
              onReload={loadAll}
              onToast={pushToast}
              initialRegionCode={prefillRegion}
              onClearInitialRegion={() => setPrefillRegion(undefined)}
            />
          )}
          {tab === 'nodes' && (
            <NodesPage nodes={nodes} subscriptions={subs} onReload={loadAll} onToast={pushToast} />
          )}
          {tab === 'ssh' && (
            <SSHPage hosts={hosts} nodes={nodes} regions={regions} onReload={loadAll} onToast={pushToast} />
          )}
          {tab === 'regions' && (
            <RegionsPage
              regions={regions}
              onCreateBoxWithRegion={(code) => {
                setPrefillRegion(code);
                setTab('boxes');
              }}
            />
          )}
          {tab === 'policy' && <PolicyPage policy={policy} onReload={loadAll} onToast={pushToast} />}
          {tab === 'settings' && (
            <SettingsPage
              settings={settings}
              version={dashboard?.version}
              regions={regions}
              onSave={updateSettings}
              onToast={pushToast}
            />
          )}
        </main>

        <footer className="px-6 py-3 border-t border-[var(--border-subtle)] text-[11px] text-[var(--text-muted)] flex flex-wrap items-center justify-between gap-2">
          <span>{t.disclaimer}</span>
          <span className="font-mono">HaizhuClaudeVM v{dashboard?.version.version || '1.0.10bate'} · MIT</span>
        </footer>
      </div>

      <ToastHost items={toasts} onDismiss={(id) => setToasts((prev) => prev.filter((x) => x.id !== id))} />
    </div>
  );
}
