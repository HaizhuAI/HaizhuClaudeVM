import React, { useState } from 'react';
import { Check, Copy, X, AlertCircle, CheckCircle2, Info, AlertTriangle } from 'lucide-react';

export function BrandLogo({ size = 32 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 64 64" className="shrink-0">
      <defs>
        <linearGradient id="hzGrad" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stopColor="#E98F70" />
          <stop offset="100%" stopColor="#C85D3B" />
        </linearGradient>
      </defs>
      <rect width="64" height="64" rx="16" fill="url(#hzGrad)" fillOpacity="0.16" stroke="#D97757" strokeOpacity="0.45" strokeWidth="1.5" />
      <path d="M32 11L51 22V42L32 53L13 42V22L32 11Z" fill="none" stroke="url(#hzGrad)" strokeWidth="3.2" strokeLinejoin="round" />
      <path d="M32 11V32M32 32L51 22M32 32L13 22" stroke="#D97757" strokeOpacity="0.45" strokeWidth="1.8" />
      <path d="M32 22.5L41.5 28V39L32 44.5L22.5 39V28L32 22.5Z" fill="url(#hzGrad)" />
      <circle cx="32" cy="33.5" r="3.4" fill="#0B0D12" />
    </svg>
  );
}

export function ScoreRing({ score, grade, size = 76 }: { score: number; grade?: string; size?: number }) {
  const stroke = size >= 70 ? 6 : 4.5;
  const r = (size - stroke) / 2;
  const c = 2 * Math.PI * r;
  const clamped = Math.max(0, Math.min(100, score));
  const offset = c - (clamped / 100) * c;
  const color = clamped >= 85 ? '#10b981' : clamped >= 65 ? '#f59e0b' : '#f43f5e';
  return (
    <div className="relative inline-flex items-center justify-center shrink-0" style={{ width: size, height: size }}>
      <svg width={size} height={size} className="-rotate-90">
        <circle cx={size / 2} cy={size / 2} r={r} fill="none" stroke="currentColor" className="text-slate-500/20" strokeWidth={stroke} />
        <circle
          cx={size / 2}
          cy={size / 2}
          r={r}
          fill="none"
          stroke={color}
          strokeWidth={stroke}
          strokeLinecap="round"
          strokeDasharray={c}
          strokeDashoffset={offset}
          style={{ transition: 'stroke-dashoffset 0.5s ease' }}
        />
      </svg>
      <div className="absolute inset-0 flex flex-col items-center justify-center leading-none">
        <span className="font-bold tabular-nums" style={{ fontSize: size * 0.27, color }}>
          {clamped}
        </span>
        {grade && (
          <span className="font-semibold text-[var(--text-secondary)] mt-0.5" style={{ fontSize: Math.max(9, size * 0.145) }}>
            {grade}
          </span>
        )}
      </div>
    </div>
  );
}

export function StatusBadge({ status, label }: { status: string; label?: string }) {
  const s = status.toLowerCase();
  const styles: Record<string, string> = {
    online: 'bg-emerald-500/12 text-emerald-400 border-emerald-500/25',
    running: 'bg-emerald-500/12 text-emerald-400 border-emerald-500/25',
    pass: 'bg-emerald-500/12 text-emerald-400 border-emerald-500/25',
    provisioned: 'bg-sky-500/12 text-sky-400 border-sky-500/25',
    degraded: 'bg-amber-500/12 text-amber-400 border-amber-500/25',
    warn: 'bg-amber-500/12 text-amber-400 border-amber-500/25',
    stopped: 'bg-slate-500/15 text-slate-400 border-slate-500/25',
    untested: 'bg-slate-500/15 text-slate-400 border-slate-500/25',
    draft: 'bg-slate-500/15 text-slate-400 border-slate-500/25',
    skip: 'bg-slate-500/15 text-slate-400 border-slate-500/25',
    offline: 'bg-rose-500/12 text-rose-400 border-rose-500/25',
    blocked: 'bg-rose-500/15 text-rose-400 border-rose-500/30',
    block: 'bg-rose-500/15 text-rose-400 border-rose-500/30',
    fail: 'bg-rose-500/15 text-rose-400 border-rose-500/30',
    error: 'bg-rose-500/15 text-rose-400 border-rose-500/30',
  };
  const dotColors: Record<string, string> = {
    online: 'bg-emerald-400',
    running: 'bg-emerald-400 animate-pulse',
    pass: 'bg-emerald-400',
    provisioned: 'bg-sky-400',
    degraded: 'bg-amber-400',
    warn: 'bg-amber-400',
    offline: 'bg-rose-400',
    blocked: 'bg-rose-400',
    block: 'bg-rose-400',
    fail: 'bg-rose-400',
    error: 'bg-rose-400',
  };
  const defaultLabels: Record<string, string> = {
    online: '在线',
    running: '运行中',
    provisioned: '已预装',
    degraded: '警告',
    stopped: '已停止',
    untested: '未检测',
    draft: '草稿',
    offline: '离线',
    blocked: '已拦截',
    error: '异常',
    pass: '通过',
    warn: '警告',
    fail: '失败',
    skip: '跳过',
  };
  return (
    <span className={`inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-xs font-medium border ${styles[s] || styles.draft}`}>
      <span className={`w-1.5 h-1.5 rounded-full ${dotColors[s] || 'bg-slate-400'}`} />
      {label || defaultLabels[s] || status}
    </span>
  );
}

export function CopyButton({ text, label = '复制' }: { text: string; label?: string }) {
  const [copied, setCopied] = useState(false);
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(text);
      setCopied(true);
      setTimeout(() => setCopied(false), 1600);
    } catch {
      // ignore clipboard restrictions
    }
  };
  return (
    <button type="button" onClick={copy} className="btn-ghost inline-flex items-center gap-1.5 px-2.5 py-1 text-xs cursor-pointer">
      {copied ? <Check className="w-3.5 h-3.5 text-emerald-400" /> : <Copy className="w-3.5 h-3.5" />}
      {copied ? '已复制' : label}
    </button>
  );
}

export function CodeViewer({ title, code, maxHeight = '420px' }: { title?: string; code: string; maxHeight?: string }) {
  return (
    <div className="rounded-xl overflow-hidden border border-[var(--border-subtle)] bg-[#080a0f] text-slate-200">
      {title && (
        <div className="flex items-center justify-between px-3.5 py-2 border-b border-white/10 bg-white/[0.03]">
          <span className="font-mono text-xs text-slate-300 truncate">{title}</span>
          <CopyButton text={code} />
        </div>
      )}
      <pre className="p-3.5 text-xs font-mono overflow-auto leading-relaxed whitespace-pre" style={{ maxHeight }}>
        {code}
      </pre>
    </div>
  );
}

export function Modal({
  open,
  onClose,
  title,
  subtitle,
  maxWidth = 'max-w-3xl',
  children,
  footer,
}: {
  open: boolean;
  onClose: () => void;
  title: string;
  subtitle?: string;
  maxWidth?: string;
  children: React.ReactNode;
  footer?: React.ReactNode;
}) {
  if (!open) return null;
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/65 backdrop-blur-xs" onClick={onClose}>
      <div
        className={`surface w-full ${maxWidth} max-h-[90vh] rounded-2xl shadow-2xl flex flex-col overflow-hidden`}
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-start justify-between gap-4 px-5 py-4 border-b border-[var(--border-subtle)]">
          <div>
            <h3 className="text-base font-semibold text-[var(--text-primary)]">{title}</h3>
            {subtitle && <p className="text-xs text-[var(--text-secondary)] mt-0.5">{subtitle}</p>}
          </div>
          <button
            type="button"
            onClick={onClose}
            className="p-1.5 rounded-lg text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-white/5 cursor-pointer"
          >
            <X className="w-4 h-4" />
          </button>
        </div>
        <div className="p-5 overflow-y-auto flex-1">{children}</div>
        {footer && <div className="px-5 py-3.5 border-t border-[var(--border-subtle)] flex items-center justify-end gap-2.5 bg-[var(--bg-elevated)]/40">{footer}</div>}
      </div>
    </div>
  );
}

export function EmptyState({
  icon,
  title,
  description,
  action,
}: {
  icon: React.ReactNode;
  title: string;
  description: string;
  action?: React.ReactNode;
}) {
  return (
    <div className="surface rounded-2xl p-10 flex flex-col items-center justify-center text-center border-dashed">
      <div className="w-12 h-12 rounded-2xl bg-[var(--accent-soft)] text-[var(--accent)] flex items-center justify-center mb-3.5">{icon}</div>
      <h4 className="text-sm font-semibold text-[var(--text-primary)]">{title}</h4>
      <p className="text-xs text-[var(--text-secondary)] mt-1 max-w-md leading-relaxed">{description}</p>
      {action && <div className="mt-4">{action}</div>}
    </div>
  );
}

export interface ToastItem {
  id: string;
  level: 'success' | 'error' | 'warn' | 'info';
  message: string;
}

export function ToastHost({ items, onDismiss }: { items: ToastItem[]; onDismiss: (id: string) => void }) {
  if (items.length === 0) return null;
  const icons = {
    success: <CheckCircle2 className="w-4 h-4 text-emerald-400 shrink-0" />,
    error: <AlertCircle className="w-4 h-4 text-rose-400 shrink-0" />,
    warn: <AlertTriangle className="w-4 h-4 text-amber-400 shrink-0" />,
    info: <Info className="w-4 h-4 text-sky-400 shrink-0" />,
  };
  return (
    <div className="fixed bottom-4 right-4 z-[60] flex flex-col gap-2 max-w-sm">
      {items.map((t) => (
        <div key={t.id} className="surface rounded-xl px-3.5 py-2.5 shadow-xl flex items-start gap-2.5 text-xs border-[var(--border-strong)]">
          {icons[t.level]}
          <span className="flex-1 text-[var(--text-primary)] leading-relaxed break-words">{t.message}</span>
          <button type="button" onClick={() => onDismiss(t.id)} className="text-[var(--text-muted)] hover:text-[var(--text-primary)] cursor-pointer">
            <X className="w-3.5 h-3.5" />
          </button>
        </div>
      ))}
    </div>
  );
}
