import {
  formatProvenanceExportCsv,
  formatProvenanceExportMarkdown,
  provenanceExportCsvFilename,
  provenanceExportMarkdownFilename,
} from "./provenance-export.ts";
import { mountSummaryExportBar } from "./summary-export-bar.ts";

export interface ProvenanceExportSideInput {
  id: string;
  frozen_identity: string;
  source_sha256: string;
}

export interface ProvenanceExportBarInput {
  items: unknown[];
  scheme_a: ProvenanceExportSideInput;
  scheme_b: ProvenanceExportSideInput;
  output_marking: string;
  scientific_status: string;
}

/**
 * 在来源账本卡片挂上只读摘要操作栏。
 * 只转写已经发表的来源条目与冻结身份，不重算，不补造。
 */
export function mountProvenanceExportBar(host: HTMLElement, input: ProvenanceExportBarInput): void {
  const published = {
    items: input.items,
    scheme_a: input.scheme_a,
    scheme_b: input.scheme_b,
    output_marking: input.output_marking,
    scientific_status: input.scientific_status,
  };
  const markdown = formatProvenanceExportMarkdown(published);
  const csv = formatProvenanceExportCsv(published);
  mountSummaryExportBar(host, {
    sectionClass: "provenance-export",
    groupAriaLabel: "来源账本只读摘要导出",
    copyId: "provenance-copy-markdown",
    copyAriaLabel: "复制来源账本摘要 Markdown",
    downloadMarkdownId: "provenance-download-markdown",
    downloadMarkdownAriaLabel: "下载来源账本 Markdown 摘要",
    downloadCsvId: "provenance-download-csv",
    downloadCsvAriaLabel: "下载来源账本 CSV 摘要",
    readMarkdown: () => markdown,
    readCsv: () => csv,
    markdownFilename: provenanceExportMarkdownFilename,
    csvFilename: provenanceExportCsvFilename,
  });
}
