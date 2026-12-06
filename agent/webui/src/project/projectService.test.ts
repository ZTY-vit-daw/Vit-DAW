/*
 * TUTOR-SIM-2（池序 436）：live 服务接缝测试。
 *
 * 覆盖：/agent/tutor/start 请求形状、ok 字段映射、unavailable/异常降级（不抛进 UI）、
 * composer 发送在导师会话存在时用服务端 conversation_id 寻址 /agent/chat。
 * 网络层用 vi.stubGlobal("fetch") 替身，不触真实 agent。
 */

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const api = vi.hoisted(() => ({
  apiPath: (path: string) => path,
  invokeAgent: vi.fn(),
  fetchUIState: vi.fn(),
  sendChat: vi.fn(),
  stopTurn: vi.fn(),
  startTutorSim: vi.fn()
}));

vi.mock("../lib/api", () => api);

import {
  createProjectLiveService,
  createTutorScoreLoader,
  projectContextFromUIState,
  tutorMaterialLoadOutcomeFromResponse,
  tutorMaterialScoreFromResponse,
  tutorStartOutcomeFromResponse,
  withActiveAuditionContext
} from "./projectService";
import type { ProjectService, TutorMaterialScorePayload } from "./projectData";
import type { ActiveAuditionContext, ChatRequest } from "../types";

afterEach(() => {
  vi.unstubAllGlobals();
});

beforeEach(() => {
  vi.clearAllMocks();
});

describe("TUTOR-SIM-2：工程路径进入上下文（自动开场触发器）", () => {
  it("projectContextFromUIState 暴露 project_path，工程名与轨道行不变", () => {
    const view = projectContextFromUIState({
      status: "ok",
      project: { project_path: "D:/projects/tutor-436/tutor.vit" },
      tracks: [{}, {}]
    });
    expect(view).toEqual({
      name: "tutor.vit",
      source: "agent",
      detail: "2 条轨道",
      path: "D:/projects/tutor-436/tutor.vit"
    });
  });
});

// KERNEL-NEWPROJ-NAME-1：内核披露创建时工程名时优先显式名（新建《X》名实相符）；
// 未名草稿/旧内核（键缺席/空串）回退路径派生名＝既有行为零变化。
describe("KERNEL-NEWPROJ-NAME-1：工程面显示名优先内核显式工程名", () => {
  it("project_name 在场时优先于路径派生名（新建《X》草稿形态）", () => {
    const view = projectContextFromUIState({
      status: "ok",
      project: { project_path: "D:/cache/ProjectHistory/drafts/draft_y/Unsaved.vit", project_name: "演示工程_甲" },
      tracks: []
    });
    expect(view).toEqual({
      name: "演示工程_甲",
      source: "agent",
      detail: undefined,
      path: "D:/cache/ProjectHistory/drafts/draft_y/Unsaved.vit"
    });
  });

  it("project_name 空串回退 lastPathPart（未名草稿 Unsaved.vit 语义不变）", () => {
    const view = projectContextFromUIState({
      status: "ok",
      project: { project_path: "D:/cache/ProjectHistory/drafts/draft_x/Unsaved.vit", project_name: "" },
      tracks: []
    });
    expect(view?.name).toBe("Unsaved.vit");
  });

  it("project_name 键缺席（旧内核）回退 lastPathPart", () => {
    const view = projectContextFromUIState({
      status: "ok",
      project: { project_path: "D:/projects/legacy/legacy.vit" },
      tracks: []
    });
    expect(view?.name).toBe("legacy.vit");
  });
});

describe("TUTOR-SIM-2：startTutorSim 回执映射", () => {
  it("ok：携带 project_path 请求，回执映射为导师会话 + 开场 + 步骤", async () => {
    api.startTutorSim.mockResolvedValueOnce({
      status: "ok",
      conversation_id: "tutor_live_436",
      reply: "  第 1/3 步：先听。  ",
      step_index: 1,
      step_total: 3,
      step_id: "step-1"
    });
    const service = createProjectLiveService();
    await expect(service.startTutorSim("D:/projects/tutor-436/tutor.vit")).resolves.toEqual({
      status: "ok",
      conversationID: "tutor_live_436",
      reply: "第 1/3 步：先听。",
      stepIndex: 1,
      stepTotal: 3,
      stepID: "step-1"
    });
    expect(api.startTutorSim).toHaveBeenCalledWith({ project_path: "D:/projects/tutor-436/tutor.vit" });
  });

  it("unavailable / 网络异常 / 缺会话 id：一律降级 unavailable，不抛进 UI", async () => {
    const service = createProjectLiveService();
    api.startTutorSim.mockResolvedValueOnce({ status: "unavailable", reason: "sidecar_missing" });
    await expect(service.startTutorSim("D:/p.vit")).resolves.toEqual({
      status: "unavailable",
      reason: "sidecar_missing"
    });

    api.startTutorSim.mockRejectedValueOnce(new Error("network down"));
    await expect(service.startTutorSim("D:/p.vit")).resolves.toEqual({
      status: "unavailable",
      reason: "network down"
    });

    api.startTutorSim.mockResolvedValueOnce({ status: "ok", reply: "缺少会话 id" });
    await expect(service.startTutorSim("D:/p.vit")).resolves.toEqual({
      status: "unavailable",
      reason: "missing_conversation_id"
    });
  });

  it("HTTP 错误回执（status=error）也按 unavailable 处理", async () => {
    api.startTutorSim.mockResolvedValueOnce({ status: "error", error: "invalid tutor_sim.yaml" });
    const service = createProjectLiveService();
    await expect(service.startTutorSim("D:/p.vit")).resolves.toEqual({
      status: "unavailable",
      reason: "invalid tutor_sim.yaml"
    });
  });

  it("tutorStartOutcomeFromResponse：纯函数映射", () => {
    expect(tutorStartOutcomeFromResponse({ status: "unavailable", reason: "no_project" })).toEqual({
      status: "unavailable",
      reason: "no_project"
    });
    expect(tutorStartOutcomeFromResponse({ status: "ok" })).toEqual({
      status: "unavailable",
      reason: "missing_conversation_id"
    });
    expect(
      tutorStartOutcomeFromResponse({
        status: "ok",
        conversation_id: "tutor_x",
        reply: " 你好 ",
        step_index: 2,
        step_total: 3,
        step_id: "step-2"
      })
    ).toEqual({ status: "ok", conversationID: "tutor_x", reply: "你好", stepIndex: 2, stepTotal: 3, stepID: "step-2" });
  });
});

describe("TUTOR-SIM-2：composer 会话寻址", () => {
  it("有导师 conversation_id：用它 POST /agent/chat（tutor 分支）", async () => {
    api.sendChat.mockResolvedValueOnce({ reply: "通过", workflow: "tutor_sim" });
    const service = createProjectLiveService();
    const outcome = await service.sendMessage("7", "tutor_live_436");
    expect(outcome.text).toBe("通过");
    expect(api.sendChat).toHaveBeenCalledWith({ conversation_id: "tutor_live_436", message: "7" });
  });

  it("透传 workflow/workflow_data 供 tutor 进度卡消费", async () => {
    api.sendChat.mockResolvedValueOnce({
      reply: "进入下一步。",
      workflow: "tutor_sim",
      workflow_data: { step_index: 2, step_total: 3, completed: false }
    });
    const service = createProjectLiveService();
    const outcome = await service.sendMessage("7", "tutor_live_436");
    expect(outcome.workflow).toBe("tutor_sim");
    expect(outcome.workflowData).toEqual({ step_index: 2, step_total: 3, completed: false });
  });

  it("无导师会话：维持本 surface 既有普通会话", async () => {
    api.sendChat.mockResolvedValueOnce({ reply: "收到" });
    const service = createProjectLiveService();
    await service.sendMessage("你好");
    const payload = api.sendChat.mock.calls[0]?.[0] as { conversation_id: string; message: string };
    expect(payload.message).toBe("你好");
    expect(payload.conversation_id).toMatch(/^webui_project_/);
  });

  // D-PROJECT-AUTHORITY-TOGGLE-1：工程窗切档后，同一窗口的 /agent/chat 请求体
  // 必须携带当前权限档（服务端 /agent/chat 既有字段 authority_mode，只读不授）。
  it("authority_mode 随 /agent/chat 请求体发送（当前档位）", async () => {
    api.sendChat.mockResolvedValueOnce({ reply: "好" });
    const service = createProjectLiveService();
    await expect(service.sendMessage("切到完全访问", undefined, "full_project_access")).resolves.toMatchObject({
      text: "好"
    });
    expect(api.sendChat).toHaveBeenCalledWith({
      conversation_id: expect.stringMatching(/^webui_project_/),
      message: "切到完全访问",
      authority_mode: "full_project_access"
    });

    api.sendChat.mockClear();
    api.sendChat.mockResolvedValueOnce({ reply: "收到" });
    await service.sendMessage("普通确认档", undefined, "manual_confirmation");
    expect(api.sendChat).toHaveBeenCalledWith({
      conversation_id: expect.stringMatching(/^webui_project_/),
      message: "普通确认档",
      authority_mode: "manual_confirmation"
    });
  });

  it("未指定权限档时请求体形状不变（既有接线零变化）", async () => {
    api.sendChat.mockResolvedValueOnce({ reply: "收到" });
    const service = createProjectLiveService();
    await service.sendMessage("旧接线");
    expect(api.sendChat).toHaveBeenCalledWith({
      conversation_id: expect.stringMatching(/^webui_project_/),
      message: "旧接线"
    });
  });
});

describe("TUTOR-SIM-2：lib/api.startTutorSim 真实请求形状", () => {
  it("POST /agent/tutor/start（可选字段序列化）", async () => {
    vi.resetModules();
    const actual = await vi.importActual<typeof import("../lib/api")>("../lib/api");
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ status: "ok", conversation_id: "tutor_http_436", reply: "开场" }), { status: 200 })
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ status: "error", error: "llm_config_incomplete" }), { status: 503 })
      );
    vi.stubGlobal("fetch", fetchMock);

    await expect(actual.startTutorSim({ project_path: "D:/projects/tutor-436/tutor.vit" })).resolves.toMatchObject({
      status: "ok",
      conversation_id: "tutor_http_436"
    });
    expect(fetchMock).toHaveBeenCalledWith(
      "/agent/tutor/start",
      expect.objectContaining({
        method: "POST",
        body: JSON.stringify({ project_path: "D:/projects/tutor-436/tutor.vit" })
      })
    );
    const headers = (fetchMock.mock.calls[0]?.[1] as RequestInit).headers as Record<string, string>;
    expect(headers["Content-Type"]).toBe("application/json");

    // 两字段均可选：空载荷也要是合法 JSON。
    await expect(actual.startTutorSim()).rejects.toThrow("llm_config_incomplete");
    expect(fetchMock.mock.calls[1]?.[1]?.body).toBe("{}");
  });
});

/* ------------------------------------------------------------------ */
/* TUTOR-SIM-4（438）：材料装载接缝                                      */
/* ------------------------------------------------------------------ */

describe("TUTOR-SIM-4：loadTutorMaterial 请求形状与回执映射", () => {
  it("装载请求 POST /agent/tutor/load_material，成功回执映射 track/clip/音源", async () => {
    const fetchMock = vi.fn().mockResolvedValueOnce(
      new Response(
        JSON.stringify({
          status: "ok",
          conversation_id: "tutor_live_438",
          load: { loaded: true, track_id: "trk-1", clip_id: "clip-1", plugin_id: "pl-1", instrument_attached: true }
        }),
        { status: 200 }
      )
    );
    vi.stubGlobal("fetch", fetchMock);
    const actual = createProjectLiveService();
    const outcome = await actual.loadTutorMaterial("tutor_live_438", "主题材料");
    expect(outcome).toEqual({
      ok: true,
      alreadyLoaded: false,
      trackID: "trk-1",
      clipID: "clip-1",
      pluginID: "pl-1",
      instrumentAttached: true
    });
    const [path, init] = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(path).toBe("/agent/tutor/load_material");
    expect(init.method).toBe("POST");
    expect(JSON.parse(String(init.body))).toEqual({ conversation_id: "tutor_live_438", material_title: "主题材料" });
  });

  it("already_loaded 与音源被拒都算 ok（best-effort 如实带回）；失败映射 ok:false", () => {
    expect(
      tutorMaterialLoadOutcomeFromResponse({ status: "ok", already_loaded: true, load: { loaded: true, track_id: "t", clip_id: "c" } })
    ).toMatchObject({ ok: true, alreadyLoaded: true, instrumentAttached: false });
    expect(
      tutorMaterialLoadOutcomeFromResponse({
        status: "ok",
        load: { loaded: true, track_id: "t", clip_id: "c", instrument_attached: false, instrument_error: "plugin not found" }
      })
    ).toEqual({
      ok: true,
      alreadyLoaded: false,
      trackID: "t",
      clipID: "c",
      pluginID: "",
      instrumentAttached: false,
      instrumentError: "plugin not found"
    });
    expect(tutorMaterialLoadOutcomeFromResponse({ status: "error", error: "unknown_material" })).toEqual({
      ok: false,
      reason: "unknown_material"
    });
    expect(tutorMaterialLoadOutcomeFromResponse({ status: "error", failure_class: "kernel_error" })).toEqual({
      ok: false,
      reason: "kernel_error"
    });
    expect(tutorMaterialLoadOutcomeFromResponse({})).toEqual({ ok: false, reason: "load_failed" });
  });

  it("装载网络失败降级 ok:false，不抛进 UI", async () => {
    const fetchMock = vi.fn().mockRejectedValueOnce(new Error("socket closed"));
    vi.stubGlobal("fetch", fetchMock);
    const actual = createProjectLiveService();
    await expect(actual.loadTutorMaterial("c", "t")).resolves.toEqual({ ok: false, reason: "socket closed" });
  });
});

/* ------------------------------------------------------------------ */
/* SIM-LIVE-SCORE-LINK-1（443）：材料谱面音符回读（GET material_score）     */
/* ------------------------------------------------------------------ */

describe("SIM-LIVE-SCORE-LINK-1：fetchTutorMaterialScore 请求形状与回执映射", () => {
  it("GET /agent/tutor/material_score?conversation_id=&title=，成功载荷映射", async () => {
    const fetchMock = vi.fn().mockResolvedValueOnce(
      new Response(
        JSON.stringify({
          status: "ok",
          conversation_id: "tutor_live_443",
          title: "主题材料",
          kind: "midi_clip",
          path: "assets/theme.mid",
          summary: { note_count: 2, duration_beats: 0.75, tempo_bpm: 100, division: 480 },
          notes: [
            { pitch: 60, start: 0, length: 0.25, velocity: 90 },
            { pitch: 67, start: 0.5, length: 0.25, velocity: 100 }
          ]
        }),
        { status: 200 }
      )
    );
    vi.stubGlobal("fetch", fetchMock);
    const actual = createProjectLiveService();
    const payload = await actual.fetchTutorMaterialScore("tutor_live_443", "主题材料");
    expect(payload.conversationID).toBe("tutor_live_443");
    expect(payload.title).toBe("主题材料");
    expect(payload.kind).toBe("midi_clip");
    expect(payload.path).toBe("assets/theme.mid");
    expect(payload.summary).toEqual({ note_count: 2, duration_beats: 0.75, tempo_bpm: 100, division: 480 });
    expect(payload.notes).toEqual([
      { pitch: 60, start: 0, length: 0.25, velocity: 90 },
      { pitch: 67, start: 0.5, length: 0.25, velocity: 100 }
    ]);
    const [path, init] = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(path).toBe(
      `/agent/tutor/material_score?${new URLSearchParams({ conversation_id: "tutor_live_443", title: "主题材料" }).toString()}`
    );
    expect(init.method).toBe("GET");
  });

  it("非 ok 抛 error 文本（同 load_material 面）；网络失败原样抛（调用方降级为无谱面数据）", async () => {
    const service = createProjectLiveService();
    // 端点 422 not_midi_clip（三态之「非 midi_clip」的服务端明确答案）。
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValueOnce(
        new Response(JSON.stringify({ status: "error", reason: "not_midi_clip", error: "score read-back serves midi_clip materials only" }), { status: 422 })
      )
    );
    await expect(service.fetchTutorMaterialScore("c", "音频材料位")).rejects.toThrow("score read-back serves midi_clip materials only");
    // 端点 409 material_not_loaded（只带 reason 时回落 reason 文本）。
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValueOnce(new Response(JSON.stringify({ status: "error", reason: "material_not_loaded" }), { status: 409 }))
    );
    await expect(service.fetchTutorMaterialScore("c", "t")).rejects.toThrow("material_not_loaded");
    // 网络失败原样抛（loader 拦截）。
    vi.stubGlobal("fetch", vi.fn().mockRejectedValueOnce(new Error("socket closed")));
    await expect(service.fetchTutorMaterialScore("c", "t")).rejects.toThrow("socket closed");
  });

  it("映射层 tutorMaterialScoreFromResponse：status error 抛 reason 优先；空 notes 拒绝伪造空谱", () => {
    expect(() =>
      tutorMaterialScoreFromResponse("c", "t", { status: "error", reason: "not_midi_clip", error: "score read-back serves midi_clip materials only" })
    ).toThrow("not_midi_clip");
    expect(() => tutorMaterialScoreFromResponse("c", "t", { status: "error" })).toThrow("material_score_unavailable");
    expect(() => tutorMaterialScoreFromResponse("c", "t", { status: "ok", notes: [] })).toThrow("material_score_empty");
  });
});

describe("SIM-LIVE-SCORE-LINK-1：createTutorScoreLoader 三态（App 容器接缝）", () => {
  const SCORE_PAYLOAD: TutorMaterialScorePayload = {
    conversationID: "tutor_live_443",
    title: "主题材料",
    kind: "midi_clip",
    path: "assets/theme.mid",
    summary: { note_count: 3, duration_beats: 1.5, tempo_bpm: 100, division: 480 },
    notes: [
      // 故意乱序 + 同域网格值：loader 侧排序后 id=m1..m3（441 同语义）。
      { pitch: 67, start: 0.5, length: 0.5, velocity: 100 },
      { pitch: 60, start: 0, length: 0.5, velocity: 90 },
      { pitch: 64, start: 1, length: 0.5, velocity: 95 }
    ]
  };

  it("成功：回读 notes → ScoreModel（排序/id/拍号缺省 4/4/validateModel 过）", async () => {
    const service = { fetchTutorMaterialScore: async () => SCORE_PAYLOAD } as unknown as ProjectService;
    const model = await createTutorScoreLoader(service)("主题材料", {
      conversationID: "tutor_live_443",
      trackID: "trk-1",
      clipID: "clip-1"
    });
    expect(model).not.toBeNull();
    expect(model!.timeSignature).toEqual({ numerator: 4, denominator: 4 });
    expect(model!.notes.map((note) => `${note.id}:${note.pitch}@${note.startBeats}+${note.lengthBeats}`)).toEqual([
      "m1:60@0+0.5",
      "m2:67@0.5+0.5",
      "m3:64@1+0.5"
    ]);
  });

  it("失败：回读抛错 → null（入口不渲染，fail-honest）", async () => {
    const service = {
      fetchTutorMaterialScore: async () => {
        throw new Error("not_midi_clip");
      }
    } as unknown as ProjectService;
    const model = await createTutorScoreLoader(service)("音频材料位", {
      conversationID: "tutor_live_443",
      trackID: "trk-1",
      clipID: "clip-1"
    });
    expect(model).toBeNull();
  });

  it("会话未就绪：receipt.conversationID 为空 → null 且不发请求", async () => {
    let calls = 0;
    const service = {
      fetchTutorMaterialScore: async () => {
        calls += 1;
        return SCORE_PAYLOAD;
      }
    } as unknown as ProjectService;
    const loader = createTutorScoreLoader(service);
    await expect(loader("主题材料", { conversationID: "", trackID: "trk-1", clipID: "clip-1" })).resolves.toBeNull();
    expect(calls).toBe(0);
  });
});

describe("TUTOR-SIM-4：start 回执携带 brief/materials（workflow_data 局部扩展）", () => {
  it("v1 开场投影 brief/materials；v0（无 workflow_data）两字段缺省空", () => {
    const v1 = tutorStartOutcomeFromResponse({
      status: "ok",
      conversation_id: "tutor_v1",
      reply: "开场",
      step_index: 1,
      step_total: 4,
      step_id: "step-hear-theme",
      workflow_data: {
        step_index: 1,
        step_total: 4,
        step_id: "step-hear-theme",
        brief: "教学简报",
        materials: [{ kind: "midi_clip", title: "主题", path: "assets/theme.mid", note_count: 42, loaded: false }]
      }
    } as never);
    expect(v1.status).toBe("ok");
    if (v1.status === "ok") {
      expect(v1.brief).toBe("教学简报");
      expect(v1.materials?.[0]).toMatchObject({ kind: "midi_clip", title: "主题", noteCount: 42, loaded: false });
    }
    const v0 = tutorStartOutcomeFromResponse({
      status: "ok",
      conversation_id: "tutor_v0",
      reply: "开场",
      step_index: 1,
      step_total: 3,
      step_id: "step-1"
    });
    if (v0.status === "ok") {
      // v0 回执无 workflow_data：输出不含 brief/materials 键（436 严格映射面）。
      expect(v0.brief).toBeUndefined();
      expect(v0.materials).toBeUndefined();
      expect(Object.keys(v0).sort()).toEqual(["conversationID", "reply", "status", "stepID", "stepIndex", "stepTotal"]);
    }
  });
});

describe("TUTOR-INPUT-TYPE-1：start 回执投影 answerKind", () => {
  it("workflow_data.answer_kind=text → text；number → number；v0（无 workflow_data）不含键", () => {
    const text = tutorStartOutcomeFromResponse({
      status: "ok",
      conversation_id: "tutor_kind_text",
      reply: "开场",
      step_index: 1,
      step_total: 4,
      step_id: "step-confirm",
      workflow_data: { step_index: 1, step_total: 4, step_id: "step-confirm", answer_kind: "text" }
    } as never);
    if (text.status === "ok") {
      expect(text.answerKind).toBe("text");
    }
    const number = tutorStartOutcomeFromResponse({
      status: "ok",
      conversation_id: "tutor_kind_number",
      reply: "开场",
      step_index: 1,
      step_total: 4,
      step_id: "step-listen",
      workflow_data: { step_index: 1, step_total: 4, step_id: "step-listen", answer_kind: "number" }
    } as never);
    if (number.status === "ok") {
      expect(number.answerKind).toBe("number");
    }
    const legacy = tutorStartOutcomeFromResponse({
      status: "ok",
      conversation_id: "tutor_kind_legacy",
      reply: "开场",
      step_index: 1,
      step_total: 3,
      step_id: "step-1"
    });
    if (legacy.status === "ok") {
      // 旧服务端 v0 回执（无 workflow_data）：不含 answerKind 键（436 键面不变，
      // UI 按缺省 number 渲染数字框）。
      expect(legacy.answerKind).toBeUndefined();
      expect(Object.keys(legacy)).not.toContain("answerKind");
    }
  });
});

// B2-C ACTIVE-AUDITION-CONTEXT-1：工程窗 /agent/chat 请求体携带当前材料试听轨。
// 服务端消费在 B2-A（Go）卡；本卡只保证前端产出与透传形状。
describe("B2-C ACTIVE-AUDITION-CONTEXT-1：active_audition 随 chat 请求透传", () => {
  const ACTIVE: ActiveAuditionContext = {
    session_id: "material-audition-1206-1",
    ref: "contour-free-v2",
    track_id: "1131",
    clip_id: "1134",
    source_kind: "midi",
    is_playing: true
  };

  it("有试听轨：请求体 context.active_audition 原样在场，conversation_id/message 不变", async () => {
    api.sendChat.mockResolvedValueOnce({ reply: "好" });
    const service = createProjectLiveService();
    await service.sendMessage("把这段音色改成小提琴", undefined, undefined, ACTIVE);
    expect(api.sendChat).toHaveBeenCalledWith({
      conversation_id: expect.stringMatching(/^webui_project_/),
      message: "把这段音色改成小提琴",
      context: { active_audition: ACTIVE }
    });
  });

  it("authority_mode 与 active_audition 同请求透传（既有档位语义不变）", async () => {
    api.sendChat.mockResolvedValueOnce({ reply: "好" });
    const service = createProjectLiveService();
    await service.sendMessage("改成小提琴", "tutor_live_1206", "full_project_access", ACTIVE);
    expect(api.sendChat).toHaveBeenCalledWith({
      conversation_id: "tutor_live_1206",
      message: "改成小提琴",
      authority_mode: "full_project_access",
      context: { active_audition: ACTIVE }
    });
  });

  it("未试听（undefined/null）：请求体与旧形状逐字一致，不出现 context 键", async () => {
    api.sendChat.mockResolvedValueOnce({ reply: "收到" });
    const service = createProjectLiveService();
    await service.sendMessage("旧接线");
    const payload = api.sendChat.mock.calls[0]?.[0] as ChatRequest;
    expect(payload).toEqual({
      conversation_id: expect.stringMatching(/^webui_project_/),
      message: "旧接线"
    });
    expect(Object.keys(payload)).not.toContain("context");

    api.sendChat.mockClear();
    api.sendChat.mockResolvedValueOnce({ reply: "收到" });
    await service.sendMessage("空试听", undefined, undefined, null);
    expect(api.sendChat).toHaveBeenCalledWith({
      conversation_id: expect.stringMatching(/^webui_project_/),
      message: "空试听"
    });
  });

  it("withActiveAuditionContext 不覆盖已有 context 键（合并而非替换）", () => {
    const base: ChatRequest = {
      conversation_id: "c-1",
      message: "继续",
      context: { launcher: true, history_scope_key: "scope-1" }
    };
    const merged = withActiveAuditionContext(base, ACTIVE);
    expect(merged.context).toEqual({
      launcher: true,
      history_scope_key: "scope-1",
      active_audition: ACTIVE
    });
    expect(merged.conversation_id).toBe("c-1");
    expect(merged.message).toBe("继续");
    // 原 payload 不被就地改动（调用方可复用）。
    expect(base.context).toEqual({ launcher: true, history_scope_key: "scope-1" });
  });

  it("stop 后 is_playing:false 的上下文同样透传（服务端可识别「刚才试听」）", async () => {
    api.sendChat.mockResolvedValueOnce({ reply: "好" });
    const service = createProjectLiveService();
    const stopped = { ...ACTIVE, is_playing: false };
    await service.sendMessage("刚才那段的音色再亮一点", undefined, "manual_confirmation", stopped);
    expect(api.sendChat).toHaveBeenCalledWith({
      conversation_id: expect.stringMatching(/^webui_project_/),
      message: "刚才那段的音色再亮一点",
      authority_mode: "manual_confirmation",
      context: { active_audition: stopped }
    });
  });
});
