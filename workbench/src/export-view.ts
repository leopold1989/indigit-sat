import { CASE_VIEWS, casePanelId, caseView, FACTOR_VIEWS, factorPanelId, factorView, caseKeyFromHash, factorKeyFromHash } from "./audit-keys.ts";
import type { CaseKey, FactorKey } from "./audit-keys.ts";
import type { DisplayFixture } from "./types.ts";
import { hashRouteId } from "./ui/hash-route.ts";

/**
 * 当前锚点对应哪一份已经加载的夹具。
 * 浏览器只按这个选择下载原文，不调用 sat，也不重算。
 * 没有单因素、工况、成像过境或地影参考锚点时，导出主对照。
 */
export type ExportView =
  | { kind: "compare" }
  | { kind: "factor"; key: FactorKey }
  | { kind: "case"; key: CaseKey }
  | { kind: "access" }
  | { kind: "reference-eclipse" }
  | { kind: "launch" }
  | { kind: "coverage" }
  | { kind: "conductance-network" }
  | { kind: "isl" }
  | { kind: "validation" };

/** 已发表夹具文件名。蓄电池和散热面积沿用现有文件名，不另起一份。 */
export const FACTOR_EXPORT_FILES = {
  altitude: "compare-altitude.txt",
  ltan: "compare-ltan.txt",
  attitude: "compare-attitude.txt",
  array_pointing: "compare-array-pointing.txt",
  battery_capacity: "compare-battery.txt",
  battery_usable_fraction: "compare-battery-usable-fraction.txt",
  battery_charge_discharge_efficiency: "compare-battery-charge-discharge-efficiency.txt",
  radiator_area: "compare-radiator.txt",
  array_area: "compare-array-area.txt",
  array_cell_efficiency: "compare-array-cell-efficiency.txt",
  array_efficiency_temperature_coeff: "compare-array-efficiency-temperature-coeff.txt",
  array_packing_factor: "compare-array-packing-factor.txt",
  iam: "compare-iam.txt",
  eol: "compare-eol.txt",
  line_loss: "compare-line-loss.txt",
  design_margin: "compare-design-margin.txt",
  array_solar_absorptance: "compare-array-solar-absorptance.txt",
  array_substrate_solar_absorptance: "compare-array-substrate-solar-absorptance.txt",
  eclipse_load: "compare-eclipse-load.txt",
  radiator_emissivity: "compare-radiator-emissivity.txt",
  radiator_solar_absorptance: "compare-radiator-solar-absorptance.txt",
  albedo: "compare-albedo.txt",
  earth_ir: "compare-earth-ir.txt",
  sunlit_load: "compare-sunlit-load.txt",
  solar_declination: "compare-solar-declination.txt",
  array_ir_emissivity: "compare-array-ir-emissivity.txt",
  body_solar_absorptance: "compare-body-solar-absorptance.txt",
  body_ir_emissivity: "compare-body-ir-emissivity.txt",
  body_radiator_conductance: "compare-body-radiator-conductance.txt",
  array_body_conductance: "compare-array-body-conductance.txt",
} as const satisfies Record<FactorKey, string>;

export const CASE_EXPORT_FILES = {
  hottest: "case-hottest.txt",
  coldest: "case-coldest.txt",
  unpowered: "case-unpowered.txt",
} as const satisfies Record<CaseKey, string>;

export const COMPARE_EXPORT_FILE = "compare.txt";
export const ACCESS_EXPORT_FILE = "imaging-access.json";
export const REFERENCE_EXPORT_FILE = "reference-eclipse.txt";
export const LAUNCH_EXPORT_FILE = "launch-constraint.txt";
export const COVERAGE_EXPORT_FILE = "coverage.txt";
export const CONDUCTANCE_NETWORK_EXPORT_FILE = "compare-conductance-network.txt";
export const ISL_EXPORT_FILE = "isl.txt";
export const VALIDATION_EXPORT_FILE = "validation-record.txt";

/** 第一行任务卡片和五拍播放都导出同一份已加载的成像 JSON。 */
export const ACCESS_EXPORT_IDS = ["access", "access-region", "access-pass", "access-bus"] as const;

/**
 * 页面已经读入的原文。缺的键表示这一视图没有载入，不能用别的内容填上。
 * 因素、工况、过境和地影参考可以晚于首屏才出现。
 */
export interface LoadedExportText {
  compareText: string;
  factors: Partial<Record<FactorKey, string>>;
  cases: Partial<Record<CaseKey, string>>;
  accessText: string | undefined;
  referenceText: string | undefined;
  launchText: string | undefined;
  coverageText: string | undefined;
  networkText: string | undefined;
  islText: string | undefined;
  validationText: string | undefined;
}

export interface ExportFile {
  filename: string;
  mediaType: "text/plain" | "application/json";
  body: string;
}

export function loadedExportFromFixture(
  fixture: DisplayFixture,
  accessText: string | undefined,
  referenceText: string | undefined,
  launchText: string | undefined = undefined,
  coverageText: string | undefined = undefined,
  networkText: string | undefined = undefined,
  islText: string | undefined = undefined,
  validationText: string | undefined = undefined,
): LoadedExportText {
  const factors = {} as Record<FactorKey, string>;
  for (const view of FACTOR_VIEWS) {
    factors[view.key] = fixture.factors[view.key].cli_text;
  }
  const cases = {} as Record<CaseKey, string>;
  for (const view of CASE_VIEWS) {
    cases[view.key] = fixture.cases[view.key].cli_text;
  }
  return {
    compareText: fixture.cli_text,
    factors,
    cases,
    accessText,
    referenceText,
    launchText,
    coverageText,
    networkText,
    islText,
    validationText,
  };
}

export function exportViewFromHash(hash: string): ExportView {
  const factor = factorKeyFromHash(hash);
  if (factor !== undefined) return { kind: "factor", key: factor };
  const analysisCase = caseKeyFromHash(hash);
  if (analysisCase !== undefined) return { kind: "case", key: analysisCase };
  const id = hashId(hash);
  if (isAccessExportId(id)) return { kind: "access" };
  if (id === "reference-eclipse") return { kind: "reference-eclipse" };
  if (id === "launch") return { kind: "launch" };
  if (id === "coverage") return { kind: "coverage" };
  if (id === "conductance-network") return { kind: "conductance-network" };
  if (id === "isl") return { kind: "isl" };
  if (id === "validation") return { kind: "validation" };
  return { kind: "compare" };
}

/** 工作区里对应当前导出视图的链接。主对照用 #compare。任务卡片用各自的子锚点。 */
export function currentNavHref(view: ExportView, hash = ""): string {
  switch (view.kind) {
    case "compare":
      return "#compare";
    case "factor":
      return `#${factorPanelId(view.key)}`;
    case "case":
      return `#${casePanelId(view.key)}`;
    case "access": {
      const id = hashId(hash);
      if (isAccessExportId(id)) return `#${id}`;
      return "#access";
    }
    case "reference-eclipse":
      return "#reference-eclipse";
    case "launch":
      return "#launch";
    case "coverage":
      return "#coverage";
    case "conductance-network":
      return "#conductance-network";
    case "isl":
      return "#isl";
    case "validation":
      return "#validation";
  }
}

function hashId(hash: string): string {
  return hashRouteId(hash);
}

function isAccessExportId(id: string): boolean {
  return (ACCESS_EXPORT_IDS as readonly string[]).includes(id);
}

export function exportControlText(view: ExportView): string {
  switch (view.kind) {
    case "compare":
      return "导出主对照";
    case "factor":
      return `导出${factorView(view.key).label}`;
    case "case":
      return `导出${caseView(view.key).label}`;
    case "access":
      return "导出成像过境";
    case "reference-eclipse":
      return "导出地影参考";
    case "launch":
      return "导出发射约束";
    case "coverage":
      return "导出覆盖与重访";
    case "conductance-network":
      return "导出导热网络";
    case "isl":
      return "导出星间视线";
    case "validation":
      return "导出验证清单";
  }
}

/** 可访问名称写明下载的是哪一份已加载原文。 */
export function exportControlName(view: ExportView): string {
  switch (view.kind) {
    case "compare":
      return "导出主对照，方案 A 与方案 B 的命令行原文";
    case "factor":
      return `导出${factorView(view.key).label}，这一单因素的命令行原文`;
    case "case":
      return `导出${caseView(view.key).label}，这一工况的命令行原文`;
    case "access":
      return "导出成像过境，已发表的成像访问 JSON";
    case "reference-eclipse":
      return "导出地影参考，已发表的地影参考原文";
    case "launch":
      return "导出发射约束，已发表的 launch-constraint 原文";
    case "coverage":
      return "导出覆盖与重访，已发表的 coverage 原文";
    case "conductance-network":
      return "导出导热网络，已发表的 compare-conductance-network 原文";
    case "isl":
      return "导出星间视线，已发表的 isl 原文";
    case "validation":
      return "导出验证清单，已发表的 validation-record 原文";
  }
}

/**
 * 返回已加载原文本身。
 * 正文不是重新解析后的数字，也不是另一份计算。
 * 这一视图没有载入时返回 undefined，调用方不得改写或补一份。
 */
export function exportFile(view: ExportView, loaded: LoadedExportText): ExportFile | undefined {
  switch (view.kind) {
    case "compare":
      return textFile(COMPARE_EXPORT_FILE, loaded.compareText);
    case "factor":
      return textFile(FACTOR_EXPORT_FILES[view.key], loaded.factors[view.key]);
    case "case":
      return textFile(CASE_EXPORT_FILES[view.key], loaded.cases[view.key]);
    case "access":
      return jsonFile(ACCESS_EXPORT_FILE, loaded.accessText);
    case "reference-eclipse":
      return textFile(REFERENCE_EXPORT_FILE, loaded.referenceText);
    case "launch":
      return textFile(LAUNCH_EXPORT_FILE, loaded.launchText);
    case "coverage":
      return textFile(COVERAGE_EXPORT_FILE, loaded.coverageText);
    case "conductance-network":
      return textFile(CONDUCTANCE_NETWORK_EXPORT_FILE, loaded.networkText);
    case "isl":
      return textFile(ISL_EXPORT_FILE, loaded.islText);
    case "validation":
      return textFile(VALIDATION_EXPORT_FILE, loaded.validationText);
  }
}

function textFile(filename: string, body: string | undefined): ExportFile | undefined {
  if (typeof body !== "string") return undefined;
  return { filename, mediaType: "text/plain", body };
}

function jsonFile(filename: string, body: string | undefined): ExportFile | undefined {
  if (typeof body !== "string") return undefined;
  return { filename, mediaType: "application/json", body };
}
