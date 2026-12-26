import { h } from "./dom.ts";
import { tableScroll } from "./ui/table-scroll.ts";
import { otherValueRows } from "./partition.ts";
import type { CaseFactorLine, CaseFixture, ParsedCompare } from "./types.ts";
import {
  eclipsePartition,
  quantitySheet,
  temperaturePartition,
  unchangedPartition,
  wattPartition,
} from "./render-audit.ts";
import { AUXILIARY_INTRO, OTHER_INTRO } from "./render-audit-shared.ts";

/** 命名工况面板：对照分区、因素表与命令行原文。浏览器不求解。 */

export function casePanel(title: string, fixture: CaseFixture): HTMLElement {
  const compare = fixture.compare;
  const changed = compare.changedInputs.length === 0 ? "none" : compare.changedInputs.join(" ");
  return h("article", { className: "factor-panel" }, [
    h("h3", { text: title }),
    h("p", {
      text: `初态 ${compare.caseBase || "缺失"} 是 ${compare.schemeA.id || "缺失"}。套用后是 ${compare.schemeB.id || "缺失"}。假定值来自下面的 case_factors，来源保持 assumed。温度、发电和地影能量是命令行原文。`,
    }),
    h("p", { text: caseNote(compare) }),
    caseFactorTable(compare.caseFactors),
    wattPartition(compare, "h4"),
    eclipsePartition(compare, "h4"),
    temperaturePartition(compare, "h4"),
    unchangedPartition(compare, "h4"),
    quantitySheet("其他对照量", OTHER_INTRO, otherValueRows(compare.rows), compare, "h4"),
    quantitySheet("辅助输出", AUXILIARY_INTRO, compare.auxiliary, compare, "h4"),
    h("details", {}, [
      h("summary", { text: "这一工况的命令行原文" }),
      h("dl", { className: "meta" }, [
        h("dt", { text: "analysis_case" }),
        h("dd", { text: compare.analysisCase || "缺失" }),
        h("dt", { text: "difference_class" }),
        h("dd", { text: compare.differenceClass }),
        h("dt", { text: "single_factor" }),
        h("dd", { text: compare.singleFactor }),
        h("dt", { text: "changed_inputs" }),
        h("dd", { text: changed }),
      ]),
      h("pre", { text: fixture.cli_text }),
    ]),
  ]);
}

function caseNote(compare: ParsedCompare): string {
  const note = compare.notes.find((item) => item.startsWith("命名工况"));
  return note ?? "工况说明缺失";
}

function caseFactorTable(factors: readonly CaseFactorLine[]): HTMLElement {
  return tableScroll("工况因素表，可横向滚动", [
    h("table", { className: "compact-table case-factor-table" }, [
      h("caption", { text: "命令行 case_factors。浏览器不把这些假定值写进方案。" }),
      h("thead", {}, [
        h("tr", {}, [
          h("th", { text: "因素", attrs: { scope: "col" } }),
          h("th", { text: "路径", attrs: { scope: "col" } }),
          h("th", { text: "假定值", attrs: { scope: "col" } }),
          h("th", { text: "单位", attrs: { scope: "col" } }),
          h("th", { text: "来源", attrs: { scope: "col" } }),
        ]),
      ]),
      h(
        "tbody",
        {},
        factors.map((factor) =>
          h("tr", {}, [
            h("th", { text: factor.factor, attrs: { scope: "row" } }),
            h("td", { text: factor.path }),
            h("td", { className: "num", text: factor.value }),
            h("td", { text: factor.unit }),
            h("td", { text: factor.source }),
          ]),
        ),
      ),
    ]),
  ]);
}
