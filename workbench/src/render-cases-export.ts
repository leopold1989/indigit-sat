import { h } from "./dom.ts";
import type { ParsedCompare } from "./types.ts";
import { bindCopyButton } from "./clipboard.ts";
import { downloadFixtureFile } from "./download.ts";
import {
  casesExportCsvFilename,
  casesExportMarkdownFilename,
  formatCasesExportCsv,
  formatCasesExportMarkdown,
} from "./ui/cases-export.ts";

/** 命名工况只读摘要导出条。只转写已发表夹具，浏览器不求解。 */

export function casesExportBar(
  readPublished: () => Record<string, ParsedCompare | undefined>,
  requestAllCases: () => void,
): HTMLElement {
  const copySummary = h("button", {
    className: "ghost",
    text: "复制摘要 Markdown",
    attrs: { type: "button", id: "cases-copy-markdown", "aria-label": "复制命名工况摘要 Markdown" },
  });
  const downloadMarkdown = h("button", {
    className: "ghost",
    text: "下载 Markdown",
    attrs: { type: "button", id: "cases-download-markdown", "aria-label": "下载命名工况 Markdown 摘要" },
  });
  const downloadCsv = h("button", {
    className: "ghost",
    text: "下载 CSV",
    attrs: { type: "button", id: "cases-download-csv", "aria-label": "下载命名工况 CSV 摘要" },
  });
  const status = h("p", {
    className: "cases-export-status summary-export-status",
    attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" },
  });
  const published = (): Record<string, ParsedCompare | undefined> => {
    requestAllCases();
    return readPublished();
  };
  bindCopyButton(copySummary, status, () => formatCasesExportMarkdown(published()), "已复制摘要 Markdown");
  downloadMarkdown.addEventListener("click", () => {
    const name = casesExportMarkdownFilename();
    downloadFixtureFile(name, formatCasesExportMarkdown(published()), "text/markdown");
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
  downloadCsv.addEventListener("click", () => {
    const name = casesExportCsvFilename();
    downloadFixtureFile(name, formatCasesExportCsv(published()), "text/csv");
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
  return h("div", { className: "cases-export summary-export" }, [
    h("div", { className: "cases-export-actions summary-export-actions", attrs: { role: "group", "aria-label": "命名工况只读摘要导出" } }, [
      copySummary,
      downloadMarkdown,
      downloadCsv,
    ]),
    status,
  ]);
}
