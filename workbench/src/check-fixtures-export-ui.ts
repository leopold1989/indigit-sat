import { readFileSync } from "node:fs";
import { join } from "node:path";
import type { DisplayFixture } from "./types.ts";
import { treeCrumbs, treeHash, treeParent, treeViewFromHash } from "./tree.ts";
import { expect, repo, workbench, detailSourceJoined, secondarySourceJoined, readWorkbenchSrc } from "./check-fixtures-shared.ts";

function readWorkbenchCssSource(): string {
  const entry = readFileSync(join(workbench, "src/styles.css"), "utf8");
  const partials = [...entry.matchAll(/@import\s+"(\.\/styles\/[^"]+)";/g)].map((match) => {
    const rel = match[1];
    if (rel === undefined) return "";
    return readFileSync(join(workbench, "src", rel.slice("./".length)), "utf8");
  });
  return `${entry}\n${partials.join("")}`;
}

export function runCheckFixturesExportUi(_fixture: DisplayFixture): void {
  const renderSource = `${readFileSync(join(workbench, "src/render.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-audit.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-detail.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-secondary.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-compare.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-placeholders.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-disclosure.ts"), "utf8")}\n${detailSourceJoined}\n${secondarySourceJoined}\n${readFileSync(join(workbench, "src/render-compare.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-scan.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-input-diff.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-key-delta.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-lead.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch-logic.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch-pair.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch-table.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-sweep.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-sweep-grid.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-sweep-grid-table.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-header.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-nodes.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-tree.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-view-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-view-secondary.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-provenance.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-texts.ts"), "utf8")}`;
  const secondarySource = secondarySourceJoined;
  const auditSource = `${readFileSync(join(workbench, "src/render-audit.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-audit-cells.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-audit-tables.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-audit-partitions.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-audit-scroll.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-audit-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-cases-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-cases-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-cases-panel.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-cases-keys.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-factors-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-factors-section.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-factors-tabs.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-factors-filter.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-factors-actions.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-audit-views.ts"), "utf8")}`;
  const accessSource = `${readFileSync(join(workbench, "src/render-access.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-access-helpers.ts"), "utf8")}`;
  const mainSource = `${readFileSync(join(workbench, "src/main.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-exports.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-secondary-loaders.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-three-viewports.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-view-state.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-audit-loaders.ts"), "utf8")}`;
  const downloadSource = readFileSync(join(workbench, "src/download.ts"), "utf8");
  const cssSource = readWorkbenchCssSource();
  const loadSource = readFileSync(join(workbench, "src/load-fixture.ts"), "utf8");
  expect(renderSource.includes('id: "export-current"') && renderSource.includes("aria-current") && renderSource.includes("未验证"), "工作台没有导出按钮，或撤下了未验证标记");
  expect(!renderSource.includes("response.json") && !downloadSource.includes("JSON.parse") && downloadSource.includes("new Blob([body]"), "下载路径重写了夹具正文");
  expect(!downloadSource.includes("sat ") && !renderSource.includes("go run ./cmd/sat"), "导出路径调用了 sat");
  expect(loadSource.includes("fixtures/imaging-access.json") && loadSource.includes("response.text()") && !loadSource.includes("response.json("), "成像过境没有保留已加载的 JSON 原文");
  expect(loadSource.includes("ok: false"), "过境读失败时没有单独记下错误");
  expect(auditSource.includes('role: "tablist"') && auditSource.includes("aria-selected") && auditSource.includes("ArrowRight") && auditSource.includes("ArrowLeft") && auditSource.includes("ArrowDown") && auditSource.includes("Home") && auditSource.includes("End"), "单因素或工况不能只用键盘切换");
  expect(auditSource.includes('"aria-label": group.label') && auditSource.includes('"aria-label": "命名工况"'), "单因素组或工况没有可访问名称");
  expect(accessSource.includes("aria-pressed") && accessSource.includes('"aria-label": "成像过境播放"'), "成像过境播放控件没有按下状态或名称");
  expect(accessSource.includes("默认全景") && accessSource.includes("贴近卫星") && accessSource.includes("重置视角") && accessSource.includes('"aria-label": "视口视角"'), "成像过境没有视口视角按钮");
  expect(accessSource.includes('"aria-live": "polite"') && accessSource.includes("ORBIT_VIEWPORT_HONESTY_NOTE") && accessSource.includes("重置成像过境默认视角"), "成像过境没有重置提示、诚实说明或重置按钮名称");
  expect(renderSource.includes("重置视角") && renderSource.includes('"aria-live": "polite"') && renderSource.includes("GEOMETRY_VIEWPORT_HONESTY_NOTE") && renderSource.includes("按 R 重置默认视角"), "方案几何没有重置视角、读屏提示或诚实说明");
  expect(accessSource.includes("writeSampleStatus") && accessSource.includes("样本 "), "成像过境没有当前样本读数");
  const accessExportSource = readFileSync(join(workbench, "src/ui/access-export.ts"), "utf8");
  const summaryExportBarSource = readFileSync(join(workbench, "src/ui/summary-export-bar.ts"), "utf8");
  const summaryExportBarReady = summaryExportBarSource.includes("复制摘要 Markdown") && summaryExportBarSource.includes("下载 Markdown") && summaryExportBarSource.includes("下载 CSV") && summaryExportBarSource.includes("downloadFixtureFile") && summaryExportBarSource.includes("bindCopyButton") && summaryExportBarSource.includes('role: "status"') && summaryExportBarSource.includes('"aria-live": "polite"') && summaryExportBarSource.includes("已复制摘要 Markdown") && summaryExportBarSource.includes("已下载");
  const summaryExportCssReady = cssSource.includes(".summary-export") && cssSource.includes(".summary-export-actions") && cssSource.includes(".summary-export-status") && cssSource.includes("@media print") && cssSource.includes("@media (max-width: 480px)");
  expect(summaryExportBarReady && !summaryExportBarSource.includes("three") && !mainSource.includes("summary-export-bar") && !mainSource.includes('from "./ui/summary-export-bar.ts"'), "共享只读摘要导出条缺失，或进入了主入口");
  const summaryExportFormatSource = readFileSync(join(workbench, "src/ui/summary-export-format.ts"), "utf8");
  expect(summaryExportFormatSource.includes("export function publishedText") && summaryExportFormatSource.includes("export function publishedMissingText") && summaryExportFormatSource.includes("export function markdownCell") && summaryExportFormatSource.includes("export function markdownMissingCell") && summaryExportFormatSource.includes("export function publishedMarking") && summaryExportFormatSource.includes("export function publishedStatus") && summaryExportFormatSource.includes("export function publishedSatReq") && summaryExportFormatSource.includes("export function publishedStageF") && summaryExportFormatSource.includes("export function asRecord") && summaryExportFormatSource.includes("export function asArray") && summaryExportFormatSource.includes("SUMMARY_EXPORT_MISSING") && summaryExportFormatSource.includes("缺失"), "共享摘要格式模块没有导出缺值、诚实回退或 Markdown 单元格助手");
  expect(!summaryExportFormatSource.includes("document") && !summaryExportFormatSource.includes("window") && !summaryExportFormatSource.includes("HTMLElement") && !summaryExportFormatSource.includes("three") && !summaryExportFormatSource.includes("gltf-view") && !summaryExportFormatSource.includes("parseFloat") && !summaryExportFormatSource.includes("Number(") && !summaryExportFormatSource.includes("Math."), "共享摘要格式模块碰到了 DOM、三维库或浮点再解析");
  expect(!mainSource.includes("summary-export-format"), "主入口静态拉入了共享摘要格式模块");
  const summaryExportFormatConsumers = [
    "access-export.ts",
    "cases-export-parse.ts",
    "cases-export.ts",
    "conductance-network-export-record.ts",
    "conductance-network-export-normalize.ts",
    "conductance-network-export.ts",
    "coverage-export-parse.ts",
    "coverage-export.ts",
    "factors-export.ts",
    "geometry-export-parse.ts",
    "geometry-export.ts",
    "isl-export-parse.ts",
    "isl-export.ts",
    "launch-export.ts",
    "provenance-export.ts",
    "reference-eclipse-export.ts",
    "validation-export-parse.ts",
    "validation-export.ts",
  ] as const;
  for (const file of summaryExportFormatConsumers) {
    const source = readFileSync(join(workbench, "src/ui", file), "utf8");
    expect(source.includes('from "./summary-export-format.ts"') && !source.includes("function asRecord") && !source.includes("function publishedText") && !source.includes("function markdownCell"), `${file} 没有改用共享摘要格式模块，或仍保留重复助手`);
  }
  expect(accessSource.includes("复制摘要 Markdown") && accessSource.includes("下载 Markdown") && accessSource.includes("下载 CSV") && accessSource.includes("formatAccessExportMarkdown") && accessSource.includes("formatAccessExportCsv") && accessSource.includes("downloadFixtureFile"), "成像过境没有只读摘要复制或 Markdown / CSV 下载");
  expect(accessSource.includes('"aria-label": "复制成像过境摘要 Markdown"') && accessSource.includes('"aria-label": "下载成像过境 Markdown 摘要"') && accessSource.includes('"aria-label": "下载成像过境 CSV 摘要"') && accessSource.includes('role: "status"'), "成像过境导出按钮没有可访问名称或状态反馈");
  expect(accessExportSource.includes("formatAccessExportMarkdown") && accessExportSource.includes("formatAccessExportCsv") && accessExportSource.includes("csvField") && accessExportSource.includes("SAT-REQ-007: not_satisfied") && accessExportSource.includes("不冒充 ECEF") && !accessExportSource.includes("document."), "过境摘要纯逻辑没有独立模块，或丢掉了诚实边界与轨道系说明");
  expect(summaryExportCssReady && accessSource.includes("summary-export") && accessSource.includes("summary-export-actions") && accessSource.includes("summary-export-status") && accessSource.includes("access-export"), "过境摘要导出没有换行样式或打印隐藏");
  const casesExportSource = readFileSync(join(workbench, "src/ui/cases-export.ts"), "utf8");
  expect(auditSource.includes("复制摘要 Markdown") && auditSource.includes("下载 Markdown") && auditSource.includes("下载 CSV") && auditSource.includes("formatCasesExportMarkdown") && auditSource.includes("formatCasesExportCsv") && auditSource.includes("downloadFixtureFile"), "命名工况没有只读摘要复制或 Markdown / CSV 下载");
  expect(auditSource.includes('"aria-label": "复制命名工况摘要 Markdown"') && auditSource.includes('"aria-label": "下载命名工况 Markdown 摘要"') && auditSource.includes('"aria-label": "下载命名工况 CSV 摘要"') && auditSource.includes('role: "status"'), "命名工况导出按钮没有可访问名称或状态反馈");
  const casesExportParseSource = readFileSync(join(workbench, "src/ui/cases-export-parse.ts"), "utf8");
  expect(casesExportParseSource.includes("export function caseSlots") && casesExportParseSource.includes("CaseExportSlot") && !casesExportParseSource.includes("document.") && !casesExportParseSource.includes("formatCasesExportMarkdown"), "工况解析模块没有独立承载 caseSlots，或碰到了 DOM 或 Markdown 格式化");
  expect(casesExportSource.includes("formatCasesExportMarkdown") && casesExportSource.includes("formatCasesExportCsv") && casesExportSource.includes("csvField") && casesExportSource.includes('from "./cases-export-parse.ts"') && !casesExportSource.includes("function caseSlots") && casesExportSource.includes("named_case") && casesExportSource.includes("SAT-REQ-007: not_satisfied") && casesExportSource.includes("这不是单因素结论") && !casesExportSource.includes("document."), "工况摘要纯逻辑没有独立模块，或仍内联了解析逻辑，或丢掉了 named_case 与诚实边界");
  expect(summaryExportCssReady && auditSource.includes("summary-export") && auditSource.includes("summary-export-actions") && auditSource.includes("summary-export-status") && auditSource.includes("cases-export"), "工况摘要导出没有换行样式或打印隐藏");
  const geometryExportSource = readFileSync(join(workbench, "src/ui/geometry-export.ts"), "utf8");
  const geometryExportBarSource = readFileSync(join(workbench, "src/ui/geometry-export-bar.ts"), "utf8");
  expect(summaryExportBarReady && geometryExportBarSource.includes("mountSummaryExportBar") && geometryExportBarSource.includes("formatGeometryExportMarkdown") && geometryExportBarSource.includes("formatGeometryExportCsv") && geometryExportBarSource.includes("geometry-copy-markdown") && geometryExportBarSource.includes("beforeDownload"), "方案几何没有只读摘要复制或 Markdown / CSV 下载");
  expect(geometryExportBarSource.includes('copyAriaLabel: "复制方案几何摘要 Markdown"') && geometryExportBarSource.includes('downloadMarkdownAriaLabel: "下载方案几何 Markdown 摘要"') && geometryExportBarSource.includes('downloadCsvAriaLabel: "下载方案几何 CSV 摘要"') && geometryExportBarSource.includes('sectionClass: "geometry-export"'), "方案几何导出按钮没有可访问名称或状态反馈");
  const geometryExportParseSource = readFileSync(join(workbench, "src/ui/geometry-export-parse.ts"), "utf8");
  expect(geometryExportParseSource.includes("export function geometryExportSideIdentity") && geometryExportParseSource.includes("export function geometryExportPublishedValue") && !geometryExportParseSource.includes("document.") && !geometryExportParseSource.includes("formatGeometryExportMarkdown"), "几何解析模块没有独立承载侧身份或已发表值助手，或碰到了 DOM 或 Markdown 格式化");
  expect(geometryExportSource.includes("formatGeometryExportMarkdown") && geometryExportSource.includes("formatGeometryExportCsv") && geometryExportSource.includes("csvField") && geometryExportSource.includes('from "./geometry-export-parse.ts"') && !geometryExportSource.includes("function sideIdentity") && geometryExportSource.includes("parametric_scheme") && geometryExportSource.includes("SAT-REQ-007: not_satisfied") && geometryExportSource.includes("非 CAD/FreeCAD 详细结构件") && !geometryExportSource.includes("document."), "几何摘要纯逻辑没有独立模块，或仍内联了解析逻辑，或丢掉了诚实边界与预览说明");
  expect(summaryExportCssReady && geometryExportBarSource.includes('sectionClass: "geometry-export"'), "几何摘要导出没有换行样式或打印隐藏");
  expect(renderSource.includes('id: "geometry-export"') && renderSource.includes("geometryExportHost"), "方案几何没有导出操作栏挂载点");
  expect(mainSource.includes('import("./ui/geometry-export-bar.ts")') && !mainSource.includes('from "./ui/geometry-export-bar.ts"') && !mainSource.includes('from "./ui/geometry-export.ts"'), "方案几何摘要没有按需动态加载，或主入口仍静态依赖导出模块");
  expect(!geometryExportBarSource.includes("three") && !geometryExportBarSource.includes("gltf-view") && !geometryExportSource.includes("three"), "几何摘要导出把三维库拉进了业务模块");
  const provenanceExportSource = readFileSync(join(workbench, "src/ui/provenance-export.ts"), "utf8");
  const provenanceExportBarSource = readFileSync(join(workbench, "src/ui/provenance-export-bar.ts"), "utf8");
  expect(summaryExportBarReady && provenanceExportBarSource.includes("mountSummaryExportBar") && provenanceExportBarSource.includes("formatProvenanceExportMarkdown") && provenanceExportBarSource.includes("formatProvenanceExportCsv") && provenanceExportBarSource.includes("provenance-copy-markdown"), "来源账本没有只读摘要复制或 Markdown / CSV 下载");
  expect(provenanceExportBarSource.includes('copyAriaLabel: "复制来源账本摘要 Markdown"') && provenanceExportBarSource.includes('downloadMarkdownAriaLabel: "下载来源账本 Markdown 摘要"') && provenanceExportBarSource.includes('downloadCsvAriaLabel: "下载来源账本 CSV 摘要"') && provenanceExportBarSource.includes('sectionClass: "provenance-export"'), "来源账本导出按钮没有可访问名称或状态反馈");
  expect(provenanceExportSource.includes("formatProvenanceExportMarkdown") && provenanceExportSource.includes("formatProvenanceExportCsv") && provenanceExportSource.includes("csvField") && provenanceExportSource.includes("SAT-REQ-007: not_satisfied") && provenanceExportSource.includes("不构成科学验收或实测认证") && !provenanceExportSource.includes("document."), "来源摘要纯逻辑没有独立模块，或丢掉了诚实边界与离线夹具说明");
  expect(summaryExportCssReady && provenanceExportBarSource.includes('sectionClass: "provenance-export"'), "来源摘要导出没有换行样式或打印隐藏");
  expect(renderSource.includes('id: "provenance-export"') && renderSource.includes("provenanceExportHost") && renderSource.includes('id: "provenance"'), "来源账本没有导出操作栏挂载点");
  expect(mainSource.includes('import("./ui/provenance-export-bar.ts")') && !mainSource.includes('from "./ui/provenance-export-bar.ts"') && !mainSource.includes('from "./ui/provenance-export.ts"'), "来源账本摘要没有按需动态加载，或主入口仍静态依赖导出模块");
  expect(mainSource.includes('tree === "basis"') && mainSource.includes("bindProvenanceExport"), "来源账本摘要没有在依据视图按需加载");
  expect(!provenanceExportBarSource.includes("three") && !provenanceExportBarSource.includes("gltf-view") && !provenanceExportSource.includes("three"), "来源摘要导出把三维库拉进了业务模块");
  const launchExportSource = `${readFileSync(join(workbench, "src/ui/launch-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/launch-export-constants.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/launch-export-csv.ts"), "utf8")}`;
  const launchExportBarSource = readFileSync(join(workbench, "src/ui/launch-export-bar.ts"), "utf8");
  expect(summaryExportBarReady && launchExportBarSource.includes("mountSummaryExportBar") && launchExportBarSource.includes("formatLaunchExportMarkdown") && launchExportBarSource.includes("formatLaunchExportCsv") && launchExportBarSource.includes("launch-copy-markdown"), "发射约束没有只读摘要复制或 Markdown / CSV 下载");
  expect(launchExportBarSource.includes('copyAriaLabel: "复制发射约束摘要 Markdown"') && launchExportBarSource.includes('downloadMarkdownAriaLabel: "下载发射约束 Markdown 摘要"') && launchExportBarSource.includes('downloadCsvAriaLabel: "下载发射约束 CSV 摘要"') && launchExportBarSource.includes('sectionClass: "launch-export"'), "发射约束导出按钮没有可访问名称或状态反馈");
  expect(launchExportSource.includes("formatLaunchExportMarkdown") && launchExportSource.includes("formatLaunchExportCsv") && launchExportSource.includes("csvField") && launchExportSource.includes("SAT-REQ-007: not_satisfied") && launchExportSource.includes("不进入能量账") && launchExportSource.includes("不是授权单因素") && launchExportSource.includes("不是火箭飞行") && launchExportSource.includes("不是运载选型") && !launchExportSource.includes("document."), "发射约束摘要纯逻辑没有独立模块，或丢掉了诚实边界与范围说明");
  expect(summaryExportCssReady && launchExportBarSource.includes('sectionClass: "launch-export"'), "发射约束摘要导出没有换行样式或打印隐藏");
  expect(renderSource.includes('id: "launch-export"') && renderSource.includes("launchExportHost") && renderSource.includes('id: "launch"'), "发射约束没有导出操作栏挂载点");
  expect(mainSource.includes('import("./ui/launch-export-bar.ts")') && !mainSource.includes('from "./ui/launch-export-bar.ts"') && !mainSource.includes('from "./ui/launch-export.ts"'), "发射约束摘要没有按需动态加载，或主入口仍静态依赖导出模块");
  expect(mainSource.includes('tree === "launch"') && mainSource.includes("bindLaunchExport"), "发射约束摘要没有在发射约束视图按需加载");
  expect(!launchExportBarSource.includes("three") && !launchExportBarSource.includes("gltf-view") && !launchExportSource.includes("three"), "发射约束摘要导出把三维库拉进了业务模块");
  const coverageExportSource = `${readFileSync(join(workbench, "src/ui/coverage-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/coverage-export-constants.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/coverage-export-markdown.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/coverage-export-csv.ts"), "utf8")}`;
  const coverageExportBarSource = readFileSync(join(workbench, "src/ui/coverage-export-bar.ts"), "utf8");
  expect(summaryExportBarReady && coverageExportBarSource.includes("mountSummaryExportBar") && coverageExportBarSource.includes("formatCoverageExportMarkdown") && coverageExportBarSource.includes("formatCoverageExportCsv") && coverageExportBarSource.includes("coverage-copy-markdown"), "覆盖与重访没有只读摘要复制或 Markdown / CSV 下载");
  expect(coverageExportBarSource.includes('copyAriaLabel: "复制覆盖与重访摘要 Markdown"') && coverageExportBarSource.includes('downloadMarkdownAriaLabel: "下载覆盖与重访 Markdown 摘要"') && coverageExportBarSource.includes('downloadCsvAriaLabel: "下载覆盖与重访 CSV 摘要"') && coverageExportBarSource.includes('sectionClass: "coverage-export"'), "覆盖与重访导出按钮没有可访问名称或状态反馈");
  const coverageExportParseSource = readFileSync(join(workbench, "src/ui/coverage-export-parse.ts"), "utf8");
  expect(coverageExportParseSource.includes("export function publishedReport") && coverageExportParseSource.includes("parseCoverageReport") && coverageExportParseSource.includes("CoverageExportReport") && !coverageExportParseSource.includes("document.") && !coverageExportParseSource.includes("formatCoverageExportMarkdown"), "覆盖与重访解析模块没有独立承载 parseCoverageReport，或碰到了 DOM 或 Markdown 格式化");
  expect(coverageExportSource.includes("formatCoverageExportMarkdown") && coverageExportSource.includes("formatCoverageExportCsv") && coverageExportSource.includes("csvField") && coverageExportSource.includes('from "./coverage-export-parse.ts"') && !coverageExportSource.includes("parseCoverageReport") && coverageExportSource.includes("SAT-REQ-007: not_satisfied") && coverageExportSource.includes("不进入能量账") && coverageExportSource.includes("不是授权因素") && coverageExportSource.includes("不是星座运行台") && coverageExportSource.includes("不是星历预报") && coverageExportSource.includes("不是星间链路") && !coverageExportSource.includes("document."), "覆盖与重访摘要纯逻辑没有独立模块，或仍内联了解析逻辑，或丢掉了诚实边界与范围说明");
  expect(summaryExportCssReady && coverageExportBarSource.includes('sectionClass: "coverage-export"'), "覆盖与重访摘要导出没有换行样式或打印隐藏");
  expect(renderSource.includes('id: "coverage-export"') && renderSource.includes("coverageExportHost") && renderSource.includes('id: "coverage"'), "覆盖与重访没有导出操作栏挂载点");
  expect(mainSource.includes('import("./ui/coverage-export-bar.ts")') && !mainSource.includes('from "./ui/coverage-export-bar.ts"') && !mainSource.includes('from "./ui/coverage-export.ts"'), "覆盖与重访摘要没有按需动态加载，或主入口仍静态依赖导出模块");
  expect(mainSource.includes('tree === "coverage"') && mainSource.includes("bindCoverageExport"), "覆盖与重访摘要没有在覆盖视图按需加载");
  expect(!coverageExportBarSource.includes("three") && !coverageExportBarSource.includes("gltf-view") && !coverageExportSource.includes("three"), "覆盖与重访摘要导出把三维库拉进了业务模块");
  expect(!coverageExportSource.includes("period_s") && !coverageExportSource.includes("parseFloat") && !coverageExportSource.includes("Number("), "覆盖与重访摘要从轨道周期推算了重访，或把原文再解析成了浮点数");
  const islExportParseSource = readFileSync(join(workbench, "src/ui/isl-export-parse.ts"), "utf8");
  const islExportSource = `${readFileSync(join(workbench, "src/ui/isl-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/isl-export-markdown.ts"), "utf8")}`;
  const islExportBarSource = readFileSync(join(workbench, "src/ui/isl-export-bar.ts"), "utf8");
  expect(summaryExportBarReady && islExportBarSource.includes("mountSummaryExportBar") && islExportBarSource.includes("formatISLExportMarkdown") && islExportBarSource.includes("formatISLExportCsv") && islExportBarSource.includes("isl-copy-markdown"), "星间视线没有只读摘要复制或 Markdown / CSV 下载");
  expect(islExportBarSource.includes('copyAriaLabel: "复制星间视线摘要 Markdown"') && islExportBarSource.includes('downloadMarkdownAriaLabel: "下载星间视线 Markdown 摘要"') && islExportBarSource.includes('downloadCsvAriaLabel: "下载星间视线 CSV 摘要"') && islExportBarSource.includes('sectionClass: "isl-export"'), "星间视线导出按钮没有可访问名称或状态反馈");
  expect(islExportParseSource.includes("export function publishedReport") && islExportParseSource.includes("parseISLReport") && islExportParseSource.includes("ISLExportReport") && !islExportParseSource.includes("document.") && !islExportParseSource.includes("parseFloat") && !islExportParseSource.includes("Number(") && !islExportParseSource.includes("Math."), "星间视线解析模块没有独立承载 parseISLReport，或碰到了 DOM 或浮点再解析");
  expect(islExportSource.includes("formatISLExportMarkdown") && islExportSource.includes("formatISLExportCsv") && islExportSource.includes("csvField") && islExportSource.includes('from "./isl-export-parse.ts"') && !islExportSource.includes("parseISLReport") && islExportSource.includes("SAT-REQ-007: not_satisfied") && islExportSource.includes("视线不进入能量账") && islExportSource.includes("不是授权因素") && islExportSource.includes("不是星座运行台") && islExportSource.includes("不是路由或调度") && islExportSource.includes("浏览器不求解距离或地球遮挡") && !islExportSource.includes("document."), "星间视线格式化模块丢掉了诚实边界与范围说明，或仍内联了解析逻辑");
  expect(summaryExportCssReady && islExportBarSource.includes('sectionClass: "isl-export"'), "星间视线摘要导出没有换行样式或打印隐藏");
  expect(renderSource.includes('id: "isl-export"') && renderSource.includes("islExportHost") && renderSource.includes('id: "isl"'), "星间视线没有导出操作栏挂载点");
  expect(mainSource.includes('import("./ui/isl-export-bar.ts")') && !mainSource.includes('from "./ui/isl-export-bar.ts"') && !mainSource.includes('from "./ui/isl-export.ts"') && !mainSource.includes('from "./ui/isl-export-parse.ts"'), "星间视线摘要没有按需动态加载，或主入口仍静态依赖导出模块");
  expect(mainSource.includes('tree === "isl"') && mainSource.includes("bindISLExport"), "星间视线摘要没有在星间视线视图按需加载");
  expect(!islExportBarSource.includes("three") && !islExportBarSource.includes("gltf-view") && !islExportSource.includes("three"), "星间视线摘要导出把三维库拉进了业务模块");
  expect(!islExportSource.includes("parseFloat") && !islExportSource.includes("Number(") && !islExportSource.includes("Math.") && !islExportParseSource.includes("parseFloat") && !islExportParseSource.includes("Number(") && !islExportParseSource.includes("Math."), "星间视线摘要把原文再解析成了浮点数");
  const referenceEclipseExportSource = readFileSync(join(workbench, "src/ui/reference-eclipse-export.ts"), "utf8");
  const referenceEclipseExportBarSource = readFileSync(join(workbench, "src/ui/reference-eclipse-export-bar.ts"), "utf8");
  expect(summaryExportBarReady && referenceEclipseExportBarSource.includes("mountSummaryExportBar") && referenceEclipseExportBarSource.includes("formatReferenceEclipseExportMarkdown") && referenceEclipseExportBarSource.includes("formatReferenceEclipseExportCsv") && referenceEclipseExportBarSource.includes("reference-eclipse-copy-markdown"), "地影参考没有只读摘要复制或 Markdown / CSV 下载");
  expect(referenceEclipseExportBarSource.includes('copyAriaLabel: "复制地影参考摘要 Markdown"') && referenceEclipseExportBarSource.includes('downloadMarkdownAriaLabel: "下载地影参考 Markdown 摘要"') && referenceEclipseExportBarSource.includes('downloadCsvAriaLabel: "下载地影参考 CSV 摘要"') && referenceEclipseExportBarSource.includes('sectionClass: "reference-eclipse-export"'), "地影参考导出按钮没有可访问名称或状态反馈");
  expect(referenceEclipseExportSource.includes("formatReferenceEclipseExportMarkdown") && referenceEclipseExportSource.includes("formatReferenceEclipseExportCsv") && referenceEclipseExportSource.includes("csvField") && referenceEclipseExportSource.includes("SAT-REQ-007: not_satisfied") && referenceEclipseExportSource.includes("权威地影时长仍是已发表的圆柱本影") && referenceEclipseExportSource.includes("不写回光照、地影或能量账") && referenceEclipseExportSource.includes("这不是阶段 F") && referenceEclipseExportSource.includes("也不是飞行预测") && referenceEclipseExportSource.includes("浏览器不重算") && !referenceEclipseExportSource.includes("document."), "地影参考摘要纯逻辑没有独立模块，或丢掉了诚实边界与范围说明");
  expect(summaryExportCssReady && referenceEclipseExportBarSource.includes('sectionClass: "reference-eclipse-export"'), "地影参考摘要导出没有换行样式或打印隐藏");
  expect(renderSource.includes('id: "reference-eclipse-export"') && renderSource.includes("referenceEclipseExportHost") && renderSource.includes('id: "reference-eclipse"'), "地影参考没有导出操作栏挂载点");
  expect(mainSource.includes('import("./ui/reference-eclipse-export-bar.ts")') && !mainSource.includes('from "./ui/reference-eclipse-export-bar.ts"') && !mainSource.includes('from "./ui/reference-eclipse-export.ts"'), "地影参考摘要没有按需动态加载，或主入口仍静态依赖导出模块");
  expect(mainSource.includes('tree === "records"') && mainSource.includes("bindReferenceEclipseExport"), "地影参考摘要没有在账本与记录视图按需加载");
  expect(!referenceEclipseExportBarSource.includes("three") && !referenceEclipseExportBarSource.includes("gltf-view") && !referenceEclipseExportSource.includes("three"), "地影参考摘要导出把三维库拉进了业务模块");
  expect(!referenceEclipseExportSource.includes("parseFloat") && !referenceEclipseExportSource.includes("Number(") && !referenceEclipseExportSource.includes("Math."), "地影参考摘要把原文再解析成了浮点数");
  const validationExportParseSource = readFileSync(join(workbench, "src/ui/validation-export-parse.ts"), "utf8");
  const validationExportSource = `${readFileSync(join(workbench, "src/ui/validation-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/validation-export-markdown.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/validation-export-csv.ts"), "utf8")}`;
  const validationExportBarSource = readFileSync(join(workbench, "src/ui/validation-export-bar.ts"), "utf8");
  expect(summaryExportBarReady && validationExportBarSource.includes("mountSummaryExportBar") && validationExportBarSource.includes("formatValidationExportMarkdown") && validationExportBarSource.includes("formatValidationExportCsv") && validationExportBarSource.includes("validation-copy-markdown"), "验证清单没有只读摘要复制或 Markdown / CSV 下载");
  expect(validationExportBarSource.includes('copyAriaLabel: "复制验证清单摘要 Markdown"') && validationExportBarSource.includes('downloadMarkdownAriaLabel: "下载验证清单 Markdown 摘要"') && validationExportBarSource.includes('downloadCsvAriaLabel: "下载验证清单 CSV 摘要"') && validationExportBarSource.includes('sectionClass: "validation-export"'), "验证清单导出按钮没有可访问名称或状态反馈");
  expect(validationExportParseSource.includes("export function publishedRecord") && validationExportParseSource.includes("parseValidationRecord") && validationExportParseSource.includes("ValidationExportRecord") && !validationExportParseSource.includes("document.") && !validationExportParseSource.includes("parseFloat") && !validationExportParseSource.includes("Number(") && !validationExportParseSource.includes("Math."), "验证清单解析模块没有独立承载 parseValidationRecord，或碰到了 DOM 或浮点再解析");
  expect(validationExportSource.includes("formatValidationExportMarkdown") && validationExportSource.includes("formatValidationExportCsv") && validationExportSource.includes("csvField") && validationExportSource.includes('from "./validation-export-parse.ts"') && !validationExportSource.includes("parseValidationRecord") && validationExportSource.includes("SAT-REQ-007: not_satisfied") && validationExportSource.includes("这份台账不是科学验收") && validationExportSource.includes("浏览器不计算误差、残差或验证") && validationExportSource.includes("不声称 SAT-REQ-007 或 Stage F 通过") && !validationExportSource.includes("document."), "验证清单格式化模块丢掉了诚实边界与范围说明，或仍内联了解析逻辑");
  expect(summaryExportCssReady && validationExportBarSource.includes('sectionClass: "validation-export"'), "验证清单摘要导出没有换行样式或打印隐藏");
  expect(renderSource.includes('id: "validation-export"') && renderSource.includes("validationExportHost") && renderSource.includes('id: "validation"'), "验证清单没有导出操作栏挂载点");
  expect(mainSource.includes('import("./ui/validation-export-bar.ts")') && !mainSource.includes('from "./ui/validation-export-bar.ts"') && !mainSource.includes('from "./ui/validation-export.ts"') && !mainSource.includes('from "./ui/validation-export-parse.ts"'), "验证清单摘要没有按需动态加载，或主入口仍静态依赖导出模块");
  expect(mainSource.includes('tree === "validation"') && mainSource.includes("bindValidationExport"), "验证清单摘要没有在验证清单视图按需加载");
  expect(!validationExportBarSource.includes("three") && !validationExportBarSource.includes("gltf-view") && !validationExportSource.includes("three"), "验证清单摘要导出把三维库拉进了业务模块");
  expect(!validationExportSource.includes("parseFloat") && !validationExportSource.includes("Number(") && !validationExportSource.includes("Math.") && !validationExportParseSource.includes("parseFloat") && !validationExportParseSource.includes("Number(") && !validationExportParseSource.includes("Math."), "验证清单摘要把原文再解析成了浮点数");
  const conductanceNetworkExportParseSource = `${readFileSync(join(workbench, "src/ui/conductance-network-export-parse.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/conductance-network-export-record.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/conductance-network-export-normalize.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/conductance-network-export-types.ts"), "utf8")}`;
  const conductanceNetworkExportSource = `${readFileSync(join(workbench, "src/ui/conductance-network-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/conductance-network-export-markdown.ts"), "utf8")}`;
  const conductanceNetworkExportBarSource = readFileSync(join(workbench, "src/ui/conductance-network-export-bar.ts"), "utf8");
  expect(summaryExportBarReady && conductanceNetworkExportBarSource.includes("mountSummaryExportBar") && conductanceNetworkExportBarSource.includes("formatConductanceNetworkExportMarkdown") && conductanceNetworkExportBarSource.includes("formatConductanceNetworkExportCsv") && conductanceNetworkExportBarSource.includes("conductance-network-copy-markdown"), "导热网络没有只读摘要复制或 Markdown / CSV 下载");
  expect(conductanceNetworkExportBarSource.includes('copyAriaLabel: "复制导热网络摘要 Markdown"') && conductanceNetworkExportBarSource.includes('downloadMarkdownAriaLabel: "下载导热网络 Markdown 摘要"') && conductanceNetworkExportBarSource.includes('downloadCsvAriaLabel: "下载导热网络 CSV 摘要"') && conductanceNetworkExportBarSource.includes('sectionClass: "conductance-network-export"'), "导热网络导出按钮没有可访问名称或状态反馈");
  expect(conductanceNetworkExportParseSource.includes("export function publishedRecord") && conductanceNetworkExportParseSource.includes("parseCompare") && conductanceNetworkExportParseSource.includes("ConductanceNetworkExportRecord") && !conductanceNetworkExportParseSource.includes("document.") && !conductanceNetworkExportParseSource.includes("parseFloat") && !conductanceNetworkExportParseSource.includes("Number(") && !conductanceNetworkExportParseSource.includes("Math."), "导热网络解析模块没有独立承载 parseCompare，或碰到了 DOM 或浮点再解析");
  expect(conductanceNetworkExportSource.includes("formatConductanceNetworkExportMarkdown") && conductanceNetworkExportSource.includes("formatConductanceNetworkExportCsv") && conductanceNetworkExportSource.includes("csvField") && conductanceNetworkExportSource.includes('from "./conductance-network-export-parse.ts"') && !conductanceNetworkExportSource.includes("parseCompare") && conductanceNetworkExportSource.includes("SAT-REQ-007: not_satisfied") && conductanceNetworkExportSource.includes("这不是科学验收") && conductanceNetworkExportSource.includes("浏览器不解这个网络") && conductanceNetworkExportSource.includes("不是第三十一个授权因素") && conductanceNetworkExportSource.includes("不是一般 N 节点热网络") && conductanceNetworkExportSource.includes("不声称 SAT-REQ-007 或 Stage F 通过") && !conductanceNetworkExportSource.includes("document."), "导热网络格式化模块丢掉了诚实边界与范围说明，或仍内联了解析逻辑");
  expect(summaryExportCssReady && conductanceNetworkExportBarSource.includes('sectionClass: "conductance-network-export"'), "导热网络摘要导出没有换行样式或打印隐藏");
  expect(renderSource.includes('id: "conductance-network-export"') && renderSource.includes("conductanceNetworkExportHost") && renderSource.includes('id: "conductance-network"'), "导热网络没有导出操作栏挂载点");
  expect(mainSource.includes('import("./ui/conductance-network-export-bar.ts")') && !mainSource.includes('from "./ui/conductance-network-export-bar.ts"') && !mainSource.includes('from "./ui/conductance-network-export.ts"') && !mainSource.includes('from "./ui/conductance-network-export-parse.ts"'), "导热网络摘要没有按需动态加载，或主入口仍静态依赖导出模块");
  expect(mainSource.includes('tree === "conductance-network"') && mainSource.includes("bindConductanceNetworkExport"), "导热网络摘要没有在导热网络视图按需加载");
  expect(!conductanceNetworkExportBarSource.includes("three") && !conductanceNetworkExportBarSource.includes("gltf-view") && !conductanceNetworkExportSource.includes("three") && !conductanceNetworkExportParseSource.includes("three"), "导热网络摘要导出把三维库拉进了业务模块");
  expect(!conductanceNetworkExportSource.includes("parseFloat") && !conductanceNetworkExportSource.includes("Number(") && !conductanceNetworkExportSource.includes("Math.") && !conductanceNetworkExportParseSource.includes("parseFloat") && !conductanceNetworkExportParseSource.includes("Number(") && !conductanceNetworkExportParseSource.includes("Math."), "导热网络摘要把原文再解析成了浮点数");
  const lazyExportBindSource = readFileSync(join(workbench, "src/lazy-export-bind.ts"), "utf8");
  expect(mainSource.includes('from "./lazy-export-bind.ts"') && mainSource.includes("lazyImport") && mainSource.includes("mountTextExportIfCurrent") && mainSource.includes("createOnceLazyMount"), "主入口没有复用共享懒加载绑定");
  expect(lazyExportBindSource.includes("pending = undefined") && lazyExportBindSource.includes("不写出替代摘要") && !lazyExportBindSource.includes("export-bar") && !lazyExportBindSource.includes("import(") && !lazyExportBindSource.includes("summary-export-bar"), "共享懒加载绑定丢掉了失败重试或失败不写替代摘要，或把导出模块拉进了共享绑定");
  expect(mainSource.includes("treeViewNeedsGltf") && mainSource.includes("createOnceLazyMount"), "方案几何摘要没有在需要 glTF 的视图按需加载");
  const networkFailedSource = readWorkbenchSrc("render-secondary-network.ts");
  const networkCardStart = secondarySource.indexOf("function networkLoaded");
  const networkCardEnd = secondarySource.indexOf("function networkFailed");
  const networkCardBody = networkCardStart === -1 || networkCardEnd === -1 ? "" : secondarySource.slice(networkCardStart, networkCardEnd);
  const networkFailedStart = networkFailedSource.indexOf("function networkFailed");
  const networkFailedBody = networkFailedStart === -1 ? "" : networkFailedSource.slice(networkFailedStart);
  expect(networkCardBody.includes('id: "conductance-network-export"') && !networkFailedBody.includes("conductance-network-export"), "导热网络解析失败仍挂了导出条，或成功卡片没有挂载点");
  const launchFailedSource = readWorkbenchSrc("render-secondary-launch.ts");
  const launchFailedStart = launchFailedSource.indexOf("function launchFailed");
  const launchFailedEnd = launchFailedSource.indexOf("function launchCard");
  const launchFailedBody = launchFailedStart === -1 || launchFailedEnd === -1 ? "" : launchFailedSource.slice(launchFailedStart, launchFailedEnd);
  const coverageFailedSource = readWorkbenchSrc("render-secondary-coverage.ts");
  const coverageFailedBody = coverageFailedSource.slice(coverageFailedSource.indexOf("function coverageFailed"), coverageFailedSource.indexOf("function coverageSummary"));
  const islFailedSource = readWorkbenchSrc("render-secondary-isl.ts");
  const islFailedStart = islFailedSource.indexOf("function islFailed");
  const islFailedEnd = islFailedSource.indexOf("function islSummary");
  const islFailedBody = islFailedStart === -1 || islFailedEnd === -1 ? "" : islFailedSource.slice(islFailedStart, islFailedEnd);
  const validationFailedSource = readWorkbenchSrc("render-secondary-validation.ts");
  const validationFailedBody = validationFailedSource.slice(validationFailedSource.indexOf("function validationFailed"), validationFailedSource.indexOf("function validationSummary"));
  const referenceFailedSource = readWorkbenchSrc("render-detail-chrome.ts");
  const referenceFailedStart = referenceFailedSource.indexOf("export function referenceFailed");
  const referenceFailedEnd = referenceFailedSource.indexOf("function modelRow");
  const referenceFailedBody = referenceFailedStart === -1 || referenceFailedEnd === -1 ? "" : referenceFailedSource.slice(referenceFailedStart, referenceFailedEnd);
  expect(renderSource.includes('id: "launch-export"') && !launchFailedBody.includes("launch-export"), "发射约束解析失败仍挂了导出条");
  expect(renderSource.includes('id: "coverage-export"') && !coverageFailedBody.includes("coverage-export"), "覆盖与重访解析失败仍挂了导出条");
  expect(renderSource.includes('id: "isl-export"') && !islFailedBody.includes("isl-export"), "星间视线解析失败仍挂了导出条");
  expect(renderSource.includes('id: "validation-export"') && !validationFailedBody.includes("validation-export"), "验证清单解析失败仍挂了导出条");
  expect(renderSource.includes('id: "reference-eclipse-export"') && !referenceFailedBody.includes("reference-eclipse-export"), "地影参考读取失败仍挂了导出条");
  const indexHtml = readFileSync(join(workbench, "index.html"), "utf8");
  const favicon = readFileSync(join(workbench, "public/favicon.svg"), "utf8");
  expect(indexHtml.includes('href="./favicon.svg"') && indexHtml.includes('type="image/svg+xml"'), "入口没有相对路径 SVG 图标");
  expect(!indexHtml.includes('href="/favicon') && !indexHtml.includes("href='/favicon"), "入口图标用了根路径");
  expect(favicon.includes("#1F3D5C") && favicon.includes("<svg"), "图标没有沿用锁定墨蓝");
  expect(cssSource.includes(":focus-visible") && cssSource.includes('aria-current="true"'), "焦点或当前项不可见");
  expect(cssSource.includes(".factor-filter-search:focus-visible") && cssSource.includes("--focus: #1F3D5C") && cssSource.includes("--focus: #8FA8C4"), "检索框焦点没有沿用锁定配色");
  expect(cssSource.includes(".tree-path button:focus-visible") && cssSource.includes(".tree-card:focus-visible") && cssSource.includes(".factor-filter-pill:focus-visible"), "路径、树卡或领域筛选没有 :focus-visible");
  expect(!loadSource.replaceAll("batch-compare.json", "").replaceAll("sweep-altitude.json", "").replaceAll("sweep-ltan.json", "").replaceAll("sweep-grid-altitude-ltan.json", "").includes("compare.json") && !mainSource.includes("compare.json"), "首屏仍读取 compare.json");
  expect(loadSource.includes("fixtures/compare.txt") && loadSource.includes("fixtures/scheme-a.json") && loadSource.includes("fixtures/scheme-b.json") && loadSource.includes("fixtures/imaging-access.json"), "首屏没有读取主对照、方案和成像过境原文");
  const renderCall = mainSource.indexOf("renderWorkbench(");
  const loadCall = mainSource.indexOf("loadFirstScreen(");
  const bindThree = mainSource.indexOf("bindThreeViewports(");
  const gltfImport = mainSource.indexOf('import("./gltf-view.ts")');
  const accessImport = mainSource.indexOf('import("./access-view.ts")');
  const referenceCall = mainSource.indexOf("loadReferenceEclipse(");
  expect(loadCall !== -1 && renderCall > loadCall, "绘制没有等首屏读取");
  expect(bindThree > renderCall && gltfImport !== -1 && accessImport !== -1, "三维没有在文字卡片绘制之后按需动态加载");
  expect(!mainSource.includes('from "./gltf-view.ts"') && !mainSource.includes('from "./access-view.ts"') && !mainSource.includes('from "three"'), "主入口仍静态依赖三维视口或 three");
  expect(mainSource.includes('import("./render-compare.ts")') && !mainSource.includes('from "./render-compare.ts"'), "方案对照没有按需动态加载，或主入口仍静态依赖对照渲染");
  const firstPaintRender = readFileSync(join(workbench, "src/render.ts"), "utf8");
  const firstPaintNodes = readFileSync(join(workbench, "src/render-nodes.ts"), "utf8");
  const branchRender = `${readFileSync(join(workbench, "src/render-branch.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-audit.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-detail.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-secondary.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-compare.ts"), "utf8")}`;
  const dispatchRender = `${firstPaintRender}\n${branchRender}`;
  expect(firstPaintRender.includes('import("./render-branch.ts")') && firstPaintRender.includes("lazyImport") && !firstPaintRender.includes('import { createWorkbenchBranch } from "./render-branch.ts"') && (firstPaintRender.includes('import type { AccessMount } from "./render-access.ts"') || firstPaintNodes.includes('import type { AccessMount } from "./render-access.ts"')) && !firstPaintRender.includes("renderAccessSection") && !firstPaintRender.includes("renderAccessError") && firstPaintRender.includes("ensureAccessViews") && firstPaintRender.includes("ensureBranch"), "非首屏装配或成像过境没有按需动态加载，或首屏渲染仍静态依赖 #access");
  expect(branchRender.includes('import("./render-access.ts")') && branchRender.includes("lazyImport") && !branchRender.includes('from "./render-access.ts"') && branchRender.includes("ACCESS_VIEWS_FAILED_TEXT"), "成像过境没有在非首屏装配里按需动态加载，或加载失败没有诚实降级");
  expect(dispatchRender.includes('import("./render-secondary.ts")') && !dispatchRender.includes('from "./render-secondary.ts"') && !firstPaintRender.includes('from "./parse-launch.ts"') && !firstPaintRender.includes('from "./parse-coverage.ts"') && !firstPaintRender.includes('from "./parse-isl.ts"') && !firstPaintRender.includes('from "./parse-validation.ts"'), "次级审计视图没有按需动态加载，或首屏渲染仍静态依赖发射、覆盖、星间视线或验证解析器");
  expect(dispatchRender.includes('import("./render-audit-views.ts")') && dispatchRender.includes("lazyImport") && !firstPaintRender.includes('from "./render-audit-views.ts"') && !branchRender.includes('from "./render-audit-views.ts"') && !firstPaintRender.includes("caseSection,") && !firstPaintRender.includes("factorSection,"), "工况与只改一项没有用字符串字面量按需动态加载，或首屏渲染仍静态依赖审计视图");
  expect(!mainSource.includes('from "./render-audit-views.ts"') && !mainSource.includes("caseSection") && !mainSource.includes("factorSection"), "主入口仍静态依赖工况或只改一项渲染");
  expect(dispatchRender.includes('import("./render-audit.ts")') && dispatchRender.includes("lazyImport") && !firstPaintRender.includes('from "./render-audit.ts"') && !branchRender.includes('from "./render-audit.ts"') && firstPaintRender.includes("ensureAuditRecords") && dispatchRender.includes("AUDIT_RECORDS_FAILED_TEXT"), "账本审计没有用字符串字面量按需动态加载，或首屏渲染仍静态依赖账本表辅助");
  expect(dispatchRender.includes('import("./render-detail-views.ts")') && dispatchRender.includes("lazyImport") && !firstPaintRender.includes('from "./render-detail-views.ts"') && !branchRender.includes('from "./render-detail-views.ts"') && !firstPaintRender.includes('from "./provenance.ts"') && !firstPaintRender.includes('from "./evidence.ts"') && firstPaintRender.includes("ensureDetailViews") && dispatchRender.includes("DETAIL_VIEWS_FAILED_TEXT"), "非首屏视图没有用字符串字面量按需动态加载，或首屏渲染仍静态依赖来源、证据或几何渲染");
  expect(!mainSource.includes('from "./render-audit.ts"') && mainSource.includes('import("./render-audit.ts")') && mainSource.includes("ensureAuditRecords") && mainSource.includes('tree === "records"'), "主入口仍静态依赖账本审计，或没有在账本与记录层按需加载");
  expect(accessSource.includes('import("./ui/access-export.ts")') && accessSource.includes("lazyImport") && !accessSource.includes('from "./ui/access-export.ts"') && accessSource.includes("过境摘要没有载入"), "过境摘要没有按需动态加载，或加载失败没有可读中文提示");
  expect(readFileSync(join(workbench, "src/render-audit-views.ts"), "utf8").includes('export { caseSection } from "./render-cases-view.ts"') && readFileSync(join(workbench, "src/render-audit-views.ts"), "utf8").includes('export { factorSection } from "./render-factors-view.ts"') && readFileSync(join(workbench, "src/render-cases-view.ts"), "utf8").includes("export function caseSection") && readFileSync(join(workbench, "src/render-factors-section.ts"), "utf8").includes("export function factorSection") && readFileSync(join(workbench, "src/render-factors-view.ts"), "utf8").includes('export { factorSection } from "./render-factors-section.ts"') && !readFileSync(join(workbench, "src/render-audit.ts"), "utf8").includes("export function caseSection") && !readFileSync(join(workbench, "src/render-audit.ts"), "utf8").includes("export function factorSection") && !firstPaintRender.includes('from "./render-cases-view.ts"') && !firstPaintRender.includes('from "./render-factors-view.ts"') && !firstPaintRender.includes('from "./render-audit-shared.ts"') && !mainSource.includes('from "./render-cases-view.ts"') && !mainSource.includes('from "./render-factors-view.ts"') && !mainSource.includes('from "./render-audit-shared.ts"'), "工况与只改一项没有拆到独立懒块，或共享审计辅助仍夹带这两张视图");
  expect(dispatchRender.includes("AUDIT_VIEWS_LOADING_TEXT") && dispatchRender.includes("AUDIT_VIEWS_FAILED_TEXT") && firstPaintRender.includes("ensureAuditViews") && readFileSync(join(workbench, "src/render-shell.ts"), "utf8").includes("重试"), "工况与只改一项加载中或失败没有诚实状态与重试入口");
  expect(!mainSource.includes('from "./parse-launch.ts"') && !mainSource.includes('from "./parse-coverage.ts"') && !mainSource.includes('from "./parse-isl.ts"') && !mainSource.includes('from "./parse-validation.ts"') && !mainSource.includes('from "./render-secondary.ts"'), "主入口仍静态依赖次级审计解析器或渲染");
  expect(secondarySource.includes('from "./parse-launch.ts"') && secondarySource.includes('from "./parse-coverage.ts"') && secondarySource.includes('from "./parse-isl.ts"') && secondarySource.includes('from "./parse-validation.ts"'), "次级审计懒块没有接上对应解析器");
  expect(dispatchRender.includes("SECONDARY_AUDIT_LOADING_TEXT") && dispatchRender.includes("SECONDARY_AUDIT_FAILED_TEXT") && readFileSync(join(workbench, "src/render-shell.ts"), "utf8").includes("重试") && mainSource.includes("void loadLaunchInto(view)"), "次级审计加载中或失败没有诚实状态与重试入口");
  expect(mainSource.includes("hashNeedsCompareLead") && mainSource.includes("compareLeadGate") && mainSource.includes("createLoadGate"), "方案对照按需加载没有用路由或加载代次保护");
  expect(mainSource.indexOf("const compareLeadGate = createLoadGate()") !== -1 && mainSource.indexOf("const compareLeadGate = createLoadGate()") < mainSource.indexOf("openDeferred(view, window.location.hash)"), "方案对照加载代次没有在首次深链接打开前就绪");
  expect(mainSource.includes("createLoadGate") && mainSource.includes("subscribeTreeView") && mainSource.includes("treeViewNeedsGltf") && mainSource.includes("treeViewNeedsAccess"), "三维按需加载没有用树视图或加载代次保护");
  expect(referenceCall > renderCall, "地影参考在首次绘制之前读取");
  expect(!mainSource.includes("loadAccess("), "成像 JSON 仍留到打开锚点才读");
  expect(cssSource.includes("button.ghost") && cssSource.includes("background: var(--bg)") && !cssSource.includes("background: #10171c"), "浅色视口或 ghost 按钮没有修好");
  expect(cssSource.includes("150ms linear") && cssSource.includes("prefers-reduced-motion"), "没有 150 ms 的可减弱颜色过渡");
  expect(renderSource.includes("lead-trades") && renderSource.includes('id: "compare"') && renderSource.includes("功率裕度") && renderSource.includes('text: "地影能量"') && renderSource.includes('text: "温度包络"'), "方案对照三张卡片不在");
  expect(renderSource.includes("复制 Markdown 简报") && renderSource.includes("下载 .md 文件") && renderSource.includes("formatCompareBrief") && renderSource.includes("已复制"), "方案对照没有 Markdown 简报复制或下载");
  expect(renderSource.includes("复制完整简报（Markdown）") && renderSource.includes("下载完整简报（.md）") && renderSource.includes("formatFullEngineeringBriefMarkdown") && renderSource.includes("FULL_BRIEF_FILENAME") && renderSource.includes("compare-copy-full-brief") && renderSource.includes("compare-download-full-brief"), "方案对照没有完整工程简报复制或下载");
  expect(renderSource.includes("复制多方案权衡表（Markdown）") && renderSource.includes("下载多方案 CSV") && renderSource.includes("formatBatchCompareMarkdown") && renderSource.includes("formatBatchCompareCsv") && renderSource.includes("BATCH_COMPARE_CSV_FILENAME"), "方案对照没有多方案权衡表复制或下载");
  expect(renderSource.includes("missing") && renderSource.includes("不排名") && renderSource.includes("batch-compare"), "多方案权衡表没有保持 missing 或中立说明");
  const batchCompareViewSource = readFileSync(join(workbench, "src/ui/batch-compare-view.ts"), "utf8");
  expect(batchCompareViewSource.includes("全部指标") && batchCompareViewSource.includes("核心指标") && renderSource.includes("batch-compare-column-view") && renderSource.includes("batchCompareColumnViewBar") && renderSource.includes('"aria-pressed"') && renderSource.includes("batch-compare-column-view-status") && renderSource.includes('"aria-live": "polite"'), "多方案权衡表没有列视图切换、按下状态或状态播报");
  expect(renderSource.includes("本列最小（中立数值极值，非优劣排名）") || (renderSource.includes("batchCompareExtremaTitle") && batchCompareViewSource.includes("本列最小（中立数值极值，非优劣排名）") && batchCompareViewSource.includes("本列最大（中立数值极值，非优劣排名）")), "多方案权衡表没有中立极值 title");
  expect(batchCompareViewSource.includes("batchCompareExtremaMarks") && batchCompareViewSource.includes("batchCompareColumnVisible") && batchCompareViewSource.includes("reconcileBatchCompareSortForColumnView") && !batchCompareViewSource.includes("document."), "列视图或极值纯逻辑没有独立模块");
  expect(cssSource.includes(".batch-compare-column-view") && cssSource.includes(".batch-compare-extrema") && cssSource.includes(".batch-compare-col-hidden") && cssSource.includes(".batch-compare-extrema-min") && cssSource.includes("@media print"), "列视图或中立极值没有样式、窄屏或打印规则");
  const compareLoadSource = readFileSync(join(workbench, "src/load-compare-fixture.ts"), "utf8");
  expect(compareLoadSource.includes("fixtures/batch-compare.json") && compareLoadSource.includes("loadBatchCompare"), "数据加载器没有读取预计算的多方案权衡夹具");
  expect(!loadSource.includes("fixtures/batch-compare.json") && !loadSource.includes("loadBatchCompare") && !loadSource.includes("parse-batch-compare") && !loadSource.includes("parse-sweep") && !loadSource.includes("parse-sweep-grid"), "首屏夹具读取仍拉入对照夹具或次级解析器");
  expect(mainSource.includes("loadBatchCompare") && mainSource.includes("fillBatchCompare"), "工作台没有在打开方案对照时读取多方案权衡夹具");
  const firstScreenLoader = loadSource.slice(loadSource.indexOf("export async function loadFirstScreen"), loadSource.indexOf("async function loadAccessText"));
  expect(!firstScreenLoader.includes("batch-compare.json"), "首屏读取了多方案权衡夹具");
  expect(auditSource.includes("factor-filter") && auditSource.includes("清空筛选") && auditSource.includes("factorHitCounter") && auditSource.includes("检索单因素"), "只改一项没有领域筛选、检索或命中计数");
  expect(auditSource.includes('event.key !== "Escape"') && auditSource.includes("factor-filter-search") && auditSource.includes("stopPropagation"), "因素检索框不能用 Escape 清空检索词");
  expect(auditSource.includes('event.key === "Enter"') && auditSource.includes("复制当前筛选摘要") && auditSource.includes("formatFactorFilterSummaryMarkdown") && auditSource.includes("replaceViewHash"), "因素检索不能用 Enter 聚焦首条命中，或没有筛选摘要复制与 hash 持久化");
  expect(auditSource.includes('"aria-live": "polite"') && auditSource.includes("已复制当前筛选摘要"), "因素筛选摘要复制状态没有对读屏可见");
  const factorsExportSource = readFileSync(join(workbench, "src/ui/factors-export.ts"), "utf8");
  expect(auditSource.includes("下载 Markdown") && auditSource.includes("下载 CSV") && auditSource.includes("formatFactorsExportMarkdown") && auditSource.includes("formatFactorsExportCsv") && auditSource.includes("downloadFixtureFile"), "只改一项没有当前筛选 Markdown 或 CSV 下载");
  expect(auditSource.includes('"aria-label": "下载当前筛选 Markdown 工程表"') && auditSource.includes('"aria-label": "下载当前筛选 CSV 工程表"') && auditSource.includes("已下载"), "因素工程表下载按钮没有可访问名称或下载反馈");
  expect(factorsExportSource.includes("formatFactorsExportMarkdown") && factorsExportSource.includes("formatFactorsExportCsv") && factorsExportSource.includes("csvField") && factorsExportSource.includes("SAT-REQ-007: not_satisfied") && !factorsExportSource.includes("document."), "因素工程表纯逻辑没有独立模块，或丢掉了诚实边界");
  expect(auditSource.includes('"aria-pressed"') && auditSource.includes("按领域筛选"), "领域筛选没有按下状态或名称");
  expect(renderSource.includes("复制 Markdown 简报") && renderSource.includes('role: "status"') && renderSource.includes('"aria-live": "polite"') && renderSource.includes('"aria-atomic": "true"'), "复制或导出状态没有对读屏可见");
  expect(renderSource.includes("复制多方案权衡表（Markdown）") && renderSource.includes("batch-compare-copy-markdown") && renderSource.includes('"aria-label": "下载多方案 CSV"'), "多方案权衡表导出按钮没有可访问名称");
  const viteSource = readFileSync(join(workbench, "vite.config.js"), "utf8");
  expect(viteSource.includes("three-vendor") && viteSource.includes("codeSplitting") && viteSource.includes("sourcemap: false"), "演示包没有把 three 拆成独立 chunk，或仍写出 sourcemap");
  expect(cssSource.includes(".factor-filter") && cssSource.includes(".compare-brief") && cssSource.includes("flex-wrap: wrap"), "简报按钮或因素筛选没有可换行样式");
  expect(cssSource.includes(".batch-compare-table") && cssSource.includes(".batch-compare-table .num { font-size: 13px; white-space: nowrap; }") && cssSource.includes("position: sticky") && cssSource.includes("--bg: #F4F5F7") && cssSource.includes("--accent: #1F3D5C") && cssSource.includes("--bg: #12141A") && cssSource.includes("--accent: #8FA8C4"), "多方案权衡表没有沿用锁定配色，或方案列不能固定、数值会折行");
  expect(renderSource.includes('h("span", {') && renderSource.includes('className: shown === "missing" ? "num mark-gap" : "num"'), "多方案权衡表没有把数值放进单元格内的 num 标记");
  expect(renderSource.includes("参数扫频预览（Go 预计算 · 方案 A）") && renderSource.includes("轨道高度 altitude_m") && renderSource.includes("升交点地方时 ltan_hours") && renderSource.includes("下载当前扫频 CSV") && renderSource.includes("formatSweepCsv") && renderSource.includes("sweepCsvFilename"), "方案对照没有参数扫频预览、参数切换或 CSV 下载");
  expect(renderSource.includes("missing") && renderSource.includes("不排名") && renderSource.includes("sweep-preview"), "扫频预览没有保持 missing 或中立说明");
  expect(renderSource.includes('"aria-pressed"') && renderSource.includes("sweep-param-altitude") && renderSource.includes("sweep-param-ltan") && renderSource.includes('"aria-label": "下载当前扫频 CSV"'), "扫频参数切换没有按下状态，或下载按钮没有可访问名称");
  expect(renderSource.includes('role: "status"') && renderSource.includes('"aria-live": "polite"') && renderSource.includes("sweep-download-csv"), "扫频 CSV 下载状态没有对读屏可见");
  expect(compareLoadSource.includes("fixtures/sweep-altitude.json") && compareLoadSource.includes("fixtures/sweep-ltan.json") && compareLoadSource.includes("loadSweepReports"), "数据加载器没有读取预计算的扫频夹具");
  expect(mainSource.includes("loadSweepReports") && mainSource.includes("fillSweep"), "工作台没有在打开方案对照时读取扫频夹具");
  expect(!firstScreenLoader.includes("sweep-altitude.json") && !firstScreenLoader.includes("sweep-ltan.json") && !firstScreenLoader.includes("sweep-grid-altitude-ltan.json"), "首屏读取了扫频夹具");
  expect(compareLoadSource.includes("fixtures/sweep-grid-altitude-ltan.json") && compareLoadSource.includes("loadSweepGrid"), "数据加载器没有读取预计算的二维网格夹具");
  expect(mainSource.includes("loadSweepGrid") && mainSource.includes("fillSweepGrid"), "工作台没有在打开方案对照时读取二维网格夹具");
  expect(renderSource.includes("二维权衡矩阵（Go 预计算 · 方案 A）") && renderSource.includes("复制 CSV") && renderSource.includes("下载 CSV") && renderSource.includes("formatSweepGridCsv") && renderSource.includes("SWEEP_GRID_CSV_FILENAME") && renderSource.includes("复制当前矩阵 Markdown") && renderSource.includes("formatSweepGridCopyMarkdown"), "方案对照没有二维权衡矩阵、指标切换、Markdown 或 CSV 复制下载");
  expect(renderSource.includes("sweep-grid-copy-csv") && renderSource.includes("sweep-grid-download-csv") && renderSource.includes("sweep-grid-copy-markdown") && renderSource.includes('"aria-label": "复制二维权衡矩阵 CSV"') && renderSource.includes('"aria-label": "下载二维权衡矩阵 CSV"') && renderSource.includes('"aria-label": "复制当前矩阵 Markdown"'), "二维权衡矩阵导出按钮没有可访问名称");
  expect(renderSource.includes("illumination_sunlit_fraction") && renderSource.includes("eclipse_duration_s") && renderSource.includes("power_margin_w") && renderSource.includes("body_temperature_envelope_low_k") && renderSource.includes("array_temperature_envelope_low_k"), "二维权衡矩阵没有列出要求的五项指标");
  expect(renderSource.includes("基础方案源 SHA-256") && renderSource.includes("SAT-REQ-007: not_satisfied") && renderSource.includes("Stage F: not_met"), "二维权衡矩阵没有写下源哈希或阶段边界");
  expect(cssSource.includes(".sweep-grid-table") && cssSource.includes(".sweep-grid-toggle button:focus-visible") && cssSource.includes(".sweep-grid-heat") && cssSource.includes("--sweep-grid-t") && cssSource.includes(".sweep-grid-detail") && cssSource.includes(".sweep-grid-cross-row") && cssSource.includes(".sweep-grid-cross-col") && cssSource.includes(".sweep-grid-cross-header") && cssSource.includes("@media print"), "二维权衡矩阵没有沿用锁定配色、焦点、色阶、十字引导或打印样式");
  expect(renderSource.includes("sweep-grid-detail") && renderSource.includes('"aria-live": "polite"') && renderSource.includes("最小") && renderSource.includes("最大") && renderSource.includes("ArrowLeft") && renderSource.includes("formatSweepGridSelectedCellDetail") && renderSource.includes("sweepGridCrosshairKind") && renderSource.includes("sweepGridHeaderCrosshair"), "二维权衡矩阵没有详情条、中立极值标注、十字引导或键盘选格");
  const sweepGridMarkdownSource = readFileSync(join(workbench, "src/ui/sweep-grid-markdown.ts"), "utf8");
  expect(sweepGridMarkdownSource.includes("formatSweepGridCopyMarkdown") && sweepGridMarkdownSource.includes("formatSweepGridSelectedCellDetail") && sweepGridMarkdownSource.includes("格子 − 基线") && sweepGridMarkdownSource.includes("缺失") && !sweepGridMarkdownSource.includes("document."), "二维网格 Markdown 纯逻辑没有独立模块，或缺失值没有保持缺失");
  expect(cssSource.includes(".sweep-preview-table") && cssSource.includes(".sweep-toggle button:focus-visible") && cssSource.includes("--bg: #F4F5F7") && cssSource.includes("--accent: #1F3D5C") && cssSource.includes("--bg: #12141A") && cssSource.includes("--accent: #8FA8C4"), "扫频预览没有沿用锁定配色或焦点样式");
  const sweepTrendSource = `${readFileSync(join(workbench, "src/ui/sweep-trend-chart.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/sweep-trend-chart-model.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/sweep-trend-chart-model-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/sweep-trend-chart-axes.ts"), "utf8")}`;
  expect(renderSource.includes("renderSweepTrendCharts") && renderSource.includes("sweep-trend-host") && sweepTrendSource.includes("buildSweepTrendChartModel") && sweepTrendSource.includes("renderSweepTrendSvg"), "扫频预览没有接入纯 SVG 趋势图");
  expect(sweepTrendSource.includes("missing") && sweepTrendSource.includes("role=\"img\"") && sweepTrendSource.includes("aria-label") && !sweepTrendSource.includes("echarts") && !sweepTrendSource.includes("chart.js"), "趋势图没有保持 missing 断线、无障碍属性，或引入了图表库");
  expect(cssSource.includes(".sweep-trend-svg") && cssSource.includes("width: 100%") && cssSource.includes(".sweep-trend-series-dash") && cssSource.includes("@media print"), "趋势图没有自适应 SVG 宽度、虚线温度高值或打印样式");
  expect(renderSource.includes("复制当前扫频 Markdown") && renderSource.includes("sweep-copy-markdown") && renderSource.includes("formatSweepFocusMarkdown") && renderSource.includes("sweep-preview-detail") && renderSource.includes("formatSweepPointDetail") && renderSource.includes("moveSweepPointSelection") && renderSource.includes("ArrowLeft") && renderSource.includes("重置选中"), "扫频预览没有逐点聚焦、详情条或 Markdown 复制");
  expect(renderSource.includes('"aria-label": "复制当前扫频 Markdown"') && renderSource.includes("已复制当前扫频 Markdown") && renderSource.includes('"aria-live": "polite"'), "扫频 Markdown 复制状态没有对读屏可见");
  expect(cssSource.includes(".sweep-preview-detail") && cssSource.includes(".sweep-trend-guide") && cssSource.includes(".sweep-preview-row-selected") && cssSource.includes(".sweep-trend-dot-ring"), "扫频逐点聚焦没有沿用锁定配色、辅助线或行高亮");
  const sweepFocusSource = readFileSync(join(workbench, "src/ui/sweep-point-focus.ts"), "utf8");
  expect(sweepFocusSource.includes("formatSweepPointDetail") && sweepFocusSource.includes("moveSweepPointSelection") && sweepFocusSource.includes("formatSweepFocusMarkdown") && !sweepFocusSource.includes("document.") && sweepFocusSource.includes("缺失"), "扫频逐点聚焦纯逻辑没有独立模块，或详情没有把 missing 显示为缺失");
  const publishedSource = readFileSync(join(workbench, "src/compare-published.ts"), "utf8");
  expect(renderSource.includes("关键差值") && renderSource.includes("COMPARE_BRIEF_KEY_NAMES") && renderSource.includes("publishedScanDirection") && publishedSource.includes("illumination_sunlit_fraction") && publishedSource.includes("eclipse_duration_s") && publishedSource.includes("array_generation_w"), "方案对照没有列出已发表关键差值");
  const compareDeltaMarkdownSource = readFileSync(join(workbench, "src/ui/compare-delta-markdown.ts"), "utf8");
  const compareCopyFeedbackSource = readFileSync(join(workbench, "src/ui/compare-copy-feedback.ts"), "utf8");
  expect(renderSource.includes("复制差值摘要（Markdown）") && renderSource.includes("formatCompareDeltaMarkdown") && renderSource.includes("compare-copy-delta-markdown") && renderSource.includes("已复制差值摘要 Markdown"), "方案对照没有关键差值摘要复制按钮");
  expect(renderSource.includes("bindCompareCopyFeedback") && renderSource.includes('"aria-live": "polite"') && compareCopyFeedbackSource.includes("copyText") && compareCopyFeedbackSource.includes("scheduleCopyStatusReset") && !compareCopyFeedbackSource.includes("document."), "对照懒块没有收口复制反馈助手，或复制状态没有对读屏可见");
  expect(compareDeltaMarkdownSource.includes("formatCompareDeltaMarkdown") && compareDeltaMarkdownSource.includes("missing") && compareDeltaMarkdownSource.includes("不是科学验收") && compareDeltaMarkdownSource.includes("identityPrefix") && !compareDeltaMarkdownSource.includes("document."), "关键差值摘要纯逻辑没有独立模块，或缺失值没有保持 missing");
  expect(auditSource.includes('className: "card card-span-6", attrs: { id: "factors" }') && auditSource.includes('className: "card card-span-6", attrs: { id: "cases" }'), "只改一项或工况没有铺满对照层，窄列会挤破长标识符");
  expect(!auditSource.includes('className: "card card-span-4", attrs: { id: "factors" }') && !auditSource.includes('className: "card card-span-2", attrs: { id: "cases" }'), "只改一项或工况仍停在四列加两列的窄排布");
  expect(cssSource.includes(".case-factor-table { width: max-content; min-width: 100%; table-layout: auto; }") && cssSource.includes("white-space: nowrap") && !cssSource.includes(".case-factor-table th, .case-factor-table td { overflow-wrap: anywhere; }"), "工况因素表仍会把长标识符从中间折断");
  expect(cssSource.includes(".factor-panel p { overflow-wrap: break-word; }") && !cssSource.includes(".factor-panel p { overflow-wrap: anywhere; }"), "因素或工况说明仍用 anywhere 折断标识符");
  const accessViewSource = `${readFileSync(join(workbench, "src/access-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/access-view-math.ts"), "utf8")}\n${readFileSync(join(workbench, "src/access-view-math-geom.ts"), "utf8")}\n${readFileSync(join(workbench, "src/access-view-math-place.ts"), "utf8")}\n${readFileSync(join(workbench, "src/access-view-scene.ts"), "utf8")}\n${readFileSync(join(workbench, "src/access-view-playback.ts"), "utf8")}\n${readFileSync(join(workbench, "src/access-view-keys.ts"), "utf8")}`;
  const gltfViewSource = `${readFileSync(join(workbench, "src/gltf-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/gltf-view-mount-load.ts"), "utf8")}\n${readFileSync(join(workbench, "src/gltf-view-mount-lifecycle.ts"), "utf8")}\n${readFileSync(join(workbench, "src/gltf-view-scene.ts"), "utf8")}\n${readFileSync(join(workbench, "src/gltf-view-status.ts"), "utf8")}\n${readFileSync(join(workbench, "src/gltf-view-highlight.ts"), "utf8")}\n${readFileSync(join(workbench, "src/gltf-view-keys.ts"), "utf8")}`;
  const loadGltfSource = readFileSync(join(workbench, "src/load-gltf.ts"), "utf8");
  const shortcutsSource = `${readFileSync(join(workbench, "src/ui/shortcut-help.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/shortcut-help-bindings.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/shortcut-help-focus.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/shortcut-keys.ts"), "utf8")}`;
  const compareFocusSource = readFileSync(join(workbench, "src/ui/compare-focus.ts"), "utf8");
  expect(accessViewSource.includes('from "./load-gltf.ts"') && gltfViewSource.includes('from "./load-gltf.ts"') && loadGltfSource.includes("export function loadGltf") && !accessViewSource.includes("function loadGltf") && !gltfViewSource.includes("function loadGltf"), "glTF 加载没有收成一份共享助手");
  const webglGuardSource = readFileSync(join(workbench, "src/webgl-guard.ts"), "utf8");
  const viewportLoadSource = readFileSync(join(workbench, "src/viewport-load.ts"), "utf8");
  expect(webglGuardSource.includes("webglcontextlost") && webglGuardSource.includes("preventDefault") && webglGuardSource.includes("webglcontextrestored") && webglGuardSource.includes("probeWebGL"), "WebGL 守卫没有探测上下文或没有处理丢失与恢复");
  expect(gltfViewSource.includes("probeWebGL") && accessViewSource.includes("probeWebGL") && gltfViewSource.includes("bindWebGLContext") && accessViewSource.includes("bindWebGLContext"), "三维视口没有统一探测 WebGL 或绑定上下文事件");
  expect(viewportLoadSource.includes("当前环境无法创建 WebGL 渲染上下文") && viewportLoadSource.includes("已保留文字、表格与 SVG 视图可供查阅") && viewportLoadSource.includes("正在加载三维视口"), "视口降级没有中文只读说明");
  expect(cssSource.includes(".viewport-fallback") && cssSource.includes("background: var(--bg)"), "视口降级没有沿用锁定底色");
  expect(loadGltfSource.includes("event.lengthComputable") && accessViewSource.includes("byteMeter") && gltfViewSource.includes("byteMeter"), "共享 glTF 加载丢掉了诚实字节进度");
  expect(shortcutsSource.includes("if (closing)") && shortcutsSource.includes("finishClose(closeToken)"), "快捷键表关闭过渡期间 Escape 仍会空操作");
  expect(shortcutsSource.includes("播放或暂停成像过境") && shortcutsSource.includes("按已发表样本前后各走一步") && shortcutsSource.includes("重置默认视角"), "快捷键表没有登记成像过境的播放、样本步进或视口重置");
  expect(accessViewSource.includes("shouldResetViewportOnKey") && gltfViewSource.includes("shouldResetViewportOnKey") && accessViewSource.includes("setViewportResetAvailable") && gltfViewSource.includes("setViewportResetAvailable"), "三维视口没有接上 R 重置或 WebGL 降级收起重置控件");
  expect(cssSource.includes(".viewport:focus-visible") && cssSource.includes(".viewport-reset:focus-visible") && cssSource.includes(".access-camera button:focus-visible"), "三维视口或重置按钮没有可见键盘焦点样式");
  expect(shortcutsSource.includes('aria-haspopup": "dialog"') && shortcutsSource.includes('aria-modal": "true"') && shortcutsSource.includes("restoreTriggerFocus"), "快捷键帮助没有对话框语义或关闭后归还焦点");
  expect(renderSource.includes("mountShortcutHelp") && renderSource.includes('import("./ui/shortcut-help.ts")') && renderSource.includes("createShortcutHelpTrigger") && renderSource.includes("shortcutTrigger") && renderSource.includes("batchCompareFocusHost"), "顶栏没有快捷键入口，或对照表没有维度聚焦");
  expect(compareFocusSource.includes("轨道与地影") && compareFocusSource.includes("能源与功率") && compareFocusSource.includes("热控包络") && compareFocusSource.includes("compareMetricVisible"), "对照维度聚焦纯函数或按钮文案不在");
  expect(cssSource.includes(".compare-focus") && cssSource.includes(".compare-metric-dimmed") && cssSource.includes(".shortcut-help-trigger"), "对照聚焦或快捷键入口没有样式");
  const metricCopySource = readFileSync(join(workbench, "src/ui/metric-copy.ts"), "utf8");
  const tableScrollSource = readFileSync(join(workbench, "src/ui/table-scroll.ts"), "utf8");
  expect(renderSource.includes("formatCompareMetricCopyFromParsed") && renderSource.includes("metricCopyButton") && renderSource.includes("已复制") && renderSource.includes('"aria-label": `复制${label}`'), "方案对照没有单条指标复制按钮");
  expect(renderSource.includes("metric-copy-status") && renderSource.includes('"aria-live": "polite"') && metricCopySource.includes("simulated / unverified"), "单条复制状态没有对读屏可见，或摘要没有诚实边界");
  expect(metricCopySource.includes("formatCompareMetricCopyLine") && metricCopySource.includes("missing") && !metricCopySource.includes("go run"), "单条复制格式化没有保持 missing，或调用了 sat");
  expect(renderSource.includes("tableScroll(") && auditSource.includes("tableScroll(") && tableScrollSource.includes('role: "region"') && tableScrollSource.includes('tabindex: "0"') && tableScrollSource.includes('"aria-label"'), "多列表格没有套上无障碍横向滚动容器");
  expect(tableScrollSource.includes("多方案权衡表") || renderSource.includes("多方案权衡表，可横向滚动"), "多方案权衡表滚动容器没有中文名称");
  expect(renderSource.includes("参数扫频表，可横向滚动") && auditSource.includes("工况因素表，可横向滚动") && renderSource.includes("证据表，可横向滚动"), "扫频、因素或证据表滚动容器没有中文名称");
  expect(cssSource.includes(".sheet-scroll thead th") && cssSource.includes("position: sticky") && cssSource.includes("top: 0") && cssSource.includes(".sheet-scroll:focus-visible") && cssSource.includes("isolation: isolate"), "表头没有在滚动容器内粘性固定，或滚动区域焦点环被挡住");
  expect(cssSource.includes(".compare-focus button[aria-pressed=\"true\"]"), "对照维度聚焦的选中按钮没有可见底色");
  expect(cssSource.includes("button.ghost[aria-pressed=\"true\"]"), "深色切换的按下态被 ghost 透明底盖住");
  expect(cssSource.includes("@media print") && cssSource.includes(".sheet-scroll thead th") && cssSource.includes("max-height: none !important"), "打印样式没有展开表格滚动容器");
  expect(cssSource.includes(".metric-copy") && cssSource.includes("--bg: #F4F5F7") && cssSource.includes("--accent: #1F3D5C") && cssSource.includes("--bg: #12141A") && cssSource.includes("--accent: #8FA8C4"), "单条复制按钮没有沿用锁定配色");
  expect(readFileSync(join(repo, "docs/CAPABILITIES.md"), "utf8").endsWith("\n"), "CAPABILITIES.md 末尾没有换行");
  const rootStart = renderSource.indexOf("const rootCards = [");
  const rootEnd = renderSource.indexOf("const views", rootStart);
  const rootBlock = rootStart === -1 || rootEnd === -1 ? "" : renderSource.slice(rootStart, rootEnd);
  const imagingAt = rootBlock.indexOf('"区域成像"');
  const compareAt = rootBlock.indexOf('"方案对照"');
  const basisAt = rootBlock.indexOf('"依据"');
  const geometryAt = rootBlock.indexOf('"方案几何"');
  expect(imagingAt !== -1 && compareAt > imagingAt && basisAt > compareAt && geometryAt > basisAt, "第一屏不是四张根卡，或区域成像没有排在前面");
  expect(treeViewFromHash("") === "root" && treeViewFromHash("#compare") === "compare", "#compare 没有把树展到方案对照");
  expect(treeViewFromHash("#factors?q=高度") === "compare" && treeViewFromHash("#compare?focus=thermal") === "compare", "带查询参数的 #factors 或 #compare 没有把树展到方案对照");
  expect(treeViewFromHash("#access") === "playback" && treeParent("playback") === "imaging", "#access 没有进到过境的五拍");
  expect(treeViewFromHash("#access-region") === "imaging" && treeViewFromHash("#access-pass") === "imaging" && treeViewFromHash("#access-bus") === "imaging", "区域、过境或这趟母线没有展到区域成像");
  expect(treeViewFromHash("#provenance") === "basis" && treeViewFromHash("#evidence") === "basis", "来源或证据没有展到依据");
  expect(treeViewFromHash("#validation") === "validation" && treeParent("validation") === "basis" && treeHash("validation") === "#validation", "#validation 没有进到依据下的验证清单");
  expect(treeCrumbs("validation").map((crumb) => crumb.label).join(" / ") === "工作台 / 依据 / 验证清单", "验证清单的路径不是依据下的验证清单");
  expect(
    renderSource.includes('"data-fold": "evidence"') &&
      renderSource.includes('"data-fold": "provenance"') &&
      renderSource.includes('id !== "evidence"') &&
      renderSource.includes('id !== "provenance"'),
    "#evidence 或 #provenance 没有自动展开对应折页",
  );
  expect(treeViewFromHash("#launch") === "launch" && treeParent("launch") === "compare" && treeHash("launch") === "#launch", "#launch 没有进到方案对照下的发射约束");
  expect(treeViewFromHash("#coverage") === "coverage" && treeParent("coverage") === "imaging" && treeHash("coverage") === "#coverage", "#coverage 没有进到区域成像下的覆盖与重访");
  expect(treeViewFromHash("#conductance-network") === "conductance-network" && treeParent("conductance-network") === "compare" && treeHash("conductance-network") === "#conductance-network", "#conductance-network 没有进到方案对照下的导热网络");
  expect(treeViewFromHash("#isl") === "isl" && treeParent("isl") === "compare" && treeHash("isl") === "#isl", "#isl 没有进到方案对照下的星间视线");
  expect(treeCrumbs("isl").map((crumb) => crumb.label).join(" / ") === "工作台 / 方案对照 / 星间视线", "星间视线的路径不是方案对照下的星间视线");
  expect(!rootBlock.includes("发射约束") && !rootBlock.includes("覆盖与重访") && !rootBlock.includes("导热网络") && !rootBlock.includes("星间视线") && !rootBlock.includes("验证清单"), "发射约束、覆盖、导热网络、星间视线或验证清单被放进了四张根卡");
  expect(renderSource.includes('event.key === "Escape"') && renderSource.includes('event.key === "Enter"') && renderSource.includes('event.key === " "'), "树不能用回车、空格或 Escape 操作");
  expect(cssSource.includes("--bg: #F4F5F7") && cssSource.includes("--accent: #1F3D5C") && cssSource.includes("--bg: #12141A") && cssSource.includes("--accent: #8FA8C4"), "浅色或深色令牌不在");
  expect(!/#1a73e8|#4285f4|#10171c|#86b8f4|#f4efe6|#0f6e62/i.test(cssSource), "样式仍用旧石墨、暖纸或谷歌品牌蓝");
  const design = readFileSync(join(repo, "DESIGN.md"), "utf8");
  expect(design.includes("#F4F5F7") && design.includes("#1F3D5C") && design.includes("#12141A") && design.includes("#8FA8C4") && design.includes("Noto Sans SC") && design.includes("8 px") && design.includes("36 px"), "DESIGN.md 没有写上新令牌、字体或尺寸");
  expect(cssSource.includes("Noto Sans SC") && cssSource.includes("IBM Plex Mono") && cssSource.includes("tabular-nums") && cssSource.includes("/fonts/noto-sans-sc-400.woff2") && cssSource.includes("/fonts/ibm-plex-mono-400.woff2"), "正文字体或等宽数字没有自托管");
  expect(!cssSource.includes("fonts.googleapis.com") && !cssSource.includes("fonts.gstatic.com"), "运行时还在请求外部字体");
  expect(cssSource.includes("min-height: 36px") && cssSource.includes(".segmented") && cssSource.includes("border-radius: 8px") && cssSource.includes("border-radius: 4px") && cssSource.includes("border-radius: 6px"), "按钮高度、分段控件或圆角不在");
  expect(cssSource.includes("150ms ease-out") && cssSource.includes("120ms ease-in") && cssSource.includes("translateY(8px)") && cssSource.includes("animation-duration: 0s"), "树的进入、离开或减弱动态效果不在");
  expect(cssSource.includes(".boot-progress") && cssSource.includes("transition-duration: 0s !important") && !cssSource.includes("transition-duration: 150ms !important"), "首屏进度不在，或减弱动态效果被本地覆盖");
  expect(loadSource.includes("FIRST_PAINT_STEPS") && loadSource.includes("onStep?.(done, FIRST_PAINT_STEPS)") && !loadSource.includes("setInterval"), "首屏进度不是按已完成份数回报");
  expect(cssSource.includes("button:active") && cssSource.includes('aria-disabled="true"') && cssSource.includes(".mark-gap") && cssSource.includes(".state-shell") && cssSource.includes(".reading-honesty"), "按下、不可用、缺失或加载状态没有写成同一套");
  expect(renderSource.includes('className: "tree-kicker"') && renderSource.includes('text: "打开"') && renderSource.includes("reading-row") && renderSource.includes("function validationReadingRow") && !renderSource.includes("inventory-table"), "树的打开提示不在，或验证清单仍是十列宽表");
  expect(renderSource.includes('"正在读取"') && renderSource.includes('"读取失败"') && renderSource.includes('"待读取"') && renderSource.includes("夹具还没载入，导出不会写出替代内容。"), "加载、失败或未载入导出没有写明状态");
  expect(renderSource.includes('text: "区域"') && renderSource.includes('text: "过境"') && renderSource.includes('text: "这趟母线"'), "第一行任务标题不在");
  expect(renderSource.includes('id: "access-region"') && renderSource.includes('id: "access-pass"') && renderSource.includes('id: "access-bus"'), "任务卡片锚点不在");
  expect(renderSource.includes("夹具没有地名") && renderSource.includes("不是实时预报") && renderSource.includes("not_orbit_average_ledger"), "任务卡片没有写明已发表访问和账本边界");
  const passStart = renderSource.indexOf("function passCard");
  const passEnd = renderSource.indexOf("function busCard");
  expect(passStart !== -1 && passEnd > passStart, "过境卡片不在");
  const passBody = renderSource.slice(passStart, passEnd);
  const foldAt = passBody.indexOf('text: "合同字段"');
  expect(foldAt !== -1, "过境没有合同字段详情");
  const passMain = passBody.slice(0, foldAt);
  expect(passMain.includes('scanFact("判定"') && passMain.includes('scanFact("几何可达"') && passMain.includes('scanFact("光照差"'), "过境主标签不是中文");
  expect(!passMain.includes('"verdict"') && !passMain.includes('"geometry_reachable"') && !passMain.includes('"lighting_poor"'), "过境主路径仍用英文合同字段当标签");
  const passFold = passBody.slice(foldAt);
  expect(passFold.includes('"verdict"') && passFold.includes('"geometry_reachable"') && passFold.includes('"lighting_poor"'), "合同键名没有留在详情里");
  expect(renderSource.includes('href: "#access"') && renderSource.includes('text: "五拍播放"'), "五拍播放不再打开成像过境");
  expect(renderSource.includes('text: "证据表"') && renderSource.includes('text: "已登记来源"'), "来源或证据长表没有折起");
  expect(renderSource.includes('id: "provenance"') && renderSource.includes('id: "evidence"'), "来源或证据锚点不在");
  const leadRuleStart = cssSource.indexOf(".lead-trades {");
  const leadRuleEnd = cssSource.indexOf("}", leadRuleStart);
  const leadRule = leadRuleStart === -1 || leadRuleEnd === -1 ? "" : cssSource.slice(leadRuleStart, leadRuleEnd);
  expect(leadRule.includes("align-items: start") && !leadRule.includes("stretch"), "方案对照仍被拉成等高空档");
  expect(leadRule.includes("grid-column: 1 / -1"), "区域成像三张卡片没有铺满树网格，窄列会把字竖着折");
  expect(accessSource.includes('id: "access"') && renderSource.includes('id: "compare"'), "#access 或 #compare 不在");
  expect(
    accessSource.includes("仅在「放大」拍显示示意地面格网") &&
      accessSource.includes("simulated") &&
      accessSource.includes("不是谷歌地球") &&
      accessSource.includes("不是地固坐标") &&
      accessSource.includes("没有历元") &&
      accessSource.includes("不标地名") &&
      accessSource.includes("不是温度"),
    "过境说明没有与视口一致，或丢掉了诚实说明",
  );
  expect(renderSource.includes('text: "只改一项"') && renderSource.includes('text: "来源"'), "中文名称没有改过来");
  expect(!renderSource.includes('text: "单因素夹具"') && !renderSource.includes('text: "追溯"') && !renderSource.includes('text: "地影焦耳"'), "旧区块标题还在");
}
