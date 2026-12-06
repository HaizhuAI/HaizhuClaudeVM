import React from "react";
import { Contrast, Moon, Sun } from "lucide-react";
import { useAppearance } from "./appearance";
import { applyThemePreset } from "./appearance-state.mjs";

const MODES = [
  { id: "pure", label: "纯白", title: "纯白极简主题 (#FFFFFF 全纯白背景)", Icon: Contrast },
  { id: "light", label: "浅色", title: "ChatGPT 浅色主题 (#FFFFFF 画布 + #F9F9F9 侧栏)", Icon: Sun },
  { id: "dark", label: "深色", title: "ChatGPT 深色主题 (#212121 画布 + #171717 侧栏)", Icon: Moon },
];

export function activeQuickTheme(variant, lightPreset) {
  if (variant === "dark") return "dark";
  return lightPreset === "pure-white" ? "pure" : "light";
}

export function ThemeQuickSwitch({ iconOnly = false }) {
  const ctx = useAppearance();
  if (!ctx) return null;
  const { appearance, variant, update } = ctx;
  const current = activeQuickTheme(variant, appearance.lightTheme?.preset);

  const select = (modeId) => {
    if (modeId === "dark") {
      update((prev) => ({
        ...prev,
        mode: "dark",
        darkTheme: applyThemePreset(prev.darkTheme, "dark", "chatgpt"),
      }));
    } else if (modeId === "pure") {
      update((prev) => ({
        ...prev,
        mode: "light",
        lightTheme: applyThemePreset(prev.lightTheme, "light", "pure-white"),
      }));
    } else {
      update((prev) => ({
        ...prev,
        mode: "light",
        lightTheme: applyThemePreset(prev.lightTheme, "light", "chatgpt"),
      }));
    }
  };

  if (iconOnly) {
    const order = ["light", "pure", "dark"];
    const nextId = order[(order.indexOf(current) + 1) % order.length];
    const currentMeta = MODES.find((m) => m.id === current) || MODES[1];
    const nextMeta = MODES.find((m) => m.id === nextId) || MODES[2];
    const CurrentIcon = currentMeta.Icon;
    return (
      <button
        type="button"
        className="icon-button theme-cycle-button"
        aria-label={`当前${currentMeta.label}主题，点击切换为${nextMeta.label}`}
        title={`主题：${currentMeta.label}（点击切换为${nextMeta.label}）`}
        onClick={() => select(nextId)}
      >
        <CurrentIcon size={16} />
      </button>
    );
  }

  return (
    <div className="hz-theme-switch" role="group" aria-label="界面主题切换">
      {MODES.map(({ id, label, title, Icon }) => {
        const active = current === id;
        return (
          <button
            key={id}
            type="button"
            className={active ? "is-active" : undefined}
            aria-pressed={active}
            title={title}
            onClick={() => select(id)}
          >
            <Icon size={13} aria-hidden="true" />
            <span>{label}</span>
          </button>
        );
      })}
    </div>
  );
}
