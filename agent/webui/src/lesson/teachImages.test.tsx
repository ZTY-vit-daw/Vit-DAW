// @vitest-environment jsdom
// LESSON-TEACH-IMAGE-1：讲稿教材页图渲染单测（TeachBodyCard.images）——
// - 有 images：<img>（lazy + alt=caption）与 caption 小字，src=文档图片端点 URL；
// - 无 images：不渲染图片容器（无图不占位）；
// - 图片加载失败（onError）：换「图片未就绪（caption）」文案，不留破图 icon。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it } from "vitest";

import { TeachBodyCard } from "./steps";
import type { LessonIdentity } from "./lessonApi";
import type { TeachPayload } from "./types";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const identity: LessonIdentity = { projectPath: "D:/e2e-mock/demo.vitproj", projectUUID: "uuid-1" };

let roots: Root[] = [];

function mount(element: React.ReactElement): HTMLElement {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  roots.push(root);
  act(() => {
    root.render(element);
  });
  return container;
}

afterEach(() => {
  act(() => {
    roots.forEach((root) => root.unmount());
  });
  roots = [];
  document.body.innerHTML = "";
});

const teachWithImage: TeachPayload = {
  materials: [],
  text: "先看教材这一页。",
  images: [{ file: "source/pages/page-001.png", caption: "教材第 1 页：同音反复标注" }]
};

describe("TeachBodyCard 教材页图", () => {
  it("有 images 时渲染 lazy img + caption，src 指向文档图片端点", () => {
    const container = mount(createElement(TeachBodyCard, { teach: teachWithImage, identity }));

    const images = container.querySelectorAll("[data-lesson-teach-images] img");
    expect(images).toHaveLength(1);
    const image = images[0] as HTMLImageElement;
    expect(image.getAttribute("loading")).toBe("lazy");
    expect(image.getAttribute("alt")).toBe("教材第 1 页：同音反复标注");

    const src = image.getAttribute("src") ?? "";
    expect(src).toContain("/agent/lesson/document/image?");
    expect(src).toContain("file=source%2Fpages%2Fpage-001.png");
    expect(src).toContain("project_path=D%3A%2Fe2e-mock%2Fdemo.vitproj");
    expect(src).toContain("project_uuid=uuid-1");

    expect(container.querySelector("figcaption")?.textContent).toBe("教材第 1 页：同音反复标注");
  });

  it("无 images 时不渲染图片容器（无图不占位）", () => {
    const container = mount(
      createElement(TeachBodyCard, {
        teach: { materials: [], text: "这一步只有讲解正文。" } satisfies TeachPayload,
        identity
      })
    );
    expect(container.querySelector("[data-lesson-teach-body]")).toBeTruthy();
    expect(container.querySelector("[data-lesson-teach-images]")).toBeNull();
  });

  it("图片加载失败时显示「图片未就绪（caption）」而不是破图", () => {
    const container = mount(createElement(TeachBodyCard, { teach: teachWithImage, identity }));

    const image = container.querySelector("[data-lesson-teach-images] img");
    expect(image).toBeTruthy();
    act(() => {
      image!.dispatchEvent(new Event("error"));
    });

    expect(container.querySelector("[data-lesson-teach-images] img")).toBeNull();
    const missing = container.querySelector("[data-lesson-teach-image-missing]");
    expect(missing?.textContent).toBe("图片未就绪（教材第 1 页：同音反复标注）");
  });
});

// 601 LESSON-MATERIAL-LABELS-1：讲稿试听条目小节号 1 基显示（弱起窗 [0,4]
// 不出现「第 0」；非 0 起点保持现状文案）。
describe("601 TeachBodyCard 讲稿试听条目小节号 1 基", () => {
  const teachWithPickupAudition: TeachPayload = {
    materials: [],
    text: "听这一句。",
    audition: [{ ref: "contour-smooth-v2", bars: [0, 4], listen_for: "音域在五度以内", audio_file_path: "D:/assets/contour-smooth-v2.wav" }]
  };

  it("会话面（conversation）：弱起窗 [0,4] 标题为「讲解试听（第 1–4 小节）」，无「第 0」", () => {
    const container = mount(createElement(TeachBodyCard, { teach: teachWithPickupAudition, identity, variant: "conversation" }));
    const title = container.querySelector("[data-material-audition-title]");
    expect(title?.textContent).toBe("讲解试听（第 1–4 小节）");
    expect(container.textContent).not.toContain("第 0");
    expect(container.textContent).not.toContain("0–4 小节");
  });

  it("面板面（panel）：弱起窗 [0,4] 标题 1 基，无「第 0」", () => {
    const container = mount(createElement(TeachBodyCard, { teach: teachWithPickupAudition, identity, variant: "panel" }));
    const title = container.querySelector("[data-material-audition-title]");
    expect(title?.textContent).toBe("讲解试听 contour-smooth-v2（第 1–4 小节）");
    expect(container.textContent).not.toContain("第 0");
  });

  it("非 0 起点 [1,4] 保持现状文案（会话面「讲解试听（第 1–4 小节）」）", () => {
    const teach: TeachPayload = {
      materials: [],
      audition: [{ ref: "pitch-repeat-v2", bars: [1, 4], audio_file_path: "D:/assets/pitch-repeat-v2.wav" }]
    };
    const container = mount(createElement(TeachBodyCard, { teach, identity, variant: "conversation" }));
    expect(container.querySelector("[data-material-audition-title]")?.textContent).toBe("讲解试听（第 1–4 小节）");
  });
});
