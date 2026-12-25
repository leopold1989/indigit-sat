import { bindCopyButton } from "../clipboard.ts";
import { h } from "../dom.ts";
import { downloadFixtureFile } from "../download.ts";
import {
  formatReferenceEclipseExportCsv,
  formatReferenceEclipseExportMarkdown,
  referenceEclipseExportCsvFilename,
  referenceEclipseExportMarkdownFilename,
} from "./reference-eclipse-export.ts";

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
  const copySummary = h("button", {
    className: "ghost",
    text: "复制摘要 Markdown",
    attrs: { type: "button", id: "reference-eclipse-copy-markdown", "aria-label": "复制地影参考摘要 Markdown" },
  });
  const downloadMarkdown = h("button", {
    className: "ghost",
    text: "下载 Markdown",
    attrs: { type: "button", id: "reference-eclipse-download-markdown", "aria-label": "下载地影参考 Markdown 摘要" },
  });
  const downloadCsv = h("button", {
    className: "ghost",
    text: "下载 CSV",
    attrs: { type: "button", id: "reference-eclipse-download-csv", "aria-label": "下载地影参考 CSV 摘要" },
  });
  const status = h("p", {
    className: "reference-eclipse-export-status",
    attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" },
  });
  bindCopyButton(copySummary, status, () => markdown, "已复制摘要 Markdown");
  downloadMarkdown.addEventListener("click", () => {
    const name = referenceEclipseExportMarkdownFilename();
    downloadFixtureFile(name, markdown, "text/markdown");
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
  downloadCsv.addEventListener("click", () => {
    const name = referenceEclipseExportCsvFilename();
    downloadFixtureFile(name, csv, "text/csv");
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
  host.replaceChildren(
    h("div", { className: "reference-eclipse-export" }, [
      h("div", { className: "reference-eclipse-export-actions", attrs: { role: "group", "aria-label": "地影参考只读摘要导出" } }, [
        copySummary,
        downloadMarkdown,
        downloadCsv,
      ]),
      status,
    ]),
  );
}
