import { spawnSync } from "node:child_process";
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";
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

expect(existsSync(dist) && statSync(dist).isDirectory(), "缺少 dist/。先运行 vite build");
expect(existsSync(join(dist, "index.html")), "dist/index.html 不在");

const assetsDir = join(dist, "assets");
const assetNames = existsSync(assetsDir) ? readdirSync(assetsDir) : [];
const jsAssets = assetNames.filter((name) => name.endsWith(".js"));
const cssAssets = assetNames.filter((name) => name.endsWith(".css"));
expect(jsAssets.length > 0, "dist/assets 没有编译后的 JS");
expect(cssAssets.length > 0, "dist/assets 没有编译后的 CSS");

if (existsSync(join(dist, "index.html"))) {
  const html = readFileSync(join(dist, "index.html"), "utf8");
  expect(html.includes("数字卫星 · 第一切片对照"), "dist/index.html 标题不对");
  expect(html.includes('src="./assets/') || html.includes("src='./assets/"), "dist/index.html 的 JS 不是相对路径");
  expect(html.includes('href="./assets/') || html.includes("href='./assets/"), "dist/index.html 的 CSS 不是相对路径");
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

for (const name of cssAssets) {
  const css = readFileSync(join(assetsDir, name), "utf8");
  expect(!/url\(\s*['"]?\//.test(css), `dist/assets/${name} 仍有以 / 开头的 url()`);
  expect(css.includes("../fonts/noto-sans-sc-400.woff2") && css.includes("../fonts/ibm-plex-mono-400.woff2"), `dist/assets/${name} 没有相对路径字体`);
  expect(css.includes("case-factor-table") && css.includes("white-space:nowrap") && css.includes("table-layout:auto"), `dist/assets/${name} 没有保住工况因素表的长标识符`);
}

for (const name of jsAssets) {
  const js = readFileSync(join(assetsDir, name), "utf8");
  expect(js.includes("未验证") && js.includes("仿真"), `dist/assets/${name} 没有顶栏未验证或仿真标记`);
  expect(js.includes("simulated") && js.includes("unverified"), `dist/assets/${name} 没有 simulated 或 unverified`);
  expect(js.includes("fixtures/compare.txt") && js.includes("earth/land-ocean-ice-2048.jpg"), `dist/assets/${name} 没有首屏夹具或地球贴图路径`);
  expect(!js.includes('"/fixtures/') && !js.includes("'/fixtures/") && !js.includes('"/earth/') && !js.includes("'/earth/"), `dist/assets/${name} 仍用根路径读取夹具或地球贴图`);
  expect(js.includes("./") || js.includes("`./"), `dist/assets/${name} 没有相对 base`);
  expect(js.includes("默认全景") && js.includes("贴近卫星") && js.includes("重置视角"), `dist/assets/${name} 没有成像过境视口视角按钮`);
  expect(js.includes("样本 ") && js.includes("ArrowLeft") && js.includes("ArrowRight"), `dist/assets/${name} 没有样本读数或左右键步进`);
  expect(js.includes("复制 Markdown 简报") && js.includes("下载 .md 文件") && js.includes("indigit-sat-compare.md"), `dist/assets/${name} 没有方案对照 Markdown 简报`);
  expect(js.includes("SAT-REQ-007: not_satisfied") && js.includes("Stage F: not_met"), `dist/assets/${name} 没有简报诚实边界`);
  expect(js.includes("清空筛选") && js.includes("显示 ") && js.includes("检索单因素"), `dist/assets/${name} 没有单因素筛选或命中计数`);
  expect(js.includes("复制多方案权衡表（Markdown）") && js.includes("下载多方案 CSV") && js.includes("indigit-sat-batch-compare.csv") && js.includes("fixtures/batch-compare.json"), `dist/assets/${name} 没有多方案权衡表或预计算夹具`);
}

const viteConfig = readFileSync(join(workbench, "vite.config.js"), "utf8");
expect(viteConfig.includes('base: "./"'), "vite.config.js 没有把 base 设为 ./");

const loadFixture = readFileSync(join(workbench, "src/load-fixture.ts"), "utf8");
expect(loadFixture.includes("import.meta.env.BASE_URL"), "publicUrl 没有读取 BASE_URL");

const ignored = spawnSync("git", ["check-ignore", "-q", "workbench/dist"], { cwd: repo });
expect(ignored.status === 0, "workbench/dist 没有被 gitignore");

if (errors.length > 0) {
  for (const error of errors) console.error(error);
  process.exit(1);
}

console.log(`demo bundle ok: ${String(publicFiles.length)} public files, ${String(jsAssets.length)} js, ${String(cssAssets.length)} css`);
