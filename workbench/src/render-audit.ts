import { h } from "./dom.ts";
import { differenceColumnLabel, displayCliNumber, marksBesideNumber, quantityLabel, roleLabel, signLabel, verdictLabel } from "./labels.ts";
import type { CompareCell, CompareRow, EclipseEnergyRow, FactorFixture, LedgerRow, ParsedCompare } from "./types.ts";

export function auditNodes(compare: ParsedCompare): HTMLElement[] {
  return [
    h("div", { className: "sheet", attrs: { id: "domains" } }, [
      h("h2", { text: "适用域" }),
      h("p", { text: "每一行是命令行 domain 段的原文。这是工程记录，不是领域评审通过。" }),
      h("div", { className: "sheet-scroll" }, [
        h("table", {}, [
          h("caption", { text: "参与模型及其适用域。" }),
          h("thead", {}, [
            h("tr", {}, [
              h("th", { text: "模型", attrs: { scope: "col" } }),
              h("th", { text: "适用域", attrs: { scope: "col" } }),
            ]),
          ]),
          h(
            "tbody",
            {},
            compare.domains.map((line) =>
              h("tr", {}, [
                h("th", { text: line.model, attrs: { scope: "row" } }),
                h("td", { className: "domain-text", text: line.text }),
              ]),
            ),
          ),
        ]),
      ]),
    ]),
    h("div", { className: "sheet", attrs: { id: "ledger" } }, [
      h("h2", { text: "能量/功率账本" }),
      h("p", { text: "这一表是命令行 ledger 段。系统合计是命令行已经写出的格子。浏览器不把功率端口加总。" }),
      ledgerTable(compare),
    ]),
    h("div", { className: "sheet", attrs: { id: "eclipse-energy" } }, [
      h("h2", { text: "地影能量" }),
      h("p", { text: "这一表是命令行 eclipse_energy 段，紧挨账本，单位 J。浏览器不把这些格子加进 power_margin_w，也不用容量乘可用比例。" }),
      h("p", { text: eclipseVerdictText(compare) }),
      eclipseTable(compare),
    ]),
    h("div", { className: "sheet", attrs: { id: "refinement" } }, [
      h("h2", { text: "一轨采样与时间细化" }),
      h("p", {
        text: `共享采样时刻是 ${compare.sharedSampleTimes}。样本公式 ${compare.samplePsiFormula}。发表样本 ${compare.samplesPerOrbit}，细化样本 ${compare.refinementSamples}，标记 ${compare.refinementMarking}。`,
      }),
      h("p", { className: "hash", text: `样本时刻 ${compare.sampleTimesSha256}` }),
      refinementTable(compare),
    ]),
  ];
}

export function factorSection(altitude: FactorFixture, ltan: FactorFixture, attitude: FactorFixture, arrayPointing: FactorFixture, battery: FactorFixture, radiator: FactorFixture): HTMLElement {
  return h("section", { className: "panel", attrs: { id: "factors" } }, [
    h("div", { className: "heading" }, [
      h("div", {}, [
        h("small", { text: "SAT-REQ-005" }),
        h("h2", { text: "单因素对照" }),
        h("p", { text: "下面六份是 compare-factor 的原文。初态相同，每次只改一项授权参数。同时改高度和 LTAN 的主对照仍是方案差值。姿态模式只改变写进假定 nadir_body_axes 的法向。帆板指向只改发电表面在该坐标里的入射法向。蓄电池容量只改冻结的能量容量；地影焦耳余量因此变化，瓦特合计不加入这些焦耳。方案 A 的圆柱本影时长为 0，所以蓄电池单因素以方案 B 为初态。散热面积只改第一块散热面的 width_m，高度不变；温度包络因此变化。命令行若列出 unchanged_quantities，这些量的差值是 0，不是变化。浏览器不重算温度，不把宽度乘高度，也不重算发电或地影焦耳。" }),
      ]),
    ]),
    factorBlock("只改轨道高度", altitude),
    factorBlock("只改升交点地方时 LTAN", ltan),
    factorBlock("只改姿态模式", attitude),
    factorBlock("只改帆板指向", arrayPointing),
    factorBlock("只改蓄电池能量容量", battery),
    factorBlock("只改散热面宽度", radiator),
  ]);
}

function unchangedMeta(text: string): HTMLElement[] {
  if (text.length === 0) return [];
  return [h("dt", { text: "unchanged_quantities" }), h("dd", { text })];
}

function factorBlock(title: string, fixture: FactorFixture): HTMLElement {
  const compare = fixture.compare;
  const changed = compare.changedInputs.length === 0 ? "none" : compare.changedInputs.join(" ");
  return h("article", { className: "factor-block" }, [
    h("h3", { text: title }),
    h("p", {
      text: `初态是 ${compare.derivedBase || "缺失"}，授权参数 ${compare.derivedFactor || "缺失"} 的取值来自 ${compare.derivedOther || "缺失"}。派生来源 ${compare.derivedSource || "缺失"}。`,
    }),
    h("dl", { className: "meta" }, [
      h("dt", { text: "difference_class" }),
      h("dd", { text: compare.differenceClass }),
      h("dt", { text: "single_factor" }),
      h("dd", { text: compare.singleFactor }),
      h("dt", { text: "changed_inputs" }),
      h("dd", { text: changed }),
      h("dt", { text: "shared_sample_times" }),
      h("dd", { text: compare.sharedSampleTimes }),
      ...unchangedMeta(compare.unchangedQuantities),
    ]),
    valueTable(compare),
    ledgerTable(compare),
    h("p", { text: eclipseVerdictText(compare) }),
    eclipseTable(compare),
    h("details", {}, [
      h("summary", { text: "这一对照的命令行原文" }),
      h("pre", { text: fixture.cli_text }),
    ]),
  ]);
}

function valueTable(compare: ParsedCompare): HTMLElement {
  const differenceLabel = differenceColumnLabel(compare.differenceClass);
  return h("div", { className: "sheet-scroll" }, [
    h("table", {}, [
      h("caption", { text: "命令行 value 段。数字原样显示。" }),
      h("thead", {}, [
        h("tr", {}, [
          h("th", { text: "量", attrs: { scope: "col" } }),
          h("th", { text: "单位", attrs: { scope: "col" } }),
          h("th", { text: "方案 A", attrs: { scope: "col" } }),
          h("th", { text: "方案 B", attrs: { scope: "col" } }),
          h("th", { text: differenceLabel, attrs: { scope: "col" } }),
        ]),
      ]),
      h(
        "tbody",
        {},
        compare.rows.map((row) => valueLine(row, compare.scientificStatus)),
      ),
    ]),
  ]);
}

function valueLine(row: CompareRow, scientificStatus: string): HTMLTableRowElement {
  return h("tr", {}, [
    h("th", { text: quantityLabel(row.name), attrs: { scope: "row" } }),
    h("td", { text: row.unit }),
    numberCell(row.schemeA, scientificStatus, row.marking),
    numberCell(row.schemeB, scientificStatus, row.marking),
    numberCell(row.difference, scientificStatus, row.marking),
  ]);
}

function ledgerTable(compare: ParsedCompare): HTMLElement {
  return h("div", { className: "sheet-scroll" }, [
    h("table", {}, [
      h("caption", { text: "名称、单位、角色、符号和所有者来自命令行。数字旁边保持未验证。" }),
      h("thead", {}, [
        h("tr", {}, [
          h("th", { text: "项", attrs: { scope: "col" } }),
          h("th", { text: "单位", attrs: { scope: "col" } }),
          h("th", { text: "角色", attrs: { scope: "col" } }),
          h("th", { text: "符号", attrs: { scope: "col" } }),
          h("th", { text: "所有者", attrs: { scope: "col" } }),
          h("th", { text: "方案 A", attrs: { scope: "col" } }),
          h("th", { text: "方案 B", attrs: { scope: "col" } }),
          h("th", { text: "差值", attrs: { scope: "col" } }),
        ]),
      ]),
      h(
        "tbody",
        {},
        compare.ledger.map((row) => ledgerLine(row, compare.scientificStatus)),
      ),
    ]),
  ]);
}

function ledgerLine(row: LedgerRow, scientificStatus: string): HTMLTableRowElement {
  return h("tr", {}, [
    h("th", { text: quantityLabel(row.name), attrs: { scope: "row" } }),
    h("td", { text: row.unit }),
    h("td", { text: `${roleLabel(row.role)} · ${row.role}` }),
    h("td", { text: `${signLabel(row.sign)} · ${row.sign}` }),
    h("td", { text: row.owner }),
    numberCell(row.schemeA, scientificStatus, row.marking),
    numberCell(row.schemeB, scientificStatus, row.marking),
    numberCell(row.difference, scientificStatus, row.marking),
  ]);
}

function eclipseVerdictText(compare: ParsedCompare): string {
  return `命令行 eclipse_verdict：方案 A ${verdictLabel(compare.eclipseVerdictA)}，方案 B ${verdictLabel(compare.eclipseVerdictB)}。标记 simulated。`;
}

function eclipseTable(compare: ParsedCompare): HTMLElement {
  return h("div", { className: "sheet-scroll" }, [
    h("table", {}, [
      h("caption", { text: "地影焦耳来自命令行。符号是 not_in_power_total。数字旁边保持未验证。" }),
      h("thead", {}, [
        h("tr", {}, [
          h("th", { text: "项", attrs: { scope: "col" } }),
          h("th", { text: "单位", attrs: { scope: "col" } }),
          h("th", { text: "角色", attrs: { scope: "col" } }),
          h("th", { text: "符号", attrs: { scope: "col" } }),
          h("th", { text: "所有者", attrs: { scope: "col" } }),
          h("th", { text: "方案 A", attrs: { scope: "col" } }),
          h("th", { text: "方案 B", attrs: { scope: "col" } }),
          h("th", { text: "差值", attrs: { scope: "col" } }),
        ]),
      ]),
      h(
        "tbody",
        {},
        compare.eclipseEnergy.map((row) => eclipseLine(row, compare.scientificStatus)),
      ),
    ]),
  ]);
}

function eclipseLine(row: EclipseEnergyRow, scientificStatus: string): HTMLTableRowElement {
  return h("tr", {}, [
    h("th", { text: quantityLabel(row.name), attrs: { scope: "row" } }),
    h("td", { text: row.unit }),
    h("td", { text: `${roleLabel(row.role)} · ${row.role}` }),
    h("td", { text: `${signLabel(row.sign)} · ${row.sign}` }),
    h("td", { text: row.owner }),
    numberCell(row.schemeA, scientificStatus, row.marking),
    numberCell(row.schemeB, scientificStatus, row.marking),
    numberCell(row.difference, scientificStatus, row.marking),
  ]);
}

function refinementTable(compare: ParsedCompare): HTMLElement {
  return h("div", { className: "sheet-scroll" }, [
    h("table", {}, [
      h("caption", { text: "同一方案在两个样本数下的绝对差。浏览器不比较这两个数。" }),
      h("thead", {}, [
        h("tr", {}, [
          h("th", { text: "量", attrs: { scope: "col" } }),
          h("th", { text: "单位", attrs: { scope: "col" } }),
          h("th", { text: "方案", attrs: { scope: "col" } }),
          h("th", { text: "粗样本", attrs: { scope: "col" } }),
          h("th", { text: "细样本", attrs: { scope: "col" } }),
          h("th", { text: "粗", attrs: { scope: "col" } }),
          h("th", { text: "细", attrs: { scope: "col" } }),
          h("th", { text: "绝对差", attrs: { scope: "col" } }),
        ]),
      ]),
      h(
        "tbody",
        {},
        compare.refinement.map((row) =>
          h("tr", {}, [
            h("th", { text: quantityLabel(row.name), attrs: { scope: "row" } }),
            h("td", { text: row.unit }),
            h("td", { text: row.scheme }),
            h("td", { text: row.baseSamples }),
            h("td", { text: row.fineSamples }),
            numberCell(row.base, compare.scientificStatus, compare.refinementMarking),
            numberCell(row.fine, compare.scientificStatus, compare.refinementMarking),
            numberCell(row.absDelta, compare.scientificStatus, compare.refinementMarking),
          ]),
        ),
      ),
    ]),
  ]);
}

function numberCell(cell: CompareCell, scientificStatus: string, marking: string): HTMLTableCellElement {
  return h("td", {}, [
    h("span", { className: "num", text: displayCliNumber(cell.raw, cell.present), attrs: { title: cell.raw } }),
    h("span", { className: "cell-marks", text: marksBesideNumber(scientificStatus, marking) }),
  ]);
}
