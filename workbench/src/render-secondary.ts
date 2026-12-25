import { h } from "./dom.ts";
import { displayCliNumber, quantityLabel, verdictLabel } from "./labels.ts";
import {
  agreementLabel,
  consistencyLabel,
  disagreementLabel,
  parseLaunchReports,
  publishedMark,
} from "./parse-launch.ts";
import type { LaunchReport } from "./parse-launch.ts";
import { coverageLabel, parseCoverageReport, publishedBoolWord, publishedInterval } from "./parse-coverage.ts";
import type { CoverageReport, CoverageScheme } from "./parse-coverage.ts";
import { islLimitLabel, islSampleLabel, losLabel, parseISLReport } from "./parse-isl.ts";
import type { ISLCraft, ISLLink, ISLReport } from "./parse-isl.ts";
import {
  inventoryGapLabel,
  inventoryGroupLabel,
  inventoryQuantityLabel,
  parseValidationRecord,
  validationStateLabel,
} from "./parse-validation.ts";
import type { ValidationRecord, ValidationRow, ValidationScheme } from "./parse-validation.ts";
import { parseCompare } from "./parse-compare.ts";
import { differenceText, temperatureLedgerRows, unchangedNames } from "./partition.ts";
import { failedShell } from "./render-shell.ts";
import { honestyChip, noteLine, scanFact, scanLine } from "./render-reading.ts";

/**
 * 次级审计视图：只在打开 #launch、#coverage、#isl、#validation、#conductance-network 时载入。
 * 只呈现已经发表的夹具。解析失败时给出诚实失败壳，不写替代数值。
 */

export function launchLoaded(text: string): HTMLElement {
  let reports: LaunchReport[];
  try {
    reports = parseLaunchReports(text);
  } catch (error) {
    const message = error instanceof Error ? error.message : "发射约束原文读不出来";
    return launchFailed(message);
  }
  const first = reports[0];
  return h("section", { className: "card card-span-6 reading", attrs: { id: "launch" } }, [
    h("h2", { text: "发射约束" }),
    h("p", {
      className: "card-note",
      text: "已发表的质量、包络和入轨假定。浏览器不求解运载能力，不重算入轨，也不改写轨道高度或升交点地方时 LTAN。这不是火箭飞行，也不是运载选型。",
    }),
    readingMarks(first?.scientificStatus ?? "", first?.outputMarking ?? ""),
    h("div", { className: "launch-export-host", attrs: { id: "launch-export" } }),
    h("div", { className: "lead-trades" }, reports.map((report) => launchCard(report))),
  ]);
}

export function networkLoaded(text: string): HTMLElement {
  let compare: ReturnType<typeof parseCompare>;
  try {
    compare = parseCompare(text);
  } catch (error) {
    const message = error instanceof Error ? error.message : "导热网络对照读不出来";
    return networkFailed(message);
  }
  const unchanged = unchangedNames(compare.unchangedQuantities);
  const lines = [
    ...temperatureLedgerRows(compare.ledger),
    ...compare.ledger.filter((row) => row.name === "array_generation_w" || row.name === "power_margin_w"),
    ...compare.eclipseEnergy,
  ];
  return h("section", { className: "card card-span-6 reading", attrs: { id: "conductance-network" } }, [
    h("h2", { text: "导热网络" }),
    h("p", {
      className: "card-note",
      text: "已发表的线性导热。节点只是帆板、本体和散热面。浏览器只显示命令行原文，不解这个网络，也不把差值为 0 的发电或地影焦耳改写成不变。",
    }),
    readingMarks(compare.scientificStatus, compare.outputMarking),
    h("div", { className: "conductance-network-export-host", attrs: { id: "conductance-network-export" } }),
    h("div", { className: "scan" }, [
      scanLine("difference_class", compare.differenceClass),
      scanLine("single_factor", compare.singleFactor === "" ? "缺失" : compare.singleFactor),
      scanLine("changed_inputs", compare.changedInputs.length === 0 ? "none" : compare.changedInputs.join(" ")),
      ...lines.map((row) => scanLine(
        quantityLabel(row.name),
        `${compare.schemeA.id} ${displayCliNumber(row.schemeA.raw, row.schemeA.present)} ${row.unit} · ${compare.schemeB.id} ${displayCliNumber(row.schemeB.raw, row.schemeB.present)} ${row.unit} · 对照 ${differenceText(unchanged, row.name, row.difference)}`,
      )),
    ]),
    h("ul", { className: "notes" }, compare.notes.filter((note) => note.includes("线性导热网络")).map((note) => h("li", { text: note }))),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "命令行原文" }),
      h("pre", { text }),
    ]),
  ]);
}

export function networkFailed(message: string): HTMLElement {
  return failedShell("conductance-network", "导热网络", message, "card-span-6");
}

export function islLoaded(text: string): HTMLElement {
  let report: ISLReport;
  try {
    report = parseISLReport(text);
  } catch (error) {
    const message = error instanceof Error ? error.message : "星间视线原文读不出来";
    return islFailed(message);
  }
  return h("section", { className: "card card-span-6 reading", attrs: { id: "isl" } }, [
    h("h2", { text: "星间视线" }),
    h("p", {
      className: "card-note",
      text: "两份设计轨道在假定轨道正午的几何视线。浏览器不求解距离或地球遮挡，也不根据星历目录预测下一次建链。高度和升交点地方时 LTAN 仍是方案输入。",
    }),
    h("div", { className: "reading-marks" }, [
      honestyChip(publishedMark(report.scientificStatus)),
      honestyChip(publishedMark(report.outputMarking)),
    ]),
    h("div", { className: "isl-export-host", attrs: { id: "isl-export" } }),
    h("div", { className: "lead-trades" }, [
      islSummary(report),
      ...report.craft.map((craft) => islCraftCard(craft)),
      ...report.links.map((link) => islLinkCard(link)),
    ]),
  ]);
}

export function islFailed(message: string): HTMLElement {
  return failedShell("isl", "星间视线", message, "card-span-6");
}

export function validationLoaded(text: string): HTMLElement {
  let record: ValidationRecord;
  try {
    record = parseValidationRecord(text);
  } catch (error) {
    const message = error instanceof Error ? error.message : "验证清单原文读不出来";
    return validationFailed(message);
  }
  return h("section", { className: "card card-span-6 reading", attrs: { id: "validation" } }, [
    h("h2", { text: "验证清单" }),
    h("div", { className: "reading-marks" }, [
      honestyChip(publishedMark(record.scientificStatus)),
      honestyChip(publishedMark(record.outputMarking)),
    ]),
    h("div", { className: "validation-export-host", attrs: { id: "validation-export" } }),
    h("div", { className: "reading-stack" }, [
      validationSummary(record),
      ...record.schemes.map((scheme) => validationSchemeCard(scheme, record)),
    ]),
  ]);
}

export function validationFailed(message: string): HTMLElement {
  return failedShell("validation", "验证清单", message, "card-span-6");
}

function validationSummary(record: ValidationRecord): HTMLElement {
  return h("article", { className: "card inventory-card" }, [
    h("h2", { text: "台账" }),
    h("div", { className: "scan-facts" }, [
      scanFact("SAT-REQ-007", validationStateLabel(record.satReq007), false),
      scanFact("阶段 F 退出", validationStateLabel(record.stageFExit), false),
      scanFact("精度门", validationStateLabel(record.accuracyGate), false),
      scanFact("校准来源角色", validationStateLabel(record.calibrationSourceRole), false),
      scanFact("验证来源角色", validationStateLabel(record.validationSourceRole), false),
      scanFact("校准来源", inventoryGapLabel(record.calibrationSource), false),
      scanFact("验证来源", inventoryGapLabel(record.validationSource), false),
      scanFact("校准集", validationStateLabel(record.calibrationSet), false),
      scanFact("独立验证集", validationStateLabel(record.independentValidationSet), false),
      scanFact("已登记文献", validationStateLabel(record.literatureRole), false),
      scanFact("文献是否提升", validationStateLabel(record.registeredLiterature), false),
      scanFact("参考测量", inventoryGapLabel(record.referenceMeasurement), false),
      scanFact("误差", inventoryGapLabel(record.error), false),
      scanFact("不确定度", inventoryGapLabel(record.uncertainty), false),
      scanFact("仿真写成测量", validationStateLabel(record.simulatedAsMeasurement), false),
      scanFact("仿真当作验证参考", validationStateLabel(record.simulatedAsValidationReference), false),
      scanFact("可选地影参考", validationStateLabel(record.optionalEclipseReference), false),
      scanFact("时间细化", validationStateLabel(record.timeRefinement), false),
      scanFact("授权因素", validationStateLabel(record.authorizedFactors), false),
      scanFact("能量账", validationStateLabel(record.energyLedger), false),
      scanFact("方案轨道", validationStateLabel(record.orbitInputs), false),
      scanFact("方案份数", blankAsMissing(record.schemeCount), false),
      scanFact("已发表量行数", blankAsMissing(record.quantityCount), false),
    ]),
  ]);
}

function validationSchemeCard(scheme: ValidationScheme, record: ValidationRecord): HTMLElement {
  const title = scheme.schemeId === "" ? "缺失" : scheme.schemeId;
  const marks = scheme.scientificStatus === record.scientificStatus
    ? []
    : [honestyChip(publishedMark(scheme.scientificStatus))];
  const facts = [scanFact("节点地方时", publishedMark(scheme.nodeKind), false)];
  if (scheme.outputMarking !== record.outputMarking) {
    facts.unshift(scanFact("标记", publishedMark(scheme.outputMarking), false));
  }
  return h("article", { className: "card inventory-card" }, [
    h("h2", { className: title === "缺失" ? "mark-gap" : undefined, text: title }),
    ...(marks.length > 0 ? [h("div", { className: "reading-marks" }, marks)] : []),
    h("p", { className: "hash", text: `冻结身份 ${blankAsMissing(scheme.frozenIdentity)}` }),
    h("div", { className: "scan-facts" }, facts),
    ...rowsByGroup(scheme.rows).map((rows) => validationGroup(rows, scheme, record)),
  ]);
}

function rowsByGroup(rows: readonly ValidationRow[]): ValidationRow[][] {
  const order: string[] = [];
  const buckets = new Map<string, ValidationRow[]>();
  for (const row of rows) {
    const bucket = buckets.get(row.group);
    if (bucket === undefined) {
      order.push(row.group);
      buckets.set(row.group, [row]);
    } else {
      bucket.push(row);
    }
  }
  const grouped: ValidationRow[][] = [];
  for (const group of order) {
    const bucket = buckets.get(group);
    if (bucket !== undefined) grouped.push(bucket);
  }
  return grouped;
}

function validationGroup(rows: readonly ValidationRow[], scheme: ValidationScheme, record: ValidationRecord): HTMLElement {
  return h("div", { className: "reading-group" }, [
    h("h3", { text: inventoryGroupLabel(rows[0]?.group ?? "") }),
    ...rows.map((row) => validationReadingRow(row, scheme, record)),
  ]);
}

function validationReadingRow(row: ValidationRow, scheme: ValidationScheme, record: ValidationRecord): HTMLElement {
  const figure = inventoryModelOutput(row);
  const children: Node[] = [
    h("p", { className: "scan-line" }, [
      h("span", { className: "lead-side", text: inventoryQuantityLabel(row.quantity) }),
      h("strong", { className: figure.includes("缺失") ? "lead-figure mark-gap" : "lead-figure", text: figure }),
    ]),
  ];
  if (!rowRepeatsShown(row, scheme, record)) {
    children.push(h("p", { className: "reading-honesty", text: validationHonesty(row) }));
  }
  return h("div", { className: "reading-row" }, children);
}

/** 这一行的标记和缺口与方案卡、台账抬头相同，再写一遍不增加信息。 */
function rowRepeatsShown(row: ValidationRow, scheme: ValidationScheme, record: ValidationRecord): boolean {
  return row.outputMarking === scheme.outputMarking
    && row.scientificStatus === scheme.scientificStatus
    && row.referenceMeasurement === record.referenceMeasurement
    && row.error === record.error
    && row.uncertainty === record.uncertainty
    && row.calibrationSource === record.calibrationSource
    && row.validationSource === record.validationSource;
}

function validationHonesty(row: ValidationRow): string {
  return [
    publishedMark(row.outputMarking),
    publishedMark(row.scientificStatus),
    `参考测量 ${inventoryGapLabel(row.referenceMeasurement)}`,
    `误差 ${inventoryGapLabel(row.error)}`,
    `不确定度 ${inventoryGapLabel(row.uncertainty)}`,
    `校准来源 ${inventoryGapLabel(row.calibrationSource)}`,
    `验证来源 ${inventoryGapLabel(row.validationSource)}`,
  ].join(" · ");
}

function inventoryModelOutput(row: ValidationRow): string {
  if (row.group === "eclipse_verdict") return verdictLabel(row.modelOutput);
  if (row.modelOutput === "" || row.modelOutput === "missing") return "缺失";
  if (row.unit === "") return displayCliNumber(row.modelOutput, true);
  return `${displayCliNumber(row.modelOutput, true)} ${row.unit}`;
}

function islSummary(report: ISLReport): HTMLElement {
  return h("article", { className: "card lead-card" }, [
    h("h2", { text: islSampleLabel(report.sample) }),
    noteLine(publishedMark(report.psiSource)),
    h("div", { className: "scan" }, [
      scanLine("ψ", publishedQuantity(report.psiRad, report.psiUnit)),
      scanLine("地名", publishedMark(report.placeName)),
      scanLine("历元", publishedMark(report.epoch)),
      scanLine("航天器", blankAsMissing(report.spacecraftCount)),
      scanLine("视线", blankAsMissing(report.linkCount)),
      scanLine("地球半径", publishedQuantity(report.earthRadiusM, report.earthRadiusUnit)),
      scanLine("太阳赤纬", publishedQuantity(report.solarDeclinationRad, report.solarDeclinationUnit)),
      scanLine("星历目录", islLimitLabel(report.catalog)),
      scanLine("下一次建链", islLimitLabel(report.nextPass)),
      scanLine("能量账", publishedMark(report.energyLedger)),
      scanLine("授权因素", publishedMark(report.authorizedFactors)),
      scanLine("方案轨道", publishedMark(report.orbitInputs)),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan" }, [
        scanLine("sample", blankAsMissing(report.sample)),
        scanLine("psi_rad", blankAsMissing(report.psiRad)),
        scanLine("psi_source", blankAsMissing(report.psiSource)),
        scanLine("spacecraft_count", blankAsMissing(report.spacecraftCount)),
        scanLine("link_count", blankAsMissing(report.linkCount)),
        scanLine("place_name", blankAsMissing(report.placeName)),
        scanLine("epoch", blankAsMissing(report.epoch)),
        scanLine("catalog", blankAsMissing(report.catalog)),
        scanLine("next_pass", blankAsMissing(report.nextPass)),
        scanLine("scientific_status", blankAsMissing(report.scientificStatus)),
        scanLine("output_marking", blankAsMissing(report.outputMarking)),
      ]),
    ]),
  ]);
}

function islCraftCard(craft: ISLCraft): HTMLElement {
  const title = craft.schemeId === "" ? "缺失" : craft.schemeId;
  return h("article", { className: "card lead-card" }, [
    h("h2", { text: title }),
    noteLine(publishedMark(craft.altitudeSource)),
    h("div", { className: "scan" }, [
      scanLine("轨道高度", publishedQuantity(craft.altitudeM, craft.altitudeUnit)),
      scanLine("升交点地方时", publishedLocalTime(craft.ltanH, craft.ltanUnit, craft.nodeKind)),
      scanLine("半长轴", publishedQuantity(craft.semiMajorAxisM, craft.semiMajorAxisUnit)),
      scanLine("倾角", publishedQuantity(craft.inclinationRad, craft.inclinationUnit)),
      scanLine("半长轴标记", publishedMark(craft.semiMajorAxisMarking)),
      scanLine("倾角标记", publishedMark(craft.inclinationMarking)),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan" }, [
        scanLine("frozen_identity", blankAsMissing(craft.frozenIdentity)),
        scanLine("altitude_m", blankAsMissing(craft.altitudeM)),
        scanLine("ltan_h", blankAsMissing(craft.ltanH)),
        scanLine("node_kind", blankAsMissing(craft.nodeKind)),
        scanLine("semi_major_axis_m", blankAsMissing(craft.semiMajorAxisM)),
        scanLine("inclination_rad", blankAsMissing(craft.inclinationRad)),
      ]),
    ]),
  ]);
}

function islLinkCard(link: ISLLink): HTMLElement {
  const from = link.fromSchemeId === "" ? "缺失" : link.fromSchemeId;
  const to = link.toSchemeId === "" ? "缺失" : link.toSchemeId;
  return h("article", { className: "card lead-card" }, [
    h("h2", { text: losLabel(link.geometricLos) }),
    noteLine(`${from} → ${to}`),
    h("div", { className: "scan" }, [
      scanLine("距离", publishedQuantity(link.rangeM, link.rangeUnit)),
      scanLine("距离标记", publishedMark(link.rangeMarking)),
      scanLine("地球遮挡", publishedBoolWord(link.earthOcculted)),
      scanLine("视线标记", publishedMark(link.geometricLosMarking)),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan" }, [
        scanLine("from_scheme_id", blankAsMissing(link.fromSchemeId)),
        scanLine("to_scheme_id", blankAsMissing(link.toSchemeId)),
        scanLine("range_m", blankAsMissing(link.rangeM)),
        scanLine("earth_occulted", blankAsMissing(link.earthOcculted)),
        scanLine("geometric_los", blankAsMissing(link.geometricLos)),
      ]),
    ]),
  ]);
}

export function launchFailed(message: string): HTMLElement {
  return failedShell("launch", "发射约束", message, "card-span-6");
}

export function coverageLoaded(text: string): HTMLElement {
  let report: CoverageReport;
  try {
    report = parseCoverageReport(text);
  } catch (error) {
    const message = error instanceof Error ? error.message : "覆盖与重访原文读不出来";
    return coverageFailed(message);
  }
  return h("section", { className: "card card-span-6 reading", attrs: { id: "coverage" } }, [
    h("h2", { text: "覆盖与重访" }),
    h("p", {
      className: "card-note",
      text: "同一假定区域上已经发表的几何覆盖。浏览器不求解覆盖，不重算重访，也不根据星历目录预测下一次过境。高度和升交点地方时 LTAN 仍是方案输入。",
    }),
    h("div", { className: "reading-marks" }, [
      honestyChip(publishedMark(report.scientificStatus)),
      honestyChip(publishedMark(report.outputMarking)),
    ]),
    h("div", { className: "coverage-export-host", attrs: { id: "coverage-export" } }),
    h("div", { className: "lead-trades" }, [coverageSummary(report), ...report.schemes.map((scheme) => coverageSchemeCard(scheme))]),
  ]);
}

export function coverageFailed(message: string): HTMLElement {
  return failedShell("coverage", "覆盖与重访", message, "card-span-6");
}

function coverageSummary(report: CoverageReport): HTMLElement {
  return h("article", { className: "card lead-card" }, [
    h("h2", { text: "同一假定区域" }),
    noteLine(publishedBoolWord(report.sameTarget)),
    h("div", { className: "scan" }, [
      scanLine("沿轨角", publishedQuantity(report.targetOrbitAngleRad, report.targetOrbitAngleUnit)),
      scanLine("跨轨角", publishedQuantity(report.targetCrossTrackRad, report.targetCrossTrackUnit)),
      scanLine("已发表访问", blankAsMissing(report.publishedAccessCount)),
      scanLine("几何覆盖", blankAsMissing(report.coverageCount)),
      scanLine("重访间隔", publishedInterval(report.revisitIntervalS, report.revisitIntervalUnit)),
      scanLine("地名", publishedMark(report.placeName)),
      scanLine("历元", publishedMark(report.epoch)),
      scanLine("目标来源", publishedMark(report.targetOrbitAngleSource)),
      scanLine("重访来源", publishedMark(report.revisitIntervalSource)),
      scanLine("能量账", publishedMark(report.energyLedger)),
      scanLine("授权因素", publishedMark(report.authorizedFactors)),
      scanLine("方案轨道", publishedMark(report.orbitInputs)),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan" }, [
        scanLine("same_target", blankAsMissing(report.sameTarget)),
        scanLine("coverage_count", blankAsMissing(report.coverageCount)),
        scanLine("revisit_interval_s", blankAsMissing(report.revisitIntervalS)),
        scanLine("place_name", blankAsMissing(report.placeName)),
        scanLine("epoch", blankAsMissing(report.epoch)),
        scanLine("scientific_status", blankAsMissing(report.scientificStatus)),
        scanLine("output_marking", blankAsMissing(report.outputMarking)),
      ]),
    ]),
  ]);
}

function coverageSchemeCard(scheme: CoverageScheme): HTMLElement {
  const title = scheme.schemeId === "" ? "缺失" : scheme.schemeId;
  return h("article", { className: "card lead-card" }, [
    h("h2", { text: title }),
    noteLine(scheme.lightingLabel === "" ? "缺失" : scheme.lightingLabel),
    h("div", { className: "scan" }, [
      scanLine("访问", blankAsMissing(scheme.accessId)),
      scanLine("几何覆盖", coverageLabel(scheme.coverage)),
      scanLine("几何可达", publishedBoolWord(scheme.geometryReachable)),
      scanLine("光照差", publishedBoolWord(scheme.lightingPoor)),
      scanLine("目标太阳高度", publishedQuantity(scheme.sunElevationRad, scheme.sunElevationUnit)),
      scanLine("太阳高度标记", publishedMark(scheme.sunElevationMarking)),
      scanLine("轨道高度", publishedQuantity(scheme.altitudeM, scheme.altitudeUnit)),
      scanLine("升交点地方时", publishedLocalTime(scheme.ltanH, scheme.ltanUnit, scheme.nodeKind)),
      scanLine("高度来源", publishedMark(scheme.altitudeSource)),
      scanLine("访问来源", publishedMark(scheme.accessSource)),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan" }, [
        scanLine("coverage", blankAsMissing(scheme.coverage)),
        scanLine("geometry_reachable", blankAsMissing(scheme.geometryReachable)),
        scanLine("lighting_verdict", blankAsMissing(scheme.lightingVerdict)),
        scanLine("lighting_poor", blankAsMissing(scheme.lightingPoor)),
      ]),
    ]),
  ]);
}

function launchCard(report: LaunchReport): HTMLElement {
  return h("article", { className: "card lead-card" }, [
    h("h2", { text: consistencyLabel(report.consistency) }),
    noteLine(report.schemeId === "" ? "缺失" : report.schemeId),
    h("div", { className: "scan" }, [
      scanLine("质量", publishedQuantity(report.massKg, report.massUnit)),
      scanLine("包络", publishedEnvelope(report)),
      scanLine("入轨高度", publishedQuantity(report.injectionAltitudeM, report.injectionAltitudeUnit)),
      scanLine("入轨升交点地方时", publishedLocalTime(report.injectionLtanH, report.injectionLtanUnit, report.injectionNodeKind)),
      scanLine("方案轨道高度", publishedQuantity(report.schemeAltitudeM, report.schemeAltitudeUnit)),
      scanLine("方案升交点地方时", publishedLocalTime(report.schemeLtanH, report.schemeLtanUnit, report.schemeNodeKind)),
      scanLine("高度对照", agreementLabel(report.altitudeAgreement)),
      scanLine("LTAN 对照", agreementLabel(report.ltanAgreement)),
      scanLine("不一致项", disagreementLabel(report.disagreement)),
      scanLine("来源", `质量 ${publishedMark(report.massSource)} · 包络 ${publishedMark(report.envelopeSource)} · 入轨 ${publishedMark(report.injectionAltitudeSource)}`),
      scanLine("质量、质心、惯量", publishedMark(report.massProperties)),
      scanLine("能量账", publishedMark(report.energyLedger)),
      scanLine("方案轨道", publishedMark(report.orbitInputs)),
      scanLine("授权因素", publishedMark(report.authorizedFactors)),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan" }, [
        scanLine("injection_consistency", blankAsMissing(report.consistency)),
        scanLine("altitude_agreement", blankAsMissing(report.altitudeAgreement)),
        scanLine("ltan_agreement", blankAsMissing(report.ltanAgreement)),
        scanLine("disagreement", blankAsMissing(report.disagreement)),
        scanLine("mass_source", blankAsMissing(report.massSource)),
        scanLine("scientific_status", blankAsMissing(report.scientificStatus)),
        scanLine("output_marking", blankAsMissing(report.outputMarking)),
      ]),
    ]),
  ]);
}

function blankAsMissing(word: string): string {
  return word === "" ? "缺失" : word;
}

function publishedQuantity(value: string, unit: string): string {
  if (value === "" || unit === "") return "缺失";
  return `${displayCliNumber(value, true)} ${unit}`;
}

/** 三条已发表边长并列显示，不计算体积。 */
function publishedEnvelope(report: LaunchReport): string {
  if (report.envelopeXM === "" || report.envelopeYM === "" || report.envelopeZM === "" || report.envelopeUnit === "") return "缺失";
  return `${displayCliNumber(report.envelopeXM, true)} × ${displayCliNumber(report.envelopeYM, true)} × ${displayCliNumber(report.envelopeZM, true)} ${report.envelopeUnit}`;
}

function publishedLocalTime(value: string, unit: string, nodeKind: string): string {
  const quantity = publishedQuantity(value, unit);
  if (quantity === "缺失" && nodeKind === "") return "缺失";
  return `${quantity} · ${publishedMark(nodeKind)}`;
}

function readingMarks(scientificStatus: string, outputMarking: string): HTMLElement {
  return h("div", { className: "reading-marks" }, [
    honestyChip(publishedMark(scientificStatus)),
    honestyChip(publishedMark(outputMarking)),
  ]);
}
