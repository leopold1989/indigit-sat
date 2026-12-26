import { h } from "./dom.ts";
import { displayCliNumber, verdictLabel } from "./labels.ts";
import { publishedMark } from "./parse-launch.ts";
import {
  inventoryGapLabel,
  inventoryGroupLabel,
  inventoryQuantityLabel,
  parseValidationRecord,
  validationStateLabel,
} from "./parse-validation.ts";
import type { ValidationRecord, ValidationRow, ValidationScheme } from "./parse-validation.ts";
import { failedShell } from "./render-shell.ts";
import { honestyChip, scanFact } from "./render-reading.ts";
import { blankAsMissing } from "./render-secondary-shared.ts";

/** `#validation`：只呈现已发表的验证台账。浏览器不计算误差。 */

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
