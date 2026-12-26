import { FACTOR_FILTER_ALL, filterFactors } from "./factor-filter.ts";
import type { FactorFilterItem } from "./factor-filter.ts";
import { bindCopyButton } from "./clipboard.ts";
import { downloadFixtureFile } from "./download.ts";
import { formatFactorFilterSummaryMarkdown } from "./ui/factor-filter-summary.ts";
import { FACTORS_EXPORT_KIND_ALL, factorsExportCsvFilename, factorsExportMarkdownFilename, factorsExportRowFromFilterItem, formatFactorsExportCsv, formatFactorsExportMarkdown } from "./ui/factors-export.ts";
import { firstVisibleFactorTab, focusFactorTab } from "./render-factors-keyboard.ts";

/** 只改一项检索、清空、复制与下载。只转写当前筛选，浏览器不求解。 */

export function bindFactorFilterActions(opts: {
  catalog: readonly FactorFilterItem[];
  groups: HTMLButtonElement[][];
  search: HTMLInputElement;
  reset: HTMLButtonElement;
  copySummary: HTMLButtonElement;
  downloadMarkdown: HTMLButtonElement;
  downloadCsv: HTMLButtonElement;
  copyStatus: HTMLElement;
  visibleKeys: () => Set<string>;
  readFilter: () => { domain: string; keyword: string };
  writeFilter: (domain: string, keyword: string) => void;
  applyFilter: () => void;
}): void {
  opts.search.addEventListener("input", () => {
    const current = opts.readFilter();
    opts.writeFilter(current.domain, opts.search.value);
    opts.applyFilter();
  });
  opts.search.addEventListener("keydown", (event) => {
    if (event.key === "Enter") {
      event.preventDefault();
      const first = firstVisibleFactorTab(opts.groups, opts.visibleKeys());
      if (first === undefined) return;
      focusFactorTab(first);
      return;
    }
    if (event.key !== "Escape") return;
    const current = opts.readFilter();
    if (opts.search.value.length === 0 && current.keyword.length === 0) return;
    event.preventDefault();
    event.stopPropagation();
    opts.writeFilter(current.domain, "");
    opts.search.value = "";
    opts.applyFilter();
  });
  opts.reset.addEventListener("click", () => {
    opts.writeFilter(FACTOR_FILTER_ALL, "");
    opts.search.value = "";
    opts.applyFilter();
    opts.search.focus();
  });
  bindCopyButton(opts.copySummary, opts.copyStatus, () => {
    const current = opts.readFilter();
    const hits = filterFactors(opts.catalog, { domain: current.domain, keyword: current.keyword });
    return formatFactorFilterSummaryMarkdown({
      query: { domain: current.domain, keyword: current.keyword },
      hits,
    });
  }, "已复制当前筛选摘要");
  const currentExportInput = () => {
    const current = opts.readFilter();
    const hits = filterFactors(opts.catalog, { domain: current.domain, keyword: current.keyword }).map((item) =>
      factorsExportRowFromFilterItem(item),
    );
    return {
      query: { group: current.domain, kind: FACTORS_EXPORT_KIND_ALL, keyword: current.keyword },
      hits,
    };
  };
  opts.downloadMarkdown.addEventListener("click", () => {
    const name = factorsExportMarkdownFilename();
    downloadFixtureFile(name, formatFactorsExportMarkdown(currentExportInput()), "text/markdown");
    opts.copyStatus.textContent = `已下载 ${name}`;
    opts.copyStatus.classList.remove("mark-gap");
  });
  opts.downloadCsv.addEventListener("click", () => {
    const name = factorsExportCsvFilename();
    downloadFixtureFile(name, formatFactorsExportCsv(currentExportInput()), "text/csv");
    opts.copyStatus.textContent = `已下载 ${name}`;
    opts.copyStatus.classList.remove("mark-gap");
  });
}
