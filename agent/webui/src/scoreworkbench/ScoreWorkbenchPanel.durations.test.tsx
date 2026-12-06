// @vitest-environment jsdom
// 566 EDITOR-GENERIC-PALETTE-1 A 面板面：时值面板由数据声明（allowedDurations）
// 与任务网格缺省共同决定；文档时值符号名 → ScoreDuration 映射；缺省=该网格下
// 全部可用时值（十六分全量 / 八分四分+八分）。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

import {
  ScoreWorkbenchPanel,
  defaultDurationChoices,
  parseAnswerDurations,
  type ScoreDuration
} from "./ScoreWorkbenchPanel";

vi.mock("../lib/api", () => ({
  invokeAgent: async () => ({ status: "error", error: "not under test" }),
  fetchUIState: async () => ({ status: "ok", ui_context: {} })
}));
import type { ScoreKernelBridge } from "./kernel";
import type { ScoreModel } from "./model";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const target = { projectKey: "fixture.vit", trackID: "track-test", clipID: "clip-dur", trackName: "测试轨", clipName: "测试片段" };
const emptyClipModel: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [] };
const loadedSnapshot = {
  model: emptyClipModel,
  clipLengthBeats: 8,
  tempoBPM: 120,
  timeSignatureLabel: "4/4",
  clipStartSeconds: 0
};
const bridge: ScoreKernelBridge = {
  kind: "agent",
  applyPatch: async () => ({ ok: false, error: "not under test" }),
  reload: async () => ({ ok: true, value: loadedSnapshot })
};

const mountedRoots: Root[] = [];

function mountPanel(props: { grid?: "eighth" | "sixteenth"; allowedDurations?: ScoreDuration[] }): HTMLElement {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  mountedRoots.push(root);
  act(() => {
    root.render(
      createElement(ScoreWorkbenchPanel, {
        initialModel: emptyClipModel,
        target,
        kernelFactory: () => bridge,
        ...props
      })
    );
  });
  return container;
}

async function flushKernel(container: HTMLElement): Promise<void> {
  await act(async () => {
    await Promise.resolve();
  });
  expect(container.querySelector("[data-score-root]")?.getAttribute("data-score-measure-count")).toBe("2");
}

function durValues(container: HTMLElement): string[] {
  return [...container.querySelectorAll<HTMLElement>("[data-score-dur]")].map(
    (el) => el.getAttribute("data-score-dur") ?? ""
  );
}

afterEach(async () => {
  await act(async () => {
    for (const root of mountedRoots.splice(0)) {
      root.unmount();
    }
    await Promise.resolve();
  });
  await new Promise((resolve) => setTimeout(resolve, 0));
  document.body.textContent = "";
});

describe("566 parseAnswerDurations 文档时值符号名 → ScoreDuration", () => {
  it("常见四档与附点四分映射；保持声明顺序并去重", () => {
    expect(parseAnswerDurations(["sixteenth", "eighth", "dotted_eighth", "quarter", "dotted_quarter"])).toEqual([1, 2, 3, 4, 6]);
    expect(parseAnswerDurations(["quarter", "eighth"])).toEqual([4, 2]);
    expect(parseAnswerDurations(["eighth", "eighth", "quarter"])).toEqual([2, 4]);
    // 大小写/空白容错（文档手写风险，不因大小写整份失败）。
    expect(parseAnswerDurations([" Quarter "])).toEqual([4]);
  });

  it("566 B：长时值 whole/half/dotted_half 映射补齐（A 段闭集已接受，B 段面板落地）", () => {
    expect(parseAnswerDurations(["whole", "half", "dotted_half"])).toEqual([16, 8, 12]);
    expect(parseAnswerDurations(["dotted_half", "whole"])).toEqual([12, 16]);
    expect(parseAnswerDurations(["half"])).toEqual([8]);
  });

  it("空/未声明/全未知 → undefined（走网格缺省，fail-honest 不猜）", () => {
    expect(parseAnswerDurations(undefined)).toBeUndefined();
    expect(parseAnswerDurations([])).toBeUndefined();
    expect(parseAnswerDurations(["triplet", "breve"])).toBeUndefined();
    // 部分未知 → 只保留可映射项。
    expect(parseAnswerDurations(["triplet", "quarter"])).toEqual([4]);
  });
});

describe("566 defaultDurationChoices 网格缺省面板", () => {
  it("十六分网格=全时值面板 8 档（566 B）；八分网格保持 554 口径四分/八分", () => {
    expect(defaultDurationChoices("sixteenth")).toEqual([16, 12, 8, 6, 4, 3, 2, 1]);
    expect(defaultDurationChoices("eighth")).toEqual([4, 2]);
  });
});

describe("566 面板入参 allowedDurations", () => {
  it("声明清单=面板唯一来源（保持顺序）", async () => {
    const container = mountPanel({ allowedDurations: [2, 4, 6] });
    await flushKernel(container);
    expect(durValues(container)).toEqual(["2", "4", "6"]);
  });

  it("声明清单不含八分时，输入时值回退到清单首项（不硬跳 2）", async () => {
    const container = mountPanel({ allowedDurations: [4, 6] });
    await flushKernel(container);
    expect(container.querySelector("[data-score-root]")?.getAttribute("data-score-duration")).toBe("4");
  });

  it("未声明 allowedDurations → 网格缺省面板（十六分=全时值 8 档 / 八分=四分+八分）", async () => {
    const sixteenth = mountPanel({});
    await flushKernel(sixteenth);
    expect(durValues(sixteenth)).toEqual(["16", "12", "8", "6", "4", "3", "2", "1"]);

    const eighth = mountPanel({ grid: "eighth" });
    await flushKernel(eighth);
    expect(durValues(eighth)).toEqual(["4", "2"]);
  });
});
