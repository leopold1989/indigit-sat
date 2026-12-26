import { formatJsonNumber, isRecord } from "./json.ts";
import type { ProvenanceItem, SchemeSide } from "./types.ts";

export const DOMAIN = "第一切片：太阳同步轨道能量–轨道–热权衡。适用域未经领域评审。";
export const NO_REGISTRY = "无公开登记编号。";

export interface SideBundle {
  id: string;
  scheme: Record<string, unknown>;
  identity: SchemeSide;
}

export interface Draft {
  label: string;
  valueText: string;
  source: string;
  unit: string;
  frame: string;
  origin: string;
}

export function bundle(value: unknown, identity: SchemeSide): SideBundle {
  if (!isRecord(value)) throw new Error(`方案 ${identity.id} 不是对象`);
  return { id: identity.id, scheme: value, identity };
}

export function pushNamedList(
  items: ProvenanceItem[],
  schemeA: SideBundle,
  schemeB: SideBundle,
  key: "faces" | "solar_arrays" | "radiators",
  label: string,
  toDraft: (side: SideBundle, value: unknown) => Draft,
): void {
  const left = namedValues(schemeA, key);
  const right = namedValues(schemeB, key);
  const names = [...left.keys()];
  for (const name of right.keys()) {
    if (!left.has(name)) names.push(name);
  }
  if (names.length === 0) {
    pushPaired(items, schemeA, missingDraft(schemeA, label, key), schemeB, missingDraft(schemeB, label, key));
    return;
  }
  for (const name of names) {
    const a = toDraft(schemeA, left.get(name));
    const b = toDraft(schemeB, right.get(name));
    pushPaired(items, schemeA, a, schemeB, b);
  }
}

export function namedValues(side: SideBundle, key: "faces" | "solar_arrays" | "radiators"): Map<string, unknown> {
  const out = new Map<string, unknown>();
  const raw = key === "faces" ? (isRecord(side.scheme.body) ? side.scheme.body.faces : undefined) : side.scheme[key];
  if (!Array.isArray(raw)) return out;
  for (const item of raw) {
    if (isRecord(item) && typeof item.name === "string") out.set(item.name, item);
  }
  return out;
}

export function missingDraft(side: SideBundle, label: string, path: string): Draft {
  return {
    label,
    valueText: "缺失",
    source: "缺失",
    unit: "缺失",
    frame: "缺失",
    origin: `${schemePath(side)}#${path}。${NO_REGISTRY}`,
  };
}

export function pushPaired(items: ProvenanceItem[], leftSide: SideBundle, left: Draft, rightSide: SideBundle, right: Draft): void {
  const same =
    left.label === right.label &&
    left.valueText === right.valueText &&
    left.source === right.source &&
    left.unit === right.unit &&
    left.frame === right.frame;
  if (!same) {
    items.push(finish(leftSide, left));
    items.push(finish(rightSide, right));
    return;
  }
  const bothFrozen = frozenState(leftSide.identity.frozenIdentity) === "已冻结" && frozenState(rightSide.identity.frozenIdentity) === "已冻结";
  items.push({
    label: left.label,
    scheme: `${leftSide.identity.id}、${rightSide.identity.id}`,
    source: left.source,
    unit: left.unit,
    frame: left.frame,
    domain: DOMAIN,
    uncertainty: "缺失",
    origin: `${left.origin} ${right.origin}`,
    frozenIdentity: `${leftSide.identity.id} ${leftSide.identity.frozenIdentity}；${rightSide.identity.id} ${rightSide.identity.frozenIdentity}`,
    frozenState: bothFrozen ? "已冻结" : "未冻结",
    valueText: left.valueText,
  });
}

export function finish(side: SideBundle, draft: Draft): ProvenanceItem {
  return {
    label: draft.label,
    scheme: side.identity.id,
    source: draft.source,
    unit: draft.unit,
    frame: draft.frame,
    domain: DOMAIN,
    uncertainty: "缺失",
    origin: draft.origin,
    frozenIdentity: side.identity.frozenIdentity,
    frozenState: frozenState(side.identity.frozenIdentity),
    valueText: draft.valueText,
  };
}

export function frozenState(identity: string): "已冻结" | "未冻结" {
  return identity.startsWith("sha256:") && identity.length > "sha256:".length ? "已冻结" : "未冻结";
}

export function schemePath(side: SideBundle): string {
  return `configs/schemes/${side.id}.json`;
}

export function orbit(side: SideBundle): Record<string, unknown> {
  return isRecord(side.scheme.orbit) ? side.scheme.orbit : {};
}

export function assumptionRecord(side: SideBundle): Record<string, unknown> {
  return isRecord(side.scheme.assumptions) ? side.scheme.assumptions : {};
}

export function readQuantity(value: unknown): { value: string; unit: string; source: string } | null {
  if (!isRecord(value) || typeof value.value !== "number" || typeof value.unit !== "string" || typeof value.source !== "string") {
    return null;
  }
  return { value: formatJsonNumber(value.value), unit: value.unit, source: value.source };
}

export function numberText(value: unknown): string {
  return typeof value === "number" ? formatJsonNumber(value) : "缺失";
}

export function vectorText(value: unknown): string {
  if (!Array.isArray(value)) return "缺失";
  const numbers: number[] = [];
  for (const item of value) {
    if (typeof item !== "number") return "缺失";
    numbers.push(item);
  }
  return `[${numbers.map((item) => formatJsonNumber(item)).join(", ")}]`;
}
