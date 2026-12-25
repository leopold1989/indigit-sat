import { bindCopyButton } from "../clipboard.ts";
import { h } from "../dom.ts";
import { downloadFixtureFile } from "../download.ts";
import {
  formatProvenanceExportCsv,
  formatProvenanceExportMarkdown,
  provenanceExportCsvFilename,
  provenanceExportMarkdownFilename,
} from "./provenance-export.ts";

export interface ProvenanceExportSideInput {
  id: string;
  frozen_identity: string;
  source_sha256: string;
}

export interface ProvenanceExportBarInput {
  items: unknown[];
  scheme_a: ProvenanceExportSideInput;
  scheme_b: ProvenanceExportSideInput;
  output_marking: string;
  scientific_status: string;
}

/**
 * 在来源账本卡片挂上只读摘要操作栏。
 * 只转写已经发表的来源条目与冻结身份，不重算，不补造。
 */
export function mountProvenanceExportBar(host: HTMLElement, input: ProvenanceExportBarInput): void {
  const published = {
    items: input.items,
    scheme_a: input.scheme_a,
    scheme_b: input.scheme_b,
    output_marking: input.output_marking,
    scientific_status: input.scientific_status,
  };
  const markdown = formatProvenanceExportMarkdown(published);
  const csv = formatProvenanceExportCsv(published);
  const copySummary = h("button", {
    className: "ghost",
    text: "复制摘要 Markdown",
    attrs: { type: "button", id: "provenance-copy-markdown", "aria-label": "复制来源账本摘要 Markdown" },
  });
  const downloadMarkdown = h("button", {
    className: "ghost",
    text: "下载 Markdown",
    attrs: { type: "button", id: "provenance-download-markdown", "aria-label": "下载来源账本 Markdown 摘要" },
  });
  const downloadCsv = h("button", {
    className: "ghost",
    text: "下载 CSV",
    attrs: { type: "button", id: "provenance-download-csv", "aria-label": "下载来源账本 CSV 摘要" },
  });
  const status = h("p", {
    className: "provenance-export-status",
    attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" },
  });
  bindCopyButton(copySummary, status, () => markdown, "已复制摘要 Markdown");
  downloadMarkdown.addEventListener("click", () => {
    const name = provenanceExportMarkdownFilename();
    downloadFixtureFile(name, markdown, "text/markdown");
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
  downloadCsv.addEventListener("click", () => {
    const name = provenanceExportCsvFilename();
    downloadFixtureFile(name, csv, "text/csv");
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
  host.replaceChildren(
    h("div", { className: "provenance-export" }, [
      h("div", { className: "provenance-export-actions", attrs: { role: "group", "aria-label": "来源账本只读摘要导出" } }, [
        copySummary,
        downloadMarkdown,
        downloadCsv,
      ]),
      status,
    ]),
  );
}
