import { parseCompare } from "./parse-compare.ts";
import { ACCESS_EXPORT_CSV_HEADER, formatAccessExportCsv } from "./ui/access-export.ts";
import { caseSlots as casesPublishedSlots, CASES_EXPORT_MISSING as CASES_PARSE_MISSING } from "./ui/cases-export-parse.ts";
import { CASES_EXPORT_CLASS_NOTE, CASES_EXPORT_CSV_FILENAME, CASES_EXPORT_CSV_HEADER, CASES_EXPORT_DIFFERENCE_CLASS, CASES_EXPORT_HONESTY, CASES_EXPORT_MARKDOWN_FILENAME, CASES_EXPORT_MISSING, casesExportCsvFilename, casesExportMarkdownFilename, formatCasesExportCsv, formatCasesExportMarkdown } from "./ui/cases-export.ts";
import { geometryExportPublishedValue, geometryExportSideIdentity, GEOMETRY_EXPORT_MISSING as GEOMETRY_PARSE_MISSING } from "./ui/geometry-export-parse.ts";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import type { CheckUnitContext } from "./check-unit-shared.ts";
import { expect, fixtures, workbench, splitCsvLine } from "./check-unit-shared.ts";

export function runCheckUnitAccessExport(ctx: CheckUnitContext): void {
expect(
  ctx.geometryExportGateSource.includes("formatGeometryExportMarkdown") &&
    ctx.geometryExportGateSource.includes('from "./geometry-export-parse.ts"') &&
    !ctx.geometryExportGateSource.includes("function sideIdentity") &&
    !ctx.geometryExportGateSource.includes("function publishedValue"),
  "geometry-export 没有拆出格式化门面，或仍内联 sideIdentity / publishedValue",
);
const coverageParseSource = readFileSync(join(workbench, "src/ui/coverage-export-parse.ts"), "utf8");
const coverageExportGateSource = readFileSync(join(workbench, "src/ui/coverage-export.ts"), "utf8");
expect(
  coverageParseSource.includes("export function publishedReport") &&
    coverageParseSource.includes("parseCoverageReport") &&
    coverageParseSource.includes("export interface CoverageExportReport") &&
    !coverageParseSource.includes("document") &&
    !coverageParseSource.includes("formatCoverageExportMarkdown") &&
    !coverageParseSource.includes("csvField"),
  "coverage-export-parse 没有导出纯解析助手或仍耦合 Markdown / CSV 格式化",
);
expect(
  coverageExportGateSource.includes("formatCoverageExportMarkdown") &&
    coverageExportGateSource.includes('from "./coverage-export-parse.ts"') &&
    !coverageExportGateSource.includes("parseCoverageReport") &&
    !coverageExportGateSource.includes("function publishedReport"),
  "coverage-export 没有拆出格式化门面，或仍内联 parseCoverageReport",
);
const casesParseSource = readFileSync(join(workbench, "src/ui/cases-export-parse.ts"), "utf8");
const casesExportGateSource = readFileSync(join(workbench, "src/ui/cases-export.ts"), "utf8");
expect(
  casesParseSource.includes("export function caseSlots") &&
    casesParseSource.includes("export interface CaseExportSlot") &&
    !casesParseSource.includes("document") &&
    !casesParseSource.includes("formatCasesExportMarkdown") &&
    !casesParseSource.includes("csvField"),
  "cases-export-parse 没有导出纯解析助手或仍耦合 Markdown / CSV 格式化",
);
expect(
  casesExportGateSource.includes("formatCasesExportMarkdown") &&
    casesExportGateSource.includes('from "./cases-export-parse.ts"') &&
    !casesExportGateSource.includes("function caseSlots") &&
    !casesExportGateSource.includes("function readCaseSlot"),
  "cases-export 没有拆出格式化门面，或仍内联 caseSlots",
);
const islParseSource = readFileSync(join(workbench, "src/ui/isl-export-parse.ts"), "utf8");
const islExportSource = `${readFileSync(join(workbench, "src/ui/isl-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/isl-export-markdown.ts"), "utf8")}`;
expect(
  islParseSource.includes("export function publishedReport") &&
    islParseSource.includes("parseISLReport") &&
    islParseSource.includes("export interface ISLExportReport") &&
    !islParseSource.includes("document") &&
    !islParseSource.includes("formatISLExportMarkdown"),
  "isl-export-parse 没有导出纯解析助手或仍耦合 Markdown / CSV 格式化",
);
expect(
  islExportSource.includes("formatISLExportMarkdown") &&
    islExportSource.includes('from "./isl-export-parse.ts"') &&
    !islExportSource.includes("parseISLReport"),
  "isl-export 没有拆出格式化门面，或仍内联 parseISLReport",
);
const sweepTrendModelSource = `${readFileSync(join(workbench, "src/ui/sweep-trend-chart-model.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/sweep-trend-chart-model-types.ts"), "utf8")}`;
const sweepTrendRenderSource = readFileSync(join(workbench, "src/ui/sweep-trend-chart.ts"), "utf8");
expect(
  sweepTrendModelSource.includes("export function buildSweepTrendChartModel") &&
    sweepTrendModelSource.includes("export function formatSvgNumber") &&
    sweepTrendModelSource.includes("export interface SweepTrendChartModel") &&
    !sweepTrendModelSource.includes("renderSweepTrendSvg") &&
    !sweepTrendModelSource.includes("escapeXml") &&
    !sweepTrendModelSource.includes("document"),
  "sweep-trend-chart-model 没有导出纯数据/坐标模型，或仍耦合 SVG 渲染",
);
expect(
  sweepTrendRenderSource.includes("renderSweepTrendSvg") &&
    sweepTrendRenderSource.includes('from "./sweep-trend-chart-model.ts"') &&
    !sweepTrendRenderSource.includes("function mapX") &&
    !sweepTrendRenderSource.includes("function axisTicks"),
  "sweep-trend-chart 没有拆出 SVG 渲染门面，或仍内联坐标映射",
);
const accessParseSource = readFileSync(join(workbench, "src/ui/access-export-parse.ts"), "utf8");
const accessExportGateSource = readFileSync(join(workbench, "src/ui/access-export.ts"), "utf8");
expect(
  accessParseSource.includes("export function accessExportIdentityFields") &&
    accessParseSource.includes("export function accessExportPublishedValue") &&
    accessParseSource.includes("export function accessExportSummaryCsvRecord") &&
    !accessParseSource.includes("document") &&
    !accessParseSource.includes("formatAccessExportMarkdown") &&
    !accessParseSource.includes("csvField"),
  "access-export-parse 没有导出纯解析助手或仍耦合 Markdown / CSV 格式化",
);
expect(
  accessExportGateSource.includes("formatAccessExportMarkdown") &&
    accessExportGateSource.includes('from "./access-export-parse.ts"') &&
    !accessExportGateSource.includes("function identityFields") &&
    !accessExportGateSource.includes("function publishedValue"),
  "access-export 没有拆出格式化门面，或仍内联 identity / publishedValue",
);

const escapedAccessCsv = formatAccessExportCsv({
  lighting: { label: "几何,可达\"差\n第二行" },
  beats: [{ id: "wide", label: "远景,窗口" }],
  samples: [{ phase_label: "巡航\"前", interval_load_name: "eclipse,load" }],
});
expect(escapedAccessCsv.includes("\"几何,可达\"\"差\n第二行\""), "过境 CSV 没有按 RFC 4180 转义逗号、双引号或换行");
expect(escapedAccessCsv.includes("\"远景,窗口\"") && escapedAccessCsv.includes("\"巡航\"\"前\"") && escapedAccessCsv.includes("\"eclipse,load\""), "过境 CSV 没有转义窗口或采样字段里的逗号或双引号");
expect(escapedAccessCsv.includes("summary,settle,") && escapedAccessCsv.includes("honesty,只读摘要,"), "过境 CSV 转义后没有保留记录");
expect(splitCsvLine(escapedAccessCsv.split("\n")[0] ?? "").length === ACCESS_EXPORT_CSV_HEADER.length, "过境 CSV 转义表头列数不对");

expect(
  geometryExportPublishedValue(1.25) === "1.25" &&
    geometryExportPublishedValue([]) === GEOMETRY_PARSE_MISSING &&
    geometryExportPublishedValue(true) === "true",
  "geometry-export-parse 没有把数字、空数组或布尔收成已发表文本",
);
expect(
  geometryExportSideIdentity(undefined).scheme_id === GEOMETRY_PARSE_MISSING &&
    geometryExportSideIdentity({ scheme: { output_marking: "simulated", scientific_status: "unverified" } }).output_marking === "simulated",
  "geometry-export-parse 没有把空侧或缺省诚实标记收成 missing",
);

const hottestPublished = parseCompare(readFileSync(join(fixtures, "case-hottest.txt"), "utf8"));
const coldestPublished = parseCompare(readFileSync(join(fixtures, "case-coldest.txt"), "utf8"));
const unpoweredPublished = parseCompare(readFileSync(join(fixtures, "case-unpowered.txt"), "utf8"));
const casesPublished = { hottest: hottestPublished, coldest: coldestPublished, unpowered: unpoweredPublished };
const casesParsed = casesPublishedSlots(casesPublished);
expect(
  casesParsed.length === 3 &&
    casesParsed[0]?.analysisCase === "hottest" &&
    casesParsed.some((slot) => slot.quantities.some((row) => row.name === "power_margin_w" && row.named !== CASES_PARSE_MISSING)),
  "cases-export-parse 没有按三槽位抄下已发表工况或对照量",
);
const emptyCasesParsed = casesPublishedSlots(null);
const sparseCasesParsed = casesPublishedSlots({ hottest: { compare: { analysis_case: "hottest", scheme_a: { id: "scheme-gap" } } } });
expect(
  emptyCasesParsed.length === 3 &&
    emptyCasesParsed.every((slot) => slot.analysisCase === CASES_PARSE_MISSING) &&
    sparseCasesParsed[0]?.schemeAId === "scheme-gap" &&
    sparseCasesParsed[0]?.schemeBId === CASES_PARSE_MISSING,
  "cases-export-parse 没有把空输入收成三槽 missing，或没保留已发表标识",
);
expect(casesExportMarkdownFilename() === CASES_EXPORT_MARKDOWN_FILENAME && CASES_EXPORT_MARKDOWN_FILENAME === "indigit-sat-cases.md", "工况 Markdown 下载文件名不是 indigit-sat-cases.md");
expect(casesExportCsvFilename() === CASES_EXPORT_CSV_FILENAME && CASES_EXPORT_CSV_FILENAME === "indigit-sat-cases.csv", "工况 CSV 下载文件名不是 indigit-sat-cases.csv");
const casesMarkdown = formatCasesExportMarkdown(casesPublished);
const casesCsv = formatCasesExportCsv(casesPublished);
expect(casesMarkdown.startsWith("# 命名工况只读摘要\n"), "工况 Markdown 标题不对");
expect(casesMarkdown.includes("- difference_class: `named_case`") && casesMarkdown.includes(CASES_EXPORT_CLASS_NOTE), "工况 Markdown 没有标出 named_case 或非单因素说明");
expect(casesMarkdown.includes("这不是单因素结论") && casesMarkdown.includes("也不是方案差值"), "工况 Markdown 没有写明不是单因素结论或方案差值");
expect(casesMarkdown.includes("## 最热") && casesMarkdown.includes("## 最冷") && casesMarkdown.includes("## 整轨断电"), "工况 Markdown 没有按已发表名称列出三份工况");
expect(casesMarkdown.includes("- analysis_case: hottest") && casesMarkdown.includes("- case_base: scheme-a") && casesMarkdown.includes("- case_base: scheme-b"), "工况 Markdown 没有抄下已发表工况编号或初态");
expect(casesMarkdown.includes(hottestPublished.schemeA.frozenIdentity) && casesMarkdown.includes(unpoweredPublished.schemeA.frozenIdentity), "工况 Markdown 没有抄下已发表冻结身份");
expect(casesMarkdown.includes("| radiator_emissivity | `radiators[0].ir_emissivity` | 0.5 | 1 | assumed |"), "工况 Markdown 没有抄下最热已发表假定因素");
expect(casesMarkdown.includes("| sunlit_load | `assumptions.sunlit_load_w.value` | 0 | W | assumed |"), "工况 Markdown 没有抄下整轨断电已发表负载");
expect(casesMarkdown.includes("| `power_margin_w` | W | simulated | 13.728951 | -1.694732 | -15.423683 |"), "工况 Markdown 没有抄下最热已发表功率裕度原文");
expect(casesMarkdown.includes("| `array_temperature_envelope_low_k` | K | simulated | missing | missing | missing |"), "工况 Markdown 没有把整轨断电缺失帆板低值保持 missing");
expect(casesMarkdown.includes("`simulated`") && casesMarkdown.includes("`unverified`") && casesMarkdown.includes("SAT-REQ-007: not_satisfied") && casesMarkdown.includes("Stage F: not_met"), "工况 Markdown 丢掉了诚实边界");
expect(casesMarkdown.includes(CASES_EXPORT_HONESTY), "工况 Markdown 丢掉了诚实边界句");
expect(!casesMarkdown.includes("measured") && !casesMarkdown.includes("已验证"), "工况 Markdown 写成了测量或已验证");
expect(!/\d{4}-\d{2}-\d{2}/.test(casesMarkdown) && !casesMarkdown.includes("/agent") && !casesMarkdown.includes("workbench/public"), "工况 Markdown 写入了时间戳或绝对路径");
expect(casesCsv.startsWith(`${CASES_EXPORT_CSV_HEADER.join(",")}\n`), "工况 CSV 表头不对");
expect(casesCsv.includes("case,hottest,最热,scheme-a,named_case,none,scheme-a,scheme-a-case-hottest,"), "工况 CSV 没有抄下最热已发表身份");
expect(casesCsv.includes("case,unpowered,整轨断电,scheme-b,named_case,none,scheme-b,scheme-b-case-unpowered,"), "工况 CSV 没有抄下整轨断电已发表身份");
expect(casesCsv.includes("13.728951,-1.694732,-15.423683"), "工况 CSV 没有抄下最热已发表功率裕度原文");
const casesCsvLines = casesCsv.trimEnd().split("\n");
const casesCsvHeader = splitCsvLine(casesCsvLines[0] ?? "");
const casesCsvCell = (line: string, name: string): string => splitCsvLine(line)[casesCsvHeader.indexOf(name)] ?? "";
expect(casesCsvCell(casesCsvLines[1] ?? "", "generated_power_w_base") === "43.728951" && casesCsvCell(casesCsvLines[1] ?? "", "generated_power_w_case") === "58.305268", "工况 CSV 最热发电列没有对上已发表原文");
expect(casesCsvCell(casesCsvLines[1] ?? "", "body_temperature_envelope_low_k_base") === "255.729250" && casesCsvCell(casesCsvLines[1] ?? "", "sunlit_load_w_case") === "60.000000", "工况 CSV 最热温度或日照负载列没有对上已发表原文");
expect(casesCsvCell(casesCsvLines[3] ?? "", "array_temperature_envelope_low_k_base") === CASES_EXPORT_MISSING && casesCsvCell(casesCsvLines[3] ?? "", "sunlit_load_w_case") === "0.000000", "工况 CSV 整轨断电缺值或负载列没有对上已发表原文");
expect(casesCsv.includes("honesty,只读摘要,") && casesCsv.includes(CASES_EXPORT_CLASS_NOTE) && casesCsv.includes("SAT-REQ-007: not_satisfied") && casesCsv.includes("Stage F: not_met"), "工况 CSV 没有诚实说明行或 named_case 边界");
expect(casesCsv.includes(",simulated,unverified,not_satisfied,not_met"), "工况 CSV 没有诚实列");
expect(casesCsvLines.every((line) => splitCsvLine(line).length === CASES_EXPORT_CSV_HEADER.length), "工况 CSV 有行列数与表头不一致");
expect(formatCasesExportMarkdown(casesPublished) === casesMarkdown, "同一份工况 Markdown 两次格式化结果不一致");
expect(formatCasesExportCsv(casesPublished) === casesCsv, "同一份工况 CSV 两次格式化结果不一致");

const emptyCasesMarkdown = formatCasesExportMarkdown(null);
const emptyCasesCsv = formatCasesExportCsv({});
expect(emptyCasesMarkdown.includes(`- analysis_case: ${CASES_EXPORT_MISSING}`) && emptyCasesMarkdown.includes("当前工况夹具未发表或尚未载入。"), "空工况 Markdown 没有把缺值保持 missing");
expect(emptyCasesMarkdown.includes("| missing | missing | missing | missing | missing |") && emptyCasesMarkdown.includes(CASES_EXPORT_HONESTY), "空工况 Markdown 没有保留因素表头或诚实边界");
expect(emptyCasesMarkdown.includes(CASES_EXPORT_CLASS_NOTE) && emptyCasesMarkdown.includes("SAT-REQ-007: not_satisfied") && emptyCasesMarkdown.includes("Stage F: not_met"), "空工况 Markdown 丢掉了 named_case 说明或阶段边界");
expect(!emptyCasesMarkdown.includes("13.728951") && !emptyCasesMarkdown.includes("scheme-a-case-hottest"), "空工况 Markdown 编造了未发表功率裕度或派生方案");
expect(emptyCasesCsv.startsWith(`${CASES_EXPORT_CSV_HEADER.join(",")}\n`) && emptyCasesCsv.includes("honesty,只读摘要,"), "空工况 CSV 没有保留表头或诚实说明");
expect(emptyCasesCsv.includes("case,missing,missing,missing,missing,missing,"), "空工况 CSV 没有把未发表身份保持 missing");
expect(emptyCasesCsv.includes("simulated") && emptyCasesCsv.includes("unverified") && emptyCasesCsv.includes("not_satisfied") && emptyCasesCsv.includes("not_met"), "空工况 CSV 丢掉了诚实列");
expect(emptyCasesCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === CASES_EXPORT_CSV_HEADER.length), "空工况 CSV 行列数与表头不一致");

const missingCases = {
  hottest: {
    analysisCase: "hottest",
    analysisCaseLabel: "最热",
    caseBase: "scheme-a",
    differenceClass: "named_case",
    rows: [{ name: "power_margin_w", unit: "W", marking: "simulated", schemeA: { raw: "13.728951" }, schemeB: { raw: "missing" }, difference: { raw: "missing" } }],
    caseFactors: [{ factor: "albedo", path: "assumptions.albedo.value", value: "0.5", unit: "1", source: "assumed" }],
  },
};
const missingCasesMarkdown = formatCasesExportMarkdown(missingCases);
const missingCasesCsv = formatCasesExportCsv(missingCases);
expect(missingCasesMarkdown.includes("- 工况方案: missing") && missingCasesMarkdown.includes("| `power_margin_w` | W | simulated | 13.728951 | missing | missing |"), "缺值工况 Markdown 没有保持 missing 或抄下已发表初态功率裕度");
expect(missingCasesMarkdown.includes("- analysis_case: missing") && missingCasesMarkdown.includes("## 最冷"), "缺值工况 Markdown 没有把未载入工况保持 missing");
expect(missingCasesCsv.includes("13.728951,missing,missing") && missingCasesCsv.includes("albedo=0.5 1"), "缺值工况 CSV 没有保持 missing 或抄下已发表因素");
expect(!missingCasesMarkdown.includes("-1.694732") && !missingCasesCsv.includes("scheme-a-case-hottest"), "缺值工况导出编造了未发表工况功率裕度或派生方案");

const pipeCasesMarkdown = formatCasesExportMarkdown({
  hottest: {
    analysisCaseLabel: "最热|工况",
    caseFactors: [{ factor: "albedo|x", path: "assumptions.albedo.value", value: "0.5|1", unit: "1", source: "assumed" }],
    rows: [{ name: "power_margin_w", unit: "W|x", marking: "simulated", schemeA: { raw: "1|2" }, schemeB: { raw: "3" }, difference: { raw: "2" } }],
  },
});
expect(pipeCasesMarkdown.includes("最热\\|工况") && pipeCasesMarkdown.includes("albedo\\|x") && pipeCasesMarkdown.includes("0.5\\|1") && pipeCasesMarkdown.includes("1\\|2"), "工况 Markdown 没有转义管道符");
expect(!pipeCasesMarkdown.includes("| 最热|工况 |") && !pipeCasesMarkdown.includes("| albedo|x |"), "工况 Markdown 管道符把表格列拆开了");

const escapedCasesCsv = formatCasesExportCsv({
  hottest: {
    analysisCase: "hottest",
    analysisCaseLabel: "最热,工况",
    changedInputs: ["assumptions.albedo.value", "path,\"quoted\"\n第二行"],
    caseFactors: [{ factor: "albedo", path: "assumptions.albedo.value", value: "0.5", unit: "1", source: "assumed" }],
  },
});
expect(escapedCasesCsv.includes("\"最热,工况\""), "工况 CSV 没有按 RFC 4180 转义逗号");
expect(escapedCasesCsv.includes("\"assumptions.albedo.value path,\"\"quoted\"\"\n第二行\""), "工况 CSV 没有按 RFC 4180 转义双引号或换行");
expect(escapedCasesCsv.includes("honesty,只读摘要,"), "工况 CSV 转义后没有保留诚实说明行");
expect(splitCsvLine(escapedCasesCsv.split("\n")[0] ?? "").length === CASES_EXPORT_CSV_HEADER.length, "工况 CSV 转义表头列数不对");
expect(CASES_EXPORT_DIFFERENCE_CLASS === "named_case", "工况导出类别不是 named_case");

}
