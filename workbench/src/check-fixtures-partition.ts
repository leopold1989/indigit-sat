import type { CheckFixturesContext } from "./check-fixtures-shared.ts";
import { expect, fixtures, repo } from "./check-fixtures-shared.ts";
import { differenceColumnLabel, displayCliNumber, marksBesideNumber } from "./labels.ts";
import { parseCompare } from "./parse-compare.ts";
import { FACTOR_GROUPS, FACTOR_VIEWS, differenceText, findQuantity, isListedUnchanged, listedUnchanged, otherValueRows, temperatureLedgerRows, temperatureRows, unchangedNames, wattLedgerRows } from "./partition.ts";
import { createHash } from "node:crypto";
import { readFileSync, statSync } from "node:fs";
import { join } from "node:path";

function missingSample(): string {
  return [
    "indigit-sat compare",
    "model_id: test",
    "scientific_status: unverified",
    "output_marking: simulated",
    "node_kind: ltan",
    "beta_mapping: ltan",
    "difference_class: scheme",
    "single_factor: none",
    "scheme_a.id: a",
    "scheme_a.frozen_identity: sha256:aa",
    "scheme_a.source_sha256: sha256:bb",
    "scheme_b.id: b",
    "scheme_b.frozen_identity: sha256:cc",
    "scheme_b.source_sha256: sha256:dd",
    "changed_inputs: none",
    "samples_per_orbit: 360",
    "sample_span: one_nodal_orbit",
    "shared_sample_times: psi",
    "sample_psi_formula: psi=-pi+(i+0.5)*2*pi/360",
    "sample_times_sha256: sha256:ee",
    "sample_psi_first_rad: -3.132866",
    "sample_psi_last_rad: 3.132866",
    "refinement_samples: 720",
    "refinement_marking: simulated",
    "column\tquantity\tunit\tmarking\tscheme_a\tscheme_b\tdifference",
    "value\tbody_temperature_envelope_low_k\tK\tsimulated\tmissing\tmissing\tmissing",
    "auxiliary",
    "auxiliary\tbus_load_w\tW\tassumed\t1.000000\t1.000000\t0.000000",
    "applicability",
    "domain\tenvironment\tcircular SSO approximation; no epoch; assumed nadir_body_axes",
    "ledger",
    "ledger\tbody_temperature_envelope_low_k\tK\tthermal\tnot_in_power_total\tbody_node\tsimulated\tmissing\tmissing\tmissing",
    "eclipse_energy",
    "eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t0.000000\t0.000000",
    "eclipse_verdict\tscheme_a\tcarries\tsimulated",
    "eclipse_verdict\tscheme_b\tcarries\tsimulated",
    "refinement",
    "refinement\tbody_temperature_envelope_low_k\tK\tscheme_a\t360\t720\tmissing\tmissing\tmissing",
    "note: 缺值保持缺失。",
    "",
  ].join("\n");
}

export function runCheckFixturesPartition(ctx: CheckFixturesContext): void {
expect(ctx.parsed.analysisCase === "" && ctx.parsed.caseFactors.length === 0 && ctx.parsed.differenceClass === "scheme", "主对照被写成了命名工况");
expect(differenceColumnLabel("named_case") === "工况差值" && differenceColumnLabel("scheme") === "方案差值" && differenceColumnLabel("single_factor") === "单因素差值", "差值列标题不对");
const groupedKeys = FACTOR_GROUPS.flatMap((group) => group.keys);
expect(groupedKeys.join(",") === "altitude,ltan,solar_declination,attitude,array_pointing,sunlit_load,eclipse_load,battery_capacity,battery_usable_fraction,battery_charge_discharge_efficiency,array_area,array_cell_efficiency,array_efficiency_temperature_coeff,array_packing_factor,iam,eol,line_loss,design_margin,array_solar_absorptance,array_substrate_solar_absorptance,radiator_area,radiator_emissivity,radiator_solar_absorptance,array_ir_emissivity,body_ir_emissivity,body_solar_absorptance,albedo,earth_ir,body_radiator_conductance,array_body_conductance", "单因素分组顺序不对");
expect(FACTOR_GROUPS.map((group) => group.label).join(",") === "轨道与光照,姿态与指向,负载与蓄电池,帆板发电,热控", "单因素分组标签不对");
expect(new Set(groupedKeys).size === groupedKeys.length && groupedKeys.length === FACTOR_VIEWS.length && FACTOR_VIEWS.every((view) => groupedKeys.includes(view.key)), "单因素分组没有覆盖全部授权因素");
for (const view of FACTOR_VIEWS) {
  expect(ctx.fixture.factors[view.key] !== undefined, `夹具缺少 ${view.key}`);
}
const radiatorUnchanged = unchangedNames(ctx.radiatorOnly.unchangedQuantities);
expect(radiatorUnchanged.join(" ") === ctx.radiatorOnly.unchangedQuantities, "不变的量拆分后与原文不一致");
for (const name of radiatorUnchanged) {
  const found = findQuantity(ctx.radiatorOnly, name);
  expect(found !== undefined && found.difference.raw === "0.000000", `${name} 没有命令行差值 0`);
  if (found !== undefined) {
    expect(differenceText(radiatorUnchanged, name, found.difference) === "不变", `${name} 应写成不变`);
  }
}
const radiatorAltitude = ctx.radiatorOnly.rows.find((row) => row.name === "orbit_altitude_m");
expect(radiatorAltitude?.difference.raw === "0.000000", "散热面积对照的高度差值原文不是 0");
expect(isListedUnchanged(radiatorUnchanged, "orbit_altitude_m") === false, "高度不应被浏览器列入不变的量");
expect(radiatorAltitude !== undefined && differenceText(radiatorUnchanged, "orbit_altitude_m", radiatorAltitude.difference) === "0", "未被点名的 0 被改写成了不变");
const radiatorLoad = ctx.radiatorOnly.ledger.find((row) => row.name === "bus_load_w");
expect(
  radiatorLoad !== undefined && radiatorLoad.difference.raw === "0.000000" && differenceText(radiatorUnchanged, "bus_load_w", radiatorLoad.difference) === "0",
  "负载的 0 被改写成了不变",
);
const radiatorWatts = wattLedgerRows(ctx.radiatorOnly.ledger);
expect(radiatorWatts.map((row) => row.name).join(" ") === "array_generation_w bus_load_w power_margin_w", "瓦特账本混入了非瓦特行");
expect(radiatorWatts.every((row) => row.unit === "W"), "瓦特账本的单位不是 W");
expect(!radiatorWatts.some((row) => row.unit === "K" || row.unit === "J"), "瓦特账本含有温度或焦耳");
const radiatorTemperature = temperatureRows(ctx.radiatorOnly.rows);
const radiatorTemperatureLedger = temperatureLedgerRows(ctx.radiatorOnly.ledger);
expect(radiatorTemperature.map((row) => row.name).join(" ") === "body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k", "温度包络没有按低值、高值分开");
expect(radiatorTemperatureLedger.map((row) => row.name).join(" ") === "body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k", "账本里的温度包络没有按低值、高值分开");
expect(radiatorTemperature.filter((row) => row.name.startsWith("body_")).every((row) => row.unit === "K" && differenceText(radiatorUnchanged, row.name, row.difference) !== "不变"), "本体节点温度被写成了不变");
expect(radiatorTemperature.filter((row) => row.name.startsWith("array_")).every((row) => differenceText(radiatorUnchanged, row.name, row.difference) === "不变"), "帆板节点温度没有写成不变");
for (const name of ["body_temperature_envelope_low_k", "body_temperature_envelope_high_k", "array_temperature_envelope_low_k", "array_temperature_envelope_high_k"] as const) {
  const value = ctx.radiatorOnly.rows.find((row) => row.name === name);
  const ledger = ctx.radiatorOnly.ledger.find((row) => row.name === name);
  expect(
    value !== undefined && ledger !== undefined && value.schemeA.raw === ledger.schemeA.raw && value.schemeB.raw === ledger.schemeB.raw && value.difference.raw === ledger.difference.raw,
    `${name} 的 value 与 ledger 原文不一致`,
  );
}
expect(unchangedNames(ctx.altitude.unchangedQuantities).length === 0, "高度对照不应带有 unchanged_quantities");
expect(listedUnchanged(ctx.altitude).length === 0, "高度对照不应列出不变的量");
const altitudeMargin = ctx.altitude.ledger.find((row) => row.name === "power_margin_w");
expect(
  altitudeMargin !== undefined && differenceText([], "power_margin_w", altitudeMargin.difference) === displayCliNumber(altitudeMargin.difference.raw, altitudeMargin.difference.present),
  "没有点名时不应改写功率裕度差值",
);
expect(otherValueRows(ctx.radiatorOnly.rows).every((row) => row.name !== "body_temperature_envelope_low_k" && row.name !== "body_temperature_envelope_high_k" && row.name !== "array_temperature_envelope_low_k" && row.name !== "array_temperature_envelope_high_k"), "其他对照量仍含温度包络");
expect(otherValueRows(ctx.parsed.rows).some((row) => row.name === "power_margin_w") && !otherValueRows(ctx.parsed.rows).some((row) => row.name === "body_temperature_envelope_low_k"), "主对照的温度包络没有从瓦特对照量里分开");
expect(listedUnchanged(ctx.radiatorOnly).some((item) => item.name === "generated_power_w" && item.marking === "simulated"), "辅助发电没有进入不变的量分区");
expect(listedUnchanged(ctx.radiatorOnly).some((item) => item.name === "eclipse_energy_margin_j" && item.unit === "J" && item.marking === "simulated"), "地影余量没有进入不变的量分区");
expect(wattLedgerRows(ctx.parsed.ledger).every((row) => row.unit === "W") && temperatureLedgerRows(ctx.parsed.ledger).every((row) => row.unit === "K" && row.role === "thermal"), "主对照的瓦特账本和温度包络没有分开");

const ltan = ctx.parsed.rows.find((item) => item.name === "nodal_local_time_h");
expect(ltan?.marking === "ltan", "节点地方时标记不是 ltan");
expect(ltan !== undefined && marksBesideNumber(ctx.parsed.scientificStatus, ltan.marking).includes("ltan"), "LTAN 单元格没有 ltan");
const schemeAltitude = ctx.parsed.rows.find((item) => item.name === "orbit_altitude_m");
expect(schemeAltitude?.marking === "assumed", "轨道高度标记不是 assumed");
expect(schemeAltitude?.difference.raw === "100000.000000", "高度差值没有保留命令行原文");
expect(schemeAltitude !== undefined && displayCliNumber(schemeAltitude.difference.raw, schemeAltitude.difference.present) === "100000", "高度差值显示被重算或改写");

const missing = parseCompare(missingSample());
const missingRow = missing.rows[0];
expect(missingRow?.schemeA.present === false && displayCliNumber(missingRow.schemeA.raw, missingRow.schemeA.present) === "缺失", "缺值被填上了数字");
expect(missingRow?.difference.raw === "missing", "缺差值被写成了 0");

for (const [id, textKey, side] of [
  ["scheme-a.json", "scheme_a_text", ctx.fixture.compare.schemeA],
  ["scheme-b.json", "scheme_b_text", ctx.fixture.compare.schemeB],
] as const) {
  const path = join(repo, "configs", "schemes", id);
  const bytes = readFileSync(path);
  const text = bytes.toString("utf8");
  expect(ctx.fixture[textKey] === text, `${id} 原文没有原样放进夹具`);
  expect(JSON.stringify(JSON.parse(text)) === JSON.stringify(ctx.fixture[id === "scheme-a.json" ? "scheme_a" : "scheme_b"]), `${id} 与夹具对象不一致`);
  expect(side.sourceSha256 === `sha256:${createHash("sha256").update(bytes).digest("hex")}`, `${id} 的源文件哈希与命令行不一致`);
  const published = readFileSync(join(fixtures, id));
  expect(published.equals(bytes), `public/fixtures/${id} 不是方案原文`);
}
const compareJsonBytes = statSync(join(fixtures, "compare.json")).size;
const firstPaintBytes = ctx.firstPaintFiles.reduce((sum, name) => sum + statSync(join(fixtures, name)).size, 0);
expect(compareJsonBytes > 1_000_000, "compare.json 应仍是构建与测试用的大夹具");
expect(ctx.firstPaintFiles.includes("imaging-access.json") && !ctx.firstPaintFiles.includes("compare.json") && !ctx.firstPaintFiles.includes("reference-eclipse.txt") && !ctx.firstPaintFiles.includes("batch-compare.json") && !ctx.firstPaintFiles.includes("sweep-altitude.json") && !ctx.firstPaintFiles.includes("sweep-ltan.json") && !ctx.firstPaintFiles.includes("sweep-grid-altitude-ltan.json"), "首屏读取清单不对");
expect(firstPaintBytes < 500_000 && firstPaintBytes < compareJsonBytes, "首屏原文没有小于 compare.json");

}