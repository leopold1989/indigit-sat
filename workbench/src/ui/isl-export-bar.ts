import {
  formatISLExportCsv,
  formatISLExportMarkdown,
  islExportCsvFilename,
  islExportMarkdownFilename,
} from "./isl-export.ts";
import { mountSummaryExportBar } from "./summary-export-bar.ts";

export interface ISLExportBarInput {
  text: string;
}

/**
 * 在星间视线卡片挂上只读摘要操作栏。
 * 只转写已经发表的方案轨道、链路距离、地球遮挡与冻结身份，不重算，不补造。
 */
export function mountISLExportBar(host: HTMLElement, input: ISLExportBarInput): void {
  const published = { text: input.text };
  const markdown = formatISLExportMarkdown(published);
  const csv = formatISLExportCsv(published);
  mountSummaryExportBar(host, {
    sectionClass: "isl-export",
    groupAriaLabel: "星间视线只读摘要导出",
    copyId: "isl-copy-markdown",
    copyAriaLabel: "复制星间视线摘要 Markdown",
    downloadMarkdownId: "isl-download-markdown",
    downloadMarkdownAriaLabel: "下载星间视线 Markdown 摘要",
    downloadCsvId: "isl-download-csv",
    downloadCsvAriaLabel: "下载星间视线 CSV 摘要",
    readMarkdown: () => markdown,
    readCsv: () => csv,
    markdownFilename: islExportMarkdownFilename,
    csvFilename: islExportCsvFilename,
  });
}
