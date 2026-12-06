import { useEffect, useRef, useState } from 'react';
import { Terminal } from '@xterm/xterm';
import { FitAddon } from '@xterm/addon-fit';
import { PlugZap, RotateCcw, Square } from 'lucide-react';

const QUICK_CMDS = [
  { label: 'claude', cmd: 'claude\n' },
  { label: 'claude --version', cmd: 'claude --version\n' },
  { label: 'timedatectl', cmd: 'timedatectl\n' },
  { label: 'locale', cmd: 'locale\n' },
  { label: '出口 IP', cmd: 'curl -4 -s https://ipwho.is/ | head -c 400; echo ""\n' },
  { label: 'Node Intl', cmd: 'node -e "console.log(Intl.DateTimeFormat().resolvedOptions())"\n' },
];

export function WebTerminal({ hostId, hostName }: { hostId: string; hostName: string }) {
  const containerRef = useRef<HTMLDivElement>(null);
  const termRef = useRef<Terminal | null>(null);
  const wsRef = useRef<WebSocket | null>(null);
  const [state, setState] = useState<'idle' | 'connecting' | 'connected' | 'closed'>('idle');
  const [sessionKey, setSessionKey] = useState(0);

  useEffect(() => {
    if (!containerRef.current) return;
    const term = new Terminal({
      cursorBlink: true,
      fontSize: 13,
      lineHeight: 1.28,
      fontFamily: '"JetBrains Mono", "Cascadia Code", Consolas, monospace',
      theme: {
        background: '#080a0f',
        foreground: '#e2e8f0',
        cursor: '#df7d5d',
        selectionBackground: 'rgba(223, 125, 93, 0.3)',
        black: '#1e293b',
        red: '#f43f5e',
        green: '#10b981',
        yellow: '#f59e0b',
        blue: '#38bdf8',
        magenta: '#c084fc',
        cyan: '#22d3ee',
        white: '#f1f5f9',
      },
    });
    const fit = new FitAddon();
    term.loadAddon(fit);
    term.open(containerRef.current);
    fit.fit();
    termRef.current = term;

    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = `${proto}//${window.location.host}/ws/ssh/${encodeURIComponent(hostId)}`;
    setState('connecting');
    const ws = new WebSocket(wsUrl);
    wsRef.current = ws;

    ws.onopen = () => {
      setState('connected');
      fit.fit();
      ws.send(JSON.stringify({ type: 'resize', cols: term.cols, rows: term.rows }));
    };
    ws.onmessage = (ev) => {
      if (typeof ev.data === 'string') {
        term.write(ev.data);
      }
    };
    ws.onclose = () => {
      setState('closed');
    };
    ws.onerror = () => {
      setState('closed');
      term.writeln('\r\n\x1b[31m[WebSocket error]\x1b[0m');
    };

    const dataSub = term.onData((data) => {
      if (ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: 'input', data }));
      }
    });

    const onResize = () => {
      fit.fit();
      if (ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: 'resize', cols: term.cols, rows: term.rows }));
      }
    };
    window.addEventListener('resize', onResize);

    return () => {
      window.removeEventListener('resize', onResize);
      dataSub.dispose();
      ws.close();
      term.dispose();
    };
  }, [hostId, sessionKey]);

  const sendQuick = (cmd: string) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({ type: 'input', data: cmd }));
      termRef.current?.focus();
    }
  };

  return (
    <div className="rounded-xl overflow-hidden border border-[var(--border-subtle)] bg-[#080a0f]">
      <div className="flex flex-wrap items-center justify-between gap-2 px-3 py-2 border-b border-white/10 bg-white/[0.03]">
        <div className="flex items-center gap-2 text-xs">
          <PlugZap className={`w-3.5 h-3.5 ${state === 'connected' ? 'text-emerald-400' : state === 'connecting' ? 'text-amber-400' : 'text-slate-400'}`} />
          <span className="font-mono text-slate-200">{hostName}</span>
          <span className="text-[11px] text-slate-400">
            ({state === 'connected' ? 'PTY 已连接' : state === 'connecting' ? '连接中…' : '已断开'})
          </span>
        </div>
        <div className="flex items-center gap-1.5 flex-wrap">
          {QUICK_CMDS.map((q) => (
            <button
              key={q.label}
              type="button"
              onClick={() => sendQuick(q.cmd)}
              disabled={state !== 'connected'}
              className="px-2 py-0.5 rounded bg-white/5 hover:bg-white/10 border border-white/10 text-[11px] font-mono text-slate-300 disabled:opacity-40 cursor-pointer"
            >
              {q.label}
            </button>
          ))}
          <button
            type="button"
            onClick={() => setSessionKey((k) => k + 1)}
            className="px-2 py-0.5 rounded bg-[#D97757]/20 hover:bg-[#D97757]/30 text-[#F3B099] text-[11px] inline-flex items-center gap-1 cursor-pointer"
          >
            <RotateCcw className="w-3 h-3" /> 重连
          </button>
          {state === 'connected' && (
            <button
              type="button"
              onClick={() => wsRef.current?.close()}
              className="px-2 py-0.5 rounded bg-rose-500/15 hover:bg-rose-500/25 text-rose-300 text-[11px] inline-flex items-center gap-1 cursor-pointer"
            >
              <Square className="w-2.5 h-2.5" /> 断开
            </button>
          )}
        </div>
      </div>
      <div ref={containerRef} className="w-full h-[420px] p-2" />
    </div>
  );
}
