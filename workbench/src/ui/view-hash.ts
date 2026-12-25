import { FACTOR_FILTER_ALL, factorFilterDomains } from "../factor-filter.ts";
import {
  COMPARE_FOCUS_ALL,
  isCompareFocusId,
  type CompareFocusId,
} from "./compare-focus.ts";
import {
  VIEW_HASH_MAX_LENGTH,
  hashRouteId,
  hashRouteSelector,
  parseViewHash,
  serializeViewHash,
  type ParsedViewHash,
} from "./hash-route.ts";

/**
 * 只读 URL hash 视图状态。只解析和序列化筛选词、分组与对照聚焦，
 * 不改方案数据，也不把未知参数写进默认视图。
 */

export {
  VIEW_HASH_MAX_LENGTH,
  hashRouteId,
  hashRouteSelector,
  parseViewHash,
  serializeViewHash,
  type ParsedViewHash,
};

export const VIEW_HASH_QUERY_MAX_LENGTH = 64;
export const VIEW_HASH_GROUP_MAX_LENGTH = 32;

export interface FactorsViewState {
  q: string;
  group: string;
}

export interface CompareViewState {
  focus: CompareFocusId;
}

const GROUP_ALIASES: Record<string, string> = {
  all: FACTOR_FILTER_ALL,
  "orbit-illumination": "轨道与光照",
  "attitude-pointing": "姿态与指向",
  "load-battery": "负载与蓄电池",
  "array-power": "帆板发电",
  thermal: "热控",
};

export function parseFactorsViewState(hash: string): FactorsViewState {
  const parsed = parseViewHash(hash);
  if (parsed.id !== "factors" && !parsed.id.startsWith("factor-")) {
    return defaultFactorsState();
  }
  return {
    q: sanitizeQueryValue(parsed.params.q, VIEW_HASH_QUERY_MAX_LENGTH),
    group: sanitizeFactorGroup(parsed.params.group),
  };
}

export function serializeFactorsViewHash(
  state: FactorsViewState,
  route = "factors",
): string {
  const id = route.startsWith("factor-") || route === "factors" ? route : "factors";
  const q = sanitizeQueryValue(state.q, VIEW_HASH_QUERY_MAX_LENGTH);
  const group = sanitizeFactorGroup(state.group);
  return serializeViewHash(id, {
    q: q.length === 0 ? undefined : q,
    group: group === FACTOR_FILTER_ALL ? undefined : group,
  });
}

export function parseCompareViewState(hash: string): CompareViewState {
  const parsed = parseViewHash(hash);
  if (parsed.id !== "compare") return { focus: COMPARE_FOCUS_ALL };
  const focus = parsed.params.focus;
  if (typeof focus !== "string" || focus.length === 0 || focus.length > VIEW_HASH_GROUP_MAX_LENGTH) {
    return { focus: COMPARE_FOCUS_ALL };
  }
  if (!isCompareFocusId(focus)) return { focus: COMPARE_FOCUS_ALL };
  return { focus };
}

export function serializeCompareViewHash(focus: CompareFocusId): string {
  const safe = isCompareFocusId(focus) ? focus : COMPARE_FOCUS_ALL;
  return serializeViewHash("compare", {
    focus: safe === COMPARE_FOCUS_ALL ? undefined : safe,
  });
}

/** 用 replaceState 写 hash，不推进历史栈。失败时保持当前地址。 */
export function replaceViewHash(nextHash: string): void {
  if (typeof window === "undefined" || typeof history === "undefined" || typeof location === "undefined") return;
  try {
    const hash = normalizeWrittenHash(nextHash);
    const path = `${location.pathname}${location.search}`;
    const current = `${path}${location.hash}`;
    const target = hash.length === 0 ? path : `${path}${hash}`;
    if (current === target) return;
    history.replaceState(history.state, "", target);
  } catch {
    // 只读视图状态写失败时保持当前页，不抛到界面。
  }
}

function defaultFactorsState(): FactorsViewState {
  return { q: "", group: FACTOR_FILTER_ALL };
}

function sanitizeQueryValue(value: string | undefined, max: number): string {
  if (typeof value !== "string") return "";
  const trimmed = value.trim();
  if (trimmed.length === 0 || trimmed.length > max) return "";
  if (hasControlChar(trimmed)) return "";
  return trimmed;
}

function hasControlChar(value: string): boolean {
  for (let index = 0; index < value.length; index += 1) {
    const code = value.charCodeAt(index);
    if (code < 32 || code === 127) return true;
  }
  return false;
}

function sanitizeFactorGroup(value: string | undefined): string {
  if (typeof value !== "string") return FACTOR_FILTER_ALL;
  const trimmed = value.trim();
  if (trimmed.length === 0 || trimmed.length > VIEW_HASH_GROUP_MAX_LENGTH) return FACTOR_FILTER_ALL;
  const aliased = GROUP_ALIASES[trimmed] ?? trimmed;
  return factorFilterDomains().includes(aliased) ? aliased : FACTOR_FILTER_ALL;
}

function normalizeWrittenHash(nextHash: string): string {
  if (typeof nextHash !== "string") return "";
  const trimmed = nextHash.trim();
  if (trimmed.length === 0 || trimmed === "#") return "";
  return trimmed.startsWith("#") ? trimmed : `#${trimmed}`;
}
