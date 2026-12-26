import { caseKeyFromHash, casePanelId, caseView, factorKeyFromHash, factorPanelId, factorView } from "./audit-keys.ts";
import { hashRouteId } from "./ui/hash-route.ts";
import {
  ACCESS_EXPORT_FILE,
  ACCESS_EXPORT_IDS,
  CASE_EXPORT_FILES,
  COMPARE_EXPORT_FILE,
  CONDUCTANCE_NETWORK_EXPORT_FILE,
  COVERAGE_EXPORT_FILE,
  FACTOR_EXPORT_FILES,
  ISL_EXPORT_FILE,
  LAUNCH_EXPORT_FILE,
  REFERENCE_EXPORT_FILE,
  VALIDATION_EXPORT_FILE,
} from "./export-view-files.ts";
import type { ExportFile, ExportView, LoadedExportText } from "./export-view-types.ts";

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

function hashId(hash: string): string {
  return hashRouteId(hash);
}

function isAccessExportId(id: string): boolean {
  return (ACCESS_EXPORT_IDS as readonly string[]).includes(id);
}

function textFile(filename: string, body: string | undefined): ExportFile | undefined {
  if (typeof body !== "string") return undefined;
  return { filename, mediaType: "text/plain", body };
}

function jsonFile(filename: string, body: string | undefined): ExportFile | undefined {
  if (typeof body !== "string") return undefined;
  return { filename, mediaType: "application/json", body };
}