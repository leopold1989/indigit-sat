import { h } from "./dom.ts";
import type { GltfMount } from "./gltf-mount.ts";
import { GEOMETRY_VIEWPORT_HONESTY_NOTE } from "./labels.ts";
import { publicUrl } from "./load-fixture.ts";
import { geometryRelation } from "./provenance.ts";
import { stateLine } from "./state-line.ts";
import type { ParsedCompare, ScreenFixture } from "./types.ts";

/** `#geometry`：只呈现 Go 导出的 glTF 显示副本。几何权威仍是参数化方案。 */

export interface GeometryViews {
  geometry: HTMLElement;
  mountA: GltfMount;
  mountB: GltfMount;
  geometryExportHost: HTMLElement;
}

export function buildGeometryViews(fixture: ScreenFixture, compare: ParsedCompare): GeometryViews {
  const mountA = viewport("方案 A", compare.schemeA.id, publicUrl(fixture.gltf.scheme_a));
  const mountB = viewport("方案 B", compare.schemeB.id, publicUrl(fixture.gltf.scheme_b));
  const geometryExportHost = h("div", { className: "geometry-export-host", attrs: { id: "geometry-export" } });
  const geometry = h("section", { className: "card card-span-6", attrs: { id: "geometry" } }, [
    h("h2", { text: "方案几何" }),
    h("p", { text: geometryRelation(fixture.scheme_a, fixture.scheme_b) }),
    geometryExportHost,
    h("div", { className: "viewports" }, [mountA.article, mountB.article]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "export-gltf 原文" }),
      h("pre", { text: fixture.export_gltf.scheme_a }),
      h("pre", { text: fixture.export_gltf.scheme_b }),
    ]),
  ]);
  return {
    geometry,
    mountA: mountA.mount,
    mountB: mountB.mount,
    geometryExportHost,
  };
}

function viewport(title: string, schemeId: string, url: string): { article: HTMLElement; mount: GltfMount } {
  const viewName = schemeId.length > 0 ? schemeId : "缺失";
  const canvas = h("canvas", {
    attrs: {
      "aria-label": `${title} ${viewName} 的 glTF 显示副本。simulated，未验证。几何权威是参数化方案，不是这个场景。`,
    },
  });
  const status = h("p", {
    className: "gltf-status",
    attrs: { role: "status", "data-state": "loading" },
    text: "正在读取 glTF…",
  });
  const legend = h("p", { className: "info", text: GEOMETRY_VIEWPORT_HONESTY_NOTE });
  const reset = h("button", {
    className: "ghost viewport-reset",
    text: "重置视角",
    attrs: { type: "button", "aria-label": `重置${title}默认视角` },
  });
  const resetStatus = h("p", {
    className: "viewport-reset-status",
    attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" },
    text: "",
  });
  const frameBox = h("div", {
    className: "viewport viewport-large",
    attrs: {
      tabindex: "0",
      role: "application",
      "aria-label": `${title} ${viewName} 三维视口。聚焦后按 R 重置默认视角。`,
    },
  }, [canvas]);
  const titleNode = h("h3", { text: viewName });
  const nodes = h("div", {
    className: "node-tree",
    attrs: { "aria-label": `${viewName} 的已发表节点` },
  }, [
    stateLine("正在读取", "正在读取已发表节点…", "loading"),
  ]);
  const prefixNote = h("div", { className: "prefix-note", attrs: { hidden: "hidden" } });
  const article = h("article", { className: "gltf-card" }, [
    h("p", { className: "mission-kicker", text: title }),
    titleNode,
    prefixNote,
    h("div", { className: "gltf-bench" }, [nodes, frameBox]),
    status,
    reset,
    resetStatus,
    legend,
  ]);
  return {
    article,
    mount: {
      canvas,
      viewport: frameBox,
      status,
      legend,
      reset,
      resetStatus,
      url,
      title: titleNode,
      nodes,
      prefixNote,
      requestedSchemeId: schemeId,
    },
  };
}
