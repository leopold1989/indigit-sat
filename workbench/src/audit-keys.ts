import { hashRouteId } from "./ui/hash-route.ts";

/**
 * 授权单因素与命名工况的键、锚点和哈希。
 * 首屏路由与导出只需要这些键，不拉入对照分区辅助。
 * 浏览器不派生新因素。
 */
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
  const id = hashRouteId(hash);
  return CASE_VIEWS.find((view) => casePanelId(view.key) === id)?.key;
}

export function isCaseKey(value: string | undefined): value is CaseKey {
  return CASE_VIEWS.some((view) => view.key === value);
}

export function factorView(key: FactorKey): (typeof FACTOR_VIEWS)[number] {
  const view = FACTOR_VIEWS.find((item) => item.key === key);
  if (view === undefined) {
    throw new Error(`未知单因素 ${key}`);
  }
  return view;
}

export function factorPanelId(key: FactorKey): string {
  return `factor-${key}`;
}

export function factorTabId(key: FactorKey): string {
  return `factor-tab-${key}`;
}

export function factorKeyFromHash(hash: string): FactorKey | undefined {
  const id = hashRouteId(hash);
  return FACTOR_VIEWS.find((view) => factorPanelId(view.key) === id)?.key;
}

export function isFactorKey(value: string | undefined): value is FactorKey {
  return FACTOR_VIEWS.some((view) => view.key === value);
}
