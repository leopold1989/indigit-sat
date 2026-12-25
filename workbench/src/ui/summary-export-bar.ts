import { bindCopyButton } from "../clipboard.ts";
import { h } from "../dom.ts";
import { downloadFixtureFile } from "../download.ts";

export const SUMMARY_EXPORT_CLASS = "summary-export";
export const SUMMARY_EXPORT_ACTIONS_CLASS = "summary-export-actions";
export const SUMMARY_EXPORT_STATUS_CLASS = "summary-export-status";

export interface SummaryExportBarSpec {
  sectionClass: string;
  groupAriaLabel: string;
  copyId: string;
  copyAriaLabel: string;
  downloadMarkdownId: string;
  downloadMarkdownAriaLabel: string;
  downloadCsvId: string;
  downloadCsvAriaLabel: string;
  readMarkdown: () => string;
  readCsv: () => string;
  markdownFilename: () => string;
  csvFilename: () => string;
  beforeDownload?: () => Promise<void>;
}

/**
 * 挂上只读摘要操作栏：复制 Markdown、下载 Markdown、下载 CSV，并用 aria-live 回报状态。
 * 各分区自己提供按钮 id、可访问名称、文件名与已发表正文，不重算，不补造。
 */
export function mountSummaryExportBar(host: HTMLElement, spec: SummaryExportBarSpec): void {
  host.replaceChildren(summaryExportBar(spec));
}

export function summaryExportBar(spec: SummaryExportBarSpec): HTMLElement {
  const copySummary = h("button", {
    className: "ghost",
    text: "复制摘要 Markdown",
    attrs: { type: "button", id: spec.copyId, "aria-label": spec.copyAriaLabel },
  });
  const downloadMarkdown = h("button", {
    className: "ghost",
    text: "下载 Markdown",
    attrs: { type: "button", id: spec.downloadMarkdownId, "aria-label": spec.downloadMarkdownAriaLabel },
  });
  const downloadCsv = h("button", {
    className: "ghost",
    text: "下载 CSV",
    attrs: { type: "button", id: spec.downloadCsvId, "aria-label": spec.downloadCsvAriaLabel },
  });
  const status = h("p", {
    className: `${spec.sectionClass}-status ${SUMMARY_EXPORT_STATUS_CLASS}`,
    attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" },
  });
  bindCopyButton(copySummary, status, spec.readMarkdown, "已复制摘要 Markdown");
  downloadMarkdown.addEventListener("click", () => {
    void runDownload(spec.beforeDownload, () => {
      const name = spec.markdownFilename();
      downloadFixtureFile(name, spec.readMarkdown(), "text/markdown");
      status.textContent = `已下载 ${name}`;
      status.classList.remove("mark-gap");
    });
  });
  downloadCsv.addEventListener("click", () => {
    void runDownload(spec.beforeDownload, () => {
      const name = spec.csvFilename();
      downloadFixtureFile(name, spec.readCsv(), "text/csv");
      status.textContent = `已下载 ${name}`;
      status.classList.remove("mark-gap");
    });
  });
  return h("div", { className: `${spec.sectionClass} ${SUMMARY_EXPORT_CLASS}` }, [
    h("div", {
      className: `${spec.sectionClass}-actions ${SUMMARY_EXPORT_ACTIONS_CLASS}`,
      attrs: { role: "group", "aria-label": spec.groupAriaLabel },
    }, [
      copySummary,
      downloadMarkdown,
      downloadCsv,
    ]),
    status,
  ]);
}

async function runDownload(beforeDownload: (() => Promise<void>) | undefined, write: () => void): Promise<void> {
  if (beforeDownload !== undefined) await beforeDownload();
  write();
}
