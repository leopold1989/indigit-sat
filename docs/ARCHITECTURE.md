# 总体架构 · V0.1

架构说明。第一切片的 Go 核心、命令行和 glTF 导出已经在仓库里。单位、坐标与时间的第一切片合同见 docs/DATA_CONTRACT.md。科学验收尚未完成。继承的原则仍是：物理核心与界面隔离、明确端口、源数据身份、冻结配置、接受状态权威、失败原子性和独立科学验收。

## 模块关系

```mermaid
flowchart TD
    R[论文、公开数据、用户测量、标明的仿真] --> D[来源登记与输入适配]
    D --> C[冻结系统定义和实验配置]
    C --> A[应用服务和会话]
    A --> S[数值推进与组件接口]
    S --> E[环境/时间/坐标合同]
    S --> M[刚体状态模型]
    S --> P[电源和负载模型]
    S --> T[热状态模型]
    S --> L[受力及功率账本]
    S --> J[已接受状态和失败记录]
    J --> V[回放、对照、独立验证]
    A --> CLI[Go 命令行]
    A --> UI[TypeScript 浏览器工作台]
    V --> UI
    V --> CLI
```

## 分层与拟议文件目录

仓库根目录已有 Go module（`go.mod`），语言版本锁定为 Go 1.27.4。`workbench/` 锁定 TypeScript 7.0.2 与 ESLint 10.15.0，并呈现第一切片对照。界面读取 Go 命令行已经写出的夹具，不在浏览器里求解。`cmd/sat` 与 `internal/` 已放置第一切片：未验证的方案估算、两方案差值和 glTF 导出。`prototype/` 仍是交互原型。第一切片的操作台分区见 `docs/WORKBENCH.md`。

| 层 | 拟议目录 | 职责 |
|---|---|---|
| 数学/公共基础 | internal/math/ | 第一切片只有向量和有限性检查。本体坐标与时间见 docs/DATA_CONTRACT.md，本包不做参考系转换 |
| 核心 | internal/core/ | 第一切片保存可冻结方案、单位与来源校验，以及规范 JSON 的冻结身份。不读文件，不做光照或温度估算。积分与事件仍待后续 |
| 环境与时间 | internal/models/environment/ | 第一切片按 DATA_CONTRACT 的 LTAN 与圆轨道估算计算，输出未验证。不接入 UTC、TT、TDB 或星历参考系。轨道正午样本只把已经写下的设计轨道放到同一个球地球中心，不是星历 |
| 几何 | internal/models/geometry/ | 带单位的本体、帆板、散热面。权威几何是这些参数，不是导出的网格 |
| 系统模型 | internal/models/attitude/、internal/models/arraypoint/、internal/models/power/、internal/models/battery/、internal/models/thermal/、internal/models/ledger/、internal/models/imaging/ | 具有显式适用域的独立子系统，避免无依据/重复力或能量。第一切片的电源、热和能量/功率账本是未验证估算。姿态包只把冻结的模式词写成假定 nadir_body_axes 里的法向。帆板指向包再选择发电表面的入射法向：`body_fixed` 保持该法向，`sun_facing` 在每个 ψ 换成太阳方向。二者都不是姿态控制，也不是六自由度积分，也不是帆板驱动。账本合计只加功率端口。蓄电池包在账本旁计算一次地影的焦耳收支，不把这些焦耳加入 `power_margin_w`。热包默认是两个稳态节点；帆板节点拥有帆板平面，本体节点拥有暴露本体面和散热面，这两个节点不交换热量，遮挡面不计入。可选 `assumptions.body_radiator_conductance_w_per_k` 大于 0 时，散热面成为第三个节点 `radiator_node`，只与本体节点做假定线性导热，没有视角系数；0 或 JSON 缺省时仍是两个节点。可选 `assumptions.array_body_conductance_w_per_k` 大于 0 时，帆板节点与本体节点按 Q = G (T_array - T_body) 耦合，没有视角系数，也没有辐射导体；0 或 JSON 缺省时帆板仍不交换热量。两条导热都为正时才是三个节点。方案还可以发表 `assumptions.conductance_network`，只连接帆板、本体和已经有散热面时的散热面；缺省或全部为 0 时不进入冻结身份，也不改变上面的路径。正的帆板到散热面导热才解这个网络。这不是第三十一个授权因素，也不是任意 N 节点。这不是一般热网络，也不是飞行预测，也不是 Thermal Desktop；SAT-REQ-005 只改第一块散热面的 `width_m`，面积是该宽度乘以保持不变的高度，温度包络因此变化，发电、功率裕度和地影焦耳不变化。SAT-REQ-005 的 `radiator_emissivity` 只改第一块散热面的 `ir_emissivity`，默认保持 0.85；这一发射率同时用于该面的热辐射和地球红外吸收，温度包络是净结果。SAT-REQ-005 的 `radiator_solar_absorptance` 只改第一块散热面的 `solar_absorptance`，默认保持 0.2；它只缩放该面的太阳直射吸收和反照吸收，不进入发电或地影焦耳。温度高值因此变化，温度低值可以保持不变。发电表面的平面面积是 `width_m` 乘 `height_m`；SAT-REQ-005 的 `array_area` 只改各翼共同的 `width_m`，高度保持不变，这一面积进入发电，轨道平均发电和功率裕度因此变化。SAT-REQ-005 的 `array_cell_efficiency` 只改各翼共同的 `cell_efficiency`，无量纲，来源 assumed，默认保持 0.3；装填因子、太阳吸收率、宽度、高度和帆板指向保持不变。这一效率进入发电。电热残差仍使用合成后的轨道平均 `bus_load_w`，不把发电余量当作热输入。地影焦耳不随这一效率改变。温度包络按实际差值读取。这不是温度相关效率，也不是电池曲线库。可选的 `efficiency_temperature_coeff_per_k` 默认 0，范围 [-0.006, 0]，不读取温度；非零时只按帆板节点温度做靠近 300 K 的一次电修正，不写回直射残差，也不再解温度。-0.005 1/K 是偏陡的假定灵敏度，不是 30% 类电池的估计。这不是 DET，也不是电池 I-V 库。SAT-REQ-005 的 `array_packing_factor` 只改各翼共同的 `packing_factor`，无量纲，来源 assumed，范围 (0, 1]，默认保持 0.9；电池效率、太阳吸收率、宽度、高度和帆板指向保持不变。这一装填因子进入发电。电热残差仍使用合成后的轨道平均 `bus_load_w`，不把发电余量当作热输入。地影焦耳不随这一装填因子改变。温度包络按实际差值读取。这不是遮挡模型，也不是电池曲线库。SAT-REQ-005 的 `line_loss` 只改可选的 `assumptions.line_loss_fraction`，无量纲，来源 assumed，范围 [0, 1)，默认 0，JSON 可以不写，0 不进入冻结身份。0 时送到母线的电功率与缺省发电相同。非零时该电功率再乘 (1 − 分数)。它不写回直射残差，温度包络不随它改变。这不是入射角，也不是寿命末期，也不是设计裕度，也不是线束电阻网络。议题 #61 的第二切片增加可选的 `assumptions.iam_b0`，无量纲，来源 assumed，范围 [0, 5]，默认 0，JSON 可以不写，0 不进入冻结身份。0 时直射因子仍是已有入射余弦。非零时，余弦为正的样本上再乘 max(0, 1 - iam_b0 * (1/cos - 1))，式子为负时取 0。同一因子写入发电和帆板直射热残差，帆板节点温度可以跟着变。反照、地球红外、本体面和散热面不乘。正入射时修正为 1。这不是寿命末期，也不是设计裕度。议题 #61 的第三切片增加可选的 `assumptions.eol_degradation`，无量纲，来源 assumed，范围 [0, 1)，默认 0，JSON 可以不写，0 不进入冻结身份。0 时仍用寿初电池效率。非零时有效电池效率等于 cell_efficiency 乘 (1 − 分数)。发电和帆板直射热残差的电池区使用同一有效效率，帆板节点温度可以跟着变。基板区、反照、地球红外、本体面和散热面不乘。示例 0.03 是假定圆整值。议题 #61 的第四切片增加可选的 `assumptions.design_margin_fraction`，无量纲，来源 assumed，范围 [0, 1)，默认 0，JSON 可以不写，0 不进入冻结身份。0 时送到母线的电功率与缺省相同。非零时，线损已经缩放过的电功率再乘 (1 − 分数)。它是规划降额，不写回直射残差，温度包络不随它改变。示例 0.03 是假定圆整值。讲义算例的 10% 在方案 A 上是 4.372895 W，20% 在方案 A 上是 8.745790 W，都高于 1 W，所以这个示例不是故意加大的陡峭假设。百分数不写入求解器。这不是线损，也不是把负载或面积改成另一项。SAT-REQ-005 的 `array_solar_absorptance` 只改各翼共同的 `solar_absorptance`，无量纲，来源 assumed，默认保持 0.92。这一吸收率是直射残差里电池区的 α_sc，也仍缩放未拆分的整面反照，不进入发电。先试方案 A：0.6 已经让温度两端出现至少 1 K 的差，发电和功率裕度差值为 0，所以不改用方案 B。地影焦耳差值为 0。日照分数、地影时长、高度和合成的 `bus_load_w` 即使差值为 0 也不改写成不变。这不是视角系数，也不是多节点热网络。SAT-REQ-005 的 `array_substrate_solar_absorptance` 只改各翼共同的 `substrate_solar_absorptance`，无量纲，来源 assumed，范围 (0, 1]，默认 0.4。直射残差是 `solar_absorptance*(1-cell_efficiency)*packing_factor` 加上 `substrate_solar_absorptance*(1-packing_factor)`。发电不乘太阳吸收率。反照不拆分。先试方案 A：0.9 已经让温度两端出现至少 1 K 的差，发电和功率裕度差值为 0，所以不改用方案 B。文献只告知残差写法，不是已接受的科学输入。SAT-REQ-005 的 `solar_declination` 只改 `assumptions.solar_declination_rad.value`，单位 rad，来源 assumed，默认保持 0；它进入已有的 LTAN β 公式，不是精密星历，不是带日期的季节，也不引入历元。先试方案 A：0.4 rad 已经让发电、功率裕度和温度包络出现可读差，所以不改用方案 B。日照分数和地影时长差值为 0 时不改写成不变。地影焦耳按几何地影时长的实际差值读取。合成的 `bus_load_w` 公式不改。地影焦耳账使用 `assumptions.eclipse_load_w`。SAT-REQ-005 的 `sunlit_load` 只改 `assumptions.sunlit_load_w`。轨道平均 `bus_load_w` 由日照负载与地影负载按已发表的日照分数合成，标记 simulated，不再是独立假定输入。默认两段都是 30 W，所以不改它们时瓦特、温度和焦耳数不变。只改地影负载或只改日照负载都会通过这一合成负载进入瓦特账，并可能进入温度包络。地影焦耳仍只使用地影负载。成像包发表一次访问的采样：本体姿态和万向架分开，样本瓦特不进入轨道平均账本，不是姿态控制，也不是六自由度 |
| 内核身份 | internal/kernel/ | 光照、热包络和功率账本的标识与角色。Go interface 写在 environment、thermal、ledger。不放置求解，不加载进程外模块 |
| 应用 | internal/application/ | 校验、冻结、创建/推进会话、取消、记录、复算及比较。`Run`、`compare`、`compare-factor` 和 `apply-case` 发表光照、热包络和功率账本时只调用三份第一方端口 |
| 适配 | internal/adapters/schemejson/、internal/adapters/gltf/ | 读取方案 JSON，并把已校验的参数网格写成 glTF。glTF 不是几何权威。外部库依赖留在接口层；本切片不引入第三方几何库 |
| CLI | cmd/sat/ | 可重放实验、报告和诊断；只调用 Go 核心。`compare-report` 读取两份方案，走与 `compare` 相同的权威对照路径，写出中文 Markdown 或 JSON 报告。数值只抄已经发表的对照，不另算。缺值保持 missing。方向只由已发表差值的符号决定。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。`access` 发表一次成像访问的采样序列，不改轨道平均账本。`reference-eclipse` 只读取已记录的一份 Orekit 圆锥本影夹具，并排打印已发表圆柱本影时长。它不改环境模型，也不是插件宿主，也不实现光照端口。`launch-constraint` 只打印方案里已经写下的质量、包络和入轨假定，以及相对方案轨道的一致性结论。它不改高度或 LTAN，不进入能量账，也不是授权因素。`coverage` 只抄同一假定区域上已经发表的成像访问，写出几何覆盖。重访间隔没有发表时保持缺失。它不改高度或 LTAN，不进入能量账，也不是授权因素。`isl` 对两份或三份已经写下的设计轨道，写出假定轨道正午的距离和球地球遮挡。它不改高度或 LTAN，不进入能量账，也不是授权因素，也不读取星历目录 |
| 浏览器工作台 | workbench/（由 prototype/ 演进） | TypeScript，ESLint。第一切片呈现 Go 命令行的方案对照、glTF，以及一次成像访问的采样播放。播放中的插值只用于显示。地影参考区只显示该命令的原文，不重算地影。不放置主数值求解。信息架构见 docs/WORKBENCH.md；懒加载拆分、包体积预算与防漂移门禁见 docs/WORKBENCH_V4.md |
| 测试 | 各 Go 包内 `*_test.go`；跨包复算夹具可放 tests/ | 解析基准、模型契约、步长细化、失败原子性、数据来源、独立对照 |
| 资料 | data/, docs/references/, docs/evidence/ | 按许可、来源和 SHA 归档；大型文件外置 |

## 核心合同

1. 输入在入口校验单位、参考系、适用域和来源，构造不可变定义。设计假设标为 assumed。公开来源检索后仍不可得、且任务需要数值时，计算得到的仿真数据标为 simulated。二者都不得标为 measured，也不得当作验证参考。
2. 组件声明状态与输入输出端口，功率、热流与作用量明确正负方向和所有者；全系统汇总不得重复计算。第一切片的账本在 `internal/models/ledger`：发电为正的功率端口，负载记负号，功率裕度只等于这两个端口之和。光照、地影和温度不进入这个合计。地影区间的焦耳收支在 `internal/models/battery`，写在账本旁边，不进入 `power_margin_w`，也不把轨道平均功率再写成整轨焦耳。
3. 数值推进方式按后续方程特性、刚性与事件定义选择。先提供独立解析基准、守恒量及步长敏感性证据，再决定耦合方法。
4. 计算试步、拒绝试步与接受步骤分开；失败不提交半成品。记录时间、错误类别和完整配置身份。渲染和导出只读已接受状态。对照文本和 glTF 都先在内存里完成，再原子替换目标文件。失败时不写出半成品，不留下临时文件，也不截断已有输出。采样时刻不一致或账本审计不通过时，不返回一份已经拼好的对照。
5. 配置身份、源码提交、二进制与原始数据分别哈希。复算与科学对照是各自独立的验收项目。科学对照不作为阶段 C 或第一切片的开工条件。
6. 浏览器工作台只负责展示和草稿编辑。冻结、校验、执行、导出和复算通过应用层与 Go 命令行完成。主数值求解路径在 Go 核心。

## 计算内核端口

议题 [#74](https://github.com/leopold1989/indigit-sat/issues/74) 的第一切片把光照、热包络和功率账本写成 Go `interface`。这是编程里的端口合同，和上文的明确端口是同一件事。它不是网络 API，不是 QGIS 式插件宿主，也不是可以改宿主的加载器。

| 端口 | 位置 | 第一方实现 | 标识 |
|---|---|---|---|
| 光照 | `environment.Illumination` | `environment.CylindricalUmbra`，圆柱本影 | `environment.cylindrical_umbra` |
| 热包络 | `thermal.NodeEnvelope` | `thermal.SteadyNodesEnvelope`，现有稳态节点 | `thermal.steady_nodes` |
| 功率账本 | `ledger.PowerLedger` | `ledger.Composer`，只合计功率端口 | `ledger.power` |

发表路径在 `internal/application` 里写死这三份第一方值。`Run` 是对照、单因素和命名工况共用的求解入口：`factor.go` 只派生方案，`cases.go` 只套用已授权因素，二者都不另调求解函数。角色必须是 `authoritative`，标识必须是上表的三个名字。`internal/kernel.RequireAuthoritative` 拒绝空值、其他名字，以及角色为 `reference` 的实现。参考或替换实现必须把角色标成 `reference`，单独标记，不得写回已发表的日照分数、地影时长、功率裕度或温度包络。已有的 Orekit 圆锥本影夹具仍然是 `authority: false` 的参考记录。它不实现光照端口，也不进入 Go 构建。

热包络端口调用已经发表的稳态节点函数。默认仍是两个互不交换热量的节点。可选导热仍按已有公式耦合。正的帆板到散热面导热走已发表线性网络，仍由同一端口分派，不另写平衡方程。光照端口的 `Evaluate` 就是圆柱本影函数。太阳方向和样本地影计数仍留在第一方包内，供热和电源使用，不是第二套光照内核。功率账本端口的 `Compose` 就是现有账本组装。地影焦耳仍在账本旁边。帆板发电、一次电修正、样本地影计数和成像访问的样本瓦特仍是第一方包内函数，不是第四份发表内核。`isl` 只算设计轨道正午的几何视线，不实现光照端口。

新计算仍作为第一方 Go 包编译进核心。本切片不扫描目录，不调用 `plugin.Open`，不引入 Python 运行时。进程外发现和加载留到接口稳定并且真有第三方模块时。工作台不求解，夹具仍由命令行写出。输出标记 simulated，科学状态 unverified。这不是阶段 F，也不实现 DET 或尚未划清的一般热网络。

## 技术选择状态

已确认基线：物理核心、命令行和可复算/可回放实验使用 Go；浏览器工作台继续使用 TypeScript，并以 ESLint 检查，由当前 prototype/ 的 HTML 界面演进而来。主数值求解路径放在 Go。C++20、CMake/CTest 与 Qt 6 不再作为拟议基线。Qt 若采用，仅为可选且延后的界面，不是主工作台，也不进入核心目录。

开发工具链已锁定：Go 1.27.4（`go.mod` 的 `go 1.27.4`），TypeScript 7.0.2 与 ESLint 10.15.0（`workbench/package.json`）。与 `go` 行相同的 `toolchain` 指令不重复写入，否则这一版 Go 的默认 `go test` 会在进入测试前退出。2026-11-26 分别取自 go.dev 当前稳定版与 npm dist-tag `latest`。第三方模型、几何工具和 GPU 计算接口仍须先核实许可证和复现实验。当前交互原型使用原生 HTML/CSS/JavaScript 与原创示意图，无运行时依赖；它是工作台的界面来源，不是数值核心。

几何路线见议题 #11。权威几何是带单位的冻结参数。Go 导出 glTF，`workbench/` 用 Three.js 显示。不引入 FreeCAD、Blender 或 Python 运行时。`.blend` 与 Three.js 场景图都不是权威。第一切片的估算、账本和网格保持未验证；计算值标记为 simulated。拒绝输入时不写出网格、账本或差值。

## 工程防漂移门禁（非科学验收）

`cmd/sat/repo_guards_test.go` 中的 `TestApplicationAndWorkbenchNonTestSourcesUnderLineLimit` 遍历 `cmd/`、`internal/` 与 `workbench/src/` 的非测试源码（排除 `*_test.go` 与 `check-*.ts`），当前上限为 **300 行**，防止单文件继续膨胀。第五十一轮起另有两组拆分文件门禁：`render-compare*.ts` 每个不超过 **400 行**；`validation-export*.ts` 与 `isl-export*.ts` 每个不超过 **360 行**（见 `TestRound51StageSplitSourcesPresent`）。第五十二轮另要求 `render-secondary*.ts`、`render-detail-*.ts`、`sweep-trend-chart*.ts` 与 `access-export*.ts` 门面及子模块每个不超过 **360 行**（见 `TestRound52StageSplitSourcesPresent`）。第五十三轮要求 `internal/application` 的 `cases*.go`、`run*.go`、`doctor*.go` 非测试文件每个不超过 **350** 行，并要求 `main.ts`、`gltf-view.ts`、`provenance.ts`、`access-view.ts` 及其拆出子模块每个不超过 **360** 行（见 `TestRound53StageSplitSourcesPresent`）。第五十四轮要求 `cmd_analysis*.go`、`gltf*.go`、`report.go` / `report_format.go` 与 `trade_pack_verify*.go`，以及 `geometry-export*.ts`、`coverage-export*.ts` 与 `cases-export*.ts` 门面及解析子模块每个不超过 **320** 行（见 `TestRound54StageSplitSourcesPresent`）；全仓上限已从 **450** 收紧至 **400** 行；第五十六轮（#470）再收紧至 **350** 行，并把最后 6 个 >350 行工作台非测试 TS 文件拆成门面与子模块（见 `TestRound56StageSplitSourcesPresent`，各 ≤ **300** 行）；第五十七轮（#473 / #475 / #476）阶段一与阶段二按职责拆出同包/同目录子模块，阶段三（#476）再收紧至 **300** 行（见 `TestRound57StageSplitSourcesPresent`，各 ≤ **260** 行）。`cmd/sat/repo_test_guards_test.go` 中的 `TestGoTestSourcesUnderLineLimit` 遍历 `cmd/`、`internal/` 与 `configs/` 的全部 `*_test.go`，当前上限为 **700** 行；第五十八轮（#478 / #480 / #482）阶段一与阶段二按职责拆出同包测试文件，阶段三（#482）登记 **39** 个拆分测试于 `TestRound58StageSplitTestsPresent`（各 ≤ **700** 行）。第五十九轮（PR #485 / PR #487 / #488）阶段一把原 **2,111** 行 `workbench/src/styles.css` 拆成 **8** 行 `@import` 入口与 `workbench/src/styles/` 下 **8** 个有序分片（各 ≤ **400** 行，登记 `TestRound59Stage1StylesSplitPresent`），拼接与演示包主 CSS（**42,086 B**）逐字节一致；阶段二（PR #487）对 **19** 个 Go 测试文件执行 `gofmt` 并新增 `TestGoSourcesAreGofmtClean`、`TestWorkbenchStylesheetsUnderLineLimit` 与 `TestWorkbenchCheckSourcesUnderLineLimit`（`check-*.ts` ≤ **600** 行）；阶段三（#488）为 gofmt/CSS 扫描补全非空计数断言。第六十轮（PR #491 / PR #493 / #494）阶段一为 `internal/adapters/accessjson` 与 `internal/math` 补齐单测并清零 **20** 个 Go 包的 `[no test files]`；阶段二为 `internal/models/imaging` 新增 **7** 份单测（语句覆盖 **37.2% → 95.1%**）；阶段三新增 `TestEveryGoPackageHasTestFiles`（首版覆盖 `cmd/` / `internal/`）。第六十二轮（PR #503 / PR #505 / #506）阶段一为 `configs/schemes`（**76.9% → 92.3%**）、`internal/models/arraypoint`（**76.9% → 100.0%**）与 `internal/adapters/atomicfile`（**78.3% → 87.0%**）补强单测；阶段二为 `internal/models/attitude`（**81.0% → 95.2%**）、`internal/models/thermal`（**81.5% → 96.2%**）与 `internal/adapters/schemejson`（**83.3% → 100.0%**）补强单测（**20** 包语句覆盖均 **≥ 85%**，最低 `internal/application` **86.0%**）；阶段三新增 `TestGoSourcesContainNoLintSuppressions`，扫描 `cmd/`、`internal/` 与 `configs/` 有效 `.go` 文件，用 `go/parser.ParseComments` 仅检查 AST 注释，禁止 `nolint` / `lint:ignore`，并对每根目录断言扫描计数 `> 0`。第六十三轮（PR #509 / PR #511 / #512）阶段一为 `internal/models/environment`（**89.2%→93.1%**）、`internal/models/geometry`（**89.2%→99.2%**）与 `internal/adapters/atomicfile`（**87.0%→95.7%**）补强单测；阶段二为 `internal/application`（**86.0%→91.4%**）补强单测（**20** 包语句覆盖均 **≥ 90%**，最低 `internal/adapters/gltf` **90.6%**）；阶段三在 `cmd/sat/repo_workbench_guards_test.go` 新增 `TestWorkbenchSourcesContainNoLintOrTsSuppressions`，扫描 `workbench/src/` 下 `.ts` / `.tsx` / `.js` / `.mjs` / `.cjs` 注释，禁止 `eslint-disable` / `@ts-ignore` / `@ts-expect-error` / `@ts-nocheck`，并断言扫描计数 `> 0`。第六十四轮（PR #515 / PR #517 / #518）阶段一把 `workbench/src/render-access.ts` 从 **300** 行拆到 **184** 行并新增 `render-access-helpers.ts`（**120** 行），把 `workbench/src/styles/states-responsive.css` 从 **393** 行拆到 **259** 行并新增 `styles/responsive.css`（**134** 行）；主 CSS **42,086 B** 逐字节一致，首屏 JS **76,850 B**、主入口 JS **43,145 B** 不变。阶段二用 `check-unit-pure-parse.ts`（**212** 行）与 `check-unit-pure-display.ts`（**240** 行）直接覆盖 **9** 个原先没有直接单测的纯逻辑工作台模块，并接入 `npm run check-unit`（**209** 条断言）。阶段三加固 `cmd/sat/repo_workbench_guards_test.go`：括号栈识别 `if` / `while` / `for` / `with (...)` 之后的正则字面量，并把 `satisfies` 列入正则前置关键字。第六十五轮 Stage 1（PR #521 / `d112523`）把 `internal/application/trade_pack_build.go` 从 **297** 行拆到 **173** 行并新增 `trade_pack_build_load.go`（**129** 行），把 `batch_compare.go` 从 **297** 行拆到 **115** 行并新增 `batch_compare_row.go`（**71** 行）与 `batch_compare_format.go`（**123** 行），把 `trade_pack_summary.go` 从 **293** 行拆到 **173** 行并新增 `trade_pack_summary_format.go`（**128** 行）。Stage 2（PR #523 / `8541b1d`）把 `workbench/src/render-cases-view.ts` 从 **292** 行拆到 **140** 行并新增 `render-cases-export.ts`（**62** 行）、`render-cases-panel.ts`（**82** 行）与 `render-cases-keys.ts`（**24** 行），把 `render-view.ts` 从 **290** 行拆到 **150** 行并新增 `render-view-export.ts`（**48** 行）与 `render-view-secondary.ts`（**129** 行），把 `access-view-math.ts` 从 **290** 行拆到 **171** 行并新增 `access-view-math-geom.ts`（**72** 行）与 `access-view-math-place.ts`（**75** 行）；首屏预加载 JS **76,719 B**（`< 80,000 B`），主入口 JS **43,014 B**（`< 45,000 B`），主 CSS **42,086 B**（`<= 46,080 B`），懒加载 `three-vendor` **642,039 B**（`<= 716,800 B`）。Stage 3（#524）加固 `cmd/sat/repo_workbench_guards_test.go`（**435** 行），使 `for await (...) /regex/` 按正则字面量扫描，同时 `await (a + b) / c` 仍按除法；并为 `internal/adapters/gltf` 补强单测，语句覆盖 **90.6%→93.2%**。`go test -cover ./...` 显示 **20** 个 Go 包语句覆盖均 **≥ 90%**，最低是 `internal/application` 的 **91.4%**。双模板 `verify-pack` 均为 **52/52**，`doctor` 均为 **12/12**。输出仍标记 simulated，科学状态仍是 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。第六十一轮（PR #497 / PR #499 / #500）阶段一为 `internal/models/battery`（**71.7% → 98.3%**）与 `internal/models/ledger`（**73.4% → 100.0%**）补强单测；阶段二为 `internal/core`（**73.8% → 95.8%**）、`internal/models/environment`（**73.8% → 89.2%**）与 `internal/models/power`（**74.1% → 92.5%**）补强单测（**20** 包语句覆盖均 **> 75%**）；阶段三将 `TestEveryGoPackageHasTestFiles` 扩至 `cmd/`、`internal/` 与 `configs/`，跳过 `testdata`，忽略 `_`/`.` 前缀 `.go` 文件，并对三个根目录分别断言包数 `> 0`。更早轮次保留的拆分上限（例如 `trade_pack`/`imaging` ≤ 350 行、第四十九轮六个模块 ≤ 700 行、第五十轮 `validate_*` ≤ 260 行等）仍在 **`cmd/sat/repo_guards_test.go`** 中登记。通过门禁只表示工程结构未回退，**不表示** SAT-REQ-007 满足或阶段 F 退出。变更摘要见 docs/CHANGELOG.md。

## 首批验证原则

第一切片已定为太阳同步轨道（SSO）小卫星的能量–轨道–热权衡，见 docs/ROADMAP.md 与 SAT-REQ-008。Go 核心先提供可对照的方案对象、冻结的单位与配置，以及运行两个方案并显示差值的命令行；浏览器工作台只呈现该对照。单位、坐标与时间见 docs/DATA_CONTRACT.md：节点地方时是升交点地方时 LTAN。本切片不要求完整六自由度，也不把姿态控制建模、CCSDS 交换或精密星历当作前置。来源校验、解析或守恒基准、边界负例和时间细化仍是工程检查，可以在 SAT-REQ-007 完成前进行。实际系统精度需要匹配配置、适用域和独立实验数据。复算与回放通过 Go 命令行完成。模型未经科学核对前，界面保持未验证。科学验收不作为本切片的开工条件。
