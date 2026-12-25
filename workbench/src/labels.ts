import {
  DISPLAY_FIXTURE_NOTICE,
  GEOMETRY_AUTHORITY_NOTE,
  VIEWPORT_LIGHT_NOTE,
  differenceIntro,
  showsSimulatedBadge,
} from "./labels-first.ts";
import { FIXTURE_COMMANDS } from "./fixture-commands.ts";

export {
  DISPLAY_FIXTURE_NOTICE,
  GEOMETRY_AUTHORITY_NOTE,
  VIEWPORT_LIGHT_NOTE,
  differenceIntro,
  showsSimulatedBadge,
  FIXTURE_COMMANDS,
};

const QUANTITY_LABELS: Record<string, string> = {
  orbit_altitude_m: "轨道高度",
  nodal_local_time_h: "升交点地方时 LTAN",
  illumination_sunlit_fraction: "光照",
  eclipse_duration_s: "地影",
  power_margin_w: "功率裕度",
  body_temperature_envelope_low_k: "本体节点温度包络低值",
  body_temperature_envelope_high_k: "本体节点温度包络高值",
  array_temperature_envelope_low_k: "帆板节点温度包络低值",
  array_temperature_envelope_high_k: "帆板节点温度包络高值",
  radiator_temperature_envelope_low_k: "散热节点温度包络低值",
  radiator_temperature_envelope_high_k: "散热节点温度包络高值",
  orbit_period_s: "轨道周期",
  inclination_rad: "倾角",
  beta_rad: "β",
  eclipse_fraction: "地影分数",
  generated_power_w: "轨道平均发电",
  bus_load_w: "轨道平均负载",
  sunlit_load_w: "日照负载",
  eclipse_load_w: "地影负载",
  array_generation_w: "帆板发电",
  sampled_eclipse_fraction: "采样地影分数",
  battery_energy_capacity_j: "蓄电池能量容量",
  battery_usable_fraction: "蓄电池可用比例",
  battery_charge_discharge_efficiency: "蓄电池充放电效率",
  eclipse_load_energy_j: "地影负载抽取",
  eclipse_generation_energy_j: "地影发电",
  battery_usable_energy_j: "可用能量",
  eclipse_energy_margin_j: "地影能量余量",
};

const ROLE_LABELS: Record<string, string> = {
  context: "背景量",
  power_port: "功率端口",
  system_total: "系统合计",
  thermal: "温度",
  eclipse_joule: "地影能量",
};

const SIGN_LABELS: Record<string, string> = {
  not_in_power_total: "不计入功率合计",
  positive_supply: "送入母线为正",
  negative_draw: "从母线取走，记负号",
  sum_of_power_ports: "只等于功率端口之和",
};

export const SIMULATED_QUANTITIES = [
  "illumination_sunlit_fraction",
  "eclipse_duration_s",
  "power_margin_w",
  "body_temperature_envelope_low_k",
  "body_temperature_envelope_high_k",
  "array_temperature_envelope_low_k",
  "array_temperature_envelope_high_k",
] as const;

export const COLOR_NOTE = "材质颜色只用于分辨本体、帆板和散热面，不是光学属性。";

/** 轨道视口信息区的只读诚实说明。不编造历元，不把示意写成 ECEF 或实测。 */
export const ORBIT_VIEWPORT_HONESTY_NOTE =
  "轨道系示意。地球贴图贴在轨道几何帧上。已发表太阳光照方向与晨昏线只按夹具里的太阳方向。非 ECEF，不是地固坐标。不编造历元，不标地名，不虚构实测姿态。只读仿真示意。simulated，unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

export const GEOMETRY_VIEWPORT_HONESTY_NOTE =
  "方案几何视口只显示 glTF 副本。视口光照只用于看清网格，不是轨道光照估算，也不是已发表太阳方向或晨昏线。只读仿真示意。simulated，unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

export function roleLabel(role: string): string {
  return ROLE_LABELS[role] ?? role;
}

export function signLabel(sign: string): string {
  return SIGN_LABELS[sign] ?? sign;
}

export function quantityLabel(name: string): string {
  return QUANTITY_LABELS[name] ?? name;
}

/** 只翻译命令行已经印出的 carries 或 deficit，不根据余量重判。 */
export function verdictLabel(verdict: string): string {
  if (verdict === "carries") return "可以携带地影 · carries";
  if (verdict === "deficit") return "不能携带，能量亏缺 · deficit";
  return verdict;
}

/** 只整理命令行已经印出的十进制文本，不把字符串再解析成新的浮点结果。 */
export function displayCliNumber(raw: string, present: boolean): string {
  if (!present || raw === "missing") return "缺失";
  const match = /^(-?)(\d+)\.(\d+)$/.exec(raw);
  if (!match) return raw;
  const sign = match[1] ?? "";
  const whole = match[2] ?? "0";
  const fraction = (match[3] ?? "").replace(/0+$/, "");
  return fraction.length === 0 ? `${sign}${whole}` : `${sign}${whole}.${fraction}`;
}

export function marksBesideNumber(scientificStatus: string, marking: string): string {
  const statusText = scientificStatus === "unverified" ? "未验证 unverified" : scientificStatus;
  if (marking.length === 0 || marking === scientificStatus) return statusText;
  return `${statusText} · ${marking}`;
}

export function differenceColumnLabel(differenceClass: string): string {
  if (differenceClass === "scheme") return "方案差值";
  if (differenceClass === "single_factor") return "单因素差值";
  if (differenceClass === "named_case") return "工况差值";
  return "差值";
}

export function schemeSideLabel(differenceClass: string, side: "a" | "b"): string {
  if (differenceClass === "named_case") return side === "a" ? "初态" : "工况";
  return side === "a" ? "方案 A" : "方案 B";
}

