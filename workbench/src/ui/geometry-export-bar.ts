import { bindCopyButton } from "../clipboard.ts";
import { h } from "../dom.ts";
import { downloadFixtureFile } from "../download.ts";
import { fetchFixtureText } from "../load-fixture.ts";
import {
  formatGeometryExportCsv,
  formatGeometryExportMarkdown,
  geometryExportCsvFilename,
  geometryExportMarkdownFilename,
} from "./geometry-export.ts";

export interface GeometryExportSideInput {
  scheme: unknown;
  id: string;
  frozen_identity: string;
  source_sha256: string;
  gltf_path: string;
}

export interface GeometryExportBarInput {
  scheme_a: GeometryExportSideInput;
  scheme_b: GeometryExportSideInput;
}

interface GeometryExportPublished {
  scheme_a: GeometryExportSideInput & { gltf?: unknown };
  scheme_b: GeometryExportSideInput & { gltf?: unknown };
}

/**
 * 在方案几何卡片挂上只读摘要操作栏。
 * 只读取已经发表的方案 JSON 与 glTF 原文，不加载 Three.js，不重算几何。
 */
export function mountGeometryExportBar(host: HTMLElement, input: GeometryExportBarInput): void {
  const published: GeometryExportPublished = {
    scheme_a: { ...input.scheme_a },
    scheme_b: { ...input.scheme_b },
  };
  let markdown = formatGeometryExportMarkdown(published);
  let csv = formatGeometryExportCsv(published);
  const ready = loadPublishedGltf(published).then(() => {
    markdown = formatGeometryExportMarkdown(published);
    csv = formatGeometryExportCsv(published);
  });
  const copySummary = h("button", {
    className: "ghost",
    text: "复制摘要 Markdown",
    attrs: { type: "button", id: "geometry-copy-markdown", "aria-label": "复制方案几何摘要 Markdown" },
  });
  const downloadMarkdown = h("button", {
    className: "ghost",
    text: "下载 Markdown",
    attrs: { type: "button", id: "geometry-download-markdown", "aria-label": "下载方案几何 Markdown 摘要" },
  });
  const downloadCsv = h("button", {
    className: "ghost",
    text: "下载 CSV",
    attrs: { type: "button", id: "geometry-download-csv", "aria-label": "下载方案几何 CSV 摘要" },
  });
  const status = h("p", {
    className: "geometry-export-status",
    attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" },
  });
  bindCopyButton(copySummary, status, () => markdown, "已复制摘要 Markdown");
  downloadMarkdown.addEventListener("click", () => {
    void ready.then(() => {
      const name = geometryExportMarkdownFilename();
      downloadFixtureFile(name, markdown, "text/markdown");
      status.textContent = `已下载 ${name}`;
      status.classList.remove("mark-gap");
    });
  });
  downloadCsv.addEventListener("click", () => {
    void ready.then(() => {
      const name = geometryExportCsvFilename();
      downloadFixtureFile(name, csv, "text/csv");
      status.textContent = `已下载 ${name}`;
      status.classList.remove("mark-gap");
    });
  });
  host.replaceChildren(
    h("div", { className: "geometry-export" }, [
      h("div", { className: "geometry-export-actions", attrs: { role: "group", "aria-label": "方案几何只读摘要导出" } }, [
        copySummary,
        downloadMarkdown,
        downloadCsv,
      ]),
      status,
    ]),
  );
  void ready;
}

async function loadPublishedGltf(published: GeometryExportPublished): Promise<void> {
  await Promise.all([loadSideGltf(published.scheme_a), loadSideGltf(published.scheme_b)]);
}

async function loadSideGltf(side: GeometryExportSideInput & { gltf?: unknown }): Promise<void> {
  try {
    const text = await fetchFixtureText(side.gltf_path);
    side.gltf = JSON.parse(text) as unknown;
  } catch {
    side.gltf = undefined;
  }
}
