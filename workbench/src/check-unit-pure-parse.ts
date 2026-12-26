/**
 * 对照行、成像节点、导出字段清单与方案路径读取的直接单元检查。
 * 只断言纯逻辑边界，不改生产解析，也不把仿真写成测量。
 */
import { readFileSync } from "node:fs";
import { join } from "node:path";
import {
  arcPoint,
  array,
  assumedInput,
  beat,
  bool,
  expect as parseExpect,
  num,
  record,
  sample,
  text,
  vec3,
} from "./parse-access-nodes.ts";
import { parseDomain, parseEclipse, parseLedger, parseRefinement, parseRow, parseVerdict } from "./parse-compare-rows.ts";
import {
  ACCESS_EXPORT_FIELD_BEAT,
  ACCESS_EXPORT_FIELD_LIGHTING,
  ACCESS_EXPORT_FIELD_ORBIT,
  ACCESS_EXPORT_FIELD_SAMPLE,
  ACCESS_EXPORT_FIELD_SUMMARY,
} from "./ui/access-export-parse-fields.ts";
import { STATIC_FIELDS, arrayFields, arrayLength, readPath } from "./ui/scheme-input-diff-fields.ts";
import type { CheckUnitContext } from "./check-unit-shared.ts";
import { expect, fixtures } from "./check-unit-shared.ts";

function throws(run: () => void, needle: string, message: string): void {
  try {
    run();
    expect(false, message);
  } catch (error) {
    const textMessage = error instanceof Error ? error.message : String(error);
    expect(textMessage.includes(needle), `${message}（实际: ${textMessage}）`);
  }
}

function unique(values: readonly string[]): boolean {
  return new Set(values).size === values.length;
}

export function runCheckUnitPureParse(_ctx: CheckUnitContext): void {
  const compareText = readFileSync(join(fixtures, "compare.txt"), "utf8");
  const compareLines = compareText.split("\n");
  const valueLine = compareLines.find((line) => line.startsWith("value\torbit_altitude_m\t")) ?? "";
  const missingArrayLine = compareLines.find((line) => line.startsWith("value\tarray_temperature_envelope_low_k\t")) ?? "";
  const domainLine = compareLines.find((line) => line.startsWith("domain\tenvironment\t")) ?? "";
  const ledgerLine = compareLines.find((line) => line.startsWith("ledger\tpower_margin_w\t")) ?? "";
  const eclipseLine = compareLines.find((line) => line.startsWith("eclipse_energy\teclipse_load_energy_j\t")) ?? "";
  const verdictA = compareLines.find((line) => line.startsWith("eclipse_verdict\tscheme_a\t")) ?? "";
  const verdictB = compareLines.find((line) => line.startsWith("eclipse_verdict\tscheme_b\t")) ?? "";
  const refinementLine = compareLines.find((line) => line.startsWith("refinement\tarray_generation_w\tW\tscheme_a\t")) ?? "";

  const altitude = parseRow("value", valueLine);
  expect(altitude.kind === "value" && altitude.name === "orbit_altitude_m" && altitude.unit === "m" && altitude.marking === "assumed", "对照行没有抄下轨道高度的名称、单位或来源标记");
  expect(altitude.schemeA.raw === "500000.000000" && altitude.schemeA.present && altitude.schemeB.raw === "600000.000000" && altitude.difference.raw === "100000.000000", "对照行没有抄下已发表高度原文");
  const missingArray = parseRow("value", missingArrayLine);
  expect(missingArray.schemeA.raw === "305.188877" && missingArray.schemeA.present, "对照行丢掉了方案 A 已发表帆板低值");
  expect(missingArray.schemeB.raw === "missing" && !missingArray.schemeB.present && missingArray.difference.raw === "missing" && !missingArray.difference.present, "对照行没有把缺失帆板低值保持为 missing");
  expect(missingArray.marking === "simulated", "对照行丢掉了 simulated 标记");
  throws(() => parseRow("value", "value\torbit_altitude_m\tm"), "列数不是 7", "列数不足的对照行没有被拒绝");
  throws(() => parseRow("value", "value\t\tm\tassumed\t1.000000\t1.000000\t0.000000"), "行缺少名称、单位或标记", "空名称对照行没有被拒绝");
  throws(() => parseRow("value", "value\torbit_altitude_m\t\tassumed\t1.000000\t1.000000\t0.000000"), "行缺少名称、单位或标记", "空单位对照行没有被拒绝");
  throws(() => parseRow("value", "value\torbit_altitude_m\tm\t\t1.000000\t1.000000\t0.000000"), "行缺少名称、单位或标记", "空标记对照行没有被拒绝");
  throws(() => parseRow("value", "value\torbit_altitude_m\tm\tassumed\t500000\t600000.000000\t100000.000000"), "无法识别的单元格", "没有小数点的对照单元格没有被拒绝");
  throws(() => parseRow("value", "value\torbit_altitude_m\tm\tassumed\tNaN\t600000.000000\t100000.000000"), "无法识别的单元格", "NaN 对照单元格没有被拒绝");
  throws(() => parseRow("value", "value\torbit_altitude_m\tm\tassumed\t\t600000.000000\t100000.000000"), "无法识别的单元格", "空对照单元格没有被拒绝，或被填成了 0");
  throws(() => parseRow("auxiliary", "auxiliary\torbit_period_s\ts\tsimulated\t1.2e3\t1.000000\t0.000000"), "无法识别的单元格", "科学计数法对照单元格没有被拒绝");
  const negative = parseRow("value", "value\tpower_margin_w\tW\tsimulated\t13.728951\t-19.225324\t-32.954275");
  expect(negative.schemeB.raw === "-19.225324" && negative.difference.raw === "-32.954275" && negative.schemeB.present, "对照行没有保留负功率裕度原文");

  const domain = parseDomain(domainLine);
  expect(domain.model === "environment" && domain.text.includes("circular SSO") && domain.text.includes("LTDN is not computed"), "适用域行没有抄下环境模型正文");
  throws(() => parseDomain("domain\tenvironment"), "适用域列数不是 3", "列数不足的适用域行没有被拒绝");
  throws(() => parseDomain("domain\t\tbody"), "适用域缺少模型或正文", "空模型适用域行没有被拒绝");
  throws(() => parseDomain("domain\tenvironment\t"), "适用域缺少模型或正文", "空正文适用域行没有被拒绝");

  const ledger = parseLedger(ledgerLine);
  expect(ledger.name === "power_margin_w" && ledger.unit === "W" && ledger.role === "system_total" && ledger.sign === "sum_of_power_ports" && ledger.owner === "ledger" && ledger.marking === "simulated", "账本行没有抄下功率裕度的角色、符号、所有者或 simulated 标记");
  expect(ledger.schemeA.raw === "13.728951" && ledger.schemeB.raw === "-19.225324", "账本行没有抄下已发表功率裕度");
  throws(() => parseLedger("ledger\tpower_margin_w\tW"), "账本列数不是 10", "列数不足的账本行没有被拒绝");
  throws(() => parseLedger("ledger\t\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t1.000000\t1.000000\t0.000000"), "账本行缺少字段", "空名称账本行没有被拒绝");
  throws(() => parseLedger("ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\t\t1.000000\t1.000000\t0.000000"), "账本行缺少字段", "空标记账本行没有被拒绝");

  const eclipse = parseEclipse(eclipseLine);
  expect(eclipse.name === "eclipse_load_energy_j" && eclipse.unit === "J" && eclipse.role === "eclipse_joule" && eclipse.sign === "not_in_power_total" && eclipse.marking === "simulated", "地影能量行没有保持焦耳合同");
  expect(eclipse.schemeA.raw === "0.000000" && eclipse.schemeB.raw === "61877.410238", "地影能量行没有抄下已发表焦耳原文");
  throws(() => parseEclipse("eclipse_energy\teclipse_load_energy_j\tJ"), "地影能量列数不是 10", "列数不足的地影能量行没有被拒绝");
  throws(() => parseEclipse("eclipse_energy\teclipse_load_energy_j\tW\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t1.000000\t1.000000"), "地影能量行不符合账本旁的焦耳合同", "单位不是 J 的地影能量行没有被拒绝");
  throws(() => parseEclipse("eclipse_energy\teclipse_load_energy_j\tJ\tpower_port\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t1.000000\t1.000000"), "地影能量行不符合账本旁的焦耳合同", "角色不是 eclipse_joule 的地影能量行没有被拒绝");
  throws(() => parseEclipse("eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnegative_draw\tassumptions.eclipse_load_w\tsimulated\t0.000000\t1.000000\t1.000000"), "地影能量行不符合账本旁的焦耳合同", "符号不是 not_in_power_total 的地影能量行没有被拒绝");
  throws(() => parseEclipse("eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tmeasured\t0.000000\t1.000000\t1.000000"), "地影能量行不符合账本旁的焦耳合同", "标记不是 simulated 的地影能量行没有被拒绝");
  throws(() => parseEclipse("eclipse_energy\tpower_margin_w\tJ\teclipse_joule\tnot_in_power_total\tledger\tsimulated\t0.000000\t1.000000\t1.000000"), "地影能量段含有 power_margin_w", "地影能量段接受了 power_margin_w");

  expect(parseVerdict(verdictA, "scheme_a") === "carries" && parseVerdict(verdictB, "scheme_b") === "deficit", "地影结论没有抄下方案 A carries 与方案 B deficit");
  throws(() => parseVerdict(verdictA, "scheme_b"), "地影结论行无法识别", "方案 A 地影结论被当成方案 B");
  throws(() => parseVerdict("eclipse_verdict\tscheme_a\tpass\tsimulated", "scheme_a"), "地影结论不是 carries 或 deficit", "非法地影结论没有被拒绝");
  throws(() => parseVerdict("eclipse_verdict\tscheme_a\tcarries\tmeasured", "scheme_a"), "地影结论的标记不是 simulated", "非 simulated 地影结论没有被拒绝");
  throws(() => parseVerdict("eclipse_verdict\tscheme_a\tcarries", "scheme_a"), "地影结论行无法识别", "列数不足的地影结论没有被拒绝");

  const refinement = parseRefinement(refinementLine);
  expect(refinement.name === "array_generation_w" && refinement.unit === "W" && refinement.scheme === "scheme_a" && refinement.baseSamples === "360" && refinement.fineSamples === "720", "细化行没有抄下方案 A 发电的样本数");
  expect(refinement.base.raw === "43.728951" && refinement.fine.raw === "43.728951" && refinement.absDelta.raw === "0.000000", "细化行没有抄下已发表发电原文");
  const missingRefine = parseRefinement("refinement\tarray_temperature_envelope_low_k\tK\tscheme_b\t360\t720\tmissing\tmissing\tmissing");
  expect(!missingRefine.base.present && missingRefine.base.raw === "missing" && missingRefine.absDelta.raw === "missing", "细化行没有把方案 B 缺失帆板低值保持为 missing");
  throws(() => parseRefinement("refinement\tarray_generation_w\tW"), "细化列数不是 9", "列数不足的细化行没有被拒绝");
  throws(() => parseRefinement("refinement\tarray_generation_w\tW\tscheme_c\t360\t720\t1.000000\t1.000000\t0.000000"), "细化行无法识别", "未知方案细化行没有被拒绝");
  throws(() => parseRefinement("refinement\tarray_generation_w\tW\tscheme_a\t360.0\t720\t1.000000\t1.000000\t0.000000"), "细化样本数无法识别", "非整数细化样本数没有被拒绝");
  throws(() => parseRefinement("refinement\t\tW\tscheme_a\t360\t720\t1.000000\t1.000000\t0.000000"), "细化行无法识别", "空名称细化行没有被拒绝");

  const accessDoc = JSON.parse(readFileSync(join(fixtures, "imaging-access.json"), "utf8")) as Record<string, unknown>;
  expect(record(accessDoc, "orbit").semi_major_axis_m === 6978137, "成像节点没有读出方案 B 已发表半长轴");
  expect(array(accessDoc, "samples").length > 0 && array(accessDoc, "beats").length === 5, "成像节点没有读出样本或五拍");
  expect(text(accessDoc, "output_marking") === "simulated" && text(accessDoc, "scientific_status") === "unverified", "成像节点丢掉了 simulated 或 unverified");
  expect(text(accessDoc, "node_kind") === "ltan", "成像节点丢掉了升交点地方时 ltan");
  throws(() => record(accessDoc, "missing_orbit"), "缺少 missing_orbit", "缺失对象字段没有被拒绝");
  throws(() => record({ orbit: [] }, "orbit"), "缺少 orbit", "数组被当成了对象字段");
  throws(() => array(accessDoc, "orbit"), "缺少 orbit", "对象被当成了数组字段");
  throws(() => text(accessDoc, "missing_id"), "缺少 missing_id", "缺失文本字段没有被拒绝");
  throws(() => text({ name: "" }, "name"), "缺少 name", "空字符串文本字段没有被拒绝");
  throws(() => text({ name: 1 }, "name"), "缺少 name", "数字被当成了文本字段");
  expect(num({ value: 0 }, "value") === 0 && num({ value: -19.225324 }, "value") === -19.225324, "有限数字 0 或负值没有被接受");
  throws(() => num({ value: Number.NaN }, "value"), "缺少 value", "NaN 数字字段没有被拒绝");
  throws(() => num({ value: Number.POSITIVE_INFINITY }, "value"), "缺少 value", "无穷数字字段没有被拒绝");
  throws(() => num({ value: "13.728951" }, "value"), "缺少 value", "数字字符串被当成了数字字段");
  expect(bool({ flag: false }, "flag") === false && bool({ flag: true }, "flag") === true, "布尔字段没有按 true/false 读取");
  throws(() => bool({ flag: "true" }, "flag"), "缺少 flag", "字符串被当成了布尔字段");
  throws(() => bool({}, "flag"), "缺少 flag", "缺失布尔字段没有被拒绝");
  const origin = vec3([0, -0, 1], "origin");
  expect(origin[0] === 0 && Object.is(origin[1], -0) && origin[2] === 1, "三维向量没有保留 0 与 -0");
  throws(() => vec3([1, 2], "short"), "short 不是三维向量", "二维数组没有被拒绝");
  throws(() => vec3([1, 2, 3, 4], "long"), "long 不是三维向量", "四维数组没有被拒绝");
  throws(() => vec3([1, "2", 3], "mixed"), "mixed 不是三维向量", "含字符串的向量没有被拒绝");
  throws(() => vec3([1, Number.NaN, 3], "nan"), "nan 不是有限向量", "含 NaN 的向量没有被拒绝");
  throws(() => vec3([1, Number.NEGATIVE_INFINITY, 3], "inf"), "inf 不是有限向量", "含无穷的向量没有被拒绝");
  parseExpect(true, "不应抛出");
  throws(() => parseExpect(false, "条件失败"), "条件失败", "expect 在假条件时没有抛出");

  const samples = array(accessDoc, "samples");
  const firstSample = sample(samples[0], 0);
  expect(firstSample.time_s === 0 && firstSample.phase === "cruise_before" && firstSample.power_marking === "simulated" && firstSample.not_orbit_average_ledger === true, "样本解析没有抄下首样本相位或 simulated 功率标记");
  expect(firstSample.sample_generation_w === 0 && firstSample.interval_load_name === "eclipse_load_w" && firstSample.satellite_in_eclipse === true, "样本解析没有抄下地影样本发电或区间负载名");
  expect(firstSample.footprint_f_m.length === 4 && firstSample.position_f_m[0] === -6978137, "样本解析没有抄下足迹或位置");
  throws(() => sample(null, 0), "样本 0 无效", "非对象样本没有被拒绝");
  throws(() => sample({ ...((samples[0] ?? {}) as Record<string, unknown>), power_marking: "measured" }, 1), "样本 1 的功率不是 simulated", "measured 功率样本没有被拒绝");
  throws(() => sample({ ...((samples[0] ?? {}) as Record<string, unknown>), not_orbit_average_ledger: false }, 2), "样本 2 被写成了轨道平均账本", "写成轨道平均账本的样本没有被拒绝");
  throws(() => sample({ ...((samples[0] ?? {}) as Record<string, unknown>), time_s: Number.NaN }, 3), "缺少 time_s", "NaN 时刻样本没有被拒绝");
  throws(() => sample({ ...((samples[0] ?? {}) as Record<string, unknown>), footprint_f_m: [[1, 2]] }, 4), "footprint 0 不是三维向量", "畸形足迹样本没有被拒绝");

  const beats = array(accessDoc, "beats");
  const firstBeat = beat(beats[0], 0);
  expect(firstBeat.id === "wide" && firstBeat.viewpoint === "wide" && firstBeat.show_satellite === true && firstBeat.show_schematic === false, "拍解析没有抄下远景拍");
  throws(() => beat("wide", 0), "拍 0 无效", "非对象拍没有被拒绝");
  throws(() => beat({ ...(beats[0] as Record<string, unknown>), id: "" }, 1), "缺少 id", "空 id 拍没有被拒绝");
  throws(() => beat({ ...(beats[0] as Record<string, unknown>), display_s: Number.NaN }, 2), "缺少 display_s", "NaN 显示时长拍没有被拒绝");

  const assumed = array(accessDoc, "assumed");
  const firstAssumed = assumedInput(assumed[0], 0);
  expect(firstAssumed.name === "target_orbit_angle_rad" && firstAssumed.unit === "rad" && firstAssumed.source === "assumed", "假定输入没有抄下目标沿轨角");
  throws(() => assumedInput(null, 0), "假定输入 0 无效", "非对象假定输入没有被拒绝");
  throws(() => assumedInput({ ...(assumed[0] as Record<string, unknown>), source: "measured" }, 1), "的来源不是 assumed", "measured 假定输入没有被拒绝");
  throws(() => assumedInput({ ...(assumed[0] as Record<string, unknown>), value: Number.NaN }, 2), "缺少 value", "NaN 假定输入没有被拒绝");
  throws(() => assumedInput({ ...(assumed[0] as Record<string, unknown>), note: "" }, 3), "缺少 note", "空说明假定输入没有被拒绝");

  const arc = array(accessDoc, "orbit_arc");
  const firstArc = arcPoint(arc[0], 0);
  expect(firstArc.psi_rad === -3.141592653589793 && firstArc.in_eclipse === true && firstArc.position_f_m[0] === -6978137, "弧点解析没有抄下首弧点");
  throws(() => arcPoint([], 0), "弧点 0 无效", "非对象弧点没有被拒绝");
  throws(() => arcPoint({ psi_rad: 0, position_f_m: [1, 2], in_eclipse: false }, 1), "arc 不是三维向量", "二维弧点位置没有被拒绝");
  throws(() => arcPoint({ psi_rad: Number.NaN, position_f_m: [1, 2, 3], in_eclipse: false }, 2), "缺少 psi_rad", "NaN 弧点没有被拒绝");

  expect(ACCESS_EXPORT_FIELD_ORBIT.join(",") === "semi_major_axis_m,earth_radius_m,period_s,beta_rad,eclipse_half_angle_rad,sun_direction_f,marking", "过境导出轨道字段顺序不对");
  expect(ACCESS_EXPORT_FIELD_LIGHTING.includes("verdict") && ACCESS_EXPORT_FIELD_LIGHTING.includes("geometry_reachable") && ACCESS_EXPORT_FIELD_LIGHTING.includes("lighting_poor"), "过境导出光照字段丢掉了判定或可达");
  expect(ACCESS_EXPORT_FIELD_SUMMARY.includes("marking") && ACCESS_EXPORT_FIELD_SUMMARY.includes("not_orbit_average_ledger"), "过境导出摘要丢掉了 marking 或 not_orbit_average_ledger");
  expect(ACCESS_EXPORT_FIELD_SAMPLE.includes("power_marking") && ACCESS_EXPORT_FIELD_SAMPLE.includes("not_orbit_average_ledger") && ACCESS_EXPORT_FIELD_SAMPLE.includes("sample_generation_w"), "过境导出样本丢掉了功率标记或样本发电");
  expect(ACCESS_EXPORT_FIELD_BEAT.join(",") === "id,label,orbit_t0_s,orbit_t1_s,display_s,viewpoint,show_satellite,show_schematic", "过境导出拍字段顺序不对");
  expect(unique(ACCESS_EXPORT_FIELD_ORBIT) && unique(ACCESS_EXPORT_FIELD_LIGHTING) && unique(ACCESS_EXPORT_FIELD_SUMMARY) && unique(ACCESS_EXPORT_FIELD_SAMPLE) && unique(ACCESS_EXPORT_FIELD_BEAT), "过境导出字段清单出现了重复键");
  expect([...ACCESS_EXPORT_FIELD_ORBIT, ...ACCESS_EXPORT_FIELD_LIGHTING, ...ACCESS_EXPORT_FIELD_SUMMARY, ...ACCESS_EXPORT_FIELD_SAMPLE, ...ACCESS_EXPORT_FIELD_BEAT].every((key) => key.length > 0 && !key.includes(" ")), "过境导出字段清单含有空键或空白");
  const exportFieldKeys: readonly string[] = [...ACCESS_EXPORT_FIELD_ORBIT, ...ACCESS_EXPORT_FIELD_LIGHTING, ...ACCESS_EXPORT_FIELD_SUMMARY, ...ACCESS_EXPORT_FIELD_SAMPLE, ...ACCESS_EXPORT_FIELD_BEAT];
  expect(!exportFieldKeys.includes("measured") && !exportFieldKeys.includes("calibrated"), "过境导出字段清单写入了 measured 或 calibrated");

  const schemeA = JSON.parse(readFileSync(join(fixtures, "scheme-a.json"), "utf8")) as unknown;
  const schemeB = JSON.parse(readFileSync(join(fixtures, "scheme-b.json"), "utf8")) as unknown;
  expect(STATIC_FIELDS.length === 28, "方案静态字段不是 28 项");
  expect(unique(STATIC_FIELDS.map((field) => field.key)), "方案静态字段出现了重复键");
  expect(STATIC_FIELDS.some((field) => field.key === "orbit.altitude_m" && field.name === "轨道高度"), "方案静态字段丢掉了轨道高度");
  expect(STATIC_FIELDS.some((field) => field.key === "orbit.nodal_local_time_h" && field.name === "升交点地方时 LTAN"), "方案静态字段没有把节点地方时写成升交点地方时 LTAN");
  expect(STATIC_FIELDS.some((field) => field.key === "orbit.nodal_local_time_h.node_kind"), "方案静态字段丢掉了 node_kind");
  expect(!STATIC_FIELDS.some((field) => field.key.toLowerCase().includes("ltdn") || field.name.includes("LTDN")), "方案静态字段把 LTDN 写成了方案输入");
  expect(readPath(schemeA, ["orbit", "altitude_m", "value"]) === 500000 && readPath(schemeA, ["orbit", "altitude_m", "unit"]) === "m", "方案路径没有读出方案 A 高度");
  expect(readPath(schemeA, ["orbit", "nodal_local_time_h", "value"]) === 6 && readPath(schemeA, ["orbit", "nodal_local_time_h", "node_kind"]) === "ltan", "方案路径没有读出方案 A 的 LTAN 或 ltan");
  expect(readPath(schemeB, ["orbit", "altitude_m", "value"]) === 600000 && readPath(schemeB, ["orbit", "nodal_local_time_h", "value"]) === 10.5, "方案路径没有读出方案 B 高度或 LTAN");
  expect(readPath(schemeA, ["assumptions", "iam_b0"]) === undefined && readPath(schemeA, ["assumptions", "line_loss_fraction"]) === undefined, "缺省可选因素被填成了默认值");
  expect(readPath(schemeA, ["orbit", "missing"]) === undefined && readPath(null, ["orbit"]) === undefined && readPath([], ["orbit"]) === undefined, "缺失路径没有保持 undefined");
  expect(readPath(schemeA, ["body", "faces", 0, "name"]) === "+X" && readPath(schemeA, ["body", "faces", 5, "thermal_role"]) === "occluded", "方案路径没有读出本体面");
  expect(readPath(schemeA, ["body", "faces", 6, "name"]) === undefined && readPath(schemeA, ["body", "faces", -1, "name"]) === undefined, "越界或负索引没有保持 undefined");
  expect(readPath(schemeA, ["solar_arrays", 0, "width_m"]) === 0.4 && readPath(schemeA, ["radiators", 0, "name"]) === "zenith_radiator", "方案路径没有读出帆板宽度或散热面名称");
  expect(arrayLength(schemeA, ["body", "faces"]) === 6 && arrayLength(schemeA, ["solar_arrays"]) === 2 && arrayLength(schemeA, ["radiators"]) === 1, "方案数组长度不对");
  expect(arrayLength(schemeA, ["missing"]) === 0 && arrayLength({}, ["body", "faces"]) === 0 && arrayLength(null, ["body"]) === 0, "缺失数组没有把长度保持为 0");
  const sameArrays = arrayFields(schemeA, schemeB);
  expect(sameArrays.length === 6 * 4 + 2 * 10 + 1 * 6, "相同方案的动态字段数不对");
  expect(sameArrays[0]?.key === "body.faces[0].name" && sameArrays.some((field) => field.key === "solar_arrays[1].packing_factor") && sameArrays.some((field) => field.key === "radiators[0].ir_emissivity"), "动态字段没有按面、帆板、散热面展开");
  expect(arrayFields({}, {}).length === 0 && arrayFields(null, undefined).length === 0, "空方案仍展开了动态字段");
  const extraRadiator = { radiators: [{ name: "a" }, { name: "b" }] };
  const mixed = arrayFields(schemeA, extraRadiator);
  expect(mixed.some((field) => field.key === "radiators[1].name") && mixed.filter((field) => field.key.startsWith("radiators[")).length === 12, "动态字段没有按两侧最大散热面数展开");
  expect(arrayFields({ body: { faces: "nope" } }, schemeA).some((field) => field.key === "body.faces[5].name"), "一侧畸形 faces 没有回退到另一侧长度");
}
