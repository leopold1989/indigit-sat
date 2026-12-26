import { maxCatalogBytes, readGP, validNorad, type CatalogEntry } from "./catalog.ts";
import { publicUrl } from "./load-fixture.ts";
import { isRecord } from "./json.ts";

const ttl = 2 * 60 * 60 * 1000;
const memory = new Map<string, string>();

async function fetchCsv(url: string): Promise<ArrayBuffer> {
  const response = await fetch(url, {
    signal: AbortSignal.timeout(15000), credentials: "omit", redirect: "error", referrerPolicy: "no-referrer", cache: "no-store",
  });
  if (response.status !== 200) throw new Error("HTTP " + response.status + "，已停止读取。");
  if (Number(response.headers.get("content-length")) > maxCatalogBytes) throw new Error("单星 CSV 超过 16 KiB");
  return response.arrayBuffer();
}

export async function catalogSample(id: string, ref: string, pinned: string): Promise<CatalogEntry> {
  const url = publicUrl("fixtures/catalog/gp-catnr-" + id + ".csv");
  return readGP(await fetchCsv(url), "内置快照 · CelesTrak GP · " + ref, id, pinned);
}

function cached(key: string): string | undefined {
  try {
    return localStorage.getItem(key) ?? memory.get(key);
  } catch {
    return memory.get(key);
  }
}

async function lookup(id: string, key: string): Promise<CatalogEntry> {
  const stored = cached(key);
  if (stored) {
    const saved: unknown = JSON.parse(stored);
    if (!isRecord(saved) || typeof saved.raw !== "string" || typeof saved.time !== "number" ||
        !Number.isFinite(saved.time) || saved.time > Date.now() || typeof saved.hash !== "string") {
      throw new Error("本地查询缓存异常，请清理站点缓存。");
    }
    if (Date.now() - saved.time < ttl) {
      return readGP(new TextEncoder().encode(saved.raw).buffer, "CelesTrak GP · 缓存于 " + new Date(saved.time).toISOString(), id,
        /^[a-f0-9]{64}$/.test(saved.hash) ? saved.hash : undefined);
    }
  }
  const bytes = await fetchCsv("https://celestrak.org/NORAD/elements/gp.php?CATNR=" + id + "&FORMAT=CSV");
  const time = Date.now();
  const entry = await readGP(bytes, "CelesTrak GP · 获取于 " + new Date(time).toISOString(), id);
  const payload = JSON.stringify({ time, raw: entry.raw, hash: entry.hash });
  try {
    localStorage.setItem(key, payload);
  } catch {
    memory.set(key, payload);
  }
  return entry;
}

/** 无轮询，只有用户明确提交编号才查询，更新窗口内复用已校验记录。 */
export async function queryGP(id: string): Promise<CatalogEntry> {
  if (!validNorad(id)) throw new Error("请输入 1 至 9 位 NORAD 正整数，首位不能为零。");
  const key = "indigit-sat:gp:v1:" + id;
  if (navigator.locks) return navigator.locks.request(key, () => lookup(id, key));
  return lookup(id, key);
}
