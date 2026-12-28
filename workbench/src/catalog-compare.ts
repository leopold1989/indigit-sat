import type { CatalogEntry } from "./catalog.ts";
import { csvField } from "./csv.ts";

export const elementFields = ["平均运动 · 圈/日", "偏心率", "倾角 · °", "升交点赤经 · °", "近地点幅角 · °", "平近点角 · °"];

export function epochAge(utc: string, now: number): string {
  const age = now - Date.parse(utc);
  if (age < 0) return "历元晚于本机时间，请核对时钟和文件";
  const hours = Math.floor(age / 3600000);
  if (hours === 0) return "历元距查看时不足 1 小时";
  return "历元距查看时 " + (hours >= 24 ? Math.floor(hours / 24) + " 天 " : "") + (hours % 24) + " 小时";
}

export function relation(a: CatalogEntry, b: CatalogEntry): string {
  if (a.record.id !== b.record.id) return "不同卫星。请分别核对两份记录的历元。";
  if (a.record.objectID && b.record.objectID && a.record.objectID !== b.record.objectID) {
    return "NORAD 编号相同，国际编号冲突。请核对来源。";
  }
  // 直接比较 UTC 文本，保留小数秒精度，避免毫秒截断。
  const key = (s: string) => s.slice(0, 19) + s.slice(20, -1).padEnd(9, "0");
  const x = key(a.record.epoch);
  const y = key(b.record.epoch);
  if (x === y) return "同一卫星、同一历元，文件内容不同。请核对来源。";
  return "同一卫星，" + (x < y ? "B" : "A") + " 的历元较晚。两份记录未传播到同一时刻。";
}

export function snapshotRows(a: CatalogEntry, b: CatalogEntry): string[][] {
  const [x, y] = [a.record, b.record];
  return [
    ["名称", x.name, y.name],
    ["NORAD", x.id, y.id],
    ["国际编号", x.objectID, y.objectID],
    ["UTC 历元", x.epoch, y.epoch],
    ...elementFields.map((field, i) => [field, x.values[i]!, y.values[i]!]),
    ["来源", a.source, b.source],
    ["SHA-256", a.hash, b.hash],
  ];
}

export function snapshotCsv(a: CatalogEntry, b: CatalogEntry): string {
  const lines = [
    ["字段", "A", "B"], ...snapshotRows(a, b),
    ["参考系", "TEME", "TEME"], ["平均根数理论", "SGP4", "SGP4"],
    ["参数来源", "estimated", "estimated"], ["科学状态", "unverified", "unverified"],
  ];
  return lines.map((row) => row.map((field) => csvField(/^\s*[=+@-]/.test(field) ? "'" + field : field)).join(",")).join("\n") + "\n";
}
