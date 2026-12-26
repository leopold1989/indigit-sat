import { h } from "./dom.ts";
import { otherValueRows } from "./partition.ts";
import { eclipsePartition, quantitySheet, temperaturePartition, unchangedPartition, wattPartition } from "./render-audit.ts";
import { AUXILIARY_INTRO, OTHER_INTRO } from "./render-audit-shared.ts";
import type { FactorFixture } from "./types.ts";

export function factorPanel(title: string, fixture: FactorFixture): HTMLElement {
  const compare = fixture.compare;
  const changed = compare.changedInputs.length === 0 ? "none" : compare.changedInputs.join(" ");
  return h("article", { className: "factor-panel" }, [
    h("h3", { text: title }),
    h("p", {
      text: `初态是 ${compare.derivedBase || "缺失"}，授权参数 ${compare.derivedFactor || "缺失"} 的取值来自 ${compare.derivedOther || "缺失"}。派生来源 ${compare.derivedSource || "缺失"}。`,
    }),
    wattPartition(compare, "h4"),
    eclipsePartition(compare, "h4"),
    temperaturePartition(compare, "h4"),
    unchangedPartition(compare, "h4"),
    quantitySheet("其他对照量", OTHER_INTRO, otherValueRows(compare.rows), compare, "h4"),
    quantitySheet("辅助输出", AUXILIARY_INTRO, compare.auxiliary, compare, "h4"),
    h("details", {}, [
      h("summary", { text: "这一对照的命令行原文" }),
      h("dl", { className: "meta" }, [
        h("dt", { text: "scheme_a.id" }),
        h("dd", { text: compare.schemeA.id }),
        h("dt", { text: "scheme_b.id" }),
        h("dd", { text: compare.schemeB.id }),
        h("dt", { text: "difference_class" }),
        h("dd", { text: compare.differenceClass }),
        h("dt", { text: "single_factor" }),
        h("dd", { text: compare.singleFactor }),
        h("dt", { text: "changed_inputs" }),
        h("dd", { text: changed }),
        h("dt", { text: "shared_sample_times" }),
        h("dd", { text: compare.sharedSampleTimes }),
      ]),
      h("pre", { text: fixture.cli_text }),
    ]),
  ]);
}