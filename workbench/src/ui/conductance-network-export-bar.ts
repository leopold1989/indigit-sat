import {
  conductanceNetworkExportCsvFilename,
  conductanceNetworkExportMarkdownFilename,
  formatConductanceNetworkExportCsv,
  formatConductanceNetworkExportMarkdown,
} from "./conductance-network-export.ts";
import { mountSummaryExportBar } from "./summary-export-bar.ts";

export interface ConductanceNetworkExportBarInput {
  text: string;
}

/**
 * 在导热网络卡片挂上只读摘要操作栏。
 * 只转写已经发表的对照头、方案冻结身份与对照行，不重算，不补造。
 */
export function mountConductanceNetworkExportBar(host: HTMLElement, input: ConductanceNetworkExportBarInput): void {
  const published = { text: input.text };
  const markdown = formatConductanceNetworkExportMarkdown(published);
  const csv = formatConductanceNetworkExportCsv(published);
  mountSummaryExportBar(host, {
    sectionClass: "conductance-network-export",
    groupAriaLabel: "导热网络只读摘要导出",
    copyId: "conductance-network-copy-markdown",
    copyAriaLabel: "复制导热网络摘要 Markdown",
    downloadMarkdownId: "conductance-network-download-markdown",
    downloadMarkdownAriaLabel: "下载导热网络 Markdown 摘要",
    downloadCsvId: "conductance-network-download-csv",
    downloadCsvAriaLabel: "下载导热网络 CSV 摘要",
    readMarkdown: () => markdown,
    readCsv: () => csv,
    markdownFilename: conductanceNetworkExportMarkdownFilename,
    csvFilename: conductanceNetworkExportCsvFilename,
  });
}
