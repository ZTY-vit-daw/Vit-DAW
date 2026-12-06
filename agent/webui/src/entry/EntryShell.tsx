/*
 * SHELL-ENTRY-RAIL-1（417）：入口壳层 EntryShell——窗口级常驻左栏 + 右主区。
 *
 * 结构（卡片 §1）：
 *   左栏 aside[data-entry-rail]（280px，可收起 180ms）
 *   ├─ 左栏头：Vit 品牌 + 当前面标题（启动页=工程列表 / 工程面=对话流）
 *   │          + 收起/展开按钮（复用 WindowPresentation sidebarOpen/setSidebarOpen）
 *   │          + NativeFocusHint
 *   └─ 左栏体 div[data-entry-rail-slot]：门户容器，内容由当前面 createPortal 注入
 *   右主区 div[data-entry-main]：App 原有两个 hidden surface div（launcher/project）原样放入
 *
 * 不变量：
 * - 收展状态跨 surface 保持（sidebarOpen 挂在 WindowPresentationProvider，不随 branch 卸载）；
 * - surface 切换只换左栏/主区内容，**同一条 data-entry-rail 节点不重建**（卡片 §5）；
 * - fixture/gallery 不渲染 EntryShell → 无 rail context → 消费方保持原内嵌行为。
 *
 * 收起后的展开入口：左栏宽 0（窗口级不占位）时左栏头被裁切，主区左缘保留浮动
 * 展开把手（data-entry-rail-expand），鼠标/键盘仍可展开——不把左栏做成不可逆收起。
 *
 * CONV-RAIL-1（418，B2a）增补：
 * - 左栏 footer（data-entry-rail-foot）固定常驻、跨 surface 不重建：设置按钮
 *   （App 回调打开既有 settings dialog）+ 预留头像槽；不随左栏体列表内容变化。
 * - 收展状态写 localStorage（vit_entry_rail_collapsed），挂载时恢复——DSH 习惯的
 *   重载记忆；收展唯一状态源仍是 WindowPresentation.sidebarOpen（本文件只在挂载
 *   时用它恢复初始值，不改 windowPresentation 协议）。
 */

import { useEffect, useId, useMemo, useRef, useState, type CSSProperties, type KeyboardEvent as ReactKeyboardEvent, type PointerEvent as ReactPointerEvent, type ReactNode } from "react";
import { NativeFocusHint, useWindowPresentation } from "../project/loading/windowPresentation";
import { EntryRailProvider, type EntryRailSurface } from "./entryRail";
import "./entryShell.css";

/** 左栏头当前面标题（卡片 §1：启动页=工程列表；工程面=对话流）。 */
const ENTRY_SURFACE_TITLE: Record<EntryRailSurface, string> = {
  launcher: "工程列表",
  project: "对话流"
};

/** 左栏体槽位语义名（SHELL-2 收展契约沿用：启动页=recents；工程面内容 B2 接入）。 */
const ENTRY_SURFACE_SLOT: Record<EntryRailSurface, string> = {
  launcher: "recents",
  project: "chats"
};

/** 左栏收展持久化键（DSH 习惯：重载后恢复上次收展状态）。 */
export const ENTRY_RAIL_COLLAPSED_STORAGE_KEY = "vit_entry_rail_collapsed";

/** 读取持久化收展状态：true=收起。localStorage 不可用/缺省=展开（fail-open）。 */
export function loadEntryRailCollapsed(): boolean {
  try {
    return window.localStorage.getItem(ENTRY_RAIL_COLLAPSED_STORAGE_KEY) === "true";
  } catch {
    return false;
  }
}

/** 写入持久化收展状态（best-effort；存储失败不得阻塞收展交互）。 */
export function saveEntryRailCollapsed(collapsed: boolean): void {
  try {
    window.localStorage.setItem(ENTRY_RAIL_COLLAPSED_STORAGE_KEY, collapsed ? "true" : "false");
  } catch {
    // localStorage 不可用时收展仍按内存状态工作。
  }
}

/* ---- 581 SCORE-FOCUS-MODE-1：左栏（对话流）宽度可拖动 + 本地记忆 ----
 * 分隔条在左栏与主区之间；拖动只改左栏宽度（主区/谱面随 flex 重排，578/579 的
 * ResizeObserver 自适应照常）。最小/最大宽限制；键盘等价=左右方向键微调
 * （Shift 大幅、Home/End 到边界）；宽度写 localStorage，同一台机器下次打开保持。
 * 不引入第二状态源：收起仍是 WindowPresentation.sidebarOpen，宽度只是 CSS 变量。 */

/** 左栏宽度持久化键（重载后恢复上次拖出的宽度）。 */
export const ENTRY_RAIL_WIDTH_STORAGE_KEY = "vit_entry_rail_width";
/** 左栏宽度缺省值（与 SHELL-ENTRY-RAIL-1 的 280px 一致）。 */
export const ENTRY_RAIL_DEFAULT_WIDTH = 280;
/** 左栏宽度下限（再窄对话流不可读）。 */
export const ENTRY_RAIL_MIN_WIDTH = 220;
/** 左栏宽度上限（再宽主区/谱面被挤扁）。 */
export const ENTRY_RAIL_MAX_WIDTH = 560;
/** 方向键微调步长；Shift+方向键=大步长。 */
export const ENTRY_RAIL_KEYBOARD_STEP = 16;
export const ENTRY_RAIL_KEYBOARD_STEP_LARGE = 64;

/** 宽度夹逼到 [MIN, MAX]（非数值回退缺省，不产生 NaN 宽度）。 */
export function clampEntryRailWidth(value: number): number {
  if (!Number.isFinite(value)) return ENTRY_RAIL_DEFAULT_WIDTH;
  return Math.min(ENTRY_RAIL_MAX_WIDTH, Math.max(ENTRY_RAIL_MIN_WIDTH, Math.round(value)));
}

/** 读取持久化宽度；localStorage 不可用/缺省 → 缺省 280（fail-open）。 */
export function loadEntryRailWidth(): number {
  try {
    const raw = window.localStorage.getItem(ENTRY_RAIL_WIDTH_STORAGE_KEY);
    if (raw === null) return ENTRY_RAIL_DEFAULT_WIDTH;
    return clampEntryRailWidth(Number(raw));
  } catch {
    return ENTRY_RAIL_DEFAULT_WIDTH;
  }
}

/** 写入持久化宽度（best-effort；存储失败不阻塞拖动）。 */
export function saveEntryRailWidth(width: number): void {
  try {
    window.localStorage.setItem(ENTRY_RAIL_WIDTH_STORAGE_KEY, String(clampEntryRailWidth(width)));
  } catch {
    // localStorage 不可用时宽度仍按内存状态工作。
  }
}

export interface EntryShellProps {
  /** 当前入口面（launcher/project）——只切内容，不重建左栏容器。 */
  surface: EntryRailSurface;
  /** 左栏 footer 设置按钮回调（App 打开既有 settings dialog）。 */
  onOpenSettings?: () => void;
  /** 右主区：App 原有两个 hidden surface div（+入口设置 dialog）原样放入。 */
  children: ReactNode;
}

export function EntryShell({ surface, onOpenSettings, children }: EntryShellProps) {
  // 收展唯一状态源：WindowPresentationProvider.sidebarOpen（旧 launcher 抽屉同源）。
  const { sidebarOpen, setSidebarOpen } = useWindowPresentation();
  const slotId = useId();
  const slotRef = useRef<HTMLDivElement | null>(null);
  // 门户容器要等 DOM 就绪：首帧无 host（消费方不 portal），挂载后 setState 再投影。
  // StrictMode 下 effect 双跑只重复 set 同一节点，无副作用。
  const [host, setHost] = useState<HTMLElement | null>(null);
  useEffect(() => {
    setHost(slotRef.current);
  }, []);
  const collapsed = !sidebarOpen;
  // 581：左栏宽度（本地记忆）与拖动/键盘调整。收起/展开只切 aside 宽 0，宽度值保留。
  const [railWidth, setRailWidth] = useState<number>(() => loadEntryRailWidth());
  const [resizing, setResizing] = useState(false);
  const dragRef = useRef<{ startX: number; startWidth: number } | null>(null);
  const dragCleanupRef = useRef<(() => void) | null>(null);
  // B2a：挂载时恢复上次收展状态（只读一次，避免覆盖用户当次操作）；展开态由默认值承担。
  useEffect(() => {
    if (loadEntryRailCollapsed()) {
      setSidebarOpen(false);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);
  // B2a：收展变化写 localStorage（DSH 习惯的重载记忆；失败不阻塞交互）。
  useEffect(() => {
    saveEntryRailCollapsed(collapsed);
  }, [collapsed]);
  // 581：宽度变化写 localStorage（同一台机器下次打开保持）。
  useEffect(() => {
    saveEntryRailWidth(railWidth);
  }, [railWidth]);
  // 拖动手势在 window 上收尾：组件卸载时务必摘掉监听（不留悬挂回调）。
  useEffect(() => () => dragCleanupRef.current?.(), []);
  const onResizePointerDown = (event: ReactPointerEvent<HTMLDivElement>) => {
    // 只响应主键拖动；按下即聚焦分隔条（键盘微调入口可见）。
    if (event.button !== 0) return;
    event.preventDefault();
    const handle = event.currentTarget;
    handle.focus({ preventScroll: true });
    dragRef.current = { startX: event.clientX, startWidth: railWidth };
    setResizing(true);
    // 指针捕获（可用时）：拖动期间事件仍到 window，指针移出分隔条不丢手势。
    const capture = (handle as HTMLElement & { setPointerCapture?: (id: number) => void });
    try {
      capture.setPointerCapture?.(event.pointerId);
    } catch {
      // 捕获不可用不影响 window 级 pointermove/pointerup。
    }
    const onMove = (moveEvent: PointerEvent) => {
      const drag = dragRef.current;
      if (!drag) return;
      setRailWidth(clampEntryRailWidth(drag.startWidth + (moveEvent.clientX - drag.startX)));
    };
    const finish = () => {
      window.removeEventListener("pointermove", onMove);
      window.removeEventListener("pointerup", finish);
      window.removeEventListener("pointercancel", finish);
      dragRef.current = null;
      dragCleanupRef.current = null;
      setResizing(false);
    };
    dragCleanupRef.current = finish;
    window.addEventListener("pointermove", onMove);
    window.addEventListener("pointerup", finish);
    window.addEventListener("pointercancel", finish);
  };
  const onResizeKeyDown = (event: ReactKeyboardEvent<HTMLDivElement>) => {
    const step = event.shiftKey ? ENTRY_RAIL_KEYBOARD_STEP_LARGE : ENTRY_RAIL_KEYBOARD_STEP;
    let next: number | null = null;
    if (event.key === "ArrowLeft") next = railWidth - step;
    else if (event.key === "ArrowRight") next = railWidth + step;
    else if (event.key === "Home") next = ENTRY_RAIL_MIN_WIDTH;
    else if (event.key === "End") next = ENTRY_RAIL_MAX_WIDTH;
    if (next === null) return;
    event.preventDefault();
    setRailWidth(clampEntryRailWidth(next));
  };
  const rail = useMemo(() => ({ host, surface, collapsed }), [host, surface, collapsed]);
  return (
    <EntryRailProvider value={rail}>
      <div
        className="v5-design v5-entry-shell"
        data-entry-shell
        data-entry-rail-surface={surface}
        data-entry-rail-resizing={resizing ? "true" : "false"}
        data-entry-rail-width={String(railWidth)}
      >
        <aside
          className="v5-entry-rail"
          data-entry-rail
          data-entry-rail-collapsed={collapsed ? "true" : "false"}
          aria-label="入口左栏"
          style={{ "--v5-entry-rail-width": `${railWidth}px` } as CSSProperties}
        >
          <header className="v5-entry-rail-head" data-entry-rail-head>
            <span className="v5-entry-rail-brand" data-entry-rail-brand>
              Vit
            </span>
            <span className="v5-entry-rail-title" data-entry-rail-title>
              {ENTRY_SURFACE_TITLE[surface]}
            </span>
            {/* NativeFocusHint 不重复：launcher 面旧标题栏 hint 在 rail 模式隐藏，由左栏头承担；
                工程面 titlebar 的 hint 是既有渲染断言（render-window 段）锚点，保持原位不复制。 */}
            {surface === "launcher" ? <NativeFocusHint /> : null}
            <button
              type="button"
              className="v5-btn v5-btn--secondary v5-window-sidebar-toggle v5-entry-rail-toggle"
              data-window-sidebar-toggle
              aria-controls={slotId}
              aria-expanded={sidebarOpen}
              aria-label={sidebarOpen ? "收起左栏" : "展开左栏"}
              title={sidebarOpen ? "收起左栏" : "展开左栏"}
              onClick={() => setSidebarOpen(!sidebarOpen)}
            >
              {sidebarOpen ? "收起" : "展开"}
            </button>
          </header>
          {/* 左栏体门户容器：SHELL-2 收展契约沿用（收起时 width 0 + inert + aria-hidden）。 */}
          <div
            ref={slotRef}
            id={slotId}
            className="v5-entry-rail-slot"
            data-entry-rail-slot
            data-window-sidebar-slot={ENTRY_SURFACE_SLOT[surface]}
            data-sidebar-open={sidebarOpen ? "true" : "false"}
            aria-hidden={collapsed}
            inert={collapsed}
          />
          {/* B2a：footer 固定在左栏底（不随列表内容/surface 变化）——设置常驻入口 +
              预留头像槽。设置打开既有 App settings dialog（onOpenSettings 回调）。 */}
          <footer className="v5-entry-rail-foot" data-entry-rail-foot>
            <button
              type="button"
              className="v5-btn v5-btn--secondary v5-entry-rail-settings"
              data-entry-rail-settings
              disabled={!onOpenSettings}
              onClick={onOpenSettings}
            >
              设置
            </button>
            <span
              className="v5-entry-rail-avatar"
              data-entry-rail-avatar
              aria-hidden="true"
              title="账号头像（预留槽位）"
            />
          </footer>
        </aside>
        {/* 581：左栏（对话流）与主区之间的可拖动分隔条。拖动改左栏宽度、主区
            （含谱面）随之实时重排；拖动只改宽度，不触及谱面指针手势。 */}
        {!collapsed ? (
          <div
            className="v5-entry-rail-resizer"
            data-entry-rail-resizer
            role="separator"
            aria-orientation="vertical"
            aria-label="调整对话流侧栏宽度"
            aria-controls={slotId}
            aria-valuemin={ENTRY_RAIL_MIN_WIDTH}
            aria-valuemax={ENTRY_RAIL_MAX_WIDTH}
            aria-valuenow={railWidth}
            tabIndex={0}
            title="拖动调整对话流宽度（聚焦后左右方向键微调，Shift 大步）"
            onPointerDown={onResizePointerDown}
            onKeyDown={onResizeKeyDown}
          />
        ) : null}
        <div className="v5-entry-main" data-entry-main>
          {children}
          {/* 收起态展开把手：左栏 0 宽时左栏头被裁切，浮动把手保证展开路径不丢失。 */}
          {collapsed ? (
            <button
              type="button"
              className="v5-entry-rail-expand"
              data-entry-rail-expand
              aria-label="展开左栏"
              title="展开左栏"
              onClick={() => setSidebarOpen(true)}
            >
              ›
            </button>
          ) : null}
        </div>
      </div>
    </EntryRailProvider>
  );
}

export default EntryShell;
