import {
  formatLaunchExportCsv,
  formatLaunchExportMarkdown,
  launchExportCsvFilename,
  launchExportMarkdownFilename,
} from "./launch-export.ts";
import { mountSummaryExportBar } from "./summary-export-bar.ts";

export interface LaunchExportBarInput {
  text: string;
}

/**
 * 在发射约束卡片挂上只读摘要操作栏。
 * 只转写已经发表的质量、包络、入轨一致性与冻结身份，不重算，不补造。
 */
export function mountLaunchExportBar(host: HTMLElement, input: LaunchExportBarInput): void {
  const published = { text: input.text };
  const markdown = formatLaunchExportMarkdown(published);
  const csv = formatLaunchExportCsv(published);
  mountSummaryExportBar(host, {
    sectionClass: "launch-export",
    groupAriaLabel: "发射约束只读摘要导出",
    copyId: "launch-copy-markdown",
    copyAriaLabel: "复制发射约束摘要 Markdown",
    downloadMarkdownId: "launch-download-markdown",
    downloadMarkdownAriaLabel: "下载发射约束 Markdown 摘要",
    downloadCsvId: "launch-download-csv",
    downloadCsvAriaLabel: "下载发射约束 CSV 摘要",
    readMarkdown: () => markdown,
    readCsv: () => csv,
    markdownFilename: launchExportMarkdownFilename,
    csvFilename: launchExportCsvFilename,
  });
}
