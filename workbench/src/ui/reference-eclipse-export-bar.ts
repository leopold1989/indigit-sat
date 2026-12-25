import {
  formatReferenceEclipseExportCsv,
  formatReferenceEclipseExportMarkdown,
  referenceEclipseExportCsvFilename,
  referenceEclipseExportMarkdownFilename,
} from "./reference-eclipse-export.ts";
import { mountSummaryExportBar } from "./summary-export-bar.ts";

export interface ReferenceEclipseExportBarInput {
  text: string;
}

/**
 * 在地影参考卡片挂上只读摘要操作栏。
 * 只转写已经发表的圆柱本影、参考圆锥本影与冻结身份，不重算，不补造。
 */
export function mountReferenceEclipseExportBar(host: HTMLElement, input: ReferenceEclipseExportBarInput): void {
  const published = { text: input.text };
  const markdown = formatReferenceEclipseExportMarkdown(published);
  const csv = formatReferenceEclipseExportCsv(published);
  mountSummaryExportBar(host, {
    sectionClass: "reference-eclipse-export",
    groupAriaLabel: "地影参考只读摘要导出",
    copyId: "reference-eclipse-copy-markdown",
    copyAriaLabel: "复制地影参考摘要 Markdown",
    downloadMarkdownId: "reference-eclipse-download-markdown",
    downloadMarkdownAriaLabel: "下载地影参考 Markdown 摘要",
    downloadCsvId: "reference-eclipse-download-csv",
    downloadCsvAriaLabel: "下载地影参考 CSV 摘要",
    readMarkdown: () => markdown,
    readCsv: () => csv,
    markdownFilename: referenceEclipseExportMarkdownFilename,
    csvFilename: referenceEclipseExportCsvFilename,
  });
}
