/**
 * 纯 hash 路由的 id 与查询串拆分。不依赖因素目录或对照聚焦，避免循环引用。
 */

export const VIEW_HASH_MAX_LENGTH = 512;

export interface ParsedViewHash {
  id: string;
  params: Record<string, string>;
}

const ROUTE_ID = /^[A-Za-z0-9_-]+$/;
const PARAM_KEY = /^[A-Za-z][A-Za-z0-9_-]{0,31}$/;

/** 去掉查询串后的路由 id。非法、超长或空哈希回退为空字符串。 */
export function hashRouteId(hash: string): string {
  return parseViewHash(hash).id;
}

/** 可供 querySelector 使用的锚点。没有合法路由时返回空字符串。 */
export function hashRouteSelector(hash: string): string {
  const id = hashRouteId(hash);
  return id.length === 0 ? "" : `#${id}`;
}

/**
 * 解析带可选查询参数的 hash。
 * 纯路由如 `#factors`、`#compare` 保持原 id，params 为空。
 * 任何异常都回退默认空视图，不向外抛。
 */
export function parseViewHash(hash: string): ParsedViewHash {
  try {
    if (typeof hash !== "string") return emptyHash();
    let raw = hash.startsWith("#") ? hash.slice(1) : hash;
    if (raw.length === 0) return emptyHash();
    if (raw.length > VIEW_HASH_MAX_LENGTH) {
      const cut = raw.indexOf("?");
      raw = cut === -1 ? "" : raw.slice(0, cut);
      if (raw.length === 0 || raw.length > VIEW_HASH_MAX_LENGTH) return emptyHash();
    }
    const split = raw.indexOf("?");
    const idRaw = (split === -1 ? raw : raw.slice(0, split)).trim();
    if (idRaw.length === 0 || !ROUTE_ID.test(idRaw)) return emptyHash();
    if (split === -1) return { id: idRaw, params: {} };
    const query = raw.slice(split + 1);
    if (query.length > VIEW_HASH_MAX_LENGTH) return { id: idRaw, params: {} };
    return { id: idRaw, params: parseQuery(query) };
  } catch {
    return emptyHash();
  }
}

export function serializeViewHash(route: string, params: Record<string, string | undefined> = {}): string {
  try {
    const id = typeof route === "string" ? route.trim() : "";
    if (id.length === 0 || !ROUTE_ID.test(id)) return "";
    const search = new URLSearchParams();
    for (const [key, value] of Object.entries(params)) {
      if (!PARAM_KEY.test(key)) continue;
      if (typeof value !== "string") continue;
      const trimmed = value.trim();
      if (trimmed.length === 0) continue;
      search.set(key, trimmed);
    }
    const query = search.toString();
    return query.length === 0 ? `#${id}` : `#${id}?${query}`;
  } catch {
    return typeof route === "string" && ROUTE_ID.test(route.trim()) ? `#${route.trim()}` : "";
  }
}

function emptyHash(): ParsedViewHash {
  return { id: "", params: {} };
}

function parseQuery(query: string): Record<string, string> {
  const params: Record<string, string> = {};
  if (query.length === 0) return params;
  const search = new URLSearchParams(query);
  for (const [key, value] of search.entries()) {
    if (!PARAM_KEY.test(key)) continue;
    if (Object.prototype.hasOwnProperty.call(params, key)) continue;
    params[key] = value;
  }
  return params;
}
