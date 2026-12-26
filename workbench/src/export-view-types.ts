import type { CaseKey, FactorKey } from "./audit-keys.ts";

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