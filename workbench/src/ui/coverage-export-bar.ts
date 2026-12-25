import { bindCopyButton } from "../clipboard.ts";
import { h } from "../dom.ts";
import { downloadFixtureFile } from "../download.ts";
import {
  formatCoverageExportCsv,
  formatCoverageExportMarkdown,
  coverageExportCsvFilename,
  coverageExportMarkdownFilename,
} from "./coverage-export.ts";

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
  const copySummary = h("button", {
    className: "ghost",
    text: "复制摘要 Markdown",
    attrs: { type: "button", id: "coverage-copy-markdown", "aria-label": "复制覆盖与重访摘要 Markdown" },
  });
  const downloadMarkdown = h("button", {
    className: "ghost",
    text: "下载 Markdown",
    attrs: { type: "button", id: "coverage-download-markdown", "aria-label": "下载覆盖与重访 Markdown 摘要" },
  });
  const downloadCsv = h("button", {
    className: "ghost",
    text: "下载 CSV",
    attrs: { type: "button", id: "coverage-download-csv", "aria-label": "下载覆盖与重访 CSV 摘要" },
  });
  const status = h("p", {
    className: "coverage-export-status",
    attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" },
  });
  bindCopyButton(copySummary, status, () => markdown, "已复制摘要 Markdown");
  downloadMarkdown.addEventListener("click", () => {
    const name = coverageExportMarkdownFilename();
    downloadFixtureFile(name, markdown, "text/markdown");
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
  downloadCsv.addEventListener("click", () => {
    const name = coverageExportCsvFilename();
    downloadFixtureFile(name, csv, "text/csv");
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
  host.replaceChildren(
    h("div", { className: "coverage-export" }, [
      h("div", { className: "coverage-export-actions", attrs: { role: "group", "aria-label": "覆盖与重访只读摘要导出" } }, [
        copySummary,
        downloadMarkdown,
        downloadCsv,
      ]),
      status,
    ]),
  );
}
