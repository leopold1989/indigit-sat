/** 单星 CelesTrak GP CSV。数值只做输入检查，展示与下载保留上游精度。 */
export const catalogSamples = [
  ["39084", "Landsat 8", "REF-035", "a4b6ebdb13027121311b2bdf67b8bcbc18ff3187b1fbb7ea5c56af429b98fc8f"],
  ["25544", "国际空间站", "REF-009", "9d7ff8d22563b61423afc52939e71d480b4af3e50a998620a1b0dc3cea6e13d5"],
] as const;
export const maxCatalogBytes = 16 * 1024;
const header = "OBJECT_NAME,OBJECT_ID,EPOCH,MEAN_MOTION,ECCENTRICITY,INCLINATION,RA_OF_ASC_NODE,ARG_OF_PERICENTER,MEAN_ANOMALY,EPHEMERIS_TYPE,CLASSIFICATION_TYPE,NORAD_CAT_ID,ELEMENT_SET_NO,REV_AT_EPOCH,BSTAR,MEAN_MOTION_DOT,MEAN_MOTION_DDOT";
const decimal = /^[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[Ee][+-]?\d+)?$/;
const epoch = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{1,9})?$/;
export const validNorad = (id: string): boolean => /^[1-9]\d{0,8}$/.test(id);

export interface GPRecord {
  id: string;
  name: string;
  objectID: string;
  epoch: string;
  values: string[];
}

// 允许带引号的名称、逗号及双写引号。不接受跨行字段。
function cells(line: string): string[] {
  const pattern = /(?:"((?:[^"]|"")*)"|([^",]*)),/gy;
  const text = line + ",";
  const result: string[] = [];
  while (pattern.lastIndex < text.length) {
    const m = pattern.exec(text);
    if (!m) throw new Error("CSV 引号格式有误");
    result.push(m[1]?.replaceAll('""', '"') ?? m[2] ?? "");
  }
  return result;
}

export function parseGP(raw: string, expected?: string): GPRecord {
  const lines = raw.split(/\r?\n/).filter(Boolean);
  if (lines.length !== 2 || !lines[0] || cells(lines[0]).join(",") !== header || cells(lines[0]).length !== 17) {
    throw new Error("未找到单条 GP 记录，请核对 NORAD 编号或 CSV 格式。");
  }
  const row = cells(lines[1]!);
  const fields = header.split(",");
  if (row.length !== fields.length) throw new Error("GP 记录字段不完整");
  const id = row[11]!;
  if (!validNorad(id) || row[10] !== "U" || row.slice(0, 2).some((s) => /\p{Cc}|^\s*[=+@-]/u.test(s))) {
    throw new Error("非公开记录或卫星标识无效");
  }
  if (expected !== undefined && expected !== id) throw new Error("返回的 NORAD 编号与请求不符");
  const when = row[2]!;
  const date = new Date(when + "Z");
  if (!epoch.test(when) || !Number.isFinite(date.valueOf()) || date.toISOString().slice(0, 19) !== when.slice(0, 19)) {
    throw new Error("EPOCH 不是有效的 UTC 历元");
  }
  for (const i of [9, 12, 13]) {
    if (!/^\d+$/.test(row[i]!)) throw new Error(fields[i] + " 必须是非负整数");
  }
  for (const i of [3, 4, 5, 6, 7, 8, 14, 15, 16]) {
    const v = Number(row[i]);
    if (!decimal.test(row[i]!) || !Number.isFinite(v) ||
        (i === 3 && v <= 0) || (i === 4 && (v < 0 || v >= 1)) || (i === 5 && (v < 0 || v > 180)) ||
        (i >= 6 && i <= 8 && (v < 0 || v >= 360))) {
      throw new Error(fields[i] + " 数值或范围无效");
    }
  }
  return { id, name: row[0]!, objectID: row[1]!, epoch: when + "Z", values: row.slice(3, 9) };
}

export interface CatalogEntry {
  archiveSource?: string;
  record: GPRecord;
  raw: string;
  source: string;
  hash: string;
}

export async function readGP(bytes: ArrayBuffer, source: string, expected?: string, pinned?: string): Promise<CatalogEntry> {
  if (bytes.byteLength > maxCatalogBytes) throw new Error("单星 CSV 超过 16 KiB");
  const raw = new TextDecoder("utf-8", { fatal: true, ignoreBOM: true }).decode(bytes);
  const record = parseGP(raw, expected);
  let hash = "当前页面无法核验 SHA-256，请使用 HTTPS 或 localhost";
  if (globalThis.crypto?.subtle) {
    const digest = new Uint8Array(await crypto.subtle.digest("SHA-256", bytes));
    hash = Array.from(digest, (b) => b.toString(16).padStart(2, "0")).join("");
    if (pinned && hash !== pinned) throw new Error("记录与保存的 SHA-256 不一致");
  }
  return { record, raw, source, hash };
}
