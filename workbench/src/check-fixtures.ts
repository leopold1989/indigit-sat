import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { buildEvidence } from "./evidence.ts";
import { readGltfMeta } from "./gltf-meta.ts";
import { isRecord } from "./json.ts";
import {
  differenceColumnLabel,
  differenceIntro,
  displayCliNumber,
  DISPLAY_FIXTURE_NOTICE,
  FIXTURE_COMMANDS,
  GEOMETRY_AUTHORITY_NOTE,
  marksBesideNumber,
  showsSimulatedBadge,
  SIMULATED_QUANTITIES,
} from "./labels.ts";
import { parseCompare } from "./parse-compare.ts";
import { buildProvenance, geometryRelation } from "./provenance.ts";
import type { DisplayFixture } from "./types.ts";

const workbench = dirname(dirname(fileURLToPath(import.meta.url)));
const fixtures = join(workbench, "public", "fixtures");
const repo = dirname(workbench);
const errors: string[] = [];

function expect(condition: boolean, message: string): void {
  if (!condition) errors.push(message);
}

const cliText = readFileSync(join(fixtures, "compare.txt"), "utf8");
const fixture = JSON.parse(readFileSync(join(fixtures, "compare.json"), "utf8")) as DisplayFixture;
const parsed = parseCompare(cliText);

expect(fixture.cli_text === cliText, "compare.json 的 cli_text 与 compare.txt 不一致");
expect(JSON.stringify(fixture.compare) === JSON.stringify(parsed), "compare.json 的对照与命令行文本解析结果不一致");
expect(fixture.fixture.role === "display_fixture", "夹具角色不对");
expect(fixture.fixture.not_measured_data === true, "夹具必须标明不是测量数据");
expect(fixture.fixture.not_validation_reference === true, "夹具必须标明不是验证参考");
expect(fixture.fixture.scientific_status === "unverified", "夹具科学状态不是 unverified");
expect(fixture.fixture.notice === DISPLAY_FIXTURE_NOTICE, "夹具说明与界面文案不一致");
expect(JSON.stringify(fixture.commands) === JSON.stringify([...FIXTURE_COMMANDS]), "记录的命令与锁定列表不一致");
expect(parsed.scientificStatus === "unverified", "scientific_status 不是 unverified");
expect(parsed.outputMarking === "simulated", "output_marking 不是 simulated");
expect(parsed.nodeKind === "ltan", "node_kind 不是 ltan");
expect(parsed.betaMapping === "ltan", "beta_mapping 不是 ltan");
expect(parsed.differenceClass === "scheme", "示例对照的 difference_class 不是 scheme");
expect(!cliText.includes("pending"), "命令行文本仍含 pending");
expect(!cliText.includes("ltdn"), "命令行文本把 ltdn 当成了输入词");
expect(showsSimulatedBadge(parsed), "本屏有仿真输出，应显示 simulated 标记");
expect(differenceColumnLabel(parsed.differenceClass).startsWith("方案差值"), "方案差值列名不对");
expect(differenceIntro(parsed).includes("方案差值"), "方案差值说明不对");
expect(GEOMETRY_AUTHORITY_NOTE.includes("Three.js 场景图不是几何权威"), "几何权威说明丢失");

for (const name of SIMULATED_QUANTITIES) {
  const row = parsed.rows.find((item) => item.name === name);
  expect(row !== undefined, `缺少 ${name}`);
  expect(row?.marking === "simulated", `${name} 的标记不是 simulated`);
  if (row) {
    const marks = marksBesideNumber(parsed.scientificStatus, row.marking);
    expect(marks.includes("未验证") && marks.includes("unverified") && marks.includes("simulated"), `${name} 的单元格标记不完整`);
  }
}

const ltan = parsed.rows.find((item) => item.name === "nodal_local_time_h");
expect(ltan?.marking === "ltan", "节点地方时标记不是 ltan");
expect(ltan !== undefined && marksBesideNumber(parsed.scientificStatus, ltan.marking).includes("ltan"), "LTAN 单元格没有 ltan");
const altitude = parsed.rows.find((item) => item.name === "orbit_altitude_m");
expect(altitude?.marking === "assumed", "轨道高度标记不是 assumed");
expect(altitude?.difference.raw === "100000.000000", "高度差值没有保留命令行原文");
expect(altitude !== undefined && displayCliNumber(altitude.difference.raw, altitude.difference.present) === "100000", "高度差值显示被重算或改写");

const missing = parseCompare(missingSample());
const missingRow = missing.rows[0];
expect(missingRow?.schemeA.present === false && displayCliNumber(missingRow.schemeA.raw, missingRow.schemeA.present) === "缺失", "缺值被填上了数字");
expect(missingRow?.difference.raw === "missing", "缺差值被写成了 0");

for (const [id, textKey, side] of [
  ["scheme-a.json", "scheme_a_text", fixture.compare.schemeA],
  ["scheme-b.json", "scheme_b_text", fixture.compare.schemeB],
] as const) {
  const path = join(repo, "configs", "schemes", id);
  const bytes = readFileSync(path);
  const text = bytes.toString("utf8");
  expect(fixture[textKey] === text, `${id} 原文没有原样放进夹具`);
  expect(JSON.stringify(JSON.parse(text)) === JSON.stringify(fixture[id === "scheme-a.json" ? "scheme_a" : "scheme_b"]), `${id} 与夹具对象不一致`);
  expect(side.sourceSha256 === `sha256:${createHash("sha256").update(bytes).digest("hex")}`, `${id} 的源文件哈希与命令行不一致`);
}

const provenance = buildProvenance(fixture);
expect(provenance.some((item) => item.label === "升交点地方时 LTAN" && item.valueText.includes("node_kind ltan") && item.source === "assumed"), "LTAN 追溯不是 ltan / assumed");
expect(provenance.filter((item) => item.label === "地球半径").every((item) => item.source === "assumed"), "地球半径来源不是 assumed");
expect(provenance.every((item) => item.uncertainty === "缺失"), "不确定度未知时必须保持缺失");
expect(provenance.every((item) => item.frozenState === "已冻结" && item.frozenIdentity.includes("sha256:")), "冻结身份没有从命令行带上");
expect(!provenance.some((item) => item.source === "measured" || item.source === "calibrated" || item.source === "official_spec"), "示例输入被标成了测量或规范值");
expect(geometryRelation(fixture.scheme_a, fixture.scheme_b).includes("本体、帆板和散热面参数相同"), "几何关系说明不对");

const evidence = buildEvidence(fixture);
expect(evidence.every((row) => row.status === "未验证"), "证据科学状态不是未验证");
expect(evidence.some((row) => row.item === "光照" && row.mark === "simulated"), "光照证据不是 simulated");
expect(evidence.some((row) => row.item.startsWith("升交点地方时") && row.mark === "assumed"), "LTAN 证据标记不对");
expect(evidence.some((row) => row.mark === "公开登记"), "缺少公开登记行");
expect(evidence.some((row) => row.item.startsWith("质量") && row.mark === "缺失"), "缺失项被填上了");
expect(evidence.every((row) => row.mark === "公开登记" || row.mark === "assumed" || row.mark === "simulated" || row.mark === "缺失"), "证据标记超出允许的词");

for (const [file, side] of [
  ["scheme-a.gltf", fixture.compare.schemeA],
  ["scheme-b.gltf", fixture.compare.schemeB],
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
expect(fixture.export_gltf.scheme_a === exportA && fixture.export_gltf.scheme_b === exportB, "export 原文没有放进夹具");
expect(isRecord(fixture.scheme_a) && isRecord(fixture.scheme_b), "方案对象缺失");

if (errors.length > 0) {
  for (const error of errors) console.error(error);
  process.exitCode = 1;
} else {
  console.log(`fixtures ok: ${String(parsed.rows.length)} value rows, ${String(provenance.length)} provenance items`);
}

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
    "column\tquantity\tunit\tmarking\tscheme_a\tscheme_b\tdifference",
    "value\ttemperature_envelope_low_k\tK\tsimulated\tmissing\tmissing\tmissing",
    "auxiliary",
    "auxiliary\tbus_load_w\tW\tassumed\t1.000000\t1.000000\t0.000000",
    "note: 缺值保持缺失。",
    "",
  ].join("\n");
}
