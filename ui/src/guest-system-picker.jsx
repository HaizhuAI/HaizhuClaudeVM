import React, { useEffect, useState } from "react";
import { api } from "./api";
import "./guest-system-picker.css";
import { useTranslation } from "./interface-language.mjs";

const SUPPORTED_LINUX_SYSTEMS = [
  { id: "debian-13", label: "Debian 13 (Trixie) Pure Cloud — 官方推荐", desc: "轻量纯净、APT 镜像最快、完整预装桌面与浏览器隔离" },
  { id: "debian-12", label: "Debian 12 (Bookworm) LTS Cloud", desc: "长期稳定版，企业生产兼容度极高" },
  { id: "ubuntu-24.04", label: "Ubuntu 24.04 LTS (Noble) Cloud", desc: "Canonical 官方纯净云镜像，现代工具链" },
  { id: "ubuntu-22.04", label: "Ubuntu 22.04 LTS (Jammy) Cloud", desc: "经典 LTS 版本，广泛兼容各类依赖" },
  { id: "fedora-42", label: "Fedora 42 Cloud Base", desc: "最新内核与开发工具链" },
  { id: "rocky-9", label: "Rocky Linux 9.5 Cloud", desc: "RHEL 9 兼容企业级纯净版" },
  { id: "archlinux", label: "Arch Linux Cloud", desc: "滚动更新极简纯净镜像" },
  { id: "alpine-3.21", label: "Alpine Linux 3.21 (~65MB 极速版)", desc: "超轻量秒级拉取，适合低配云主机快速验证" },
];

const names = {
  "debian-12": "Debian 12",
  "debian-13": "Debian 13",
  "ubuntu-22.04": "Ubuntu 22.04",
  "ubuntu-24.04": "Ubuntu 24.04",
  "fedora-42": "Fedora 42",
  "rocky-9": "Rocky Linux 9",
  archlinux: "Arch Linux",
  "alpine-3.21": "Alpine Linux 3.21",
  macos: "macOS",
  "windows-11": "Windows 11",
};

const defaultChoice = { guest_system: "debian-13" };

export function GuestSystemPicker({ system, onChange, onReselect, onOpenStudio, preserveOnUnmount = false }) {
  const tr = useTranslation();
  const [view, setView] = useState(null);
  const [error, setError] = useState("");
  const [attempt, retry] = useState(0);

  useEffect(() => {
    let active = true;
    setError("");
    api("/environment/guest-systems").then((next) => {
      if (!active) return;
      setView(next);
      if (next.pending) {
        onChange({ guest_system: next.pending.system, pending: true, resumable: Boolean(next.available) });
      } else if (next.fresh) {
        onChange((prev) => prev?.guest_system ? prev : defaultChoice);
      } else {
        onChange(null);
      }
    }).catch((e) => {
      if (!active) return;
      if (e.status === 403 || e.status === 404) onChange(defaultChoice);
      else setError(e.message);
    });
    return () => { active = false; if (!preserveOnUnmount) onChange(undefined); };
  }, [onChange, attempt, preserveOnUnmount]);

  if (!view) {
    return error ? (
      <div className="guest-system-picker">
        <span role="alert">{tr(error)}</span>
        <button type="button" onClick={() => retry((n) => n + 1)}>{tr("重新检查安装状态")}</button>
      </div>
    ) : null;
  }

  if (view.pending) {
    return (
      <div className="guest-system-picker">
        <span>{tr("原安装选择")}</span>
        <strong>{names[view.pending.system] || view.pending.system}</strong>
        {view.available && <small className="guest-install-fields">{tr("此环境保留着已选择的系统镜像，可以继续原安装。")}</small>}
        {view.reason && <small className="guest-install-fields">{view.reason}</small>}
        {view.reselect && (
          <button type="button" className="guest-install-fields" onClick={async () => {
            try {
              await api("/environment/guest-systems", { id: view.pending.id }, "DELETE");
              const next = await api("/environment/guest-systems");
              setView(next);
              onChange(next.fresh ? defaultChoice : null);
              onReselect?.();
            } catch (e) { setError(e.message); }
          }}>{tr("撤销原安装选择，重新选择纯净系统")}</button>
        )}
        {error && <p role="alert" className="guest-install-fields">{tr(error)}</p>}
      </div>
    );
  }

  if (!view.fresh) return null;

  const selected = system?.guest_system || "debian-13";
  return (
    <div className="guest-system-picker haizhu-system-picker">
      <div className="guest-install-fields">
        <div className="haizhu-picker-header">
          <div>
            <strong>选择主环境纯净版客机系统</strong>
            <small>支持多发行版官方纯净 Cloud 镜像自动拉取校验；如需多开独立指纹 Linux / 多国语言 Windows 11 虚拟机或管理远程 SSH 服务器，可随时进入多国 VM 魔盒中心。</small>
          </div>
          {onOpenStudio && (
            <button type="button" className="primary haizhu-studio-jump" onClick={onOpenStudio}>
              打开多国 VM 魔盒 &amp; Windows / SSH 中心
            </button>
          )}
        </div>
        <select
          className="haizhu-system-select"
          value={selected}
          onChange={(e) => onChange({ guest_system: e.target.value })}
          aria-label="选择客机操作系统版本"
        >
          {SUPPORTED_LINUX_SYSTEMS.map((item) => (
            <option key={item.id} value={item.id}>{item.label}</option>
          ))}
        </select>
        <small>
          {SUPPORTED_LINUX_SYSTEMS.find((x) => x.id === selected)?.desc || ""}
        </small>
      </div>
    </div>
  );
}

const ALLOWED_SYSTEM_SET = new Set(SUPPORTED_LINUX_SYSTEMS.map((x) => x.id));

export function validGuestChoice(value) {
  if (!value) return true;
  return value.pending ? Boolean(value.resumable) : ALLOWED_SYSTEM_SET.has(value.guest_system);
}
