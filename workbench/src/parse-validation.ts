import { quantityLabel } from "./labels.ts";

/**
 * 只拆 `sat validation-record` 已经印出的键值和清单行。
 * 不把字符串再解析成浮点数，不计算误差、残差或验证结论。
 */
export interface ValidationRow {
  group: string;
  quantity: string;
  unit: string;
  modelOutput: string;
  outputMarking: string;
  scientificStatus: string;
  referenceMeasurement: string;
  error: string;
  uncertainty: string;
  calibrationSource: string;
  validationSource: string;
}

export interface ValidationScheme {
  schemeId: string;
  frozenIdentity: string;
  sourceSha256: string;
  scientificStatus: string;
  outputMarking: string;
  nodeKind: string;
  rows: ValidationRow[];
}

export interface ValidationRecord {
  role: string;
  scientificStatus: string;
  outputMarking: string;
  satReq007: string;
  stageFExit: string;
  accuracyGate: string;
  calibrationSourceRole: string;
  validationSourceRole: string;
  calibrationSource: string;
  validationSource: string;
  calibrationSet: string;
  independentValidationSet: string;
  literatureRole: string;
  registeredLiterature: string;
  referenceMeasurement: string;
  error: string;
  uncertainty: string;
  simulatedAsMeasurement: string;
  simulatedAsValidationReference: string;
  optionalEclipseReference: string;
  timeRefinement: string;
  authorizedFactors: string;
  energyLedger: string;
  orbitInputs: string;
  schemeCount: string;
  quantityCount: string;
  note: string;
  schemes: ValidationScheme[];
}

const SCHEME = "indigit-sat validation-scheme\n";

export function parseValidationRecord(text: string): ValidationRecord {
  if (!text.startsWith("indigit-sat validation-record\n")) {
    throw new Error("验证清单原文没有命令输出");
  }
  const parts = text.split(SCHEME);
  if (parts.length < 2) {
    throw new Error("验证清单原文没有方案");
  }
  const header = fieldsOf(parts[0] ?? "");
  const read = (key: string): string => header[key] ?? "";
  return {
    role: read("role"),
    scientificStatus: read("scientific_status"),
    outputMarking: read("output_marking"),
    satReq007: read("sat_req_007"),
    stageFExit: read("stage_f_exit"),
    accuracyGate: read("accuracy_gate"),
    calibrationSourceRole: read("calibration_source_role"),
    validationSourceRole: read("validation_source_role"),
    calibrationSource: read("calibration_source"),
    validationSource: read("validation_source"),
    calibrationSet: read("calibration_set"),
    independentValidationSet: read("independent_validation_set"),
    literatureRole: read("literature_role"),
    registeredLiterature: read("registered_literature"),
    referenceMeasurement: read("reference_measurement"),
    error: read("error"),
    uncertainty: read("uncertainty"),
    simulatedAsMeasurement: read("simulated_as_measurement"),
    simulatedAsValidationReference: read("simulated_as_validation_reference"),
    optionalEclipseReference: read("optional_eclipse_reference"),
    timeRefinement: read("time_refinement"),
    authorizedFactors: read("authorized_factors"),
    energyLedger: read("energy_ledger"),
    orbitInputs: read("orbit_inputs"),
    schemeCount: read("scheme_count"),
    quantityCount: read("quantity_count"),
    note: read("note"),
    schemes: parts.slice(1).map((part) => schemeFromBlock(part)),
  };
}

function fieldsOf(block: string): Record<string, string> {
  const fields: Record<string, string> = {};
  for (const line of block.split("\n")) {
    const cut = line.indexOf(": ");
    if (cut <= 0) continue;
    const key = line.slice(0, cut);
    if (fields[key] === undefined) fields[key] = line.slice(cut + 2);
  }
  return fields;
}

function schemeFromBlock(block: string): ValidationScheme {
  const cut = block.indexOf("\ncolumn\t");
  if (cut < 0) {
    throw new Error("验证清单原文没有清单表");
  }
  const header = fieldsOf(block.slice(0, cut));
  const read = (key: string): string => header[key] ?? "";
  const rows: ValidationRow[] = [];
  for (const line of block.slice(cut + 1).split("\n")) {
    if (line === "" || line.startsWith("column\t")) continue;
    if (!line.startsWith("inventory\t")) {
      throw new Error("验证清单原文有未识别的行");
    }
    const fields = line.split("\t");
    if (fields.length !== 12) {
      throw new Error("验证清单原文的列数不对");
    }
    rows.push({
      group: fields[1] ?? "",
      quantity: fields[2] ?? "",
      unit: fields[3] ?? "",
      modelOutput: fields[4] ?? "",
      outputMarking: fields[5] ?? "",
      scientificStatus: fields[6] ?? "",
      referenceMeasurement: fields[7] ?? "",
      error: fields[8] ?? "",
      uncertainty: fields[9] ?? "",
      calibrationSource: fields[10] ?? "",
      validationSource: fields[11] ?? "",
    });
  }
  if (rows.length === 0) {
    throw new Error("验证清单原文没有已发表量");
  }
  return {
    schemeId: read("scheme_id"),
    frozenIdentity: read("frozen_identity"),
    sourceSha256: read("source_sha256"),
    scientificStatus: read("scientific_status"),
    outputMarking: read("output_marking"),
    nodeKind: read("node_kind"),
    rows,
  };
}

/** 只翻译命令行已经印出的分组词。 */
export function inventoryGroupLabel(group: string): string {
  if (group === "value") return "已发表量";
  if (group === "auxiliary") return "辅助量";
  if (group === "ledger") return "能量账";
  if (group === "eclipse_energy") return "地影能量";
  if (group === "eclipse_verdict") return "地影结论";
  if (group === "") return "缺失";
  return group;
}

/** 只翻译命令行已经印出的量名。地影结论不是新的物理量。 */
export function inventoryQuantityLabel(name: string): string {
  if (name === "eclipse_verdict") return "地影结论";
  if (name === "") return "缺失";
  return quantityLabel(name);
}

/** 缺失保持缺失。其他词原样留下，不改写成测量或误差。 */
export function inventoryGapLabel(word: string): string {
  if (word === "") return "缺失";
  if (word === "missing") return "缺失 · missing";
  return word;
}

/** 只翻译台账抬头里已经印出的状态词。 */
export function validationStateLabel(word: string): string {
  if (word === "") return "缺失";
  if (word === "not_satisfied") return "未满足 · not_satisfied";
  if (word === "not_met") return "未达成 · not_met";
  if (word === "pending_owner_and_domain_review") return "待所有者与领域评审 · pending_owner_and_domain_review";
  if (word === "separate") return "分开 · separate";
  if (word === "none") return "无 · none";
  if (word === "input") return "输入 · input";
  if (word === "not_promoted") return "未提升 · not_promoted";
  if (word === "false") return "否 · false";
  if (word === "not_a_validation_reference") return "不是验证参考 · not_a_validation_reference";
  if (word === "not_a_validation_error") return "不是验证误差 · not_a_validation_error";
  if (word === "unchanged") return "未改 · unchanged";
  if (word === "not_rewritten") return "未改写 · not_rewritten";
  if (word === "missing") return "缺失 · missing";
  return word;
}
