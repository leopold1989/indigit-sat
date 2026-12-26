# 工程变更日志（非科学验收）

本文件记录**工程结构、门禁与文档**方面的收紧与拆分，便于对照 `cmd/sat/repo_guards_test.go`、`cmd/sat/repo_round_splits_test.go`、`cmd/sat/repo_round_splits_late_test.go`、`cmd/sat/repo_test_guards_test.go` 与 `docs/ARCHITECTURE.md`。条目不表示物理模型已验证，也不表示 SAT-REQ-007 满足或阶段 F 退出。数值输出仍标记 **simulated**，科学状态 **unverified**。

格式：按轮次（quality round）简述；详细模块列表见 [WORKBENCH_V4.md](WORKBENCH_V4.md) 与各轮合并提交说明。

## 第七十轮（PR #551 / PR #553 / #554）

### 阶段三收官 — 高水位 Go 测试拆分与文档同步（#554）

- 把 `cmd/sat/repo_guards_test.go`（**643** 行）的历史轮次拆分登记迁至 `repo_round_splits_test.go` 与 `repo_round_splits_late_test.go`，并登记第七十轮 Stage 1/2 共 **16** 个拆分文件于 `TestRound70StageSplitSourcesPresent`（Go ≤ **189** 行、TS ≤ **166** 行）；把 `internal/application/sweep_test.go`（**668** 行）拆到 `sweep_test.go` 与 `sweep_test_more_test.go`（各 ≤ **500** 行）。仅改 `cmd/sat/*_test.go`、`internal/application/*_test.go` 与九份核心文档；零生产 Go/TypeScript 行为变化。
- `maxNonTestSourceLines` 仍为 **270**；最长非测试文件为 `internal/application/trade_pack.go`（**259** 行），最长工作台非测试 TS 为 `workbench/src/ui/isl-export.ts`（**244** 行）。
- 同步 `README.md`、`workbench/README.md`、`docs/ARCHITECTURE.md`、`docs/BUILD.md`、`docs/CAPABILITIES.md`、`docs/CHANGELOG.md`、`docs/ROADMAP.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`；修复 `docs/ARCHITECTURE.md` 中重复的诚实边界句。
- 完整收官验证（`gofmt`、`go vet`、`go test -race`、`go test -cover`、工作台五项脚本、双模板 `trade-pack` / `verify-pack`（52/52）与 `doctor`（12/12））已跑。**19** 个 Go 包语句覆盖 **≥ 94.0%**（最低 `internal/models/environment` **93.1%**）。
- 演示包首屏 JS **76,721 B**、主入口 JS **43,016 B**、主 CSS **42,086 B**、懒加载 `three-vendor` **642,039 B**。
- 输出仍标记为 simulated，科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段二 — 拆分紧凑工作台 TypeScript 文件（PR #553 / `e233419`）

- `workbench/src/render-compare.ts` 拆到 **155** 行，新增 `render-compare-key-delta.ts`（**111** 行）。
- `workbench/src/ui/sweep-trend-chart-model.ts` 拆到 **34** 行，新增 `sweep-trend-chart-model-build.ts`（**165** 行）与 `sweep-trend-chart-model-types.ts`（**84** 行）。
- `workbench/src/gltf-view.ts` 拆到 **166** 行，新增 `gltf-view-mount-load.ts`（**136** 行）与 `gltf-view-mount-lifecycle.ts`（**102** 行）。
- 上述 **8** 个文件均 ≤ **166** 物理行（`bufio.Scanner`）。首屏预加载 JS **76,721 B**，主入口 JS **43,016 B**，主 CSS **42,086 B**，懒加载 `three-vendor` **642,039 B**。诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段一 — 拆分紧凑 Go 文件（PR #551 / `ecb4800`）

- `internal/application/scheme_diff.go` 拆到 **79** 行，新增 `scheme_diff_format.go`（**73** 行）与 `scheme_diff_load.go`（**120** 行）。
- `internal/application/run_accepted.go` 拆到 **108** 行，新增 `run_accepted_result.go`（**189** 行）。
- `internal/application/reference.go` 拆到 **120** 行，新增 `reference_format.go`（**63** 行）与 `reference_validate.go`（**89** 行）。
- 上述 **8** 个文件均 ≤ **189** 物理行（`bufio.Scanner`）。诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

## 第六十九轮（PR #545 / PR #547 / #548）

### 阶段三收官 — 全仓非测试源码门禁 300→270（#548）

- 全仓库非测试源码行数上限 **300 → 270**（`TestApplicationAndWorkbenchNonTestSourcesUnderLineLimit` / `maxNonTestSourceLines = 270`；最长非测试文件为 `internal/application/scheme_diff.go`，**262** 行）。
- 登记第六十九轮 Stage 1/2 共 **16** 个拆分文件于 `TestRound69StageSplitSourcesPresent`（Go ≤ **208** 行、TS ≤ **201** 行）。仅改 `cmd/sat/repo_guards_test.go` 与九份核心文档；零生产 Go/TypeScript 行为变化。
- 同步 `README.md`、`workbench/README.md`、`docs/ARCHITECTURE.md`、`docs/BUILD.md`、`docs/CAPABILITIES.md`、`docs/CHANGELOG.md`、`docs/ROADMAP.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`。
- 完整收官验证（`gofmt`、`go vet`、`go test -race`、`go test -cover`、工作台五项脚本、双模板 `trade-pack` / `verify-pack`（52/52）与 `doctor`（12/12））已跑。**20** 个 Go 包语句覆盖均 **≥ 93.1%**（**19** 个 **≥ 94.0%**，最低 `internal/models/environment` **93.1%**）。
- 演示包首屏 JS **76,721 B**、主入口 JS **43,016 B**、主 CSS **42,086 B**、懒加载 `three-vendor` **642,039 B**。
- 诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段二 — 拆分紧凑工作台 TypeScript 文件（PR #547 / `413a2f7`）

- `workbench/src/render-compare-sweep.ts` 拆到 **182** 行，新增 `render-compare-sweep-table.ts`（**78** 行）。
- `workbench/src/ui/geometry-export.ts` 拆到 **115** 行，新增 `geometry-export-markdown.ts`（**142** 行）。
- `workbench/src/ui/access-export-parse.ts` 拆到 **80** 行，新增 `access-export-parse-value.ts`（**52** 行）、`access-export-parse-csv.ts`（**201** 行）与 `access-export-parse-constants.ts`（**1** 行）。
- 上述 **8** 个文件均 ≤ **201** 物理行（`bufio.Scanner`）。首屏预加载 JS **76,721 B**，主入口 JS **43,016 B**，主 CSS **42,086 B**，懒加载 `three-vendor` **642,039 B**。诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段一 — 拆分紧凑 Go 文件（PR #545 / `db2a368`）

- `internal/application/trade_pack_spec.go` 拆到 **208** 行，新增 `trade_pack_spec_artifacts.go`（**71** 行）。
- `internal/application/sweep_grid.go` 拆到 **147** 行，新增 `sweep_grid_axis.go`（**56** 行）与 `sweep_grid_validate.go`（**76** 行）。
- `internal/models/ledger/ledger.go` 拆到 **103** 行，新增 `ledger_audit.go`（**103** 行）与 `ledger_compose.go`（**66** 行）。
- 上述 **8** 个文件均 ≤ **208** 物理行（`bufio.Scanner`）。诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

## 第六十八轮（PR #539 / PR #541 / #542）

### 阶段三收官 — 覆盖补强与文档同步（#542）

- `internal/application` 新增 `round68_coverage_test.go`、`round68_compare_more_test.go`、`round68_sweep_more_test.go`、`round68_sources_more_test.go`、`round68_helpers_more_test.go` 与 `round68_write_publish_test.go`。语句覆盖 **93.1%→94.0%**（**5332/5670**，**≥ 94.0%**）。生产 `.go` 未改。
- `internal/adapters/gltf` 新增 `round68_coverage_test.go`，覆盖已校验方案在 float32 溢出后 JSON 编码失败且不带回半份 glTF。语句覆盖 **93.2%→94.0%**（**110/117**）。仍未覆盖的是 `Bytes` 在 `Validate` 之后的 `Identity` / `Build` / `buildDoc` 错误返回，以及 `buildDoc` 的空缓冲拒绝：已校验方案总能算出冻结身份并生成非空网格缓冲。议题目标 **≥ 95.0%** 需要 **112/117**，在不改生产代码时未达到。生产 `.go` 未改。
- `cmd/sat` 新增 `round68_coverage_test.go`，覆盖扫频解析失败、缺方案、资料包旗标错误与写出路径失败。语句覆盖 **93.2%→96.2%**（**1035/1076**，**≥ 94.5%**）。生产 `.go` 未改。
- `internal/models/environment` 新增 `round68_coverage_test.go`，覆盖晨昏附近夹紧、非有限正弦、有限地方时轨道正午、零长度视线与细化网格哈希。语句覆盖仍为 **93.1%**（**121/130**）。仍未覆盖的 **9** 条是 `Evaluate` 包装 `betaFromLTAN` 超界拒绝（`estimate.go:56`）、`betaFromLTAN` 超出 `[-1, 1]`（`estimate.go:94`）、`OrbitNoon` 法向非单位 / beta 不一致 / 正午归一化失败 / 位置非有限（`link.go:40/45/53/57`）、`EarthBlocksSegment` 视线归一化失败（`link.go:86`），以及 `SampleGrid` 两次 `hasher.Write` 失败（`sample.go:50/53`）。有限角上 `|sin β|` 最多超出 1 约 `2.22e-16`，低于 `1e-8` 拒绝门；`sha256` 的 `Write` 不返回错误。议题目标 **≥ 95.0%** 与全仓 **≥ 94.0%** 下限在不改生产代码时未达到。生产 `.go` 未改。上述测试文件均 ≤ **700** 行，`gofmt` 干净。
- 同步 `README.md`、`workbench/README.md`、`docs/ARCHITECTURE.md`、`docs/BUILD.md`、`docs/CAPABILITIES.md`、`docs/CHANGELOG.md`、`docs/ROADMAP.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`。
- 完整收官验证（`gofmt`、`go vet`、`go test -race`、`go test -cover`、工作台五项脚本、双模板 `trade-pack` / `verify-pack`（52/52）与 `doctor`（12/12））已跑。`go test -cover ./...` 显示 **19** 个 Go 包语句覆盖 **≥ 94.0%**，最低仍是 `internal/models/environment` 的 **93.1%**。
- 演示包首屏 JS **76,721 B**、主入口 JS **43,016 B**、主 CSS **42,086 B**、懒加载 `three-vendor` **642,039 B**。
- 零生产 Go / TypeScript 行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段二 — 拆分紧凑工作台 TypeScript 文件（PR #541 / `2b77557`）

- `workbench/src/ui/factors-export.ts` 拆到 **207** 行，新增 `factors-export-published.ts`（**60** 行）。
- `workbench/src/render-tree.ts` 拆到 **91** 行，新增 `render-tree-controller.ts`（**171** 行）。
- `workbench/src/access-view.ts` 拆到 **228** 行，新增 `access-view-mount-lifecycle.ts`（**106** 行）与 `access-view-mount-mesh.ts`（**69** 行）。
- 上述 **7** 个文件均 ≤ **228** 物理行（`bufio.Scanner`）。首屏预加载 JS **76,721 B**（`< 80,000 B`），主入口 JS **43,016 B**（`< 45,000 B`），主 CSS **42,086 B**（`<= 46,080 B`），懒加载 `three-vendor` **642,039 B**（`<= 716,800 B`）。诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段一 — 拆分紧凑 Go 文件（PR #539 / `23e08f9`）

- `internal/application/compare_zip.go` 拆到 **44** 行，新增 `compare_zip_ledger.go`（**130** 行）与 `compare_zip_rows.go`（**112** 行）。
- `internal/models/imaging/sample.go` 拆到 **79** 行，新增 `sample_access.go`（**93** 行）与 `sample_eval.go`（**114** 行）。
- `internal/models/imaging/build.go` 拆到 **189** 行，新增 `build_request.go`（**90** 行）。
- 上述 **8** 个文件均 ≤ **189** 物理行（`bufio.Scanner`）。诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

## 第六十七轮（PR #533 / PR #535 / #536）

### 阶段三收官 — `configs/packs`、`configs/schemes` 与 `internal/models/power` 覆盖与文档同步（#536）

- `configs/packs` 新增 `presets_lookup_test.go`，覆盖未知资料包预设拒绝、规范文件名、独立副本，以及同包测试把 `presetFS` 换成空 `embed.FS` 后的嵌入读取失败路径。语句覆盖 **92.3%→100.0%**（**13/13**，**≥ 95.0%**）。生产 `.go` 未改。
- `configs/schemes` 新增 `presets_embed_error_test.go`，覆盖同包测试把 `presetFS` 换成空 `embed.FS` 后的嵌入读取失败路径。语句覆盖 **92.3%→100.0%**（**13/13**，**≥ 95.0%**）。生产 `.go` 未改。
- `internal/models/power` 新增 `round67_coverage_test.go`，覆盖轨道平均、样本发电与温度修正路径上的贡献失败、共同因子不一致、入射角修正非有限、线损后非有限，以及温度系数不一致。语句覆盖 **92.5%→99.2%**（**253/255**，**≥ 94.0%**）。仍未覆盖的是 `EclipseGenerationEnergyJ` 里地影样本 `contributionW` 的错误返回（`power.go:108`）与地影发电能量非有限拒绝（`power.go:119`）：当前模型地影样本贡献恒为 0 W，这两条在不改生产代码时不可达。生产 `.go` 未改。上述测试文件均 ≤ **700** 行，`gofmt` 干净。
- 同步 `README.md`、`workbench/README.md`、`docs/ARCHITECTURE.md`、`docs/BUILD.md`、`docs/CAPABILITIES.md`、`docs/CHANGELOG.md`、`docs/ROADMAP.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`。
- 完整收官验证（`gofmt`、`go vet`、`go test -race`、`go test -cover`、工作台五项脚本、双模板 `trade-pack` / `verify-pack`（52/52）与 `doctor`（12/12））通过。
- **20** 个 Go 包语句覆盖均 **≥ 93.1%**（最低 `internal/application` 与 `internal/models/environment` **93.1%**；`configs/packs` 与 `configs/schemes` **100.0%**；`internal/models/power` **99.2%**）。
- 演示包首屏 JS **76,719 B**、主入口 JS **43,014 B**、主 CSS **42,086 B**、懒加载 `three-vendor` **642,039 B**。
- 零生产 Go / TypeScript 行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段二 — 拆分紧凑工作台 TypeScript 文件（PR #535 / `6288803`）

- `workbench/src/ui/launch-export.ts` **274 → 76** 行，新增 `launch-export-constants.ts`（**88** 行）、`launch-export-normalize.ts`（**31** 行）、`launch-export-markdown.ts`（**44** 行）、`launch-export-csv.ts`（**62** 行）。
- `workbench/src/export-view.ts` **272 → 61** 行，新增 `export-view-types.ts`（**41** 行）、`export-view-files.ts`（**53** 行）、`export-view-resolve.ts`（**160** 行）。
- `workbench/src/ui/coverage-export.ts` **272 → 19** 行，新增 `coverage-export-constants.ts`（**10** 行）、`coverage-export-markdown.ts`（**81** 行）、`coverage-export-csv.ts`（**186** 行）。
- 上述 **13** 个文件均 ≤ **186** 实际行，循环依赖 **0**。首屏预加载 JS **76,719 B**（`< 80,000 B`），主入口 JS **43,014 B**（`< 45,000 B`），主 CSS **42,086 B**（`<= 46,080 B`），懒加载 `three-vendor` **642,039 B**（`<= 716,800 B`）。诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段一 — 拆分紧凑 Go 文件（PR #533 / `6162b22`）

- `internal/models/thermal/array_body.go` **282 → 56** 行，新增 `array_body_coupled.go`（**235** 行）。
- `internal/application/report.go` **281 → 139** 行，新增 `report_types.go`（**91** 行）、`report_compare_quantity.go`（**54** 行）。
- `internal/application/doctor_checks.go` **275 → 124** 行，新增 `doctor_checks_fixture.go`（**159** 行）。
- 上述 **7** 个文件均 ≤ **235** 行。AST 与 `go doc -all` 与拆分前一致。诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

## 第六十六轮（PR #527 / PR #529 / #530）

### 阶段三收官 — `internal/application` 覆盖与文档同步（#530）

- `internal/application` 新增 `round66_validate_coverage_test.go`、`round66_factor_coverage_test.go`、`round66_tradepack_coverage_test.go`、`round66_doctor_coverage_test.go` 与 `round66_more_coverage_test.go`，覆盖方案诊断空路径与不可读文件、校验格式边界、单因素派生拒绝句、资料包路径与清单边界、演示包自检辅助与体积预算。语句覆盖 **91.4%→93.1%**（**5276/5670**，**≥ 93.0%**）。生产 `.go` 未改。上述测试文件均 ≤ **700** 行，`gofmt` 干净。
- 同步 `README.md`、`workbench/README.md`、`docs/ARCHITECTURE.md`、`docs/BUILD.md`、`docs/CAPABILITIES.md`、`docs/CHANGELOG.md`、`docs/ROADMAP.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`。
- 完整收官验证（`gofmt`、`go vet`、`go test -race`、`go test -cover`、工作台五项脚本、双模板 `trade-pack` / `verify-pack`（52/52）与 `doctor`（12/12））通过。
- **20** 个 Go 包语句覆盖均 **≥ 92.3%**（最低 `configs/packs` 与 `configs/schemes` **92.3%**；`internal/application` **93.1%**）。
- 演示包首屏 JS **76,719 B**、主入口 JS **43,014 B**、主 CSS **42,086 B**、懒加载 `three-vendor` **642,039 B**。
- 零生产 Go / TypeScript 行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段二 — 拆分紧凑工作台 TypeScript 文件（PR #529 / `e971377`）

- `workbench/src/render-factors-section.ts` **289 → 195** 行，新增 `render-factors-tabs.ts`（**45** 行）、`render-factors-filter.ts`（**85** 行）、`render-factors-actions.ts`（**83** 行）。
- `workbench/src/ui/shortcut-help.ts` **275 → 202** 行，新增 `shortcut-help-bindings.ts`（**45** 行）、`shortcut-help-focus.ts`（**39** 行）。
- `workbench/src/ui/reference-eclipse-export.ts` **274 → 83** 行，新增 `reference-eclipse-export-parse.ts`（**79** 行）、`reference-eclipse-export-csv.ts`（**95** 行）、`reference-eclipse-export-markdown.ts`（**45** 行）。
- 上述 **11** 个文件均 ≤ **202** 行。首屏预加载 JS **76,719 B**（`< 80,000 B`），主入口 JS **43,014 B**（`< 45,000 B`），主 CSS **42,086 B**（`<= 46,080 B`），懒加载 `three-vendor` **642,039 B**（`<= 716,800 B`）。诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段一 — 拆分紧凑 Go 文件（PR #527 / `f274696`）

- `internal/core/scheme.go` **289 → 116** 行，新增 `scheme_assumptions.go`（**115** 行）、`scheme_geometry.go`（**60** 行）。
- `internal/application/doctor_dist.go` **288 → 114** 行，新增 `doctor_dist_budget.go`（**88** 行）、`doctor_dist_fixtures.go`（**101** 行）。
- `internal/models/thermal/thermal.go` **287 → 108** 行，新增 `thermal_heat.go`（**126** 行）、`thermal_isolated.go`（**73** 行）。
- 上述 **9** 个文件均 ≤ **126** 行。诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

## 第六十五轮（PR #521 / PR #523 / #524）

### 阶段三收官 — `for await` 正则边界、glTF 覆盖与文档同步（#524）

- `cmd/sat/repo_workbench_guards_test.go`：跟踪 `for await` 两词序列。`for await (const x of xs) /["']/.test(x)` 的 `)` 关闭控制语句，其后允许正则字面量；普通 `await (a + b) / c` 仍按除法。`TestWorkbenchSuppressionDetection` 覆盖上述回归，以及嵌套括号 `for await (const x of (xs)) /["']/`。文件 **435** 行，≤ **700**，`gofmt` 干净。
- `internal/adapters/gltf` 新增 `gltf_error_test.go`，覆盖 `Bytes` 拒绝无效方案、`WriteFile` 父目录缺失、`buildDoc` 空法向与非法索引。语句覆盖 **90.6%→93.2%**。生产 `.go` 未改。
- 同步 `README.md`、`workbench/README.md`、`docs/ARCHITECTURE.md`、`docs/BUILD.md`、`docs/CAPABILITIES.md`、`docs/CHANGELOG.md`、`docs/ROADMAP.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`。
- 完整收官验证（`gofmt`、`go vet`、`go test -race`、`go test -cover`、工作台五项脚本、双模板 `trade-pack` / `verify-pack`（52/52）与 `doctor`（12/12））通过。
- **20** 个 Go 包语句覆盖均 **≥ 90%**（最低 `internal/application` **91.4%**；`internal/adapters/gltf` **93.2%**）。
- 演示包首屏 JS **76,719 B**、主入口 JS **43,014 B**、主 CSS **42,086 B**、懒加载 `three-vendor` **642,039 B**。
- 零生产 Go / TypeScript 行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段二 — 拆分紧凑工作台 TypeScript 文件（PR #523 / `8541b1d`）

- `workbench/src/render-cases-view.ts` **292 → 140** 行，新增 `render-cases-export.ts`（**62** 行）、`render-cases-panel.ts`（**82** 行）、`render-cases-keys.ts`（**24** 行）。
- `workbench/src/render-view.ts` **290 → 150** 行，新增 `render-view-export.ts`（**48** 行）、`render-view-secondary.ts`（**129** 行）。
- `workbench/src/access-view-math.ts` **290 → 171** 行，新增 `access-view-math-geom.ts`（**72** 行）、`access-view-math-place.ts`（**75** 行）。
- 首屏预加载 JS **76,719 B**（`< 80,000 B`），主入口 JS **43,014 B**（`< 45,000 B`），主 CSS **42,086 B**（`<= 46,080 B`），懒加载 `three-vendor` **642,039 B**（`<= 716,800 B`）。诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段一 — 拆分紧凑 application Go 文件（PR #521 / `d112523`）

- `internal/application/trade_pack_build.go` **297 → 173** 行，新增 `trade_pack_build_load.go`（**129** 行）。
- `internal/application/batch_compare.go` **297 → 115** 行，新增 `batch_compare_row.go`（**71** 行）、`batch_compare_format.go`（**123** 行）。
- `internal/application/trade_pack_summary.go` **293 → 173** 行，新增 `trade_pack_summary_format.go`（**128** 行）。诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

## 第六十四轮（PR #515 / PR #517 / #518）

### 阶段三收官 — 工作台扫描器正则边界与文档同步（#518）

- `cmd/sat/repo_workbench_guards_test.go`：跟踪括号栈。匹配的 `(` 若紧跟 `if` / `while` / `for` / `with`，其 `)` 之后允许正则字面量；普通表达式 `)` 如 `(a + b) / c` 与 `fn(x) / 2` 仍按除法。`satisfies` 加入正则前置关键字。`TestWorkbenchSuppressionDetection` 覆盖 `if (ok) /["']/g.test(s)`、`while` / `for` / `with`、嵌套括号 `if ((a + b) > 0) /["']/`、`x satisfies /["']/`，以及上述除法负例。文件 **426** 行，≤ **700**，`gofmt` 干净。
- 同步 `README.md`、`workbench/README.md`、`docs/ARCHITECTURE.md`、`docs/BUILD.md`、`docs/CAPABILITIES.md`、`docs/CHANGELOG.md`、`docs/ROADMAP.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`。
- 完整收官验证（`gofmt`、`go vet`、`go test -race`、`go test -cover`、工作台五项脚本、双模板 `trade-pack` / `verify-pack`（52/52）与 `doctor`（12/12））通过。
- **20** 个 Go 包语句覆盖均 **≥ 90%**（最低 `internal/adapters/gltf` **90.6%**）。
- 演示包首屏 JS **76,850 B**、主入口 JS **43,145 B**、主 CSS **42,086 B**。
- 零生产 Go / TypeScript 行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段二 — 纯逻辑工作台模块直接单测（PR #517 / `9b8ad60`）

- 新增 `workbench/src/check-unit-pure-parse.ts`（**212** 行）与 `check-unit-pure-display.ts`（**240** 行），直接覆盖 **9** 个原先没有直接单测的纯逻辑模块：`sweep-grid-matrix.ts`、`sweep-grid-metrics.ts`、`parse-compare-rows.ts`、`parse-access-nodes.ts`、`ui/access-export-parse-fields.ts`、`ui/scheme-input-diff-fields.ts`、`ui/sweep-detail-honesty.ts`、`audit-keys.ts`、`labels-first.ts`。
- 接入 `npm run check-unit`（**209** 条断言）。生产 TypeScript 未改。诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段一 — 拆分 `render-access.ts` 与 `states-responsive.css`（PR #515 / `06c3795`）

- `workbench/src/render-access.ts` **300 → 184** 行，新增 `render-access-helpers.ts`（**120** 行）。
- `workbench/src/styles/states-responsive.css` **393 → 259** 行，新增 `styles/responsive.css`（**134** 行）。
- 主 CSS **42,086 B** 逐字节一致；首屏 JS **76,850 B**、主入口 JS **43,145 B** 不变。诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

## 第六十三轮（PR #509 / PR #511 / #512）

### 阶段三收官 — 工作台零抑制护栏与文档同步（#512）

- `cmd/sat/repo_workbench_guards_test.go`：新增 `TestWorkbenchSourcesContainNoLintOrTsSuppressions`，扫描 `workbench/src/` 下 `.ts` / `.tsx` / `.js` / `.mjs` / `.cjs`，识别 `//` 与 `/* ... */` 注释并跳过字符串、模板字面量与正则字面量，禁止 `eslint-disable` / `@ts-ignore` / `@ts-expect-error` / `@ts-nocheck`；扫描计数 `> 0`；违规按路径与行号排序列出。另增 `TestWorkbenchSuppressionDetection` 验证普通注释、字符串字面量、含引号或斜杠的正则，以及除法表达式不误报。`TestWorkbenchSuppressionNoBlindSpots` 在 `csv.ts` 等真实源文件的代码行后插入 `// @ts-ignore` 并要求检出。
- 同步 `README.md`、`docs/BUILD.md`、`docs/CAPABILITIES.md`、`docs/ROADMAP.md`，以及既有收官文档 `docs/ARCHITECTURE.md`、`docs/CHANGELOG.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`、`workbench/README.md`。议题列出的 `docs/DEVELOPMENT.md`、`docs/INDEX.md`、`docs/PROJECT_SPEC.md` 不在本仓库中，未新建。
- 完整收官验证（`gofmt`、`go vet`、`go test -race`、`go test -cover`、工作台五项脚本、双模板 `trade-pack` / `verify-pack`（52/52）与 `doctor`（12/12））通过。
- **20** 个 Go 包语句覆盖均 **≥ 90%**（最低 `internal/adapters/gltf` **90.6%**）。
- 零行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段二 — `internal/application` 单测补强（PR #511 / `fc21f90`）

- `internal/application` 语句覆盖 **86.0% → 91.4%**。
- **20** 个 Go 包语句覆盖均 **≥ 90%**（最低 `internal/adapters/gltf` **90.6%**）。
- 仅测试改动；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段一 — `environment`、`geometry`、`atomicfile` 单测补强（PR #509 / `85b5b00`）

- `internal/models/environment` 语句覆盖 **89.2% → 93.1%**；`internal/models/geometry` **89.2% → 99.2%**；`internal/adapters/atomicfile` **87.0% → 95.7%**。
- 仅测试改动；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

## 第六十二轮（PR #503 / PR #505 / #506）

### 阶段三收官 — Go 零 nolint 护栏与文档同步（#506）

- `cmd/sat/repo_test_guards_test.go`：新增 `TestGoSourcesContainNoLintSuppressions`，扫描 `cmd/`、`internal/`、`configs/` 下有效 `.go` 文件（跳过 `testdata` 与 `goFileNameIgnoredByGo` 忽略名），用 `go/parser`（`parser.ParseComments`）仅检查 AST 注释节点，禁止 `nolint` / `lint:ignore` 豁免；每根目录计数 `> 0`；违规按路径与行号一次性列出。另增 `TestLintSuppressionCommentDetection` 验证字符串字面量不误报。
- 同步 `README.md`、`docs/ARCHITECTURE.md`、`docs/CAPABILITIES.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`、`workbench/README.md`。
- 完整收官验证（`gofmt`、`go vet`、`go test -race`、工作台五项脚本、双模板 `trade-pack` / `verify-pack`（52/52）与 `doctor`（12/12））通过。
- 零行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段二 — `attitude`、`thermal`、`schemejson` 单测补强（PR #505 / `f8a53f6`）

- `internal/models/attitude` 语句覆盖 **81.0% → 95.2%**；`internal/models/thermal` **81.5% → 96.2%**；`internal/adapters/schemejson` **83.3% → 100.0%**。
- **20** 个 Go 包语句覆盖均 **≥ 85%**（最低 `internal/application` **86.0%**）。
- 仅测试改动；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段一 — `configs/schemes`、`arraypoint`、`atomicfile` 单测补强（PR #503 / `3b25b91`）

- `configs/schemes` 语句覆盖 **76.9% → 92.3%**；`internal/models/arraypoint` **76.9% → 100.0%**；`internal/adapters/atomicfile` **78.3% → 87.0%**。
- 仅测试改动；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

## 第六十一轮（PR #497 / PR #499 / #500）

### 阶段三收官 — 扩展 Go 包测试存在门禁与文档同步（#500）

- `cmd/sat/repo_test_guards_test.go`：`TestEveryGoPackageHasTestFiles` 扫描范围扩至 `cmd/`、`internal/` 与 `configs/`（含 `configs/packs`、`configs/schemes`）；跳过 `testdata` 目录；分类 `.go` / `*_test.go` 时忽略以 `_` 或 `.` 开头的文件名；对 `cmd`、`internal`、`configs` 各自断言包数 `> 0`；一次性按字典序列出全部缺测包目录。
- 同步 `README.md`、`docs/ARCHITECTURE.md`、`docs/CAPABILITIES.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`、`workbench/README.md`。
- 完整收官验证（`gofmt`、`go vet`、`go test -race`、工作台五项脚本、双模板 `trade-pack` / `verify-pack`（52/52）与 `doctor`（12/12））通过。
- 零行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段二 — `internal/core`、`environment`、`power` 单测补强（PR #499 / `aafee2b`）

- `internal/core` 语句覆盖 **73.8% → 95.8%**；`internal/models/environment` **73.8% → 89.2%**；`internal/models/power` **74.1% → 92.5%**。
- **20** 个 Go 包语句覆盖均 **> 75%**。
- 仅测试改动；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段一 — `internal/models/battery` 与 `ledger` 单测补强（PR #497 / `38c1ad4`）

- `internal/models/battery` 语句覆盖 **71.7% → 98.3%**；`internal/models/ledger` **73.4% → 100.0%**。
- 仅测试改动；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

## 第六十轮（PR #491 / PR #493 / #494）

### 阶段三收官 — Go 包测试存在门禁与文档同步（#494）

- `cmd/sat/repo_test_guards_test.go`：新增 `TestEveryGoPackageHasTestFiles`，遍历 `cmd/` 与 `internal/` 中含至少一个非测试 `.go` 文件的包目录，断言各目录均含 `*_test.go`，并对扫描到的包数断言 `count > 0`。
- 同步 `README.md`、`docs/ARCHITECTURE.md`、`docs/CAPABILITIES.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`、`workbench/README.md`。
- 完整收官验证（`gofmt`、`go vet`、`go test -race`、工作台五项脚本、双模板 `trade-pack` / `verify-pack`（52/52）与 `doctor`（12/12））通过。
- 零行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段二 — `internal/models/imaging` 单测补强（PR #493 / `04de8f6`）

- 新增 **7** 份同包 `*_test.go`（`request_helpers_test.go`、`build_publish_test.go`、`build_errors_test.go`、`frame_ops_test.go`、`quat_ops_test.go`、`sample_access_test.go`、`visuals_ops_test.go`）；`go test -cover ./internal/models/imaging` 语句覆盖 **37.2% → 95.1%**。
- 仅测试改动；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段一 — 清零 Go 包 `[no test files]`（PR #491 / `ceff0fa`）

- `internal/adapters/accessjson/load_test.go`：`internal/adapters/accessjson` 语句覆盖 **0.0% → 100.0%**。
- `internal/math/vec_ops_test.go`：`internal/math` 语句覆盖 **58.3% → 100.0%**。
- `go test ./...` 下 **20** 个 Go 包均含测试文件，`[no test files]` 为 **0**。
- 仅测试改动；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

## 第五十九轮（PR #485 / PR #487 / #488）

### 阶段三收官 — 护栏计数断言与文档同步（#488）

- `cmd/sat/repo_test_guards_test.go`：`TestGoSourcesAreGofmtClean` 与 `TestWorkbenchStylesheetsUnderLineLimit` 为 `cmd/` / `internal/` / `configs/` 与各 CSS 扫描路径补上非空计数断言，避免空目录静默通过。
- 同步 `README.md`、`docs/ARCHITECTURE.md`、`docs/CAPABILITIES.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`、`workbench/README.md`；`docs/ARCHITECTURE.md` 明确更早轮次历史拆分护栏在 `cmd/sat/repo_guards_test.go` 登记。
- 零行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段二 — 清零 Go 测试 `gofmt` 漂移并扩展 `repo_test` 护栏（PR #487 / `f9857fc`）

- 对 **19** 个曾 `gofmt` 漂移的 Go 测试文件执行 `gofmt`（`gofmt -l cmd internal configs` 为空）。
- `cmd/sat/repo_test_guards_test.go` 新增 `TestGoSourcesAreGofmtClean`（`go/format`）、`TestWorkbenchStylesheetsUnderLineLimit`（`workbench/src/` 全部 `.css` ≤ **400** 行）、`TestRound59Stage1StylesSplitPresent` 与 `TestWorkbenchCheckSourcesUnderLineLimit`（`check-*.ts` ≤ **600** 行）。
- 零行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段一 — `styles.css` 按级联顺序拆分（PR #485 / `3416979`）

- 将原 **2,111** 行 `workbench/src/styles.css` 降为 **8** 行 `@import` 入口 + `workbench/src/styles/` 下 **8** 个有序分片（`tokens.css`、`layout.css`、`tables-cards.css`、`charts-grid.css`、`viewport-audit.css`、`compare.css`、`states-responsive.css`、`print-motion.css`，各 ≤ **400** 行）；拼接 CSS 与 Vite 演示包主 CSS（**42,086 B** ≤ **46,080 B**）逐字节一致。
- 零行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

## 第五十八轮（#478 / #480 / #482）

### 阶段三收官 — 全仓 Go 测试文件 ≤700 行门禁（#482）

- 新增 `cmd/sat/repo_test_guards_test.go`：`TestGoTestSourcesUnderLineLimit` 递归检查 `cmd/`、`internal/`、`configs/` 下全部 `*_test.go`（≤ **700** 行，`bufio.Scanner` 行计数语义与 `repo_guards_test.go` 一致）。
- 登记第五十八轮 Stage 1/2 拆分测试至 `TestRound58StageSplitTestsPresent`（**39** 个文件，各 ≤ **700** 行）。
- 同步 `README.md`、`docs/ARCHITECTURE.md`、`docs/CAPABILITIES.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`、`workbench/README.md`。
- 零行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段二 — 剩余 7 个 >700 行 Go 测试文件拆分（#480 / PR #481）

- `ports_contract_test.go`、`cli_compare_test.go`、`cli_pack_test.go`、`factor_radiator_optics_test.go`、`factor_power_stack_test.go`、`benchmark_test.go`、`factor_array_power_test.go` 等同包拆成多个 `*_test.go`（各 ≤ **700** 行；测试与 `Benchmark*` 名称集与拆分前一致）。
- 零行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段一 — 五个最大 `cmd/sat` 测试文件拆分（#478 / PR #479）

- `cli_audit_test.go`、`cli_compare_factor_test.go`、`cli_sweep_test.go`、`e2e_determinism_test.go`、`cli_scheme_test.go` 按子命令职责拆成同包 `*_test.go`（各 ≤ **700** 行；`go test ./cmd/sat -list` 名称集与拆分前一致）。
- 零行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

## 第五十七轮（#473 / #475 / #476）

### 阶段三收官 — 全仓非测试源码门禁 350→300（#476）

- 全仓库非测试源码行数上限 **350 → 300**（`TestApplicationAndWorkbenchNonTestSourcesUnderLineLimit`；最长非测试文件为 `workbench/src/render-access.ts`，恰好 **300** 行）。
- 登记第五十七轮 Stage 1/2 拆分文件至 `TestRound57StageSplitSourcesPresent`（各 ≤ **260** 行）。
- 同步 `README.md`、`docs/ARCHITECTURE.md`、`docs/CAPABILITIES.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`、`workbench/README.md`。
- 零行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

## 第五十六轮（#466 / #468 / #470）

### 阶段三收官 — 工作台最后 6 个 >350 行非测试 TS 拆分与全仓门禁 400→350（#470）

- 将 `parse-access.ts`、`types.ts`、`render-audit.ts`、`render-factors-view.ts`、`ui/conductance-network-export-parse.ts`、`render-view.ts` 按职责拆成门面与同目录子模块（各 ≤ **300** 行，见 `TestRound56StageSplitSourcesPresent`）。
- 全仓库非测试源码行数上限 **400 → 350**（`TestApplicationAndWorkbenchNonTestSourcesUnderLineLimit`）。
- 归并第五十六轮防漂移测试至 `TestRound56StageSplitSourcesPresent`（阶段一 `check-fixtures-*.ts` 各 ≤ **600** 行；阶段二 8 份 Go 拆分与阶段三工作台拆分各 ≤ **300** 行）。
- 同步 `README.md`、`docs/ARCHITECTURE.md`、`docs/CAPABILITIES.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`、`workbench/README.md`。
- 演示包首屏 JS **76,846 B**、主入口 **43,141 B**、主 CSS **42,086 B** 无实质回退。
- 零行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段二 — Go 非测试源码最后 7 个 >350 行文件拆分（#468）

- `factor*.go`、`sweep_grid.go`、`trade_pack_diff.go`、`scheme_summary.go`、`cmd/sat/flags.go`、`internal/models/power/power.go` 等拆成同包辅助文件（各 ≤ **300** 行，登记于 `TestRound56StageSplitSourcesPresent`）。
- 零行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段一 — `check-fixtures.ts` 按领域拆解（#466）

- `workbench/src/check-fixtures.ts` 降为 **32** 行入口 + `check-fixtures-shared.ts` 与 **13** 个 `check-fixtures-*.ts` 领域模块（各 ≤ **600** 行；`check-` 前缀不计入生产包与非测试扫描）。
- 零断言丢失；零工作台生产源码改动。SAT-REQ-007: not_satisfied。Stage F: not_met。

## 第五十五轮（#460 / #462 / #464）

### 阶段一 — Go CLI 与 `application_test` 测试拆解（#460）

- `cmd/sat/main_test.go` 拆为领域 `cli_*_test.go` 套件与 `repo_guards_test.go` 门禁（全仓 ≤ **400** 行非测试源码等仍在 `repo_guards_test.go`）。
- `internal/application/application_test.go` 拆为按因素/主题的 `factor_*_test.go` 与瘦身后的 `application_test.go` 编排。
- 零行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段三收官 — `check-unit.ts` 拆解与文档同步（#464）

- `workbench/src/check-unit.ts` 降为 ≤ **400** 行入口，按领域执行 `workbench/src/check-unit-*.ts`（`check-` 前缀，不计入 Vite 生产包；`repo_guards_test.go` 自动排除）。
- 十二个领域模块 + `check-unit-shared.ts`，各模块 ≤ **900** 行；**1218** 条 `expect` 与拆分前一致，无 mock 语义不变。
- 演示包首屏 JS **76,837 B**、主入口 **43,141 B**、主 CSS **42,086 B**、`three-vendor` **642,039 B** 无回退。
- 同步 `README.md`、`docs/ARCHITECTURE.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`、`workbench/README.md`：`main_test.go` 门禁表述改为 `repo_guards_test.go`。
- 零行为变化；诚实边界不变。SAT-REQ-007: not_satisfied。Stage F: not_met。

## 第五十四轮（#454 / #456 / #458）

### 阶段三 — 全仓门禁收紧与文档同步（#458）

- 全仓库非测试源码行数上限 **450 → 400**（`TestApplicationAndWorkbenchNonTestSourcesUnderLineLimit`）。
- 归并第五十四轮拆分防漂移测试至单一 `TestRound54StageSplitSourcesPresent`（Go `cmd_analysis*.go` / `gltf*.go` / `report*.go` / `trade_pack_verify*.go` 与工作台 `geometry-export*.ts` / `coverage-export*.ts` / `cases-export*.ts` 各 ≤ **320** 行）。
- 同步 `README.md`、`docs/ARCHITECTURE.md`、`docs/CAPABILITIES.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`、`docs/CHANGELOG.md` 与 `workbench/README.md`。
- 零行为变化；输出仍标记 simulated，科学状态 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段二 — 拆解工作台 geometry / coverage / cases 导出（#456）

- `workbench/src/ui/geometry-export.ts` 拆出纯解析 `geometry-export-parse.ts`（侧身份、已发表值与 CSV 行）。
- `workbench/src/ui/coverage-export.ts` 拆出纯解析 `coverage-export-parse.ts`（`parseCoverageReport` 归一）。
- `workbench/src/ui/cases-export.ts` 拆出纯解析 `cases-export-parse.ts`（三槽位工况与对照量）。
- 上述 6 个文件每个 ≤ **320** 行（`TestRound54Stage2WorkbenchSplitSourcesPresent`）。全仓上限 `maxNonTestSourceLines` 本阶段仍保持 **450**。仓库不再存在 >400 行非测试源码。
- 零行为变化；导出符号、Markdown/CSV 字节、首屏预加载与诚实边界保持不变。输出仍标记 simulated，科学状态 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段一 — 拆解 Go 端最后 4 个 >400 行非测试文件（#454）

- `cmd/sat/cmd_analysis.go` 拆出扫频 `cmd_analysis_sweep.go` 与批量对照 `cmd_analysis_batch.go`。
- `internal/adapters/gltf/gltf.go` 拆出网格装配 `gltf_mesh.go` 与缓冲区编码 `gltf_encode.go`。
- `internal/application/report.go` 拆出报告格式化 `report_format.go`。
- `internal/application/trade_pack_verify.go` 拆出核验检查 `trade_pack_verify_checks.go` 与格式化 `trade_pack_verify_format.go`。
- 上述原文件与同包新文件每个 ≤ **320** 行（`TestRound54Stage1GoSplitSourcesPresent`）。全仓上限 `maxNonTestSourceLines` 本阶段仍保持 **450**。Go 端不再存在 >400 行非测试源码。
- 零行为变化；导出符号、CLI、方案 A/B 冻结身份、30 项授权因素、28 个子命令与诚实边界保持不变。输出仍标记 simulated，科学状态 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。

## 第五十三轮（#448 / #450 / #452）

### 阶段三 — 全仓门禁收紧与文档同步（#452）

- 全仓库非测试源码行数上限 **500 → 450**（`TestApplicationAndWorkbenchNonTestSourcesUnderLineLimit`）。
- 归并第五十三轮拆分防漂移测试至单一 `TestRound53StageSplitSourcesPresent`（Go `cases*.go` / `run*.go` / `doctor*.go` 各 ≤ **350** 行；工作台 `main.ts` / `gltf-view.ts` / `provenance.ts` / `access-view.ts` 及其子模块各 ≤ **360** 行）。
- 同步 `README.md`、`docs/ARCHITECTURE.md`、`docs/CAPABILITIES.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`、`docs/CHANGELOG.md` 与 `workbench/README.md`。
- 零行为变化；输出仍标记 simulated，科学状态 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段二 — 工作台最后超长文件拆分（#450）

- `workbench/src/main.ts` 拆出 `main-view-state.ts` 与 `main-three-viewports.ts`。
- `workbench/src/gltf-view.ts` 拆出 `gltf-view-scene.ts` 与 `gltf-view-status.ts`。Three.js 仍仅在方案几何与 `#access` 按需懒加载。
- `workbench/src/provenance.ts` 拆出纯解析 `provenance-parse.ts`。
- `workbench/src/access-view.ts` 拆出 `access-view-scene.ts` 与 `access-view-playback.ts`。
- 上述门面与新子模块每个 ≤ **360** 行（现由 `TestRound53StageSplitSourcesPresent` 登记）。阶段二完成时全仓库非测试源码上限仍为 **500** 行；阶段三（#452）收紧至 **450** 行。
- 导出符号、三维渲染、无障碍焦点、首屏体积预算与诚实边界保持不变。输出仍标记 simulated，科学状态 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。

### 阶段一 — Go 应用层超长文件拆分（#448）

- `internal/application/cases.go` 拆为编排 `cases.go`、套用辅助 `cases_apply.go`、发表门槛 `cases_publish.go`。
- `internal/application/run.go` 拆为公开入口 `run.go`、已校验求解 `run_accepted.go`、细化与适用域 `run_refine.go`。
- `internal/application/doctor.go` 拆为编排 `doctor.go`、检查项 `doctor_checks.go`、报告格式 `doctor_format.go`；`doctor_dist.go` 的资源辅助拆入 `doctor_dist_helpers.go`。
- 上述 `cases*.go`、`run*.go`、`doctor*.go` 非测试文件每个 ≤ **350** 行（现由 `TestRound53StageSplitSourcesPresent` 登记）。阶段一完成时全仓库非测试源码上限仍为 **500** 行；阶段三（#452）收紧至 **450** 行。
- 导出符号、端口契约、方案 A/B 冻结身份与 CLI 输出保持不变。输出仍标记 simulated，科学状态 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。

## 第五十二轮（#442 / #444 / #446）

### 阶段一 — 次级审计与详情视图拆分（#442）

- `#launch` / `#coverage` / `#isl` / `#validation` / `#conductance-network`：`render-secondary.ts` 门面再导出 `render-secondary-launch.ts`、`render-secondary-coverage.ts`、`render-secondary-isl.ts`、`render-secondary-validation.ts`、`render-secondary-network.ts` 与 `render-secondary-shared.ts`。
- `#geometry` 等详情：`render-detail-views.ts` 门面装配 `render-detail-geometry.ts`、`render-detail-basis.ts`、`render-detail-schemes.ts`、`render-detail-chrome.ts` 与 `render-detail-imaging.ts`。
- 懒加载入口仍是 `import("./render-secondary.ts")` 与 `import("./render-detail-views.ts")`。

### 阶段二 — 扫频趋势图与过境导出解析拆分（#444）

- `#compare` 扫频趋势：`sweep-trend-chart-model.ts`（纯数据与坐标模型）+ `sweep-trend-chart.ts`（SVG 装配）。
- `#access` 过境摘要：`access-export-parse.ts`（解析）+ `access-export.ts`（Markdown/CSV 装配）。

### 阶段三 — 全仓门禁收紧与文档同步（#446）

- 全仓库非测试源码行数上限 **550 → 500**（`TestApplicationAndWorkbenchNonTestSourcesUnderLineLimit`）。
- 归并第五十二轮拆分防漂移测试至单一 `TestRound52StageSplitSourcesPresent`（视图、`sweep-trend-chart*`、`access-export*` 各 ≤ **360** 行）。
- 同步 `docs/ARCHITECTURE.md`、`docs/CAPABILITIES.md`、`docs/WORKBENCH.md`、`docs/WORKBENCH_V4.md`、`docs/CHANGELOG.md`、`workbench/README.md` 与根 `README.md`。

## 第五十一轮（#437 / #439 / #440）

### 阶段一 — `#compare` 渲染拆分（#437）

- 将原 `#compare` 对照渲染拆为 `render-compare-lead.ts`、`render-compare-input-diff.ts`、`render-compare-scan.ts`、`render-compare-batch-table.ts`、`render-compare-batch-pair.ts`、`render-compare-batch-logic.ts` 等子模块；门面保留在 `render-compare.ts`。
- 新增拆分门禁：`render-compare*.ts` 每个 ≤ **400 行**（`TestRound51StageSplitSourcesPresent`）。

### 阶段二 — 验证清单与星间视线导出解析拆分（#439）

- `#validation`：`validation-export-parse.ts`（解析）+ `validation-export.ts`（装配）。
- `#isl`：`isl-export-parse.ts`（解析）+ `isl-export.ts`（装配）。
- 新增拆分门禁：`validation-export*.ts` 与 `isl-export*.ts` 每个 ≤ **360 行**（同上测试）。

### 阶段三 — 全仓门禁收紧与文档同步（#440）

- 全仓库非测试源码行数上限 **600 → 550**（`TestApplicationAndWorkbenchNonTestSourcesUnderLineLimit`）。
- 归并第五十一轮拆分防漂移测试至单一 `TestRound51StageSplitSourcesPresent`（对照 ≤ 400、导出 ≤ 360）。
- 同步 `docs/ARCHITECTURE.md`、`docs/CAPABILITIES.md`、`docs/WORKBENCH_V4.md`（本文件与 WORKBENCH 交叉引用）、`docs/WORKBENCH.md`。

## 第五十轮（#431 / #433 / #435）

- `#conductance-network` 导出解析拆至 `conductance-network-export-parse.ts`（工作台拆分文件 ≤ **450** 行）。
- `internal/core/validate.go` 拆为 `validate_assumptions.go`、`validate_primitives.go`（各 ≤ **260** 行）；`validate_split_test.go` 表驱动边界单测。
- 全仓库非测试源码上限 **700 → 600**。

## 第四十九轮（#425 / #427 / #429）

- `render-audit-views.ts` 拆为 `render-cases-view.ts`、`render-factors-view.ts`、`render-audit-shared.ts`。
- `main.ts`、`access-view.ts` 拆出 `main-exports.ts`、`main-secondary-loaders.ts`、`access-view-math.ts`。
- 全仓库非测试源码上限 **800 → 700**；上述六个模块各自 ≤ **700** 行。

## 第四十八轮及更早

- `trade_pack`、`imaging/build`、`compare`、`cmd/sat/main` 等大文件拆分；拆分文件 ≤ **350** 行等历史门禁仍保留在 `repo_guards_test.go`（第五十五轮前在 `main_test.go`）。
- 全仓库非测试源码上限自 **1,000** 行级逐步收紧（见各轮 PR 与 `docs/ARCHITECTURE.md`「工程防漂移门禁」）。