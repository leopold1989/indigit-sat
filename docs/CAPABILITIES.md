# 能力与边界说明（草案）

本文面向小卫星与微小卫星团队，在试用或评估本仓库之前，说明 **indigit-sat** 目前能做什么、不能做什么，以及科学验证处于何种状态。本文为仓库内人工审阅草案；不构成交付承诺，也不替代 [需求草案](REQUIREMENTS.md)、[阶段路线图](ROADMAP.md) 或 [数据合同](DATA_CONTRACT.md) 的正文。

## 产品是什么

indigit-sat 是 **硬件冻结前的早期方案权衡台**，服务对象是小卫星与微小卫星团队。它在设计冻结、采购硬件之前，帮助比较轨道、电源、热和姿态方面的早期方案取舍；每次对照应可回放，每项假设应可追溯。仓库当前处于原型与总体架构设计阶段，第一技术切片聚焦 **太阳同步轨道（SSO）小卫星的能量–轨道–热权衡**：比较轨道高度和升交点地方时 LTAN 对光照、地影、功率裕度和温度包络的早期影响。姿态相关能力在本切片内以冻结的假定姿态模式与帆板指向为主，不是六自由度仿真或姿态控制律。

更完整的产品定位见 [README.md](../README.md) 与 [REQUIREMENTS.md](REQUIREMENTS.md) 中的 SAT-REQ-008。

## 产品不是什么

以下内容需要在一开始就写清楚，避免误用：

- **不是飞行运行控制台**。不提供在轨指令、任务调度、星座运维或实时遥测闭环。
- **不以正面替代 STK 或 GMAT**。不承诺与其等价的精密星历、全场分析或任务级 propagator 能力。
- **不是热有限元、Thermal Desktop 或完整热网络工具**。默认热模型是两个稳态节点（可选第三散热节点与有限线性导热），不是一般多节点网络或飞行热预测。
- **不是运载选型或发射控制台**。发射相关输出只呈现方案里已发表的质量、包络、入轨假定及 Go 写出的一致性结论，浏览器不求解运载能力。

## 数值由谁计算、界面做什么

架构原则是 **物理核心与界面隔离**（见 [ARCHITECTURE.md](ARCHITECTURE.md)）：

| 部分 | 职责 |
|---|---|
| **Go 核心与 `cmd/sat`** | 主数值求解、方案对照、命令行差值、glTF 导出、可复算夹具的发布 |
| **TypeScript 工作台**（`workbench/`） | **只呈现** Go 已写出的对照、夹具与 glTF；播放中的插值仅用于显示 |

浏览器工作台 **不在浏览器内求解** 光照、地影、功率裕度、温度包络或轨道。页面加载的数值应与已发表的命令行输出或 `workbench/public/fixtures/` 中夹具一致；导出功能复制的是已加载夹具原文，不另行重算。首屏树、顶栏与主视图由 `workbench/src/render.ts` 与 `render-view.ts`、`render-tree.ts`、`render-header.ts`、`render-types.ts`、`render-nodes.ts` 等源码子模块组装。`#compare` 对照懒块由 `render-compare.ts` 与 `render-compare-lead.ts`、`render-compare-input-diff.ts`、`render-compare-scan.ts`、`render-compare-batch.ts`、`render-compare-batch-table.ts`、`render-compare-batch-pair.ts`、`render-compare-batch-logic.ts`、`render-compare-sweep.ts`、`render-compare-sweep-grid.ts`、`render-compare-shared.ts` 组装。次级审计懒块由 `render-secondary.ts` 与 `render-secondary-launch.ts`、`render-secondary-coverage.ts`、`render-secondary-isl.ts`、`render-secondary-validation.ts`、`render-secondary-network.ts`、`render-secondary-shared.ts` 组装。详情视图懒块由 `render-detail-views.ts` 与 `render-detail-geometry.ts`、`render-detail-basis.ts`、`render-detail-schemes.ts`、`render-detail-chrome.ts`、`render-detail-imaging.ts` 组装。`#factors` 与 `#cases` 懒块由 `render-audit-views.ts` 与 `render-cases-view.ts`、`render-factors-view.ts`、`render-audit-shared.ts` 组装；`npm run check-demo-bundle` 在 `npm run build:demo` 之后核对首屏预加载 JS 低于 80,000 B、主入口 JS 低于 45,000 B、主 CSS 不超过 46,080 B，且 `three-vendor` 只在方案几何或 `#access` 时懒加载。Go 应用层的一维扫频与二维网格共用装配收在 `internal/application/sweep_common.go`，直接边界单测在 `sweep_common_test.go`；资料包规范校验、写出与装配收在 `internal/application/trade_pack.go` 与 `trade_pack_spec.go`、`trade_pack_build.go`、`trade_pack_assemble.go`，共用 I/O 与核验在 `trade_pack_common.go`，直接边界单测在 `trade_pack_common_test.go` 与 `trade_pack_split_test.go`；电池与账本边界单测在 `internal/models/battery` 与 `internal/models/ledger`（第六十一轮 Stage 1 PR #497 **71.7%→98.3%** / **73.4%→100.0%**）；`internal/core`、`internal/models/environment`、`internal/models/power` 边界单测见第六十一轮 Stage 2 PR #499（**73.8%→95.8%** / **73.8%→89.2%** / **74.1%→92.5%**）；`configs/schemes`、`internal/models/arraypoint` 与 `internal/adapters/atomicfile` 边界单测见第六十二轮 Stage 1 PR #503（**76.9%→92.3%** / **76.9%→100.0%** / **78.3%→87.0%**）；`internal/models/attitude`、`internal/models/thermal` 与 `internal/adapters/schemejson` 边界单测见第六十二轮 Stage 2 PR #505（**81.0%→95.2%** / **81.5%→96.2%** / **83.3%→100.0%**），**20** 包语句覆盖均 **≥ 85%**（最低 `internal/application` **86.0%**）；成像访问序列收在 `internal/models/imaging/build.go` 与 `types.go`、`sample.go`、`visuals.go`，直接边界单测在同包 `*_test.go`（第六十轮 Stage 2 PR #493 语句覆盖 **37.2%→95.1%**）；成像访问 JSON 在 `internal/adapters/accessjson/load_test.go`，向量运算在 `internal/math/vec_ops_test.go`（Stage 1 PR #491 清零全部 **20** 个 Go 包 `[no test files]`）；方案级对照核心收在 `internal/application/compare.go` 与 `compare_classify.go`、`compare_inputs.go`、`compare_zip.go`、`compare_report.go`、`compare_report_sweep.go`，直接边界单测在 `compare_split_test.go`；方案入口校验收在 `internal/core/validate.go` 与 `validate_assumptions.go`、`validate_primitives.go`，直接边界单测在 `validate_split_test.go`；`#conductance-network` 导出解析收在 `workbench/src/ui/conductance-network-export-parse.ts` 与同目录子模块；第五十六轮拆出的 `parse-access-*`、`types-*`、`render-audit-*`、`render-factors-*`、`render-view-*` 由门面与同目录子模块组装；`check-fixtures.ts` 与 `check-fixtures-*.ts` 为夹具检查入口与领域模块；`cmd/sat` 子命令分发收在 `main.go` 与 `cmd_scheme.go`、`cmd_trade_pack.go`、`cmd_analysis.go`、`cmd_run.go`、`cmd_export.go`、`cmd_common.go`、`flags.go`、`flags_sources.go`，`#validation` 与 `#isl` 摘要导出解析分别收在 `workbench/src/ui/validation-export-parse.ts` 与 `isl-export-parse.ts`，装配与按钮条在 `validation-export.ts` / `isl-export.ts`；`#compare` 扫频趋势图坐标模型在 `ui/sweep-trend-chart-model.ts`，SVG 装配在 `sweep-trend-chart.ts`；`#access` 过境摘要解析在 `ui/access-export-parse.ts`，装配在 `access-export.ts`；`cmd/sat/repo_guards_test.go` 对 `cmd/`、`internal/` 与 `workbench/src/` 非测试源码执行 ≤ **300** 行防漂移门禁（第五十七轮 #476 自 **350** 收紧），并对第五十七轮 Stage 1/2 拆分登记 `TestRound57StageSplitSourcesPresent`（各 ≤ **260** 行）；`cmd/sat/repo_test_guards_test.go` 的 `TestGoTestSourcesUnderLineLimit` 对 `cmd/`、`internal/`、`configs/` 全部 `*_test.go` 执行 ≤ **700** 行门禁，第五十八轮 Stage 1/2 拆分登记 `TestRound58StageSplitTestsPresent`（**39** 个文件）；第五十九轮将 `workbench/src/styles.css` 拆为 **8** 行入口与 `styles/` 下 **8** 个分片（各 ≤ **400** 行，见 `TestRound59Stage1StylesSplitPresent`），并新增 `TestGoSourcesAreGofmtClean`、`TestWorkbenchStylesheetsUnderLineLimit` 与 `TestWorkbenchCheckSourcesUnderLineLimit`（`check-*.ts` ≤ **600** 行）；第六十一轮 Stage 3（#500）将 `TestEveryGoPackageHasTestFiles` 扩至 `cmd/`、`internal/` 与 `configs/`（第六十轮 #494 首版仅 `cmd/` / `internal/`）；第六十二轮 Stage 3（#506）新增 `TestGoSourcesContainNoLintSuppressions`（同上扫描范围，禁止 `nolint` / `lint:ignore` 注释）；第六十三轮 Stage 1（PR #509）为 `internal/models/environment`（**89.2%→93.1%**）、`internal/models/geometry`（**89.2%→99.2%**）与 `internal/adapters/atomicfile`（**87.0%→95.7%**）补强单测；Stage 2（PR #511）为 `internal/application`（**86.0%→91.4%**）补强单测，**20** 包语句覆盖均 **≥ 90%**（最低 `internal/adapters/gltf` **90.6%**）；Stage 3（#512）在 `cmd/sat/repo_workbench_guards_test.go` 新增 `TestWorkbenchSourcesContainNoLintOrTsSuppressions`，扫描 `workbench/src/` 下 `.ts` / `.tsx` / `.js` / `.mjs` / `.cjs` 注释，禁止 `eslint-disable` / `@ts-ignore` / `@ts-expect-error` / `@ts-nocheck`。第六十四轮 Stage 1（PR #515）把 `workbench/src/render-access.ts` 从 **300** 行拆到 **184** 行并新增 `render-access-helpers.ts`（**120** 行），把 `workbench/src/styles/states-responsive.css` 从 **393** 行拆到 **259** 行并新增 `styles/responsive.css`（**134** 行）；主 CSS **42,086 B** 逐字节一致，首屏 JS **76,850 B**、主入口 JS **43,145 B** 不变。Stage 2（PR #517）用 `check-unit-pure-parse.ts`（**212** 行）与 `check-unit-pure-display.ts`（**240** 行）直接覆盖 **9** 个原先没有直接单测的纯逻辑工作台模块，并接入 `npm run check-unit`（**209** 条断言）。Stage 3（#518）加固 `cmd/sat/repo_workbench_guards_test.go`，使 `if` / `while` / `for` / `with (...) /regex/` 与 `satisfies /regex/` 按正则字面量扫描。第六十五轮 Stage 1（PR #521 / `d112523`）把 `internal/application/trade_pack_build.go` 从 **297** 行拆到 **173** 行并新增 `trade_pack_build_load.go`（**129** 行），把 `batch_compare.go` 从 **297** 行拆到 **115** 行并新增 `batch_compare_row.go`（**71** 行）与 `batch_compare_format.go`（**123** 行），把 `trade_pack_summary.go` 从 **293** 行拆到 **173** 行并新增 `trade_pack_summary_format.go`（**128** 行）。Stage 2（PR #523 / `8541b1d`）把 `workbench/src/render-cases-view.ts` 从 **292** 行拆到 **140** 行并新增 `render-cases-export.ts`（**62** 行）、`render-cases-panel.ts`（**82** 行）与 `render-cases-keys.ts`（**24** 行），把 `render-view.ts` 从 **290** 行拆到 **150** 行并新增 `render-view-export.ts`（**48** 行）与 `render-view-secondary.ts`（**129** 行），把 `access-view-math.ts` 从 **290** 行拆到 **171** 行并新增 `access-view-math-geom.ts`（**72** 行）与 `access-view-math-place.ts`（**75** 行）；首屏预加载 JS **76,719 B**（`< 80,000 B`），主入口 JS **43,014 B**（`< 45,000 B`），主 CSS **42,086 B**（`<= 46,080 B`），懒加载 `three-vendor` **642,039 B**（`<= 716,800 B`）。Stage 3（#524）加固 `cmd/sat/repo_workbench_guards_test.go`（**435** 行），使 `for await (...) /regex/` 按正则字面量扫描，同时 `await (a + b) / c` 仍按除法；并为 `internal/adapters/gltf` 补强单测，语句覆盖 **90.6%→93.2%**。`go test -cover ./...` 显示 **20** 个 Go 包语句覆盖均 **≥ 90%**，最低是 `internal/application` 的 **91.4%**。双模板 `verify-pack` 均为 **52/52**，`doctor` 均为 **12/12**。输出仍标记 simulated，科学状态仍是 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。并对第五十六轮拆分登记 `TestRound56StageSplitSourcesPresent`，并对第五十一轮 `render-compare*.ts`（≤ 400 行）、`validation-export*.ts` / `isl-export*.ts`（≤ 360 行）以及第五十二轮 `render-secondary*.ts` / `render-detail-*.ts` / `sweep-trend-chart*.ts` / `access-export*.ts`（各 ≤ 360 行，见 `TestRound52StageSplitSourcesPresent`）、第五十三轮 `main.ts` / `gltf-view.ts` / `provenance.ts` / `access-view.ts` 及其子模块（各 ≤ 360 行，见 `TestRound53StageSplitSourcesPresent`）以及第五十四轮 `cmd_analysis*.go` / `gltf*.go` / `report*.go` / `trade_pack_verify*.go` 与 `geometry-export*.ts` / `coverage-export*.ts` / `cases-export*.ts`（各 ≤ 320 行，见 `TestRound54StageSplitSourcesPresent`）执行拆分文件门禁。工作台主入口由 `workbench/src/main.ts` 与 `main-exports.ts`、`main-secondary-loaders.ts`、`main-view-state.ts`、`main-three-viewports.ts` 组装；`#access` 视口由 `access-view.ts` 与 `access-view-math.ts`、`access-view-scene.ts`、`access-view-playback.ts` 组装。授权单因素对照的路径登记与发表门槛校验收在 `internal/application/factor.go` 与 `factor_paths.go`、`factor_checks.go`、`factor_optics.go`、`factor_geometry.go`、`factor_orbit.go`、`factor_power.go` 等子领域文件，直接边界单测在 `factor_table_test.go` 与 `factor_paths_checks_test.go`。非首屏挂载与分发由 `workbench/src/render-branch.ts` 与 `render-branch-audit.ts`、`render-branch-detail.ts`、`render-branch-secondary.ts`、`render-branch-compare.ts`、`render-branch-shared.ts`、`render-branch-types.ts` 组装。

技术基线（自仓库锁定配置摘录）：Go **1.27.4**（根目录 `go.mod` 的 `go` 行）；工作台 **TypeScript 7.0.2**、**ESLint 10.15.0**（`workbench/package.json`）。工程构建步骤见 [BUILD.md](BUILD.md)；本地 `go test`、`npm run tsc` 等通过只表示工程检查完成，**不是**科学验收。

## 第一切片里已经能协助的工作（工程层面）

在 **未验证模型** 的前提下，团队仍可在本仓库内做下列 **早期权衡与工程对照**（输出一律视为 simulated，科学状态 unverified）：

- 冻结两份或多份 **方案 JSON**，运行 `compare` 看方案级差值，或用 `compare-report` 把同一对照写成可存档的中文 Markdown 或 JSON 报告。`sat compare` 每一侧可用 `--a` / `--b` 文件路径，或 `--a-preset` / `--b-preset` 内置预设；每一侧路径与预设二选一。示例命令是 `sat compare --a-preset scheme-a --b-preset scheme-b`。`--a-preset` 与 `--b-preset` 从嵌入预设加载，不依赖当前工作目录。不传预设标志时，既有 `--a` / `--b` 输出与原先逐字节一致。`compare-report` 默认格式是 Markdown；`--format md` 与 `--format markdown` 与默认输出一致，JSON 用 `--format json`。可选、可重复的 `--sweep` 读取已经写出的 `sat sweep --format json` 扫频报告，按传入顺序附到同一份简报；不传 `--sweep` 时输出与原先逐字节一致。也可用 `compare-factor` 在共享初态上 **只改一项授权参数** 做单因素对照（授权因素集合以命令行与 [WORKBENCH.md](WORKBENCH.md) 为准，当前为三十项级规模，不含任意扩展承诺）。`sat compare-factor` 每一侧可用 `--base` / `--other` 文件路径，或 `--base-preset` / `--other-preset` 内置预设；每一侧路径与预设二选一。示例命令是 `sat compare-factor --base-preset scheme-a --other-preset scheme-b --factor altitude`。`--base-preset` 与 `--other-preset` 从嵌入预设加载，不依赖当前工作目录。不传预设标志时，既有 `--base` / `--other` 输出与原先逐字节一致。
- 用 `sat validate --scheme <方案.json>` 只读校验一份方案 JSON 的结构、参数边界、源 SHA-256 与冻结身份预览。默认格式是中文文本。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。它不执行完整仿真。校验通过只代表输入格式与工程约束成立，不是科学验收。
- 用 `sat show-scheme --scheme <方案.json>` 或 `sat show-scheme --preset scheme-a` 只读展示一份方案的静态输入参数与冻结身份卡。`--scheme` 与 `--preset` 二选一必填。默认格式是中文 Markdown。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。它不跑物理求解，不改写源文件。输出标记 **simulated**，科学状态 **unverified**。这不是科学验收。
- 用 `sat list-presets` 只读列出四套内置预设的索引与冻结身份。默认格式是中文文本。Markdown 用 `--format markdown`。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。它不跑物理求解，不改写任何文件。未发表总质量时写成 missing。输出标记 **simulated**，科学状态 **unverified**。这不是科学验收。
- 用 `sat list-packs` 只读列出两套内置权衡资料包模板 `default-sso` 与 `6u-sso` 的结构摘要与 SHA-256 身份。默认格式是中文文本。Markdown 用 `--format markdown` 或 `--format md`。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。`init_spec_sha256` 与 `sat init-pack` 实测 `source_sha256` 一致。它不跑物理求解，不改写任何文件，不依赖当前工作目录。`cmd/sat` 当前注册 28 个子命令。输出标记 **simulated**，科学状态 **unverified**。这不是科学验收。
- 用 `sat show-pack --dir <资料包目录>` 只读展示离线资料包的静态清单摘要与产物索引。默认格式是中文文本。Markdown 用 `--format markdown`。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。它不核验磁盘哈希，不改资料包目录。完整性与磁盘哈希校验请运行 `sat verify-pack`。输出标记 **simulated**，科学状态 **unverified**。这不是科学验收。
- 用 `sat diff-scheme --base <方案A.json> --head <方案B.json>` 或 `sat diff-scheme --base-preset scheme-a --head-preset scheme-6u-dd` 只读对比两份合法方案 JSON 的全部参数字段。每一侧路径与预设二选一。默认格式是中文 Markdown。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。它不跑物理求解，不改写源文件。无论有无差异，正常对比返回 0。输出标记 **simulated**，科学状态 **unverified**。这不是科学验收。
- 用 `sat doctor` 对仓库根做只读自检。可选 `--dist <dir>` 再只读核验离线静态演示包的入口、资源目录、体积预算与关键夹具。可选 `--pack <资料包目录>` 再只读核验离线权衡资料包的目录与清单、产物数与 SHA-256 完整性，以及诚实边界。不传 `--dist` 且不传 `--pack` 时输出与原先逐字节一致。全部通过返回 0；任一检查项失败仍先打印完整报告，再返回非 0。这不是科学验收。
- 使用公开教材量级的 **6U 立方星 SSO 预设**：`configs/schemes/scheme-6u-dd.json`（晨昏轨 LTAN 06:00）与 `scheme-6u-am.json`（上午轨 LTAN 10:30）。示例命令是 `sat compare-report --a configs/schemes/scheme-6u-dd.json --b configs/schemes/scheme-6u-am.json`。参数来源全部是 `assumed`，输出标记 **simulated**，科学状态 **unverified**。这不是飞行遥测，也不是已验收科学输入。
- 查看 **能量/功率账本**：日照分数、地影时长、轨道平均发电、合成母线负载、功率裕度，以及账本旁的地影焦耳收支与 `eclipse_verdict`。
- 查看 **温度包络**（稳态节点包络，非瞬态飞行预测）。
- 使用 **命名工况**（`sat cases` / `sat apply-case`）组合已授权因素，理解多参数同时变化时的示意结果；其 `difference_class` 为 `named_case`，不是单因素结论。`sat apply-case --base <方案.json>` 或 `sat apply-case --preset scheme-a --case hottest`。`--base` 与 `--preset` 二选一。`--preset` 从嵌入预设加载，不依赖当前工作目录。输出标记 **simulated**，科学状态 **unverified**。这不是科学验收。
- 用 `sat sweep-grid` 在两个不同的已授权扫频参数上写出二维权衡网格。默认 Markdown，JSON 用 `--format json`，CSV 用 `--format csv`。两轴参数必须不同，每轴步数 2 到 11，总点数不超过 64。每个网格点克隆方案并走现有 `Run`。输出标记 **simulated**，科学状态 **unverified**。这不是科学验收。
- 用 `sat launch-constraint --scheme <方案.json>` 或 `sat launch-constraint --preset scheme-a` 只读打印方案里已发表的质量、矩形包络、入轨假定，以及入轨高度 / LTAN 与方案轨道的一致性结论。`--scheme` 与 `--preset` 二选一必填。`--preset` 只接受四套内置预设，从嵌入字节加载，不依赖当前工作目录。四套嵌入预设当前都没有 `launch` 字段，与磁盘上对应 JSON 一样会被拒绝。可选 `--out` 写出文件，stdout 仍打印同一份报告。不改写轨道输入，不进入能量账，也不是授权因素。输出标记 **simulated**，科学状态 **unverified**。这不是火箭飞行，也不是运载选型。
- 用 `sat access --scheme <方案.json> --access <访问.json>` 或 `sat access --preset scheme-b --access configs/access/imaging-access-b.json` 发表一次成像访问的采样序列。`--scheme` 与 `--preset` 二选一必填。`--access` 仍然必填。`--preset` 只接受 `scheme-a`、`scheme-b`、`scheme-6u-dd`、`scheme-6u-am` 四套嵌入预设，从嵌入字节加载，不依赖当前工作目录。不传 `--preset` 时，既有 `--scheme` 输出与原先逐字节一致。`--preset scheme-a` 配 `imaging-access-a.json`、`--preset scheme-b` 配 `imaging-access-b.json` 时，输出与对应磁盘方案路径逐字节一致。访问夹具绑定 `scheme_id`；6U 预设配方案 A 或方案 B 的访问夹具时，与对应磁盘 JSON 一样拒绝。样本发电和样本功率裕度不是轨道平均账本。输出标记 **simulated**，科学状态 **unverified**。这不是六自由度，也不是姿态控制。这不是科学验收。SAT-REQ-007 仍未满足，阶段 F 仍未退出。
- 用 `sat coverage --scheme <方案.json> --access <访问.json> --scheme <方案.json> --access <访问.json>` 或 `sat coverage --preset scheme-a --access configs/access/imaging-access-a.json --preset scheme-b --access configs/access/imaging-access-b.json` 对同一个假定区域写出覆盖结论。`--scheme` 与 `--preset` 均可重复且可混用。方案来源按命令行出现顺序排列，第 n 个来源配第 n 个 `--access`。至少两份来源，来源数必须等于 `--access` 数。`--preset` 只接受 `scheme-a`、`scheme-b`、`scheme-6u-dd`、`scheme-6u-am` 四套嵌入预设，从嵌入字节加载，不依赖当前工作目录。不传 `--preset` 时，既有 `--scheme` 输出与原先逐字节一致。`--preset scheme-a` 配 `imaging-access-a.json`、`--preset scheme-b` 配 `imaging-access-b.json` 时，输出与对应磁盘方案路径逐字节一致。访问夹具绑定 `scheme_id`；6U 预设配方案 A 或方案 B 的访问夹具时，与对应磁盘 JSON 一样拒绝。同一份覆盖报告里方案不能重复。覆盖结论只抄已发表访问序列。重访间隔未发表时保持 `missing`。输出标记 **simulated**，科学状态 **unverified**。这不是星座运行台，也不是星历预报，也不是星间链路。这不是科学验收。SAT-REQ-007 仍未满足，阶段 F 仍未退出。
- 用 `sat isl --scheme <方案.json> --scheme <方案.json>` 或 `sat isl --preset scheme-a --preset scheme-b` 对两份或三份已经写下的设计轨道写出假定轨道正午的几何视线。`--scheme` 与 `--preset` 均可重复且可混用。方案来源按命令行出现顺序排列。来源数必须是两份或三份。`--preset` 只接受 `scheme-a`、`scheme-b`、`scheme-6u-dd`、`scheme-6u-am` 四套嵌入预设，从嵌入字节加载，不依赖当前工作目录。不传 `--preset` 时，既有 `--scheme` 输出与原先逐字节一致。`--preset scheme-a --preset scheme-b` 时，输出与对应磁盘方案路径逐字节一致。方案 A 配 `scheme-6u-dd`，以及两份 6U 方案互配，与对应磁盘 JSON 一样成功。同一份星间视线报告里方案不能重复。视线只使用已经写下的轨道高度、升交点地方时 LTAN、地球半径和太阳赤纬。ψ 写成 0，来源 assumed。历元保持 missing。不读取 TLE 或公开星历目录，不预报下一次建链。输出标记 **simulated**，科学状态 **unverified**。这不是星座运行台，也不是路由或调度。这不是科学验收。SAT-REQ-007 仍未满足，阶段 F 仍未退出。
- 用 `sat validation-record --scheme <方案.json> --scheme <方案.json>` 或 `sat validation-record --preset scheme-a --preset scheme-b` 把已经发表的对照量、辅助量、能量账和地影焦耳抄进验证台账。`--scheme` 与 `--preset` 均可重复且可混用。方案来源按命令行出现顺序排列。至少一份来源。`--preset` 只接受 `scheme-a`、`scheme-b`、`scheme-6u-dd`、`scheme-6u-am` 四套嵌入预设，从嵌入字节加载，不依赖当前工作目录。不传 `--preset` 时，既有 `--scheme` 输出与原先逐字节一致。`--preset scheme-a --preset scheme-b` 时，输出与对应磁盘方案路径以及已发表夹具逐字节一致。6U 预设与对应磁盘 JSON 一样成功。同一份验证清单里方案不能重复。台账只抄已经发表的量。参考测量、误差和不确定度保持 missing。输出标记 **simulated**，科学状态 **unverified**。这不是科学验收。SAT-REQ-007 仍未满足，阶段 F 仍未退出。
- 用 `sat reference-eclipse --scheme <方案.json> --reference configs/reference/orekit-eclipse-umbra.json` 或 `sat reference-eclipse --preset scheme-a --reference configs/reference/orekit-eclipse-umbra.json` 并排打印已发表圆柱本影地影时长与已记录的 Orekit 圆锥本影参考时长。`--scheme` 与 `--preset` 二选一必填。`--preset` 只接受 `scheme-a`、`scheme-b`、`scheme-6u-dd`、`scheme-6u-am` 四套嵌入预设，从嵌入字节加载，不依赖当前工作目录。参考夹具只记录方案 A 与方案 B 这两条轨道；6U 预设因参考夹具没有该轨道而拒绝，与对应磁盘 JSON 一样不另算参考时长。方案 A 两侧都是 0.000000 s。方案 B 已发表时长是 2062.580341 s，参考时长是 2053.227009 s，差值是 -9.353332 s。参考值不写回光照、地影或能量账。输出标记 **simulated**，科学状态 **unverified**。这不是飞行预测，也不是 STK 或 GMAT 的替代。这不是科学验收。SAT-REQ-007 仍未满足，阶段 F 仍未退出。
- 在浏览器中浏览 **方案对照、单因素、工况、glTF 几何**；按 [WORKBENCH.md](WORKBENCH.md) 分区查看成像过境演示、发射约束、覆盖与重访、星间几何视线、可选地影参考等 **已发表夹具**。`#compare` 读取已发表的 `sweep-grid-altitude-ltan.json`，只呈现方案 A 的只读二维权衡矩阵。低饱和色阶只表示当前指标相对层次，最小与最大用中立极值标注，点选或键盘选中格子后下方详情条列出该点已发表原文。`#factors` 可按领域和关键词筛选，可复制当前筛选摘要，并把检索词与分组写入只读 hash 查询。方案几何（`#geometry`）与 `#access` 视口提供「重置视角」，视口容器聚焦后按 `R` 做同一件事。`#geometry` 还可复制参数化几何只读摘要 Markdown，或下载 `indigit-sat-geometry.md` / `indigit-sat-geometry.csv`，只转写已发表 glTF 节点与包络字段并保留诚实边界。`#access` 还可复制只读过境摘要 Markdown，或下载 `indigit-sat-access.md` / `indigit-sat-access.csv`，只转写已发表成像访问字段并保留诚实边界。`#launch` 还可复制发射约束只读摘要 Markdown，或下载 `indigit-sat-launch-constraint.md` / `indigit-sat-launch-constraint.csv`，只转写已发表的质量、包络、入轨高度 / LTAN 一致性结论与方案冻结身份，缺值保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`；质量、包络与入轨假定不进入能量账，也不是授权单因素。这不是火箭飞行，也不是运载选型。`#coverage` 还可复制覆盖与重访只读摘要 Markdown，或下载 `indigit-sat-coverage.md` / `indigit-sat-coverage.csv`，只转写已发表的方案冻结身份、区域几何可达与光照结论、目标太阳高度与重访间隔，未发表保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`；高度和 LTAN 仍是方案输入，覆盖不进入能量账，也不是授权因素。这不是星座运行台，也不是星历预报，也不是星间链路。`#isl` 还可复制星间视线只读摘要 Markdown，或下载 `indigit-sat-isl.md` / `indigit-sat-isl.csv`，只转写已发表的方案冻结身份、源 SHA-256、高度、LTAN、半长轴、倾角，以及链路距离、地球遮挡与几何视线，未发表地名和历元保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`；高度和 LTAN 仍是方案输入，视线不进入能量账，也不是授权因素。这不是星座运行台，也不是路由或调度。浏览器不求解距离或地球遮挡。`#reference-eclipse` 还可复制地影参考只读摘要 Markdown，或下载 `indigit-sat-reference-eclipse.md` / `indigit-sat-reference-eclipse.csv`，只转写已发表的方案冻结身份、源 SHA-256、圆柱本影时长、参考圆锥本影时长与已发表差值，缺值保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`；权威地影时长仍是已发表的圆柱本影，参考圆锥本影单独标记，不写回光照、地影或能量账。这不是阶段 F，也不是飞行预测。浏览器不重算。`#validation` 还可复制验证清单只读摘要 Markdown，或下载 `indigit-sat-validation.md` / `indigit-sat-validation.csv`，只转写已发表的台账头、方案冻结身份、源 SHA-256 与每一行已发表量，缺值保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`；方案 B 的帆板低值保持 missing，同一已发表量若同时出现在对照表和能量账，两行都保留原文。这份台账不是科学验收。浏览器不计算误差、残差或验证。依据分区下的来源账本（`#provenance`，与相邻 `#evidence` 同属依据子卡）可复制只读摘要 Markdown，或下载 `indigit-sat-provenance.md` / `indigit-sat-provenance.csv`，只转写已发表的 30 项来源条目与方案 A / B 冻结身份、科学状态，缺值保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`；这只转写已发表离线夹具，不构成科学验收或实测认证。浏览器不重算。
- 用 `export-gltf` 从带单位的参数化方案导出 glTF，也可用 `sat export-gltf --preset scheme-a --out <文件>`。`--scheme` 与 `--preset` 二选一。`--preset` 从嵌入预设加载，不依赖当前工作目录。**几何权威是方案参数**，不是网格文件或 Three.js 场景图。输出标记 **simulated**，科学状态 **unverified**。这不是科学验收。
- 用 `sat trade-pack` 按声明式清单或内置资料包预设一次写出可归档的离线工程资料包。`--spec` 与 `--preset` 二选一。`--preset` 只接受 `default-sso` 或 `6u-sso`，从嵌入清单与方案加载，不依赖当前工作目录。不传 `--preset` 时，既有纯文件路径 `--spec` 输出与原先逐字节一致。自定义 `--spec` 里的方案引用可以写成 `preset:scheme-a`、`preset:scheme-b`、`preset:scheme-6u-dd` 或 `preset:scheme-6u-am`，也可与磁盘路径混用。非法 `preset:` 引用返回 2，不留下半成品。可用 `sat init-pack --out <规范.json> [--from default-sso|6u-sso]` 写出可在仓外目录直接运行的规范模板。`default-sso` 与 `--spec configs/packs/default-sso-trade-pack.json` 写出的 13 份产物逐字节一致。`6u-sso` 对照两套 6U 预设，批量权衡覆盖四套内置方案。清单可另写可选字段 `sweep_grids`，按项复用二维网格写出 `sweep-grid-<id>` 产物；也可另写可选字段 `scheme_summaries` 与 `scheme_diffs`，按项复用方案卡与方案参数差异写出 Markdown 与 JSON。未写这些可选字段时默认资料包产物保持不变。再用 `sat verify-pack` 只读核验完整性与诚实边界，再用 `sat diff-pack --base <dirA> --head <dirB>` 只读对比两份资料包的清单身份、方案集合与逐文件字节差异。默认 Markdown，JSON 用 `--format json`。它不改资料包目录，失败时不写出 `--out`。报告只反映离线仿真资料包的字节与清单差异，标记 **simulated**，科学状态 **unverified**，并写明 SAT-REQ-007 未满足、阶段 F 未退出。这不是科学验收。

上述能力服务于 **方案权衡与可追溯对照**，不服务于在轨运行或签署级设计签收。

## 明确不做或不在本切片承诺的事

- **完整六自由度姿态动力学、姿态控制律、帆板驱动机构建模**。
- **CCSDS 交换、精密星历、历元级任务预报**。
- **把公开 TLE/GP 星历目录当作方案设计轨道**，或据此 **预测下一次过境、下一次建链、下一次覆盖**（SAT-REQ-010、012、013 等要求数值只来自已发表夹具）。
- **将仿真结果标为实测或校准数据**，或把仿真当作独立验证参考（SAT-REQ-009）。
- **独立科学验收已完成**（见下一节）。
- **以 GitHub Actions 或云端 CI 作为本产品的工程或科学门**；工程验证在本地或 Agent 环境按 [BUILD.md](BUILD.md) 与 README 执行。

成像过境、区域覆盖、星间视线等演示使用 **假定目标、假定机动与 assumed 参数** 的已发表序列；足迹分辨率等在夹具中可能为 missing。它们不替代任务规划软件，也不承诺预测性运行业务。

## 科学验证与阶段 F 状态

**SAT-REQ-007（独立验证）仍未满足。** 阶段 F 的退出条件（匹配的实验参考、独立复核、记录误差与不确定度）**仍未达成**。命令 `sat validation-record` 发表的台账中，`sat_req_007` 为 **not_satisfied**，`stage_f_exit` 为 **not_met**；参考测量、误差与不确定度为 missing；校准来源与验证来源分开登记时两侧可为 missing。可用 `--scheme` 与 `--preset` 混用加载方案，台账仍只抄已经发表的量，不把清单写成科学验收。已登记文献（[REFERENCES.md](REFERENCES.md)、`docs/references/`）**只是输入**，在未经领域评审与独立核对前，**不得**写成已验收科学输入。

因此：

- 命令行与工作台打印的光照、地影、功率裕度、温度、能量账和 glTF 等，标记为 **simulated**，科学状态为 **unverified**。
- 议题 [#114](https://github.com/leopold1989/indigit-sat/issues/114) 验证台账等工作 **不表示** SAT-REQ-007 已通过，**不表示**阶段 F 已退出。
- [BUILD.md](BUILD.md) 写明：工程构建步骤不等于科学验收；SAT-REQ-007 仍未满足，阶段 F 仍未退出。

精度门须经所有者与领域评审；本说明不把任何模型误差写成已核对结论。

## 数据与假设政策（试用时需接受）

- 参数来源类别包括 official_spec、measured、calibrated、estimated、assumed、simulated；缺失应保持缺失。
- 需要数据时 **公开来源优先**；公开检索仍不可得时，允许计算得到的仿真数据进入实验，但必须在数据文件、元数据和界面中标为 **simulated**。
- **simulated 不得记为 measured 或 calibrated**，不得当作 SAT-REQ-007 的验证参考。
- 方案级轨道输入是冻结 JSON 中的高度、LTAN（词 `ltan`）等，**不是**在轨航天器目录轨迹。节点地方时是升交点地方时 LTAN；LTDN 保留定义，但不是本切片方案输入。

示例方案在 JSON 缺省若干可选字段时，冻结身份可与 README 记载一致（例如方案 A 常见冻结身份 `sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92`）；具体以当前方案文件与命令行输出为准。

## 试用前自检清单（供人工审阅本草案）

审阅者可用下列问题核对本文是否诚实、是否与仓库一致：

1. 是否说明这是 **硬件冻结前权衡台**，且第一楔子是 **SSO 能量–轨道–热**？
2. 是否明确 **不是** 飞行控制台、**不是** STK/GMAT 替代？
3. 是否写明工作台 **只呈现**、Go **发布结果**？
4. 是否写明 **SAT-REQ-007 未满足**、**阶段 F 未退出**、输出 **simulated / unverified**？
5. 是否避免承诺 TLE 目录轨道、下一次过境预报、客户/市场/独立验收等仓库未记载事实？

## 进一步阅读（权威文档）

| 文档 | 用途 |
|---|---|
| [README.md](../README.md) | 产品概述、命令入口、技术基线 |
| [REQUIREMENTS.md](REQUIREMENTS.md) | 编号需求与第一切片范围 |
| [ROADMAP.md](ROADMAP.md) | 阶段 A–F 与当前进度表述 |
| [WORKBENCH.md](WORKBENCH.md) | 工作台分区与夹具合同 |
| [DATA_CONTRACT.md](DATA_CONTRACT.md) | 单位、坐标、时间（LTAN） |
| [BUILD.md](BUILD.md) | 人工构建与工程验证边界 |

任务与状态以本仓库 GitHub issues 为准；文档提及某议题不因此关闭该议题。

---

*状态：草案，供仓库内人工审阅。不对外分发承诺。*
