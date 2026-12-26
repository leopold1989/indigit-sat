/** `#access` 拍标签、摘要指标与只读导出条。只呈现已发表字段，不求解。 */

import { applyCopyStatus, copyText } from "./clipboard.ts";
import { h } from "./dom.ts";
import { downloadFixtureFile } from "./download.ts";
import { lazyImport } from "./lazy-export-bind.ts";

const ACCESS_EXPORT_FAILED_TEXT = "过境摘要没有载入。这里不编造数字，也不写出替代内容。";
const loadAccessExport = lazyImport(() => import("./ui/access-export.ts"));

export function beatLabelText(id: string): string {
  switch (id) {
    case "wide":
      return "远景";
    case "slew":
      return "机动";
    case "settle":
      return "稳住";
    case "magnify":
      return "放大";
    case "pullback":
      return "拉回";
    default:
      return id;
  }
}

export function accessExportBar(published: unknown): HTMLElement {
  const copySummary = h("button", {
    className: "ghost",
    text: "复制摘要 Markdown",
    attrs: { type: "button", id: "access-copy-markdown", "aria-label": "复制成像过境摘要 Markdown" },
  });
  const downloadMarkdown = h("button", {
    className: "ghost",
    text: "下载 Markdown",
    attrs: { type: "button", id: "access-download-markdown", "aria-label": "下载成像过境 Markdown 摘要" },
  });
  const downloadCsv = h("button", {
    className: "ghost",
    text: "下载 CSV",
    attrs: { type: "button", id: "access-download-csv", "aria-label": "下载成像过境 CSV 摘要" },
  });
  const status = h("p", {
    className: "access-export-status summary-export-status",
    attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" },
  });
  const failAccessExport = (): void => {
    status.textContent = ACCESS_EXPORT_FAILED_TEXT;
    status.classList.add("mark-gap");
  };
  copySummary.addEventListener("click", () => {
    const host = status;
    void loadAccessExport()
      .then(async (mod) => {
        if (!copySummary.isConnected || status !== host) return;
        const result = await copyText(mod.formatAccessExportMarkdown(published));
        if (!copySummary.isConnected || status !== host) return;
        applyCopyStatus(status, result, "已复制摘要 Markdown");
      })
      .catch(() => {
        if (!copySummary.isConnected || status !== host) return;
        failAccessExport();
      });
  });
  downloadMarkdown.addEventListener("click", () => {
    const host = status;
    void loadAccessExport()
      .then((mod) => {
        if (!downloadMarkdown.isConnected || status !== host) return;
        const name = mod.accessExportMarkdownFilename();
        downloadFixtureFile(name, mod.formatAccessExportMarkdown(published), "text/markdown");
        status.textContent = `已下载 ${name}`;
        status.classList.remove("mark-gap");
      })
      .catch(() => {
        if (!downloadMarkdown.isConnected || status !== host) return;
        failAccessExport();
      });
  });
  downloadCsv.addEventListener("click", () => {
    const host = status;
    void loadAccessExport()
      .then((mod) => {
        if (!downloadCsv.isConnected || status !== host) return;
        const name = mod.accessExportCsvFilename();
        downloadFixtureFile(name, mod.formatAccessExportCsv(published), "text/csv");
        status.textContent = `已下载 ${name}`;
        status.classList.remove("mark-gap");
      })
      .catch(() => {
        if (!downloadCsv.isConnected || status !== host) return;
        failAccessExport();
      });
  });
  return h("div", { className: "access-export summary-export" }, [
    h("div", { className: "access-export-actions summary-export-actions", attrs: { role: "group", "aria-label": "过境只读摘要导出" } }, [
      copySummary,
      downloadMarkdown,
      downloadCsv,
    ]),
    status,
  ]);
}

export function pair(term: string, value: string): HTMLElement {
  return h("div", {}, [h("dt", { text: term }), h("dd", { text: value })]);
}

export function metric(label: string, value: string, mark: string): HTMLElement {
  return h("p", { className: "metric-line" }, [
    h("span", { text: label }),
    h("strong", { text: value }),
    h("small", { text: mark }),
  ]);
}

export function fixed(value: number, digits: number): string {
  return value.toFixed(digits);
}
