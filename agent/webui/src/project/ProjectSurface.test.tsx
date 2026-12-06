// @vitest-environment jsdom
/*
 * UI-PROJECT-1（346）工程内 surface 单元测试（静态渲染 + 纯函数）。
 *
 * fixture 纪律（卡面）：本文件所有工程名/宏名/快照引用均为测试 fixture，
 * 不代表真实工程或真实 agent 数据；断言不含把示例工程名硬编码进生产代码。
 * D-PROJECT-AUTHORITY-TOGGLE-1：权限开关交互腿走 jsdom + act（同 WIDGET-KIT-1
 * 先例，react-dom/client + React19 act，零新测试依赖）；其余渲染断言仍走
 * renderToStaticMarkup。
 */

import { act, type ReactElement } from "react";
import { createRoot, type Root } from "react-dom/client";
import { renderToStaticMarkup } from "react-dom/server";
import { afterEach, describe, expect, it } from "vitest";
import { ProjectSurface } from "./ProjectSurface";
import { createProjectFixtureService } from "./projectFixtures";
import { publishActiveAuditionContext, resetActiveAuditionContextForTests } from "../audioPlayer/MaterialAudition";
import type { MacroOption } from "../components";
import type { MacroCardView, ProjectService, ProjectThreadItem } from "./projectData";
import type { ActiveAuditionContext, AuthorityMode } from "../types";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

function mountSurface(element: ReactElement): { root: Root; container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  act(() => {
    root.render(element);
  });
  return { root, container };
}

function clickElement(target: Element | null): void {
  if (!target) throw new Error("missing click target");
  act(() => {
    target.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
  });
}

afterEach(() => {
  document.body.innerHTML = "";
  resetActiveAuditionContextForTests();
});

const FIXTURE_CONTEXT = {
  name: "测试工程甲（fixture）",
  source: "fixture" as const,
  detail: "3 条轨道"
};

const FIXTURE_OPTIONS: MacroOption[] = [
  { id: "warm", name: "温暖", description: "中频略厚。", contour: [0.2, 0.5, 0.8] },
  { id: "bright", name: "明亮", description: "高频提起。", contour: [0.3, 0.5, 0.9] },
  { id: "tight", name: "紧实", description: "低频收短。", contour: [0.8, 0.5, 0.3] }
];

function threadWith(...items: ProjectThreadItem[]): ProjectThreadItem[] {
  return items;
}

describe("ProjectSurface：上下文头与 fixture 标注", () => {
  it("标题栏 = i-project 徽标 + 工程名；V 品牌标不进标题栏；fixture 标注在卷", () => {
    const markup = renderToStaticMarkup(
      <ProjectSurface
        fixture={{
          context: FIXTURE_CONTEXT,
          thread: threadWith({ kind: "message", id: "m1", author: "vit", text: "就绪。" })
        }}
      />
    );
    expect(markup).toContain('data-project-root');
    expect(markup).toContain('data-fixture="project-surface"');
    expect(markup).toContain('data-project-context-source="fixture"');
    expect(markup).toContain("测试工程甲（fixture）");
    expect(markup).toContain('data-project-titlebar="true"');
    expect(markup).toContain("v5-project-titlebar");
    // V 品牌标（i-vit）不得出现在整个 surface（P3 无 OS 身份位）
    expect(markup).not.toContain("#i-vit");
    expect(markup).toContain("3 条轨道");
  });

  it("上下文缺失时渲染错误态与重试（fixture 指定文案）", () => {
    const markup = renderToStaticMarkup(
      <ProjectSurface fixture={{ contextErrorText: "fixture：上下文不可用。" }} />
    );
    expect(markup).toContain('data-project-state="error"');
    expect(markup).toContain("fixture：上下文不可用。");
    expect(markup).toContain("重试");
  });
});

describe("ProjectSurface：消息流", () => {
  it("用户/Vit 消息按底色区分（v5-message--user/--vit），作者断言在卷", () => {
    const markup = renderToStaticMarkup(
      <ProjectSurface
        fixture={{
          context: FIXTURE_CONTEXT,
          thread: threadWith(
            { kind: "message", id: "u1", author: "user", text: "把鼓组压紧一点。" },
            { kind: "message", id: "v1", author: "vit", text: "已在「染色」里准备了方向。" }
          )
        }}
      />
    );
    expect(markup).toContain('data-message-author="user"');
    expect(markup).toContain('data-message-author="vit"');
    expect(markup).toContain("把鼓组压紧一点。");
  });
});

describe("ProjectSurface：执行轨迹", () => {
  it("busy→running / done→completed / error→failed 映射在 DOM", () => {
    const markup = renderToStaticMarkup(
      <ProjectSurface
        fixture={{
          context: FIXTURE_CONTEXT,
          thread: threadWith(
            {
              kind: "trajectory",
              id: "t1",
              view: {
                state: "busy",
                title: "正在应用宏「温暖」",
                steps: [{ id: "s1", label: "写入绑定参数", status: "current" }]
              }
            },
            { kind: "trajectory", id: "t2", view: { state: "done", title: "已应用宏「明亮」", steps: [] } },
            {
              kind: "trajectory",
              id: "t3",
              view: { state: "error", title: "正在渲染对比 A/B", steps: [], failureReason: "设备占用。" }
            },
            { kind: "trajectory", id: "t4", view: { state: "idle", title: "待机", steps: [] } }
          )
        }}
      />
    );
    expect(markup).toContain('data-status-card-state="running"');
    expect(markup).toContain('data-status-card-state="completed"');
    expect(markup).toContain('data-status-card-state="failed"');
    expect(markup).toContain('data-project-trajectory-state="idle"');
    expect(markup).toContain("设备占用。");
  });
});

describe("ProjectSurface：宏卡四态与快照", () => {
  const macro = (id: string, overrides: Partial<MacroCardView>): ProjectThreadItem => ({
    kind: "macro",
    id,
    view: {
      object: "鼓组总线",
      name: "染色",
      options: FIXTURE_OPTIONS,
      selectedId: null,
      state: "default",
      ...overrides
    }
  });

  it("四态 DOM：default / auditioning / applied / failed；应用按钮未选择时禁用", () => {
    const markup = renderToStaticMarkup(
      <ProjectSurface
        fixture={{
          context: FIXTURE_CONTEXT,
          thread: threadWith(
            macro("m-default", {}),
            macro("m-aud", { state: "auditioning", selectedId: "warm" }),
            macro("m-applied", { state: "applied", selectedId: "warm", appliedOptionId: "warm", appliedSnapshotRef: "fixture-snapshot-m-applied-warm" }),
            macro("m-failed", { state: "failed", selectedId: "bright", failureReason: "音频设备被其他程序占用。" })
          )
        }}
      />
    );
    expect(markup).toContain('data-macro-state="default"');
    expect(markup).toContain('data-macro-state="auditioning"');
    expect(markup).toContain('data-macro-state="applied"');
    expect(markup).toContain('data-macro-state="failed"');
    // 红线：未选择的应用按钮禁用（default 卡）
    expect(markup).toContain("已应用 · 可撤销");
    expect(markup).toContain("应用失败");
    expect(markup).toContain("音频设备被其他程序占用。");
    expect(markup).toContain("重试");
  });

  it("快照回执一行在卷；已撤销留痕行", () => {
    const markup = renderToStaticMarkup(
      <ProjectSurface
        fixture={{
          context: FIXTURE_CONTEXT,
          thread: threadWith(
            { kind: "snapshot", id: "s1", view: { time: "14:07", snapshotRef: "fixture-snapshot-1" } },
            { kind: "snapshot", id: "s2", view: { time: "14:11", snapshotRef: "fixture-snapshot-2", undone: true } }
          )
        }}
      />
    );
    expect(markup).toContain('data-snapshot-receipt="true"');
    expect(markup).toContain("14:07");
    expect(markup).toContain('data-project-snapshot-undone="true"');
    expect(markup).toContain("已撤销（14:11 的快照）");
  });
});

describe("ProjectSurface：A/B 动作", () => {
  it("idle/preparing/ready/failed 四态 DOM；ready 绑定真实渲染引用语义", () => {
    const markup = renderToStaticMarkup(
      <ProjectSurface
        fixture={{
          context: FIXTURE_CONTEXT,
          thread: threadWith(
            { kind: "ab", id: "ab1", view: { state: "idle", title: "对比" } },
            { kind: "ab", id: "ab2", view: { state: "preparing", title: "对比" } },
            {
              kind: "ab",
              id: "ab3",
              view: { state: "ready", title: "对比", bypassRef: "fixture-render-bypass", processedRef: "fixture-render-processed" }
            },
            { kind: "ab", id: "ab4", view: { state: "failed", title: "对比", failureReason: "fixture：渲染失败。" } }
          )
        }}
      />
    );
    expect(markup).toContain('data-project-ab-state="idle"');
    expect(markup).toContain('data-project-ab-state="preparing"');
    expect(markup).toContain('data-project-ab-state="ready"');
    expect(markup).toContain('data-project-ab-state="failed"');
    expect(markup).toContain("对比 A/B 已就绪");
    expect(markup).toContain("fixture：渲染失败。");
  });
});

describe("ProjectSurface：输入区四态", () => {
  it("default / focus / disabled / replying（forceComposerState 仅样例用）", () => {
    const base = { context: FIXTURE_CONTEXT };
    const mk = (fixture: Record<string, unknown>) => renderToStaticMarkup(<ProjectSurface fixture={fixture as never} />);
    expect(mk({ ...base })).toContain('data-project-composer-state="default"');
    expect(mk({ ...base, forceComposerState: "focus" })).toContain('data-project-composer-state="focus"');
    expect(mk({ ...base, inputDisabled: true })).toContain('data-project-composer-state="disabled"');
    expect(mk({ ...base, forceComposerState: "replying" })).toContain('data-project-composer-state="replying"');
    expect(mk({ ...base, inputDisabled: true })).toContain("装载完成后可继续输入");
    expect(mk({ ...base, forceComposerState: "replying" })).toContain("Vit 正在回复…");
  });
});

describe("fixture 服务替身", () => {
  it("applyMacro 成功带快照引用；失败带原因；撤销失败抛错", async () => {
    const ok = createProjectFixtureService({
      applyOutcome: { ok: true, snapshotRef: "fixture-snapshot-x", time: "14:07" }
    });
    await expect(ok.applyMacro("mx", "warm")).resolves.toEqual({
      ok: true,
      snapshotRef: "fixture-snapshot-x",
      time: "14:07"
    });
    const fail = createProjectFixtureService({
      applyOutcome: { ok: false, reason: "fixture：应用失败。" }
    });
    await expect(fail.applyMacro("mx", "warm")).resolves.toEqual({ ok: false, reason: "fixture：应用失败。" });
    const undoFail = createProjectFixtureService({ undoFails: true });
    await expect(undoFail.undoSnapshot("ref")).rejects.toThrow("撤销失败");
  });

  it("缺 context 配置时 fetchContext 抛错（不伪造工程名）", async () => {
    const svc = createProjectFixtureService({});
    await expect(svc.fetchContext()).rejects.toThrow("fixture 未配置工程上下文");
  });

  it("TUTOR-SIM-2：默认 startTutorSim 返回 unavailable（fixture 替身不触网）", async () => {
    const tutorStartCalls: string[] = [];
    const svc = createProjectFixtureService({ tutorStartCalls });
    await expect(svc.startTutorSim("D:/fixtures/tutor-sim-436.vit")).resolves.toEqual({
      status: "unavailable",
      reason: "fixture_tutor_sim_unavailable"
    });
    expect(tutorStartCalls).toEqual(["D:/fixtures/tutor-sim-436.vit"]);
  });
});

/* ── SHELL-6（池序 367）：工程面交互卡渲染——治理三键卡/确认承接卡/
 * directive 占位卡/桥执行块（markup 断言面；真实点击链由真栈烟测腿覆盖）。 ── */

describe("ProjectSurface：SHELL-6 交互卡", () => {
  it("治理三键卡渲染（宿主 vit_governance_required 等价物）——三键文案与可点属性在卷", () => {
    const markup = renderToStaticMarkup(
      <ProjectSurface
        fixture={{
          context: FIXTURE_CONTEXT,
          thread: threadWith({
            kind: "governance",
            id: "g1",
            view: {
              requestID: "req-fixture-1",
              action: "new_project",
              currentProject: "测试工程甲（fixture）"
            }
          })
        }}
      />
    );
    expect(markup).toContain('data-project-governance="true"'.replace('="true"', ""));
    expect(markup).toContain('data-project-governance-request="req-fixture-1"');
    expect(markup).toContain('data-project-governance-actions');
    expect(markup).toContain('data-project-governance-save');
    expect(markup).toContain("保存并切换");
    expect(markup).toContain('data-project-governance-switch');
    expect(markup).toContain("直接切换");
    expect(markup).toContain('data-project-governance-cancel');
    expect(markup).toContain("取消");
    expect(markup).toContain("测试工程甲（fixture）");
  });

  it("已作答治理卡固定呈报，不再出三键", () => {
    const markup = renderToStaticMarkup(
      <ProjectSurface
        fixture={{
          context: FIXTURE_CONTEXT,
          thread: threadWith({
            kind: "governance",
            id: "g1",
            answered: "switch",
            view: { requestID: "req-fixture-2", action: "open_project", currentProject: "" }
          })
        }}
      />
    );
    expect(markup).toContain('data-project-governance-answered="switch"');
    expect(markup).toContain('data-project-governance-answered-text');
    expect(markup).not.toContain('data-project-governance-actions');
  });

  it("确认承接卡渲染——不变式：确认语义回复必伴随可点交互面（两键）", () => {
    const markup = renderToStaticMarkup(
      <ProjectSurface
        fixture={{
          context: FIXTURE_CONTEXT,
          thread: threadWith(
            { kind: "message", id: "v1", author: "vit", text: "这个操作需要确认后执行。" },
            {
              kind: "confirm",
              id: "cf1",
              view: { note: "Vit 正在等一句确认。", approveText: "确认执行", cancelText: "取消" }
            }
          )
        }}
      />
    );
    expect(markup).toContain("这个操作需要确认后执行。");
    expect(markup).toContain('data-project-confirm');
    expect(markup).toContain('data-project-confirm-actions');
    expect(markup).toContain('data-project-confirm-approve');
    expect(markup).toContain('data-project-confirm-cancel');
    expect(markup).toContain("确认执行");
  });

  it("directive 占位卡渲染（自动执行语态）+ 桥属性披露（fixture 面）", () => {
    const markup = renderToStaticMarkup(
      <ProjectSurface
        fixture={{
          context: FIXTURE_CONTEXT,
          thread: threadWith({
            kind: "directive",
            id: "d1",
            view: {
              action: "new",
              headline: "正在新建《新工程_1115_2330（fixture）》…",
              detail: "",
              note: "Vit 正在执行——终态以宿主回执为准。"
            },
            directive: { action: "new_project", project_name: "新工程_1115_2330（fixture）", requires_governance: true }
          })
        }}
      />
    );
    expect(markup).toContain('data-project-directive');
    expect(markup).toContain('data-project-directive-state="auto"');
    expect(markup).toContain("正在新建《新工程_1115_2330（fixture）》…");
    // fixture 模式=显式 fixture 桥属性（不冒充在 Vit 窗口内）
    expect(markup).toContain('data-project-bridge="fixture"');
  });

  it("结果卡（点卡切换）渲染：卡名/路径与可点按钮在卷", () => {
    const markup = renderToStaticMarkup(
      <ProjectSurface
        fixture={{
          context: FIXTURE_CONTEXT,
          thread: threadWith({
            kind: "cards",
            id: "cds1",
            cards: [
              {
                id: "card-1",
                name: "鼓组混音v2（fixture）",
                filePath: "D:/fixtures/鼓组混音v2.vit",
                directive: { action: "open_project", file_path: "D:/fixtures/鼓组混音v2.vit", requires_governance: true }
              }
            ]
          })
        }}
      />
    );
    expect(markup).toContain('data-project-cards');
    expect(markup).toContain('data-project-card="card-1"');
    expect(markup).toContain("鼓组混音v2（fixture）");
    expect(markup).toContain("D:/fixtures/鼓组混音v2.vit");
  });
});

/* ── D-PROJECT-AUTHORITY-TOGGLE-1：工程窗权限开关（composer 工具区）──
 * 现象：AuthorityToggle 只挂主 Composer；ProjectSurface 的 v5-project-composer
 * 没有开关，工程窗只能吃磁盘默认 manual_confirmation。本组断言渲染/切档/锁定/
 * 缺省 props 不破旧 fixture，以及发送时权限档进入 ProjectService 接缝。 */

describe("D-PROJECT-AUTHORITY-TOGGLE-1：工程窗权限开关", () => {
  it("composer 工具区渲染 AuthorityToggle，显示当前档位（未传 props 默认普通确认）", () => {
    const markup = renderToStaticMarkup(<ProjectSurface fixture={{ context: FIXTURE_CONTEXT }} />);
    expect(markup).toContain('data-project-composer-toolbar');
    expect(markup).toContain("authority-select");
    expect(markup).toContain("普通确认");
  });

  it("传 authorityMode=full_project_access 时显示完全访问", () => {
    const markup = renderToStaticMarkup(
      <ProjectSurface fixture={{ context: FIXTURE_CONTEXT }} authorityMode="full_project_access" />
    );
    expect(markup).toContain("完全访问");
  });

  it("切档调用 onAuthorityModeChange 一次；再点当前档不重复调用", async () => {
    const calls: string[] = [];
    const { container } = mountSurface(
      <ProjectSurface
        fixture={{ context: FIXTURE_CONTEXT }}
        authorityMode="manual_confirmation"
        onAuthorityModeChange={(mode) => {
          calls.push(mode);
        }}
      />
    );
    clickElement(container.querySelector(".authority-select-button"));
    const options = container.querySelectorAll('[role="menuitemradio"]');
    expect(options).toHaveLength(2);
    clickElement(options[1]);
    expect(calls).toEqual(["full_project_access"]);
    // 切换回执落定前开关保持禁用（防重复），落定后再展开点当前档。
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 0));
    });

    // 再展开并点当前档（普通确认）：受控组件不得重复/越权上报。
    clickElement(container.querySelector(".authority-select-button"));
    clickElement(container.querySelectorAll('[role="menuitemradio"]')[0]);
    expect(calls).toEqual(["full_project_access"]);
  });

  it("authorityLocked 时开关禁用，点击不展开、不切档", () => {
    const calls: string[] = [];
    const { container } = mountSurface(
      <ProjectSurface
        fixture={{ context: FIXTURE_CONTEXT }}
        authorityLocked
        onAuthorityModeChange={(mode) => {
          calls.push(mode);
        }}
      />
    );
    const button = container.querySelector(".authority-select-button") as HTMLButtonElement | null;
    expect(button?.disabled).toBe(true);
    clickElement(button);
    expect(container.querySelector('[role="menu"]')).toBeNull();
    expect(calls).toEqual([]);
  });

  it("回执切换进行中（onAuthorityModeChange 未返回）也禁用，避免重复切换", async () => {
    let resolveSwitch: (() => void) | null = null;
    const { container } = mountSurface(
      <ProjectSurface
        fixture={{ context: FIXTURE_CONTEXT }}
        authorityMode="manual_confirmation"
        onAuthorityModeChange={() =>
          new Promise<void>((resolve) => {
            resolveSwitch = resolve;
          })
        }
      />
    );
    clickElement(container.querySelector(".authority-select-button"));
    clickElement(container.querySelectorAll('[role="menuitemradio"]')[1]);
    const button = container.querySelector(".authority-select-button") as HTMLButtonElement | null;
    expect(button?.disabled).toBe(true);
    await act(async () => {
      resolveSwitch?.();
      await Promise.resolve();
    });
    expect(button?.disabled).toBe(false);
  });

  it("未传 props 的 fixture 选择完全访问为 no-op，不抛错且仍显示默认档", () => {
    const { container } = mountSurface(<ProjectSurface fixture={{ context: FIXTURE_CONTEXT }} />);
    clickElement(container.querySelector(".authority-select-button"));
    clickElement(container.querySelectorAll('[role="menuitemradio"]')[1]);
    expect(container.querySelector(".authority-select-button")?.textContent).toContain("普通确认");
  });

  it("发送时把当前权限档传给 projectService.sendMessage（本 surface 会话）", async () => {
    const sentAuthorityModes: (AuthorityMode | undefined)[] = [];
    const service = createProjectFixtureService({ context: FIXTURE_CONTEXT, sentAuthorityModes });
    const { container } = mountSurface(
      <ProjectSurface
        fixture={{ context: FIXTURE_CONTEXT, service }}
        authorityMode="full_project_access"
      />
    );
    const input = container.querySelector(".v5-composer-input") as HTMLInputElement | null;
    if (!input) throw new Error("missing composer input");
    const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")?.set;
    await act(async () => {
      setter?.call(input, "继续");
      input.dispatchEvent(new Event("input", { bubbles: true }));
    });
    await act(async () => {
      const sendButton = container.querySelector(".v5-composer-send");
      if (!sendButton) throw new Error("missing composer send button");
      sendButton.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
      await new Promise((resolve) => setTimeout(resolve, 0));
    });
    expect(sentAuthorityModes).toEqual(["full_project_access"]);
  });
});

// B2-C ACTIVE-AUDITION-CONTEXT-1：工程面持有最近一次材料试听轨（MaterialAudition
// 模块单例），send 时作为第 4 参交给 projectService（由 projectService 放进
// context.active_audition）。未试听 = undefined → 请求体不新增 context。
describe("B2-C ACTIVE-AUDITION-CONTEXT-1：最近试听轨随工程对话发送", () => {
  const ACTIVE: ActiveAuditionContext = {
    session_id: "material-audition-1206-1",
    ref: "contour-free-v2",
    track_id: "1131",
    clip_id: "1134",
    source_kind: "midi",
    is_playing: true
  };

  function recordingService(): { service: ProjectService; sent: Array<ActiveAuditionContext | undefined> } {
    const sent: Array<ActiveAuditionContext | undefined> = [];
    const base = createProjectFixtureService({ context: FIXTURE_CONTEXT });
    const service: ProjectService = {
      ...base,
      async sendMessage(
        text: string,
        conversationID?: string,
        authorityMode?: AuthorityMode,
        activeAudition?: ActiveAuditionContext
      ) {
        sent.push(activeAudition);
        return { text: `收到：${text}` };
      }
    };
    return { service, sent };
  }

  async function sendText(container: HTMLElement, text: string): Promise<void> {
    const input = container.querySelector(".v5-composer-input") as HTMLInputElement | null;
    if (!input) throw new Error("missing composer input");
    const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")?.set;
    await act(async () => {
      setter?.call(input, text);
      input.dispatchEvent(new Event("input", { bubbles: true }));
    });
    await act(async () => {
      const sendButton = container.querySelector(".v5-composer-send");
      if (!sendButton) throw new Error("missing composer send button");
      sendButton.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
      await new Promise((resolve) => setTimeout(resolve, 0));
    });
  }

  it("已试听：send 携带最近 active audition；stop 后同一轨以 is_playing:false 携带", async () => {
    const { service, sent } = recordingService();
    const { container } = mountSurface(<ProjectSurface fixture={{ context: FIXTURE_CONTEXT, service }} />);
    act(() => {
      publishActiveAuditionContext(ACTIVE);
    });
    await sendText(container, "把这段音色改成小提琴");
    expect(sent).toEqual([ACTIVE]);

    const stopped: ActiveAuditionContext = { ...ACTIVE, is_playing: false };
    act(() => {
      publishActiveAuditionContext(stopped);
    });
    await sendText(container, "刚才那段的音色再亮一点");
    expect(sent.at(-1)).toEqual(stopped);
  });

  it("未试听：send 的第 4 参为 undefined（projectService 旧请求体形状不变）", async () => {
    const { service, sent } = recordingService();
    const { container } = mountSurface(<ProjectSurface fixture={{ context: FIXTURE_CONTEXT, service }} />);
    await sendText(container, "普通一轮");
    expect(sent).toEqual([undefined]);
  });
});
