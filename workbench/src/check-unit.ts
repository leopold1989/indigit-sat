import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { COMPARE_BRIEF_FILENAME, COMPARE_BRIEF_KEY_NAMES, formatCompareBrief } from "./compare-export.ts";
import {
  FACTOR_FILTER_ALL,
  FACTOR_FILTER_TOTAL,
  factorFilterCatalog,
  factorFilterDomains,
  factorFilterIsActive,
  factorHitCounter,
  filterFactors,
} from "./factor-filter.ts";
import { FACTOR_GROUPS, FACTOR_VIEWS } from "./partition.ts";
import { parseCompare } from "./parse-compare.ts";

/**
 * 核对 Markdown 简报格式化和单因素筛选的纯逻辑。
 * 只读已经发表的夹具，不求解，不改三十项授权因素。
 */

const workbench = dirname(dirname(fileURLToPath(import.meta.url)));
const fixtures = join(workbench, "public", "fixtures");
const errors: string[] = [];

function expect(condition: boolean, message: string): void {
  if (!condition) errors.push(message);
}

const SCHEME_A_ID = "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92";
const SCHEME_B_ID = "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f";

const compare = parseCompare(readFileSync(join(fixtures, "compare.txt"), "utf8"));
const markdown = formatCompareBrief(compare);

expect(COMPARE_BRIEF_FILENAME === "indigit-sat-compare.md", "简报文件名不是 indigit-sat-compare.md");
expect(markdown.startsWith("# 方案对比简报\n"), "简报标题不是中文方案对比简报");
expect(markdown.includes(SCHEME_A_ID) && markdown.includes(SCHEME_B_ID), "简报丢掉了方案 A 或方案 B 的冻结身份");
expect(markdown.includes("`orbit.altitude_m.value`") && markdown.includes("`orbit.nodal_local_time_h.value`"), "简报没有列出已发表的关键输入");
expect(markdown.includes("1.000000") && markdown.includes("0.644458") && markdown.includes("-0.355542"), "简报没有抄下已发表的日照分数");
expect(markdown.includes("2062.580341"), "简报没有抄下已发表的地影时长");
expect(markdown.includes("43.728951") && markdown.includes("10.774676"), "简报没有抄下已发表的发电");
expect(markdown.includes("13.728951") && markdown.includes("-19.225324") && markdown.includes("-32.954275"), "简报没有抄下已发表的功率裕度");
expect(markdown.includes("255.729250") && markdown.includes("205.973620"), "简报没有抄下已发表的本体温度");
expect(markdown.includes("| missing | missing |") || markdown.includes("305.188877 | missing | missing"), "简报没有把帆板温度低值保持为 missing");
expect(markdown.includes("`array_temperature_envelope_low_k`") && markdown.includes("missing"), "简报没有保留缺失原文");
expect(!markdown.includes("array_temperature_envelope_low_k") || !/array_temperature_envelope_low_k[^\n]*0 K/.test(markdown), "简报把缺失温度写成了 0 K");
expect(markdown.includes("方案 B 低于方案 A") && markdown.includes("方案 B 高于方案 A"), "简报没有按已发表差值原文写出方向");
expect(markdown.includes("`simulated`") && markdown.includes("`unverified`"), "简报丢掉了 simulated 或 unverified");
expect(markdown.includes("SAT-REQ-007: not_satisfied"), "简报没有写下 SAT-REQ-007: not_satisfied");
expect(markdown.includes("Stage F: not_met"), "简报没有写下 Stage F: not_met");
expect(markdown.includes("carries") && markdown.includes("deficit"), "简报没有保留已发表的地影结论");
expect(markdown.includes("0.000000"), "简报没有保留命令行写下的 0 差值原文");
expect(COMPARE_BRIEF_KEY_NAMES.join(",") === "illumination_sunlit_fraction,eclipse_duration_s,array_generation_w,power_margin_w,body_temperature_envelope_low_k,body_temperature_envelope_high_k,array_temperature_envelope_low_k,array_temperature_envelope_high_k", "关键差值名单与方案对照不一致");
expect(!markdown.includes("go run") && !markdown.includes("compare-factor"), "简报路径调用了 sat");

const again = formatCompareBrief(compare);
expect(again === markdown, "同一份对照两次格式化结果不一致");

const catalog = factorFilterCatalog();
expect(catalog.length === 30 && FACTOR_FILTER_TOTAL === 30 && FACTOR_VIEWS.length === 30, "筛选目录不是三十项");
expect(catalog.map((item) => item.key).join(",") === FACTOR_GROUPS.flatMap((group) => group.keys).join(","), "筛选目录顺序与分组基线不一致");
expect(FACTOR_VIEWS.map((view) => view.key).join(",") === "altitude,ltan,attitude,array_pointing,battery_capacity,battery_usable_fraction,battery_charge_discharge_efficiency,radiator_area,array_area,array_cell_efficiency,array_efficiency_temperature_coeff,array_packing_factor,iam,eol,line_loss,design_margin,array_solar_absorptance,array_substrate_solar_absorptance,eclipse_load,radiator_emissivity,radiator_solar_absorptance,albedo,earth_ir,sunlit_load,solar_declination,array_ir_emissivity,body_solar_absorptance,body_ir_emissivity,body_radiator_conductance,array_body_conductance", "授权因素登记顺序被改了");
expect(factorFilterDomains().join(",") === "全部,轨道与光照,姿态与指向,负载与蓄电池,帆板发电,热控", "领域筛选没有沿用现有分组");

const all = filterFactors(catalog, { domain: FACTOR_FILTER_ALL, keyword: "" });
expect(all.length === 30 && all.map((item) => item.key).join(",") === catalog.map((item) => item.key).join(","), "全部筛选没有恢复三十项基线顺序");

const orbit = filterFactors(catalog, { domain: "轨道与光照", keyword: "" });
expect(orbit.map((item) => item.key).join(",") === "altitude,ltan,solar_declination", "轨道与光照筛选结果不对");

const thermal = filterFactors(catalog, { domain: "热控", keyword: "" });
expect(thermal.length === 10 && thermal[0]?.key === "radiator_area" && thermal[9]?.key === "array_body_conductance", "热控筛选没有保持组内顺序");

const byName = filterFactors(catalog, { domain: FACTOR_FILTER_ALL, keyword: "高度" });
expect(byName.length === 1 && byName[0]?.key === "altitude", "按因素名检索没有命中轨道高度");

const byKey = filterFactors(catalog, { domain: FACTOR_FILTER_ALL, keyword: "LTAN" });
expect(byKey.some((item) => item.key === "ltan"), "按编号或说明检索没有命中 LTAN");

const byTitle = filterFactors(catalog, { domain: FACTOR_FILTER_ALL, keyword: "只改升交点" });
expect(byTitle.length === 1 && byTitle[0]?.key === "ltan", "按说明检索没有命中 LTAN");

const mixed = filterFactors(catalog, { domain: "帆板发电", keyword: "IAM" });
expect(mixed.length === 1 && mixed[0]?.key === "iam", "领域加关键词没有按大小写不敏感命中 iam");

const none = filterFactors(catalog, { domain: "姿态与指向", keyword: "高度" });
expect(none.length === 0, "互斥的领域和关键词仍返回了因素");

expect(factorHitCounter(30) === "显示 30 / 30 项" && factorHitCounter(3) === "显示 3 / 30 项", "命中计数文案不对");
expect(factorFilterIsActive({ domain: FACTOR_FILTER_ALL, keyword: "" }) === false, "未筛选时被当成已筛选");
expect(factorFilterIsActive({ domain: "热控", keyword: "" }) === true, "领域筛选没有记为已筛选");
expect(factorFilterIsActive({ domain: FACTOR_FILTER_ALL, keyword: " 高度 " }) === true, "关键词筛选没有记为已筛选");

const catalogAfter = factorFilterCatalog();
expect(catalogAfter.map((item) => item.key).join(",") === catalog.map((item) => item.key).join(","), "筛选改写了目录顺序");
expect(FACTOR_VIEWS.length === 30, "筛选改写了授权因素登记");

if (errors.length > 0) {
  for (const error of errors) console.error(error);
  process.exit(1);
}

console.log("unit checks ok: compare brief and factor filter");
