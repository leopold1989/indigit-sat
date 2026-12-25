import { displayCliNumber, quantityLabel } from "./labels.ts";
import type { CompareCell, CompareRow, LedgerRow, ParsedCompare } from "./types.ts";
import type { FactorKey } from "./audit-keys.ts";

export {
  CASE_VIEWS,
  FACTOR_VIEWS,
  caseKeyFromHash,
  casePanelId,
  caseTabId,
  caseView,
  factorKeyFromHash,
  factorPanelId,
  factorTabId,
  factorView,
  isCaseKey,
  isFactorKey,
} from "./audit-keys.ts";
export type { CaseKey, FactorKey } from "./audit-keys.ts";

/**
 * 已有对照的浏览分组。只整理 hook，不新增因素。
 * #access 不是这一组里的对照。
 */
export const FACTOR_GROUPS = [
  { label: "轨道与光照", keys: ["altitude", "ltan", "solar_declination"] },
  { label: "姿态与指向", keys: ["attitude", "array_pointing"] },
  { label: "负载与蓄电池", keys: ["sunlit_load", "eclipse_load", "battery_capacity", "battery_usable_fraction", "battery_charge_discharge_efficiency"] },
  { label: "帆板发电", keys: ["array_area", "array_cell_efficiency", "array_efficiency_temperature_coeff", "array_packing_factor", "iam", "eol", "line_loss", "design_margin", "array_solar_absorptance", "array_substrate_solar_absorptance"] },
  { label: "热控", keys: ["radiator_area", "radiator_emissivity", "radiator_solar_absorptance", "array_ir_emissivity", "body_ir_emissivity", "body_solar_absorptance", "albedo", "earth_ir", "body_radiator_conductance", "array_body_conductance"] },
] as const satisfies readonly { label: string; keys: readonly FactorKey[] }[];

export const TEMPERATURE_QUANTITIES = [
  "body_temperature_envelope_low_k",
  "body_temperature_envelope_high_k",
  "array_temperature_envelope_low_k",
  "array_temperature_envelope_high_k",
  "radiator_temperature_envelope_low_k",
  "radiator_temperature_envelope_high_k",
] as const;

/** 按命令行原文拆名。空字符串表示这一对照没有 unchanged_quantities 行。 */
export function unchangedNames(text: string): string[] {
  if (text.length === 0) return [];
  return text.split(" ").filter((item) => item.length > 0);
}

export function isListedUnchanged(unchanged: readonly string[], name: string): boolean {
  return unchanged.includes(name);
}

/**
 * 命令行 unchanged_quantities 点名的差值写成「不变」。
 * 不读取数字：原文为 0 但没有被点名的格子仍显示命令行数字。
 */
export function differenceText(unchanged: readonly string[], name: string, cell: CompareCell): string {
  if (isListedUnchanged(unchanged, name)) return "不变";
  return displayCliNumber(cell.raw, cell.present);
}

/** ledger 里单位已经是 W 的行。温度是 K，地影能量是 J，不进这张表。 */
export function wattLedgerRows(rows: LedgerRow[]): LedgerRow[] {
  return rows.filter((row) => row.unit === "W");
}

export function temperatureLedgerRows(rows: LedgerRow[]): LedgerRow[] {
  return TEMPERATURE_QUANTITIES.flatMap((name) => {
    const row = rows.find((item) => item.name === name);
    return row === undefined ? [] : [row];
  });
}

export function temperatureRows(rows: CompareRow[]): CompareRow[] {
  return TEMPERATURE_QUANTITIES.flatMap((name) => {
    const row = rows.find((item) => item.name === name);
    return row === undefined ? [] : [row];
  });
}

export function otherValueRows(rows: CompareRow[]): CompareRow[] {
  const temperature = new Set<string>(TEMPERATURE_QUANTITIES);
  return rows.filter((row) => !temperature.has(row.name));
}

export interface QuantityCells {
  unit: string;
  marking: string;
  schemeA: CompareCell;
  schemeB: CompareCell;
  difference: CompareCell;
}

/** 按命令行段的顺序找同名格子：value、auxiliary、ledger、eclipse_energy。不计算。 */
export function findQuantity(compare: ParsedCompare, name: string): QuantityCells | undefined {
  const fromCompare = [...compare.rows, ...compare.auxiliary].find((row) => row.name === name);
  if (fromCompare !== undefined) return fromCompare;
  const fromLedger = compare.ledger.find((row) => row.name === name);
  if (fromLedger !== undefined) return fromLedger;
  return compare.eclipseEnergy.find((row) => row.name === name);
}

export interface ListedUnchanged {
  name: string;
  label: string;
  unit: string;
  marking: string;
  schemeA: CompareCell;
  schemeB: CompareCell;
  /** 命令行差值原文。界面不把它显示成变化。 */
  differenceRaw: string;
}

const MISSING_CELL: CompareCell = { raw: "missing", present: false };

export function listedUnchanged(compare: ParsedCompare): ListedUnchanged[] {
  return unchangedNames(compare.unchangedQuantities).map((name) => {
    const found = findQuantity(compare, name);
    if (found === undefined) {
      return {
        name,
        label: quantityLabel(name),
        unit: "缺失",
        marking: "缺失",
        schemeA: MISSING_CELL,
        schemeB: MISSING_CELL,
        differenceRaw: "missing",
      };
    }
    return {
      name,
      label: quantityLabel(name),
      unit: found.unit,
      marking: found.marking,
      schemeA: found.schemeA,
      schemeB: found.schemeB,
      differenceRaw: found.difference.raw,
    };
  });
}
