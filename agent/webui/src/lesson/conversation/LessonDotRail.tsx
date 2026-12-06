// 534-D6A：乐局会话面时间轴导航（原纯圆点列）。
// 534-D6B1-RAIL-2：改为贴工程对话区右缘的「轨迹条」——细刻度替代圆点，
// hover / 键盘聚焦出摘要卡（标题 + 正文截断 2 行），点击跳转语义不变。
//
// 语义（既有 e2e 依赖，逐字保留）：小实心=普通对话位置；大实心=关键节点
// （node_entered）；空心=测验（question_presented）；绿色=进度权威指向的当前
// 节点；蓝色外圈=学生正在回看的位置。常态不显示文字；每个刻度仍是 <button>，
// 文字语义只在 aria-label / 摘要卡中出现。点击刻度=滚动到对应消息；点当前进度
// =回到最新（由容器回调分派，本件零课程状态）。
//
// FIX-LESSON-REVIEW-ENTRY-1（2026-12-06 用户裁定「B + 各环节重做」）：
// 摘要卡可交互——移入/键盘聚焦不消失（JS 打开态 + 250ms 离开缓冲；卡片是
// wrap 的子节点，指针跨过 10px 间隙进入卡片不会关闭）；卡内「回看」保持
// onSelect=review 语义，「重做这个环节」经**卡内二次确认**后调 onRedo（容器
// 走 POST enter_step redo）。刻度 button 与卡片是**兄弟**节点（卡片为 div），
// 卡内 button 不嵌套在刻度 button 里。Esc 关闭卡片并把焦点还给刻度。
//
// 窄屏回退（RAIL-2 §一.1）：窗口 <900px 时轨迹条退回正文列内（旧形态），不贴
// 窗口右缘、不遮挡正文；判定用 matchMedia（可单测），CSS 消费 data 属性。

import { useCallback, useEffect, useId, useLayoutEffect, useRef, useState } from "react";
import type { TimelineDot } from "./timeline";
import "./conversation.css";

/** RAIL-2 窄屏断点：与 CSS 回退规则同源（window <900px = 列内旧形态）。 */
export const RAIL_NARROW_QUERY = "(max-width: 899px)";

/**
 * 窄屏判定（RAIL-2）：首帧同步读 matchMedia（避免先贴边再回退的闪动），
 * 之后订阅 change。无 matchMedia（jsdom/旧宿主）→ 恒 false（宽屏形态）。
 */
function useRailNarrow(): boolean {
  const [narrow, setNarrow] = useState<boolean>(() => {
    if (typeof window === "undefined" || typeof window.matchMedia !== "function") return false;
    try {
      return window.matchMedia(RAIL_NARROW_QUERY).matches;
    } catch {
      return false;
    }
  });
  useEffect(() => {
    if (typeof window === "undefined" || typeof window.matchMedia !== "function") return;
    let query: MediaQueryList;
    try {
      query = window.matchMedia(RAIL_NARROW_QUERY);
    } catch {
      return;
    }
    const onChange = () => setNarrow(query.matches);
    onChange();
    if (typeof query.addEventListener === "function") {
      query.addEventListener("change", onChange);
      return () => query.removeEventListener("change", onChange);
    }
    // 旧宿主兜底（addListener 已废弃但仍在部分 WebView 中可用）。
    query.addListener?.(onChange);
    return () => query.removeListener?.(onChange);
  }, []);
  return narrow;
}

export function LessonDotRail({
  dots,
  onSelect,
  onRedo,
  redoableStepIDs
}: {
  dots: TimelineDot[];
  onSelect: (dot: TimelineDot) => void;
  /** 已完成环节的「重做这个环节」回调（容器走 enter_step redo；缺省=不显示）。 */
  onRedo?: (dot: TimelineDot) => void;
  /** 允许重做的 step_id 集（服务端 done 的步；当前/未完成步不显示重做）。 */
  redoableStepIDs?: readonly string[];
}) {
  const narrow = useRailNarrow();
  const railId = useId();
  // FIX-LESSON-REVIEW-ENTRY-1（真栈 CDP 修复）：卡片开合**无定时器**——
  // 打开态只用于 data 断言；可见性由 CSS :hover/:focus-within 决定（卡片与刻度
  // 之间有 ::before 桥，移入卡片不断 hover）。动作按钮**常挂载**（不随开合
  // 卸载），避免 Playwright/真实鼠标在按钮 click 瞬间遇到重渲染/元素 detachment。
  const [openKey, setOpenKey] = useState<string | null>(null);
  const [confirmKey, setConfirmKey] = useState<string | null>(null);
  const [dismissedKey, setDismissedKey] = useState<string | null>(null);
  // 卡片视口内定位（FIX-LESSON-REVIEW-ENTRY-1 真栈修复）：真栈里刻度/卡片可能
  // 落在滚动区外（CDP：卡片 y=-310，按钮不可点）。这里按刻度 rect 计算相对 top，
  // 并把卡片钳制在视口内（8px 边距）；打开/确认展开/滚动/resize 时重算。
  const [cardTop, setCardTop] = useState<{ key: string; top: number } | null>(null);
  const wrapRefs = useRef<Record<string, HTMLDivElement | null>>({});
  const cardRefs = useRef<Record<string, HTMLDivElement | null>>({});
  // Esc 关闭后把焦点还给刻度会把 :focus-within 又打开；用 ref 吞掉这一次 focus。
  const escFocusRef = useRef(false);

  const placeCard = useCallback((key: string) => {
    if (typeof window === "undefined") return;
    const wrap = wrapRefs.current[key];
    if (!wrap) return;
    const wrapRect = wrap.getBoundingClientRect();
    const card = cardRefs.current[key];
    const cardHeight = card && card.offsetHeight > 0 ? card.offsetHeight : 180;
    // 可用纵向范围 = 视口 ∩ 最近滚动容器（[data-project-thread]）的客户区。
    // 只钳到视口不够：卡片靠近对话区底部时会落到滚动容器之外，被 overflow
    // 裁掉（真栈 elementFromPoint 命中的是 .v5-project-main，按钮收不到 click）。
    const scrollHost = wrap.closest("[data-project-thread]") as HTMLElement | null;
    const scrollRect = scrollHost ? scrollHost.getBoundingClientRect() : null;
    const topLimit = Math.max(8, (scrollRect?.top ?? 0) + 8);
    const bottomLimit = Math.min(window.innerHeight - 8, (scrollRect?.bottom ?? window.innerHeight) - 8);
    const maxTop = Math.max(topLimit, bottomLimit - cardHeight);
    const centered = wrapRect.top + wrapRect.height / 2 - cardHeight / 2;
    const viewportTop = Math.min(Math.max(centered, topLimit), maxTop);
    setCardTop({ key, top: viewportTop - wrapRect.top });
  }, []);

  const openCard = useCallback(
    (key: string) => {
      if (escFocusRef.current) {
        escFocusRef.current = false;
        return;
      }
      setDismissedKey((previous) => (previous === key ? null : previous));
      setOpenKey(key);
      placeCard(key);
    },
    [placeCard]
  );

  // 打开/确认展开（高度变化）/滚动/resize 时保持卡片在视口内。
  useLayoutEffect(() => {
    if (!openKey) return;
    placeCard(openKey);
    const onScrollOrResize = () => placeCard(openKey);
    window.addEventListener("scroll", onScrollOrResize, true);
    window.addEventListener("resize", onScrollOrResize);
    return () => {
      window.removeEventListener("scroll", onScrollOrResize, true);
      window.removeEventListener("resize", onScrollOrResize);
    };
  }, [openKey, confirmKey, placeCard]);

  const closeCard = () => {
    setOpenKey(null);
    setConfirmKey(null);
  };

  const redoable = new Set(redoableStepIDs ?? []);
  return (
    <nav
      className={["lesson-conv-dots", narrow ? "lesson-conv-dots--inline" : ""].filter(Boolean).join(" ")}
      data-lesson-conv-dots
      data-lesson-conv-dots-narrow={narrow ? "true" : "false"}
      aria-label="乐局导航（轨迹）"
    >
      {dots.map((dot, index) => {
        const classes = [
          "lesson-conv-dot",
          `lesson-conv-dot--${dot.size}`,
          `lesson-conv-dot--${dot.shape}`,
          dot.current ? "lesson-conv-dot--current" : "",
          dot.reviewing ? "lesson-conv-dot--reviewing" : ""
        ]
          .filter(Boolean)
          .join(" ");
        const cardId = `${railId}-card-${index}`;
        const open = openKey === dot.key;
        const confirmRedo = confirmKey === dot.key;
        // 可重做：服务端 done 集优先；历史非当前步兜底。**不按 dot.kind 排除
        // message**——真栈用户点的是反馈/消息圆点（node_done 等，带 stepID 但
        // kind=message），它同样代表该环节已完成，卡内必须保留「重做这个环节」
        //（否则卡高 125→76、点击超时）。
        const canRedo = Boolean(onRedo && dot.stepID && (redoable.has(dot.stepID) || !dot.current));
        return (
          <div
            className="lesson-conv-dot-wrap"
            key={dot.key}
            ref={(element) => {
              wrapRefs.current[dot.key] = element;
            }}
            data-lesson-conv-dot-wrap
            data-lesson-conv-dot-card-open={open ? "true" : "false"}
            data-lesson-conv-dot-card-dismissed={dismissedKey === dot.key ? "true" : undefined}
            onMouseEnter={() => openCard(dot.key)}
            onMouseLeave={() => {
              setOpenKey((previous) => (previous === dot.key ? null : previous));
              setConfirmKey((previous) => (previous === dot.key ? null : previous));
            }}
            onFocus={() => openCard(dot.key)}
            onBlur={(event) => {
              const next = event.relatedTarget as Node | null;
              if (!next || !event.currentTarget.contains(next)) {
                setOpenKey((previous) => (previous === dot.key ? null : previous));
              }
            }}
            onKeyDown={(event) => {
              if (event.key !== "Escape") return;
              event.preventDefault();
              event.stopPropagation();
              escFocusRef.current = true;
              setDismissedKey(dot.key);
              closeCard();
              event.currentTarget.querySelector<HTMLElement>("[data-lesson-conv-dot]")?.focus();
            }}
          >
            <button
              type="button"
              className={classes}
              data-lesson-conv-dot
              data-lesson-conv-dot-kind={dot.kind}
              data-lesson-conv-dot-size={dot.size}
              data-lesson-conv-dot-shape={dot.shape}
              data-lesson-conv-dot-current={dot.current ? "true" : "false"}
              data-lesson-conv-dot-reviewing={dot.reviewing ? "true" : "false"}
              data-lesson-conv-dot-item={dot.itemKey}
              data-lesson-conv-dot-step={dot.stepID}
              aria-label={dot.label}
              aria-current={dot.current ? "step" : undefined}
              aria-describedby={cardId}
              onClick={() => onSelect(dot)}
            />
            {/* 摘要卡：role=dialog（可交互），绝对定位于刻度左侧、不占布局。
                FIX-LESSON-REVIEW-ENTRY-1（用户 00:4x 澄清）：卡片/刻度点击=回看
                （onSelect=review）；卡内只放「重做这个环节」（显式按钮+确认）。 */}
            <div
              className="lesson-conv-dot-card"
              id={cardId}
              role="group"
              aria-label={dot.summaryTitle || dot.label}
              tabIndex={0}
              ref={(element) => {
                cardRefs.current[dot.key] = element;
              }}
              style={cardTop?.key === dot.key ? { top: `${cardTop.top}px`, transform: "none" } : undefined}
              data-lesson-conv-dot-card
              data-lesson-conv-dot-card-open={open ? "true" : "false"}
              data-lesson-conv-dot-card-title={dot.summaryTitle}
              data-lesson-conv-dot-card-text={dot.summaryText}
              onMouseEnter={() => openCard(dot.key)}
              onClick={(event) => {
                // 卡内按钮自己处理（stopPropagation）；点卡片其它区域=回看。
                if ((event.target as HTMLElement).closest("button")) return;
                onSelect(dot);
                closeCard();
              }}
              onKeyDown={(event) => {
                // 卡正文键盘回看（与点击同语义）；卡内按钮的 Enter/Space 不冒泡成回看。
                if (event.target !== event.currentTarget) return;
                if (event.key !== "Enter" && event.key !== " ") return;
                event.preventDefault();
                onSelect(dot);
                closeCard();
              }}
            >
              <span className="lesson-conv-dot-card-head">
                <span className="lesson-conv-dot-card-title" data-lesson-conv-dot-card-title-text>
                  {dot.summaryTitle}
                </span>
                {dot.current ? (
                  <span className="lesson-conv-dot-card-badge" data-lesson-conv-dot-card-badge="current">
                    当前
                  </span>
                ) : null}
                {dot.reviewing ? (
                  <span className="lesson-conv-dot-card-badge" data-lesson-conv-dot-card-badge="reviewing">
                    回看
                  </span>
                ) : null}
              </span>
              {dot.summaryText ? (
                <span className="lesson-conv-dot-card-text" data-lesson-conv-dot-card-text-text>
                  {dot.summaryText}
                </span>
              ) : null}
              <span className="lesson-conv-dot-card-hint" data-lesson-conv-dot-card-hint>
                点击回看 · 重做需点按钮
              </span>
              {canRedo ? (
                <span className="lesson-conv-dot-card-actions" data-lesson-conv-dot-card-actions>
                  {confirmRedo ? (
                    <span className="lesson-conv-dot-card-confirm" data-lesson-conv-dot-redo-confirm>
                      <span className="lesson-conv-dot-card-confirm-text">
                        重做会清掉该步完成记录；后续步骤可能需要重做/重新生成。
                      </span>
                      <span className="lesson-conv-dot-card-confirm-actions">
                        <button
                          type="button"
                          className="v5-btn v5-btn--primary"
                          data-lesson-conv-dot-redo-approve
                          onClick={(event) => {
                            event.stopPropagation();
                            onRedo?.(dot);
                            closeCard();
                          }}
                        >
                          确认重做
                        </button>
                        <button
                          type="button"
                          className="v5-btn v5-btn--secondary"
                          data-lesson-conv-dot-redo-cancel
                          onClick={(event) => {
                            event.stopPropagation();
                            setConfirmKey(null);
                          }}
                        >
                          取消
                        </button>
                      </span>
                    </span>
                  ) : (
                    <button
                      type="button"
                      className="v5-btn v5-btn--secondary"
                      data-lesson-conv-dot-redo
                      onClick={(event) => {
                        // 显式动作：不冒泡成「回看」。
                        event.stopPropagation();
                        setConfirmKey(dot.key);
                      }}
                    >
                      重做这个环节
                    </button>
                  )}
                </span>
              ) : null}
            </div>
          </div>
        );
      })}
    </nav>
  );
}

export default LessonDotRail;
