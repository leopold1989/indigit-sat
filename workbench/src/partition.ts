import { displayCliNumber, quantityLabel } from "./labels.ts";
import type { CompareCell, CompareRow, LedgerRow, ParsedCompare } from "./types.ts";

/** 授权单因素。浏览器不派生新因素。页面按 FACTOR_GROUPS 分组浏览。 */
export const FACTOR_VIEWS = [
  { key: "altitude", label: "轨道高度", title: "只改轨道高度" },
  { key: "ltan", label: "升交点地方时 LTAN", title: "只改升交点地方时 LTAN" },
  { key: "attitude", label: "姿态模式", title: "只改姿态模式" },
  { key: "array_pointing", label: "帆板指向", title: "只改帆板指向" },
  { key: "battery_capacity", label: "蓄电池容量", title: "只改蓄电池能量容量" },
  { key: "battery_usable_fraction", label: "可用比例", title: "只改蓄电池可用比例" },
  { key: "battery_charge_discharge_efficiency", label: "充放电效率", title: "只改蓄电池充放电效率" },
  { key: "radiator_area", label: "散热面积", title: "只改散热面宽度" },
  { key: "array_area", label: "帆板面积", title: "只改帆板共同宽度" },
  { key: "array_cell_efficiency", label: "电池效率", title: "只改帆板共同电池效率" },
  { key: "array_efficiency_temperature_coeff", label: "效率温度系数", title: "只改帆板共同效率温度系数" },
  { key: "array_packing_factor", label: "装填因子", title: "只改帆板共同装填因子" },
  { key: "iam", label: "入射角修正", title: "只改可选入射角修正系数" },
  { key: "eol", label: "寿命末期退化", title: "只改可选寿命末期退化分数" },
  { key: "line_loss", label: "线损", title: "只改可选线损分数" },
  { key: "design_margin", label: "设计裕度", title: "只改可选设计裕度分数" },
  { key: "array_solar_absorptance", label: "帆板太阳吸收率", title: "只改帆板共同太阳吸收率" },
  { key: "array_substrate_solar_absorptance", label: "基板太阳吸收率", title: "只改帆板共同基板太阳吸收率" },
  { key: "eclipse_load", label: "地影负载", title: "只改地影区间负载" },
  { key: "radiator_emissivity", label: "散热发射率", title: "只改散热面红外发射率" },
  { key: "radiator_solar_absorptance", label: "太阳吸收率", title: "只改散热面太阳吸收率" },
  { key: "albedo", label: "地球反照率", title: "只改假定地球反照率" },
  { key: "earth_ir", label: "地球红外", title: "只改假定地球红外通量" },
  { key: "sunlit_load", label: "日照负载", title: "只改日照区间负载" },
  { key: "solar_declination", label: "太阳赤纬", title: "只改假定太阳赤纬" },
  { key: "array_ir_emissivity", label: "帆板红外发射率", title: "只改帆板共同红外发射率" },
  { key: "body_solar_absorptance", label: "本体太阳吸收率", title: "只改本体面共同太阳吸收率" },
  { key: "body_ir_emissivity", label: "本体红外发射率", title: "只改本体面共同红外发射率" },
  { key: "body_radiator_conductance", label: "本体到散热面导热", title: "只改可选本体到散热面导热" },
  { key: "array_body_conductance", label: "帆板到本体导热", title: "只改可选帆板到本体导热" },
] as const;

export type FactorKey = (typeof FACTOR_VIEWS)[number]["key"];

/** 命名工况。浏览器不套用因素，只切换命令行已经写出的夹具。 */
export const CASE_VIEWS = [
  { key: "hottest", label: "最热", title: "最热" },
  { key: "coldest", label: "最冷", title: "最冷" },
  { key: "unpowered", label: "整轨断电", title: "整轨断电" },
] as const;

export type CaseKey = (typeof CASE_VIEWS)[number]["key"];

export function caseView(key: CaseKey): (typeof CASE_VIEWS)[number] {
  const view = CASE_VIEWS.find((item) => item.key === key);
  if (view === undefined) {
    throw new Error(`未知工况 ${key}`);
  }
  return view;
}

export function casePanelId(key: CaseKey): string {
  return `case-${key}`;
}

export function caseTabId(key: CaseKey): string {
  return `case-tab-${key}`;
}

export function caseKeyFromHash(hash: string): CaseKey | undefined {
  const id = hash.startsWith("#") ? hash.slice(1) : hash;
  return CASE_VIEWS.find((view) => casePanelId(view.key) === id)?.key;
}

export function isCaseKey(value: string | undefined): value is CaseKey {
  return CASE_VIEWS.some((view) => view.key === value);
}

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

export function factorView(key: FactorKey): (typeof FACTOR_VIEWS)[number] {
  const view = FACTOR_VIEWS.find((item) => item.key === key);
  if (view === undefined) {
    throw new Error(`未知单因素 ${key}`);
  }
  return view;
}

export const TEMPERATURE_QUANTITIES = [
  "body_temperature_envelope_low_k",
  "body_temperature_envelope_high_k",
  "array_temperature_envelope_low_k",
  "array_temperature_envelope_high_k",
  "radiator_temperature_envelope_low_k",
  "radiator_temperature_envelope_high_k",
] as const;

export function factorPanelId(key: FactorKey): string {
  return `factor-${key}`;
}

export function factorTabId(key: FactorKey): string {
  return `factor-tab-${key}`;
}

export function factorKeyFromHash(hash: string): FactorKey | undefined {
  const id = hash.startsWith("#") ? hash.slice(1) : hash;
  return FACTOR_VIEWS.find((view) => factorPanelId(view.key) === id)?.key;
}

export function isFactorKey(value: string | undefined): value is FactorKey {
  return FACTOR_VIEWS.some((view) => view.key === value);
}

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
