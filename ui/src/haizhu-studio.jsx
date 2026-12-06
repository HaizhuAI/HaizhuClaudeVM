import React, { useCallback, useEffect, useRef, useState } from "react";
import {
  Activity,
  Box,
  CheckCircle2,
  Copy,
  Cpu,
  Download,
  Globe2,
  HardDrive,
  Play,
  Plus,
  RefreshCw,
  RotateCcw,
  Server,
  ShieldAlert,
  ShieldCheck,
  Square,
  Terminal,
  Trash2,
  Wrench,
} from "lucide-react";
import { api } from "./api";
import { ThemeQuickSwitch } from "./theme-quick-switch";
import logo from "./logo.png";
import "./haizhu-studio.css";

function SSHWebTerminal({ hostId, onClose }) {
  const containerRef = useRef(null);
  const [connState, setConnState] = useState("正在连接 SSH WebSocket 终端…");

  useEffect(() => {
    let term;
    let ws;
    let disposed = false;

    (async () => {
      const [{ Terminal: XTerm }, { FitAddon }] = await Promise.all([
        import("@xterm/xterm"),
        import("@xterm/addon-fit"),
      ]);
      if (disposed || !containerRef.current) return;
      term = new XTerm({
        cursorBlink: true,
        fontSize: 13,
        fontFamily: "ui-monospace, SFMono-Regular, Menlo, Consolas, monospace",
        theme: { background: "#090d16", foreground: "#e2e8f0" },
      });
      const fit = new FitAddon();
      term.loadAddon(fit);
      term.open(containerRef.current);
      fit.fit();

      const proto = window.location.protocol === "https:" ? "wss:" : "ws:";
      ws = new WebSocket(`${proto}//${window.location.host}/api/haizhu/ssh/${encodeURIComponent(hostId)}/ws`);
      ws.onopen = () => {
        setConnState("已连接 PTY 会话");
        ws.send(JSON.stringify({ type: "resize", cols: term.cols, rows: term.rows }));
      };
      ws.onmessage = (ev) => term.write(typeof ev.data === "string" ? ev.data : "");
      ws.onclose = () => setConnState("SSH 会话已关闭");
      ws.onerror = () => setConnState("SSH WebSocket 连接错误");
      term.onData((data) => {
        if (ws.readyState === WebSocket.OPEN) {
          ws.send(JSON.stringify({ type: "input", data }));
        }
      });
    })();

    return () => {
      disposed = true;
      try { ws?.close(); } catch { /* ignore */ }
      try { term?.dispose(); } catch { /* ignore */ }
    };
  }, [hostId]);

  return (
    <div className="hz-card">
      <h3>
        <span>SSH 实时终端 ({connState})</span>
        <button type="button" className="hz-btn" onClick={onClose}>关闭终端</button>
      </h3>
      <div className="hz-term-box" ref={containerRef} />
    </div>
  );
}

export function HaizhuStudio({ onBack }) {
  const [tab, setTab] = useState("boxes");
  const [dash, setDash] = useState(null);
  const [catalog, setCatalog] = useState({ items: [], jobs: [], virtio_win: null });
  const [regions, setRegions] = useState([]);
  const [boxes, setBoxes] = useState([]);
  const [nodes, setNodes] = useState([]);
  const [sshHosts, setSshHosts] = useState([]);
  const [busy, setBusy] = useState(false);
  const [notice, setNotice] = useState("");

  // Box creation state
  const [boxForm, setBoxForm] = useState({
    name: "Claude-JP-Tokyo-01",
    guest_os: "linux",
    image_id: "debian-13-amd64",
    image_mirror: "official",
    windows_lang_sku: "en-US",
    custom_image_url: "",
    local_image_path: "",
    node_id: "",
    region_code: "US-NY",
    cpus: 2,
    memory_mb: 2048,
    disk_gb: 20,
    preinstall_claude: true,
    fail_closed: true,
  });
  const [boxInspect, setBoxInspect] = useState(null);
  const [boxSerial, setBoxSerial] = useState(null);

  // Image custom pull state
  const [customPull, setCustomPull] = useState({
    image_id: "",
    custom_name: "",
    custom_url: "",
    local_path: "",
    format: "qcow2",
    digest: "",
  });
  const [selectedMirror, setSelectedMirror] = useState({});
  const [selectedWinSKU, setSelectedWinSKU] = useState({});

  // Proxy node import state
  const [nodeImportText, setNodeImportText] = useState("");
  const [nodeSubURL, setNodeSubURL] = useState("");
  const [nodeGroup, setNodeGroup] = useState("Default");
  const [nodeConfigPreview, setNodeConfigPreview] = useState(null);

  // SSH host & audit state
  const [sshForm, setSshForm] = useState({
    name: "",
    host: "",
    port: 22,
    username: "root",
    auth_type: "password",
    password: "",
    private_key: "",
    proxy_command: "",
    target_region: "US-NY",
  });
  const [activeAuditHost, setActiveAuditHost] = useState(null);
  const [fixPreview, setFixPreview] = useState(null);
  const [terminalHostId, setTerminalHostId] = useState("");

  const refreshAll = useCallback(async () => {
    try {
      const [d, cat, reg, bx, nd, sh] = await Promise.all([
        api("/haizhu/dashboard"),
        api("/haizhu/catalog"),
        api("/haizhu/regions"),
        api("/haizhu/boxes"),
        api("/haizhu/nodes"),
        api("/haizhu/ssh"),
      ]);
      setDash(d);
      setCatalog(cat);
      setRegions(reg.items || []);
      setBoxes(bx.items || []);
      setNodes(nd.items || []);
      setSshHosts(sh.items || []);
      const firstAudited = (sh.items || []).find((x) => x.last_audit);
      if (firstAudited) setActiveAuditHost((prev) => prev || firstAudited);
    } catch (e) {
      setNotice("读取 Haizhu 控制台数据失败: " + e.message);
    }
  }, []);

  useEffect(() => {
    refreshAll();
    const timer = setInterval(() => {
      api("/haizhu/images/jobs").then((r) => {
        setCatalog((prev) => ({ ...prev, jobs: r.items || [] }));
      }).catch(() => {});
    }, 1800);
    return () => clearInterval(timer);
  }, [refreshAll]);

  async function runOp(label, fn) {
    setBusy(true);
    setNotice(`正在执行: ${label} …`);
    try {
      const msg = await fn();
      setNotice(msg || `${label} 已完成`);
      await refreshAll();
    } catch (e) {
      setNotice(`${label} 失败: ${e.message}`);
    } finally {
      setBusy(false);
    }
  }

  const linuxImages = (catalog.items || []).filter((i) => i.family === "linux");
  const winImages = (catalog.items || []).filter((i) => i.family === "windows");
  const selectedImgObj = (catalog.items || []).find((i) => i.id === boxForm.image_id);

  return (
    <div className="hz-studio">
      <section className="hz-hero">
        <div className="hz-hero-lead">
          <img className="hz-hero-logo" src={logo} alt="HaizhuClaudeVM" />
          <div>
            <h2>HaizhuClaudeVM 魔盒管理中心</h2>
            <p className="hz-hero-meta">
              <span>v{dash?.version || "1.0.10bate"}</span>
              <span aria-hidden="true">·</span>
              <span className={dash?.capabilities?.qemu_available ? "hz-meta-ok" : "hz-meta-warn"}>
                {dash?.capabilities?.qemu_available
                  ? `QEMU 就绪 (${dash.capabilities.accel?.toUpperCase()})`
                  : "QEMU 未检测到（配置生成与远程 SSH 模式）"}
              </span>
            </p>
            <p className="hz-hero-desc">
              多国纯净版 Linux 与 Windows 隔离虚拟机、出口 IP 原生语言时区对齐、零泄露网络及 SSH 14 项指纹审计修复。
            </p>
          </div>
        </div>
        <div className="hz-actions">
          <ThemeQuickSwitch />
          <button type="button" className="hz-btn" onClick={refreshAll} disabled={busy}>
            <RefreshCw size={14} /> 刷新状态
          </button>
          {onBack && (
            <button type="button" className="hz-btn primary" onClick={onBack}>
              返回主工作台
            </button>
          )}
        </div>
      </section>

      {notice && (
        <div className="hz-banner" role="status">
          <span>{notice}</span>
          <button type="button" className="hz-btn" onClick={() => setNotice("")}>关闭</button>
        </div>
      )}

      {dash?.stats && (
        <div className="hz-stats">
          <div className="hz-stat-card"><span>隔离 VM 魔盒</span><strong>{dash.stats.running_boxes} / {dash.stats.total_boxes} 运行中</strong></div>
          <div className="hz-stat-card"><span>纯净系统镜像库</span><strong>{dash.stats.catalog_images} 款内置 ({dash.stats.cached_images} 已缓存)</strong></div>
          <div className="hz-stat-card"><span>出口代理节点</span><strong>{dash.stats.online_nodes} / {dash.stats.total_nodes} 在线</strong></div>
          <div className="hz-stat-card"><span>SSH 托管服务器</span><strong>{dash.stats.total_ssh_hosts} 台 (均分 {dash.stats.avg_audit_score})</strong></div>
          <div className="hz-stat-card"><span>国家原生系统预设</span><strong>{dash.stats.region_presets} 个国家/时区</strong></div>
        </div>
      )}

      <nav className="hz-tabs" aria-label="Haizhu 功能切换">
        <button type="button" className={`hz-tab ${tab === "boxes" ? "active" : ""}`} onClick={() => setTab("boxes")}>
          <Box size={15} /> 多国纯净 VM 魔盒 (Linux &amp; Windows)
        </button>
        <button type="button" className={`hz-tab ${tab === "images" ? "active" : ""}`} onClick={() => setTab("images")}>
          <HardDrive size={15} /> 全球系统镜像源与自动拉取
        </button>
        <button type="button" className={`hz-tab ${tab === "nodes" ? "active" : ""}`} onClick={() => setTab("nodes")}>
          <Globe2 size={15} /> 节点导入与出口 GeoIP 策略
        </button>
        <button type="button" className={`hz-tab ${tab === "ssh" ? "active" : ""}`} onClick={() => setTab("ssh")}>
          <Server size={15} /> SSH 服务器 Claude 部署 &amp; 14 项体检一键修复
        </button>
      </nav>

      {/* ==================== TAB 1: VM BOXES ==================== */}
      {tab === "boxes" && (
        <>
          <div className="hz-card">
            <h3><span>新建多国隔离虚拟机沙盒 (真实 QEMU Linux / Windows 双栈)</span></h3>
            <div className="hz-form-grid">
              <div className="hz-field">
                <label>魔盒名称</label>
                <input value={boxForm.name} onChange={(e) => setBoxForm({ ...boxForm, name: e.target.value })} placeholder="例如：Claude-US-Pro-01" />
              </div>
              <div className="hz-field">
                <label>客机操作系统大类</label>
                <select
                  value={boxForm.guest_os}
                  onChange={(e) => {
                    const gos = e.target.value;
                    setBoxForm({
                      ...boxForm,
                      guest_os: gos,
                      image_id: gos === "windows" ? "windows-11-pure-amd64" : "debian-13-amd64",
                      memory_mb: gos === "windows" ? 4096 : 2048,
                      disk_gb: gos === "windows" ? 64 : 20,
                    });
                  }}
                >
                  <option value="linux">Linux 纯净云系统 (NoCloud 自动安装)</option>
                  <option value="windows">Windows 纯净多语言系统 (Autounattend 无人值守 + VirtIO)</option>
                </select>
              </div>
              <div className="hz-field">
                <label>系统版本镜像</label>
                <select
                  value={boxForm.image_id}
                  onChange={(e) => setBoxForm({ ...boxForm, image_id: e.target.value })}
                >
                  {(boxForm.guest_os === "windows" ? winImages : linuxImages).map((img) => (
                    <option key={img.id} value={img.id}>{img.name} (~{img.size_hint_mb}MB)</option>
                  ))}
                  <option value="custom">自定义系统镜像源 (URL 或本地 ISO/QCOW2)</option>
                </select>
              </div>
              {selectedImgObj?.mirrors?.length > 0 && (
                <div className="hz-field">
                  <label>下载镜像源节点</label>
                  <select value={boxForm.image_mirror} onChange={(e) => setBoxForm({ ...boxForm, image_mirror: e.target.value })}>
                    {selectedImgObj.mirrors.map((m) => (
                      <option key={m.code} value={m.code}>[{m.country}] {m.label}</option>
                    ))}
                  </select>
                </div>
              )}
              {boxForm.guest_os === "windows" && (
                <div className="hz-field">
                  <label>Windows 国家/语言原生版本 (SKU)</label>
                  <select value={boxForm.windows_lang_sku} onChange={(e) => setBoxForm({ ...boxForm, windows_lang_sku: e.target.value })}>
                    {(selectedImgObj?.language_skus || [
                      { lang_tag: "en-US", native_label: "English (United States)" },
                      { lang_tag: "en-GB", native_label: "English (United Kingdom)" },
                      { lang_tag: "ja-JP", native_label: "日本語 (日本)" },
                      { lang_tag: "ko-KR", native_label: "한국어 (대한민국)" },
                      { lang_tag: "zh-TW", native_label: "繁體中文 (台灣)" },
                      { lang_tag: "de-DE", native_label: "Deutsch (Deutschland)" },
                      { lang_tag: "fr-FR", native_label: "Français (France)" },
                    ]).map((sku) => (
                      <option key={sku.lang_tag} value={sku.lang_tag}>{sku.lang_tag} — {sku.native_label}</option>
                    ))}
                  </select>
                </div>
              )}
              <div className="hz-field">
                <label>绑定出口代理节点 (决定客机原生语言与出口 IP)</label>
                <select value={boxForm.node_id} onChange={(e) => setBoxForm({ ...boxForm, node_id: e.target.value })}>
                  <option value="">暂不绑定节点 (按手动地区预设)</option>
                  {nodes.map((n) => (
                    <option key={n.id} value={n.id}>
                      {n.name} ({n.protocol}://{n.server}:{n.port}{n.geo?.country_code ? ` · ${n.geo.country_code} ${n.geo.ip}` : ""})
                    </option>
                  ))}
                </select>
              </div>
              <div className="hz-field">
                <label>目标国家原生系统预设 (时区/Locale/键盘/字体)</label>
                <select value={boxForm.region_code} onChange={(e) => setBoxForm({ ...boxForm, region_code: e.target.value })}>
                  {regions.map((r) => (
                    <option key={r.region_code} value={r.region_code}>
                      {r.flag} {r.region_code} · {r.country_name} ({r.timezone} / {r.locale})
                    </option>
                  ))}
                </select>
              </div>
              <div className="hz-field">
                <label>CPU 核数 / 内存 (MB) / 磁盘 (GB)</label>
                <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr 1fr", gap: 6 }}>
                  <input type="number" min={1} max={16} value={boxForm.cpus} onChange={(e) => setBoxForm({ ...boxForm, cpus: Number(e.target.value) })} />
                  <input type="number" min={512} step={512} value={boxForm.memory_mb} onChange={(e) => setBoxForm({ ...boxForm, memory_mb: Number(e.target.value) })} />
                  <input type="number" min={10} max={500} value={boxForm.disk_gb} onChange={(e) => setBoxForm({ ...boxForm, disk_gb: Number(e.target.value) })} />
                </div>
              </div>
            </div>

            {(boxForm.image_id === "custom" || boxForm.guest_os === "windows") && (
              <div className="hz-form-grid">
                <div className="hz-field">
                  <label>自定义系统镜像源 URL (可选，支持任意国家 ISO / QCOW2 / IMG 直链)</label>
                  <input
                    value={boxForm.custom_image_url}
                    onChange={(e) => setBoxForm({ ...boxForm, custom_image_url: e.target.value })}
                    placeholder="https://example.com/Win11_24H2_Japanese_x64.iso 或 cloud.qcow2"
                  />
                </div>
                <div className="hz-field">
                  <label>或服务器本地已下载 ISO / QCOW2 绝对路径 (可选)</label>
                  <input
                    value={boxForm.local_image_path}
                    onChange={(e) => setBoxForm({ ...boxForm, local_image_path: e.target.value })}
                    placeholder="/var/lib/images/custom.iso"
                  />
                </div>
              </div>
            )}

            <div className="hz-actions">
              <label style={{ fontSize: 12.5, display: "inline-flex", alignItems: "center", gap: 6 }}>
                <input type="checkbox" checked={boxForm.preinstall_claude} onChange={(e) => setBoxForm({ ...boxForm, preinstall_claude: e.target.checked })} />
                首次启动自动通过代理预装 Node.js 与 Claude Code CLI
              </label>
              <label style={{ fontSize: 13, display: "inline-flex", alignItems: "center", gap: 6 }}>
                <input type="checkbox" checked={boxForm.fail_closed} onChange={(e) => setBoxForm({ ...boxForm, fail_closed: e.target.checked })} />
                启用 Fail-Closed 断流锁死保护（<code>restrict=on</code>）
              </label>
              <button
                type="button"
                className="hz-btn primary"
                disabled={busy}
                onClick={() => runOp("创建虚拟机魔盒", async () => {
                  await api("/haizhu/boxes", {
                    name: boxForm.name,
                    guest_os: boxForm.guest_os,
                    image_id: boxForm.image_id,
                    image_mirror: boxForm.image_mirror,
                    windows_lang_sku: boxForm.windows_lang_sku,
                    custom_image_url: boxForm.custom_image_url,
                    local_image_path: boxForm.local_image_path,
                    node_id: boxForm.node_id,
                    cpus: boxForm.cpus,
                    memory_mb: boxForm.memory_mb,
                    disk_gb: boxForm.disk_gb,
                    auto_sync_locale: true,
                    preinstall_claude: boxForm.preinstall_claude,
                    locale: { region_code: boxForm.region_code },
                    fingerprint: { fail_closed: boxForm.fail_closed },
                  });
                  return `已创建 ${boxForm.name}，点击「启动真实 VM」即可自动拉取纯净镜像并引导系统`;
                })}
              >
                <Plus size={14} /> 创建独立指纹 VM 魔盒
              </button>
            </div>
          </div>

          <div className="hz-card">
            <h3><span>已创建的 VM 魔盒列表 ({boxes.length})</span></h3>
            {boxes.length === 0 ? (
              <small style={{ color: "var(--muted)" }}>暂无魔盒，请在上方选择系统版本与出口节点后创建。</small>
            ) : (
              <div className="hz-table-wrap">
                <table className="hz-table">
                  <thead>
                    <tr>
                      <th>名称 / 系统</th>
                      <th>出口地区与原生语言</th>
                      <th>硬件指纹</th>
                      <th>运行状态与端口</th>
                      <th>操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    {boxes.map((b) => (
                      <tr key={b.id}>
                        <td>
                          <strong>{b.name}</strong>
                          <div><small>{b.guest_os?.toUpperCase()} · {b.image_id} {b.windows_lang_sku ? `(${b.windows_lang_sku})` : ""}</small></div>
                        </td>
                        <td>
                          <span>{b.locale?.flag} {b.locale?.region_code} · {b.locale?.timezone}</span>
                          <div><small><code>{b.locale?.locale}</code> · 键盘 <code>{b.locale?.keyboard_layout}</code></small></div>
                        </td>
                        <td>
                          <div><small>Host: <code>{b.fingerprint?.hostname}</code></small></div>
                          <div><small>MAC: <code>{b.fingerprint?.mac_address}</code> · {b.cpus}C/{b.memory_mb}MB</small></div>
                        </td>
                        <td>
                          <span className={`hz-badge ${b.status === "running" ? "ok" : b.status === "error" ? "fail" : ""}`}>
                            {b.status} {b.vm_pid ? `(PID ${b.vm_pid} · ${b.accel})` : ""}
                          </span>
                          {b.ssh_port > 0 && <div><small>SSH: <code>127.0.0.1:{b.ssh_port}</code> · VNC: <code>:{b.vnc_port}</code></small></div>}
                          {b.last_error && <div style={{ color: "#f87171" }}><small>{b.last_error}</small></div>}
                        </td>
                        <td>
                          <div className="hz-actions">
                            {b.status !== "running" ? (
                              <button type="button" className="hz-btn primary" disabled={busy} onClick={() => runOp(`启动虚拟机 ${b.name}`, async () => {
                                const r = await api(`/haizhu/boxes/${b.id}/start`, {});
                                return r.message;
                              })}>
                                <Play size={13} /> 启动真实 VM
                              </button>
                            ) : (
                              <>
                                <button type="button" className="hz-btn" disabled={busy} onClick={() => runOp(`停止虚拟机 ${b.name}`, async () => {
                                  const r = await api(`/haizhu/boxes/${b.id}/stop`, {});
                                  return r.message;
                                })}>
                                  <Square size={13} /> 停止
                                </button>
                                <button type="button" className="hz-btn primary" disabled={busy} onClick={() => runOp(`实测 VM 内部环境与零泄露 ${b.name}`, async () => {
                                  const r = await api(`/haizhu/boxes/${b.id}/inspect`, {});
                                  setBoxInspect(r);
                                  return r.ready ? `VM 内部实测完成：直连阻断=${r.inspection.direct_leak_blocked}，代理出口=${r.inspection.proxied_exit_ip || "未配置"}` : r.message;
                                })}>
                                  <ShieldCheck size={13} /> 实测零泄露与出口
                                </button>
                              </>
                            )}
                            <button type="button" className="hz-btn" onClick={async () => {
                              const s = await api(`/haizhu/boxes/${b.id}/serial`);
                              setBoxSerial({ box: b, ...s });
                            }}>
                              <Terminal size={13} /> 串口/无人值守配置
                            </button>
                            <button type="button" className="hz-btn" disabled={busy || !b.node_id} onClick={() => runOp("同步节点出口地区", async () => {
                              await api(`/haizhu/boxes/${b.id}/sync-node-region`, {});
                              return "已按出口节点 GeoIP 同步客机时区、语言与键盘";
                            })}>
                              <RefreshCw size={13} /> 同步地区
                            </button>
                            <button type="button" className="hz-btn" disabled={busy} onClick={() => runOp("克隆魔盒", async () => {
                              await api(`/haizhu/boxes/${b.id}/clone`, {});
                              return "已克隆魔盒并生成全新独立硬件指纹";
                            })}>
                              <Copy size={13} /> 克隆
                            </button>
                            <button type="button" className="hz-btn danger" disabled={busy} onClick={() => runOp("删除魔盒", async () => {
                              await api(`/haizhu/boxes/${b.id}`, undefined, "DELETE");
                              return "已删除魔盒及虚拟磁盘";
                            })}>
                              <Trash2 size={13} />
                            </button>
                          </div>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>

          {boxInspect && (
            <div className="hz-card">
              <h3>
                <span>QEMU 客机内部实机探针报告 ({boxInspect.inspection?.box_id})</span>
                <button type="button" className="hz-btn" onClick={() => setBoxInspect(null)}>关闭</button>
              </h3>
              <pre className="hz-code">{JSON.stringify(boxInspect, null, 2)}</pre>
            </div>
          )}

          {boxSerial && (
            <div className="hz-card">
              <h3>
                <span>{boxSerial.box.name} — QEMU 启动参数 / 串口控制台 / Autounattend.xml</span>
                <button type="button" className="hz-btn" onClick={() => setBoxSerial(null)}>关闭</button>
              </h3>
              {boxSerial.qemu_cmdline && (
                <>
                  <small>QEMU 零泄露命令行 (`restrict=on` + `guestfwd=tcp:10.0.2.100:1080`)：</small>
                  <pre className="hz-code">{boxSerial.qemu_cmdline}</pre>
                </>
              )}
              {boxSerial.serial && (
                <>
                  <small>实时串口引导日志 (`serial.log`)：</small>
                  <pre className="hz-code">{boxSerial.serial}</pre>
                </>
              )}
              {boxSerial.autounattend_xml && (
                <>
                  <small>Windows 多国语言无人值守应答文件 (`Autounattend.xml`)：</small>
                  <pre className="hz-code">{boxSerial.autounattend_xml}</pre>
                </>
              )}
            </div>
          )}
        </>
      )}

      {/* ==================== TAB 2: OS IMAGE HUB ==================== */}
      {tab === "images" && (
        <>
          {catalog.jobs?.length > 0 && (
            <div className="hz-card">
              <h3><span>实时镜像下载与 SHA256/SHA512 校验队列 ({catalog.jobs.length})</span></h3>
              <div className="hz-table-wrap">
                <table className="hz-table">
                  <thead>
                    <tr>
                      <th>镜像标识</th>
                      <th>状态</th>
                      <th>下载进度</th>
                      <th>速率</th>
                      <th>本地缓存路径 / 校验摘要</th>
                    </tr>
                  </thead>
                  <tbody>
                    {catalog.jobs.map((j) => (
                      <tr key={j.key}>
                        <td><strong>{j.name || j.key}</strong></td>
                        <td>
                          <span className={`hz-badge ${j.state === "ready" ? "ok" : j.state === "error" ? "fail" : "warn"}`}>
                            {j.state}
                          </span>
                        </td>
                        <td style={{ minWidth: 180 }}>
                          <div>{(j.received_bytes / 1048576).toFixed(1)} MiB {j.total_bytes > 0 ? `/ ${(j.total_bytes / 1048576).toFixed(1)} MiB (${j.percent.toFixed(1)}%)` : ""}</div>
                          <div className="hz-progress"><i style={{ width: `${Math.min(100, j.percent || 0)}%` }} /></div>
                        </td>
                        <td>{j.speed_mbps ? `${j.speed_mbps.toFixed(2)} MB/s` : "-"}</td>
                        <td>
                          <div><small><code>{j.local_path}</code></small></div>
                          {j.sha256 && <div><small>SHA256: <code>{j.sha256.slice(0, 24)}…</code></small></div>}
                          {j.error && <div style={{ color: "#f87171" }}><small>{j.error}</small></div>}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          )}

          <div className="hz-card">
            <h3><span>内置全球纯净版 Linux &amp; 多国语言 Windows 官方镜像源目录</span></h3>
            <div className="hz-table-wrap">
              <table className="hz-table">
                <thead>
                  <tr>
                    <th>系统版本</th>
                    <th>格式 / 体积</th>
                    <th>镜像源选择</th>
                    <th>多语言 SKU (Windows)</th>
                    <th>说明与自动拉取</th>
                  </tr>
                </thead>
                <tbody>
                  {[...(catalog.items || []), ...(catalog.virtio_win ? [catalog.virtio_win] : [])].map((img) => (
                    <tr key={img.id}>
                      <td>
                        <strong>{img.name}</strong>
                        <div><small><code>{img.id}</code> · v{img.version}</small></div>
                      </td>
                      <td>
                        <span className="hz-badge">{img.family} / {img.format}</span>
                        <div><small>~{img.size_hint_mb} MB</small></div>
                      </td>
                      <td>
                        {img.mirrors?.length > 0 ? (
                          <select
                            value={selectedMirror[img.id] || img.mirrors[0].code}
                            onChange={(e) => setSelectedMirror({ ...selectedMirror, [img.id]: e.target.value })}
                          >
                            {img.mirrors.map((m) => (
                              <option key={m.code} value={m.code}>[{m.country}] {m.label}</option>
                            ))}
                          </select>
                        ) : "-"}
                      </td>
                      <td>
                        {img.language_skus?.length > 0 ? (
                          <select
                            value={selectedWinSKU[img.id] || img.language_skus[0].lang_tag}
                            onChange={(e) => setSelectedWinSKU({ ...selectedWinSKU, [img.id]: e.target.value })}
                          >
                            {img.language_skus.map((s) => (
                              <option key={s.lang_tag} value={s.lang_tag}>{s.lang_tag} ({s.native_label})</option>
                            ))}
                          </select>
                        ) : <small>Cloud-Init 全语言动态注入</small>}
                      </td>
                      <td>
                        <div style={{ marginBottom: 6 }}><small>{img.summary}</small></div>
                        <button
                          type="button"
                          className="hz-btn primary"
                          disabled={busy}
                          onClick={() => runOp(`拉取镜像 ${img.name}`, async () => {
                            await api("/haizhu/images/pull", {
                              image_id: img.id,
                              mirror: selectedMirror[img.id] || "",
                              windows_lang_sku: selectedWinSKU[img.id] || "",
                            });
                            return `已加入后台高速断点续传队列：${img.name}`;
                          })}
                        >
                          <Download size={13} /> 自动拉取下载
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>

          <div className="hz-card">
            <h3><span>自定义系统镜像源下载 / 本地镜像导入 (支持任意 ISO / QCOW2 / RAW)</span></h3>
            <div className="hz-form-grid">
              <div className="hz-field">
                <label>自定义镜像标识 ID</label>
                <input value={customPull.image_id} onChange={(e) => setCustomPull({ ...customPull, image_id: e.target.value })} placeholder="win11-ja-jp-custom" />
              </div>
              <div className="hz-field">
                <label>显示名称</label>
                <input value={customPull.custom_name} onChange={(e) => setCustomPull({ ...customPull, custom_name: e.target.value })} placeholder="Windows 11 24H2 日本語純浄版" />
              </div>
              <div className="hz-field">
                <label>镜像格式</label>
                <select value={customPull.format} onChange={(e) => setCustomPull({ ...customPull, format: e.target.value })}>
                  <option value="qcow2">QCOW2 虚拟磁盘</option>
                  <option value="iso">ISO 光盘安装镜像</option>
                  <option value="raw">RAW 原始磁盘镜像</option>
                </select>
              </div>
              <div className="hz-field">
                <label>远程 HTTPS/HTTP 下载直链</label>
                <input value={customPull.custom_url} onChange={(e) => setCustomPull({ ...customPull, custom_url: e.target.value })} placeholder="https://..." />
              </div>
              <div className="hz-field">
                <label>或服务器本地文件路径</label>
                <input value={customPull.local_path} onChange={(e) => setCustomPull({ ...customPull, local_path: e.target.value })} placeholder="/root/images/os.iso" />
              </div>
              <div className="hz-field">
                <label>期望校验值 (可选 sha256:... 或 sha512:...)</label>
                <input value={customPull.digest} onChange={(e) => setCustomPull({ ...customPull, digest: e.target.value })} placeholder="sha256:..." />
              </div>
            </div>
            <div className="hz-actions">
              <button
                type="button"
                className="hz-btn primary"
                disabled={busy}
                onClick={() => runOp("拉取自定义系统镜像", async () => {
                  await api("/haizhu/images/pull", customPull);
                  return "自定义系统镜像任务已启动";
                })}
              >
                <Download size={14} /> 开始拉取 / 校验导入
              </button>
            </div>
          </div>
        </>
      )}

      {/* ==================== TAB 3: PROXY NODES ==================== */}
      {tab === "nodes" && (
        <>
          <div className="hz-card">
            <h3><span>导入多协议出口代理节点 (VLESS / VMess / Trojan / SS / HY2 / TUIC / SOCKS5 / HTTP / WireGuard / Clash / sing-box)</span></h3>
            <div className="hz-form-grid">
              <div className="hz-field">
                <label>节点分组</label>
                <input value={nodeGroup} onChange={(e) => setNodeGroup(e.target.value)} />
              </div>
              <div className="hz-field" style={{ gridColumn: "span 2" }}>
                <label>机场/自建订阅链接 URL (可选)</label>
                <input value={nodeSubURL} onChange={(e) => setNodeSubURL(e.target.value)} placeholder="https://example.com/api/v1/client/subscribe?token=..." />
              </div>
            </div>
            <div className="hz-field">
              <label>或粘贴分享链接 / Base64 / Clash YAML / sing-box JSON (每行一条支持批量导入)</label>
              <textarea
                rows={4}
                value={nodeImportText}
                onChange={(e) => setNodeImportText(e.target.value)}
                placeholder={"vless://uuid@ip:443?security=reality&sni=www.microsoft.com&pbk=...#US-Residential\nsocks5://user:pass@127.0.0.1:1080#Local-Tunnel"}
              />
            </div>
            <div className="hz-actions">
              <button
                type="button"
                className="hz-btn primary"
                disabled={busy}
                onClick={() => runOp("导入代理节点", async () => {
                  const res = await api("/haizhu/nodes/import", {
                    content: nodeImportText,
                    subscription_url: nodeSubURL,
                    group: nodeGroup,
                  });
                  setNodeImportText("");
                  return `成功导入 ${res.imported} 个节点 (格式: ${res.format})`;
                })}
              >
                <Plus size={14} /> 解析并导入节点
              </button>
              <button
                type="button"
                className="hz-btn"
                disabled={busy || nodes.length === 0}
                onClick={() => runOp("批量探测全部节点出口 GeoIP", async () => {
                  const res = await api("/haizhu/nodes/probe-all", {});
                  return `已完成 ${res.results?.length || 0} 个节点的真实出口 IP 与国家归属检测`;
                })}
              >
                <Activity size={14} /> 一键实测全部节点出口 IP
              </button>
            </div>
          </div>

          <div className="hz-card">
            <h3><span>已导入节点池 ({nodes.length})</span></h3>
            <div className="hz-table-wrap">
              <table className="hz-table">
                <thead>
                  <tr>
                    <th>节点名称</th>
                    <th>协议与入口</th>
                    <th>实测出口 IP / 国家 / 时区</th>
                    <th>IP 属性与策略</th>
                    <th>延迟</th>
                    <th>操作</th>
                  </tr>
                </thead>
                <tbody>
                  {nodes.map((n) => (
                    <tr key={n.id}>
                      <td><strong>{n.name}</strong><div><small>{n.group}</small></div></td>
                      <td><code>{n.protocol}://{n.server}:{n.port}</code></td>
                      <td>
                        {n.geo?.ip ? (
                          <>
                            <strong>{n.geo.ip}</strong> ({n.geo.country_code} · {n.geo.city || n.geo.country_name})
                            <div><small>{n.geo.timezone} · {n.geo.isp || n.geo.org}</small></div>
                          </>
                        ) : <small style={{ color: "var(--muted)" }}>待检测 (预估 {n.hint_region || "-"})</small>}
                      </td>
                      <td>
                        <span className={`hz-badge ${n.status === "online" ? "ok" : n.status === "blocked" ? "fail" : "warn"}`}>
                          {n.status} {n.geo?.ip_type ? `· ${n.geo.ip_type}` : ""}
                        </span>
                      </td>
                      <td>{n.latency_ms > 0 ? `${n.latency_ms} ms` : "-"}</td>
                      <td>
                        <div className="hz-actions">
                          <button type="button" className="hz-btn" disabled={busy} onClick={() => runOp(`检测节点 ${n.name}`, async () => {
                            const r = await api(`/haizhu/nodes/${n.id}/probe`, {});
                            return r.probe?.message;
                          })}>实测出口</button>
                          <button type="button" className="hz-btn" onClick={async () => {
                            const c = await api(`/haizhu/nodes/${n.id}/config`);
                            setNodeConfigPreview({ node: n, ...c });
                          }}>防漏配置</button>
                          <button type="button" className="hz-btn danger" disabled={busy} onClick={() => runOp("删除节点", async () => {
                            await api(`/haizhu/nodes/${n.id}`, undefined, "DELETE");
                            return "节点已删除";
                          })}><Trash2 size={13} /></button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>

          {nodeConfigPreview && (
            <div className="hz-card">
              <h3>
                <span>{nodeConfigPreview.node.name} — 自动生成的零泄露 Mihomo / sing-box / nftables 配置</span>
                <button type="button" className="hz-btn" onClick={() => setNodeConfigPreview(null)}>关闭</button>
              </h3>
              <div className="hz-grid-2">
                <div><small>Mihomo YAML:</small><pre className="hz-code">{nodeConfigPreview.mihomo_yaml}</pre></div>
                <div><small>nftables Fail-Closed 防火墙:</small><pre className="hz-code">{nodeConfigPreview.nftables}</pre></div>
              </div>
            </div>
          )}
        </>
      )}

      {/* ==================== TAB 4: SSH AUDIT & REMEDIATION ==================== */}
      {tab === "ssh" && (
        <>
          <div className="hz-card">
            <h3><span>导入自有 SSH 远程服务器 (支持密码 / 私钥 / Cloudflare Tunnel ProxyCommand)</span></h3>
            <div className="hz-form-grid">
              <div className="hz-field">
                <label>服务器备注名</label>
                <input value={sshForm.name} onChange={(e) => setSshForm({ ...sshForm, name: e.target.value })} placeholder="Tokyo-VPS-01" />
              </div>
              <div className="hz-field">
                <label>主机地址 (IP 或域名)</label>
                <input value={sshForm.host} onChange={(e) => setSshForm({ ...sshForm, host: e.target.value })} placeholder="203.0.113.10 或 ssh.example.com" />
              </div>
              <div className="hz-field">
                <label>端口 / 用户名</label>
                <div style={{ display: "grid", gridTemplateColumns: "90px 1fr", gap: 6 }}>
                  <input type="number" value={sshForm.port} onChange={(e) => setSshForm({ ...sshForm, port: Number(e.target.value) })} />
                  <input value={sshForm.username} onChange={(e) => setSshForm({ ...sshForm, username: e.target.value })} />
                </div>
              </div>
              <div className="hz-field">
                <label>认证方式</label>
                <select value={sshForm.auth_type} onChange={(e) => setSshForm({ ...sshForm, auth_type: e.target.value })}>
                  <option value="password">SSH 密码认证</option>
                  <option value="key">PEM / Ed25519 私钥认证</option>
                </select>
              </div>
              {sshForm.auth_type === "password" ? (
                <div className="hz-field">
                  <label>SSH 密码 (AES-256-GCM 加密存储)</label>
                  <input type="password" value={sshForm.password} onChange={(e) => setSshForm({ ...sshForm, password: e.target.value })} />
                </div>
              ) : (
                <div className="hz-field">
                  <label>SSH 私钥内容</label>
                  <textarea rows={2} value={sshForm.private_key} onChange={(e) => setSshForm({ ...sshForm, private_key: e.target.value })} placeholder="-----BEGIN OPENSSH PRIVATE KEY-----" />
                </div>
              )}
              <div className="hz-field">
                <label>目标对齐地区预设 (留空则自动跟随服务器出口 IP 国家)</label>
                <select value={sshForm.target_region} onChange={(e) => setSshForm({ ...sshForm, target_region: e.target.value })}>
                  <option value="">自动探测服务器出口 IP 所在国家</option>
                  {regions.map((r) => (
                    <option key={r.region_code} value={r.region_code}>{r.flag} {r.region_code} · {r.timezone}</option>
                  ))}
                </select>
              </div>
              <div className="hz-field" style={{ gridColumn: "1 / -1" }}>
                <label>ProxyCommand 隧道命令 (可选，如 `cloudflared access ssh --hostname %h`)</label>
                <input value={sshForm.proxy_command} onChange={(e) => setSshForm({ ...sshForm, proxy_command: e.target.value })} placeholder="可选：通过本地代理或 Cloudflare Access 隧道连接" />
              </div>
            </div>
            <div className="hz-actions">
              <button
                type="button"
                className="hz-btn primary"
                disabled={busy}
                onClick={() => runOp("导入 SSH 服务器", async () => {
                  await api("/haizhu/ssh", sshForm);
                  setSshForm({ ...sshForm, name: "", host: "", password: "" });
                  return "SSH 服务器已加密保存";
                })}
              >
                <Plus size={14} /> 添加 SSH 服务器
              </button>
              <button
                type="button"
                className="hz-btn"
                disabled={busy}
                onClick={() => runOp("从本机 ~/.ssh/config 导入", async () => {
                  const r = await api("/haizhu/ssh/import-config", { from_local_config: true, read_identity_files: true });
                  return `成功从 ~/.ssh/config 导入 ${r.imported} 台主机`;
                })}
              >
                读取本机 ~/.ssh/config
              </button>
              <button
                type="button"
                className="hz-btn"
                disabled={busy}
                onClick={() => runOp("运行当前宿主机 14 项环境体检", async () => {
                  const rep = await api("/haizhu/audit/local", {});
                  setActiveAuditHost({ name: "当前运行宿主机 (Localhost)", isLocal: true, last_audit: rep });
                  return `当前宿主机体检得分：${rep.score}/100 (${rep.grade})`;
                })}
              >
                <ShieldAlert size={14} /> 检测当前宿主机一致性
              </button>
            </div>
          </div>

          {terminalHostId && (
            <SSHWebTerminal hostId={terminalHostId} onClose={() => setTerminalHostId("")} />
          )}

          <div className="hz-card">
            <h3><span>托管 SSH 服务器列表 ({sshHosts.length})</span></h3>
            {sshHosts.length === 0 ? (
              <small style={{ color: "var(--muted)" }}>尚未导入远程服务器。</small>
            ) : (
              <div className="hz-table-wrap">
                <table className="hz-table">
                  <thead>
                    <tr>
                      <th>服务器</th>
                      <th>系统与 Claude Code 版本</th>
                      <th>14 项一致性体检评分</th>
                      <th>操作 (连接 / 安装 Claude / 14 项体检 / 一键修复)</th>
                    </tr>
                  </thead>
                  <tbody>
                    {sshHosts.map((h) => (
                      <tr key={h.id}>
                        <td>
                          <strong>{h.name}</strong>
                          <div><small><code>{h.username}@{h.host}:{h.port}</code></small></div>
                        </td>
                        <td>
                          <div>{h.os_info || <small style={{ color: "var(--muted)" }}>未连接探测</small>}</div>
                          {h.claude_version && <div><small>Claude: <code>{h.claude_version}</code> · Node: <code>{h.node_version}</code></small></div>}
                        </td>
                        <td>
                          {h.last_audit ? (
                            <span className={`hz-badge ${h.last_audit.score >= 85 ? "ok" : h.last_audit.score >= 60 ? "warn" : "fail"}`}>
                              {h.last_audit.score}/100 ({h.last_audit.grade}) · 目标 {h.last_audit.target_region}
                            </span>
                          ) : <small style={{ color: "var(--muted)" }}>尚未体检</small>}
                        </td>
                        <td>
                          <div className="hz-actions">
                            <button type="button" className="hz-btn" disabled={busy} onClick={() => runOp(`测试连接 ${h.name}`, async () => {
                              const r = await api(`/haizhu/ssh/${h.id}/test`, {});
                              return `连接成功：${r.status?.os_pretty || "OK"}`;
                            })}>测试连接</button>
                            <button type="button" className="hz-btn primary" disabled={busy} onClick={() => runOp(`运行 14 项一致性体检 ${h.name}`, async () => {
                              const rep = await api(`/haizhu/ssh/${h.id}/audit`, { target_region: h.target_region });
                              setActiveAuditHost({ ...h, last_audit: rep });
                              return `${h.name} 体检完成：${rep.score}/100 (${rep.grade})`;
                            })}>
                              <ShieldCheck size={13} /> 14 项深度体检
                            </button>
                            {h.last_audit && (
                              <button type="button" className="hz-btn" onClick={() => { setActiveAuditHost(h); setFixPreview(null); }}>
                                查看报告
                              </button>
                            )}
                            <button type="button" className="hz-btn" disabled={busy} onClick={() => runOp(`远端安装 Claude Code (${h.name})`, async () => {
                              const r = await api(`/haizhu/ssh/${h.id}/claude/install`, { method: "npm" });
                              return `Claude Code 安装完成：${r.status?.claude_version || "已执行"}`;
                            })}>
                              <Cpu size={13} /> 一键安装 Claude
                            </button>
                            <button type="button" className="hz-btn" onClick={() => setTerminalHostId(h.id)}>
                              <Terminal size={13} /> Web 终端
                            </button>
                            <button type="button" className="hz-btn danger" disabled={busy} onClick={() => runOp("移除服务器", async () => {
                              await api(`/haizhu/ssh/${h.id}`, undefined, "DELETE");
                              return "已移除";
                            })}><Trash2 size={13} /></button>
                          </div>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>

          {activeAuditHost?.last_audit && (
            <div className="hz-card">
              <h3>
                <span>
                  {activeAuditHost.name} — 14 项指纹与环境一致性报告 (得分 {activeAuditHost.last_audit.score}/100 · 等级 {activeAuditHost.last_audit.grade} · 对齐地区 {activeAuditHost.last_audit.target_region})
                </span>
                <div className="hz-actions">
                  {!activeAuditHost.isLocal && (
                    <>
                      <button
                        type="button"
                        className="hz-btn"
                        disabled={busy}
                        onClick={async () => {
                          const fixable = (activeAuditHost.last_audit.checks || [])
                            .filter((i) => (i.status === "fail" || i.status === "warn") && i.fix_id)
                            .map((i) => i.fix_id);
                          const plan = await api(`/haizhu/ssh/${activeAuditHost.id}/fix/plan`, {
                            items: fixable,
                            target_region: activeAuditHost.last_audit.target_region,
                          });
                          setFixPreview(plan);
                        }}
                      >
                        预览 Dry-Run 修复脚本
                      </button>
                      <button
                        type="button"
                        className="hz-btn primary"
                        disabled={busy}
                        onClick={() => runOp(`一键快照备份并对齐修复 ${activeAuditHost.name}`, async () => {
                          const fixable = (activeAuditHost.last_audit.checks || [])
                            .filter((i) => (i.status === "fail" || i.status === "warn") && i.fix_id)
                            .map((i) => i.fix_id);
                          if (fixable.length === 0) return "所有可自动修复项均已达标，无需更改";
                          const res = await api(`/haizhu/ssh/${activeAuditHost.id}/fix/apply`, {
                            items: fixable,
                            target_region: activeAuditHost.last_audit.target_region,
                          });
                          if (res.after_audit) {
                            setActiveAuditHost((prev) => ({ ...prev, last_audit: res.after_audit }));
                          }
                          return `一键修复完成 (快照 ${res.snapshot_id})：评分 ${res.before_score} → ${res.after_score}`;
                        })}
                      >
                        <Wrench size={13} /> 一键对齐修复全部不一致项 (自动创建回滚快照)
                      </button>
                    </>
                  )}
                  <button type="button" className="hz-btn" onClick={() => { setActiveAuditHost(null); setFixPreview(null); }}>关闭报告</button>
                </div>
              </h3>

              <div className="hz-table-wrap">
                <table className="hz-table">
                  <thead>
                    <tr>
                      <th>检测项</th>
                      <th>状态</th>
                      <th>当前检测值</th>
                      <th>期望对齐值</th>
                      <th>详情与修复建议</th>
                    </tr>
                  </thead>
                  <tbody>
                    {(activeAuditHost.last_audit.checks || []).map((item) => (
                      <tr key={item.id}>
                        <td><strong>{item.title}</strong><div><small>{item.category}</small></div></td>
                        <td>
                          <span className={`hz-badge ${item.status === "pass" ? "ok" : item.status === "fail" ? "fail" : "warn"}`}>
                            {item.status === "pass" ? <CheckCircle2 size={11} /> : null} {item.status.toUpperCase()}
                          </span>
                        </td>
                        <td><code>{item.current || "-"}</code></td>
                        <td><code>{item.expected || "-"}</code></td>
                        <td><small>{item.detail}</small></td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              {activeAuditHost.snapshots?.length > 0 && (
                <div>
                  <strong>历史备份快照 (支持一键无损回滚)：</strong>
                  <div className="hz-actions" style={{ marginTop: 6 }}>
                    {activeAuditHost.snapshots.map((snap) => (
                      <button
                        key={snap.snapshot_id}
                        type="button"
                        className="hz-btn"
                        disabled={busy || snap.rolled_back}
                        onClick={() => runOp(`回滚快照 ${snap.snapshot_id}`, async () => {
                          const r = await api(`/haizhu/ssh/${activeAuditHost.id}/fix/rollback`, { snapshot_id: snap.snapshot_id });
                          if (r.after_audit) setActiveAuditHost((prev) => ({ ...prev, last_audit: r.after_audit }));
                          return `快照 ${snap.snapshot_id} 已成功回滚恢复`;
                        })}
                      >
                        <RotateCcw size={12} /> 回滚 {snap.snapshot_id} ({snap.before_score}→{snap.after_score})
                      </button>
                    ))}
                  </div>
                </div>
              )}

              {(fixPreview?.full_script || fixPreview?.script) && (
                <div>
                  <small>Dry-Run 修复脚本预览 (`{fixPreview.region_code || fixPreview.target_region}`)：</small>
                  <pre className="hz-code">{fixPreview.full_script || fixPreview.script}</pre>
                </div>
              )}
            </div>
          )}
        </>
      )}
    </div>
  );
}
