import {
  formatValidationExportCsv,
  formatValidationExportMarkdown,
  validationExportCsvFilename,
  validationExportMarkdownFilename,
} from "./validation-export.ts";
import { mountSummaryExportBar } from "./summary-export-bar.ts";

export interface ValidationExportBarInput {
  text: string;
}

/**
 * 在验证清单卡片挂上只读摘要操作栏。
 * 只转写已经发表的台账头、方案冻结身份与清单行，不重算，不补造。
 */
export function mountValidationExportBar(host: HTMLElement, input: ValidationExportBarInput): void {
  const published = { text: input.text };
  const markdown = formatValidationExportMarkdown(published);
  const csv = formatValidationExportCsv(published);
  mountSummaryExportBar(host, {
    sectionClass: "validation-export",
    groupAriaLabel: "验证清单只读摘要导出",
    copyId: "validation-copy-markdown",
    copyAriaLabel: "复制验证清单摘要 Markdown",
    downloadMarkdownId: "validation-download-markdown",
    downloadMarkdownAriaLabel: "下载验证清单 Markdown 摘要",
    downloadCsvId: "validation-download-csv",
    downloadCsvAriaLabel: "下载验证清单 CSV 摘要",
    readMarkdown: () => markdown,
    readCsv: () => csv,
    markdownFilename: validationExportMarkdownFilename,
    csvFilename: validationExportCsvFilename,
  });
}
