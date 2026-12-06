// @vitest-environment jsdom
// FEAT-AUDITION-CLICK-TOGGLE-1：讲稿/题面材料试听卡的节拍器开关透传。
//
// 装配产物（TeachAudition / PayloadMaterial）带 click（effective 初值）与
// click_locked（节点 locks 含 metronome）；父组件逐字段透传，试听卡据此渲染
// 开关或锁定只读态。旧载荷（两字段都缺席）不显示开关。

import { createElement, act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it } from "vitest";

import { MaterialAuditionButton } from "./questions";
import { TeachBodyCard } from "./steps";
import type { LessonIdentity } from "./lessonApi";
import type { PayloadMaterial, TeachPayload } from "./types";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const identity: LessonIdentity = { projectPath: "D:/e2e-mock/demo.vitproj", projectUUID: "uuid-click" };

function mount(element: React.ReactElement): HTMLElement {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root: Root = createRoot(container);
  act(() => {
    root.render(element);
  });
  mounted.push({ root, container });
  return container;
}

let mounted: Array<{ root: Root; container: HTMLElement }> = [];
afterEach(() => {
  for (const pair of mounted) {
    act(() => {
      pair.root.unmount();
    });
    pair.container.remove();
  }
  mounted = [];
});

function toggleOf(container: HTMLElement): HTMLButtonElement | null {
  return container.querySelector<HTMLButtonElement>("[data-material-audition-click-toggle]");
}

function teachAudition(click: boolean | undefined, clickLocked?: boolean): TeachPayload {
  return {
    materials: [],
    audition: [
      {
        ref: "pitch-repeat-v2",
        bars: [1, 4],
        ...(click === undefined ? {} : { click }),
        ...(clickLocked === undefined ? {} : { click_locked: clickLocked }),
        audio_file_path: "D:/assets/pitch-repeat-v2.wav"
      }
    ]
  };
}

describe("试听卡节拍器开关（装配产物 → 面板）", () => {
  it("TeachAudition.click=true → 开关开（role=switch/aria-checked=true）", () => {
    const container = mount(createElement(TeachBodyCard, { teach: teachAudition(true), identity }));
    const toggle = toggleOf(container)!;
    expect(toggle).not.toBeNull();
    expect(toggle.getAttribute("role")).toBe("switch");
    expect(toggle.getAttribute("aria-checked")).toBe("true");
    expect(toggle.getAttribute("data-material-audition-click")).toBe("on");
    expect(toggle.textContent).toBe("节拍器：开（本试听）");
    expect(toggle.disabled).toBe(false);
  });

  it("TeachAudition.click=false → 开关关", () => {
    const container = mount(createElement(TeachBodyCard, { teach: teachAudition(false), identity }));
    expect(toggleOf(container)!.getAttribute("aria-checked")).toBe("false");
    expect(toggleOf(container)!.textContent).toBe("节拍器：关（本试听）");
  });

  it("TeachAudition.click_locked=true → 开关禁用且显示「本步固定」", () => {
    const container = mount(createElement(TeachBodyCard, { teach: teachAudition(true, true), identity }));
    const toggle = toggleOf(container)!;
    expect(toggle.disabled).toBe(true);
    expect(toggle.getAttribute("data-material-audition-click-locked")).toBe("true");
    expect(toggle.textContent).toContain("本步固定");
  });

  it("旧载荷（audition.click 缺席）→ 不显示开关，行为不变", () => {
    const container = mount(createElement(TeachBodyCard, { teach: teachAudition(undefined), identity }));
    expect(toggleOf(container)).toBeNull();
  });

  it("会话面 materials[].click=false → 材料试听开关关", () => {
    const material: PayloadMaterial = {
      ref: "pitch-repeat-v2",
      bars: [1, 4],
      listen_gate: "",
      segment_note_count: 4,
      audio_file_path: "D:/assets/pitch-repeat-v2.wav",
      click: false
    };
    const teach: TeachPayload = { materials: [material] };
    const container = mount(createElement(TeachBodyCard, { teach, identity, variant: "conversation" }));
    expect(toggleOf(container)!.getAttribute("aria-checked")).toBe("false");
  });

  it("题面材料 click=true → 材料试听开关开", () => {
    const material: PayloadMaterial = {
      ref: "rhythm-syncopation-v2",
      bars: [1, 1],
      listen_gate: "",
      segment_note_count: 4,
      audio_file_path: "D:/assets/rhythm-syncopation-v2.wav",
      click: true
    };
    const container = mount(createElement(MaterialAuditionButton, { material }));
    expect(toggleOf(container)!.getAttribute("aria-checked")).toBe("true");
  });

  it("题面材料 click_locked=true → 材料试听开关禁用（本步固定）", () => {
    const material: PayloadMaterial = {
      ref: "rhythm-syncopation-v2",
      bars: [1, 1],
      listen_gate: "",
      segment_note_count: 4,
      audio_file_path: "D:/assets/rhythm-syncopation-v2.wav",
      click: true,
      click_locked: true
    };
    const container = mount(createElement(MaterialAuditionButton, { material }));
    const toggle = toggleOf(container)!;
    expect(toggle.disabled).toBe(true);
    expect(toggle.getAttribute("data-material-audition-click-locked")).toBe("true");
  });
});
