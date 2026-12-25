import { bindCopyButton } from "../clipboard.ts";
import { h } from "../dom.ts";
import { downloadFixtureFile } from "../download.ts";
import {
  conductanceNetworkExportCsvFilename,
  conductanceNetworkExportMarkdownFilename,
  formatConductanceNetworkExportCsv,
  formatConductanceNetworkExportMarkdown,
} from "./conductance-network-export.ts";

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
  const copySummary = h("button", {
    className: "ghost",
    text: "复制摘要 Markdown",
    attrs: { type: "button", id: "conductance-network-copy-markdown", "aria-label": "复制导热网络摘要 Markdown" },
  });
  const downloadMarkdown = h("button", {
    className: "ghost",
    text: "下载 Markdown",
    attrs: { type: "button", id: "conductance-network-download-markdown", "aria-label": "下载导热网络 Markdown 摘要" },
  });
  const downloadCsv = h("button", {
    className: "ghost",
    text: "下载 CSV",
    attrs: { type: "button", id: "conductance-network-download-csv", "aria-label": "下载导热网络 CSV 摘要" },
  });
  const status = h("p", {
    className: "conductance-network-export-status",
    attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" },
  });
  bindCopyButton(copySummary, status, () => markdown, "已复制摘要 Markdown");
  downloadMarkdown.addEventListener("click", () => {
    const name = conductanceNetworkExportMarkdownFilename();
    downloadFixtureFile(name, markdown, "text/markdown");
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
  downloadCsv.addEventListener("click", () => {
    const name = conductanceNetworkExportCsvFilename();
    downloadFixtureFile(name, csv, "text/csv");
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
  host.replaceChildren(
    h("div", { className: "conductance-network-export" }, [
      h("div", { className: "conductance-network-export-actions", attrs: { role: "group", "aria-label": "导热网络只读摘要导出" } }, [
        copySummary,
        downloadMarkdown,
        downloadCsv,
      ]),
      status,
    ]),
  );
}
