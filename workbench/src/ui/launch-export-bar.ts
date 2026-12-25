import { bindCopyButton } from "../clipboard.ts";
import { h } from "../dom.ts";
import { downloadFixtureFile } from "../download.ts";
import {
  formatLaunchExportCsv,
  formatLaunchExportMarkdown,
  launchExportCsvFilename,
  launchExportMarkdownFilename,
} from "./launch-export.ts";

export interface LaunchExportBarInput {
  text: string;
}

/**
 * 在发射约束卡片挂上只读摘要操作栏。
 * 只转写已经发表的质量、包络、入轨一致性与冻结身份，不重算，不补造。
 */
export function mountLaunchExportBar(host: HTMLElement, input: LaunchExportBarInput): void {
  const published = { text: input.text };
  const markdown = formatLaunchExportMarkdown(published);
  const csv = formatLaunchExportCsv(published);
  const copySummary = h("button", {
    className: "ghost",
    text: "复制摘要 Markdown",
    attrs: { type: "button", id: "launch-copy-markdown", "aria-label": "复制发射约束摘要 Markdown" },
  });
  const downloadMarkdown = h("button", {
    className: "ghost",
    text: "下载 Markdown",
    attrs: { type: "button", id: "launch-download-markdown", "aria-label": "下载发射约束 Markdown 摘要" },
  });
  const downloadCsv = h("button", {
    className: "ghost",
    text: "下载 CSV",
    attrs: { type: "button", id: "launch-download-csv", "aria-label": "下载发射约束 CSV 摘要" },
  });
  const status = h("p", {
    className: "launch-export-status",
    attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" },
  });
  bindCopyButton(copySummary, status, () => markdown, "已复制摘要 Markdown");
  downloadMarkdown.addEventListener("click", () => {
    const name = launchExportMarkdownFilename();
    downloadFixtureFile(name, markdown, "text/markdown");
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
  downloadCsv.addEventListener("click", () => {
    const name = launchExportCsvFilename();
    downloadFixtureFile(name, csv, "text/csv");
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
  host.replaceChildren(
    h("div", { className: "launch-export" }, [
      h("div", { className: "launch-export-actions", attrs: { role: "group", "aria-label": "发射约束只读摘要导出" } }, [
        copySummary,
        downloadMarkdown,
        downloadCsv,
      ]),
      status,
    ]),
  );
}
