import { bindCopyButton } from "../clipboard.ts";
import { h } from "../dom.ts";
import { downloadFixtureFile } from "../download.ts";
import {
  formatISLExportCsv,
  formatISLExportMarkdown,
  islExportCsvFilename,
  islExportMarkdownFilename,
} from "./isl-export.ts";

export interface ISLExportBarInput {
  text: string;
}

/**
 * 在星间视线卡片挂上只读摘要操作栏。
 * 只转写已经发表的方案轨道、链路距离、地球遮挡与冻结身份，不重算，不补造。
 */
export function mountISLExportBar(host: HTMLElement, input: ISLExportBarInput): void {
  const published = { text: input.text };
  const markdown = formatISLExportMarkdown(published);
  const csv = formatISLExportCsv(published);
  const copySummary = h("button", {
    className: "ghost",
    text: "复制摘要 Markdown",
    attrs: { type: "button", id: "isl-copy-markdown", "aria-label": "复制星间视线摘要 Markdown" },
  });
  const downloadMarkdown = h("button", {
    className: "ghost",
    text: "下载 Markdown",
    attrs: { type: "button", id: "isl-download-markdown", "aria-label": "下载星间视线 Markdown 摘要" },
  });
  const downloadCsv = h("button", {
    className: "ghost",
    text: "下载 CSV",
    attrs: { type: "button", id: "isl-download-csv", "aria-label": "下载星间视线 CSV 摘要" },
  });
  const status = h("p", {
    className: "isl-export-status",
    attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" },
  });
  bindCopyButton(copySummary, status, () => markdown, "已复制摘要 Markdown");
  downloadMarkdown.addEventListener("click", () => {
    const name = islExportMarkdownFilename();
    downloadFixtureFile(name, markdown, "text/markdown");
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
  downloadCsv.addEventListener("click", () => {
    const name = islExportCsvFilename();
    downloadFixtureFile(name, csv, "text/csv");
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
  host.replaceChildren(
    h("div", { className: "isl-export" }, [
      h("div", { className: "isl-export-actions", attrs: { role: "group", "aria-label": "星间视线只读摘要导出" } }, [
        copySummary,
        downloadMarkdown,
        downloadCsv,
      ]),
      status,
    ]),
  );
}
