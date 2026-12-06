// 520 LESSON-PANEL-1：课程内治理确认卡区（契约 §6；501 B 腿情报落地）。
// 数据源 = /agent/runtime/status 的 continuation pending_interaction 投影
// （pendingInteractionFromContinuations——interactionGuard 面③同源）；批准走
// /agent/interaction/respond（B 腿实锤：文字消息不能批准确认卡）。
// 归属口径（契约 §6 + 本步自定 D-确认）：优先按课程会话 conversation_id 过滤；
// 课程会话 id 缺失时回退为「最近一条 waiting_interaction」并带会话徽标——
// 课程触发的 RiskConfirm 必须可批准（隐藏在未知 scope 后会卡死课程线）；
// 跨会话误投影风险由「仅课程面板在场时可见+会话徽标显形」缓解。上交主管备查。
// 死卡守卫：consumed 台账 + interaction.resolved 权威撤卡（复用 interactionGuard）。

import { useCallback, useEffect, useState } from "react";
import { fetchRuntimeStatus, respondInteraction } from "../lib/api";
import {
  isConsumedInteractionStatus,
  loadConsumedInteractionIDs,
  pendingInteractionFromContinuations,
  recordConsumedInteractions
} from "../interactionGuard";
import type { JsonRecord, RuntimeContinuation } from "../types";

function textOf(value: unknown): string {
  return typeof value === "string" ? value.trim() : "";
}

// scope 缺失时的回退投影：最近一条可归属（conversation_id 非空）的
// waiting_interaction 行；不可归属（id 空）按面③纪律 fail-closed 不投影。
function latestWaitingInteractionAnyScope(continuations: RuntimeContinuation[]): { pending: JsonRecord; conversationID: string } | null {
  for (let index = continuations.length - 1; index >= 0; index -= 1) {
    const row = continuations[index];
    if (textOf(row?.status).toLowerCase() !== "waiting_interaction") continue;
    const conversationID = textOf(row?.conversation_id);
    if (!conversationID) continue;
    const pending = (row.pending_interaction ?? {}) as JsonRecord;
    if (!textOf(pending.interaction_id)) continue;
    return { pending, conversationID };
  }
  return null;
}

export function InteractionConfirmRegion({ scopeConversationID = "" }: { scopeConversationID?: string }) {
  const [pending, setPending] = useState<{ pending: JsonRecord; conversationID: string } | null>(null);
  const [busy, setBusy] = useState(false);
  const [resolvedID, setResolvedID] = useState("");
  const [error, setError] = useState("");

  const refresh = useCallback(async () => {
    try {
      const status = await fetchRuntimeStatus();
      const continuations = status.continuations ?? [];
      const scoped = scopeConversationID ? pendingInteractionFromContinuations(continuations, scopeConversationID) : null;
      if (scoped) {
        setPending({ pending: scoped, conversationID: scopeConversationID });
      } else {
        setPending(latestWaitingInteractionAnyScope(continuations));
      }
    } catch {
      // 状态面不可达：区域静默保持上一态（不打断课程面板）。
    }
  }, [scopeConversationID]);

  useEffect(() => {
    void refresh();
    const timer = window.setInterval(() => {
      void refresh();
    }, 4000);
    return () => window.clearInterval(timer);
  }, [refresh]);

  const consumed = loadConsumedInteractionIDs();
  const interactionID = pending ? textOf(pending.pending.interaction_id ?? pending.pending.id) : "";
  const deadByLedger = Boolean(interactionID && consumed.includes(interactionID));
  const status = pending ? textOf(pending.pending.status) : "";
  const deadByStatus = Boolean(status && isConsumedInteractionStatus(status));
  const visible = Boolean(pending && interactionID && !deadByLedger && !deadByStatus && interactionID !== resolvedID);

  const respond = useCallback(
    async (decision: "approve" | "reject") => {
      if (!interactionID) return;
      setBusy(true);
      setError("");
      try {
        recordConsumedInteractions(interactionID); // 乐观盖章（应答失败不回滚也安全：服务端权威撤卡）
        await respondInteraction({ interaction_id: interactionID, decision });
        setResolvedID(interactionID);
        setPending(null);
      } catch (failure) {
        setError(failure instanceof Error ? failure.message : String(failure));
      } finally {
        setBusy(false);
        void refresh();
      }
    },
    [interactionID, refresh]
  );

  if (!visible) {
    return null;
  }
  const title = textOf(pending?.pending.title) || textOf(pending?.pending.kind) || "需要确认";
  const message = textOf(pending?.pending.message) || textOf(pending?.pending.preview) || "课程流程触发了一个需要确认的操作（RiskConfirm）。文字不能批准——请点下方按钮。";
  return (
    <div className="lesson-confirm" data-lesson-confirm-card data-lesson-confirm-id={interactionID} data-lesson-confirm-status="waiting">
      <div className="lesson-confirm-head">
        <span className="lesson-confirm-badge">课程内确认</span>
        <span className="lesson-confirm-title" data-lesson-confirm-title>
          {title}
        </span>
        <span className="lesson-confirm-conversation" data-lesson-confirm-conversation={pending?.conversationID}>
          来自会话 {pending?.conversationID}
        </span>
      </div>
      <p className="lesson-confirm-message" data-lesson-confirm-message>
        {message}
      </p>
      {error ? <div className="lesson-confirm-error" data-lesson-confirm-error>{error}</div> : null}
      <div className="lesson-confirm-actions">
        <button type="button" className="v5-btn v5-btn--primary" data-lesson-confirm-approve disabled={busy} onClick={() => void respond("approve")}>
          批准
        </button>
        <button type="button" className="v5-btn v5-btn--secondary" data-lesson-confirm-reject disabled={busy} onClick={() => void respond("reject")}>
          拒绝
        </button>
      </div>
    </div>
  );
}
