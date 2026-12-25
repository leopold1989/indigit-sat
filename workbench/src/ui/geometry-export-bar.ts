import { fetchFixtureText } from "../load-fixture.ts";
import {
  formatGeometryExportCsv,
  formatGeometryExportMarkdown,
  geometryExportCsvFilename,
  geometryExportMarkdownFilename,
} from "./geometry-export.ts";
import { mountSummaryExportBar } from "./summary-export-bar.ts";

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
  mountSummaryExportBar(host, {
    sectionClass: "geometry-export",
    groupAriaLabel: "方案几何只读摘要导出",
    copyId: "geometry-copy-markdown",
    copyAriaLabel: "复制方案几何摘要 Markdown",
    downloadMarkdownId: "geometry-download-markdown",
    downloadMarkdownAriaLabel: "下载方案几何 Markdown 摘要",
    downloadCsvId: "geometry-download-csv",
    downloadCsvAriaLabel: "下载方案几何 CSV 摘要",
    readMarkdown: () => markdown,
    readCsv: () => csv,
    markdownFilename: geometryExportMarkdownFilename,
    csvFilename: geometryExportCsvFilename,
    beforeDownload: () => ready,
  });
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
