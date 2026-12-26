import type { CheckFixturesContext } from "./check-fixtures-shared.ts";
import { expect, fixtures } from "./check-fixtures-shared.ts";
import { buildEvidence } from "./evidence.ts";
import { readGltfMeta } from "./gltf-meta.ts";
import { isRecord } from "./json.ts";
import { parseAccessDocument } from "./parse-access.ts";
import { buildProvenance, geometryRelation } from "./provenance.ts";
import { readFileSync } from "node:fs";
import { join } from "node:path";

export function runCheckFixturesProvenance(ctx: CheckFixturesContext): void {
ctx.provenance = buildProvenance(ctx.fixture);
expect(ctx.provenance.some((item) => item.label === "升交点地方时 LTAN" && item.valueText.includes("node_kind ltan") && item.source === "assumed"), "LTAN 追溯不是 ltan / assumed");
expect(ctx.provenance.some((item) => item.label === "姿态模式" && item.valueText.includes("nadir_pointing") && item.source === "assumed"), "姿态模式追溯不是 nadir_pointing / assumed");
expect(ctx.provenance.some((item) => item.label === "帆板指向" && item.valueText.includes("body_fixed") && item.source === "assumed"), "帆板指向追溯不是 body_fixed / assumed");
expect(ctx.provenance.some((item) => item.label === "蓄电池能量容量" && item.valueText.includes("54000") && item.unit === "J" && item.source === "assumed"), "蓄电池容量追溯不是 54000 J / assumed");
expect(ctx.provenance.some((item) => item.label === "日照负载" && item.valueText.includes("30") && item.unit === "W" && item.source === "assumed"), "日照负载追溯不是 30 W / assumed");
expect(ctx.provenance.some((item) => item.label === "地影负载" && item.valueText.includes("30") && item.unit === "W" && item.source === "assumed"), "地影负载追溯不是 30 W / assumed");
expect(ctx.provenance.some((item) => item.label === "负载") === false, "轨道平均负载不应再作为假定输入出现在追溯里");
expect(ctx.provenance.some((item) => item.label === "蓄电池可用比例" && item.valueText.includes("0.8") && item.source === "assumed"), "可用比例追溯不是 assumed");
expect(ctx.provenance.some((item) => item.label === "蓄电池充放电效率" && item.valueText.includes("1") && item.unit === "1" && item.source === "assumed"), "充放电效率追溯不是 1 / assumed");
expect(ctx.provenance.filter((item) => item.label === "地球半径").every((item) => item.source === "assumed"), "地球半径来源不是 assumed");
expect(ctx.provenance.every((item) => item.uncertainty === "缺失"), "不确定度未知时必须保持缺失");
expect(ctx.provenance.every((item) => item.frozenState === "已冻结" && item.frozenIdentity.includes("sha256:")), "冻结身份没有从命令行带上");
expect(!ctx.provenance.some((item) => item.source === "measured" || item.source === "calibrated" || item.source === "official_spec"), "示例输入被标成了测量或规范值");
expect(geometryRelation(ctx.fixture.scheme_a, ctx.fixture.scheme_b).includes("本体、帆板和散热面参数相同"), "几何关系说明不对");

const evidence = buildEvidence(ctx.fixture);
expect(evidence.every((row) => row.status === "未验证"), "证据科学状态不是未验证");
expect(evidence.some((row) => row.item === "光照" && row.mark === "simulated"), "光照证据不是 simulated");
expect(evidence.some((row) => row.item === "能量/功率账本" && row.mark === "simulated"), "账本证据不是 simulated");
expect(evidence.some((row) => row.item === "地影能量" && row.mark === "simulated" && row.source.includes("焦耳") && row.source.includes("eclipse_joule")), "地影能量证据不是 simulated");
expect(evidence.some((row) => row.item === "蓄电池能量容量、可用比例与充放电效率" && row.mark === "assumed"), "蓄电池输入证据标记不对");
expect(evidence.some((row) => row.item === "日照区间负载" && row.mark === "assumed"), "日照负载证据标记不对");
expect(evidence.some((row) => row.item === "地影区间负载" && row.mark === "assumed"), "地影负载证据标记不对");
expect(evidence.some((row) => row.item === "轨道平均负载" && row.mark === "simulated"), "合成后的轨道平均负载没有标成 simulated");
expect(evidence.some((row) => row.item === "一轨采样与时间细化" && row.mark === "simulated"), "时间细化证据不是 simulated");
expect(evidence.some((row) => row.item.startsWith("升交点地方时") && row.mark === "assumed"), "LTAN 证据标记不对");
expect(evidence.some((row) => row.item === "姿态模式" && row.mark === "assumed"), "姿态模式证据标记不对");
expect(evidence.some((row) => row.item === "帆板指向" && row.mark === "assumed"), "帆板指向证据标记不对");
expect(evidence.some((row) => row.mark === "公开登记"), "缺少公开登记行");
expect(evidence.some((row) => row.item.startsWith("质量") && row.mark === "缺失"), "缺失项被填上了");
expect(evidence.some((row) => row.item === "命名工况假定值" && row.mark === "assumed"), "命名工况假定值没有标成 assumed");
expect(evidence.some((row) => row.item === "成像访问的目标、万向架限度和机动时长" && row.mark === "assumed"), "成像访问假定输入没有标成 assumed");
expect(evidence.some((row) => row.item === "成像访问样本发电与功率裕度" && row.mark === "simulated"), "成像访问样本功率没有标成 simulated");
expect(evidence.some((row) => row.item === "成像访问地面示意格网" && row.mark === "simulated"), "示意格网没有标成 simulated");
expect(evidence.some((row) => row.item === "足迹分辨率" && row.mark === "缺失"), "足迹分辨率被写成了已验证的 GSD");

const access = parseAccessDocument(JSON.parse(readFileSync(join(fixtures, "imaging-access.json"), "utf8")));
expect(access.scheme_id === "scheme-b" && access.scientific_status === "unverified" && access.output_marking === "simulated", "成像访问夹具标记不对");
expect(access.footprint_resolution === "missing", "成像访问夹具把足迹分辨率写成了数值");
expect(access.lighting.geometry_reachable && access.lighting.lighting_poor && access.lighting.label.includes("光照差"), "成像访问应写明几何可达但光照差");
expect(access.schematic_map.marking === "simulated" && access.schematic_map.note.includes("不是测量影像"), "示意格网说明不对");
expect(Math.abs(access.summary.generation_change_w) > 0.2, "本体机动没有带来可读的发电变化");
expect(access.summary.power_margin_change_w === access.summary.generation_change_w && access.summary.not_orbit_average_ledger, "样本裕度变化应等于发电变化，且不是轨道平均账本");
const alongLimit = access.assumed.find((item) => item.name === "gimbal_limit_along_rad");
const crossLimit = access.assumed.find((item) => item.name === "gimbal_limit_cross_rad");
expect(alongLimit !== undefined && crossLimit !== undefined && alongLimit.source === "assumed" && crossLimit.source === "assumed", "万向架限度不是 assumed");
const phases = new Set(access.samples.map((sample) => sample.phase));
for (const phase of ["cruise_before", "slew_to_imaging", "settle", "slew_to_cruise", "cruise_after"]) {
  expect(phases.has(phase), `成像访问缺少阶段 ${phase}`);
}
expect(access.beats.map((beat) => beat.id).join(",") === "wide,slew,settle,magnify,pullback", "成像访问不是五拍");
expect(
  access.samples.some((sample) => sample.phase === "settle" && sample.gimbal_saturated && sample.body_slew_rad > 0.05 && sample.body_boresight_separation_rad > 0.05),
  "稳住时本体没有补足万向架，或视线与本体 +Z 重合",
);
for (const sample of access.samples) {
  expect(alongLimit !== undefined && Math.abs(sample.gimbal_along_rad) <= alongLimit.value + 1e-9, "万向架沿迹角超出限度");
  expect(crossLimit !== undefined && Math.abs(sample.gimbal_cross_rad) <= crossLimit.value + 1e-9, "万向架跨轨角超出限度");
  expect(Math.abs(sample.sample_power_margin_w - (sample.sample_generation_w - sample.interval_load_w)) < 1e-6, "样本功率裕度与发表的发电、负载不一致");
  expect(sample.not_orbit_average_ledger && sample.power_marking === "simulated", "样本功率标记不对");
}
expect(evidence.every((row) => row.mark === "公开登记" || row.mark === "assumed" || row.mark === "simulated" || row.mark === "缺失"), "证据标记超出允许的词");
expect(evidence.some((row) => row.item.startsWith("质量") && row.mark === "缺失"), "质量、质心、惯量不再标成缺失");
expect(evidence.some((row) => row.item === "发射约束的质量、包络与入轨假定" && row.mark === "assumed"), "发射约束没有标成 assumed");
expect(evidence.some((row) => row.item === "发射约束与方案轨道的一致性结论" && row.mark === "simulated"), "一致性结论没有标成 simulated");
expect(evidence.some((row) => row.item === "同一假定区域的成像访问" && row.mark === "assumed"), "覆盖用的访问没有标成 assumed");
expect(evidence.some((row) => row.item === "同一假定区域的几何覆盖结论" && row.mark === "simulated"), "覆盖结论没有标成 simulated");
expect(evidence.some((row) => row.item === "重访间隔" && row.mark === "缺失"), "重访间隔没有保持缺失");
expect(evidence.some((row) => row.item === "星间视线的沿轨相位" && row.mark === "assumed"), "星间视线的相位没有标成 assumed");
expect(evidence.some((row) => row.item === "星间视线的距离与地球遮挡" && row.mark === "simulated"), "星间视线没有标成 simulated");

for (const [file, side] of [
  ["scheme-a.gltf", ctx.fixture.compare.schemeA],
  ["scheme-b.gltf", ctx.fixture.compare.schemeB],
] as const) {
  const doc: unknown = JSON.parse(readFileSync(join(fixtures, file), "utf8"));
  const meta = readGltfMeta(doc);
  expect(meta.scientificStatus === "unverified", `${file} scientific_status 不是 unverified`);
  expect(meta.outputMarking === "simulated", `${file} output_marking 不是 simulated`);
  expect(meta.geometryAuthority === "parametric_scheme", `${file} 几何权威不是 parametric_scheme`);
  expect(meta.frozenIdentity === side.frozenIdentity, `${file} 冻结身份与对照不一致`);
  expect(meta.schemeId === side.id, `${file} 的方案编号不一致`);
}

const exportA = readFileSync(join(fixtures, "export-a.txt"), "utf8");
const exportB = readFileSync(join(fixtures, "export-b.txt"), "utf8");
expect(exportA.includes("scientific_status: unverified") && exportA.includes("output_marking: simulated") && exportA.includes("geometry_authority: parametric_scheme"), "方案 A 的 export-gltf 原文缺标记");
expect(exportB.includes("scientific_status: unverified") && exportB.includes("output_marking: simulated"), "方案 B 的 export-gltf 原文缺标记");
expect(ctx.fixture.export_gltf.scheme_a === exportA && ctx.fixture.export_gltf.scheme_b === exportB, "export 原文没有放进夹具");
expect(isRecord(ctx.fixture.scheme_a) && isRecord(ctx.fixture.scheme_b), "方案对象缺失");

}