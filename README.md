# 数字卫星 · Satellite Lab

面向小卫星与微小卫星团队的硬件冻结前方案权衡台。在设计冻结、采购硬件之前，比较轨道、电源、热和姿态的早期方案取舍；每次对照必须可回放，每项假设必须可追溯。它不是飞行运行控制台，也不以正面替代 STK 或 GMAT 为目标。

当前处于 **原型和总体架构设计阶段**，开发工具链已经锁定。第一切片已有未验证的方案命令行和 glTF 导出。TypeScript 工作台在 [workbench/](workbench/README.md)，只呈现这一对照。第一技术切片是太阳同步轨道（SSO）小卫星的能量–轨道–热权衡：轨道高度和升交点地方时 LTAN 对光照、地影、功率裕度和温度包络的早期对照。单位、坐标与时间见 [数据合同](docs/DATA_CONTRACT.md)。阶段划分见 [阶段路线图](docs/ROADMAP.md)。

命令行和工作台打印的光照、地影、功率裕度、温度、能量账和 glTF 标记为 simulated，科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这些输出不是测量，也不是独立验证参考。

## 从这里开始

单人维护或外部审阅先走这一节。下面的命令、路径和标记与当前 `main` 一致。更长的因素清单仍在「第一切片命令」。

### 单人离线 CLI 闭环速查

下列顺序只依赖仓库与 `go run ./cmd/sat`，不需要网络服务。每一步的输出仍标 simulated，科学状态 unverified，SAT-REQ-007: not_satisfied，Stage F: not_met。

1. **仓库自检**：`go run ./cmd/sat doctor`。全部通过返回 0；任一检查项失败仍先打印完整报告，再返回非 0。可选 `--dist workbench/dist` 只读核验离线静态演示包。见下文 `sat doctor` 说明。
2. **克隆方案**：`go run ./cmd/sat init-scheme --out /tmp/my-scheme.json --from scheme-a --id my-scheme --name 我的方案`。
3. **校验输入**：`go run ./cmd/sat validate --scheme /tmp/my-scheme.json`。
4. **单次运行**：`go run ./cmd/sat run --scheme /tmp/my-scheme.json`。
5. **可存档对照**：`go run ./cmd/sat compare-report --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json`。可选、可重复传入 `--sweep` 读取已经写出的 `sat sweep --format json` 扫频报告。
6. **写出资料包**：`go run ./cmd/sat trade-pack --spec configs/packs/default-sso-trade-pack.json --out-dir /tmp/sso-trade-pack`。
7. **核验资料包**：`go run ./cmd/sat verify-pack --dir /tmp/sso-trade-pack`。
8. **对比两份资料包**（需先写出第二份目录，例如改清单或扫频后再跑 `trade-pack`）：`go run ./cmd/sat diff-pack --base /tmp/sso-trade-pack --head /tmp/sso-trade-pack-next`。

### `sat doctor` 自检

`go run ./cmd/sat doctor` 对 `--root` 指向的仓库根做只读自检。默认根目录是当前目录，默认格式是中文 Markdown；JSON 用 `--format json`；`--out` 写出文件时 stdout 仍打印同一份报告。它核对 Go 运行时、四份预设方案与方案 A/B 冻结身份、三十项授权因素、工作台关键夹具，以及 `batch-compare.json`、`sweep-altitude.json`、`sweep-ltan.json`、`sweep-grid-altitude-ltan.json` 与当前 Go 计算结果的逐字节一致性。可选 `--dist <dir>` 再只读核验离线静态演示包：`index.html` 相对路径且不静态引用 `three-vendor`、`assets/` 不含 `.map`、主入口 / 主 CSS / `three-vendor` 体积预算，以及 `<dir>/fixtures/` 与 `--root` 下 `workbench/public/fixtures/` 关键已发表夹具逐字节一致。不传 `--dist` 时输出与原先逐字节一致。不改仓库文件，也不改演示包目录。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

1. 仓库自检：`go run ./cmd/sat doctor`。默认根目录是当前目录，默认格式是中文 Markdown。JSON 用 `--format json`。`--root` 指定仓库根。`--out` 写出文件，stdout 仍打印同一份报告。它只读核对 Go 运行时、四份预设方案、方案 A 与方案 B 的冻结身份、三十项授权因素、工作台关键夹具，以及 `batch-compare.json`、`sweep-altitude.json`、`sweep-ltan.json`、`sweep-grid-altitude-ltan.json` 与当前 Go 计算结果的逐字节一致性。可选 `--dist <dir>` 再只读核验离线静态演示包的入口、资源目录、体积预算与关键夹具。不传 `--dist` 时输出与原先逐字节一致。全部通过返回 0；任一检查项失败仍先打印完整报告，再返回非 0。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。
2. 方案对照：`go run ./cmd/sat compare --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json`。方案 A 冻结身份是 `sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92`，方案 B 是 `sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f`。授权因素仍是三十项。
3. 可存档报告：`go run ./cmd/sat compare-report --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json` 默认写出中文 Markdown。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。可选、可重复的 `--sweep` 读取 `sat sweep --format json` 已经写出的扫频报告，按传入顺序附到同一份简报。不传 `--sweep` 时输出与原先逐字节一致。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。
4. 一维扫频：`go run ./cmd/sat sweep --scheme configs/schemes/scheme-a.json --param ltan_hours --from 6 --to 12 --step 1.5` 默认写出中文 Markdown 工程表。JSON 用 `--format json`，CSV 用 `--format csv`。`--out` 写出文件，stdout 仍打印同一份报告。支持 `altitude_m`、`ltan_hours`、`battery_capacity_j`、`array_cell_efficiency`、`sunlit_load_w` 与 `eclipse_load_w`。每个采样点克隆方案并走现有 `Run`，不改源文件。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。
5. 二维网格：`go run ./cmd/sat sweep-grid --scheme configs/schemes/scheme-a.json --x-param altitude_m --x-min 500000 --x-max 600000 --x-steps 3 --y-param ltan_hours --y-min 6 --y-max 10.5 --y-steps 3` 默认写出中文 Markdown。JSON 用 `--format json`，CSV 用 `--format csv`。两轴参数必须不同，步数 2 到 11，总点数不超过 64。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。
6. 多方案权衡汇总：`go run ./cmd/sat batch-compare --scheme configs/schemes/scheme-a.json --scheme configs/schemes/scheme-b.json --scheme configs/schemes/scheme-6u-dd.json --scheme configs/schemes/scheme-6u-am.json` 默认写出中文 Markdown 工程表。JSON 用 `--format json`，CSV 用 `--format csv`。`--scheme` 可重复，至少两份，最多 20 份。`--out` 写出文件，stdout 仍打印同一份报告。每份方案走现有 `Run`，按输入顺序保留。这是中立工程表，不排名，也不另作判定。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。
7. 声明式权衡资料包：`go run ./cmd/sat trade-pack --spec configs/packs/default-sso-trade-pack.json --out-dir /tmp/sso-trade-pack`。清单引用现有四份预设方案，一次写出方案 A 对方案 B 的对照、四方案权衡表、方案 A 的高度与 LTAN 扫频，以及总索引 `README.md` 与 `manifest.json`。方案相对路径默认相对清单所在目录解析；`--root` 可改基准目录。失败时不留下半成品。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。
8. 资料包差异对比：先写出两份资料包，再运行 `go run ./cmd/sat diff-pack --base /tmp/sso-trade-pack --head /tmp/sso-trade-pack-next`。默认格式是中文 Markdown。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。它只读核对两侧 `manifest.json` 与磁盘字节，不改资料包目录。失败时不写出 `--out`。报告只反映离线仿真资料包的字节与清单差异，写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。
9. 资料包核验：写出资料包后运行 `go run ./cmd/sat verify-pack --dir /tmp/sso-trade-pack`。默认格式是中文文本。JSON 用 `--format json`。它只读核对 `manifest.json`、磁盘字节、SHA-256、未登记多余文件，以及 manifest 与 JSON 产物里的 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。不改资料包目录。全部通过返回 0；任一检查项失败仍先打印完整报告，再返回非 0。这不是科学验收。
10. 方案校验：`go run ./cmd/sat validate --scheme configs/schemes/scheme-a.json`。默认格式是中文文本。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。它只读核对方案 JSON 的结构、参数边界、源 SHA-256 与冻结身份预览，不执行完整仿真，不改源文件。校验通过返回 0；字段或结构不合法时仍打印完整诊断并返回 1。`--format json` 在校验失败或文件不存在时仍先写出完整 JSON 报告，再返回非 0。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。校验通过只代表输入格式与工程约束成立，不是科学验收。
11. 方案脚手架：`go run ./cmd/sat init-scheme --out /tmp/my-scheme.json --from scheme-a --id my-scheme --name 我的方案`。`--from` 可取 `scheme-a`、`scheme-b`、`scheme-6u-dd`、`scheme-6u-am`。写出后可继续 `sat validate`、`sat run`、`sat compare-report` 与 `sat trade-pack`。生成文件仍标记 simulated，科学状态 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。
12. 6U 立方星 SSO 预设对照：`configs/schemes/scheme-6u-dd.json`（520000 m，LTAN 6 h）与 `configs/schemes/scheme-6u-am.json`（同一高度，LTAN 10.5 h）。命令是 `go run ./cmd/sat compare-report --a configs/schemes/scheme-6u-dd.json --b configs/schemes/scheme-6u-am.json`。来源全部是 assumed。这不是飞行遥测。方案 A 与方案 B 的文件和冻结身份不因这两份预设而改变。
13. 浏览器工作台：进入 `workbench/` 后执行 `npm ci`、`npm run versions`、`npm run tsc`、`npm run eslint`、`npm run check-fixtures`、`npm run check-unit`。开发时用 `npm run dev`。静态演示包用 `npm run build:demo`，产物在 `workbench/dist/`，不提交进仓库。工作台只呈现夹具，不在浏览器里求解。Three.js 在方案几何与 `#access` 播放时按需加载；首屏与 `#compare` 不下载 `three-vendor`。`#compare` 有四维度只读聚焦（全部、轨道与地影、能源与功率、热控包络），可复制/下载对照简报与完整工程简报 `indigit-sat-full-brief.md`。顶栏「冻结基线与已加载夹具」可折叠查看冻结身份与夹具加载状态。`?` 或 Shift+/ 打开快捷键帮助。窄屏在 480 px 及以下收拢顶栏与简报操作栏（典型约 390 px 手机宽度同样适用）。`#factors` 可按领域和关键词筛选三十项，命中计数写成「显示 X / 30 项」，可复制当前筛选摘要 Markdown；检索词与分组写入只读 hash 查询，例如 `#factors?q=...&group=...`。`#compare` 的四维度聚焦写成 `#compare?focus=...`。方案几何与 `#access` 视口提供「重置视角」，视口容器聚焦后按 `R` 做同一件事，输入框内不触发。`#access` 可切换默认全景、贴近卫星、重置视角，左右方向键按已发表样本步进。
14. 低配构建路径见 [人工构建](docs/BUILD.md) 的「低配机器上的精简路径」。能力与边界见 [能力与边界说明（草案）](docs/CAPABILITIES.md)。

## 当前交付

- [交互原型](prototype/index.html)：浏览器打开即可，可切换系统/子系统/实验/证据，编辑假设参数及预演运行状态。
- [视觉规范](DESIGN.md)：组件、布局，以及由该 HTML 原型演进的 TypeScript 浏览器工作台。
- [需求草案](docs/REQUIREMENTS.md)、[总体架构](docs/ARCHITECTURE.md)、[数据合同](docs/DATA_CONTRACT.md)。
- [阶段路线图](docs/ROADMAP.md)；[论文与数据登记](docs/REFERENCES.md)；[证据登记](docs/evidence/README.md)。公开来源的可再分发文件和 SHA-256 清单在 [docs/references/](docs/references/README.md)。这些登记尚未用作科学验证。
- [第一切片工作台信息架构](docs/WORKBENCH.md)：操作台分区、对照、追溯，以及未验证和仿真数据的标记。界面在 [workbench/](workbench/README.md)，只呈现命令行结果。
- [TypeScript 工作台](workbench/README.md)：读取 Go 命令行对照和 glTF 显示夹具。不在浏览器里求解。
- [人工构建](docs/BUILD.md)：从取得私有仓库到核对 Go 与 Node、测试并构建命令行、检查工作台、开发服务器、生产预览，以及低配机器上的精简路径。
- [能力与边界说明（草案）](docs/CAPABILITIES.md)：试用前可读的能力与限制，供人工审阅，不对外分发承诺。
- 命令行 `cmd/sat`：读取两份冻结方案，打印未验证差值、能量/功率账本、账本旁的地影焦耳收支和单因素对照，并用 `compare-report` 写出 Markdown 或 JSON 报告，再用 `sweep` 沿高度、LTAN 或能源参数写出一维权衡表与 CSV，再用 `sweep-grid` 在两个已授权参数上写出二维权衡网格，再用 `batch-compare` 对至少两份冻结方案写出横向权衡表，再用 `doctor` 做只读自检，再用 `trade-pack` 按声明式清单一次写出可归档资料包，再用 `diff-pack` 只读对比两份资料包的清单与字节差异，再用 `verify-pack` 只读核验资料包目录的完整性、防篡改哈希与诚实边界，再用 `validate` 只读校验一份方案 JSON 的结构、参数边界与冻结身份预览，再用 `init-scheme` 从四套预设克隆干净方案文件，再导出 glTF。用法见下文。

网页无外部服务依赖、没有真实卫星求解器。界面样例值、资产和播放数据属于产品交互示意，科学验证状态为未验证。

## 技术基线

已确认：物理核心、命令行和可复算/可回放实验使用 Go 1.27.4；浏览器工作台继续使用 TypeScript 7.0.2，并以 ESLint 10.15.0 检查，由当前 prototype/ HTML 界面演进而来。版本锁定在仓库根 `go.mod` 的 `go 1.27.4` 与 `workbench/package.json`。Go 1.27.4 会去掉与 `go` 行相同的 `toolchain` 指令，留着它时默认的 `go test` 会在进入测试前退出，因此 `go.mod` 不重复写这一行。主数值求解路径在 Go。C++20、CMake/CTest 与 Qt 6 不再作为拟议基线。Qt 可选且延后，不是主工作台。第一切片已有未验证估算和 glTF 导出。工作台在 `workbench/`，只呈现这些输出。

仍保持与语言无关的架构原则：物理核心与界面隔离、显式端口和单位、冻结配置、失败原子性（拒绝的试步不提交），以及基于命令行的回放与复算。

产品定位、第一切片和工作规则已记录。第一切片的单位、坐标与时间合同已写入 [数据合同](docs/DATA_CONTRACT.md)：节点地方时是升交点地方时 LTAN。该合同不是科学核对。模型适用域和精度门槛仍须经领域评审。科学验收不阻挡阶段 C 与第一切片开工；已登记公开来源只作为输入，界面在模型未经科学核对前保持未验证。需要数据时公开来源优先；计算得到的仿真数据必须标明，且不能当作实测或验证参考。

## 几何

权威几何是 Go 方案里带单位、可冻结的参数：本体、帆板和散热面的尺寸、法向、面积、光学与热属性。网格文件不是权威，`.blend` 和 Three.js 场景图也不是。命令行把这份参数导出为 glTF，TypeScript 工作台用 Three.js 显示。FreeCAD 和 Blender 不是依赖，也不进入运行时。见议题 [#11](https://github.com/leopold1989/indigit-sat/issues/11) 与 [阶段路线图](docs/ROADMAP.md)。

## 第一切片命令

下面命令打印的光照、地影、功率裕度和温度是 simulated，科学状态是 unverified。默认温度是两个稳态节点：帆板节点与本体节点，二者不交换热量。可选本体到散热面导热大于 0 时，散热面成为第三个稳态节点。0 或 JSON 缺省时仍是两个节点。节点地方时标为升交点地方时 LTAN（词 `ltan`）。LTDN 不是方案输入。

### 子命令索引（与 `cmd/sat` 注册一致）

| 子命令 | 作用 |
|---|---|
| `compare` | 两份冻结方案的对照文本 |
| `compare-report` | 可存档 Markdown 或 JSON 对照报告 |
| `sweep` | 单参数一维扫频（Markdown / JSON / CSV） |
| `sweep-grid` | 两参数二维权衡网格（Markdown / JSON / CSV） |
| `batch-compare` | 多方案中立权衡表（至少两份，最多 20 份） |
| `doctor` | 仓库只读自检（Go、预设方案、因素、夹具字节；可选 `--dist` 核验演示包） |
| `trade-pack` | 按清单写出离线权衡资料包 |
| `diff-pack` | 两份资料包的清单与字节差异 |
| `verify-pack` | 单份资料包完整性、哈希与诚实边界 |
| `validate` | 单份方案 JSON 结构与冻结身份预览 |
| `init-scheme` | 从四套预设克隆干净方案 JSON |
| `compare-factor` | 三十项授权因素之一的单因素对照 |
| `run` | 单份方案的完整运行文本 |
| `cases` | 列出三份命名工况 |
| `apply-case` | 套用命名工况并写出对照 |
| `access` | 成像访问采样序列 JSON |
| `export-gltf` | 参数方案导出 glTF |
| `reference-eclipse` | 可选圆柱/圆锥地影参考并排 |
| `launch-constraint` | 发射约束与入轨一致性 |
| `coverage` | 多星成像覆盖与重访（至少两份访问） |
| `isl` | 两至三轨星间几何视线 |
| `validation-record` | 验证台账（参考测量仍为 missing） |

用法与参数以 `go run ./cmd/sat help` 为准。新增子命令须同时更新 `usage()`、本表与本节示例。

```bash
go test ./...
go run ./cmd/sat doctor
go run ./cmd/sat doctor --format json
go run ./cmd/sat doctor --dist workbench/dist
go run ./cmd/sat compare --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json
go run ./cmd/sat compare-report --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json
go run ./cmd/sat compare-report --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json --format json
go run ./cmd/sat compare-report --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json --sweep /tmp/sweep-altitude.json --sweep /tmp/sweep-ltan.json
go run ./cmd/sat compare-report --a configs/schemes/scheme-6u-dd.json --b configs/schemes/scheme-6u-am.json
go run ./cmd/sat sweep --scheme configs/schemes/scheme-a.json --param ltan_hours --from 6 --to 12 --step 1.5
go run ./cmd/sat sweep --scheme configs/schemes/scheme-a.json --param ltan_hours --from 6 --to 12 --step 1.5 --format json
go run ./cmd/sat sweep --scheme configs/schemes/scheme-a.json --param array_cell_efficiency --from 0.3 --to 0.4 --step 0.1 --format csv
go run ./cmd/sat sweep --scheme configs/schemes/scheme-b.json --param battery_capacity_j --from 54000 --to 108000 --step 54000 --format csv
go run ./cmd/sat sweep-grid --scheme configs/schemes/scheme-a.json --x-param altitude_m --x-min 500000 --x-max 600000 --x-steps 3 --y-param ltan_hours --y-min 6 --y-max 10.5 --y-steps 3
go run ./cmd/sat sweep-grid --scheme configs/schemes/scheme-a.json --x-param altitude_m --x-min 500000 --x-max 600000 --x-steps 3 --y-param ltan_hours --y-min 6 --y-max 10.5 --y-steps 3 --format json
go run ./cmd/sat sweep-grid --scheme configs/schemes/scheme-a.json --x-param altitude_m --x-min 500000 --x-max 600000 --x-steps 3 --y-param ltan_hours --y-min 6 --y-max 10.5 --y-steps 3 --format csv
go run ./cmd/sat batch-compare --scheme configs/schemes/scheme-a.json --scheme configs/schemes/scheme-b.json --scheme configs/schemes/scheme-6u-dd.json --scheme configs/schemes/scheme-6u-am.json
go run ./cmd/sat batch-compare --scheme configs/schemes/scheme-a.json --scheme configs/schemes/scheme-b.json --format json
go run ./cmd/sat batch-compare --scheme configs/schemes/scheme-a.json --scheme configs/schemes/scheme-b.json --format csv
go run ./cmd/sat trade-pack --spec configs/packs/default-sso-trade-pack.json --out-dir /tmp/sso-trade-pack
go run ./cmd/sat diff-pack --base /tmp/sso-trade-pack --head /tmp/sso-trade-pack
go run ./cmd/sat verify-pack --dir /tmp/sso-trade-pack
go run ./cmd/sat verify-pack --dir /tmp/sso-trade-pack --format json
go run ./cmd/sat validate --scheme configs/schemes/scheme-a.json
go run ./cmd/sat validate --scheme configs/schemes/scheme-a.json --format json
go run ./cmd/sat validate --scheme configs/schemes/scheme-a.json --format json --out /tmp/scheme-a-validate.json
go run ./cmd/sat init-scheme --out /tmp/my-scheme.json --from scheme-a --id my-scheme --name 我的方案
go run ./cmd/sat run --scheme configs/schemes/scheme-a.json
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-b.json --factor altitude
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-b.json --factor ltan
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-attitude.json --factor attitude
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-pointing.json --factor array_pointing
go run ./cmd/sat compare-factor --base configs/schemes/scheme-b.json --other configs/schemes/scheme-battery.json --factor battery_capacity
go run ./cmd/sat compare-factor --base configs/schemes/scheme-b.json --other configs/schemes/scheme-battery-usable-fraction.json --factor battery_usable_fraction
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-battery-charge-discharge-efficiency.json --factor battery_charge_discharge_efficiency
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-radiator.json --factor radiator_area
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-area.json --factor array_area
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-cell-efficiency.json --factor array_cell_efficiency
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-efficiency-temperature-coeff.json --factor array_efficiency_temperature_coeff
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-packing-factor.json --factor array_packing_factor
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-iam.json --factor iam
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-eol.json --factor eol
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-line-loss.json --factor line_loss
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-design-margin.json --factor design_margin
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-body-radiator-conductance.json --factor body_radiator_conductance
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-body-conductance.json --factor array_body_conductance
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-solar-absorptance.json --factor array_solar_absorptance
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-substrate-solar-absorptance.json --factor array_substrate_solar_absorptance
go run ./cmd/sat compare-factor --base configs/schemes/scheme-b.json --other configs/schemes/scheme-eclipse-load.json --factor eclipse_load
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-radiator-emissivity.json --factor radiator_emissivity
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-radiator-solar-absorptance.json --factor radiator_solar_absorptance
go run ./cmd/sat compare-factor --base configs/schemes/scheme-b.json --other configs/schemes/scheme-sunlit-load.json --factor sunlit_load
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-solar-declination.json --factor solar_declination
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-ir-emissivity.json --factor array_ir_emissivity
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-body-solar-absorptance.json --factor body_solar_absorptance
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-body-ir-emissivity.json --factor body_ir_emissivity
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-albedo.json --factor albedo
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-earth-ir.json --factor earth_ir
go run ./cmd/sat cases
go run ./cmd/sat apply-case --case hottest --base configs/schemes/scheme-a.json
go run ./cmd/sat apply-case --case coldest --base configs/schemes/scheme-a.json
go run ./cmd/sat apply-case --case unpowered --base configs/schemes/scheme-b.json
go run ./cmd/sat access --scheme configs/schemes/scheme-b.json --access configs/access/imaging-access-b.json
go run ./cmd/sat export-gltf --scheme configs/schemes/scheme-a.json --out /tmp/scheme-a.gltf
go run ./cmd/sat reference-eclipse --scheme configs/schemes/scheme-a.json --reference configs/reference/orekit-eclipse-umbra.json
go run ./cmd/sat reference-eclipse --scheme configs/schemes/scheme-b.json --reference configs/reference/orekit-eclipse-umbra.json
go run ./cmd/sat launch-constraint --scheme configs/schemes/scheme-launch-match.json
go run ./cmd/sat launch-constraint --scheme configs/schemes/scheme-launch-mismatch.json
go run ./cmd/sat coverage --scheme configs/schemes/scheme-a.json --access configs/access/imaging-access-a.json --scheme configs/schemes/scheme-b.json --access configs/access/imaging-access-b.json
go run ./cmd/sat isl --scheme configs/schemes/scheme-a.json --scheme configs/schemes/scheme-b.json
go run ./cmd/sat validation-record --scheme configs/schemes/scheme-a.json --scheme configs/schemes/scheme-b.json
```

`sat reference-eclipse` 是可选命令。不运行它时，对照、三十个因素、三份命名工况和方案 A 的冻结身份保持原样。它只读取已经跑过的 Orekit 13.1.10 圆锥本影记录，并排打印本仓库圆柱本影地影时长。方案 A 两侧都是 0.000000 s，差值 0.000000 s，仍然不写入 `unchanged_quantities`。方案 B 已发表时长是 2062.580341 s，参考时长是 2053.227009 s，差值是 -9.353332 s。这个差来自圆锥本影比圆柱本影短，不是高度或 LTAN 设错。参考值不写回光照、地影或能量账。输出标记 simulated，科学状态 unverified。这不是飞行预测，也不是 STK 或 GMAT 的替代。议题 #62 已经关闭。可选地影参考仍在。

`sat launch-constraint` 只打印方案里已经写下的质量、矩形包络和入轨假定，以及这些入轨数相对方案轨道高度和升交点地方时 LTAN 的一致性结论。高度和 LTAN 仍是方案输入。质量、包络和入轨假定不进入能量账，也不是授权因素。JSON 缺省没有 `launch` 时，方案 A 的冻结身份不变。没有这一字段的方案会被拒绝，不写出半成品。示例是 assumed：质量 8 kg，包络 0.3 m、0.2 m、0.4 m。一份与方案轨道一致，结论是 consistent。另一份方案轨道仍是 500000 m 和 6 h，入轨假定是 600000 m 和 10.5 h，结论是 inconsistent。输出标记 simulated，科学状态 unverified。这不是火箭飞行，也不是运载选型。

`sat coverage` 读取至少两份已经写下的成像访问。沿轨角和跨轨角必须相同，这才是同一个假定区域，在各自的轨道几何帧里。方案 B 用已有访问。方案 A 补一份 assumed 访问，角度相同。命令只抄已发表序列的几何可达和光照结论。两份都是 covered，判定都是 target_eclipse。方案 A 的目标太阳高度是 -0.090086 rad，方案 B 是 -0.279079 rad。重访间隔没有发表，写成 missing。高度和 LTAN 仍是方案输入，不进入能量账，也不是授权因素。输出标记 simulated，科学状态 unverified。这不是星座运行台，也不是星历预报，也不是星间链路。

`sat isl` 对两份或三份已经写下的设计轨道，写出假定轨道正午的几何视线。方案没有沿轨相位，所以 ψ 写成 0，来源 assumed。历元和地名保持 missing。地球半径和太阳赤纬必须相同。示例两侧都是 6378137 m 和 0 rad，来源 assumed。方案 A 半长轴 6878137.000000 m，倾角 1.699982 rad。方案 B 半长轴 6978137.000000 m，倾角 1.706716 rad。距离 8903637.954640 m，地球遮挡，`geometric_los` 是 occulted。这些数标记 simulated。高度和 LTAN 仍是方案输入，不进入能量账，也不是授权因素。方案 A 的冻结身份不变。输出标记 simulated，科学状态 unverified。这一问最多三份方案。这不是星座运行台，也不是路由或调度，也不读取 TLE。

`sat compare-report` 读取与 `compare` 相同的两份方案，走同一条权威对照路径，写出可存档的中文 Markdown 或 JSON 报告。默认格式是 markdown。`--out` 写出文件，stdout 仍打印同一份报告。数值只抄已经发表的对照，不另算。方案 A 与方案 B 的冻结身份仍是 `sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92` 与 `sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f`。日照分数、地影时长、发电、功率裕度和温度包络与 `compare` 的六位小数一致。方案 B 的帆板低值保持 missing。差值为 0 的量写成不变。方向只由已发表差值的符号决定。可选、可重复的 `--sweep <file.json>` 读取 `sat sweep --format json` 已经写出的扫频报告：校验 schema、必填字段、参数名、源方案身份与非空点集后，按传入顺序写入 JSON 的 `sweeps` 字段，并在 Markdown 末尾追加「附：参数扫频摘要」。摘要只抄已给出的点值、首尾和极值区间；扫频 JSON 未发表的轨道周期保持 missing。不重算扫频数值，不排名，不涂通过或失败。不传 `--sweep` 时 Markdown 与 JSON 与原先逐字节一致。非法 JSON、空点集或缺失必要字段时返回非 0，不写出半成品。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

`sat sweep` 读取一份冻结方案，沿 `altitude_m`、`ltan_hours`、`battery_capacity_j`、`array_cell_efficiency`、`sunlit_load_w` 或 `eclipse_load_w` 做一维扫频。`battery_capacity_j` 改 `assumptions.battery.energy_capacity_j`，单位 J，不换算成 Wh。`array_cell_efficiency` 同步改各翼共同的 `cell_efficiency`。每个采样点克隆输入方案，只改指定参数，再走现有 `Run` 与内核端口，不改源文件，也不另写求解器。默认格式是 markdown。`--format csv` 用标准库写出表头与每一行的诚实列。点数上限 50。数值保留六位小数，缺值保持 missing。温度由已发表的开尔文包络换算为摄氏度；任一端缺失则该端保持 missing。方案 A 的冻结身份不变。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

`sat sweep-grid` 读取一份冻结方案，在两个不同的已授权扫频参数上做二维网格。两轴参数必须不同，且都取自 `altitude_m`、`ltan_hours`、`battery_capacity_j`、`array_cell_efficiency`、`sunlit_load_w`、`eclipse_load_w`。每轴用 `--x-min` / `--x-max` / `--x-steps` 与 `--y-min` / `--y-max` / `--y-steps`。每轴步数必须在 2 到 11 之间，总网格点数不超过 64。每个网格点克隆输入方案，只改两轴指定参数，再走现有 `Run` 与内核端口，不改源文件，也不另写求解器。默认格式是 markdown，按指标写出二维矩阵和网格汇总表。JSON 用 `--format json`，CSV 用 `--format csv`，每一行是一个 `(x, y)` 网格点并带诚实列。`--out` 写出文件，stdout 仍打印同一份报告。数值保留六位小数，缺值保持 missing。温度由已发表的开尔文包络换算为摄氏度；任一端缺失则该端保持 missing。参数非法时返回 2。方案 A 的冻结身份不变。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met，并保留基础方案的源 SHA-256 与冻结身份预览。这不是科学验收。

`sat batch-compare` 读取至少两份已经写下的冻结方案，按 `--scheme` 的输入顺序逐份走现有 `Run` 与内核端口，写出中立工程权衡表。默认格式是 markdown。JSON 用 `--format json`。`--format csv` 用标准库写出表头与每一行的诚实列。方案数上限 20。`--out` 写出文件，stdout 仍打印同一份报告。汇总 `scheme_id`、源文件 SHA-256、冻结身份、轨道高度、升交点地方时 LTAN、日照分数、地影时长、发电、母线负载、功率裕度、地影结论和本体/帆板温度包络。缺值保持 missing。不排名，不写推荐方案，也不另作判定。方案 A 与方案 B 的冻结身份不变。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

`sat doctor` 对 `--root` 指向的仓库根做只读自检。默认根目录是 `.`，默认格式是 `md`。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。它核对 Go 运行时版本与平台、`configs/schemes/scheme-a.json`、`scheme-b.json`、`scheme-6u-dd.json`、`scheme-6u-am.json` 是否可读并通过领域校验，并核对方案 A 与方案 B 的冻结身份仍是 `sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92` 与 `sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f`。授权因素总数必须等于 30。工作台夹具 `compare.txt`、`batch-compare.json`、`sweep-altitude.json`、`sweep-ltan.json`、`sweep-grid-altitude-ltan.json` 必须存在且非空。后四份 JSON 还要与当前 `RunBatchCompare`、`RunSweep`、`RunSweepGrid` 的 JSON 逐字节一致。高度扫频是 450000 到 650000、步长 25000，共 9 点。LTAN 扫频是 6 到 12、步长 1，共 7 点。二维网格是方案 A 的 `altitude_m` 500000 到 600000、5 步，与 `ltan_hours` 6 到 12、5 步，共 25 点。可选 `--dist <dir>` 再只读核验离线静态演示包：`<dir>/index.html` 存在且不含 `"/fixtures/"`、`"/assets/"` 等绝对根路径，也不静态引用 `three-vendor`；`<dir>/assets/` 存在且不含 `.map` sourcemap；主入口 `index-*.js` 不超过 200 KiB，主 CSS `index-*.css` 不超过 45 KiB，懒加载 `three-vendor-*.js` 不超过 700 KiB，并报出实际字节；`<dir>/fixtures/` 关键已发表夹具与 `--root` 仓库 `workbench/public/fixtures/` 逐字节一致。不传 `--dist` 时 Markdown 与 JSON 与原先逐字节一致。不改仓库文件，也不改演示包目录。全部通过返回 0；任一检查项失败仍先打印完整报告，再返回非 0。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

`sat trade-pack` 读取一份声明式 JSON 清单，把方案对照、多方案权衡和一维扫频打成一个可归档的离线工程资料包。示例清单是 `configs/packs/default-sso-trade-pack.json`：对照用方案 A 与方案 B，批量权衡用四份预设方案，扫频是方案 A 的 `altitude_m` 从 450000 到 650000、步长 25000，以及 `ltan_hours` 从 6 到 12、步长 1。6U 方案文件名是 `scheme-6u-dd.json` 与 `scheme-6u-am.json`。命令是 `go run ./cmd/sat trade-pack --spec configs/packs/default-sso-trade-pack.json --out-dir /tmp/sso-trade-pack`。方案相对路径默认相对清单所在目录解析；传入 `--root` 时相对该基准目录解析。成功时写出 `compare.md`、`compare.json`、`batch-compare.md`、`batch-compare.json`、`batch-compare.csv`、`sweep-altitude.*`、`sweep-ltan.*`、总索引 `README.md` 和 `manifest.json`。`manifest.json` 记录清单 SHA-256、参与方案的去重冻结身份、每份产物的字节数与 SHA-256，以及诚实边界。清单不含时间戳或机器绝对路径，同一输入连续两次写出的文件逐字节一致。失败时返回非 0，不留下半成品，也不改 `configs/schemes/` 下的冻结方案。方案 A 与方案 B 的冻结身份不变。授权因素仍是三十项。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

`sat diff-pack` 只读对比两份已经写出的离线权衡资料包。命令是 `go run ./cmd/sat diff-pack --base /tmp/sso-trade-pack --head /tmp/sso-trade-pack-next`。`--base` 与 `--head` 必填。默认格式是 `md`。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。它严格读取两侧 `manifest.json`，拒绝未知字段和尾随垃圾数据，并核对清单相对路径与磁盘实际字节、SHA-256 一致。随后按方案编号和相对路径列出 `unchanged`、`changed`、`added` 或 `removed`。不改 `--base` 或 `--head` 目录内的任何文件。失败时返回非 0，不写出 `--out`。报告只记录逻辑身份、清单元信息与相对路径，不含时间戳、主机名或绝对磁盘路径。它只反映离线仿真资料包的字节与清单差异。方案 A 与方案 B 的冻结身份不变。授权因素仍是三十项。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

`sat verify-pack` 只读核验一份已经写出的离线权衡资料包。命令是 `go run ./cmd/sat verify-pack --dir /tmp/sso-trade-pack`。`--dir` 必填。默认格式是 `text`。JSON 用 `--format json`。它严格读取 `manifest.json`，拒绝未知字段和尾随垃圾数据，并核对每个产物的相对路径、磁盘字节与 SHA-256。清单路径若是绝对路径、空路径、含 `..` 的穿越路径，或解析后逃逸出资料包目录的符号链接，记为失败。随后递归扫描目录，把未在清单登记的多余文件按规范相对路径列出；`manifest.json` 自身除外，未登记的 `README.md` 也除外，若 `README.md` 已在清单中则按普通产物核验。对清单中的 JSON 产物核验 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied` 和 `Stage F: not_met` 仍在。不改 `--dir` 目录内的任何文件。全部通过返回 0；任一检查项失败仍先打印完整报告，再返回非 0。参数错误或目录、清单无法读取时把中文错误写到 stderr。报告按固定排序输出，不含时间戳或绝对磁盘路径。方案 A 与方案 B 的冻结身份不变。授权因素仍是三十项。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

`sat validate` 只读校验一份方案 JSON。命令是 `go run ./cmd/sat validate --scheme configs/schemes/scheme-a.json`。`--scheme` 必填。默认格式是 `text`。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。它复用既有方案解析、`core.Validate` 与规范冻结身份，不执行完整仿真，不改源文件。校验通过时打印方案 ID、名称、轨道高度、升交点地方时 LTAN、母线负载与帆板/电池关键输入摘要，以及源 JSON SHA-256 和冻结身份。方案 A 的冻结身份仍是 `sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92`，方案 B 仍是 `sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f`。解析或字段不合法时仍把完整诊断写到 stdout 并返回 1。参数错误时把中文错误写到 stderr 并返回 2。默认 `text` 在文件无法读取时把中文错误写到 stderr 并返回 2。`--format json` 在畸形 JSON、缺字段、数值越界或文件不存在时仍先写出完整 JSON 报告（以及 `--out` 文件，若指定），再返回非 0。JSON 字段包含 `valid`、`scheme_path`、`scheme_id`、`source_sha256`、`error`，以及 `output_marking`、`scientific_status`、`sat_req_007` 和 `stage_f`。不传 `--format` 或传入 `--format text` 时，成功与失败输出与原先逐字节一致。报告不含时间戳、主机名或绝对磁盘路径。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。校验通过只代表输入格式与工程约束成立，不是科学验收。

`sat init-scheme` 从仓库四套预设克隆一份干净的方案 JSON，不必手工拼接。命令是 `go run ./cmd/sat init-scheme --out /tmp/my-scheme.json --from scheme-a --id my-scheme --name 我的方案`。`--out` 必填。默认 `--from scheme-a`。`--from` 只接受 `scheme-a`、`scheme-b`、`scheme-6u-dd`、`scheme-6u-am`，也接受不带 `scheme-` 前缀的 `a`、`b`、`6u-dd`、`6u-am`。模板字节与 `configs/schemes/` 下同名预设同源。`--id` 与 `--name` 若提供则只替换这两项。目标已存在且未传 `--force` 时拒绝覆盖，原文件字节不变。写出后可继续 `sat validate`、`sat run`、`sat compare-report` 与 `sat trade-pack`。不改 `--id`/`--name` 从方案 A 或方案 B 生成时，冻结身份仍是 `sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92` 与 `sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f`。成功摘要不含时间戳、主机名或绝对磁盘路径。生成文件仍标记 simulated，科学状态 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这不是科学验收。

`configs/schemes/scheme-6u-dd.json` 与 `scheme-6u-am.json` 是公开教材量级的 6U 立方星太阳同步早期权衡预设。晨昏轨是 520000 m、LTAN 6 h；上午轨是同一高度、LTAN 10.5 h。本体 0.30 m × 0.10 m × 0.20 m 是圆整示意包络。两份方案的来源词全部是 `assumed`。方案合同不接受 `literature`。这些数不是任何真实型号的飞行遥测、实测或专有航天器数据，也不是已登记文献抄进方案的数值。对照命令是 `go run ./cmd/sat compare-report --a configs/schemes/scheme-6u-dd.json --b configs/schemes/scheme-6u-am.json`。上午轨在当前圆柱本影里地影时长大于 0。输出标记 simulated，科学状态 unverified。方案 A 与方案 B 的文件和冻结身份不因这两份预设而改变。授权因素仍是三十项。

`sat validation-record` 把方案 A 与方案 B 已经发表的对照量、辅助量、能量账和地影焦耳抄成验证台账。模型输出仍标 simulated，科学状态仍是 unverified。参考测量、误差和不确定度是 missing。校准来源与验证来源分开，两侧都是 missing。已登记文献仍是 input。方案 A 的功率裕度仍是 13.728951 W。方案 B 的帆板节点低值仍是 missing。方案 A 的冻结身份不变。授权因素仍是三十项。能量账和轨道输入不改写。输出不把仿真写成测量，也不把仿真当作 SAT-REQ-007 的参考。`sat_req_007` 是 not_satisfied，`stage_f_exit` 是 not_met。精度门仍等所有者与领域评审。这是阶段 F 的第一刀，因为科学验收不再是开工条件。SAT-REQ-007 仍未满足，阶段 F 仍未退出。

`sat cases` 列出三份命名工况。`sat apply-case` 把其中一份套到它声明的初态上，并写出每一项假定值。`difference_class` 是 `named_case`，不是单因素结论，也不是方案差值。最热和最冷的初态是方案 A。最热不改装填因子：所选吸收率与效率下，降低装填因子会升温，与默认系数下装填因子下降则降温的已发表对照不同号。方案 A 的地影时长为 0，所以最热也不改地影负载。整轨断电的初态是方案 B，只把日照负载和地影负载设为 0 W；没有授权因素可以关掉帆板发电。这些数字是 simulated，科学状态 unverified。这仍不是阶段 F。

两份示例同时改变轨道高度和节点地方时，姿态模式都是假定的 `nadir_pointing`，帆板指向都是 `body_fixed`，蓄电池容量都是假定的 54000 J，可用比例都是 0.8，充放电效率都是 1。`compare` 打印的差值是方案差值，不是单因素结论。上面的 `compare-factor` 从这些方案派生：初态是方案 A 时，只改高度，只改升交点地方时 LTAN，只改姿态模式，或只改帆板指向。姿态模式的另一取值来自 `scheme-attitude.json` 的 `velocity_roll_to_zenith`。它把本体 +Y 转到假定天顶，使帆板发电和功率裕度出现差值。帆板指向的另一取值来自 `scheme-array-pointing.json` 的 `sun_facing`。它在每个 ψ 把发电法向换成假定 `nadir_body_axes` 里的太阳方向，日照样本上的入射余弦为 1，账本上的轨道平均发电和功率裕度因此出现差值。光照和地影不使用这个指向。蓄电池容量的另一取值来自 `scheme-battery.json` 的 108000 J。因为方案 A 在当前圆柱本影里地影时长为 0，这一单因素以方案 B 为初态，只改容量。可用比例的另一取值来自 `scheme-battery-usable-fraction.json` 的 0.5，无量纲，来源仍是 assumed，范围仍是 (0, 1]。默认方案保持 0.8。这一比例已经把假定容量读成一次地影的可用能量，所以没有另造电池动力学。先以方案 A 为初态试过：`array_generation_w` 保持 43.728951 W，`power_margin_w` 保持 13.728951 W，本体节点低值保持 255.729250 K，高值保持 260.176601 K，帆板节点两端保持 305.188877 K，绝对差不到 1 W 或 1 K，所以改用方案 B，也不改高度、LTAN、容量或负载。发表用的命令以方案 B 为初态，只改 `assumptions.battery.usable_fraction.value`。`battery_usable_energy_j` 从 43200.000000 J 变为 27000.000000 J，`eclipse_energy_margin_j` 从 -18677.410238 J 变为 -34877.410238 J，差值都是 -16200.000000 J。`eclipse_load_energy_j` 保持 61877.410238 J，`eclipse_generation_energy_j` 保持 0.000000 J。`array_generation_w` 保持 10.774676 W，`power_margin_w` 保持 -19.225324 W。本体节点低值保持 205.973620 K，高值保持 275.017099 K；帆板节点低值缺失，高值保持 239.983356 K。这六项差值为 0，写入 `unchanged_quantities`。`illumination_sunlit_fraction`、`eclipse_duration_s`、轨道高度和合成的 `bus_load_w` 即使差值为 0 也不写入 `unchanged_quantities`。两侧结论都是 deficit。这些数字是 simulated。这不是充放电效率，也不是电池 I-V 库，也不是多圈荷电状态。充放电效率的另一取值来自 `scheme-battery-charge-discharge-efficiency.json` 的 0.8，无量纲，来源仍是 assumed，范围仍是 (0, 1]。默认方案是 1。现有单圈地影账只有可用能量这一处可以乘入它，所以充电与放电合成一个因素。先以方案 A 为初态：地影时长是 0，但可用能量不乘地影时长，`battery_usable_energy_j` 与 `eclipse_energy_margin_j` 都从 43200.000000 J 变为 34560.000000 J，差值都是 -8640.000000 J，所以不改用方案 B，也不改高度、LTAN、容量或可用比例。`array_generation_w` 保持 43.728951 W，`power_margin_w` 保持 13.728951 W，本体节点低值保持 255.729250 K，高值保持 260.176601 K，帆板节点两端保持 305.188877 K。地影负载抽取和地影发电两侧都是 0.000000 J。这六项差值为 0，写入 `unchanged_quantities`。发表要求绝对差至少 1 J，不用 1 W 或 1 K 当作门槛。这些数字是 simulated。命令行在能量/功率账本旁边打印地影焦耳收支。这些焦耳数不加入 `power_margin_w`。散热面积的另一取值来自 `scheme-radiator.json` 的 `radiators[0].width_m` = 1 m。这一单因素以方案 A 为初态，只改这一宽度，高度保持 0.4 m，面积从 0.2 m² 变为 0.4 m²。温度包络因此出现差值。轨道平均发电、`power_margin_w` 和地影焦耳项不随这一面积改变，命令行写明差值为 0。帆板面积的另一取值来自 `scheme-array-area.json`：两翼共同的 `width_m` 从 0.4 m 改为 0.8 m，高度保持 0.3 m，每翼面积从 0.12 m² 变为 0.24 m²。这一单因素以方案 A 为初态，只改这一共同宽度。轨道平均发电和 `power_margin_w` 因此出现差值。差值为 0 的地影焦耳写入 `unchanged_quantities`。帆板电池效率的另一取值来自 `scheme-array-cell-efficiency.json`：两翼共同的 `cell_efficiency` 从 0.3 改为 0.4，无量纲，来源仍是 assumed。这一单因素以方案 A 为初态，只改这一共同效率。`packing_factor`、太阳吸收率、宽度、高度和帆板指向保持不变。`array_generation_w` 从 43.728951 W 变为 58.305268 W，`power_margin_w` 从 13.728951 W 变为 28.305268 W，差值都是 14.576317 W。四项地影焦耳差值为 0，写入 `unchanged_quantities`。`array_temperature_envelope_low_k` 从 305.188877 K 变为 294.438079 K，差值 -10.750798 K。`array_temperature_envelope_high_k` 从 305.188877 K 变为 294.438079 K，差值 -10.750798 K。本体节点两端差值为 0，写入 `unchanged_quantities`。这两端留在对照表。这些数字是 simulated。电热残差仍使用合成后的轨道平均 `bus_load_w`，不把发电余量当作热输入。这不是温度相关效率，也不是电池曲线库。以方案 B 为初态再核一次时，地影时长大于 0，地影焦耳的差值仍是 0；温度低值差值为 0，写入 `unchanged_quantities`，温度高值留在对照表。发表用的命令仍以方案 A 为初态。这仍不是阶段 F，也不表示 SAT-REQ-007 已经满足。效率温度系数的另一取值来自 `scheme-array-efficiency-temperature-coeff.json`：两翼共同的 `efficiency_temperature_coeff_per_k` 从缺省的 0 改为 -0.005 1/K，来源仍是 assumed，范围是 [-0.006, 0]。默认 0 不写入 JSON，也不进入冻结身份，发电不读取温度。非零时 η = cell_efficiency × (1 + coeff × (T_array − 300 K))。这条线性关系是靠近 300 K 的一阶形式，不是飞行预测。T_array 是常效率残差下该样本的帆板节点温度，不是本体温度。300 K 和 -0.005 都是假定圆整值，不是数据表，也不是已接受的科学输入。-0.005 1/K 是偏陡的假定灵敏度，不是 30% 这一类电池的估计。未核对的公开范围只作适用域说明：硅电池相对功率系数常常约每 K −0.35% 到 −0.55%，三结空间电池常常约每 K −0.19% 到 −0.25%，参考温度靠近 25 °C 或 28 °C，数据表不到 240 K。这些百分数不写入求解器。修正不写回直射残差，温度也不再解一次。这不是电池 I-V 库，也不是 DET 电压模型。Gomez-San-Juan 等 IEEE TAES 2020 只作为流程边界。这一单因素以方案 A 为初态。`array_generation_w` 从 43.728951 W 变为 42.594431 W，`power_margin_w` 从 13.728951 W 变为 12.594431 W，差值都是 -1.134521 W。本体节点保持 255.729250 / 260.176601 K，帆板节点保持 305.188877 / 305.188877 K，四项地影焦耳差值为 0，写入 `unchanged_quantities`。以方案 B 再核时，帆板低值两侧缺失，不写成不变，也不写成 0 K；发电从 10.774676 W 变为 14.007976 W。这是约 240 K 上的线性外推，比 300 K 低约 60 K，不确定度大，不是可靠的冷况增益。这些数字是 simulated，科学状态 unverified。这仍不是阶段 F，也不表示 SAT-REQ-007 已经满足。帆板装填因子的另一取值来自 `scheme-array-packing-factor.json`：两翼共同的 `packing_factor` 从 0.9 改为 0.7，无量纲，来源仍是 assumed，范围仍是 (0, 1]。这一单因素以方案 A 为初态，只改这一共同装填因子。`cell_efficiency`、太阳吸收率、宽度、高度和帆板指向保持不变。`array_generation_w` 从 43.728951 W 变为 34.011407 W，`power_margin_w` 从 13.728951 W 变为 4.011407 W，差值都是 -9.717545 W。四项地影焦耳差值为 0，写入 `unchanged_quantities`。`array_temperature_envelope_low_k` 与 `array_temperature_envelope_high_k` 都从 305.188877 K 变为 298.993564 K，差值 -6.195313 K。本体节点两端差值为 0，写入 `unchanged_quantities`。这两端留在对照表。这些数字是 simulated。电热残差仍使用合成后的轨道平均 `bus_load_w`，不把发电余量当作热输入。发电表面的直射热残差按装填因子拆成电池区与基板区。默认基板太阳吸收率 0.4 低于电池区热系数，所以装填因子下降时温度下降。发电不乘太阳吸收率，残差不是功率账瓦特的补数。这不是遮挡模型，也不是电池曲线库。以方案 B 为初态再核一次时，地影时长大于 0，地影焦耳的差值仍是 0；温度低值差值为 0，写入 `unchanged_quantities`，温度高值留在对照表。发表用的命令仍以方案 A 为初态。这仍不是阶段 F，也不表示 SAT-REQ-007 已经满足。可选线损分数来自 `scheme-line-loss.json` 的 `assumptions.line_loss_fraction` = 0.05，无量纲，来源 assumed，范围 [0, 1)。默认是 0，JSON 可以不写，0 不进入冻结身份。这一单因素以方案 A 为初态，只改这一分数。0 时送到母线的电功率与缺省发电相同。非零时该电功率再乘 (1 − 分数)，不写回直射热残差，温度包络不随它改变。`array_generation_w` 从 43.728951 W 变为 41.542504 W，`power_margin_w` 从 13.728951 W 变为 11.542504 W，差值都是 -2.186448 W。本体节点保持 255.729250 / 260.176601 K，帆板节点保持 305.188877 / 305.188877 K，四项地影焦耳差值为 0，写入 `unchanged_quantities`。以方案 B 为初态、同一 0.05 再核一次时，发电从 10.774676 W 变为 10.235942 W，差值 -0.538734 W，不到 1 W，所以不发表，也不把示例改成讲义里的百分数。0.05 是假定圆整值。这不是入射角，也不是寿命末期，也不是设计裕度。议题 #61 的第一切片只开始这一项，议题仍然开着。这些数字是 simulated，科学状态 unverified。这仍不是阶段 F，也不表示 SAT-REQ-007 已经满足。可选入射角修正来自 `scheme-iam.json` 的 `assumptions.iam_b0` = 3，无量纲，来源 assumed，范围 [0, 5]。默认是 0，JSON 可以不写，0 不进入冻结身份。这一单因素以方案 A 为初态，只改这一系数。0 时直射因子仍是已有入射余弦。非零时，余弦为正的样本上再乘 max(0, 1 - iam_b0 * (1/cos - 1))，式子为负时取 0。同一因子写入发电和帆板直射热残差，帆板节点温度可以跟着变。反照、地球红外、本体面和散热面不乘。正入射时修正为 1。`array_generation_w` 从 43.728951 W 变为 42.626605 W，`power_margin_w` 从 13.728951 W 变为 12.626605 W，差值都是 -1.102346 W。帆板节点两端从 305.188877 K 变为 303.247076 K，差值 -1.941801 K，留在对照表。本体节点保持 255.729250 / 260.176601 K，四项地影焦耳差值为 0，写入 `unchanged_quantities`。以方案 B 为初态、同一 3 再核一次时，发电从 10.774676 W 变为 0.000000 W，差值 -10.774676 W。该轨道入射余弦更小，式子为负后直射取 0。绝对差超过 1 W，发表命令仍用方案 A，也不把示例加大。3 是假定圆整值，不是盖板测量，也不是讲义里约 0.05 或 0.1 的系数。这不是寿命末期，也不是设计裕度。议题 #61 的第二切片只写入这一项，议题仍然开着。这些数字是 simulated，科学状态 unverified。这仍不是阶段 F，也不表示 SAT-REQ-007 已经满足。可选寿命末期退化来自 `scheme-eol.json` 的 `assumptions.eol_degradation` = 0.03，无量纲，来源 assumed，范围 [0, 1)。默认是 0，JSON 可以不写，0 不进入冻结身份。这一单因素以方案 A 为初态，只改这一分数。0 时仍用寿初电池效率。非零时有效电池效率等于 cell_efficiency 乘 (1 − 分数)。发电和帆板直射热残差的电池区使用同一有效效率，帆板节点温度可以跟着变。基板区、反照、地球红外、本体面和散热面不乘。`array_generation_w` 从 43.728951 W 变为 42.417083 W，`power_margin_w` 从 13.728951 W 变为 12.417083 W，差值都是 -1.311869 W。帆板节点两端从 305.188877 K 变为 306.102402 K，差值 0.913525 K，不到 1 K，但仍留在对照表。本体温度和地影焦耳不变。以方案 B 为初态、同一 0.03 再核一次时，发电从 10.774676 W 变为 10.451436 W，差值 -0.323240 W，不到 1 W，所以不发表，也不把示例加大。0.03 是假定圆整值，不是讲义里剩余 93% 或少掉的 7%。讲义算例少掉的 7% 在方案 A 上是 3.061027 W，高于 1 W，所以这个示例不是为了跨过门槛而故意加大的陡峭假设。这不是设计裕度。议题 #61 的第三切片只写入这一项，议题仍然开着。这些数字是 simulated，科学状态 unverified。这仍不是阶段 F，也不表示 SAT-REQ-007 已经满足。设计裕度的另一取值来自 `scheme-design-margin.json`：`assumptions.design_margin_fraction` 从缺省的 0 改为 0.03，无量纲，来源 assumed。0.03 是假定圆整值，不是讲义里的 10% 或 20%。讲义算例的 designers margin 10% 在方案 A 上是 4.372895 W，growth margin 20% 在方案 A 上是 8.745790 W，都高于 1 W，所以 0.03 不是为了跨过门槛而故意加大的陡峭假设。这两个百分数不写入求解器、方案或夹具。这一单因素以方案 A 为初态，只改这一分数，几何、轨道、姿态、指向、电池效率、装填因子、效率温度系数、入射角修正、寿命末期退化和线损分数保持不变。命令是 `go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-design-margin.json --factor design_margin`。`changed_inputs` 只有 `assumptions.design_margin_fraction`。`array_generation_w` 从 43.728951 W 变为 42.417083 W，`power_margin_w` 从 13.728951 W 变为 12.417083 W，差值都是 -1.311869 W。本体节点保持 255.729250 / 260.176601 K，帆板节点保持 305.188877 / 305.188877 K，四项地影焦耳差值为 0，都写入 `unchanged_quantities`。0 时送到母线的电功率与缺省相同。非零时，线损已经缩放过的电功率再乘 (1 − 分数)。它是规划降额，不写回直射残差，温度包络不随它改变。地影样本仍是 0 W。这不是入射角，也不是寿命末期，也不是线损，也不是把负载或面积加大。同一 0.03 在方案 B 上的发电差是 -0.323240 W，绝对差不到 1 W，不发表，也不把示例加大。帆板低值两侧缺失，不写成不变，也不写成 0 K。议题 #61 的四项都已写入。这些数字是 simulated，科学状态 unverified。这仍不是阶段 F，也不表示 SAT-REQ-007 已经满足。帆板太阳吸收率的另一取值来自 `scheme-array-solar-absorptance.json`：两翼共同的 `solar_absorptance` 从 0.92 改为 0.6，无量纲，来源仍是 assumed。这一单因素先以方案 A 为初态，只改这一共同吸收率。它是直射残差里电池区的 α_sc，也仍缩放未拆分的整面反照，不进入发电，所以没有另造热项。`array_generation_w` 保持 43.728951 W，`power_margin_w` 保持 13.728951 W，差值都是 0，写入 `unchanged_quantities`。`array_temperature_envelope_low_k` 与 `array_temperature_envelope_high_k` 都从 305.188877 K 变为 276.589009 K，差值 -28.599867 K。本体节点两端差值为 0，写入 `unchanged_quantities`。这两端留在对照表。四项地影焦耳差值为 0，写入 `unchanged_quantities`。`illumination_sunlit_fraction` 保持 1.000000，`eclipse_duration_s` 保持 0.000000 s，合成的 `bus_load_w` 两侧都是 30 W。这三项即使差值为 0 也不写入 `unchanged_quantities`。这些数字是 simulated。温度两端的绝对差已经至少 1 K，所以不改用方案 B，也不改高度、LTAN、面积、姿态或指向。以方案 B 再核时，地影时长为 2062.580341 s，四项地影焦耳的差值仍是 0；温度低值差值为 0，写入 `unchanged_quantities`，帆板节点高值从 239.983356 K 变为 217.494030 K，差值 -22.489326 K。本体节点两端差值为 0。这不是视角系数，也不是多节点热网络。发表用的命令仍以方案 A 为初态。这仍不是阶段 F，也不表示 SAT-REQ-007 已经满足。基板太阳吸收率的另一取值来自 `scheme-array-substrate-solar-absorptance.json`：两翼共同的 `substrate_solar_absorptance` 从 0.4 改为 0.9，无量纲，来源仍是 assumed，范围仍是 (0, 1]。默认 0.4 是假定的圆整值，低于电池区已有的 0.92，用来区分基板区，不是登记过的材料光谱。直射热残差是 `solar_absorptance*(1-cell_efficiency)*packing_factor` 加上 `substrate_solar_absorptance*(1-packing_factor)`。发电不乘太阳吸收率，残差不是功率账瓦特的补数。反照仍用整面太阳吸收率，不拆分。不再把负残差记 0。这一单因素先以方案 A 为初态，只改这一共同值。`array_generation_w` 保持 43.728951 W，`power_margin_w` 保持 13.728951 W，差值都是 0，写入 `unchanged_quantities`。`array_temperature_envelope_low_k` 与 `array_temperature_envelope_high_k` 都从 305.188877 K 变为 311.167843 K，差值 5.978967 K。本体节点两端差值为 0，写入 `unchanged_quantities`。这两端留在对照表。四项地影焦耳差值为 0，写入 `unchanged_quantities`。温度两端的绝对差已经至少 1 K，所以不改用方案 B，也不改高度、LTAN、面积、装填因子、电池效率、帆板太阳吸收率或负载。文献只告知残差写法，不是已接受的科学输入。这些数字是 simulated。这仍不是阶段 F，也不表示 SAT-REQ-007 已经满足。太阳赤纬的另一取值来自 `scheme-solar-declination.json` 的 `assumptions.solar_declination_rad` = 0.4 rad，来源仍是 assumed。默认方案保持 0。这一单因素先以方案 A 为初态，只改这一数值。0.4 rad 不是测量，也不是某一历日，也不引入历元。方案 A 上 `array_generation_w` 从 43.728951 W 变为 42.489233 W，`power_margin_w` 从 13.728951 W 变为 12.489233 W，差值都是 -1.239718 W。`illumination_sunlit_fraction` 保持 1.000000，`eclipse_duration_s` 保持 0.000000 s，差值都是 0，不写入 `unchanged_quantities`。四项地影焦耳差值为 0，写入 `unchanged_quantities`。`body_temperature_envelope_low_k` 从 255.729250 K 变为 256.337661 K，差值 0.608411 K，留在对照表，不写入 `unchanged_quantities`。`body_temperature_envelope_high_k` 从 260.176601 K 变为 265.271286 K，差值 5.094685 K。`array_temperature_envelope_low_k` 与 `array_temperature_envelope_high_k` 都从 305.188877 K 变为 303.002463 K，差值 -2.186414 K。合成的 `bus_load_w` 两侧都是 30 W。这些数字是 simulated。绝对差已经至少 1 W，所以不改用方案 B，也不改高度、LTAN 或姿态。以方案 B 再核时，地影时长从 2062.580341 s 变为 2053.036056 s，`eclipse_load_energy_j` 从 61877.410238 J 变为 61591.081691 J，`eclipse_energy_margin_j` 从 -18677.410238 J 变为 -18391.081691 J。两段负载仍都是 30 W，合成的 `bus_load_w` 仍是 30 W。合成公式不改。这不是精密星历。这仍不是阶段 F，也不表示 SAT-REQ-007 已经满足。地影区间负载的另一取值来自 `scheme-eclipse-load.json` 的 `assumptions.eclipse_load_w` = 60 W。日照区间负载是 `assumptions.sunlit_load_w`。默认方案里这两段都是 30 W，轨道平均 `bus_load_w` 由它们按已发表的 `illumination_sunlit_fraction` 合成，结果仍是 30 W，标记 simulated，不再是独立假定输入。不改这两段时，已有瓦特、温度和焦耳数不变。因为方案 A 在当前圆柱本影里地影时长为 0，地影负载这一单因素以方案 B 为初态，只改地影负载。`eclipse_load_energy_j` 与 `eclipse_energy_margin_j` 因此出现差值。合成之后，这一负载还通过 `bus_load_w` 改变功率裕度和温度包络：`bus_load_w` 从 30 W 变为 40.666254 W，`power_margin_w` 从 -19.225324 W 变为 -29.891577 W，本体节点低值从 205.973620 K 变为 220.639272 K，高值从 275.017099 K 变为 281.625931 K。帆板节点高值差值为 0；帆板节点低值两侧缺失。发电差值为 0。这些焦耳数不加入 `power_margin_w`。散热发射率的另一取值来自 `scheme-radiator-emissivity.json` 的 `radiators[0].ir_emissivity` = 0.5。默认方案保持 0.85。这一单因素以方案 A 为初态，只改这一发射率。它同时用于该散热面的热辐射和地球红外吸收，温度包络是净结果。`body_temperature_envelope_low_k` 从 255.729250 K 变为 271.434816 K，`body_temperature_envelope_high_k` 从 260.176601 K 变为 276.155300 K。帆板节点两端差值为 0。轨道平均发电、`power_margin_w` 和地影焦耳差值为 0，写入 `unchanged_quantities`。散热太阳吸收率的另一取值来自 `scheme-radiator-solar-absorptance.json` 的 `radiators[0].solar_absorptance` = 0.6。默认方案保持 0.2，无量纲，来源仍是 assumed。这一单因素以方案 A 为初态，只改这一吸收率。先试方案 A：天顶面的轨道平均太阳入射不大，但温度高值已经移动，所以不改用方案 B，也不改法向或面积。`body_temperature_envelope_low_k` 保持 255.729250 K，差值 0，写入 `unchanged_quantities`。最冷样本上这块面的太阳入射余弦为 0，吸收率不进入该样本的热流。`body_temperature_envelope_high_k` 从 260.176601 K 变为 270.007808 K，差值 9.831207 K。帆板节点两端差值为 0，也写入 `unchanged_quantities`。这些温度是 simulated。轨道平均发电保持 43.728951 W，`power_margin_w` 保持 13.728951 W，四项地影焦耳差值为 0，一并写入 `unchanged_quantities`。以方案 B 为初态再核一次时，地影时长大于 0，地影焦耳的差值仍是 0，温度高值仍出现差值。这仍是单节点稳态包络。暴露本体面、帆板和散热面的红外发射计入这一包络。没有视角系数，没有多节点热网络，也没有涂覆库。日照负载的另一取值来自 `scheme-sunlit-load.json` 的 60 W。因为方案 A 的日照分数为 1，这一单因素以方案 B 为初态，只改日照负载。`power_margin_w` 从 -19.225324 W 变为 -38.559070 W，合成的 `bus_load_w` 从 30 W 变为 49.333746 W。地影焦耳差值为 0。本体节点低值从 205.973620 K 变为 230.709620 K，高值从 275.017099 K 变为 286.672930 K。帆板节点高值差值为 0；帆板节点低值两侧缺失。这些数字是 simulated。账本、地影焦耳、光照、地影、功率裕度、温度包络和 glTF 仍是 simulated。这不是六自由度，也不是姿态控制，也不是帆板驱动，也不是充电控制器，也不是多圈荷电状态，也不是工作模式库，也不是热有限元。失败的对照或导出不写出半成品。

`sat access` 用方案 B 和 `configs/access/imaging-access-b.json` 发表一次成像访问的采样序列。方案 B 在当前圆柱本影里有地影，远景能看见日照和地影。目标沿轨角 1.85 rad、跨轨角 0.055 rad，万向架限度各 0.1 rad，可成像范围 0.85 rad，机动 12 s，稳住 8 s，视场半角 0.04 rad。这些都是 assumed。本体姿态和相机万向架分开；超出万向架限度的角由本体补足。稳住中点的离底角是 0.789135 rad，万向架沿迹和跨轨都是 -0.100000 rad，本体转角 0.651278 rad，本体 +Z 与视线相差 0.141303 rad。目标太阳高度 -0.279079 rad，结论是几何可达，但目标在地影里，光照差。卫星仍在日照里。样本发电从巡航同 ψ 的 16.719325 W 变为 15.506427 W，样本功率裕度从 -13.280675 W 变为 -14.493573 W，变化都是 -1.212899 W。这些瓦特是 simulated，不是轨道平均账本，也不加入 `power_margin_w`。足迹分辨率缺失，不是已验证的 GSD。地面格网是示意。这不是六自由度，也不是姿态控制。失败时不写出半成品。写进本节不等于议题 [#34](https://github.com/leopold1989/indigit-sat/issues/34) 关闭。

可选帆板到本体导热来自 `scheme-array-body-conductance.json` 的 `assumptions.array_body_conductance_w_per_k` = 0.04，单位 W/K，来源 assumed，范围 [0, 20]。默认是 0，JSON 可以不写，0 不进入冻结身份。0 时帆板节点仍不与本体交换热量，本体到散热面的路径与原先相同。正数按 Q = G (T_array - T_body) 耦合，没有视角系数，也没有辐射导体。只有这一项为正时，散热面仍留在本体节点。两条导热都为正时才是三个节点。0.04 是偏陡的假定 what-if。Fernández-Soler 等 2023 把展开帆板铰链每处写成 0.0021 W/K，三处并列是 0.0063 W/K。0.0063 W/K 在方案 A 上四端都不到 1 K。同一文估计的展开帆板导热索是 0.2 W/K，在方案 A 上已经超过 5 K，所以 0.04 不是把示例抬到这条导热索。0.03 W/K 的本体高值差是 0.974267 K，不到 1 K。这些数不写入求解器。命令是 `go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-body-conductance.json --factor array_body_conductance`。方案 A 上本体节点从 255.729250 / 260.176601 K 变为 257.204205 / 261.454796 K，差值 1.474955 K 与 1.278196 K。帆板节点从 305.188877 / 305.188877 K 变为 303.762947 / 303.890047 K，差值 -1.425930 K 与 -1.298830 K。`array_generation_w` 保持 43.728951 W。方案 B 上同一 0.04 让原本缺失的帆板低值出现 126.709654 K，本体高值差不到 1 K，这是不确定度大的外推，不发表，也不加大示例。效率温度系数仍不写回直射残差；导热为正时，它读取耦合后的帆板节点温度。方案 A 上 -0.005 1/K 与 0.04 W/K 一起时发电是 42.893038 W，温度包络与不乘系数的耦合结果相同。0 或 JSON 缺省时，方案 A 冻结身份仍是 `sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92`。输出标记 simulated，科学状态 unverified。这不是飞行预测，也不是 Thermal Desktop。议题 #63 仍然开着。不写 Fixes #63。不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

已发表线性导热网络来自 `scheme-conductance-network.json` 的 `assumptions.conductance_network`。节点只允许帆板、本体，以及已经有散热面时的散热面。对照的另一侧是 `scheme-conductance-paths.json`：两条单项导热仍是帆板到本体 0.04 W/K 和本体到散热面 1 W/K，不写网络。网络一侧只多帆板到散热面 0.04 W/K。0.04 是假定圆整值，是六端都跨过 1 K 的最小 0.01 步。缺省或全部为 0 时不进入冻结身份，两个稳态节点仍不交换热量，两条单项路径仍按原先求解。这不是第三十一个授权因素。命令是 `go run ./cmd/sat compare --a configs/schemes/scheme-conductance-paths.json --b configs/schemes/scheme-conductance-network.json`。本体节点从 271.703093 / 274.746738 K 变为 273.031096 / 275.886106 K。帆板节点从 304.195855 / 304.286505 K 变为 302.427273 / 302.679933 K。散热节点从 239.817996 / 246.045721 K 变为 242.243634 / 248.139790 K。发电保持 43.728951 W。差值为 0 的发电、功率裕度和地影焦耳留在对照表，不写入 `unchanged_quantities`。样本瓦特不写入轨道账。输出标记 simulated，科学状态 unverified。这不是任意 N 节点热网络，也不是 Thermal Desktop。议题 #63 的一般热网络仍未完成，所以不写 Fixes #63。

## 工作台

`workbench/` 只呈现上面的对照和 glTF。命名工况在「工况」一节，锚点是 `#case-hottest`、`#case-coldest`、`#case-unpowered`。浏览器不套用因素。「只改一项」在页面上按子系统分成五组：轨道与光照（轨道高度、升交点地方时 LTAN、太阳赤纬）、姿态与指向（姿态模式、帆板指向）、负载与蓄电池（日照负载、地影负载、蓄电池容量、可用比例、充放电效率）、帆板发电（帆板面积、电池效率、装填因子、入射角修正、寿命末期退化、线损、帆板太阳吸收率）、热控（散热面积、散热发射率、太阳吸收率、本体到散热面导热、帆板到本体导热）。左侧「只改一项」用同一分组。成像过境仍是独立的 `#access`。可用比例的锚点是 `#factor-battery_usable_fraction`，分组在「负载与蓄电池」。充放电效率的锚点是 `#factor-battery_charge_discharge_efficiency`，也在这一组，排在可用比例之后。电池效率的锚点是 `#factor-array_cell_efficiency`。装填因子的锚点是 `#factor-array_packing_factor`。入射角修正的锚点是 `#factor-iam`，分组在「帆板发电」，排在装填因子之后。浏览器不把入射角修正乘进发电，也不重算发电或温度。寿命末期退化的锚点是 `#factor-eol`，分组在「帆板发电」，排在入射角修正之后。浏览器不把寿命末期退化乘进发电，也不重算发电或温度。线损的锚点是 `#factor-line_loss`，分组在「帆板发电」，排在寿命末期退化之后。浏览器不把线损乘进发电。设计裕度的锚点是 `#factor-design_margin`，分组在「帆板发电」，排在线损之后。浏览器不把设计裕度乘进发电，也不重算发电或温度。本体到散热面导热的锚点是 `#factor-body_radiator_conductance`，分组在「热控」。浏览器不把这一导热写进温度，也不重算温度。帆板到本体导热的锚点是 `#factor-array_body_conductance`，分组在「热控」末尾。浏览器不把这一导热写进温度，也不重算温度。已发表线性导热网络的锚点是 `#conductance-network`，挂在方案对照下一层，不是第三十一个按钮。浏览器只显示已经发表的对照，不解这个网络。星间视线的锚点是 `#isl`，也挂在方案对照下一层，不是第三十一个按钮，也不进入首屏。浏览器只显示已经发表的距离和地球遮挡，不求解视线。帆板太阳吸收率的锚点是 `#factor-array_solar_absorptance`。地影负载的锚点是 `#factor-eclipse_load`。散热发射率的锚点是 `#factor-radiator_emissivity`。太阳吸收率的锚点是 `#factor-radiator_solar_absorptance`。日照负载的锚点是 `#factor-sunlit_load`。太阳赤纬的锚点是 `#factor-solar_declination`。每一份对照分成瓦特账本、地影焦耳与 `eclipse_verdict`、温度包络，以及 `unchanged_quantities`。命令行点名且差值为 0 的量写成不变。进入该目录后：

```bash
npm ci
npm run versions
npm run tsc
npm run eslint
npm run check-fixtures
npm run check-unit
npm run dev
npm run build:demo
```

`npm run versions` 应打印 TypeScript 7.0.2 与 ESLint 10.15.0。`npm run build:demo` 先执行 `vite build`，再执行 `npm run check-demo-bundle`，写出可用相对路径打开的 `workbench/dist/`。显示夹具在 `workbench/public/fixtures/`，标记为 simulated 与 unverified，不是测量，也不是验证参考。`prototype/` 仍是交互原型。

工程验证在本地或 Agent 环境执行，不依赖 GitHub Actions。根目录运行 `go test ./...`（Go 1.27.4）。`workbench/` 用 `npm ci` 按锁定文件安装，再执行 `npm run tsc`、`npm run eslint`、`npm run check-fixtures` 和 `npm run check-unit`（Node.js 26.13.1 LTS，TypeScript 7.0.2，ESLint 10.15.0）。这些命令跑过只说明工程检查完成。不是科学验收，不表示阶段 F 或 SAT-REQ-007 已经完成。从取得仓库到这些检查、以及开发服务器和生产预览的顺序见 [人工构建](docs/BUILD.md)。议题 [#19](https://github.com/leopold1989/indigit-sat/issues/19) 为 not_planned，仓库已不再保留 Actions 工作流（见 [#80](https://github.com/leopold1989/indigit-sat/issues/80)）。
