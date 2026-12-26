import { detailSourceJoined, expect, repo, secondarySourceJoined, workbench } from "./check-fixtures-shared.ts";
import { displayCliNumber } from "./labels.ts";
import { differenceText, unchangedNames } from "./partition.ts";
import { readingInspectFacts, refinementInspectFacts, singleCellInspectFacts, sweepInspectFacts, visibleRowInspectFacts } from "./trade-inspect.ts";
import type { ParsedCompare } from "./types.ts";
import { readFileSync } from "node:fs";
import { join } from "node:path";

function readWorkbenchCssSource(): string {
  const entry = readFileSync(join(workbench, "src/styles.css"), "utf8");
  const partials = [...entry.matchAll(/@import\s+"(\.\/styles\/[^"]+)";/g)].map((match) => {
    const rel = match[1];
    if (rel === undefined) return "";
    return readFileSync(join(workbench, "src", rel.slice("./".length)), "utf8");
  });
  return `${entry}\n${partials.join("")}`;
}

export function runCheckFixturesTradeInspect(compare: ParsedCompare, arrayBody: ParsedCompare, bodyRadiator: ParsedCompare): void {
  const margin = compare.ledger.find((row) => row.name === "power_margin_w");
  expect(margin !== undefined, "主对照账本没有功率裕度");
  if (margin === undefined) return;
  const ledgerFacts = visibleRowInspectFacts(compare, margin, true);
  expect(
    ledgerFacts.map((fact) => `${fact.label}=${fact.value}`).join(" | ") === "角色=系统合计 | 符号=只等于功率端口之和",
    "功率裕度账本悬停重复了已经写出的数字，或改写了角色和符号",
  );
  const leadFacts = readingInspectFacts({
    sideA: "方案 A",
    sideB: "方案 B",
    differenceLabel: "方案差值",
    schemeA: margin.schemeA,
    schemeB: margin.schemeB,
    difference: margin.difference,
    unit: margin.unit,
    shownA: displayCliNumber(margin.schemeA.raw, margin.schemeA.present),
    shownB: displayCliNumber(margin.schemeB.raw, margin.schemeB.present),
    shownDifference: displayCliNumber(margin.difference.raw, margin.difference.present),
    role: margin.role,
    sign: margin.sign,
    owner: margin.owner,
    ownerVisible: false,
  });
  expect(leadFacts.some((fact) => fact.label === "所有者" && fact.value === "ledger"), "功率裕度悬停没有写出已发表的所有者");
  expect(!leadFacts.some((fact) => fact.value.includes("13.728951")), "功率裕度悬停重复了格子里已经写出的数字");
  const altitude = compare.rows.find((row) => row.name === "orbit_altitude_m");
  const altitudeFacts = altitude === undefined ? [] : singleCellInspectFacts("轨道高度", altitude.schemeA, altitude.unit);
  expect(altitudeFacts.length === 1 && altitudeFacts[0]?.value === "500000.000000 m", "轨道高度悬停没有保留命令行原文");
  const marginValue = compare.rows.find((row) => row.name === "power_margin_w");
  expect(marginValue !== undefined && singleCellInspectFacts("功率裕度", marginValue.schemeA, marginValue.unit).length === 0, "已经等于命令行原文的格子仍造了浮层");
  const arrayLow = compare.ledger.find((row) => row.name === "array_temperature_envelope_low_k");
  expect(arrayLow !== undefined, "主对照没有帆板温度低值");
  if (arrayLow !== undefined) {
    const lowFacts = readingInspectFacts({
      sideA: "方案 A",
      sideB: "方案 B",
      differenceLabel: "方案差值",
      schemeA: arrayLow.schemeA,
      schemeB: arrayLow.schemeB,
      difference: arrayLow.difference,
      unit: arrayLow.unit,
      emitDifference: differenceText(unchangedNames(compare.unchangedQuantities), arrayLow.name, arrayLow.difference),
      role: arrayLow.role,
      sign: arrayLow.sign,
      owner: arrayLow.owner,
      ownerVisible: false,
    });
    expect(lowFacts.some((fact) => fact.label === "方案 B" && fact.value === "缺失"), "帆板温度低值悬停没有保持方案 B 缺失");
    expect(!lowFacts.some((fact) => fact.label.includes("方案 B") && /\d/.test(fact.value)), "帆板温度低值悬停给方案 B 填了数字");
    expect(lowFacts.some((fact) => fact.label === "方案 A" && fact.value === "305.188877 K"), "帆板温度低值悬停没有写出方案 A 的已发表数字");
    expect(lowFacts.some((fact) => fact.label === "所有者" && fact.value === "array_node"), "帆板温度低值悬停没有写出所有者");
  }
  const sweep = sweepInspectFacts(compare);
  const sweepText = sweep.map((fact) => `${fact.label} ${fact.value}`).join("\n");
  expect(sweep.some((fact) => fact.label === "功率裕度 · 方案 A" && fact.value === "13.728951 W"), "主对照悬停没有写出已发表功率裕度");
  expect(sweep.some((fact) => fact.label === "功率裕度 · 方案差值" && fact.value === "-32.954275 W"), "主对照悬停没有写出已发表功率裕度差值");
  expect(sweep.some((fact) => fact.label === "帆板节点温度包络低值 · 方案 B" && fact.value === "缺失"), "主对照悬停把帆板低值填上了");
  expect(!sweep.some((fact) => fact.label.includes("散热节点")), "主对照悬停造了没有发表的散热节点");
  expect(sweep.some((fact) => fact.label === "方案 A · eclipse_verdict" && fact.value === "可以携带地影 · carries"), "主对照悬停改写了 carries");
  expect(sweep.some((fact) => fact.label === "方案 B · eclipse_verdict" && fact.value === "不能携带，能量亏缺 · deficit"), "主对照悬停改写了 deficit");
  expect(!sweepText.includes("通过") && !sweepText.includes("失败") && !/passed|failed/i.test(sweepText), "悬停把地影结论写成了通过或失败");
  const coupled = sweepInspectFacts(arrayBody);
  expect(coupled.some((fact) => fact.label === "功率裕度 · 单因素差值" && fact.value === "不变"), "导热悬停把点名为不变的功率裕度写成了变化");
  expect(coupled.some((fact) => fact.label === "功率裕度 · 命令行原文 · 单因素差值" && fact.value === "0.000000 W"), "导热悬停没有保留功率裕度的命令行原文");
  const coupledMargin = arrayBody.ledger.find((row) => row.name === "power_margin_w");
  const coupledRow = coupledMargin === undefined ? [] : visibleRowInspectFacts(arrayBody, coupledMargin, true);
  expect(coupledRow.some((fact) => fact.label === "命令行原文 · 单因素差值" && fact.value === "0.000000 W"), "账本行没有在「不变」旁边保留命令行原文");
  expect(!coupledRow.some((fact) => fact.label === "单因素差值"), "账本行把已经写成不变的差值又写了一遍");
  const radiatorSweep = sweepInspectFacts(bodyRadiator);
  expect(radiatorSweep.some((fact) => fact.label === "散热节点温度包络低值 · 方案 A" && fact.value === "缺失"), "散热节点低值悬停没有保持初态缺失");
  expect(radiatorSweep.some((fact) => fact.label === "散热节点温度包络低值 · 方案 B" && fact.value === "239.022987 K"), "散热节点低值悬停没有写出已发表数字");
  expect(radiatorSweep.some((fact) => fact.label === "散热节点温度包络高值 · 方案 B" && fact.value === "245.36347 K"), "散热节点高值悬停没有写出已发表数字");
  expect(radiatorSweep.some((fact) => fact.label === "散热节点温度包络高值 · 命令行原文 · 方案 B" && fact.value === "245.363470 K"), "散热节点高值悬停丢掉了命令行末尾的零");
  const fine = compare.refinement.find((row) => row.name === "body_temperature_envelope_high_k" && row.scheme === "scheme_a");
  const fineFacts = fine === undefined ? [] : refinementInspectFacts(fine);
  expect(fineFacts.some((fact) => fact.label === "命令行原文 · 绝对差" && fact.value === "0.000030 K"), "细化绝对差没有保留命令行末尾的零");
  expect(!fineFacts.some((fact) => fact.label === "粗"), "细化悬停重复了已经等于原文的粗样本");
  const inspectSource = `${readFileSync(join(workbench, "src/trade-inspect.ts"), "utf8")}\n${readFileSync(join(workbench, "src/trade-inspect-facts.ts"), "utf8")}`;
  const auditSource = `${readFileSync(join(workbench, "src/render-audit.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-audit-cells.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-audit-tables.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-audit-partitions.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-audit-scroll.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-audit-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-cases-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-cases-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-cases-panel.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-cases-keys.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-factors-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-factors-section.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-factors-tabs.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-factors-filter.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-factors-actions.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-audit-views.ts"), "utf8")}`;
  const renderSource = `${readFileSync(join(workbench, "src/render.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-audit.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-detail.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-secondary.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-compare.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-placeholders.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-disclosure.ts"), "utf8")}\n${detailSourceJoined}\n${secondarySourceJoined}\n${readFileSync(join(workbench, "src/render-compare.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-scan.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-input-diff.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-lead.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch-logic.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch-pair.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch-table.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-sweep.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-sweep-grid.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-sweep-grid-table.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-header.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-nodes.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-tree.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-view-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-view-secondary.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-provenance.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-texts.ts"), "utf8")}`;
  const mainSource = `${readFileSync(join(workbench, "src/main.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-exports.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-secondary-loaders.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-three-viewports.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-view-state.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-audit-loaders.ts"), "utf8")}`;
  const cssSource = readWorkbenchCssSource();
  const workbenchDoc = readFileSync(join(repo, "docs/WORKBENCH.md"), "utf8");
  const readme = readFileSync(join(workbench, "README.md"), "utf8");
  expect(!inspectSource.includes("通过") && !inspectSource.includes("失败") && !/passed|failed/i.test(inspectSource), "悬停实现写成了通过或失败");
  expect(mainSource.includes('import("./trade-inspect.ts")') && mainSource.includes("mountTradeInspect()") && !mainSource.includes('from "./trade-inspect.ts"'), "工作台没有挂上对照悬停，或主入口仍静态依赖悬停模块");
  expect(renderSource.includes("readingInspectFacts") && renderSource.includes("singleCellInspectFacts"), "方案对照读数没有接上悬停");
  expect((auditSource.match(/sweepInspectFacts\(/g) ?? []).length === 2, "因素和工况没有在读入之后才挂悬停");
  expect((auditSource.match(/clearTradeInspect\(/g) ?? []).length === 2, "读取失败后没有撤下悬停");
  const emptyAt = auditSource.indexOf("function emptyPanel");
  const emptyBody = auditSource.slice(emptyAt, auditSource.indexOf("function showPanel"));
  expect(emptyAt !== -1 && !emptyBody.includes("sweepInspectFacts") && !emptyBody.includes("bindTradeInspect"), "未读入的因素面板被挂上了悬停");
  const casesViewSource = `${readFileSync(join(workbench, "src/render-cases-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-cases-panel.ts"), "utf8")}`;
  const caseFactorAt = casesViewSource.indexOf("function caseFactorTable");
  const caseFactorBody = casesViewSource.slice(caseFactorAt);
  expect(caseFactorAt !== -1 && !caseFactorBody.includes("bindTradeInspect"), "工况因素表在没有多出来的字段时仍挂了悬停");
  expect(cssSource.includes(".trade-inspect-panel") && cssSource.includes("transition: opacity 150ms linear") && cssSource.includes("prefers-reduced-motion"), "悬停浮层没有 150 ms 透明度过渡");
  expect(workbenchDoc.includes("还没写出来的已发表字段") && workbenchDoc.includes("不把 carries 或 deficit 涂成通过或失败") && workbenchDoc.includes("SAT-REQ-007 仍未满足"), "工作台文档没有写明悬停边界，或改写了 SAT-REQ-007");
  expect(workbenchDoc.includes("render-audit-views") && workbenchDoc.includes("#cases"), "工作台架构文档没有写明工况与只改一项懒块");
  expect(workbenchDoc.includes("render-audit-*") && workbenchDoc.includes("#reference-eclipse"), "工作台架构文档没有写明账本审计懒块");
  expect(workbenchDoc.includes("access-export-*") && workbenchDoc.includes("trade-inspect-*") && workbenchDoc.includes("provenance-summary-*") && workbenchDoc.includes("partition-*") && workbenchDoc.includes("parse-compare-*") && workbenchDoc.includes("load-compare-fixture-*") && workbenchDoc.includes("viewport-load-*") && workbenchDoc.includes("shortcut-help-*") && workbenchDoc.includes("80,000") && workbenchDoc.includes("45,000") && workbenchDoc.includes("46,080") && workbenchDoc.includes("render-view.ts") && workbenchDoc.includes("render-tree.ts") && workbenchDoc.includes("render-header.ts") && workbenchDoc.includes("render-types.ts") && workbenchDoc.includes("render-nodes.ts") && workbenchDoc.includes("render-detail-views") && workbenchDoc.includes("render-access") && workbenchDoc.includes("render-branch"), "工作台架构文档没有写明过境摘要、对照悬停、冻结基线、对照分区、主对照解析、对照夹具、视口加载懒块、首屏 render 子模块、非首屏视图懒块、成像过境懒块、非首屏装配懒块或首屏体积预算");
  expect(readme.includes("不把已发表的 carries 或 deficit 涂成通过或失败"), "工作台说明没有写明悬停不评分");
  expect(readme.includes("render-audit-views") && readme.includes("check-demo-bundle") && readme.includes("#cases"), "工作台 README 没有写明 render-audit-views 懒块或演示包校验");
  expect(readme.includes("render-audit-*") && readme.includes("#reference-eclipse"), "工作台 README 没有写明 render-audit 懒块");
  expect(readme.includes("access-export-*") && readme.includes("trade-inspect-*") && readme.includes("provenance-summary-*") && readme.includes("partition-*") && readme.includes("parse-compare-*") && readme.includes("load-compare-fixture-*") && readme.includes("viewport-load-*") && readme.includes("shortcut-help-*") && readme.includes("80,000") && readme.includes("45,000") && readme.includes("46,080") && readme.includes("render-view.ts") && readme.includes("render-tree.ts") && readme.includes("render-header.ts") && readme.includes("render-types.ts") && readme.includes("render-nodes.ts") && readme.includes("render-detail-views") && readme.includes("render-access") && readme.includes("render-branch"), "工作台 README 没有写明过境摘要、对照悬停、冻结基线、对照分区、主对照解析、对照夹具、视口加载懒块、首屏 render 子模块、非首屏视图懒块、成像过境懒块、非首屏装配懒块或首屏体积预算");
  const rootReadme = readFileSync(join(repo, "README.md"), "utf8");
  expect(rootReadme.includes("go run ./cmd/sat compare --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json"), "根 README 没有主对照命令");
  expect(rootReadme.includes("go run ./cmd/sat compare-report --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json") && rootReadme.includes("--format json"), "根 README 没有 compare-report 的 Markdown 或 JSON 入口");
  expect(rootReadme.includes("configs/schemes/scheme-6u-dd.json") && rootReadme.includes("configs/schemes/scheme-6u-am.json") && rootReadme.includes("go run ./cmd/sat compare-report --a configs/schemes/scheme-6u-dd.json --b configs/schemes/scheme-6u-am.json"), "根 README 没有 6U 预设对照入口");
  expect(rootReadme.includes("npm run build:demo") && rootReadme.includes("docs/BUILD.md") && rootReadme.includes("docs/CAPABILITIES.md") && rootReadme.includes("trade_pack_common.go") && rootReadme.includes("trade_pack_common_test.go") && rootReadme.includes("render-view.ts"), "根 README 没有演示包、低配构建、能力边界、资料包共用装配或首屏 render 子模块入口");
  expect(rootReadme.includes("simulated") && rootReadme.includes("unverified") && rootReadme.includes("SAT-REQ-007: not_satisfied") && rootReadme.includes("Stage F: not_met"), "根 README 丢掉了 simulated、unverified 或阶段 F 未退出的声明");
}