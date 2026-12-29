import { emptyPoints, readPoints, type PointReview } from "./point-marks.ts";
import { readGP, type CatalogEntry } from "./catalog.ts";
import { isRecord, parseJsonObject } from "./json.ts";
import { parseSelection, type Selection, type SelectionView } from "./screening-selection.ts";
import { statuses } from "./screening.ts";
import { pairViews } from "./screening-compare.ts";

export const maxReviewBytes = 10 * 1024 * 1024;
export const maxNote = 2000;
const legacy = "indigit-sat/review-v1";
const withPoints = "indigit-sat/review-v2";
const withProgress = "indigit-sat/review-v3";

export interface Review {
  entries: CatalogEntry[];
  reports: string[];
  view: SelectionView;
  points?: PointReview;
  note: string;
}

export interface CheckedReview {
  entries: CatalogEntry[];
  reports: string[];
  selection: Selection;
  points: PointReview;
  note: string;
}

async function digest(content: unknown): Promise<string> {
  if (!globalThis.crypto?.subtle) throw new Error("校验复核文件需要 HTTPS 或 localhost。");
  const bytes = new TextEncoder().encode(JSON.stringify(content));
  const result = await crypto.subtle.digest("SHA-256", bytes);
  return Array.from(new Uint8Array(result), (value) => value.toString(16).padStart(2, "0")).join("");
}

export async function encodeReview({ entries, reports, view, note, points }: Review): Promise<string> {
  const snapshots = entries.map((entry) => ({ csv: entry.raw, source: entry.archiveSource ?? entry.source }));
  const track = points?.marks.some((mark) => mark.progress !== undefined && mark.progress !== "pending");
  const schema = track ? withProgress : points?.marks.length ? withPoints : legacy;
  // 摘要计算为异步操作，点击后继续输入的备注不得改变已送检的内容。
  const content = { snapshots, reports, view, note, ...(points?.marks.length ? {
    points: {
      marks: points.marks.map(({ index, note, progress }) => ({ index, note, ...(track ? { progress: progress ?? "pending" } : {}) })),
      focus: points.focus,
    },
  } : {}) };
  const sha256 = await digest(content);
  return JSON.stringify({ schema, sha256, content }, null, 2) + "\n";
}

async function restoreSnapshot(value: unknown): Promise<CatalogEntry> {
  if (!isRecord(value) || typeof value.csv !== "string" || typeof value.source !== "string" ||
      !value.source.trim() || value.source.length > 256 || /\p{Cc}/u.test(value.source)) {
    throw new Error("复核文件中的快照或来源无效。");
  }
  const bytes = new TextEncoder().encode(value.csv);
  const entry = await readGP(bytes.buffer, "文件内记录的来源（未认证） · " + value.source);
  return { ...entry, archiveSource: value.source };
}

/** 全部验证完成后才允许替换当前视图。哈希只能检查一致性，不能为文件来源背书。 */
export async function decodeReview(raw: string): Promise<CheckedReview> {
  if (new TextEncoder().encode(raw).length > maxReviewBytes) throw new Error("复核文件超过 10 MiB。");
  const doc = parseJsonObject(raw, "复核文件不是有效的 JSON。", "请选择工作台下载的复核文件。");
  const { content, sha256 } = doc;
  if (!isRecord(content) || (doc.schema !== legacy && doc.schema !== withPoints && doc.schema !== withProgress) ||
      (doc.schema !== legacy) !== Object.hasOwn(content, "points")) throw new Error("无法识别复核文件版本。");
  const { snapshots, reports, view, note } = content;
  if (!Array.isArray(snapshots) || snapshots.length > 2 || !Array.isArray(reports) ||
      reports.length > 2 || !reports.every((r) => typeof r === "string") || typeof view !== "string" ||
      typeof note !== "string" || note.length > maxNote) throw new Error("复核文件的内容或数量无效。");
  if (sha256 !== await digest(content)) throw new Error("复核文件 SHA-256 不一致，请核对文件。");
  if (!snapshots.length && !reports.length && !note.trim()) throw new Error("复核文件没有可恢复内容。");
  const entries = await Promise.all(snapshots.map(restoreSnapshot));
  if (entries.length === 2 && entries[0]!.raw === entries[1]!.raw) throw new Error("复核文件含有重复快照。");
  const selection = parseSelection(reports, view);
  const points = doc.schema === legacy ? emptyPoints() : readPoints(content.points, selection, doc.schema === withProgress);
  return { entries, reports, selection, note, points };
}

export function previewLines({ entries, selection, note, points }: CheckedReview): string[] {
  const lines = entries.map(({ record }) => "NORAD " + record.id + " · " + (record.name || "名称缺失") + " · " + record.epoch);
  if (selection.kind === "pair") {
    const { data: { a, b }, view } = selection;
    lines.push(a.report.baseline_id + " ↔ " + b.report.baseline_id + " · " + pairViews[view]);
  } else if (selection.kind === "single") {
    lines.push(selection.data.report.baseline_id + " · " + statuses[selection.view]);
  }
  if (points.marks.length) {
    const done = points.marks.filter((m) => m.progress === "reviewed").length;
    const needs = points.marks.filter((m) => m.progress === "needs_data").length;
    const title = done || needs ? "清单 " + points.marks.length + " 个点 · 已复核 " + done + " · 待补数据 " + needs :
      "待复核 " + points.marks.length + " 个点";
    lines.push(title + " · 序号 " + points.marks.map((m) => m.index).join("、"));
  }
  if (note.trim()) lines.push("备注 · " + note.slice(0, 100) + (note.length > 100 ? "…" : ""));
  return lines;
}
