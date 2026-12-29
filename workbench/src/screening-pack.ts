import { isRecord, parseJsonObject } from "./json.ts";
import { parseScreening, type Screening } from "./screening.ts";
import { alignScreening } from "./screening-compare.ts";
import { maxReportBytes } from "./screening-selection.ts";

export interface PackReport {
  name: string;
  raw: string;
  data: Screening;
}
export interface ScreeningPack {
  title: string;
  count: number;
  groups: PackReport[][];
}
const sha = /^sha256:[0-9a-f]{64}$/;
const manifestName = "manifest.json";
const decoder = new TextDecoder("utf-8", { fatal: true });

function text(bytes: ArrayBuffer, name: string): string {
  try {
    return decoder.decode(bytes);
  } catch {
    throw new Error(name + " 不是有效的 UTF-8 文件。");
  }
}

function readDocument(raw: string, name: string): Record<string, unknown> {
  const doc = parseJsonObject(raw, name + " 的 JSON 无效。", name + " 缺少报告对象。");
  const h = doc.honesty;
  if (!isRecord(h) || h.output_marking !== "simulated" || h.scientific_status !== "unverified" ||
      h.sat_req_007 !== "not_satisfied" || h.stage_f !== "not_met" ||
      (doc.output_marking !== undefined && doc.output_marking !== h.output_marking) ||
      (doc.scientific_status !== undefined && doc.scientific_status !== h.scientific_status) ||
      (name === manifestName && (typeof h.note !== "string" || !h.note.trim()))) {
    throw new Error(name + " 的仿真或科学状态标记有误。");
  }
  return doc;
}

function sources(schemes: unknown): Set<string> {
  if (!Array.isArray(schemes) || !schemes.length) throw new Error("清单缺少方案。");
  const ids = new Set<string>();
  for (const scheme of schemes) {
    if (!isRecord(scheme) || typeof scheme.scheme_id !== "string" || !scheme.scheme_id.trim() ||
        typeof scheme.frozen_identity !== "string" || !sha.test(scheme.frozen_identity) ||
        typeof scheme.source_sha256 !== "string" || !sha.test(scheme.source_sha256)) {
      throw new Error("清单方案身份无效。");
    }
    const key = JSON.stringify([scheme.scheme_id, scheme.frozen_identity, scheme.source_sha256]);
    if (ids.has(key)) throw new Error("清单包含重复方案身份。");
    ids.add(key);
  }
  return ids;
}

async function hash(bytes: ArrayBuffer): Promise<string> {
  const digest = new Uint8Array(await crypto.subtle.digest("SHA-256", bytes));
  return "sha256:" + Array.from(digest, (b) => b.toString(16).padStart(2, "0")).join("");
}

function addReport(groups: PackReport[][], name: string, raw: string, ids: Set<string>): void {
  let data: Screening;
  try {
    data = parseScreening(raw);
  } catch (error) {
    throw new Error(name + " · " + (error instanceof Error ? error.message : "筛选报告有误"), { cause: error });
  }
  const r = data.report;
  if (!ids.has(JSON.stringify([r.baseline_id, r.baseline_frozen_identity, r.baseline_source_sha256]))) {
    throw new Error(name + " 的方案身份与清单不一致。");
  }
  // 使用与双报告视图相同的模型、阈值、轴和逐点对齐规则。
  for (const group of groups) {
    try {
      alignScreening(group[0]!.data, data);
    } catch {
      continue;
    }
    group.push({ name, raw, data });
    return;
  }
  groups.push([{ name, raw, data }]);
}

function indexFiles(files: File[]): Map<string, File> {
  if (files.length > 129 || files.reduce((total, f) => total + f.size, 0) > 64 * 1024 * 1024) {
    throw new Error("资料包最多含 128 份产物，总大小不超过 64 MiB。");
  }
  const index = new Map<string, File>();
  for (const file of files) {
    if ((file.webkitRelativePath && file.webkitRelativePath.split("/").length !== 2) ||
        !file.name || /[\\/\p{Cc}]/u.test(file.name) || index.has(file.name)) {
      throw new Error("请选择同一层的资料包文件，不能包含子目录或重名文件。");
    }
    if (file.size > maxReportBytes) throw new Error(file.name + " 超过单文件 2 MiB 限制。");
    index.set(file.name, file);
  }
  return index;
}

/** 仅访问用户选中的文件。所有产物通过后才返回候选，清单自身的来源仍需另行确认。 */
export async function readScreeningPack(files: File[]): Promise<ScreeningPack> {
  if (!globalThis.crypto?.subtle) throw new Error("资料包校验需要 HTTPS 或 localhost。");
  const remaining = indexFiles(files);
  const manifest = remaining.get(manifestName);
  if (!manifest) throw new Error("找不到 manifest.json，请选择 trade-pack 输出目录。");
  remaining.delete(manifestName);
  const doc = readDocument(text(await manifest.arrayBuffer(), manifestName), manifestName);
  if (typeof doc.title !== "string" || !doc.title.trim() || typeof doc.spec_sha256 !== "string" ||
      !sha.test(doc.spec_sha256) || !Array.isArray(doc.artifacts) || !doc.artifacts.length || doc.artifacts.length > 128) {
    throw new Error("资料包标题、输入身份或产物列表无效。");
  }
  const ids = sources(doc.schemes);
  const groups: PackReport[][] = [];
  for (const item of doc.artifacts) {
    if (!isRecord(item) || typeof item.name !== "string" || !item.name || item.name === manifestName ||
        item.name === "." || item.name === ".." || /[\\/\p{Cc}]/u.test(item.name) ||
        typeof item.sha256 !== "string" || !sha.test(item.sha256)) throw new Error("清单含无效文件名或摘要。");
    const name = item.name;
    const file = remaining.get(name);
    if (!file) throw new Error(name + " 缺失或在清单中重复。");
    remaining.delete(name);
    if (file.size !== item.bytes) throw new Error(name + " 字节数与清单不符。");
    const bytes = await file.arrayBuffer();
    if (await hash(bytes) !== item.sha256) throw new Error(name + " SHA-256 与清单不符。");
    if (name.toLowerCase().endsWith(".json")) {
      const raw = text(bytes, name);
      const report = readDocument(raw, name);
      if (Object.hasOwn(report, "screening")) addReport(groups, name, raw, ids);
    }
  }
  if (remaining.size) throw new Error("存在清单外文件 " + remaining.keys().next().value + "。");
  return { title: doc.title, count: doc.artifacts.length, groups };
}
