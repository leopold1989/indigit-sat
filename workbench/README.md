# 第一切片工作台

浏览器只呈现 Go 命令行已经打印的方案对照，并用 Three.js 0.187.0 加载 Go 导出的 glTF。首屏装配源码由 `render.ts` 与 `render-view.ts`、`render-tree.ts`、`render-header.ts`、`render-types.ts`、`render-nodes.ts` 等子模块组成。Three.js 只在打开方案几何或 `#access` 播放时按需载入；首屏与 `#compare` 不下载 `three-vendor` chunk（`check-demo-bundle` 核对主入口不静态引用 vendor）。`#compare` 的对照表、参数差异、四方案表与扫频按需载入 `render-compare-*`（`render-compare.ts`、`render-compare-lead.ts`、`render-compare-input-diff.ts`、`render-compare-scan.ts`、`render-compare-batch.ts`、`render-compare-batch-table.ts`、`render-compare-batch-pair.ts`、`render-compare-batch-logic.ts`、`render-compare-sweep.ts`、`render-compare-sweep-grid.ts`、`render-compare-shared.ts`）；首屏与 `#factors`、`#cases` 不下载该懒块，进入 `#compare` 时再载入且仍不下载 `three-vendor`。`#factors` 与命名工况 `#cases` 由 `render-audit-views-*` 按需载入（源码由 `render-audit-views.ts`、`render-cases-view.ts`、`render-factors-view.ts` 与 `render-audit-shared.ts` 组装），首屏主入口不静态引用该块。账本与记录（含 `#reference-eclipse`）由 `render-audit-*` 按需载入；仅供导出使用的 `csv-*` 与 `summary-export-format-*` 也不进入首屏预加载。过境只读摘要由 `access-export-*` 按需载入；对照悬停由 `trade-inspect-*` 按需载入。顶栏冻结基线摘要由 `provenance-summary-*` 按需载入；对照分区辅助由 `partition-*` 按需载入；主对照解析由 `parse-compare-*` 按需载入；`#compare` 的多方案、扫频与二维网格夹具由 `load-compare-fixture-*` 按需载入。三维视口加载助手由 `viewport-load-*` 按需载入。快捷键帮助表由 `shortcut-help-*` 按需载入。`#launch`、`#coverage`、`#isl`、`#validation` 与 `#conductance-network` 由 `render-secondary-*` 按需载入（源码由 `render-secondary.ts` 与 `render-secondary-launch.ts`、`render-secondary-coverage.ts`、`render-secondary-isl.ts`、`render-secondary-validation.ts`、`render-secondary-network.ts`、`render-secondary-shared.ts` 组装）。方案几何、来源、证据、冻结方案、区域成像任务卡、账本工作区与地影参考由 `render-detail-views-*` 按需载入（源码由 `render-detail-views.ts` 与 `render-detail-geometry.ts`、`render-detail-basis.ts`、`render-detail-schemes.ts`、`render-detail-chrome.ts`、`render-detail-imaging.ts` 组装）；首屏主入口不静态引用该块。主入口装配源码由 `main.ts` 与 `main-exports.ts`、`main-secondary-loaders.ts`、`main-three-viewports.ts`、`main-view-state.ts` 组成。方案几何视口由 `gltf-view.ts` 与 `gltf-view-scene.ts`、`gltf-view-status.ts` 组装。来源账本解析由 `provenance.ts` 与 `provenance-parse.ts` 组装。`#access` 五拍播放由 `render-access-*` 按需载入（视口由 `access-view.ts` 与 `access-view-math.ts`、`access-view-scene.ts`、`access-view-playback.ts` 组装）；非首屏挂载与分发由 `render-branch-*` 按需载入（源码由 `render-branch.ts` 与 `render-branch-audit.ts`、`render-branch-detail.ts`、`render-branch-secondary.ts`、`render-branch-compare.ts`、`render-branch-shared.ts`、`render-branch-types.ts` 组装）；首屏主入口不静态引用这两块。首屏预加载 JS 合计低于 80,000 B。主入口 JS 低于 45,000 B。主 CSS `index-*.css` 不超过 46,080 B（45 KiB）。WebGL 探测失败、`webglcontextlost` 或 `webglcontextrestored` 时，视口内给出中文只读说明，文字、表格与 SVG 仍可查阅。这里没有数值求解器，不重算光照、地影、功率或温度。命令行的 `sat sweep` 与 `sat batch-compare` 见根 [README.md](../README.md)「第一切片命令」。`#compare` 关键差值直读区可按当前四维度聚焦复制精简 Markdown 摘要，只转写当前范围的已发表直读项与既有方向文案，缺值保持 `missing`，并写明方案 A / B 冻结身份前缀与 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。`#compare` 读取已经加载的方案 A 与方案 B 夹具，列出只读输入参数差异：默认仅差异，可切换全部参数，缺值保持缺失，差值是中立的 B − A，可复制 Markdown。`#compare` 读取 Go 预计算的 `batch-compare.json`，只呈现四套冻结预设方案的中立权衡表，可用四维度按钮只读聚焦列（全部、轨道与地影、能源与功率、热控包络），可在「全部指标」与「核心指标」之间切换可见列，数值列以中立最小/最大标注已发表极值，并可离线复制 Markdown 或下载 CSV。同一区域可任选两套已加载预设做只读差值对照（默认 `scheme-a` 对 `scheme-6u-dd`，可互换）：差值是中立的对比 − 基准，缺值保持缺失，同方案给出中立提示，可复制该对方案差值 Markdown。复制与下载始终导出全量原序数据。同一层还读取方案 A 的 `sweep-altitude.json` 与 `sweep-ltan.json`，只呈现中立扫频表，并在表上方用纯 SVG 映射已发表功率裕度、发电和温度包络点位。可点击趋势图数据点或表格行，或用左右方向键、Home、End 逐点聚焦；详情条列出该点已发表原文，missing 显示为缺失。可复制当前扫频 Markdown，或离线下载当前扫频 CSV。同一层再读取 Go 预计算的 `sweep-grid-altitude-ltan.json`，只呈现方案 A 在轨道高度 × 升交点地方时 LTAN 上的只读二维权衡矩阵，可切换五项已发表指标。点选或键盘选中格子后，详情条列出该点已发表原文；夹具存在方案 A 基线参照时附带中立的格子 − 基线差值，缺值保持缺失。可复制当前矩阵 Markdown（含当前指标表、选中格摘要与诚实声明），或离线复制、下载 CSV。`#compare` 顶部简报操作栏还可把已经加载的主对照、四方案权衡表和两份扫频摘要组装成完整离线工程简报，复制或下载 `indigit-sat-full-brief.md`；「打印简报」走 `@media print` 样式。顶栏折叠摘要「冻结基线与已加载夹具」列出冻结身份与关键夹具加载状态。`?` 或 Shift+/ 打开快捷键帮助。方案几何与 `#access` 视口容器聚焦后按 `R` 重置默认视角。方案几何可复制只读摘要 Markdown，或下载 `indigit-sat-geometry.md` / `indigit-sat-geometry.csv`，只转写已发表字段并写明参数化几何预览与诚实边界。来源账本（`#provenance`）可复制只读摘要 Markdown，或下载 `indigit-sat-provenance.md` / `indigit-sat-provenance.csv`，只转写已发表的 30 项来源与方案 A / B 冻结身份，缺值保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。≤480 px 窄屏（含典型约 390 px 手机）收拢顶栏与简报按钮。夹具尚未读完或读取失败时，对应小节写明待读取或读取失败原因。工作台不重算扫频或多方案权衡。缺值处折线断开。目录里的 `go.mod` 只让仓库根的 `go test ./...` 停在这里，不进入 `node_modules`。

科学状态保持 `unverified`。光照、地影、功率裕度、温度包络、能量/功率账本、地影焦耳收支和 glTF 标记为 `simulated`。节点地方时是升交点地方时 LTAN，词是 `ltan`。示例常数保持 `assumed`。浏览器不把地影焦耳加进功率裕度。

`public/fixtures/` 里的 JSON 和 glTF 是显示夹具，不是测量数据，也不是验证参考。

## 命令

从取得仓库走到这些检查、开发服务器，以及 `npm run build` 与 `npm run preview`，见 [人工构建步骤](../docs/BUILD.md)。下面仍是工作台自己的命令。重新生成夹具的清单也留在本文后半，普通构建不运行它们。

```bash
npm ci
npm run versions
npm run tsc
npm run eslint
npm run check-fixtures
npm run check-unit
npm run dev
```

**[第七十轮工程基线（#554）](../docs/BUILD.md#第七十轮工程收官2026-12-26)**

- 非测试源码上限为 **270** 行。最长的 Go 文件 `internal/application/trade_pack.go` 为 **259** 行，最长的工作台 TS 文件 `workbench/src/ui/isl-export.ts` 为 **244** 行。
- `TestRound70StageSplitSourcesPresent` 检查 8 个 Go 文件（各 ≤ 189 行）和 8 个 TS 文件（各 ≤ 166 行）。20 个 Go 包中，**19** 个包的语句覆盖率 **≥ 94.0%**，最低为 `internal/models/environment` 的 **93.1%**。
- 首屏 JS **76,721 B**、主入口 JS **43,016 B**、主 CSS **42,086 B**、懒加载的 `three-vendor` **642,039 B**。

输出为 simulated，科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。

第五十五轮（#464）起，`npm run check-unit` 由入口 `src/check-unit.ts`（≤ **400** 行）顺序调用 `src/check-unit-*.ts` 领域模块（各 ≤ **900** 行）与共享 `check-unit-shared.ts`；`check-` 前缀使 `repo_guards_test.go` 将其视为测试辅助而非生产源码。下列生产模块仍由拆分后的单测覆盖：`npm run check-unit` 对第四十九轮拆出的 `access-view-math.ts`、`main-exports.ts`、`main-secondary-loaders.ts` 与 `render-audit-views.ts` 门面，第五十轮拆出的 `ui/conductance-network-export-parse.ts`，第五十一轮拆出的 `render-compare-scan.ts`、`render-compare-lead.ts`、`render-compare-input-diff.ts`、`render-compare-batch-logic.ts`、`render-compare-batch-pair.ts`、`render-compare-batch-table.ts`，以及 `ui/validation-export-parse.ts` 与 `ui/isl-export-parse.ts`，第五十二轮拆出的 `ui/sweep-trend-chart-model.ts` 与 `ui/access-export-parse.ts` 等做无 mock 边界单测；第五十六轮（#466 / #470）起，`npm run check-fixtures` 由入口 `src/check-fixtures.ts`（**32** 行）顺序调用 `check-fixtures-shared.ts` 与 13 个 `check-fixtures-*.ts` 领域模块（各 ≤ **600** 行）。仓库根 `cmd/sat/repo_guards_test.go` 对 `workbench/src/` 非测试源码执行 ≤ **270** 行门禁（第六十九轮 #548 自 **300** 收紧；第五十七轮 #476 自 **350** 收紧至 **300**），`cmd/sat/repo_round_splits_late_test.go` 对第五十七轮 Stage 1/2 拆分文件登记 `TestRound57StageSplitSourcesPresent`（各 ≤ **260** 行）；全仓 Go `*_test.go` ≤ **700** 行见 `cmd/sat/repo_test_guards_test.go`（`TestGoTestSourcesUnderLineLimit` / `TestRound58StageSplitTestsPresent`）；第五十九轮 `styles.css` + `styles/` 分片（各 ≤ **400** 行）见 `TestRound59Stage1StylesSplitPresent` / `TestWorkbenchStylesheetsUnderLineLimit`，`check-*.ts` ≤ **600** 行见 `TestWorkbenchCheckSourcesUnderLineLimit`，`gofmt` 见 `TestGoSourcesAreGofmtClean`；第六十二轮（PR #503 / PR #505 / #506）Go 零 nolint 护栏见 `TestGoSourcesContainNoLintSuppressions`（`cmd/`、`internal/`、`configs/`）；第六十三轮（PR #509 / PR #511 / #512）工作台零抑制护栏见 `cmd/sat/repo_workbench_guards_test.go` 的 `TestWorkbenchSourcesContainNoLintOrTsSuppressions`（`workbench/src/` 的 `.ts` / `.tsx` / `.js` / `.mjs` / `.cjs`）；第六十四轮 Stage 1（PR #515）把 `render-access.ts` 从 **300** 行拆到 **184** 行并新增 `render-access-helpers.ts`（**120** 行），把 `styles/states-responsive.css` 从 **393** 行拆到 **259** 行并新增 `styles/responsive.css`（**134** 行），主 CSS **42,086 B** 逐字节一致，首屏 JS **76,850 B**、主入口 JS **43,145 B** 不变；Stage 2（PR #517）用 `check-unit-pure-parse.ts`（**212** 行）与 `check-unit-pure-display.ts`（**240** 行）直接覆盖 **9** 个原先没有直接单测的纯逻辑模块，并接入 `npm run check-unit`（**209** 条断言）；Stage 3（#518）加固同一护栏文件，使 `if` / `while` / `for` / `with (...) /regex/` 与 `satisfies /regex/` 按正则字面量扫描；第六十五轮 Stage 1（PR #521 / `d112523`）把 `internal/application/trade_pack_build.go` 从 **297** 行拆到 **173** 行并新增 `trade_pack_build_load.go`（**129** 行），把 `batch_compare.go` 从 **297** 行拆到 **115** 行并新增 `batch_compare_row.go`（**71** 行）与 `batch_compare_format.go`（**123** 行），把 `trade_pack_summary.go` 从 **293** 行拆到 **173** 行并新增 `trade_pack_summary_format.go`（**128** 行）。Stage 2（PR #523 / `8541b1d`）把 `workbench/src/render-cases-view.ts` 从 **292** 行拆到 **140** 行并新增 `render-cases-export.ts`（**62** 行）、`render-cases-panel.ts`（**82** 行）与 `render-cases-keys.ts`（**24** 行），把 `render-view.ts` 从 **290** 行拆到 **150** 行并新增 `render-view-export.ts`（**48** 行）与 `render-view-secondary.ts`（**129** 行），把 `access-view-math.ts` 从 **290** 行拆到 **171** 行并新增 `access-view-math-geom.ts`（**72** 行）与 `access-view-math-place.ts`（**75** 行）；首屏预加载 JS **76,719 B**（`< 80,000 B`），主入口 JS **43,014 B**（`< 45,000 B`），主 CSS **42,086 B**（`<= 46,080 B`），懒加载 `three-vendor` **642,039 B**（`<= 716,800 B`）。Stage 3（#524）加固 `cmd/sat/repo_workbench_guards_test.go`（**435** 行），使 `for await (...) /regex/` 按正则字面量扫描，同时 `await (a + b) / c` 仍按除法；并为 `internal/adapters/gltf` 补强单测，语句覆盖 **90.6%→93.2%**。`go test -cover ./...` 显示 **20** 个 Go 包语句覆盖均 **≥ 90%**，最低是 `internal/application` 的 **91.4%**。双模板 `verify-pack` 均为 **52/52**，`doctor` 均为 **12/12**。输出仍标记 simulated，科学状态仍是 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。第六十六轮 Stage 1（PR #527 / `f274696`）把 `internal/core/scheme.go` 从 **289** 行拆到 **116** 行并新增 `scheme_assumptions.go`（**115** 行）与 `scheme_geometry.go`（**60** 行），把 `internal/application/doctor_dist.go` 从 **288** 行拆到 **114** 行并新增 `doctor_dist_budget.go`（**88** 行）与 `doctor_dist_fixtures.go`（**101** 行），把 `internal/models/thermal/thermal.go` 从 **287** 行拆到 **108** 行并新增 `thermal_heat.go`（**126** 行）与 `thermal_isolated.go`（**73** 行）；上述 **9** 个文件均 ≤ **126** 行。Stage 2（PR #529 / `e971377`）把 `workbench/src/render-factors-section.ts` 从 **289** 行拆到 **195** 行并新增 `render-factors-tabs.ts`（**45** 行）、`render-factors-filter.ts`（**85** 行）与 `render-factors-actions.ts`（**83** 行），把 `workbench/src/ui/shortcut-help.ts` 从 **275** 行拆到 **202** 行并新增 `shortcut-help-bindings.ts`（**45** 行）与 `shortcut-help-focus.ts`（**39** 行），把 `workbench/src/ui/reference-eclipse-export.ts` 从 **274** 行拆到 **83** 行并新增 `reference-eclipse-export-parse.ts`（**79** 行）、`reference-eclipse-export-csv.ts`（**95** 行）与 `reference-eclipse-export-markdown.ts`（**45** 行）；上述 **11** 个文件均 ≤ **202** 行；首屏预加载 JS **76,719 B**，主入口 JS **43,014 B**，主 CSS **42,086 B**，懒加载 `three-vendor` **642,039 B**。Stage 3（#530）为 `internal/application` 补强单测，语句覆盖 **91.4%→93.1%**（**5276/5670**，**≥ 93.0%**）。`go test -cover ./...` 显示 **20** 个 Go 包语句覆盖均 **≥ 92.3%**，最低是 `configs/packs` 与 `configs/schemes` 的 **92.3%**。双模板 `verify-pack` 均为 **52/52**，`doctor` 均为 **12/12**。输出仍标记 simulated，科学状态仍是 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。第六十七轮 Stage 1（PR #533 / `6162b22`）把 `internal/models/thermal/array_body.go` 从 **282** 行拆到 **56** 行并新增 `array_body_coupled.go`（**235** 行），把 `internal/application/report.go` 从 **281** 行拆到 **139** 行并新增 `report_types.go`（**91** 行）与 `report_compare_quantity.go`（**54** 行），把 `internal/application/doctor_checks.go` 从 **275** 行拆到 **124** 行并新增 `doctor_checks_fixture.go`（**159** 行）；上述 **7** 个文件均 ≤ **235** 行，AST 与 `go doc -all` 与拆分前一致。Stage 2（PR #535 / `6288803`）把 `workbench/src/ui/launch-export.ts` 从 **274** 行拆到 **76** 行并新增 `launch-export-constants.ts`（**88** 行）、`launch-export-normalize.ts`（**31** 行）、`launch-export-markdown.ts`（**44** 行）与 `launch-export-csv.ts`（**62** 行），把 `workbench/src/export-view.ts` 从 **272** 行拆到 **61** 行并新增 `export-view-types.ts`（**41** 行）、`export-view-files.ts`（**53** 行）与 `export-view-resolve.ts`（**160** 行），把 `workbench/src/ui/coverage-export.ts` 从 **272** 行拆到 **19** 行并新增 `coverage-export-constants.ts`（**10** 行）、`coverage-export-markdown.ts`（**81** 行）与 `coverage-export-csv.ts`（**186** 行）；上述 **13** 个文件均 ≤ **186** 实际行，循环依赖 **0**；首屏预加载 JS **76,719 B**，主入口 JS **43,014 B**，主 CSS **42,086 B**，懒加载 `three-vendor` **642,039 B**。Stage 3（#536）为 `configs/packs`、`configs/schemes` 与 `internal/models/power` 补强单测，语句覆盖 **92.3%→100.0%**（**13/13**）、**92.3%→100.0%**（**13/13**）与 **92.5%→99.2%**（**253/255**，**≥ 94.0%**）。`go test -cover ./...` 显示 **20** 个 Go 包语句覆盖均 **≥ 93.1%**，最低是 `internal/application` 与 `internal/models/environment` 的 **93.1%**。双模板 `verify-pack` 均为 **52/52**，`doctor` 均为 **12/12**。输出仍标记 simulated，科学状态仍是 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。第六十九轮 Stage 1（PR #545 / `db2a368`）把 `internal/application/trade_pack_spec.go`、`internal/application/sweep_grid.go` 与 `internal/models/ledger/ledger.go` 拆成 **8** 个 Go 子模块（各 ≤ **208** 行）；Stage 2（PR #547 / `413a2f7`）把 `render-compare-sweep.ts`、`ui/geometry-export.ts` 与 `ui/access-export-parse.ts` 拆成 **8** 个 TS 子模块（各 ≤ **201** 行）；Stage 3（#548）将全仓非测试源码门禁 **300 → 270** 并登记 `TestRound69StageSplitSourcesPresent`；最长非测试文件 `internal/application/scheme_diff.go` **262** 行；`go test -cover ./...` 显示 **20** 个 Go 包均 **≥ 93.1%**（**19** 个 **≥ 94.0%**，最低 `internal/models/environment` **93.1%**）；首屏 JS **76,721 B**、主入口 JS **43,016 B**、主 CSS **42,086 B**、懒加载 `three-vendor` **642,039 B**。输出仍标记 **simulated**，科学状态 **unverified**；SAT-REQ-007: not_satisfied。Stage F: not_met。第六十八轮 Stage 1（PR #539 / `23e08f9`）把 `internal/application/compare_zip.go` 拆到 **44** 行并新增 `compare_zip_ledger.go`（**130** 行）与 `compare_zip_rows.go`（**112** 行），把 `internal/models/imaging/sample.go` 拆到 **79** 行并新增 `sample_access.go`（**93** 行）与 `sample_eval.go`（**114** 行），把 `internal/models/imaging/build.go` 拆到 **189** 行并新增 `build_request.go`（**90** 行）；上述 **8** 个文件均 ≤ **189** 物理行（`bufio.Scanner`）。Stage 2（PR #541 / `2b77557`）把 `workbench/src/ui/factors-export.ts` 拆到 **207** 行并新增 `factors-export-published.ts`（**60** 行），把 `workbench/src/render-tree.ts` 拆到 **91** 行并新增 `render-tree-controller.ts`（**171** 行），把 `workbench/src/access-view.ts` 拆到 **228** 行并新增 `access-view-mount-lifecycle.ts`（**106** 行）与 `access-view-mount-mesh.ts`（**69** 行）；上述 **7** 个文件均 ≤ **228** 物理行；首屏预加载 JS **76,721 B**，主入口 JS **43,016 B**，主 CSS **42,086 B**，懒加载 `three-vendor` **642,039 B**。Stage 3（#542）为 `internal/application`、`internal/adapters/gltf` 与 `cmd/sat` 补强单测，语句覆盖 **93.1%→94.0%**（**5332/5670**）、**93.2%→94.0%**（**110/117**）与 **93.2%→96.2%**（**1035/1076**）；`internal/models/environment` 仍为 **93.1%**（**121/130**）。`go test -cover ./...` 显示 **19** 个 Go 包语句覆盖 **≥ 94.0%**，最低仍是 `internal/models/environment` 的 **93.1%**。双模板 `verify-pack` 均为 **52/52**，`doctor` 均为 **12/12**。输出仍标记 simulated，科学状态仍是 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。第六十一轮（PR #497 / PR #499 / #500）Go 包测试存在门禁见 `TestEveryGoPackageHasTestFiles`（覆盖 `cmd/`、`internal/`、`configs/`）；并对第五十六轮 Stage 2/3 拆分文件登记 `TestRound56StageSplitSourcesPresent`（各 ≤ **300** 行），`cmd/sat/repo_round_splits_test.go` 对 `render-compare*.ts`（≤ 400 行）、`validation-export*.ts` / `isl-export*.ts`（≤ 360 行）、`render-secondary*.ts` / `render-detail-*.ts` / `sweep-trend-chart*.ts` / `access-export*.ts`（≤ 360 行，见 `TestRound52StageSplitSourcesPresent`）、第五十三轮 `main.ts` / `gltf-view.ts` / `provenance.ts` / `access-view.ts` 及其子模块（≤ 360 行，见 `TestRound53StageSplitSourcesPresent`）执行拆分门禁。`cmd/sat/repo_round_splits_late_test.go` 对第五十四轮 `geometry-export*.ts` / `coverage-export*.ts` / `cases-export*.ts`（≤ 320 行，见 `TestRound54StageSplitSourcesPresent`）执行拆分门禁。

`npm run versions` 应打印 TypeScript 7.0.2 与 ESLint 10.15.0。`typescript` 依赖保持这一版，`npm run tsc` 调用这一版的 `tsc`。ESLint 的解析器仍需要 TypeScript 6 的编译器接口，因此 lint 进程把 `typescript` 这个导入指到 `@typescript/typescript6`。那个包会带进另一份带 `tsc` 命令的 TypeScript 6；安装后的 `tools/link-tsc.mjs` 把 `node_modules/.bin/tsc` 指回 7.0.2。

静态演示包用一条命令构建并校验：

```bash
npm run build:demo
```

`npm run build:demo` 先执行 `vite build`（Vite 8.4.0，`sourcemap: false`），再执行 `npm run check-demo-bundle`。`vite.config.js` 把 `base` 设为 `./`，因此 `dist/index.html`、打包后的 JS/CSS，以及运行时读取的夹具、glTF、地球贴图和字体都走相对路径。`check-demo-bundle` 核验：`dist/` 无 sourcemap；全部 `.html`、`.js`、`.css` 不含 `"/fixtures/"` 等绝对根路径；`three` 独立为 `three-vendor-*`，`#compare` 渲染独立为 `render-compare-*`，`#factors` 与 `#cases` 独立为 `render-audit-views-*`，账本与记录独立为 `render-audit-*`，`#launch`、`#coverage`、`#isl`、`#validation` 与 `#conductance-network` 次级审计视图独立为 `render-secondary-*` 且对应解析器只在该懒块内；过境只读摘要独立为 `access-export-*`，对照悬停独立为 `trade-inspect-*`；冻结基线摘要独立为 `provenance-summary-*`，对照分区独立为 `partition-*`，主对照解析独立为 `parse-compare-*`，对照夹具独立为 `load-compare-fixture-*`，三维视口加载助手独立为 `viewport-load-*`，快捷键帮助表独立为 `shortcut-help-*`，非首屏视图独立为 `render-detail-views-*`，成像过境独立为 `render-access-*`，非首屏装配独立为 `render-branch-*`；`index.html` 与主入口不在首屏静态加载 vendor、对照懒块、工况/只改一项懒块、账本审计懒块、CSV / 共享摘要格式懒块、次级审计懒块、非首屏视图懒块、成像过境懒块、非首屏装配懒块、`access-export-*`、`trade-inspect-*`、`provenance-summary-*`、`partition-*`、`parse-compare-*`、`load-compare-fixture-*`、`viewport-load-*` 或 `shortcut-help-*`；首屏预加载 JS 合计低于 80,000 B；主入口 JS 低于 45,000 B；`render-access-*` 不在首屏预加载列表中；`public/` 与 `dist/` 逐字节一致；`dist/fixtures/` 含主对照、方案 A/B、`batch-compare.json`、扫频 JSON 与全部 30 项单因素夹具且非空；各 JS/CSS chunk 小于 800 kB；主入口 `index-*.js` 不超过 200 KiB，主 CSS `index-*.css` 不超过 45 KiB，懒加载 `three-vendor-*.js` 不超过 700 KiB。通过时打印这些实际字节、预算上限与余量。把 `workbench/dist/` 整目录交给任意静态 HTTP 服务即可打开，根路径 `/` 和子路径 `/demo/` 都可以。子路径的地址要带末尾 `/`。展示机不需要 Go，也不需要 Vite 开发服务器。`npm run preview` 仍可用于本机预览已经写出的 `dist/`。`dist/` 不提交进仓库。

演示包只呈现已经发表的夹具。光照、地影、功率裕度、温度包络和 glTF 仍是 simulated，科学状态仍是 unverified。打开演示不要求阶段 F 退出，也不要求 SAT-REQ-007 满足。顶栏「未验证」和「仿真」保持原样。

重新生成夹具时，在仓库根运行：

```bash
go run ./cmd/sat compare --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json > workbench/public/fixtures/compare.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-b.json --factor altitude > workbench/public/fixtures/compare-altitude.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-b.json --factor ltan > workbench/public/fixtures/compare-ltan.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-attitude.json --factor attitude > workbench/public/fixtures/compare-attitude.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-pointing.json --factor array_pointing > workbench/public/fixtures/compare-array-pointing.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-b.json --other configs/schemes/scheme-battery.json --factor battery_capacity > workbench/public/fixtures/compare-battery.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-b.json --other configs/schemes/scheme-battery-usable-fraction.json --factor battery_usable_fraction > workbench/public/fixtures/compare-battery-usable-fraction.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-battery-charge-discharge-efficiency.json --factor battery_charge_discharge_efficiency > workbench/public/fixtures/compare-battery-charge-discharge-efficiency.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-radiator.json --factor radiator_area > workbench/public/fixtures/compare-radiator.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-area.json --factor array_area > workbench/public/fixtures/compare-array-area.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-cell-efficiency.json --factor array_cell_efficiency > workbench/public/fixtures/compare-array-cell-efficiency.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-efficiency-temperature-coeff.json --factor array_efficiency_temperature_coeff > workbench/public/fixtures/compare-array-efficiency-temperature-coeff.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-packing-factor.json --factor array_packing_factor > workbench/public/fixtures/compare-array-packing-factor.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-iam.json --factor iam > workbench/public/fixtures/compare-iam.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-eol.json --factor eol > workbench/public/fixtures/compare-eol.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-line-loss.json --factor line_loss > workbench/public/fixtures/compare-line-loss.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-design-margin.json --factor design_margin > workbench/public/fixtures/compare-design-margin.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-body-radiator-conductance.json --factor body_radiator_conductance > workbench/public/fixtures/compare-body-radiator-conductance.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-body-conductance.json --factor array_body_conductance > workbench/public/fixtures/compare-array-body-conductance.txt
go run ./cmd/sat compare --a configs/schemes/scheme-conductance-paths.json --b configs/schemes/scheme-conductance-network.json > workbench/public/fixtures/compare-conductance-network.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-solar-absorptance.json --factor array_solar_absorptance > workbench/public/fixtures/compare-array-solar-absorptance.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-substrate-solar-absorptance.json --factor array_substrate_solar_absorptance > workbench/public/fixtures/compare-array-substrate-solar-absorptance.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-b.json --other configs/schemes/scheme-eclipse-load.json --factor eclipse_load > workbench/public/fixtures/compare-eclipse-load.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-radiator-emissivity.json --factor radiator_emissivity > workbench/public/fixtures/compare-radiator-emissivity.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-radiator-solar-absorptance.json --factor radiator_solar_absorptance > workbench/public/fixtures/compare-radiator-solar-absorptance.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-albedo.json --factor albedo > workbench/public/fixtures/compare-albedo.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-earth-ir.json --factor earth_ir > workbench/public/fixtures/compare-earth-ir.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-b.json --other configs/schemes/scheme-sunlit-load.json --factor sunlit_load > workbench/public/fixtures/compare-sunlit-load.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-solar-declination.json --factor solar_declination > workbench/public/fixtures/compare-solar-declination.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-ir-emissivity.json --factor array_ir_emissivity > workbench/public/fixtures/compare-array-ir-emissivity.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-body-solar-absorptance.json --factor body_solar_absorptance > workbench/public/fixtures/compare-body-solar-absorptance.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-body-ir-emissivity.json --factor body_ir_emissivity > workbench/public/fixtures/compare-body-ir-emissivity.txt
go run ./cmd/sat apply-case --case hottest --base configs/schemes/scheme-a.json > workbench/public/fixtures/case-hottest.txt
go run ./cmd/sat apply-case --case coldest --base configs/schemes/scheme-a.json > workbench/public/fixtures/case-coldest.txt
go run ./cmd/sat apply-case --case unpowered --base configs/schemes/scheme-b.json > workbench/public/fixtures/case-unpowered.txt
go run ./cmd/sat access --scheme configs/schemes/scheme-b.json --access configs/access/imaging-access-b.json --out workbench/public/fixtures/imaging-access.json
go run ./cmd/sat export-gltf --scheme configs/schemes/scheme-a.json --out workbench/public/fixtures/scheme-a.gltf > workbench/public/fixtures/export-a.txt
go run ./cmd/sat export-gltf --scheme configs/schemes/scheme-b.json --out workbench/public/fixtures/scheme-b.gltf > workbench/public/fixtures/export-b.txt
go run ./cmd/sat batch-compare --scheme configs/schemes/scheme-a.json --scheme configs/schemes/scheme-b.json --scheme configs/schemes/scheme-6u-dd.json --scheme configs/schemes/scheme-6u-am.json --format json --out workbench/public/fixtures/batch-compare.json
go run ./cmd/sat sweep --scheme configs/schemes/scheme-a.json --param altitude_m --from 450000 --to 650000 --step 25000 --format json --out workbench/public/fixtures/sweep-altitude.json
go run ./cmd/sat sweep --scheme configs/schemes/scheme-a.json --param ltan_hours --from 6 --to 12 --step 1 --format json --out workbench/public/fixtures/sweep-ltan.json
go run ./cmd/sat sweep-grid --scheme configs/schemes/scheme-a.json --x-param altitude_m --x-min 500000 --x-max 600000 --x-steps 5 --y-param ltan_hours --y-min 6 --y-max 12 --y-steps 5 --format json --out workbench/public/fixtures/sweep-grid-altitude-ltan.json
```

然后在 `workbench/` 运行 `npm run write-fixture`。`compare.json` 只是命令行文本和方案 JSON 的结构化副本，留给构建和 `check-fixtures`。浏览器首屏不读取它。单因素文本也来自上面的命令，浏览器不派生方案。`write-fixture` 同时把 `configs/schemes/scheme-a.json` 与 `scheme-b.json` 按原字节抄到 `public/fixtures/`，供首屏读取。

## 在本地继续复核

在「方案对照」顶部用「快速定位」跳到指定分区。可将两份卫星快照、两份筛选报告、当前筛选、待复核清单和备注下载为一个 JSON。默认手动下载。也可按需[开启本机自动草稿](../docs/WORKBENCH.md#本机自动草稿)，刷新前确认保存成功。下次点「打开复核文件」核对预览，再点「恢复这份记录」。[操作、范围及文件校验](../docs/WORKBENCH.md#本地复核记录)。

## 公开卫星

在 `#compare` 输入 NORAD 编号，按 Enter 查询 CelesTrak，也可选择 Landsat 8 或国际空间站的固定样本。点「保留到对照」可并排核对两个历元或两颗卫星。下载的原始 CSV 可用 `sat catalog --csv` 回放。浏览器按源文件展示公开平均根数，详情见[公开卫星与离线回放](../docs/PUBLIC_SATELLITES.md)。

## 可行域筛选

[采样图和待复核清单](../docs/SCREENING.md#采样图和待复核清单)支持方向键选点、查看原始行、跨分类标记、逐点备注和单独导出。已有标记时换报告需要确认，打开无效报告会保留原清单。清单支持批量加入、状态跟踪、搜索及下一待办。带人工处理进度的文件使用 v3，并兼容原有 v1、v2。

在「从资料包选择报告」中可以[核对完整 trade-pack 文件夹并按组打开报告](../docs/SCREENING.md#从资料包选择报告)。筛选与卫星样式随方案对照按需加载。`npm run build:demo` 核对入口引用与独立样式（上限 8 KiB），主 CSS 预算仍为 45 KiB。

在 `#compare` 选择一份内置示例或打开 Go 输出的本地 JSON，按「通过」「未通过」「数据不足」查看采样点与判定依据，并下载当前分类。选择 3U 与 6U 对照示例或同时打开两份本地报告，可按相同采样坐标查看「判定不同」「均通过」和「约束值缺失」。也可按「总判定相同，原因不同」或单项判定差异筛选，交换左右顺序，导出带两侧身份和差异项的 CSV 或 Markdown。判定由 Go 生成，本地文件留在浏览器中。见[命令和示例](../docs/SCREENING.md)。

## 阅读对照

打开工作台后，浏览器并行读取主对照原文、两份方案、两份 export 原文和 `imaging-access.json`，然后绘制。`#compare` 可把已加载对照格式化成中文 Markdown 简报并复制、下载，或用「打印简报」直接走浏览器 `@media print` 样式打印工程简报，不重算。同一操作栏还可复制「完整简报（Markdown）」或下载 `indigit-sat-full-brief.md`：把已经加载的主对照、四方案权衡表和方案 A 轨道高度 / 升交点地方时扫频摘要组装成一份中文 Markdown。点击时读取当前夹具状态，无需刷新页面。`batch-compare.json` 或任一份扫频夹具尚未读完时，对应小节写「待读取」；读取失败时写「读取失败：」加原因。简报顶部与尾部保留 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`，不写时间戳。窄屏（≤768 px / ≤480 px）下对照区的简报操作栏、多方案权衡与扫频预览会换行收拢，避免按钮挤出卡片或整页横向滚动。打开方案对照时，先用已经加载的方案 A / 方案 B 夹具列出输入参数差异，默认仅差异，可切换全部参数；缺值保持缺失，可复制参数差异 Markdown。打开方案对照时再读取 `batch-compare.json`，显示四套预设方案的中立权衡表，并可复制「多方案权衡表（Markdown）」或下载 `indigit-sat-batch-compare.csv`。同一区域可选择基准方案与对比方案，查看只读差值并复制该对方案差值 Markdown。同一层再读取 `sweep-altitude.json` 与 `sweep-ltan.json`，显示方案 A 的中立扫频表，并在表上方给出功率裕度、发电和温度包络的纯 SVG 趋势图，可切换轨道高度或升交点地方时。点击趋势图数据点或表格行，或用左右方向键、Home、End 选择已发表工况点；Escape 或清除选中恢复未选中。选中后图表与表格联动高亮，下方详情条列出该点已发表原文。可复制当前扫频 Markdown，或下载 `indigit-sat-sweep-altitude.csv` 或 `indigit-sat-sweep-ltan.csv`。趋势图不插值，missing 处断开。同一层再读取 `sweep-grid-altitude-ltan.json`，显示方案 A 的只读二维权衡矩阵，可切换日照分数、地影时长、功率裕度和本体/帆板温度包络低值，并复制或下载 `indigit-sat-sweep-grid-altitude-ltan.csv`。矩阵只抄已发表格子，缺值保持 missing，不排名。色阶只表示当前指标相对层次；最小与最大用中立标注。点选或键盘选中格子后，下方详情条列出该点已发表原文与诚实边界。夹具存在方案 A 基线参照时，详情条附带中立的格子 − 基线差值；缺值保持缺失，不参与减法。可复制当前矩阵 Markdown，内容随当前指标与选中格同步，并写下源标识、单位、极值标注与 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。`#factors` 可按领域和关键词筛选三十项，命中计数不改授权因素登记。可复制当前筛选摘要 Markdown，也可按当前筛选下载只读 Markdown 或 CSV 工程表；搜索框 Enter 聚焦第一条命中，Esc 清空检索词。`#factors` 的检索词与分组、`#compare` 的四维度聚焦写入只读 hash 查询，刷新后恢复；非法参数回退默认视图。这六份按已经读完的份数显示确定进度。不把因素、工况、地影参考、发射约束、覆盖与重访、星间视线和地球影像算进这次读取，也不等待 `compare.json`。单份文本夹具没有分步，仍是待读取、正在读取或读取失败，不画填充条。glTF 和自然色影像只有在浏览器给出可计算字节时才显示确定进度。悬停或焦点落在已经画出的对照读数上时，浮层只补这一行还没写出的已发表字段。因素和工况按钮在夹具读入之前没有浮层。不把已发表的 carries 或 deficit 涂成通过或失败。第一屏是四张根卡：区域成像、方案对照、依据、方案几何。点开区域成像才是区域、过境、这趟母线，只用已发表的成像访问字段。覆盖与重访在下一层，打开 `#coverage` 才读。星间视线在方案对照下一层，打开 `#isl` 才读。过境是这一次已发表的访问，不是星历预报。这趟母线的瓦特是稳住中点相对巡航姿态，不是轨道平均账本。主对照仍是方案 A 与方案 B，差值标成方案差值，在 `#compare`：先读日照分数、地影时长、发电、功率裕度和温度包络的已发表差值与方向，再看功率裕度、地影能量、温度包络三张卡片。方向只读命令行差值原文的正负，不重算。顶栏常驻「未验证」和「仿真」，说明收在一处。紧邻的「冻结基线与已加载夹具」只读列出方案 A / 方案 B 冻结身份前缀（可展开看完整 `sha256:...`）、三十项授权因素，以及主对照、`batch-compare.json`、`sweep-altitude.json`、`sweep-ltan.json`、`sweep-grid-altitude-ltan.json` 的已加载、待读取或读取失败。打开 `#compare` 后，权衡表、扫频夹具与二维网格夹具读完或失败时，这份摘要跟着更新。摘要保持 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。窄屏（≤480 px）下摘要换行收拢，不撑出顶栏横向滚动。单因素一次看一项，点开才读取那一份原文。过境夹具读失败时，任务卡片显示错误，不编造数字；主对照已读入时 `#compare` 仍可绘制。页面上的按钮和工作区里的「只改一项」按子系统分成五组：轨道与光照、姿态与指向、负载与蓄电池、帆板发电、热控。`#access` 成像过境不在这些组里。分组后仍在下面三十份夹具之间切换：

| 按钮 | 夹具 | 命令 |
|---|---|---|
| 轨道高度 | `compare-altitude.txt` | `--factor altitude`，初态方案 A |
| 升交点地方时 LTAN | `compare-ltan.txt` | `--factor ltan`，初态方案 A |
| 姿态模式 | `compare-attitude.txt` | `--factor attitude`，初态方案 A |
| 帆板指向 | `compare-array-pointing.txt` | `--factor array_pointing`，初态方案 A |
| 蓄电池容量 | `compare-battery.txt` | `--factor battery_capacity`，初态方案 B |
| 可用比例 | `compare-battery-usable-fraction.txt` | `--factor battery_usable_fraction`，初态方案 B。锚点 `#factor-battery_usable_fraction`。分组在「负载与蓄电池」 |
| 充放电效率 | `compare-battery-charge-discharge-efficiency.txt` | `--factor battery_charge_discharge_efficiency`，初态方案 A。锚点 `#factor-battery_charge_discharge_efficiency`。分组在「负载与蓄电池」，排在可用比例之后 |
| 散热面积 | `compare-radiator.txt` | `--factor radiator_area`，初态方案 A |
| 帆板面积 | `compare-array-area.txt` | `--factor array_area`，初态方案 A。锚点 `#factor-array_area` |
| 电池效率 | `compare-array-cell-efficiency.txt` | `--factor array_cell_efficiency`，初态方案 A。锚点 `#factor-array_cell_efficiency` |
| 效率温度系数 | `compare-array-efficiency-temperature-coeff.txt` | `--factor array_efficiency_temperature_coeff`，初态方案 A。锚点 `#factor-array_efficiency_temperature_coeff`。分组在「帆板发电」，排在电池效率之后。浏览器不把这一系数乘进发电 |
| 装填因子 | `compare-array-packing-factor.txt` | `--factor array_packing_factor`，初态方案 A。锚点 `#factor-array_packing_factor` |
| 入射角修正 | `compare-iam.txt` | `--factor iam`，初态方案 A。锚点 `#factor-iam`。分组在「帆板发电」，排在装填因子之后。浏览器不把入射角修正乘进发电，也不重算发电或温度 |
| 寿命末期退化 | `compare-eol.txt` | `--factor eol`，初态方案 A。锚点 `#factor-eol`。分组在「帆板发电」，排在入射角修正之后。浏览器不把寿命末期退化乘进发电，也不重算发电或温度 |
| 线损 | `compare-line-loss.txt` | `--factor line_loss`，初态方案 A。锚点 `#factor-line_loss`。分组在「帆板发电」，排在寿命末期退化之后。浏览器不把线损乘进发电 |
| 设计裕度 | `compare-design-margin.txt` | `--factor design_margin`，初态方案 A。锚点 `#factor-design_margin`。分组在「帆板发电」，排在线损之后。浏览器不把设计裕度乘进发电，也不重算发电或温度 |
| 本体到散热面导热 | `compare-body-radiator-conductance.txt` | `--factor body_radiator_conductance`，初态方案 A。锚点 `#factor-body_radiator_conductance`。分组在「热控」。浏览器不把这一导热写进温度，也不重算温度 |
| 帆板到本体导热 | `compare-array-body-conductance.txt` | `--factor array_body_conductance`，初态方案 A。锚点 `#factor-array_body_conductance`。分组在「热控」末尾。浏览器不把这一导热写进温度，也不重算温度 |
| 帆板太阳吸收率 | `compare-array-solar-absorptance.txt` | `--factor array_solar_absorptance`，初态方案 A。锚点 `#factor-array_solar_absorptance`。分组在「帆板发电」 |
| 基板太阳吸收率 | `compare-array-substrate-solar-absorptance.txt` | `--factor array_substrate_solar_absorptance`，初态方案 A。锚点 `#factor-array_substrate_solar_absorptance`。分组在「帆板发电」，排在帆板太阳吸收率之后 |
| 地影负载 | `compare-eclipse-load.txt` | `--factor eclipse_load`，初态方案 B。锚点 `#factor-eclipse_load` |
| 散热发射率 | `compare-radiator-emissivity.txt` | `--factor radiator_emissivity`，初态方案 A。锚点 `#factor-radiator_emissivity` |
| 太阳吸收率 | `compare-radiator-solar-absorptance.txt` | `--factor radiator_solar_absorptance`，初态方案 A。锚点 `#factor-radiator_solar_absorptance` |
| 地球反照率 | `compare-albedo.txt` | `--factor albedo`，初态方案 A。锚点 `#factor-albedo` |
| 地球红外 | `compare-earth-ir.txt` | `--factor earth_ir`，初态方案 A。锚点 `#factor-earth_ir` |
| 日照负载 | `compare-sunlit-load.txt` | `--factor sunlit_load`，初态方案 B。锚点 `#factor-sunlit_load` |
| 太阳赤纬 | `compare-solar-declination.txt` | `--factor solar_declination`，初态方案 A。锚点 `#factor-solar_declination` |
| 帆板红外发射率 | `compare-array-ir-emissivity.txt` | `--factor array_ir_emissivity`，初态方案 A。锚点 `#factor-array_ir_emissivity`。分组在「热控」 |
| 本体太阳吸收率 | `compare-body-solar-absorptance.txt` | `--factor body_solar_absorptance`，初态方案 A。锚点 `#factor-body_solar_absorptance`。分组在「热控」 |
| 本体红外发射率 | `compare-body-ir-emissivity.txt` | `--factor body_ir_emissivity`，初态方案 A。锚点 `#factor-body_ir_emissivity`。分组在「热控」 |

命名工况另有一节，不占上面三十个按钮。锚点是 `#case-hottest`、`#case-coldest`、`#case-unpowered`。`#cases` 可复制只读摘要 Markdown，或下载 `indigit-sat-cases.md` / `indigit-sat-cases.csv`，只转写已发表字段，并写明 `named_case` 与诚实边界。`#factor-*` 和 `#access` 仍可用。

| 按钮 | 夹具 | 命令 |
|---|---|---|
| 最热 | `case-hottest.txt` | `apply-case --case hottest`，初态方案 A。不改装填因子，不改地影负载 |
| 最冷 | `case-coldest.txt` | `apply-case --case coldest`，初态方案 A。不改两段负载 |
| 整轨断电 | `case-unpowered.txt` | `apply-case --case unpowered`，初态方案 B。只把两段负载设为 0 W，不关发电 |

选中的一份分成四块：瓦特账本（ledger 里单位为 W 的行）、地影能量（命令行 `eclipse_energy` 的焦耳，契约名 `eclipse_joule`）与 `eclipse_verdict`、温度包络，以及 `unchanged_quantities`。被命令行点名的量写成「不变」。没有被点名的差值，包括原文为 0 的格子，仍显示命令行原文。未验证和仿真在顶栏。标记列保留命令行原文。assumed 仍可出现在来源和标记列。浏览器不把功率端口加总，不把焦耳加进功率裕度，不把容量乘可用比例，不把可用比例乘进可用能量，不把充放电效率乘进可用能量，不把电池效率乘进发电，不把装填因子乘进发电，不把入射角修正乘进发电，不把寿命末期退化乘进发电，不把线损乘进发电，不把设计裕度乘进发电，不把帆板太阳吸收率写进热残差，不把基板太阳吸收率写进热残差，不把地球反照率写进包络反照吸收，不把假定地球红外通量写进包络地球红外吸收，不把日照负载与地影负载合成轨道平均负载，不把太阳吸收率写进热流，不把赤纬写进 β，也不重算温度。

## 成像过境

`public/fixtures/imaging-access.json` 是 `sat access` 的原文，方案 B 加 `configs/access/imaging-access-b.json`。区域成像这一枝用这份原文画区域、过境和这趟母线。过境的可见主标签是判定、几何可达、光照差，合同键名在「合同字段」里。页面锚点 `#access` 仍是五拍播放，`#access-region`、`#access-pass`、`#access-bus` 导出同一份 JSON。五拍是分段控件：远景、机动、稳住、放大、拉回，也可以从头播放。网格用已有的 `scheme-b.gltf`。样本之间的姿态和位置插值只用于显示。读数、离底角、光照结论、样本发电和样本功率裕度都取已发表样本。这些瓦特不是轨道平均账本。地面格网标 simulated，足迹分辨率保持缺失。浏览器不另解轨道、姿态或成像几何。地球仍用已发表的 `earth_radius_m`。表面是 NASA Blue Marble 自然色影像，simulated，未验证，贴在轨道几何帧上，不是地固坐标，没有历元，也不标地名。这不是谷歌地球。明暗只按已发表的 `sun_direction_f`。视口里的方向光和补光沿同一方向，补光不跟世界 +Y。地球着色不读这两盏灯。这不是温度，不是地球红外，也不是方案级温度包络。浏览器不另解光照、热或温度。

## 地影参考

`public/fixtures/reference-eclipse.txt` 是 `sat reference-eclipse` 对方案 A 和方案 B 的原文。页面锚点是 `#reference-eclipse`。标记是未验证、仿真 / simulated、参考 / 非权威。它不是三十个单因素按钮之一，也不是三个命名工况之一。浏览器不重算地影。权威地影时长仍是已发表的圆柱本影。地影参考可复制只读摘要 Markdown，或下载 `indigit-sat-reference-eclipse.md` / `indigit-sat-reference-eclipse.csv`，只转写已发表的方案冻结身份、源 SHA-256、圆柱本影时长、参考圆锥本影时长与已发表差值，缺值保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。权威地影时长仍是已发表的圆柱本影，参考圆锥本影单独标记，不写回光照、地影或能量账。这不是阶段 F，也不是飞行预测。浏览器不重算。

## 导热网络

`public/fixtures/compare-conductance-network.txt` 是 `sat compare` 对两条单项导热和已发表线性导热网络的原文。页面锚点是 `#conductance-network`，挂在方案对照的下一层。它不是三十个单因素按钮之一，也不进入首屏读取。浏览器只显示已经发表的温度、发电和地影焦耳，不解这个网络，也不把差值为 0 的量改写成不变。输出标记 simulated，科学状态 unverified。导热网络可复制只读摘要 Markdown，或下载 `indigit-sat-conductance-network.md` / `indigit-sat-conductance-network.csv`，只转写已发表的对照头、两侧方案冻结身份、源 SHA-256、changed_inputs、样本网格身份与对照行，缺值保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。这不是科学验收。浏览器不解这个网络。这份已发表的线性导热网络对照不是第三十一个授权因素，也不是一般 N 节点热网络。这不是议题 #63 的完成。

## 发射约束

`public/fixtures/launch-constraint.txt` 是 `sat launch-constraint` 对两份示例方案的原文。页面锚点是 `#launch`，挂在方案对照的下一层。它不是三十个单因素按钮之一，也不进入首屏读取。浏览器不求解运载能力，不重算入轨，也不改写轨道高度或升交点地方时 LTAN。质量、包络和入轨假定来源是 assumed，输出标记 simulated，科学状态 unverified。发射约束可复制只读摘要 Markdown，或下载 `indigit-sat-launch-constraint.md` / `indigit-sat-launch-constraint.csv`，只转写已发表的质量、包络、入轨高度 / LTAN 一致性结论与方案冻结身份，缺值保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。质量、包络与入轨假定不进入能量账，也不是授权单因素。这不是火箭飞行，也不是运载选型。

## 覆盖与重访

`public/fixtures/coverage.txt` 是 `sat coverage` 对方案 A 与方案 B 的原文。页面锚点是 `#coverage`，挂在区域成像的下一层。它不是三十个单因素按钮之一，也不进入首屏读取，也不是第五张根卡。浏览器不求解覆盖，不重算重访。重访间隔在夹具里是 missing。目标角来源是 assumed，几何覆盖和太阳高度标记 simulated，科学状态 unverified。覆盖与重访可复制只读摘要 Markdown，或下载 `indigit-sat-coverage.md` / `indigit-sat-coverage.csv`，只转写已发表的方案冻结身份、区域几何可达与光照结论、目标太阳高度与重访间隔，未发表保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。高度和 LTAN 仍是方案输入，覆盖不进入能量账，也不是授权因素。这不是星座运行台，也不是星历预报，也不是星间链路。

## 星间视线

`public/fixtures/isl.txt` 是 `sat isl` 对方案 A 与方案 B 的原文。页面锚点是 `#isl`，挂在方案对照的下一层。它不是三十个单因素按钮之一，也不进入首屏读取，也不是第五张根卡。浏览器不求解视线、距离或遮挡。示例距离是 8903637.954640 m，`geometric_los` 是 occulted。ψ 来源是 assumed。历元和地名是 missing。距离和遮挡标记 simulated，科学状态 unverified。星间视线可复制只读摘要 Markdown，或下载 `indigit-sat-isl.md` / `indigit-sat-isl.csv`，只转写已发表的方案冻结身份、源 SHA-256、高度、LTAN、半长轴、倾角，以及链路距离、地球遮挡与几何视线，未发表地名和历元保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。高度和 LTAN 仍是方案输入，视线不进入能量账，也不是授权因素。这不是星座运行台，也不是路由或调度。浏览器不求解距离或地球遮挡。

## 验证清单

`public/fixtures/validation-record.txt` 是 `sat validation-record` 对方案 A 与方案 B 的原文。页面锚点是 `#validation`，挂在依据的下一层。它不是三十个单因素按钮之一，也不进入首屏读取，也不是第五张根卡，也不替换来源和证据。浏览器不计算误差、残差或验证。模型输出标记 simulated，科学状态 unverified。参考测量、误差和不确定度是 missing。已登记文献仍是 input。SAT-REQ-007 未满足，阶段 F 未退出。验证清单可复制只读摘要 Markdown，或下载 `indigit-sat-validation.md` / `indigit-sat-validation.csv`，只转写已发表的台账头、方案冻结身份、源 SHA-256 与每一行已发表量，缺值保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。方案 B 的帆板低值保持 missing。同一已发表量若同时出现在对照表和能量账，两行都保留原文。这份台账不是科学验收。浏览器不计算误差、残差或验证。

## 导出当前对照

顶栏按钮按当前锚点下载页面已经加载的夹具。浏览器不调用 `sat`，不重算，不把屏幕上的数字再解析成新的浮点结果。

| 当前锚点 | 下载 |
|---|---|
| 无锚点、`#compare`，以及瓦特账本、地影能量、温度包络等主对照分区 | `compare.txt` |
| `#factor-<因素>` | 这一因素在 `public/fixtures/` 里的 `compare-factor` 原文。蓄电池是 `compare-battery.txt`，散热面积是 `compare-radiator.txt` |
| `#case-hottest`、`#case-coldest`、`#case-unpowered` | `case-hottest.txt`、`case-coldest.txt`、`case-unpowered.txt` |
| `#access`、`#access-region`、`#access-pass`、`#access-bus` | `imaging-access.json` 原文 |
| `#reference-eclipse` | `reference-eclipse.txt` 原文 |
| `#launch` | `launch-constraint.txt` 原文。只下载已经载入的字节 |
| `#coverage` | `coverage.txt` 原文。只下载已经载入的字节 |
| `#conductance-network` | `compare-conductance-network.txt` 原文。只下载已经载入的字节 |
| `#isl` | `isl.txt` 原文。只下载已经载入的字节 |
| `#validation` | `validation-record.txt` 原文。只下载已经载入的字节 |

夹具没有载入时，按钮仍在键盘顺序里，但不会写出替代内容。成像过境随首屏读入；读失败时不写出替代 JSON。因素、工况、地影参考、发射约束、覆盖与重访、导热网络、星间视线和验证清单只在打开之后才有原文可导出。科学状态保持 `unverified`。顶栏「未验证」保留。`simulated` 标记保留，界面写成「仿真」。

## 键盘

可以只用键盘到达并切换：侧栏「对照」、五组单因素按钮、三份命名工况、「成像过境」、「地影参考」、「发射约束」、「覆盖与重访」、「导热网络」、「星间视线」、「验证清单」，以及顶栏导出。单因素和工况各自是一组标签。组内用左/右或上/下方向键、Home 和 End 切换，选中状态是 `aria-selected`。侧栏当前项是 `aria-current`。成像过境的拍按钮是 `aria-pressed`。焦点用 `:focus-visible` 可见。导出按钮的可访问名称写明将下载哪一份已加载原文。夹具还没载入时按钮仍可聚焦，状态行写明不会写出替代内容。五组的顺序不改。

交互状态见 [docs/WORKBENCH.md](../docs/WORKBENCH.md) 的「交互」一节。根卡和下一层入口是带「打开」的按钮。面包屑的当前项是位置。悬停、按下、选中和不可用各有差别。`#validation` 与发射约束、覆盖与重访、导热网络、星间视线使用同一套阅读：数字一行，缺失、未验证和仿真保持警告色。加载写「正在读取」，尚未读取写「待读取」，二者用强调色。失败写「读取失败」，用警告色。`?` 或 Shift+/ 打开已经接上的快捷键帮助；输入框聚焦时不触发。方案几何的视口标题是方案前缀，左侧节点来自已发表 glTF。方案几何可复制只读摘要 Markdown，或下载 `indigit-sat-geometry.md` / `indigit-sat-geometry.csv`。来源账本可复制只读摘要 Markdown，或下载 `indigit-sat-provenance.md` / `indigit-sat-provenance.csv`。发射约束可复制只读摘要 Markdown，或下载 `indigit-sat-launch-constraint.md` / `indigit-sat-launch-constraint.csv`。覆盖与重访可复制只读摘要 Markdown，或下载 `indigit-sat-coverage.md` / `indigit-sat-coverage.csv`。星间视线可复制只读摘要 Markdown，或下载 `indigit-sat-isl.md` / `indigit-sat-isl.csv`。地影参考可复制只读摘要 Markdown，或下载 `indigit-sat-reference-eclipse.md` / `indigit-sat-reference-eclipse.csv`。验证清单可复制只读摘要 Markdown，或下载 `indigit-sat-validation.md` / `indigit-sat-validation.csv`。`prefers-reduced-motion: reduce` 时过渡是 0 s。
