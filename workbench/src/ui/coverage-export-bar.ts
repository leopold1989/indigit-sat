import {
  formatCoverageExportCsv,
  formatCoverageExportMarkdown,
  coverageExportCsvFilename,
  coverageExportMarkdownFilename,
} from "./coverage-export.ts";
import { mountSummaryExportBar } from "./summary-export-bar.ts";

export interface CoverageExportBarInput {
  text: string;
}

/**
 * 在覆盖与重访卡片挂上只读摘要操作栏。
 * 只转写已经发表的区域结论、太阳高度、重访间隔与冻结身份，不重算，不补造。
 */
export function mountCoverageExportBar(host: HTMLElement, input: CoverageExportBarInput): void {
  const published = { text: input.text };
  const markdown = formatCoverageExportMarkdown(published);
  const csv = formatCoverageExportCsv(published);
  mountSummaryExportBar(host, {
    sectionClass: "coverage-export",
    groupAriaLabel: "覆盖与重访只读摘要导出",
    copyId: "coverage-copy-markdown",
    copyAriaLabel: "复制覆盖与重访摘要 Markdown",
    downloadMarkdownId: "coverage-download-markdown",
    downloadMarkdownAriaLabel: "下载覆盖与重访 Markdown 摘要",
    downloadCsvId: "coverage-download-csv",
    downloadCsvAriaLabel: "下载覆盖与重访 CSV 摘要",
    readMarkdown: () => markdown,
    readCsv: () => csv,
    markdownFilename: coverageExportMarkdownFilename,
    csvFilename: coverageExportCsvFilename,
  });
}
