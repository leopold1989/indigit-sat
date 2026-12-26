/** `#compare` 方案 A / B 输入参数差异卡。只呈现已加载夹具字段，不求解。 */

import { bindCompareCopyFeedback } from "./ui/compare-copy-feedback.ts";
import {
  SCHEME_INPUT_DIFF_HONESTY,
  SCHEME_INPUT_DIFF_MISSING,
  SCHEME_INPUT_DIFF_VIEW_DIFF,
  SCHEME_INPUT_DIFF_VIEW_OPTIONS,
  buildSchemeInputDiff,
  formatSchemeInputDiffMarkdown,
  type SchemeInputDiffReport,
  type SchemeInputDiffViewId,
} from "./ui/scheme-input-diff.ts";
import { tableScroll } from "./ui/table-scroll.ts";
import { h } from "./dom.ts";
import {
  isSchemeInputDiffViewId,
  schemeInputDiffEmptyState,
  schemeInputDiffFilterStatus,
} from "./render-compare-scan.ts";
import {
  compareActionBar,
  labeledGapCell,
  liveStatus,
} from "./render-compare-shared.ts";
import type { ParsedCompare, ScreenFixture } from "./types.ts";

export function schemeInputDiffCard(compare: ParsedCompare, fixture: ScreenFixture): HTMLElement {
  const report = buildSchemeInputDiff({
    schemeA: fixture.scheme_a,
    schemeB: fixture.scheme_b,
    schemeAId: compare.schemeA.id,
    schemeBId: compare.schemeB.id,
    schemeASourceSha256: compare.schemeA.sourceSha256,
    schemeBSourceSha256: compare.schemeB.sourceSha256,
    schemeAFrozenIdentity: compare.schemeA.frozenIdentity,
    schemeBFrozenIdentity: compare.schemeB.frozenIdentity,
  });
  let view: SchemeInputDiffViewId = SCHEME_INPUT_DIFF_VIEW_DIFF;
  const filterStatus = liveStatus("compare-brief-status scheme-input-diff-filter-status");
  const copyStatus = liveStatus("compare-brief-status scheme-input-diff-copy-status");
  const tableHost = h("div", { className: "scheme-input-diff-table-host" });
  const empty = h("p", {
    className: "card-note scheme-input-diff-empty",
    attrs: { id: "scheme-input-diff-empty" },
  });
  const buttons = SCHEME_INPUT_DIFF_VIEW_OPTIONS.map((option) =>
    h("button", {
      text: option.label,
      attrs: {
        type: "button",
        id: `scheme-input-diff-${option.id}`,
        "data-scheme-input-diff-view": option.id,
        "aria-pressed": option.id === view ? "true" : "false",
        "aria-label": option.label,
      },
    }),
  );
  const copy = h("button", {
    text: "复制参数差异 Markdown",
    attrs: { type: "button", id: "scheme-input-diff-copy-markdown", "aria-label": "复制参数差异 Markdown" },
  });
  bindCompareCopyFeedback(copy, copyStatus, () => formatSchemeInputDiffMarkdown(report, view), { okText: "已复制参数差异 Markdown" });
  const applyView = (): void => {
    for (const button of buttons) {
      const pressed = button.getAttribute("data-scheme-input-diff-view") === view;
      button.setAttribute("aria-pressed", pressed ? "true" : "false");
    }
    renderSchemeInputDiffTable(tableHost, empty, report, view);
    filterStatus.textContent = schemeInputDiffFilterStatus(view);
  };
  for (const button of buttons) {
    button.addEventListener("click", () => {
      const next = button.getAttribute("data-scheme-input-diff-view") ?? "";
      if (!isSchemeInputDiffViewId(next)) return;
      view = next;
      applyView();
    });
  }
  applyView();
  return h("article", { className: "card scheme-input-diff", attrs: { id: "scheme-input-diff" } }, [
    h("h2", { text: "方案 A / B 输入参数差异" }),
    h("p", {
      className: "card-note",
      text: "只读已加载方案夹具里真实存在的输入字段。缺值保持缺失。差值是中立的 B − A，不排名。浏览器不求解。",
    }),
    h("p", { className: "hash", text: `方案 A ${report.identityA.schemeId} · 源 ${report.identityA.sourceSha256}` }),
    h("p", { className: "hash", text: `方案 B ${report.identityB.schemeId} · 源 ${report.identityB.sourceSha256}` }),
    h("p", { className: "card-note", text: SCHEME_INPUT_DIFF_HONESTY }),
    h("div", { className: "scheme-input-diff-toggle", attrs: { role: "group", "aria-label": "输入参数差异筛选" } }, buttons),
    filterStatus,
    empty,
    tableHost,
    compareActionBar([copy], copyStatus),
  ]);
}

function renderSchemeInputDiffTable(
  host: HTMLElement,
  empty: HTMLElement,
  report: SchemeInputDiffReport,
  view: SchemeInputDiffViewId,
): void {
  host.replaceChildren();
  const emptyState = schemeInputDiffEmptyState(report, view);
  empty.hidden = emptyState.hidden;
  empty.textContent = emptyState.text;
  if (report.rows.length === 0) return;
  const table = h("table", { className: "scheme-input-diff-table compact-table" });
  table.append(
    h("thead", {}, [
      h("tr", {}, ["参数", "单位", "方案 A", "方案 B", "差值 B − A"].map((label) => h("th", { text: label }))),
    ]),
  );
  const body = h("tbody");
  for (const row of report.rows) {
    const hidden = view === SCHEME_INPUT_DIFF_VIEW_DIFF && row.same;
    body.append(
      h("tr", {
        className: row.same ? "scheme-input-diff-row scheme-input-diff-same" : "scheme-input-diff-row scheme-input-diff-changed",
        attrs: {
          "data-same": row.same ? "true" : "false",
          ...(hidden ? { hidden: "hidden" } : {}),
        },
      }, [
        h("th", { text: row.name, attrs: { "data-label": "参数" } }),
        schemeInputDiffCell(row.unit, "单位"),
        schemeInputDiffCell(row.schemeA, "方案 A"),
        schemeInputDiffCell(row.schemeB, "方案 B"),
        schemeInputDiffCell(row.delta, "差值 B − A"),
      ]),
    );
  }
  table.append(body);
  host.append(tableScroll("方案 A / B 输入参数差异表，可横向滚动", [table]));
}

function schemeInputDiffCell(value: string, label: string): HTMLElement {
  return labeledGapCell(value, label, SCHEME_INPUT_DIFF_MISSING);
}
