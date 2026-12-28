import { spawnSync } from "node:child_process";
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";
import { screeningExamples } from "./screening-examples.ts";
import { CASE_EXPORT_FILES, FACTOR_EXPORT_FILES } from "./export-view.ts";

/**
 * 核对 vite build 写出的 dist/：入口、打包产物、public/ 原文夹具、相对路径，
 * 以及 simulated / unverified 标记。不求解，不改夹具，也不把 dist/ 当作源码。
 */

const workbench = dirname(dirname(fileURLToPath(import.meta.url)));
const repo = dirname(workbench);
const dist = join(workbench, "dist");
const publicDir = join(workbench, "public");
const errors: string[] = [];

const SCHEME_A_ID = "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92";
const SCHEME_B_ID = "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f";

const FIRST_SCREEN_FIXTURES = [
  "fixtures/compare.txt",
  "fixtures/scheme-a.json",
  "fixtures/scheme-b.json",
  "fixtures/export-a.txt",
  "fixtures/export-b.txt",
  "fixtures/imaging-access.json",
  "fixtures/scheme-a.gltf",
  "fixtures/scheme-b.gltf",
  "earth/land-ocean-ice-2048.jpg",
] as const;

function expect(condition: boolean, message: string): void {
  if (!condition) errors.push(message);
}

function listFiles(root: string): string[] {
  const out: string[] = [];
  const walk = (dir: string): void => {
    for (const name of readdirSync(dir)) {
      const full = join(dir, name);
      if (statSync(full).isDirectory()) walk(full);
      else out.push(relative(root, full).split("\\").join("/"));
    }
  };
  walk(root);
  return out.sort();
}

function readDist(rel: string): Buffer {
  return readFileSync(join(dist, rel));
}

function leadingSlashAsset(html: string): string | undefined {
  const attr = /\s(?:src|href)=["'](\/[^"']*)["']/g;
  for (const match of html.matchAll(attr)) {
    const value = match[1];
    if (value !== undefined && !value.startsWith("//")) return value;
  }
  return undefined;
}

const ABSOLUTE_ROOT_REFS = ['"/fixtures/"', "'/fixtures/'", '"/assets/"', "'/assets/'"] as const;

function expectNonEmpty(rel: string, missing: string): void {
  const full = join(dist, rel);
  expect(existsSync(full), missing);
  if (existsSync(full)) {
    expect(statSync(full).size > 0, `dist/${rel} 是空文件`);
  }
}

function scanAbsoluteRootRefs(rel: string, text: string): void {
  for (const needle of ABSOLUTE_ROOT_REFS) {
    expect(!text.includes(needle), `dist/${rel} 仍有绝对根路径引用 ${needle}`);
  }
}

expect(existsSync(dist) && statSync(dist).isDirectory(), "缺少 dist/。先运行 vite build");
expect(existsSync(join(dist, "index.html")), "dist/index.html 不在");

const assetsDir = join(dist, "assets");
const assetNames = existsSync(assetsDir) ? readdirSync(assetsDir) : [];
const jsAssets = assetNames.filter((name) => name.endsWith(".js"));
const cssAssets = assetNames.filter((name) => name.endsWith(".css"));
const mapAssets = existsSync(dist) && statSync(dist).isDirectory() ? listFiles(dist).filter((name) => name.endsWith(".map")) : [];
expect(jsAssets.length > 0, "dist/assets 没有编译后的 JS");
expect(cssAssets.length > 0, "dist/assets 没有编译后的 CSS");
expect(mapAssets.length === 0, `dist/ 仍有 sourcemap：${mapAssets.join(", ")}`);
expect(jsAssets.some((name) => name.startsWith("three-vendor")), "dist/assets 没有独立的 three-vendor chunk");
expect(jsAssets.some((name) => name.startsWith("render-compare-") && name.endsWith(".js")), "dist/assets 没有独立的 #compare 懒加载 chunk");
expect(jsAssets.some((name) => name.startsWith("render-secondary-") && name.endsWith(".js")), "dist/assets 没有独立的次级审计懒加载 chunk");
expect(jsAssets.some((name) => name.startsWith("render-audit-views-") && name.endsWith(".js")), "dist/assets 没有独立的工况与只改一项懒加载 chunk");
expect(jsAssets.some((name) => name.startsWith("render-audit-") && !name.startsWith("render-audit-views-") && name.endsWith(".js")), "dist/assets 没有独立的账本审计懒加载 chunk");
expect(jsAssets.some((name) => name.startsWith("render-detail-views-") && name.endsWith(".js")), "dist/assets 没有独立的非首屏视图懒加载 chunk");
expect(jsAssets.some((name) => name.startsWith("render-access-") && name.endsWith(".js")), "dist/assets 没有独立的成像过境懒加载 chunk");
expect(jsAssets.some((name) => name.startsWith("render-branch-") && name.endsWith(".js")), "dist/assets 没有独立的非首屏装配懒加载 chunk");
expect(jsAssets.some((name) => name.startsWith("csv-") && name.endsWith(".js")), "dist/assets 没有独立的 CSV 懒加载 chunk");
expect(jsAssets.some((name) => name.startsWith("summary-export-format-") && name.endsWith(".js")), "dist/assets 没有独立的共享摘要格式懒加载 chunk");
expect(jsAssets.some((name) => name.startsWith("access-export-") && name.endsWith(".js")), "dist/assets 没有独立的过境摘要懒加载 chunk");
expect(jsAssets.some((name) => name.startsWith("trade-inspect-") && name.endsWith(".js")), "dist/assets 没有独立的对照悬停懒加载 chunk");
expect(jsAssets.some((name) => name.startsWith("provenance-summary-") && name.endsWith(".js")), "dist/assets 没有独立的冻结基线摘要懒加载 chunk");
expect(jsAssets.some((name) => name.startsWith("partition-") && name.endsWith(".js")), "dist/assets 没有独立的对照分区懒加载 chunk");
expect(jsAssets.some((name) => name.startsWith("parse-compare-") && name.endsWith(".js")), "dist/assets 没有独立的主对照解析懒加载 chunk");
expect(jsAssets.some((name) => name.startsWith("load-compare-fixture-") && name.endsWith(".js")), "dist/assets 没有独立的对照夹具懒加载 chunk");
expect(jsAssets.length >= 3, "dist/assets 没有把 three、#compare 与主入口拆开");

const CHUNK_LIMIT_BYTES = 800 * 1000;
const ENTRY_JS_BUDGET_BYTES = 200 * 1024;
const MAIN_CSS_BUDGET_BYTES = 45 * 1024;
const compareStyles = cssAssets.filter((name) => name.startsWith("render-compare-"));
expect(compareStyles.length === 1, "方案对照必须生成一份独立样式");
for (const name of compareStyles) expectBudget("对照样式", name, assetSize(name), 8 * 1024);
const THREE_VENDOR_BUDGET_BYTES = 700 * 1024;
const ISSUE_ENTRY_JS_BUDGET_BYTES = 45_000;

function assetSize(name: string): number {
  return statSync(join(assetsDir, name)).size;
}

function expectBudget(kind: string, name: string | undefined, actual: number, budget: number): void {
  expect(name !== undefined, `dist/assets 没有${kind}`);
  if (name === undefined) return;
  expect(actual <= budget, `dist/assets/${name} 是 ${String(actual)} 字节，超过${kind}预算 ${String(budget)} 字节`);
}

function budgetPart(label: string, name: string | undefined, actual: number, budget: number): string {
  const file = name ?? "missing";
  const remain = budget - actual;
  return `${label} ${file} ${String(actual)} / ${String(budget)} 余量 ${String(remain)}`;
}

for (const name of [...jsAssets, ...cssAssets]) {
  const size = assetSize(name);
  expect(size < CHUNK_LIMIT_BYTES, `dist/assets/${name} 是 ${String(size)} 字节，达到或超过 800 kB`);
}

const budgetEntryName = jsAssets.find((name) => name.startsWith("index-") && name.endsWith(".js") && !name.startsWith("three-vendor"));
const budgetCssName = cssAssets.find((name) => name.startsWith("index-") && name.endsWith(".css"));
const budgetVendorName = jsAssets.find((name) => name.startsWith("three-vendor-") && name.endsWith(".js"));
const budgetCompareName = jsAssets.find((name) => name.startsWith("render-compare-") && name.endsWith(".js"));
const budgetSecondaryName = jsAssets.find((name) => name.startsWith("render-secondary-") && name.endsWith(".js"));
const budgetAuditViewsName = jsAssets.find((name) => name.startsWith("render-audit-views-") && name.endsWith(".js"));
const budgetAuditName = jsAssets
  .filter((name) => name.startsWith("render-audit-") && !name.startsWith("render-audit-views-") && name.endsWith(".js"))
  .sort((left, right) => assetSize(right) - assetSize(left))[0];
const budgetCsvName = jsAssets.find((name) => name.startsWith("csv-") && name.endsWith(".js"));
const budgetSummaryFormatName = jsAssets.find((name) => name.startsWith("summary-export-format-") && name.endsWith(".js"));
const budgetAccessExportName = jsAssets.find((name) => name.startsWith("access-export-") && name.endsWith(".js"));
const budgetTradeInspectName = jsAssets
  .filter((name) => name.startsWith("trade-inspect-") && name.endsWith(".js"))
  .sort((left, right) => assetSize(right) - assetSize(left))[0];
const budgetEntryBytes = budgetEntryName === undefined ? 0 : assetSize(budgetEntryName);
const budgetCssBytes = budgetCssName === undefined ? 0 : assetSize(budgetCssName);
const budgetVendorBytes = budgetVendorName === undefined ? 0 : assetSize(budgetVendorName);
const budgetCompareBytes = budgetCompareName === undefined ? 0 : assetSize(budgetCompareName);
const budgetSecondaryBytes = budgetSecondaryName === undefined ? 0 : assetSize(budgetSecondaryName);
const budgetAuditViewsBytes = budgetAuditViewsName === undefined ? 0 : assetSize(budgetAuditViewsName);
const budgetAuditBytes = budgetAuditName === undefined ? 0 : assetSize(budgetAuditName);
const budgetCsvBytes = budgetCsvName === undefined ? 0 : assetSize(budgetCsvName);
const budgetSummaryFormatBytes = budgetSummaryFormatName === undefined ? 0 : assetSize(budgetSummaryFormatName);
const budgetAccessExportBytes = budgetAccessExportName === undefined ? 0 : assetSize(budgetAccessExportName);
const budgetTradeInspectBytes = budgetTradeInspectName === undefined ? 0 : assetSize(budgetTradeInspectName);
expectBudget("主入口 JS", budgetEntryName, budgetEntryBytes, ENTRY_JS_BUDGET_BYTES);
expectBudget("主入口 JS（议题体积护栏）", budgetEntryName, budgetEntryBytes, ISSUE_ENTRY_JS_BUDGET_BYTES);
expectBudget("主 CSS", budgetCssName, budgetCssBytes, MAIN_CSS_BUDGET_BYTES);
expectBudget("懒加载 three-vendor", budgetVendorName, budgetVendorBytes, THREE_VENDOR_BUDGET_BYTES);

if (existsSync(dist) && statSync(dist).isDirectory()) {
  for (const rel of listFiles(dist)) {
    if (rel.endsWith(".html") || rel.endsWith(".js") || rel.endsWith(".css")) {
      scanAbsoluteRootRefs(rel, readFileSync(join(dist, rel), "utf8"));
    }
    if (rel.endsWith(".js") || rel.endsWith(".css")) {
      const size = statSync(join(dist, rel)).size;
      expect(size < CHUNK_LIMIT_BYTES, `dist/${rel} 是 ${String(size)} 字节，达到或超过 800 kB`);
    }
  }
}

if (existsSync(join(dist, "index.html"))) {
  const html = readFileSync(join(dist, "index.html"), "utf8");
  expect(html.includes("数字卫星 · 第一切片对照"), "dist/index.html 标题不对");
  expect(html.includes('src="./assets/') || html.includes("src='./assets/"), "dist/index.html 的 JS 不是相对路径");
  expect(html.includes('href="./assets/') || html.includes("href='./assets/"), "dist/index.html 的 CSS 不是相对路径");
  const referenced = new Set<string>();
  for (const name of [...jsAssets, ...cssAssets]) {
    if (html.includes(`./assets/${name}`)) referenced.add(name);
  }
  for (const name of jsAssets) {
    const js = readFileSync(join(assetsDir, name), "utf8");
    for (const other of [...jsAssets, ...compareStyles]) {
      if (js.includes(`./${other}`) || js.includes(`./assets/${other}`)) referenced.add(other);
    }
  }
  for (const name of [...jsAssets, ...cssAssets]) {
    expect(referenced.has(name), `dist/assets/${name} 没有被 index.html 或其他 chunk 引用`);
  }
  for (const name of cssAssets) {
    if (compareStyles.includes(name)) {
      expect(!html.includes(name), "对照样式不应在首屏加载");
    } else {
      expect(html.includes(`./assets/${name}`), `dist/index.html 没有引用 CSS chunk ${name}`);
    }
  }
  expect(html.includes('href="./favicon.svg"') && html.includes('type="image/svg+xml"'), "dist/index.html 没有相对路径 SVG 图标");
  expect(!html.includes('href="/favicon') && !html.includes("href='/favicon"), "dist/index.html 的图标用了根路径");
  expect(existsSync(join(dist, "favicon.svg")), "dist/ 缺少 favicon.svg");
  if (existsSync(join(dist, "favicon.svg"))) {
    const favicon = readFileSync(join(dist, "favicon.svg"), "utf8");
    expect(favicon.includes("#1F3D5C") && favicon.includes("<svg"), "打包后的图标没有沿用锁定墨蓝");
  }
  const rooted = leadingSlashAsset(html);
  expect(rooted === undefined, `dist/index.html 仍有根路径资源链接 ${rooted ?? ""}`);
  expect(!html.includes('src="/') && !html.includes("src='/") && !html.includes('href="/') && !html.includes("href='/"), "dist/index.html 仍有以 / 开头的资源链接");
}

const publicFiles = existsSync(publicDir) ? listFiles(publicDir) : [];
expect(publicFiles.length > 0, "public/ 是空的");
for (const rel of publicFiles) {
  const built = join(dist, rel);
  expect(existsSync(built), `dist/ 缺少 public/${rel}`);
  if (existsSync(built)) {
    expect(readDist(rel).equals(readFileSync(join(publicDir, rel))), `dist/${rel} 与 public/${rel} 字节不一致`);
  }
}

for (const rel of FIRST_SCREEN_FIXTURES) {
  expect(existsSync(join(dist, rel)), `dist/ 缺少首屏或视口所需的 ${rel}`);
}

const keyFixtures = [
  "fixtures/catalog/gp-catnr-39084.csv",
  "fixtures/catalog/gp-catnr-25544.csv",
  "fixtures/compare.txt",
  "fixtures/compare.json",
  "fixtures/scheme-a.json",
  "fixtures/scheme-b.json",
  "fixtures/export-a.txt",
  "fixtures/export-b.txt",
  "fixtures/imaging-access.json",
  "fixtures/batch-compare.json",
  "fixtures/sweep-altitude.json",
  "fixtures/sweep-ltan.json",
  "fixtures/sweep-grid-altitude-ltan.json",
  ...screeningExamples.flatMap(([, , files]) => files.map((name) => "fixtures/screening/" + name + ".json")),
  ...Object.values(FACTOR_EXPORT_FILES).map((file) => `fixtures/${file}`),
];
for (const rel of keyFixtures) {
  expectNonEmpty(rel, `dist/ 缺少关键预计算夹具 ${rel}`);
}

for (const file of Object.values(FACTOR_EXPORT_FILES)) {
  expect(existsSync(join(dist, "fixtures", file)), `dist/fixtures 缺少因素夹具 ${file}`);
}
expect(Object.values(FACTOR_EXPORT_FILES).length === 30, "授权因素不是三十项");
for (const file of Object.values(CASE_EXPORT_FILES)) {
  expect(existsSync(join(dist, "fixtures", file)), `dist/fixtures 缺少工况夹具 ${file}`);
}

const extraFixtures = [
  "compare.json",
  "reference-eclipse.txt",
  "launch-constraint.txt",
  "coverage.txt",
  "compare-conductance-network.txt",
  "isl.txt",
  "validation-record.txt",
  "batch-compare.json",
  "sweep-altitude.json",
  "sweep-ltan.json",
  "sweep-grid-altitude-ltan.json",
];
for (const file of extraFixtures) {
  expect(existsSync(join(dist, "fixtures", file)), `dist/fixtures 缺少 ${file}`);
}

if (existsSync(join(dist, "fixtures/compare.txt"))) {
  const compare = readFileSync(join(dist, "fixtures/compare.txt"), "utf8");
  expect(compare.includes("scientific_status: unverified"), "打包后的 compare.txt 没有 unverified");
  expect(compare.includes("output_marking: simulated"), "打包后的 compare.txt 没有 simulated");
  expect(compare.includes(`scheme_a.frozen_identity: ${SCHEME_A_ID}`), "打包后的方案 A 冻结身份变了");
  expect(compare.includes(`scheme_b.frozen_identity: ${SCHEME_B_ID}`), "打包后的方案 B 冻结身份变了");
}

if (existsSync(join(dist, "fixtures/validation-record.txt"))) {
  const record = readFileSync(join(dist, "fixtures/validation-record.txt"), "utf8");
  expect(record.includes("sat_req_007: not_satisfied"), "打包后的验证清单没有写下 SAT-REQ-007 未满足");
  expect(record.includes("stage_f_exit: not_met"), "打包后的验证清单没有写下阶段 F 未退出");
  expect(record.includes("simulated") && record.includes("unverified"), "打包后的验证清单丢掉了 simulated 或 unverified");
}

if (existsSync(join(dist, "fixtures/imaging-access.json"))) {
  const access = readFileSync(join(dist, "fixtures/imaging-access.json"), "utf8");
  expect(access.includes("simulated") && access.includes("unverified"), "打包后的 imaging-access.json 丢掉了 simulated 或 unverified");
}

if (existsSync(join(dist, "fixtures/batch-compare.json"))) {
  const batch = readFileSync(join(dist, "fixtures/batch-compare.json"), "utf8");
  expect(batch.includes("\"scheme_count\": 4") && batch.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92") && batch.includes("sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f"), "打包后的 batch-compare.json 丢掉了方案数或冻结身份");
  expect(batch.includes("\"sat_req_007\": \"not_satisfied\"") && batch.includes("\"stage_f\": \"not_met\"") && batch.includes("missing"), "打包后的 batch-compare.json 丢掉了阶段边界或 missing");
}

if (existsSync(join(dist, "fixtures/sweep-altitude.json"))) {
  const altitude = readFileSync(join(dist, "fixtures/sweep-altitude.json"), "utf8");
  expect(altitude.includes("\"param\": \"altitude_m\"") && altitude.includes("\"point_count\": 9") && altitude.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"), "打包后的 sweep-altitude.json 丢掉了参数、点数或方案 A 冻结身份");
  expect(altitude.includes("\"sat_req_007\": \"not_satisfied\"") && altitude.includes("\"stage_f\": \"not_met\"") && altitude.includes("simulated") && altitude.includes("unverified"), "打包后的 sweep-altitude.json 丢掉了诚实边界");
}

if (existsSync(join(dist, "fixtures/sweep-ltan.json"))) {
  const ltan = readFileSync(join(dist, "fixtures/sweep-ltan.json"), "utf8");
  expect(ltan.includes("\"param\": \"ltan_hours\"") && ltan.includes("\"point_count\": 7") && ltan.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"), "打包后的 sweep-ltan.json 丢掉了参数、点数或方案 A 冻结身份");
  expect(ltan.includes("\"sat_req_007\": \"not_satisfied\"") && ltan.includes("\"stage_f\": \"not_met\"") && ltan.includes("missing") && ltan.includes("simulated") && ltan.includes("unverified"), "打包后的 sweep-ltan.json 丢掉了诚实边界或 missing");
}

if (existsSync(join(dist, "fixtures/sweep-grid-altitude-ltan.json"))) {
  const grid = readFileSync(join(dist, "fixtures/sweep-grid-altitude-ltan.json"), "utf8");
  expect(grid.includes("\"x_param\": \"altitude_m\"") && grid.includes("\"y_param\": \"ltan_hours\"") && grid.includes("\"point_count\": 25") && grid.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"), "打包后的 sweep-grid-altitude-ltan.json 丢掉了轴、点数或方案 A 冻结身份");
  expect(grid.includes("\"sat_req_007\": \"not_satisfied\"") && grid.includes("\"stage_f\": \"not_met\"") && grid.includes("missing") && grid.includes("simulated") && grid.includes("unverified"), "打包后的 sweep-grid-altitude-ltan.json 丢掉了诚实边界或 missing");
  expect(readFileSync(join(publicDir, "fixtures/sweep-grid-altitude-ltan.json")).equals(readFileSync(join(dist, "fixtures/sweep-grid-altitude-ltan.json"))), "dist/fixtures/sweep-grid-altitude-ltan.json 与 public 夹具不是逐字节一致");
}

for (const name of cssAssets) {
  const css = readFileSync(join(assetsDir, name), "utf8");
  expect(!/url\(\s*['"]?\//.test(css), `dist/assets/${name} 仍有以 / 开头的 url()`);
  if (compareStyles.includes(name)) {
    expect(css.includes(".point-matrix") && css.includes(".gp-catalog") && css.includes(".screen-results"),
      "方案对照样式缺少采样图、公开卫星或筛选结果");
    continue;
  }
  expect(css.includes("../fonts/noto-sans-sc-400.woff2") && css.includes("../fonts/ibm-plex-mono-400.woff2"), `dist/assets/${name} 没有相对路径字体`);
  expect(css.includes("case-factor-table") && css.includes("white-space:nowrap") && css.includes("table-layout:auto"), `dist/assets/${name} 没有保住工况因素表的长标识符`);
  expect(css.includes("@media print"), `dist/assets/${name} 没有 @media print 打印样式`);
  expect(css.includes("provenance-summary"), `dist/assets/${name} 没有冻结来源摘要样式`);
  expect(css.includes("sheet-scroll") && css.includes("position:sticky") && css.includes("top:0"), `dist/assets/${name} 没有表格粘性表头`);
}

const jsBodies = jsAssets.map((name) => ({ name, text: readFileSync(join(assetsDir, name), "utf8") }));
const bundledJs = jsBodies.map((item) => item.text).join("\n");
const appJs = jsBodies.filter((item) => !item.name.startsWith("three-vendor")).map((item) => item.text).join("\n");
const vendorJs = jsBodies.filter((item) => item.name.startsWith("three-vendor")).map((item) => item.text).join("\n");

for (const item of jsBodies) {
  expect(!item.text.includes('"/fixtures/') && !item.text.includes("'/fixtures/") && !item.text.includes('"/earth/') && !item.text.includes("'/earth/"), `dist/assets/${item.name} 仍用根路径读取夹具或地球贴图`);
  expect(!item.text.includes("sourceMappingURL"), `dist/assets/${item.name} 仍指向 sourcemap`);
}

expect(appJs.includes("未验证") && appJs.includes("仿真"), "业务 JS 没有顶栏未验证或仿真标记");
expect(appJs.includes("simulated") && appJs.includes("unverified"), "业务 JS 没有 simulated 或 unverified");
expect(appJs.includes("fixtures/compare.txt") && appJs.includes("earth/land-ocean-ice-2048.jpg"), "业务 JS 没有首屏夹具或地球贴图路径");
expect(appJs.includes("./") || appJs.includes("`./"), "业务 JS 没有相对 base");
expect(appJs.includes("默认全景") && appJs.includes("贴近卫星") && appJs.includes("重置视角"), "业务 JS 没有成像过境视口视角按钮");
expect(appJs.includes("复制摘要 Markdown") && appJs.includes("下载 Markdown") && appJs.includes("下载 CSV") && appJs.includes("indigit-sat-access.md") && appJs.includes("indigit-sat-access.csv") && appJs.includes("成像过境只读摘要"), "业务 JS 没有成像过境只读摘要复制或下载");
expect(appJs.includes("indigit-sat-cases.md") && appJs.includes("indigit-sat-cases.csv") && appJs.includes("命名工况只读摘要") && appJs.includes("difference_class: named_case"), "业务 JS 没有命名工况只读摘要复制或下载");
expect(appJs.includes("indigit-sat-geometry.md") && appJs.includes("indigit-sat-geometry.csv") && appJs.includes("方案几何只读摘要") && appJs.includes("parametric_scheme") && appJs.includes("非 CAD/FreeCAD 详细结构件"), "业务 JS 没有方案几何只读摘要复制或下载");
expect(appJs.includes("indigit-sat-provenance.md") && appJs.includes("indigit-sat-provenance.csv") && appJs.includes("来源账本只读摘要") && appJs.includes("不构成科学验收或实测认证"), "业务 JS 没有来源账本只读摘要复制或下载");
expect(appJs.includes("indigit-sat-launch-constraint.md") && appJs.includes("indigit-sat-launch-constraint.csv") && appJs.includes("发射约束只读摘要") && appJs.includes("不是授权单因素") && appJs.includes("不是火箭飞行"), "业务 JS 没有发射约束只读摘要复制或下载");
expect(appJs.includes("indigit-sat-coverage.md") && appJs.includes("indigit-sat-coverage.csv") && appJs.includes("覆盖与重访只读摘要") && appJs.includes("不是星座运行台") && appJs.includes("不是星间链路"), "业务 JS 没有覆盖与重访只读摘要复制或下载");
expect(appJs.includes("样本 ") && appJs.includes("ArrowLeft") && appJs.includes("ArrowRight"), "业务 JS 没有样本读数或左右键步进");
expect(appJs.includes("复制 Markdown 简报") && appJs.includes("下载 .md 文件") && appJs.includes("打印简报") && appJs.includes("indigit-sat-compare.md"), "业务 JS 没有方案对照 Markdown 简报或打印简报");
expect(appJs.includes("复制差值摘要（Markdown）") && appJs.includes("已复制差值摘要 Markdown"), "业务 JS 没有关键差值摘要复制");
expect(appJs.includes("复制完整简报（Markdown）") && appJs.includes("下载完整简报（.md）") && appJs.includes("indigit-sat-full-brief.md"), "业务 JS 没有完整离线工程简报复制或下载");
expect(appJs.includes("simulated / unverified") && appJs.includes("已复制") && appJs.includes("metric-copy"), "业务 JS 没有单条指标复制或诚实边界");
expect(appJs.includes("多方案权衡表，可横向滚动") && appJs.includes("参数扫频表，可横向滚动") && appJs.includes("可横向滚动"), "业务 JS 没有多列表格无障碍滚动容器");
expect(appJs.includes("SAT-REQ-007: not_satisfied") && appJs.includes("Stage F: not_met"), "业务 JS 没有简报诚实边界");
expect(appJs.includes("冻结基线与已加载夹具"), "业务 JS 没有冻结基线与已加载夹具摘要");
expect(appJs.includes("清空筛选") && appJs.includes("显示 ") && appJs.includes("检索单因素"), "业务 JS 没有单因素筛选或命中计数");
expect(appJs.includes("复制当前筛选摘要") && appJs.includes("只改一项筛选摘要") && appJs.includes("replaceState"), "业务 JS 没有因素筛选摘要复制或只读 hash 视图状态");
expect(appJs.includes("下载 Markdown") && appJs.includes("下载 CSV") && appJs.includes("indigit-sat-factors.md") && appJs.includes("indigit-sat-factors.csv") && appJs.includes("只改一项授权因素工程表"), "业务 JS 没有因素筛选 Markdown 或 CSV 工程表下载");
expect(appJs.includes("复制多方案权衡表（Markdown）") && appJs.includes("下载多方案 CSV") && appJs.includes("indigit-sat-batch-compare.csv") && appJs.includes("fixtures/batch-compare.json"), "业务 JS 没有多方案权衡表或预计算夹具");
expect(appJs.includes("参数扫频预览（Go 预计算 · 方案 A）") && appJs.includes("下载当前扫频 CSV") && appJs.includes("indigit-sat-sweep-altitude.csv") && appJs.includes("indigit-sat-sweep-ltan.csv") && appJs.includes("fixtures/sweep-altitude.json") && appJs.includes("fixtures/sweep-ltan.json"), "业务 JS 没有参数扫频预览或预计算夹具");
expect(appJs.includes("二维权衡矩阵（Go 预计算 · 方案 A）") && appJs.includes("复制 CSV") && appJs.includes("下载 CSV") && appJs.includes("复制当前矩阵 Markdown") && appJs.includes("indigit-sat-sweep-grid-altitude-ltan.csv") && appJs.includes("fixtures/sweep-grid-altitude-ltan.json"), "业务 JS 没有二维权衡矩阵或预计算夹具");
expect(appJs.includes("二维权衡矩阵，可横向滚动") && appJs.includes("基础方案源 SHA-256"), "业务 JS 没有二维权衡矩阵滚动容器或源哈希");
expect(appJs.includes("sweep-trend-power-margin") && appJs.includes("温度上下界包络") && appJs.includes("role=\"img\"") && appJs.includes("折线断开"), "业务 JS 没有扫频纯 SVG 趋势图或断线说明");
expect(vendorJs.length > 0 && !vendorJs.includes("复制 Markdown 简报") && !vendorJs.includes("检索单因素"), "three-vendor 混进了业务文案");
expect(bundledJs.includes("未验证") && bundledJs.includes("fixtures/compare.txt"), "打包后的 JS 丢掉了工作台标记或夹具路径");
expect(appJs.includes("正在加载三维视口") && appJs.includes("当前环境无法创建 WebGL 渲染上下文") && appJs.includes("已保留文字、表格与 SVG 视图可供查阅"), "业务 JS 没有三维加载占位或 WebGL 中文降级");

function staticImportThreeVendor(text: string): boolean {
  return /(?:from|import)\s*["'][^"']*three-vendor[^"']*["']/.test(text);
}

const entryName = jsAssets.find((name) => name.startsWith("index-") && name.endsWith(".js"));
expect(entryName !== undefined, "dist/assets 没有主入口 index-*.js");
if (existsSync(join(dist, "index.html")) && entryName !== undefined) {
  const html = readFileSync(join(dist, "index.html"), "utf8");
  const entryJs = readFileSync(join(assetsDir, entryName), "utf8");
  expect(!html.includes("three-vendor"), "dist/index.html 仍引用 three-vendor");
  expect(!html.includes("render-compare"), "dist/index.html 仍引用 #compare 懒块");
  expect(!html.includes("parse-launch") && !html.includes("parse-coverage") && !html.includes("parse-isl") && !html.includes("parse-validation"), "dist/index.html 仍预加载发射、覆盖、星间视线或验证解析器");
  expect(!html.includes("render-secondary"), "dist/index.html 仍预加载次级审计视图");
  expect(!html.includes("render-audit-views"), "dist/index.html 仍预加载工况与只改一项懒块");
  expect(!/render-audit-(?!views-)/.test(html), "dist/index.html 仍预加载账本审计懒块");
  expect(!html.includes("csv-") && !html.includes("summary-export-format"), "dist/index.html 仍预加载 CSV 或共享摘要格式懒块");
  expect(!html.includes("access-export") && !html.includes("trade-inspect"), "dist/index.html 仍预加载过境摘要或对照悬停懒块");
  expect(!html.includes("provenance-summary-") && !html.includes("partition-") && !html.includes("parse-compare-") && !html.includes("load-compare-fixture-"), "dist/index.html 仍预加载冻结基线摘要、对照分区、主对照解析或对照夹具懒块");
  expect(!html.includes("viewport-load-"), "dist/index.html 仍预加载三维视口加载助手");
  expect(!html.includes("shortcut-help-"), "dist/index.html 仍预加载快捷键帮助表");
  expect(!html.includes("render-detail-views"), "dist/index.html 仍预加载非首屏视图懒块");
  expect(!html.includes("render-access"), "dist/index.html 仍预加载成像过境懒块");
  expect(!html.includes("render-branch"), "dist/index.html 仍预加载非首屏装配懒块");
  const firstScreenJs = [entryName, ...jsAssets.filter((name) => html.includes(`./assets/${name}`))];
  for (const name of firstScreenJs) {
    const text = readFileSync(join(assetsDir, name), "utf8");
    expect(!/(?:from|import)\s*["'][^"']*parse-launch[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入 parse-launch`);
    expect(!/(?:from|import)\s*["'][^"']*parse-coverage[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入 parse-coverage`);
    expect(!/(?:from|import)\s*["'][^"']*parse-isl[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入 parse-isl`);
    expect(!/(?:from|import)\s*["'][^"']*parse-validation[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入 parse-validation`);
    expect(!/(?:from|import)\s*["'][^"']*render-secondary[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入次级审计视图`);
    expect(!/(?:from|import)\s*["'][^"']*render-audit-views[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入工况与只改一项`);
    expect(!/(?:from|import)\s*["'][^"']*render-audit-(?!views)[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入账本审计`);
    expect(!/(?:from|import)\s*["'][^"']*csv-[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入 CSV 助手`);
    expect(!/(?:from|import)\s*["'][^"']*summary-export-format[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入共享摘要格式`);
    expect(!/(?:from|import)\s*["'][^"']*render-compare[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入 #compare 懒块`);
    expect(!/(?:from|import)\s*["'][^"']*access-export[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入过境摘要`);
    expect(!/(?:from|import)\s*["'][^"']*trade-inspect[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入对照悬停`);
    expect(!/(?:from|import)\s*["'][^"']*provenance-summary[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入冻结基线摘要`);
    expect(!/(?:from|import)\s*["'][^"']*partition-[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入对照分区`);
    expect(!/(?:from|import)\s*["'][^"']*parse-compare[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入主对照解析`);
    expect(!/(?:from|import)\s*["'][^"']*load-compare-fixture[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入对照夹具`);
    expect(!/(?:from|import)\s*["'][^"']*viewport-load[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入三维视口加载助手`);
    expect(!/(?:from|import)\s*["'][^"']*shortcut-help[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入快捷键帮助表`);
    expect(!/(?:from|import)\s*["'][^"']*render-detail-views[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入非首屏视图`);
    expect(!/(?:from|import)\s*["'][^"']*render-access[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入成像过境`);
    expect(!/(?:from|import)\s*["'][^"']*render-branch[^"']*["']/.test(text), `首屏 ${name} 仍静态拉入非首屏装配`);
  }
  expect(jsBodies.some((item) => item.text.includes("render-secondary")), "打包产物没有按需引用次级审计懒块");
  expect(jsBodies.some((item) => item.text.includes("render-audit-views")), "打包产物没有按需引用工况与只改一项懒块");
  expect(jsBodies.some((item) => /render-audit-(?!views-)/.test(item.text)), "打包产物没有按需引用账本审计懒块");
  expect(jsBodies.some((item) => item.text.includes("csv-")), "打包产物没有按需引用 CSV 懒块");
  expect(jsBodies.some((item) => item.text.includes("summary-export-format")), "打包产物没有按需引用共享摘要格式懒块");
  expect(jsBodies.some((item) => item.text.includes("access-export")), "打包产物没有按需引用过境摘要懒块");
  expect(jsBodies.some((item) => item.text.includes("trade-inspect")), "打包产物没有按需引用对照悬停懒块");
  expect(jsBodies.some((item) => item.text.includes("provenance-summary")), "打包产物没有按需引用冻结基线摘要懒块");
  expect(jsBodies.some((item) => item.text.includes("partition-")), "打包产物没有按需引用对照分区懒块");
  expect(jsBodies.some((item) => item.text.includes("parse-compare")), "打包产物没有按需引用主对照解析懒块");
  expect(jsBodies.some((item) => item.text.includes("load-compare-fixture")), "打包产物没有按需引用对照夹具懒块");
  expect(jsAssets.some((name) => name.startsWith("viewport-load-") && name.endsWith(".js")), "dist/assets 没有独立的三维视口加载懒加载 chunk");
  expect(jsBodies.some((item) => item.text.includes("viewport-load")), "打包产物没有按需引用三维视口加载懒块");
  expect(jsAssets.some((name) => name.startsWith("shortcut-help-") && name.endsWith(".js")), "dist/assets 没有独立的快捷键帮助懒加载 chunk");
  expect(jsBodies.some((item) => item.text.includes("shortcut-help")), "打包产物没有按需引用快捷键帮助懒块");
  expect(jsAssets.some((name) => name.startsWith("render-detail-views-") && name.endsWith(".js")), "dist/assets 没有独立的非首屏视图懒加载 chunk");
  expect(jsBodies.some((item) => item.text.includes("render-detail-views")), "打包产物没有按需引用非首屏视图懒块");
  expect(jsAssets.some((name) => name.startsWith("render-access-") && name.endsWith(".js")), "dist/assets 没有独立的成像过境懒加载 chunk");
  expect(jsBodies.some((item) => item.text.includes("render-access")), "打包产物没有按需引用成像过境懒块");
  expect(jsAssets.some((name) => name.startsWith("render-branch-") && name.endsWith(".js")), "dist/assets 没有独立的非首屏装配懒加载 chunk");
  expect(jsBodies.some((item) => item.text.includes("render-branch")), "打包产物没有按需引用非首屏装配懒块");
  const firstScreenJsBytes = [...new Set(firstScreenJs)].reduce((sum, name) => sum + assetSize(name), 0);
  expect(firstScreenJsBytes < 80000, `首屏 JS 合计 ${String(firstScreenJsBytes)} 字节，没有低于 80000 字节`);
  expect(firstScreenJsBytes < 123794, `首屏 JS 合计 ${String(firstScreenJsBytes)} 字节，没有低于第四十二轮基线 123794 字节`);
  expect(!staticImportThreeVendor(entryJs), "主入口 index-*.js 仍静态 import three-vendor");
  expect(!entryJs.includes('from"./render-compare') && !entryJs.includes('from "./render-compare'), "主入口仍静态拉入 #compare 渲染模块");
  expect(entryJs.includes("render-compare"), "主入口没有按需引用 #compare 懒块");
  expect(!entryJs.includes('from"./render-audit-views') && !entryJs.includes('from "./render-audit-views') && !entryJs.includes("检索单因素") && !entryJs.includes("复制当前筛选摘要"), "主入口仍静态拉入工况或只改一项渲染");
  expect(entryJs.includes("render-audit-views") || jsBodies.some((item) => item.text.includes("render-audit-views")), "打包产物没有按需引用工况与只改一项懒块");
  expect(!entryJs.includes('from"./render-detail-views') && !entryJs.includes('from "./render-detail-views'), "主入口仍静态拉入非首屏视图渲染");
  expect(entryJs.includes("render-detail-views") || jsBodies.some((item) => item.text.includes("render-detail-views")), "打包产物没有按需引用非首屏视图懒块");
  expect(!entryJs.includes('from"./render-access') && !entryJs.includes('from "./render-access'), "主入口仍静态拉入成像过境渲染");
  expect(entryJs.includes("render-access") || jsBodies.some((item) => item.text.includes("render-access")), "打包产物没有按需引用成像过境懒块");
  expect(!entryJs.includes('from"./render-branch') && !entryJs.includes('from "./render-branch'), "主入口仍静态拉入非首屏装配");
  expect(entryJs.includes("render-branch") || jsBodies.some((item) => item.text.includes("render-branch")), "打包产物没有按需引用非首屏装配懒块");
  expect(!entryJs.includes('from"./gltf-view') && !entryJs.includes('from "./gltf-view') && !entryJs.includes('from"./access-view') && !entryJs.includes('from "./access-view'), "主入口仍静态拉入三维视口模块");
  expect(!entryJs.includes("方案几何只读摘要") && !entryJs.includes("indigit-sat-geometry.md"), "主入口仍静态拉入方案几何摘要模块");
  expect(entryJs.includes("geometry-export-bar"), "主入口没有按需引用方案几何摘要懒块");
  expect(!entryJs.includes("来源账本只读摘要") && !entryJs.includes("indigit-sat-provenance.md"), "主入口仍静态拉入来源账本摘要模块");
  expect(entryJs.includes("provenance-export-bar"), "主入口没有按需引用方案账本来源摘要懒块");
  expect(!entryJs.includes("发射约束只读摘要") && !entryJs.includes("indigit-sat-launch-constraint.md"), "主入口仍静态拉入发射约束摘要模块");
  expect(entryJs.includes("launch-export-bar"), "主入口没有按需引用发射约束摘要懒块");
  expect(!entryJs.includes("覆盖与重访只读摘要") && !entryJs.includes("indigit-sat-coverage.md"), "主入口仍静态拉入覆盖与重访摘要模块");
  expect(entryJs.includes("coverage-export-bar"), "主入口没有按需引用覆盖与重访摘要懒块");
  expect(!entryJs.includes("星间视线只读摘要") && !entryJs.includes("indigit-sat-isl.md"), "主入口仍静态拉入星间视线摘要模块");
  expect(entryJs.includes("isl-export-bar"), "主入口没有按需引用星间视线摘要懒块");
  expect(!entryJs.includes("地影参考只读摘要") && !entryJs.includes("indigit-sat-reference-eclipse.md"), "主入口仍静态拉入地影参考摘要模块");
  expect(entryJs.includes("reference-eclipse-export-bar"), "主入口没有按需引用地影参考摘要懒块");
  expect(!entryJs.includes("验证清单只读摘要") && !entryJs.includes("indigit-sat-validation.md"), "主入口仍静态拉入验证清单摘要模块");
  expect(entryJs.includes("validation-export-bar"), "主入口没有按需引用验证清单摘要懒块");
  expect(!entryJs.includes("导热网络只读摘要") && !entryJs.includes("indigit-sat-conductance-network.md"), "主入口仍静态拉入导热网络摘要模块");
  expect(entryJs.includes("conductance-network-export-bar"), "主入口没有按需引用导热网络摘要懒块");
  expect(!html.includes("provenance-export-bar") && !html.includes("geometry-export-bar") && !html.includes("launch-export-bar") && !html.includes("coverage-export-bar") && !html.includes("isl-export-bar") && !html.includes("reference-eclipse-export-bar") && !html.includes("validation-export-bar") && !html.includes("conductance-network-export-bar") && !html.includes("summary-export-bar") && !html.includes("three-vendor"), "dist/index.html 仍引用几何、来源、发射约束、覆盖与重访、星间视线、地影参考、验证清单、导热网络、共享导出条或 three-vendor 懒块");
  expect(entryJs.includes("summary-export-bar") && !entryJs.includes("mountSummaryExportBar") && !entryJs.includes('from"./summary-export-bar') && !entryJs.includes('from "./summary-export-bar'), "共享只读摘要导出条没有按需懒加载，或主入口仍静态拉入该模块");
  const lazyThree = jsBodies.filter((item) => item.name !== entryName && !item.name.startsWith("three-vendor") && item.text.includes("three-vendor"));
  expect(lazyThree.length > 0, "懒加载 3D chunk 没有引用 three-vendor");
  expect(lazyThree.some((item) => staticImportThreeVendor(item.text) || item.text.includes("three-vendor")), "懒加载 3D chunk 没有接上 three-vendor");
}

const viteConfig = readFileSync(join(workbench, "vite.config.js"), "utf8");
expect(viteConfig.includes('base: "./"'), "vite.config.js 没有把 base 设为 ./");
expect(viteConfig.includes("sourcemap: false"), "vite.config.js 没有关掉 sourcemap");
expect(viteConfig.includes("three-vendor") && viteConfig.includes("codeSplitting"), "vite.config.js 没有把 three 拆成独立 vendor chunk");

const loadFixture = readFileSync(join(workbench, "src/load-fixture.ts"), "utf8");
expect(loadFixture.includes("import.meta.env.BASE_URL"), "publicUrl 没有读取 BASE_URL");

const ignored = spawnSync("git", ["check-ignore", "-q", "workbench/dist"], { cwd: repo });
expect(ignored.status === 0, "workbench/dist 没有被 gitignore");

if (errors.length > 0) {
  for (const error of errors) console.error(error);
  process.exit(1);
}

const sizeLine = jsAssets
  .map((name) => `${name} ${String(statSync(join(assetsDir, name)).size)}`)
  .join(", ");
const firstScreenJsBytesLogged = existsSync(join(dist, "index.html")) && entryName !== undefined
  ? [...new Set([entryName, ...jsAssets.filter((name) => readFileSync(join(dist, "index.html"), "utf8").includes(`./assets/${name}`))])].reduce((sum, name) => sum + assetSize(name), 0)
  : 0;
console.log(`demo bundle ok: ${String(publicFiles.length)} public files, ${String(jsAssets.length)} js, ${String(cssAssets.length)} css`);
console.log(`first-screen JS ${String(firstScreenJsBytesLogged)} bytes`);
if (existsSync(join(dist, "index.html"))) {
  const html = readFileSync(join(dist, "index.html"), "utf8");
  const scriptHrefs = [...html.matchAll(/<script\b[^>]*\bsrc=["']([^"']+)["'][^>]*>/g)].map((match) => match[1] ?? "");
  const preloadHrefs = [...html.matchAll(/<link\b[^>]*\brel=["']modulepreload["'][^>]*\bhref=["']([^"']+)["'][^>]*>/g)].map((match) => match[1] ?? "");
  const listed = [...scriptHrefs, ...preloadHrefs];
  let listedBytes = 0;
  for (const href of listed) {
    const rel = href.replace(/^\.\//, "");
    const size = existsSync(join(dist, rel)) ? statSync(join(dist, rel)).size : 0;
    listedBytes += size;
    console.log(`first-screen asset ${href} ${String(size)} bytes`);
  }
  console.log(`first-screen script+modulepreload ${String(listedBytes)} bytes`);
}
console.log(`js chunks: ${sizeLine}`);
console.log(
  `bundle budget: ${budgetPart("entry JS", budgetEntryName, budgetEntryBytes, ENTRY_JS_BUDGET_BYTES)}; ${budgetPart("CSS", budgetCssName, budgetCssBytes, MAIN_CSS_BUDGET_BYTES)}; ${budgetPart("three-vendor", budgetVendorName, budgetVendorBytes, THREE_VENDOR_BUDGET_BYTES)}; compare JS ${budgetCompareName ?? "missing"} ${String(budgetCompareBytes)}; secondary JS ${budgetSecondaryName ?? "missing"} ${String(budgetSecondaryBytes)}; audit-views JS ${budgetAuditViewsName ?? "missing"} ${String(budgetAuditViewsBytes)}; audit JS ${budgetAuditName ?? "missing"} ${String(budgetAuditBytes)}; csv JS ${budgetCsvName ?? "missing"} ${String(budgetCsvBytes)}; summary-export-format JS ${budgetSummaryFormatName ?? "missing"} ${String(budgetSummaryFormatBytes)}; access-export JS ${budgetAccessExportName ?? "missing"} ${String(budgetAccessExportBytes)}; trade-inspect JS ${budgetTradeInspectName ?? "missing"} ${String(budgetTradeInspectBytes)}; first-screen JS ${String(firstScreenJsBytesLogged)} / 80000`,
);
