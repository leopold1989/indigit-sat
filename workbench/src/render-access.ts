import { applyCopyStatus, copyText } from "./clipboard.ts";
import { h } from "./dom.ts";
import { downloadFixtureFile } from "./download.ts";
import { lazyImport } from "./lazy-export-bind.ts";
import { ORBIT_VIEWPORT_HONESTY_NOTE } from "./labels.ts";
import type { AccessDocument } from "./parse-access.ts";

const ACCESS_EXPORT_FAILED_TEXT = "过境摘要没有载入。这里不编造数字，也不写出替代内容。";
const loadAccessExport = lazyImport(() => import("./ui/access-export.ts"));

export interface AccessMount {
  canvas: HTMLCanvasElement;
  viewport: HTMLElement;
  status: HTMLElement;
  readout: HTMLElement;
  sampleStatus: HTMLElement;
  beatLabel: HTMLElement;
  play: HTMLButtonElement;
  pause: HTMLButtonElement;
  replay: HTMLButtonElement;
  beatButtons: HTMLButtonElement[];
  cameraWide: HTMLButtonElement;
  cameraSatellite: HTMLButtonElement;
  cameraReset: HTMLButtonElement;
  cameraGroup: HTMLElement;
  resetStatus: HTMLElement;
  playbackKeys: HTMLElement;
  gltfUrl: string;
}

export function renderAccessSection(
  doc: AccessDocument,
  gltfUrl: string,
  published: unknown = doc,
): { section: HTMLElement; mount: AccessMount } {
  const canvas = h("canvas", {
    attrs: {
      "aria-label": "成像访问演示。轨道弧、太阳、地影、本体和视线来自 Go 采样。地球是自然色示意，明暗按已发表太阳方向，不是温度。simulated，未验证。不是谷歌地球。",
    },
  });
  const viewport = h("div", {
    className: "viewport access-viewport",
    attrs: {
      tabindex: "0",
      role: "application",
      "aria-label": "成像过境视口。空格播放或暂停，左右方向键按已发表样本前后各走一步。聚焦后按 R 重置默认视角。",
    },
  }, [canvas]);
  const status = h("p", {
    className: "gltf-status",
    attrs: { role: "status", "data-state": "loading" },
    text: "正在读取成像访问序列…",
  });
  const readout = h("p", { className: "access-readout", attrs: { role: "status" }, text: "" });
  const sampleStatus = h("p", { className: "access-sample", attrs: { role: "status" }, text: "" });
  const beatLabel = h("p", { className: "info", attrs: { role: "status" }, text: "" });
  const play = h("button", { text: "播放", attrs: { type: "button", "aria-label": "播放成像过境" } });
  const pause = h("button", { className: "ghost", text: "暂停", attrs: { type: "button", "aria-label": "暂停成像过境" } });
  const replay = h("button", { className: "ghost", text: "重播", attrs: { type: "button", "aria-label": "重播成像过境" } });
  const cameraWide = h("button", {
    text: "默认全景",
    attrs: { type: "button", "aria-pressed": "false", "aria-label": "切换到已发表远景全景" },
  });
  const cameraSatellite = h("button", {
    className: "ghost",
    text: "贴近卫星",
    attrs: { type: "button", "aria-pressed": "false", "aria-label": "切换到贴近卫星视角" },
  });
  const cameraReset = h("button", {
    className: "ghost viewport-reset",
    text: "重置视角",
    attrs: { type: "button", "aria-label": "重置成像过境默认视角" },
  });
  const cameraGroup = h("div", { className: "access-camera", attrs: { role: "group", "aria-label": "视口视角" } }, [
    cameraWide,
    cameraSatellite,
    cameraReset,
  ]);
  const resetStatus = h("p", {
    className: "viewport-reset-status",
    attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" },
    text: "",
  });
  const beatButtons = doc.beats.map((beat) =>
    h("button", {
      text: beatLabelText(beat.id),
      attrs: { type: "button", "aria-pressed": "false" },
    }),
  );
  const playbackKeys = h("div", { className: "access-playback", attrs: { "data-access-keys": "true" } }, [
    h("div", { className: "segmented", attrs: { role: "group", "aria-label": "成像过境播放" } }, beatButtons),
    h("div", { className: "access-tabs", attrs: { role: "group", "aria-label": "播放控制" } }, [play, pause, replay]),
    cameraGroup,
    resetStatus,
    beatLabel,
    sampleStatus,
    viewport,
    h("p", { className: "info viewport-honesty", text: ORBIT_VIEWPORT_HONESTY_NOTE }),
  ]);
  const summary = doc.summary;
  const section = h("section", { className: "card card-span-6", attrs: { id: "access" } }, [
    h("h2", { text: "成像过境" }),
    h("p", { className: "info", text: `${doc.lighting.label}。足迹分辨率缺失，不是已验证的 GSD。` }),
    h("details", {}, [
      h("summary", { text: "字段" }),
      h("dl", { className: "meta" }, [
        pair("方案", doc.scheme_id),
        pair("访问", doc.access_id),
        pair("scientific_status", doc.scientific_status),
        pair("output_marking", doc.output_marking),
        pair("node_kind", doc.node_kind),
        pair("光照结论", doc.lighting.label),
      ]),
    ]),
    h("h3", { text: "稳住中点 · Go 摘要" }),
    h("div", { className: "access-summary" }, [
      metric("离底角", `${fixed(summary.off_nadir_rad, 3)} rad`, "已发表"),
      metric("万向架沿迹 / 跨轨", `${fixed(summary.gimbal_along_rad, 3)} / ${fixed(summary.gimbal_cross_rad, 3)} rad`, "assumed 限度内"),
      metric("本体转角", `${fixed(summary.body_slew_rad, 3)} rad`, "与视线分开"),
      metric("本体 +Z 与视线", `${fixed(summary.body_boresight_separation_rad, 3)} rad`, "万向架偏转"),
      metric("样本发电", `${fixed(summary.sample_generation_w, 3)} W`, `巡航同 ψ ${fixed(summary.cruise_generation_w, 3)} W · 变化 ${fixed(summary.generation_change_w, 3)} W`),
      metric("样本功率裕度", `${fixed(summary.sample_power_margin_w, 3)} W`, `巡航同 ψ ${fixed(summary.cruise_power_margin_w, 3)} W · 变化 ${fixed(summary.power_margin_change_w, 3)} W`),
    ]),
    accessExportBar(published),
    playbackKeys,
    status,
    readout,
    h("p", { className: "info", text: "石青弧是日照，暖色弧是地影。白线是视线，短线是本体 +Z。仅在「放大」拍显示示意地面格网，simulated，不是测量影像。视口里的方向光和补光都沿已发表的太阳方向。补光的亮侧是向阳，暗侧是背阴，不另设一盏太阳。地球着色不读这两盏灯。" }),
    h("p", { className: "info", text: "地球是自然色示意，simulated，未验证。陆地不再另染色。明暗和淡淡的晕光只按已发表的太阳方向，一侧较亮、一侧较暗，交界即晨昏线示意。这不是温度，不是地球红外，也不是方案级温度包络。这不是谷歌地球，不使用谷歌影像或商标。影像贴在轨道几何帧上，不是地固坐标（不是 ECEF），没有历元，不编造历元，也不标地名。" }),
    h("details", {}, [
      h("summary", { text: "假定输入" }),
      h(
        "ul",
        { className: "notes" },
        doc.assumed.map((item) => h("li", { text: `${item.name} = ${String(item.value)} ${item.unit} · ${item.source}。${item.note}` })),
      ),
    ]),
    h("details", {}, [
      h("summary", { text: "适用域与注释" }),
      h("p", { className: "info", text: doc.applicability }),
      h("p", { className: "info", text: doc.frame_note }),
      h("p", { className: "info", text: doc.footprint_note }),
      h("p", { className: "info", text: doc.display.note }),
      h(
        "ul",
        { className: "notes" },
        doc.notes.map((note) => h("li", { text: note })),
      ),
    ]),
  ]);
  return {
    section,
    mount: {
      canvas,
      viewport,
      status,
      readout,
      sampleStatus,
      beatLabel,
      play,
      pause,
      replay,
      beatButtons,
      cameraWide,
      cameraSatellite,
      cameraReset,
      cameraGroup,
      resetStatus,
      playbackKeys,
      gltfUrl,
    },
  };
}

export function renderAccessError(message: string): HTMLElement {
  return h("section", { className: "card card-span-6", attrs: { id: "access" } }, [
    h("h2", { text: "成像过境" }),
    h("p", { className: "notice", text: message, attrs: { role: "alert" } }),
  ]);
}

export function writeReadout(readout: HTMLElement, beat: string, phase: string, lines: string[]): void {
  readout.textContent = [`拍：${beat}`, `阶段：${phase}`, ...lines].join("\n");
}

export function writeSampleStatus(sampleStatus: HTMLElement, index: number, total: number, sampleTimeS: number, eclipse: boolean): void {
  const light = eclipse ? "地影" : "日照";
  sampleStatus.textContent = `样本 ${String(index + 1)} / ${String(total)} · t ${sampleTimeS.toFixed(1)} s · ${light}`;
}

function beatLabelText(id: string): string {
  switch (id) {
    case "wide":
      return "远景";
    case "slew":
      return "机动";
    case "settle":
      return "稳住";
    case "magnify":
      return "放大";
    case "pullback":
      return "拉回";
    default:
      return id;
  }
}

function accessExportBar(published: unknown): HTMLElement {
  const copySummary = h("button", {
    className: "ghost",
    text: "复制摘要 Markdown",
    attrs: { type: "button", id: "access-copy-markdown", "aria-label": "复制成像过境摘要 Markdown" },
  });
  const downloadMarkdown = h("button", {
    className: "ghost",
    text: "下载 Markdown",
    attrs: { type: "button", id: "access-download-markdown", "aria-label": "下载成像过境 Markdown 摘要" },
  });
  const downloadCsv = h("button", {
    className: "ghost",
    text: "下载 CSV",
    attrs: { type: "button", id: "access-download-csv", "aria-label": "下载成像过境 CSV 摘要" },
  });
  const status = h("p", {
    className: "access-export-status summary-export-status",
    attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" },
  });
  const failAccessExport = (): void => {
    status.textContent = ACCESS_EXPORT_FAILED_TEXT;
    status.classList.add("mark-gap");
  };
  copySummary.addEventListener("click", () => {
    const host = status;
    void loadAccessExport()
      .then(async (mod) => {
        if (!copySummary.isConnected || status !== host) return;
        const result = await copyText(mod.formatAccessExportMarkdown(published));
        if (!copySummary.isConnected || status !== host) return;
        applyCopyStatus(status, result, "已复制摘要 Markdown");
      })
      .catch(() => {
        if (!copySummary.isConnected || status !== host) return;
        failAccessExport();
      });
  });
  downloadMarkdown.addEventListener("click", () => {
    const host = status;
    void loadAccessExport()
      .then((mod) => {
        if (!downloadMarkdown.isConnected || status !== host) return;
        const name = mod.accessExportMarkdownFilename();
        downloadFixtureFile(name, mod.formatAccessExportMarkdown(published), "text/markdown");
        status.textContent = `已下载 ${name}`;
        status.classList.remove("mark-gap");
      })
      .catch(() => {
        if (!downloadMarkdown.isConnected || status !== host) return;
        failAccessExport();
      });
  });
  downloadCsv.addEventListener("click", () => {
    const host = status;
    void loadAccessExport()
      .then((mod) => {
        if (!downloadCsv.isConnected || status !== host) return;
        const name = mod.accessExportCsvFilename();
        downloadFixtureFile(name, mod.formatAccessExportCsv(published), "text/csv");
        status.textContent = `已下载 ${name}`;
        status.classList.remove("mark-gap");
      })
      .catch(() => {
        if (!downloadCsv.isConnected || status !== host) return;
        failAccessExport();
      });
  });
  return h("div", { className: "access-export summary-export" }, [
    h("div", { className: "access-export-actions summary-export-actions", attrs: { role: "group", "aria-label": "过境只读摘要导出" } }, [
      copySummary,
      downloadMarkdown,
      downloadCsv,
    ]),
    status,
  ]);
}

function pair(term: string, value: string): HTMLElement {
  return h("div", {}, [h("dt", { text: term }), h("dd", { text: value })]);
}

function metric(label: string, value: string, mark: string): HTMLElement {
  return h("p", { className: "metric-line" }, [
    h("span", { text: label }),
    h("strong", { text: value }),
    h("small", { text: mark }),
  ]);
}

function fixed(value: number, digits: number): string {
  return value.toFixed(digits);
}
