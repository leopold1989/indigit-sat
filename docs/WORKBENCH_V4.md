# 工作台实现说明（V4 懒加载拆分）

本文描述 `workbench/` 第一切片的**源码模块布局**、Vite 懒加载 chunk 命名约定、演示包体积预算，以及与 `cmd/sat/repo_guards_test.go`、`cmd/sat/repo_test_guards_test.go` 对齐的防漂移门禁。信息架构与诚实话语仍见 [WORKBENCH.md](WORKBENCH.md)；本文不重复界面分区，也不改写科学边界。

科学状态保持 **unverified**；光照、地影、功率裕度、温度与 glTF 仍标记 **simulated**。浏览器不求解；导出只转写已加载夹具原文。

## 首屏与主入口

- 首屏树、顶栏与主对照壳：`render.ts`、`render-view.ts`、`render-tree.ts`、`render-header.ts`、`render-types.ts`、`render-nodes.ts`。
- 主入口装配：`main.ts`、`main-exports.ts`、`main-secondary-loaders.ts`、`main-three-viewports.ts`、`main-view-state.ts`。
- 非首屏挂载与分发：`render-branch.ts` 与 `render-branch-audit.ts`、`render-branch-detail.ts`、`render-branch-secondary.ts`、`render-branch-compare.ts`、`render-branch-shared.ts`、`render-branch-types.ts`。

首屏与 `dist/index.html` **不得**静态 `import` Three.js vendor、`render-compare-*`、次级审计懒块、`render-detail-views-*`、`render-access-*` 或导出解析模块。`npm run check-demo-bundle` 在 `npm run build:demo` 之后断言上述约束与体积预算。

## 次级审计与详情视图（第五十二轮阶段一）

运行时 chunk 前缀仍是 `render-secondary-*` 与 `render-detail-views-*`。源码装配：

| 模块 | 职责 |
|---|---|
| `render-secondary.ts` | 次级审计懒块门面，再导出五张视图 |
| `render-secondary-launch.ts` | `#launch` |
| `render-secondary-coverage.ts` | `#coverage` |
| `render-secondary-isl.ts` | `#isl` |
| `render-secondary-validation.ts` | `#validation` |
| `render-secondary-network.ts` | `#conductance-network` |
| `render-secondary-shared.ts` | 已发表量排版助手 |
| `render-detail-views.ts` | 详情懒块门面与 `buildDetailViews` |
| `render-detail-geometry.ts` | `#geometry` 视口 |
| `render-detail-basis.ts` | `#evidence` 与 `#provenance` |
| `render-detail-schemes.ts` | `#schemes` 冻结方案卡 |
| `render-detail-chrome.ts` | 工作区、模型层级、注释与地影参考 |
| `render-detail-imaging.ts` | 区域、过境与这趟母线任务卡 |

防漂移：`cmd/sat/repo_round_splits_test.go` 的 `TestRound52StageSplitSourcesPresent` 要求上表每个文件不超过 **360 行**。调用方仍动态导入门面文件。

## `#compare` 对照懒块（第五十一轮阶段一）

运行时 chunk 前缀 `render-compare-*`。源码装配：

| 模块 | 职责 |
|---|---|
| `render-compare.ts` | 懒块门面与扫频子模块再导出 |
| `render-compare-lead.ts` | 主卡与简报相关挂载 |
| `render-compare-input-diff.ts` | 方案 A/B 输入参数差异表 |
| `render-compare-scan.ts` | 扫频入口扫描与状态 |
| `render-compare-batch.ts` | 四方案表与成对差值编排 |
| `render-compare-batch-table.ts` | 四方案权衡表 DOM |
| `render-compare-batch-pair.ts` | 预设成对差值表 |
| `render-compare-batch-logic.ts` | 列聚焦与中立极值辅助 |
| `render-compare-sweep.ts` / `render-compare-sweep-grid.ts` / `render-compare-shared.ts` | 一维扫频、二维网格与共享类型 |

防漂移：`cmd/sat/repo_round_splits_test.go` 的 `TestRound51StageSplitSourcesPresent` 要求上表所列 `render-compare*.ts`（含门面文件）每个不超过 **400 行**。

## 导出解析（第五十一轮阶段二）

`#validation` 与 `#isl` 视图的 Markdown/CSV 摘要：

| 模块 | 职责 |
|---|---|
| `ui/validation-export-parse.ts` | 从已加载验证清单夹具解析摘要字段 |
| `ui/validation-export.ts` | 复制/下载装配与诚实边界脚注 |
| `ui/isl-export-parse.ts` | 从已加载星间视线夹具解析摘要字段 |
| `ui/isl-export.ts` | 复制/下载装配 |

按钮条由 `validation-export-bar.ts` / `isl-export-bar.ts` 在对应树节点按需动态加载；主入口不静态引用解析模块。

防漂移：同一测试要求 `validation-export*.ts` 与 `isl-export*.ts` 每个不超过 **360 行**。

第五十轮已拆分的 `#conductance-network` 解析仍在 `ui/conductance-network-export-parse.ts`（≤ 450 行，见 `TestRound50StageSplitSourcesPresent`）。

## 扫频趋势与过境导出（第五十二轮阶段二）

`#compare` 一维扫频趋势图与 `#access` 过境 Markdown/CSV 摘要：

| 模块 | 职责 |
|---|---|
| `ui/sweep-trend-chart-model.ts` | 从已加载扫频夹具构建纯数据列、坐标刻度与点位索引 |
| `ui/sweep-trend-chart.ts` | SVG 趋势图装配、焦点与详情条联动 |
| `ui/access-export-parse.ts` | 从已加载过境夹具解析摘要字段 |
| `ui/access-export.ts` | 复制/下载装配与诚实边界脚注 |

防漂移：`TestRound52StageSplitSourcesPresent` 要求上表每个文件不超过 **360 行**。`sweep-trend-chart.ts` 由 `render-compare-sweep.ts` 按需引用；`access-export-*` 仍在过境懒块内动态加载，不进首屏。

## 几何 / 覆盖 / 工况导出解析（第五十四轮阶段二）

`#geometry`、`#coverage` 与 `#cases` 视图的 Markdown/CSV 摘要：

| 模块 | 职责 |
|---|---|
| `ui/geometry-export-parse.ts` | 侧身份、已发表值与几何 CSV 行 |
| `ui/geometry-export.ts` | 复制/下载装配与诚实边界脚注 |
| `ui/coverage-export-parse.ts` | 从已加载覆盖夹具解析摘要字段 |
| `ui/coverage-export.ts` | 复制/下载装配 |
| `ui/cases-export-parse.ts` | 三槽位命名工况与对照量 |
| `ui/cases-export.ts` | 复制/下载装配 |

按钮条由 `geometry-export-bar.ts`、`coverage-export-bar.ts` 与 `#cases` 审计懒块按需动态加载；主入口不静态引用解析模块。

防漂移：`TestRound54StageSplitSourcesPresent` 要求上表每个文件不超过 **320** 行。

## 其它主要懒块（摘要）

- `#factors` / `#cases`：`render-audit-views.ts` 门面 + `render-factors-view.ts`、`render-cases-view.ts`、`render-audit-shared.ts` → `render-audit-views-*`。
- 账本与记录：`render-audit-*`。
- `#launch` / `#coverage` / `#isl` / `#validation` / `#conductance-network`：`render-secondary.ts` 门面 + `render-secondary-launch.ts`、`render-secondary-coverage.ts`、`render-secondary-isl.ts`、`render-secondary-validation.ts`、`render-secondary-network.ts`、`render-secondary-shared.ts` → `render-secondary-*`。
- `#geometry` 等详情：`render-detail-views.ts` 门面 + `render-detail-geometry.ts`、`render-detail-basis.ts`、`render-detail-schemes.ts`、`render-detail-chrome.ts`、`render-detail-imaging.ts` → `render-detail-views-*`；方案几何视口：`gltf-view.ts` + `gltf-view-scene.ts` + `gltf-view-status.ts`；`#access` 播放：`render-access-*`（视口：`access-view.ts` + `access-view-math.ts` + `access-view-scene.ts` + `access-view-playback.ts`）；来源账本解析：`provenance.ts` + `provenance-parse.ts`。
- 导出条与 CSV 辅助：`access-export-*`、`trade-inspect-*`、`provenance-summary-*`、`partition-*`、`parse-compare-*`、`load-compare-fixture-*`、`viewport-load-*`、`shortcut-help-*` 等；均不进首屏预加载。

## 演示包体积预算

`check-demo-bundle` 核对（构建产物，不提交仓库）：

| 指标 | 预算 |
|---|---|
| 首屏预加载 JS 合计 | < 80,000 B |
| 主入口 `index-*.js` | < 45,000 B |
| 主 CSS `index-*.css` | ≤ 46,080 B（45 KiB） |
| `three-vendor-*.js` | 仅 `#geometry` / `#access` 懒加载；chunk 单独上限见 `check-demo-bundle` 源码 |

## 全仓库非测试源码门禁

**[第七十轮工程基线（#554）](BUILD.md#第七十轮工程收官2026-12-26)**

- 非测试源码上限为 **270** 行。最长的 Go 文件 `internal/application/trade_pack.go` 为 **259** 行，最长的工作台 TS 文件 `workbench/src/ui/isl-export.ts` 为 **244** 行。
- `TestRound70StageSplitSourcesPresent` 检查 8 个 Go 文件（各 ≤ 189 行）和 8 个 TS 文件（各 ≤ 166 行）。20 个 Go 包中，**19** 个包的语句覆盖率 **≥ 94.0%**，最低为 `internal/models/environment` 的 **93.1%**。
- 首屏 JS **76,721 B**、主入口 JS **43,016 B**、主 CSS **42,086 B**、懒加载的 `three-vendor` **642,039 B**。

输出为 simulated，科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。

`TestApplicationAndWorkbenchNonTestSourcesUnderLineLimit` 覆盖 `cmd/` + `internal/` + `workbench/src/`，排除 `*_test.go` 与 `check-*.ts`，当前上限 **270 行**（第六十九轮 #548 自 **300** 收紧）。第六十九轮阶段二把 `render-compare-sweep.ts` 拆到 **182** 行，把 `ui/geometry-export.ts` 拆到 **115** 行，把 `ui/access-export-parse.ts` 拆到 **80** 行；阶段一拆出上述 **16** 个 Go/TS 子模块（Go ≤ **208** 行、TS ≤ **201** 行，见 `TestRound69StageSplitSourcesPresent`）；阶段三收紧 `maxNonTestSourceLines` 至 **270**，最长非测试文件 `internal/application/scheme_diff.go` **262** 行。第六十八轮阶段二把 `ui/factors-export.ts` 拆到 **207** 行，把 `render-tree.ts` 拆到 **91** 行，把 `access-view.ts` 拆到 **228** 行。第六十七轮阶段二把 `ui/launch-export.ts` 从 **274** 行拆到 **76** 行，把 `export-view.ts` 从 **272** 行拆到 **61** 行，把 `ui/coverage-export.ts` 从 **272** 行拆到 **19** 行。第六十六轮阶段二把 `render-factors-section.ts` 从 **289** 行拆到 **195** 行，把 `ui/shortcut-help.ts` 从 **275** 行拆到 **202** 行，把 `ui/reference-eclipse-export.ts` 从 **274** 行拆到 **83** 行。第六十五轮阶段二把 `render-cases-view.ts` 从 **292** 行拆到 **140** 行，把 `render-view.ts` 从 **290** 行拆到 **150** 行，把 `access-view-math.ts` 从 **290** 行拆到 **171** 行。第六十四轮阶段一把原先恰好 **300** 行的 `render-access.ts` 拆到 **184** 行，并新增 `render-access-helpers.ts`（**120** 行）。第五十七轮阶段三将全仓上限从 **350** 收紧至 **300**，并登记 Stage 1/2 拆分防漂移测试至 `TestRound57StageSplitSourcesPresent`（各 ≤ **260** 行）。第五十六轮阶段三曾将全仓上限从 **400** 收紧至 **350**，并归并拆分防漂移测试至 `TestRound56StageSplitSourcesPresent`（阶段一 `check-fixtures-*.ts` 各 ≤ **600** 行；阶段二 8 份 Go 拆分与阶段三 `parse-access-*`、`types-*`、`render-audit-*`、`render-factors-*`、`conductance-network-export-*`、`render-view-*` 等各 ≤ **300** 行）。

## 全仓库 Go 测试文件门禁（第五十八轮阶段三收官）

`TestGoTestSourcesUnderLineLimit`（`cmd/sat/repo_test_guards_test.go`）覆盖 `cmd/` + `internal/` + `configs/` 的全部 `*_test.go`，当前上限 **700** 行。第五十八轮阶段一把五个最大的 `cmd/sat` 测试文件、阶段二把其余七个超过 **700** 行的 Go 测试文件拆成同包 `*_test.go`；阶段三（#482）登记 **39** 个拆分测试于 `TestRound58StageSplitTestsPresent`（各 ≤ **700** 行）。

## 工作台样式表与 `repo_test` 护栏（第五十九轮）

第五十九轮阶段一（PR #485 / `3416979`）将原 **2,111** 行 `workbench/src/styles.css` 降为 **8** 行 `@import` 入口，并按原级联顺序拆入 `workbench/src/styles/`：`tokens.css`、`layout.css`、`tables-cards.css`、`charts-grid.css`、`viewport-audit.css`、`compare.css`、`states-responsive.css`、`print-motion.css`（各 ≤ **400** 行，登记 `TestRound59Stage1StylesSplitPresent`）。拼接 CSS 与 Vite 演示包主 CSS（**42,086 B** ≤ **46,080 B**）逐字节一致。阶段二（PR #487 / `f9857fc`）清零 **19** 个 Go 测试文件的 `gofmt` 漂移，并新增 `TestGoSourcesAreGofmtClean`（`cmd/` / `internal/` / `configs/` 全部 `.go`）、`TestWorkbenchStylesheetsUnderLineLimit`（`workbench/src/` 递归全部 `.css` ≤ **400** 行）与 `TestWorkbenchCheckSourcesUnderLineLimit`（`check-*.ts` ≤ **600** 行）。阶段三（#488）为 gofmt/CSS 扫描补全非空计数断言。

## 覆盖补强与文档同步（第六十八轮阶段三收官）

第六十八轮阶段一（PR #539 / `23e08f9`）把 `internal/application/compare_zip.go` 拆到 **44** 行并新增 `compare_zip_ledger.go`（**130** 行）与 `compare_zip_rows.go`（**112** 行），把 `internal/models/imaging/sample.go` 拆到 **79** 行并新增 `sample_access.go`（**93** 行）与 `sample_eval.go`（**114** 行），把 `internal/models/imaging/build.go` 拆到 **189** 行并新增 `build_request.go`（**90** 行）；上述 **8** 个文件均 ≤ **189** 物理行（`bufio.Scanner`）。阶段二（PR #541 / `2b77557`）把 `workbench/src/ui/factors-export.ts` 拆到 **207** 行并新增 `factors-export-published.ts`（**60** 行），把 `workbench/src/render-tree.ts` 拆到 **91** 行并新增 `render-tree-controller.ts`（**171** 行），把 `workbench/src/access-view.ts` 拆到 **228** 行并新增 `access-view-mount-lifecycle.ts`（**106** 行）与 `access-view-mount-mesh.ts`（**69** 行）；上述 **7** 个文件均 ≤ **228** 物理行；首屏预加载 JS **76,721 B**，主入口 JS **43,016 B**，主 CSS **42,086 B**，懒加载 `three-vendor` **642,039 B**。阶段三（#542）为 `internal/application`、`internal/adapters/gltf` 与 `cmd/sat` 补强单测，语句覆盖 **93.1%→94.0%**（**5332/5670**）、**93.2%→94.0%**（**110/117**）与 **93.2%→96.2%**（**1035/1076**）；`internal/models/environment` 仍为 **93.1%**（**121/130**）。**19** 包语句覆盖 **≥ 94.0%**，最低仍是 `internal/models/environment` **93.1%**。输出仍标记 **simulated**，科学状态 **unverified**；不表示 SAT-REQ-007 满足或阶段 F 退出。

## `configs/packs`、`configs/schemes` 与 `internal/models/power` 覆盖与文档同步（第六十七轮阶段三收官）

第六十七轮阶段一（PR #533 / `6162b22`）把 `internal/models/thermal/array_body.go` 从 **282** 行拆到 **56** 行并新增 `array_body_coupled.go`（**235** 行），把 `internal/application/report.go` 从 **281** 行拆到 **139** 行并新增 `report_types.go`（**91** 行）与 `report_compare_quantity.go`（**54** 行），把 `internal/application/doctor_checks.go` 从 **275** 行拆到 **124** 行并新增 `doctor_checks_fixture.go`（**159** 行）；上述 **7** 个文件均 ≤ **235** 行，AST 与 `go doc -all` 与拆分前一致。阶段二（PR #535 / `6288803`）把 `workbench/src/ui/launch-export.ts` 从 **274** 行拆到 **76** 行并新增 `launch-export-constants.ts`（**88** 行）、`launch-export-normalize.ts`（**31** 行）、`launch-export-markdown.ts`（**44** 行）与 `launch-export-csv.ts`（**62** 行），把 `workbench/src/export-view.ts` 从 **272** 行拆到 **61** 行并新增 `export-view-types.ts`（**41** 行）、`export-view-files.ts`（**53** 行）与 `export-view-resolve.ts`（**160** 行），把 `workbench/src/ui/coverage-export.ts` 从 **272** 行拆到 **19** 行并新增 `coverage-export-constants.ts`（**10** 行）、`coverage-export-markdown.ts`（**81** 行）与 `coverage-export-csv.ts`（**186** 行）；上述 **13** 个文件均 ≤ **186** 实际行，循环依赖 **0**；首屏预加载 JS **76,719 B**，主入口 JS **43,014 B**，主 CSS **42,086 B**，懒加载 `three-vendor` **642,039 B**。阶段三（#536）为 `configs/packs`、`configs/schemes` 与 `internal/models/power` 补强单测，语句覆盖 **92.3%→100.0%**（**13/13**）、**92.3%→100.0%**（**13/13**）与 **92.5%→99.2%**（**253/255**，**≥ 94.0%**）。**20** 包语句覆盖均 **≥ 93.1%**（最低 `internal/application` 与 `internal/models/environment` **93.1%**）。输出仍标记 **simulated**，科学状态 **unverified**；不表示 SAT-REQ-007 满足或阶段 F 退出。

## `internal/application` 覆盖与文档同步（第六十六轮阶段三收官）

第六十六轮阶段一（PR #527 / `f274696`）把 `internal/core/scheme.go` 从 **289** 行拆到 **116** 行并新增 `scheme_assumptions.go`（**115** 行）与 `scheme_geometry.go`（**60** 行），把 `internal/application/doctor_dist.go` 从 **288** 行拆到 **114** 行并新增 `doctor_dist_budget.go`（**88** 行）与 `doctor_dist_fixtures.go`（**101** 行），把 `internal/models/thermal/thermal.go` 从 **287** 行拆到 **108** 行并新增 `thermal_heat.go`（**126** 行）与 `thermal_isolated.go`（**73** 行）；上述 **9** 个文件均 ≤ **126** 行。阶段二（PR #529 / `e971377`）把 `workbench/src/render-factors-section.ts` 从 **289** 行拆到 **195** 行并新增 `render-factors-tabs.ts`（**45** 行）、`render-factors-filter.ts`（**85** 行）与 `render-factors-actions.ts`（**83** 行），把 `workbench/src/ui/shortcut-help.ts` 从 **275** 行拆到 **202** 行并新增 `shortcut-help-bindings.ts`（**45** 行）与 `shortcut-help-focus.ts`（**39** 行），把 `workbench/src/ui/reference-eclipse-export.ts` 从 **274** 行拆到 **83** 行并新增 `reference-eclipse-export-parse.ts`（**79** 行）、`reference-eclipse-export-csv.ts`（**95** 行）与 `reference-eclipse-export-markdown.ts`（**45** 行）；上述 **11** 个文件均 ≤ **202** 行；首屏预加载 JS **76,719 B**，主入口 JS **43,014 B**，主 CSS **42,086 B**，懒加载 `three-vendor` **642,039 B**。阶段三（#530）为 `internal/application` 补强单测，语句覆盖 **91.4%→93.1%**（**5276/5670**，**≥ 93.0%**）。**20** 包语句覆盖均 **≥ 92.3%**（最低 `configs/packs` 与 `configs/schemes` **92.3%**）。输出仍标记 **simulated**，科学状态 **unverified**；不表示 SAT-REQ-007 满足或阶段 F 退出。

## 工作台扫描器 `for await` 正则边界（第六十五轮阶段三收官）

第六十五轮阶段一（PR #521 / `d112523`）把 `internal/application/trade_pack_build.go` 从 **297** 行拆到 **173** 行并新增 `trade_pack_build_load.go`（**129** 行），把 `batch_compare.go` 从 **297** 行拆到 **115** 行并新增 `batch_compare_row.go`（**71** 行）与 `batch_compare_format.go`（**123** 行），把 `trade_pack_summary.go` 从 **293** 行拆到 **173** 行并新增 `trade_pack_summary_format.go`（**128** 行）。阶段二（PR #523 / `8541b1d`）把 `workbench/src/render-cases-view.ts` 从 **292** 行拆到 **140** 行并新增 `render-cases-export.ts`（**62** 行）、`render-cases-panel.ts`（**82** 行）与 `render-cases-keys.ts`（**24** 行），把 `render-view.ts` 从 **290** 行拆到 **150** 行并新增 `render-view-export.ts`（**48** 行）与 `render-view-secondary.ts`（**129** 行），把 `access-view-math.ts` 从 **290** 行拆到 **171** 行并新增 `access-view-math-geom.ts`（**72** 行）与 `access-view-math-place.ts`（**75** 行）；首屏预加载 JS **76,719 B**，主入口 JS **43,014 B**，主 CSS **42,086 B**，懒加载 `three-vendor` **642,039 B**。阶段三（#524）加固 `cmd/sat/repo_workbench_guards_test.go`（**435** 行）：跟踪 `for await` 两词序列，使 `for await (...) /regex/` 按正则字面量扫描，普通 `await (a + b) / c` 仍按除法。`TestWorkbenchSuppressionDetection` 覆盖上述回归与嵌套括号。`internal/adapters/gltf` 语句覆盖 **90.6%→93.2%**。**20** 包语句覆盖均 **≥ 90%**（最低 `internal/application` **91.4%**）。输出仍标记 **simulated**，科学状态 **unverified**；不表示 SAT-REQ-007 满足或阶段 F 退出。

## 工作台扫描器正则边界（第六十四轮阶段三收官）

第六十四轮阶段一（PR #515 / `06c3795`）把 `workbench/src/render-access.ts` 从 **300** 行拆到 **184** 行并新增 `render-access-helpers.ts`（**120** 行），把 `workbench/src/styles/states-responsive.css` 从 **393** 行拆到 **259** 行并新增 `styles/responsive.css`（**134** 行）；`styles.css` 现为 **9** 行 `@import` 入口。主 CSS **42,086 B** 逐字节一致，首屏 JS **76,850 B**、主入口 JS **43,145 B** 不变。阶段二（PR #517 / `9b8ad60`）用 `check-unit-pure-parse.ts`（**212** 行）与 `check-unit-pure-display.ts`（**240** 行）直接覆盖 **9** 个原先没有直接单测的纯逻辑工作台模块，并接入 `npm run check-unit`（**209** 条断言）。阶段三（#518）加固 `cmd/sat/repo_workbench_guards_test.go`（**426** 行）：括号栈识别 `if` / `while` / `for` / `with (...)` 之后的正则字面量，普通表达式 `)` 如 `(a + b) / c` 与 `fn(x) / 2` 仍按除法；`satisfies` 列入正则前置关键字。`TestWorkbenchSuppressionDetection` 覆盖上述回归。输出仍标记 **simulated**，科学状态 **unverified**；不表示 SAT-REQ-007 满足或阶段 F 退出。

## 工作台零抑制护栏（第六十三轮阶段三收官）

第六十三轮阶段一（PR #509 / `85b5b00`）为 `internal/models/environment`（**89.2% → 93.1%**）、`internal/models/geometry`（**89.2% → 99.2%**）与 `internal/adapters/atomicfile`（**87.0% → 95.7%**）补齐边界单测。阶段二（PR #511 / `fc21f90`）为 `internal/application`（**86.0% → 91.4%**）补齐边界单测；**20** 个 Go 包语句覆盖均 **≥ 90%**（最低 `internal/adapters/gltf` **90.6%**）。阶段三（#512）在 `cmd/sat/repo_workbench_guards_test.go` 新增 `TestWorkbenchSourcesContainNoLintOrTsSuppressions`：扫描 `workbench/src/` 下 `.ts` / `.tsx` / `.js` / `.mjs` / `.cjs`，识别 `//` 行注释与 `/* ... */` 块注释并跳过字符串、模板字面量与正则字面量，禁止 `eslint-disable` / `@ts-ignore` / `@ts-expect-error` / `@ts-nocheck`，断言扫描计数 `> 0`，并按路径与行号列出全部违规；`TestWorkbenchSuppressionDetection` 验证普通注释、字符串字面量、正则字面量与除法不误报。输出仍标记 **simulated**，科学状态 **unverified**；不表示 SAT-REQ-007 满足或阶段 F 退出。

## Go 零 nolint 护栏（第六十二轮阶段三收官）

第六十二轮阶段一（PR #503 / `3b25b91`）为 `configs/schemes`（**76.9% → 92.3%**）、`internal/models/arraypoint`（**76.9% → 100.0%**）与 `internal/adapters/atomicfile`（**78.3% → 87.0%**）补齐边界单测。阶段二（PR #505 / `f8a53f6`）为 `internal/models/attitude`（**81.0% → 95.2%**）、`internal/models/thermal`（**81.5% → 96.2%**）与 `internal/adapters/schemejson`（**83.3% → 100.0%**）补齐边界单测；**20** 个 Go 包语句覆盖均 **≥ 85%**（最低 `internal/application` **86.0%**）。阶段三（#506）新增 `TestGoSourcesContainNoLintSuppressions`：扫描 `cmd/`、`internal/` 与 `configs/` 有效 `.go` 文件（跳过 `testdata` 与 `goFileNameIgnoredByGo` 忽略名），用 `go/parser.ParseComments` 仅检查 AST 注释节点，禁止 `nolint` / `lint:ignore` 静态检查豁免，对每个根目录断言扫描计数 `> 0`，并按路径与行号列出全部违规；`TestLintSuppressionCommentDetection` 验证字符串字面量不误报。输出仍标记 **simulated**，科学状态 **unverified**；不表示 SAT-REQ-007 满足或阶段 F 退出。

## Go 包测试文件存在门禁（第六十一轮阶段三收官）

第六十一轮阶段一（PR #497 / `38c1ad4`）为 `internal/models/battery`（**71.7% → 98.3%**）与 `internal/models/ledger`（**73.4% → 100.0%**）补齐边界单测。阶段二（PR #499 / `aafee2b`）为 `internal/core`（**73.8% → 95.8%**）、`internal/models/environment`（**73.8% → 89.2%**）与 `internal/models/power`（**74.1% → 92.5%**）补齐边界单测；**20** 个 Go 包语句覆盖均 **> 75%**。阶段三（#500）加固 `TestEveryGoPackageHasTestFiles`：扫描 `cmd/`、`internal/` 与 `configs/`（含 `configs/packs`、`configs/schemes`），跳过 `testdata`，忽略以 `_` / `.` 开头的 `.go` 文件名，对三个根目录各自断言包数 `> 0`，并一次性按字典序列出全部缺 `*_test.go` 的包目录。第六十轮（PR #491 / PR #493 / #494）已清零 `[no test files]` 并为 `internal/models/imaging` 等补齐单测；阶段三首版门禁仅覆盖 `cmd/` 与 `internal/`。输出仍标记 **simulated**，科学状态 **unverified**；不表示 SAT-REQ-007 满足或阶段 F 退出。

## 夹具检查模块（第五十六轮阶段一）

入口 `check-fixtures.ts`（**32** 行）顺序调用 `check-fixtures-shared.ts` 与 13 个 `check-fixtures-*.ts` 领域模块；`check-` 前缀不计入 Vite 生产包与 `TestApplicationAndWorkbenchNonTestSourcesUnderLineLimit`。

## 全仓库非测试源码门禁（第五十二轮阶段三 / 第五十三轮 / 第五十四轮阶段三，历史）

`TestApplicationAndWorkbenchNonTestSourcesUnderLineLimit` 历史上限曾为 **350 行**（第五十六轮阶段三）与 **400 行**（第五十四轮阶段三）。第五十二轮阶段一把原先约 517 行的 `render-secondary.ts` 与约 515 行的 `render-detail-views.ts` 拆成门面与同目录子模块；阶段二把扫频趋势与过境导出解析拆成上表模块；阶段三将全仓上限从 **550** 收紧至 **500**，并归并第五十二轮拆分门禁至 `TestRound52StageSplitSourcesPresent`（各拆分文件 ≤ **360** 行）。第五十三轮阶段一把 `cases.go`、`run.go`、`doctor.go` 等 Go 应用层拆成门面与子模块；阶段二把 `main.ts`、`gltf-view.ts`、`provenance.ts` 与 `access-view.ts` 拆成门面与同目录子模块；阶段三将全仓上限从 **500** 收紧至 **450**，并归并第五十三轮拆分门禁至 `TestRound53StageSplitSourcesPresent`（Go 拆分各 ≤ **350** 行，工作台拆分各 ≤ **360** 行）。第五十四轮阶段一把 `cmd_analysis.go`、`gltf.go`、`report.go` 与 `trade_pack_verify.go` 拆成同包辅助文件；阶段二把 `geometry-export.ts`、`coverage-export.ts` 与 `cases-export.ts` 拆成门面与 `*-export-parse.ts`；阶段三将全仓上限从 **450** 收紧至 **400**，并归并第五十四轮拆分门禁至 `TestRound54StageSplitSourcesPresent`（各拆分文件 ≤ **320** 行）。

## 无 mock 单元检查（`check-unit*.ts`，第五十五轮 #464）

入口 `check-unit.ts`（≤ **400** 行）顺序调用下列领域模块；共享 `expect` / 夹具路径 / `SCHEME_*` 常量在 `check-unit-shared.ts`。文件名保留 `check-` 前缀，`repo_guards_test.go` 的 `workbench/src` 非测试扫描会跳过它们，Vite 生产包不收录。

| 模块 | 职责摘要 |
|------|----------|
| `check-unit-compare-batch.ts` | 方案对比简报、因素筛选、多方案权衡表排序/极值 |
| `check-unit-sweep-grid.ts` | 一维扫频、二维网格导出与交叉光标 |
| `check-unit-brief-summary.ts` | 完整工程简报、冻结来源摘要、扫频趋势图 |
| `check-unit-factors-export.ts` | 只改一项工程表、导出解析器门禁（Round 54 以前段） |
| `check-unit-access-export.ts` | 过境摘要导出与 `access-view-math` |
| `check-unit-cases-geometry.ts` | 三工况导出、方案几何只读摘要 |
| `check-unit-provenance-launch.ts` | 来源账本、发射/覆盖/ISL、地影参考导出 |
| `check-unit-validation-export.ts` | 验证清单与资料包相关导出 |
| `check-unit-conductance-network.ts` | 导热网络导出 |
| `check-unit-ui-interaction.ts` | 对照聚焦、视口重置、方案输入差异与两两差值 |
| `check-unit-render-source.ts` | 懒加载与 `render-*` 源码结构防漂移 |
| `check-unit-view-splits.ts` | Round 49–53 视口/导出门面拆分与剩余源码断言 |

每个 `check-unit-*.ts` ≤ **900** 行；拆分前后 **1218** 条顶层 `expect(` 不变。

工程验证在本地执行 `go test ./...` 与工作台 `npm run tsc`、`npm run eslint`、`npm run check-unit`、`npm run check-fixtures`、`npm run build:demo`。GitHub Actions 不是合并门。