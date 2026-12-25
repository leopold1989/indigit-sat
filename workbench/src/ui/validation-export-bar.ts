import { bindCopyButton } from "../clipboard.ts";
import { h } from "../dom.ts";
import { downloadFixtureFile } from "../download.ts";
import {
  formatValidationExportCsv,
  formatValidationExportMarkdown,
  validationExportCsvFilename,
  validationExportMarkdownFilename,
} from "./validation-export.ts";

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
  const copySummary = h("button", {
    className: "ghost",
    text: "复制摘要 Markdown",
    attrs: { type: "button", id: "validation-copy-markdown", "aria-label": "复制验证清单摘要 Markdown" },
  });
  const downloadMarkdown = h("button", {
    className: "ghost",
    text: "下载 Markdown",
    attrs: { type: "button", id: "validation-download-markdown", "aria-label": "下载验证清单 Markdown 摘要" },
  });
  const downloadCsv = h("button", {
    className: "ghost",
    text: "下载 CSV",
    attrs: { type: "button", id: "validation-download-csv", "aria-label": "下载验证清单 CSV 摘要" },
  });
  const status = h("p", {
    className: "validation-export-status",
    attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" },
  });
  bindCopyButton(copySummary, status, () => markdown, "已复制摘要 Markdown");
  downloadMarkdown.addEventListener("click", () => {
    const name = validationExportMarkdownFilename();
    downloadFixtureFile(name, markdown, "text/markdown");
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
  downloadCsv.addEventListener("click", () => {
    const name = validationExportCsvFilename();
    downloadFixtureFile(name, csv, "text/csv");
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
  host.replaceChildren(
    h("div", { className: "validation-export" }, [
      h("div", { className: "validation-export-actions", attrs: { role: "group", "aria-label": "验证清单只读摘要导出" } }, [
        copySummary,
        downloadMarkdown,
        downloadCsv,
      ]),
      status,
    ]),
  );
}
