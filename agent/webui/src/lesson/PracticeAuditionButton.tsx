// 606 S3a：实践步「听听我写的」返听按钮（DAW 工程轨+乐器+FX+transport，不渲染 wav）。
//
// 形态：写在提交区附近；调用 /agent/legame/audition/answer|stop。
//   - 未写入/无答题片段时禁用并说明（不放假按钮）；
//   - 播放中按钮变「停止返听」；失败原因中文直显（不吞、不假装成功）；
//   - 不产生/播放 wav（produces_audio_asset 恒 false）。
import { useState } from "react";
import {
  lessonAuditionAnswer,
  lessonAuditionStop,
  type LessonAuditionReceipt,
  type LessonIdentity
} from "./lessonApi";

export type PracticeAuditionButtonProps = {
  identity: LessonIdentity;
  stepID: string;
  /** 未写入/无片段/只读/忙时禁用（父级判定）。 */
  disabled: boolean;
  /** 禁用时给学生的原因说明（空=不渲染）。 */
  disabledReason: string;
};

function receiptFailureMessage(receipt: LessonAuditionReceipt): string {
  const message = receipt.error?.message?.trim();
  if (message) return message;
  const code = receipt.error?.code?.trim();
  if (code) return `返听失败（${code}）`;
  return "返听失败（未知原因）";
}

export function PracticeAuditionButton({ identity, stepID, disabled, disabledReason }: PracticeAuditionButtonProps) {
  const [busy, setBusy] = useState(false);
  const [playing, setPlaying] = useState(false);
  const [note, setNote] = useState("");

  const start = async () => {
    setBusy(true);
    setNote("");
    try {
      const receipt = await lessonAuditionAnswer(identity, stepID);
      if (!receipt.ok) {
        setPlaying(false);
        setNote(receiptFailureMessage(receipt));
        return;
      }
      if (!receipt.is_playing) {
        setPlaying(false);
        setNote("已连上工程轨，但没有开始播放（检查乐器/静音/插件是否就绪）。");
        return;
      }
      setPlaying(true);
    } finally {
      setBusy(false);
    }
  };

  const stop = async () => {
    setBusy(true);
    try {
      const receipt = await lessonAuditionStop(identity, stepID);
      if (!receipt.ok) {
        setNote(receiptFailureMessage(receipt));
        return;
      }
      setPlaying(false);
      setNote("");
    } finally {
      setBusy(false);
    }
  };

  const disabledNow = disabled || busy;
  return (
    <div className="lesson-audition-return" data-lesson-audition-return data-lesson-audition-state={playing ? "playing" : "idle"}>
      <button
        type="button"
        className="v5-btn v5-btn--secondary"
        data-lesson-audition-button={playing ? "stop" : "start"}
        disabled={disabledNow}
        aria-pressed={playing}
        title={disabled ? disabledReason : playing ? "停止返听" : "在 DAW 工程轨上听自己写的片段（乐器+效果器）"}
        onClick={() => void (playing ? stop() : start())}
      >
        {busy ? "处理中…" : playing ? "停止返听" : "听听我写的"}
      </button>
      {disabled && disabledReason ? (
        <p className="lesson-audition-disabled" data-lesson-audition-disabled-reason>
          {disabledReason}
        </p>
      ) : null}
      {note ? (
        <p className="lesson-audition-note" data-lesson-audition-note>
          {note}
        </p>
      ) : null}
    </div>
  );
}
