# 初始需求草案

状态：产品定位、第一技术切片和工作规则已由所有者确认。SAT-REQ-001 的第一切片单位、坐标与时间合同已写入 [docs/DATA_CONTRACT.md](DATA_CONTRACT.md)。其余验收仍为草案。精度门须经领域评审，不在本文件写成已经核对。已登记文献只作为输入，尚未用作科学验证。实现语言和开发工具链版本已记录，见「实现基线」。科学验收不作为阶段 C 的开工条件。

## 产品定位

indigit-sat 是面向小卫星与微小卫星团队的硬件冻结前方案权衡台。它帮助团队在设计冻结、采购硬件之前，比较轨道、电源、热和姿态方面的早期方案取舍。每次对照必须可回放，每项假设必须可追溯。

它不是飞行运行控制台，也不以正面替代 STK 或 GMAT 为目标。

| 编号 | 需求 | 第一阶段验收 |
|---|---|---|
| SAT-REQ-001 | 统一单位、坐标与时间口径 | 第一切片合同见 docs/DATA_CONTRACT.md：内部单位使用该文的单位词，入口不换算；本体坐标是假定的 nadir_body_axes；没有历元，节点地方时是升交 LTAN（词 `ltan`）。LTDN 是降交点地方时的定义，不是方案输入。从已登记参考文献核对这一合同仍未做 |
| SAT-REQ-002 | 可追溯的系统定义 | 输入结构版本、来源、原始文件哈希、适用域和不确定度可读取；错误单位或缺关键输入明确拒绝 |
| SAT-REQ-003 | 独立可替换的物理组件 | 最小模型合同覆盖状态、边界、力或功率端口，先进行解析及守恒基准 |
| SAT-REQ-004 | 运行与回放 | 冻结配置，确定记录身份；仅发布已接受状态；失败证据完整；同环境复算与回放另有证据 |
| SAT-REQ-005 | 组件方案对照 | 同一实验初态与输入，仅修改授权的一项参数，并在共享采样时刻比较 |
| SAT-REQ-006 | TypeScript 浏览器工作台 | 由 prototype/ 的 HTML 界面演进，使用 ESLint。模型定义、实验、可视化、证据与参数输入使用已批准数据接口，可访问并可稳定交互。主数值求解、回放与复算在 Go 核心和命令行。第一切片只呈现 SAT-REQ-008 的方案对照，分区见 docs/WORKBENCH.md |
| SAT-REQ-007 | 独立验证 | 校准与验证来源分开；参考测量未知明确标为缺失；精度门须等所有者与领域评审。本条是科学验收，不作为阶段 C 或 SAT-REQ-008 的开工条件。模型未经实际核对时，界面与已登记来源保持未验证 |
| SAT-REQ-008 | 第一切片：SSO 小卫星能量–轨道–热权衡 | Go 核心先提供可对照的方案对象、冻结的单位与配置，以及运行两个方案并显示差值的命令行。TypeScript 工作台只呈现该对照。比较问题为轨道高度和节点地方时对光照、地影、功率裕度和温度包络的影响。不要求完整六自由度或精密星历。姿态控制建模和 CCSDS 交换不在本切片。模型未经科学核对前，界面保持未验证 |
| SAT-REQ-009 | 公开来源优先，仿真数据单独标记 | 需要数据时先检索公开来源，包括 docs/references/ 与 docs/REFERENCES.md 已登记项。公开检索后仍不可得时，允许使用计算得到的仿真数据。仿真数据在数据文件、元数据和展示它的界面中标明 simulated。不得标为 measured 或 calibrated，不得当作验证参考。缺失保持缺失 |

## 实现基线

物理核心、命令行和可复算/可回放实验的实现语言为 Go，对应路线图阶段 C。SAT-REQ-006 的主工作台为 TypeScript（ESLint），由 prototype/ 演进。C++20、CMake/CTest 与 Qt 6 不再作为拟议基线；Qt 可选且延后。上述选择不改变单位、端口、冻结配置、失败原子性和命令行复算等验收原则。

开发版本锁定为 Go 1.27.4（仓库根 `go.mod` 的 `go` 行）、TypeScript 7.0.2 与 ESLint 10.15.0（`workbench/package.json` 与 `package-lock.json`）。2026-11-26 读取：Go 取自 https://go.dev/VERSION?m=text 的当前稳定版 go1.27.4；TypeScript 与 ESLint 取自 npm dist-tag `latest`。同日另有仍列为稳定的 Go 1.26.11，本仓库不并列锁定。Go 1.27.4 会去掉与 `go` 行相同的 `toolchain` 指令；保留该指令时，默认的 `go test` 在进入测试前退出，因此 `go.mod` 不重复写 `toolchain go1.27.4`。这一锁定只约束工具链。第一切片已有未验证估算、命令行差值和 glTF 导出。工作台在 `workbench/`，只呈现这些输出。这些输出不是科学验收。

第一切片按 SAT-REQ-008 执行：Go 核心与命令行先完成可对照方案和两个方案的差值，TypeScript 工作台只呈现这一结果。信息架构草案见 docs/WORKBENCH.md。

## 工作规则

### 科学验收不是开发门

阶段 F 与 SAT-REQ-007 不阻挡阶段 C 或第一切片。模型仍未验证时可以做实现、工程对照和界面呈现。未核对完成前，界面必须保持未验证；已登记公开来源仍只是输入，不用作校准集或独立验证集。本规则不放宽 SAT-REQ-007 的诚实要求。

### 数据政策

需要真实数据或仿真数据时，先用公开来源。公开检索没有得到所需来源时，才使用计算得到的仿真数据，并按 SAT-REQ-009 标明 simulated。仿真结果可以参加方案对照，不能写成测量，也不能充当 SAT-REQ-007 的参考。

### 任务

任务和状态记在本仓库 GitHub issues。路线图里的索引只帮助查找。写进文档不等于议题完成。

## 第一技术切片

第一切片是太阳同步轨道（SSO）小卫星的能量–轨道–热权衡，对应路线图阶段 C 和 E，以及 SAT-REQ-008。要比较的早期问题是：轨道高度和升交点地方时 LTAN 如何改变光照、地影、功率裕度和温度包络。所有者确认这是小卫星团队的常见早期问题。本切片不要求完整六自由度仿真，也不要求先具备精密星历。本节只固定问题范围和实现切分。模型精度与上述影响的科学核对留待后续证据，不在本节写成结论。

光照是日照时间分数，地影是每轨地影时长，功率裕度是轨道平均发电减去负载，温度包络是辐射器单节点稳态温度。单位、坐标和时间见 docs/DATA_CONTRACT.md。这些量的计算结果标记为 simulated，科学状态保持 unverified。误差门槛仍待领域评审，不在该合同里。

节点地方时已冻结为升交点地方时 LTAN。方案 JSON 的 `node_kind` 是 `ltan`，命令行同样标 `ltan`，不再标 `pending`。LTDN 是降交点地方时，保留这个定义，但不是本切片的方案输入。圆轨道太阳同步轨道上，二者通常约差 12 小时；这只是派生说明，不是另一项冻结输入，也不是已经科学核对的结论。

Go 核心先提供三件事：可对照的方案对象、冻结的单位与配置、一条运行两个方案并显示其差值的命令行。TypeScript 浏览器工作台只呈现这一对照，不在浏览器中放置主数值求解。姿态控制建模、CCSDS 交换和精密星历留待后续，不作为本切片的验收。

议题 [#17](https://github.com/leopold1989/indigit-sat/issues/17) 的第一增量在冻结方案里增加 `assumptions.attitude_mode`。默认模式 `nadir_pointing` 仍是假定的天底指向，本体轴与假定的 `nadir_body_axes` 重合。替代模式 `velocity_roll_to_zenith` 把本体法向绕沿迹 +X 固定转 −π/2，使本体 +Y 指向假定天顶，从而改变帆板入射、轨道平均发电和功率裕度。`compare-factor --factor attitude` 遵守 SAT-REQ-005：同一初态，只改这一模式词。命令行打印账本。工作台只显示该输出。这不是六自由度，也不是姿态控制律。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#21](https://github.com/leopold1989/indigit-sat/issues/21) 的第一增量在冻结方案里增加 `assumptions.array_pointing`。默认模式 `body_fixed` 仍使用姿态模式已经写进假定 `nadir_body_axes` 的存储法向。替代模式 `sun_facing` 在每个 ψ 把发电表面的法向换成该坐标里的太阳方向，日照样本上的入射余弦为 1，两翼独立指向同一方向。轨道平均发电和功率裕度因此出现差值。光照和地影不使用这个指向。`compare-factor --factor array_pointing` 遵守 SAT-REQ-005：同一初态，只改这一模式词，取值来自 `scheme-array-pointing`。命令行打印账本。工作台只显示该输出。这不是六自由度，也不是姿态控制律，也不是帆板驱动机构。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#23](https://github.com/leopold1989/indigit-sat/issues/23) 的第一增量在冻结方案里增加 `assumptions.battery`。容量单位 J，可用比例是假定的一次地影可取出份额。命令行在账本旁打印地影负载抽取、地影发电、可用能量和余量，单位 J，并打印 `carries` 或 `deficit`。这些焦耳数不加入 `power_margin_w`。`compare-factor --factor battery_capacity` 遵守 SAT-REQ-005：同一初态，只改容量，取值来自 `scheme-battery`。因为方案 A 的地影时长在当前模型里为 0，这一对照的初态是方案 B。命令行打印结果。工作台只显示该输出。这不是充电控制器，也不是已验证的效率、温度、佩克特定律或健康状态。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#25](https://github.com/leopold1989/indigit-sat/issues/25) 的第一增量把第一块散热面的 `radiators[0].width_m` 做成 SAT-REQ-005 授权的几何尺寸。单位 m。平面面积是该宽度乘以保持不变的 `height_m`，单位 m²。`compare-factor --factor radiator_area` 以方案 A 为初态，只改这一宽度，取值来自 `scheme-radiator`：0.5 m 变为 1 m，高度保持 0.4 m，面积从 0.2 m² 变为 0.4 m²。温度包络因此出现差值。轨道平均发电、`power_margin_w` 和地影焦耳项不随这一面积改变；命令行写明差值为 0，不是变化。温度仍是辐射器单节点稳态包络。本体和帆板的红外辐射不计入散热。这不是热有限元。命令行打印结果。工作台只显示该输出。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#27](https://github.com/leopold1989/indigit-sat/issues/27) 不新增物理模型。它把工作台里已有的六份单因素夹具做成可切换的对照，并把每一份分成瓦特账本、地影焦耳与 `eclipse_verdict`、温度包络，以及 `unchanged_quantities`。命令行点名且差值为 0 的量写成不变。浏览器仍只显示 Go 命令行和再生夹具。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#29](https://github.com/leopold1989/indigit-sat/issues/29) 的第一增量把各翼共同的 `width_m` 做成 SAT-REQ-005 授权的几何尺寸。单位 m。平面面积是该宽度乘以保持不变的 `height_m`，单位 m²。默认方案有两翼，两翼宽度必须相同，不是两个独立尺寸。`compare-factor --factor array_area` 以方案 A 为初态，只改这一共同宽度，取值来自 `scheme-array-area`：0.4 m 变为 0.8 m，高度保持 0.3 m，每翼面积从 0.12 m² 变为 0.24 m²。轨道平均发电和 `power_margin_w` 因此出现差值。温度包络若变化，按对照表的差值读取；差值为 0 的温度或地影焦耳写入 `unchanged_quantities`，不是变化。温度仍是辐射器单节点稳态包络。这不是六自由度，也不是帆板驱动。命令行打印结果。工作台只显示该输出。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#31](https://github.com/leopold1989/indigit-sat/issues/31) 的第一增量把地影区间负载写成冻结字段 `assumptions.eclipse_load_w`。单位 W，来源 assumed，说明不能为空。地影焦耳只使用它。议题 [#36](https://github.com/leopold1989/indigit-sat/issues/36) 之后，轨道平均 `bus_load_w` 由日照负载与地影负载合成，所以只改这一项也会通过合成负载改变 `power_margin_w`，并可能改变温度包络。这是预期行为。默认方案把日照负载与地影负载都设成 30 W，所以不改这两段时，合成负载仍是 30 W，已有对照的分类和地影焦耳与原先一致。`compare-factor --factor eclipse_load` 遵守 SAT-REQ-005：初态是方案 B，只改 `assumptions.eclipse_load_w.value`，取值来自 `scheme-eclipse-load` 的 60 W。方案 A 在当前圆柱本影里地影时长为 0，所以不用它做这一单因素的初态。`eclipse_load_energy_j` 与 `eclipse_energy_margin_j` 因此出现差值。发电不改变。功率裕度和温度包络按实际差值留在对照表；差值为 0 的量写入 `unchanged_quantities`。这不是充电控制器，也不是多圈荷电状态。命令行打印结果。工作台只显示该输出。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#33](https://github.com/leopold1989/indigit-sat/issues/33) 的第一增量把第一块散热面的 `radiators[0].ir_emissivity` 做成 SAT-REQ-005 授权的光谱属性。无量纲。默认方案保持 0.85。`compare-factor --factor radiator_emissivity` 以方案 A 为初态，只改这一发射率，取值来自 `scheme-radiator-emissivity` 的 0.5。这一发射率同时用于该散热面的热辐射和地球红外吸收，温度包络是净结果。示例面朝向假定天顶，天底分量为 0，所以这块面自己的地球红外吸收仍是 0。`temperature_envelope_low_k` 从 372.353197 K 变为 425.174605 K，`temperature_envelope_high_k` 从 375.191071 K 变为 428.415055 K。`array_generation_w`、`power_margin_w` 和地影焦耳差值为 0，写入 `unchanged_quantities`，不是变化。不改太阳吸收率、宽度、高度或法向。没有视角系数，没有多节点热网络，也没有涂覆库。命令行打印结果。工作台只显示该输出。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#34](https://github.com/leopold1989/indigit-sat/issues/34) 的第一刀是工作台里的一次成像访问演示。它不改轨道平均账本，也不新增单因素。Go 命令 `sat access` 读取方案 B 和假定访问 `configs/access/imaging-access-b.json`，发表一条采样序列：时刻与 ψ、本体姿态、万向架角、视线与地面交点、足迹，以及该样本的发电和功率裕度。本体姿态和相机万向架分开。万向架有假定限度；目标超出限度时，本体补足剩下的角。姿态和万向架角只在假定时长里插值。没有控制力矩，没有六自由度积分，没有姿态控制，没有 CCSDS，没有精密星历，没有历元。目标位置、万向架限度和机动时长都是 assumed。方案 B 用来让远景同时看见日照和地影；方案 A 在当前圆柱本影里地影时长为 0。示例访问的目标在地影里，太阳高度 -0.279079 rad，序列写明几何可达但光照差。稳住中点样本发电 15.506427 W，同一 ψ 的巡航姿态是 16.719325 W，变化 -1.212899 W。样本功率裕度同样变化 -1.212899 W。这些瓦特是 simulated，不是轨道平均 `power_margin_w`。足迹分辨率保持缺失，地面用示意格网，标记 simulated，不是测量影像。TypeScript 工作台只加载已有 glTF 并播放这条序列。显示插值不是第二套轨迹或姿态。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#39](https://github.com/leopold1989/indigit-sat/issues/39) 的第一增量把第一块散热面的 `radiators[0].solar_absorptance` 做成 SAT-REQ-005 授权的光谱属性。无量纲，来源 assumed。默认方案保持 0.2。`compare-factor --factor radiator_solar_absorptance` 以方案 A 为初态，只改这一吸收率，取值来自 `scheme-radiator-solar-absorptance` 的 0.6。先试方案 A：温度高值已经出现可读差值，所以不改用方案 B，也不改法向、宽度、高度或 `ir_emissivity`。这一吸收率只缩放该散热面的太阳直射吸收和反照吸收，不进入帆板发电。示例面朝向假定天顶，天底分量为 0，所以这块面自己的反照吸收仍是 0。最冷样本的太阳入射余弦为 0，吸收率不进入该样本的热流。`temperature_envelope_low_k` 保持 372.353197 K，差值 0，写入 `unchanged_quantities`。`temperature_envelope_high_k` 从 375.191071 K 变为 381.750740 K，差值 6.559669 K。这些温度是 simulated。`array_generation_w` 保持 43.728951 W，`power_margin_w` 保持 13.728951 W，四项地影焦耳差值为 0，一并写入 `unchanged_quantities`，不是变化。以方案 B 为初态再核一次时，地影时长大于 0，地影焦耳的差值仍是 0。没有视角系数，没有多节点热网络，也没有涂覆库。命令行打印结果。工作台只显示该输出和再生夹具，锚点是 `#factor-radiator_solar_absorptance`。不改已发表的成像访问序列。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#41](https://github.com/leopold1989/indigit-sat/issues/41) 的第一增量把各翼共同的 `cell_efficiency` 做成 SAT-REQ-005 授权的无量纲参数，来源 assumed。默认方案两翼仍是 0.3。`compare-factor --factor array_cell_efficiency` 以方案 A 为初态，只改这一共同效率，取值来自 `scheme-array-cell-efficiency` 的 0.4。命令行把共同效率写成 `solar_arrays.cell_efficiency`。`changed_inputs` 列出 `solar_arrays[0].cell_efficiency` 与 `solar_arrays[1].cell_efficiency`。两翼效率必须相同。`packing_factor`、`solar_absorptance`、宽度、高度、厚度、法向和帆板指向保持不变。这不是温度相关效率，也不是电池 I-V 曲线库。`array_generation_w` 从 43.728951 W 变为 58.305268 W，`power_margin_w` 从 13.728951 W 变为 28.305268 W，差值都是 14.576317 W。绝对差至少 1 W 才发表。四项地影焦耳差值为 0，写入 `unchanged_quantities`：`eclipse_load_energy_j` 与 `eclipse_generation_energy_j` 两侧都是 0.000000 J，`battery_usable_energy_j` 与 `eclipse_energy_margin_j` 两侧都是 43200.000000 J。电热残差仍使用合成后的轨道平均 `bus_load_w`，不把发电余量当作热输入。温度包络因此移动，留在对照表：`temperature_envelope_low_k` 从 372.353197 K 变为 364.804170 K，差值 -7.549027 K；`temperature_envelope_high_k` 从 375.191071 K 变为 367.818986 K，差值 -7.372085 K。这些数字是 simulated。以方案 B 为初态再核一次时，地影时长大于 0，四项地影焦耳的差值仍是 0；温度低值保持 243.124013 K，差值 0，写入 `unchanged_quantities`；温度高值从 351.586066 K 变为 348.212119 K，差值 -3.373947 K，留在对照表。发表用的命令仍以方案 A 为初态。命令行打印结果。工作台只显示该输出和再生夹具，锚点是 `#factor-array_cell_efficiency`。不改已发表的成像访问序列。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#43](https://github.com/leopold1989/indigit-sat/issues/43) 的第一增量把各翼共同的 `packing_factor` 做成 SAT-REQ-005 授权的无量纲参数，来源 assumed，范围 (0, 1]。默认方案两翼仍是 0.9。`compare-factor --factor array_packing_factor` 以方案 A 为初态，只改这一共同装填因子，取值来自 `scheme-array-packing-factor` 的 0.7。命令是 `go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-packing-factor.json --factor array_packing_factor`。命令行把共同装填因子写成 `solar_arrays.packing_factor`。`changed_inputs` 列出 `solar_arrays[0].packing_factor` 与 `solar_arrays[1].packing_factor`。两翼装填因子必须相同。`cell_efficiency`、`solar_absorptance`、宽度、高度、厚度、法向和帆板指向保持不变。这不是遮挡模型，也不是电池 I-V 曲线库。`array_generation_w` 从 43.728951 W 变为 34.011407 W，`power_margin_w` 从 13.728951 W 变为 4.011407 W，差值都是 -9.717545 W。绝对差至少 1 W 才发表。四项地影焦耳差值为 0，写入 `unchanged_quantities`：`eclipse_load_energy_j` 与 `eclipse_generation_energy_j` 两侧都是 0.000000 J，`battery_usable_energy_j` 与 `eclipse_energy_margin_j` 两侧都是 43200.000000 J。电热残差仍使用合成后的轨道平均 `bus_load_w`，不把发电余量当作热输入。发电表面的热残差是吸收的太阳功率减去按 `cell_efficiency` 与 `packing_factor` 转出的电功率，所以温度包络移动，留在对照表：`temperature_envelope_low_k` 从 372.353197 K 变为 377.141725 K，差值 4.788528 K；`temperature_envelope_high_k` 从 375.191071 K 变为 379.874407 K，差值 4.683336 K。这些数字是 simulated，科学状态 unverified。以方案 B 为初态再核一次时，地影时长大于 0，四项地影焦耳的差值仍是 0；温度低值保持 243.124013 K，差值 0，写入 `unchanged_quantities`；温度高值从 351.586066 K 变为 353.782525 K，差值 2.196459 K，留在对照表。发表用的命令仍以方案 A 为初态。命令行打印结果。工作台只显示该输出和再生夹具，锚点是 `#factor-array_packing_factor`。不改已发表的成像访问序列。不改轨道平均账本的合成规则。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#45](https://github.com/leopold1989/indigit-sat/issues/45) 的第一增量把已经存在的 `assumptions.solar_declination_rad` 做成 SAT-REQ-005 授权参数。单位 rad，来源 assumed。默认方案仍是 0。`compare-factor --factor solar_declination` 先以方案 A 为初态，只改 `assumptions.solar_declination_rad.value`，取值来自 `scheme-solar-declination` 的 0.4 rad。命令是 `go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-solar-declination.json --factor solar_declination`。`changed_inputs` 只有 `assumptions.solar_declination_rad.value`。0.4 rad 是假定值，不是测量，也不是某一历日，也不引入历元。这不是精密星历。高度、LTAN、姿态、帆板指向、帆板与散热几何、电池效率、装填因子和光学属性保持不变。方案 A 上 `array_generation_w` 从 43.728951 W 变为 42.489233 W，`power_margin_w` 从 13.728951 W 变为 12.489233 W，差值都是 -1.239718 W。绝对差至少 1 W，所以不改用方案 B。`illumination_sunlit_fraction` 保持 1.000000，`eclipse_duration_s` 保持 0.000000 s，差值都是 0，不写入 `unchanged_quantities`。四项地影焦耳差值为 0，写入 `unchanged_quantities`：前两项两侧都是 0.000000 J，后两项两侧都是 43200.000000 J。合成的 `bus_load_w` 两侧都是 30 W，差值 0，不写入 `unchanged_quantities`。`temperature_envelope_low_k` 从 372.353197 K 变为 371.232818 K，差值 -1.120379 K；`temperature_envelope_high_k` 从 375.191071 K 变为 377.106795 K，差值 1.915725 K。两端留在对照表。这些数字是 simulated，科学状态 unverified。以方案 B 为初态再核一次时，日照分数从 0.644458 变为 0.646103，地影时长从 2062.580341 s 变为 2053.036056 s。`eclipse_load_energy_j` 从 61877.410238 J 变为 61591.081691 J，`eclipse_energy_margin_j` 从 -18677.410238 J 变为 -18391.081691 J。地影发电仍是 0 J。两段负载仍都是 30 W，合成的 `bus_load_w` 仍是 30 W。温度低值保持 243.124013 K。温度高值从 351.586066 K 变为 353.241248 K。发表用的命令仍以方案 A 为初态。合成公式不改。命令行打印结果。工作台只显示该输出和再生夹具，锚点是 `#factor-solar_declination`。不改已发表的成像访问序列。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#49](https://github.com/leopold1989/indigit-sat/issues/49) 的第一增量把各翼共同的 `solar_absorptance` 做成 SAT-REQ-005 授权的无量纲参数，来源 assumed。默认方案两翼仍是 0.92。这个字段已经缩放发电表面吸收的太阳直射和反照，热残差是吸收减去按 `cell_efficiency` 与 `packing_factor` 转出的电功率；吸收低于电转换时残差记 0。它不进入帆板发电，所以没有另造热项。`compare-factor --factor array_solar_absorptance` 先以方案 A 为初态，只改这一共同吸收率，取值来自 `scheme-array-solar-absorptance` 的 0.6。命令是 `go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-solar-absorptance.json --factor array_solar_absorptance`。命令行把共同吸收率写成 `solar_arrays.solar_absorptance`。`changed_inputs` 列出 `solar_arrays[0].solar_absorptance` 与 `solar_arrays[1].solar_absorptance`。两翼吸收率必须相同。`cell_efficiency`、`packing_factor`、红外发射率、宽度、高度、厚度、法向和帆板指向保持不变。这不是视角系数，也不是多节点热网络，也不是涂覆库。方案 A 上 `array_generation_w` 保持 43.728951 W，`power_margin_w` 保持 13.728951 W，差值都是 0，写入 `unchanged_quantities`。`temperature_envelope_low_k` 从 372.353197 K 变为 343.032451 K，差值 -29.320745 K；`temperature_envelope_high_k` 从 375.191071 K 变为 346.646199 K，差值 -28.544872 K。两端都超过 1 K，所以不改用方案 B。四项地影焦耳差值为 0，写入 `unchanged_quantities`：前两项两侧都是 0.000000 J，后两项两侧都是 43200.000000 J。`illumination_sunlit_fraction` 保持 1.000000，`eclipse_duration_s` 保持 0.000000 s，合成的 `bus_load_w` 两侧都是 30 W。这三项即使差值为 0 也不写入 `unchanged_quantities`。这些数字是 simulated，科学状态 unverified。以方案 B 为初态再核一次时，地影时长为 2062.580341 s，四项地影焦耳的差值仍是 0；`eclipse_load_energy_j` 保持 61877.410238 J，`eclipse_energy_margin_j` 保持 -18677.410238 J。温度低值保持 243.124013 K，差值 0，写入 `unchanged_quantities`；温度高值从 351.586066 K 变为 339.113217 K，差值 -12.472849 K，留在对照表。发电保持 10.774676 W，功率裕度保持 -19.225324 W。发表用的命令仍以方案 A 为初态。命令行打印结果。工作台只显示该输出和再生夹具，锚点是 `#factor-array_solar_absorptance`，分组在「帆板发电」。不改已发表的成像访问序列。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#53](https://github.com/leopold1989/indigit-sat/issues/53) 的第一增量把已经写在方案里的 `assumptions.battery.usable_fraction` 做成 SAT-REQ-005 授权参数。无量纲，来源 assumed，范围 (0, 1]。默认方案仍是 0.8。这个字段已经把假定容量读成一次地影的可用能量，`battery_usable_energy_j = energy_capacity_j × usable_fraction`，余量等于可用能量加地影发电再减地影负载抽取。它不进入瓦特账，也不进入温度包络，所以没有另造电池动力学，也没有多圈荷电状态，也没有电池 I-V 库。`compare-factor --factor battery_usable_fraction` 先以方案 A 为初态试过，只改这一比例，取值来自 `scheme-battery-usable-fraction` 的 0.5。方案 A 上 `array_generation_w` 保持 43.728951 W，`power_margin_w` 保持 13.728951 W，温度低值保持 372.353197 K，温度高值保持 375.191071 K。绝对差不到 1 W 或 1 K，所以改用方案 B，也不改高度、LTAN、容量或两段负载。发表用的命令是 `go run ./cmd/sat compare-factor --base configs/schemes/scheme-b.json --other configs/schemes/scheme-battery-usable-fraction.json --factor battery_usable_fraction`。`changed_inputs` 只有 `assumptions.battery.usable_fraction.value`。能量容量保持 54000 J。方案 B 上 `battery_usable_energy_j` 从 43200.000000 J 变为 27000.000000 J，`eclipse_energy_margin_j` 从 -18677.410238 J 变为 -34877.410238 J，差值都是 -16200.000000 J。绝对差至少 1 J 才发表。`eclipse_load_energy_j` 保持 61877.410238 J，`eclipse_generation_energy_j` 保持 0.000000 J。`array_generation_w` 保持 10.774676 W，`power_margin_w` 保持 -19.225324 W。`temperature_envelope_low_k` 保持 243.124013 K，`temperature_envelope_high_k` 保持 351.586066 K。这六项差值为 0，写入 `unchanged_quantities`。`illumination_sunlit_fraction`、`eclipse_duration_s`、轨道高度和合成的 `bus_load_w` 即使差值为 0 也不写入 `unchanged_quantities`。两侧 `eclipse_verdict` 都是 deficit。这些数字是 simulated，科学状态 unverified。命令行打印结果。工作台只显示该输出和再生夹具，锚点是 `#factor-battery_usable_fraction`，分组在「负载与蓄电池」。不改已发表的成像访问序列。这不是充放电效率，也不是电池 I-V 库，也不是多圈荷电状态。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#36](https://github.com/leopold1989/indigit-sat/issues/36) 的第一增量增加冻结字段 `assumptions.sunlit_load_w`。单位 W，来源 assumed，说明不能为空。它是日照区间负载。轨道平均 `bus_load_w` 改为派生量，标记 simulated：`bus_load_w = sunlit_load_w × illumination_sunlit_fraction + eclipse_load_w × (1 - illumination_sunlit_fraction)`。日照分数用已经发表的圆轨道圆柱本影结果，不另建照度模型。`bus_load_w` 不再是第三个独立假定输入。方案 JSON 若仍写它，只作为与合成结果一致的记录，来源必须是 simulated，不一致则拒绝。默认方案的两段负载都是 30 W，合成后的 `bus_load_w` 仍是 30 W。不改这两段负载的已有对照保持原先的分类，以及原先的瓦特、温度和焦耳数。新增字段会改变冻结身份和源 SHA-256，这是允许的。`compare-factor --factor sunlit_load` 遵守 SAT-REQ-005：初态是方案 B，只改 `assumptions.sunlit_load_w.value`，取值来自 `scheme-sunlit-load` 的 60 W。方案 A 的地影时长为 0、日照分数为 1，拆分看不出来，所以不用它做初态。`power_margin_w` 从 -19.225324 W 变为 -38.559070 W。合成的 `bus_load_w` 从 30 W 变为 49.333746 W。发电不变。`eclipse_load_energy_j` 与 `eclipse_energy_margin_j` 差值为 0，写入 `unchanged_quantities`。温度包络因电热残差使用合成负载而移动，低值从 243.124013 K 变为 272.321518 K，高值从 351.586066 K 变为 362.595289 K，留在对照表。绝对差至少 1 W 才发表。地影负载单因素在合成之后也会改动功率裕度和温度包络，这是预期行为，不是回退。这些数字是 simulated。这不是工作模式库，也不是充电控制器，也不是多圈荷电状态。命令行打印结果。工作台只显示该输出。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

### 几何与显示

权威几何是 Go 核心里带单位、可冻结的参数化方案数据。以后若需要交换实体，可以另加 STEP。权威几何不是 `.blend`，也不是 Three.js 场景图。见议题 [#11](https://github.com/leopold1989/indigit-sat/issues/11)。

Go 描述本体、帆板和散热面的尺寸、法向、面积、光学与热属性，并导出 glTF 或等价网格。TypeScript 工作台以后只用 Three.js 显示对照，不在浏览器里重算。FreeCAD 与 Blender 不是依赖，也不进入运行时。二者若使用，只作为后期的作者工具或演示；其 Python 脚本不进入 Go / TypeScript 主栈。

本切片可以导出这种网格，并给出未验证估算。网格和估算都还不是科学核对。写进本节不等于议题关闭。

并列运行两个方案并显示差值。要把差值归因于单一因素时，遵守 SAT-REQ-005：同一实验初态与输入，只修改一项授权参数，并在共享采样时刻比较。高度和节点地方时同时变化时，结果只作为方案差值；单因素归因按 SAT-REQ-005 分开对照。

阶段 D 的第一段在这条路径上增加工程记录，见议题 [#15](https://github.com/leopold1989/indigit-sat/issues/15)。Go 核心把光照、地影、帆板发电、负载、功率裕度和温度包络记成能量/功率账本。每项有名称、数据合同里的单位词和符号；系统功率合计只加功率端口。环境、几何、电源和热各自写下适用域，至少包括圆轨道太阳同步近似、无历元、假定的 `nadir_body_axes`，以及该模型已经声明的简化。一轨使用共享的 ψ 样本；时间细化比较 360 与 720 个样本。这不是精度门。对照或导出失败时不发布半成品。`compare` 对 `scheme-a` 与 `scheme-b` 仍是方案差值，因为两份同时改了高度和 LTAN。`compare-factor` 从这两份方案派生只改高度或只改 LTAN 的对照。只改姿态模式的对照见上文议题 #17。只改帆板指向的对照见上文议题 #21。只改蓄电池容量的对照见上文议题 #23，地影焦耳写在账本旁边，不进入瓦特合计。只改第一块散热面宽度的对照见上文议题 #25，温度包络因此变化，发电、功率裕度和地影焦耳不变化。只改各翼共同宽度的对照见上文议题 #29，发电和功率裕度因此变化。只改地影区间负载的对照见上文议题 #31。地影焦耳因此变化。议题 #36 之后，这一负载还通过合成的轨道平均 `bus_load_w` 改变功率裕度，并可能改变温度包络；发电不变化。只改日照区间负载的对照见上文议题 #36，功率裕度因此变化，地影焦耳不变化，温度包络按实际差值读取。只改第一块散热面红外发射率的对照见上文议题 #33，温度包络因此变化，发电、功率裕度和地影焦耳不变化。只改第一块散热面太阳吸收率的对照见下文议题 #39，温度高值因此变化，温度低值、发电、功率裕度和地影焦耳不变化。只改各翼共同电池效率的对照见议题 #41，发电和功率裕度因此变化，地影焦耳不变化，温度包络按实际差值读取。只改各翼共同装填因子的对照见议题 #43，发电和功率裕度因此变化，地影焦耳不变化，温度包络按实际差值读取。只改各翼共同帆板太阳吸收率的对照见议题 #49，温度包络因此变化，发电和功率裕度不变化，地影焦耳不变化。只改蓄电池可用比例的对照见议题 #53，可用能量和地影能量余量因此变化，发电、功率裕度、温度包络、地影负载抽取和地影发电不变化。工作台只显示命令行已经写出的这些文本。科学状态保持 unverified。这一段不表示 SAT-REQ-007 已经满足，写进本节也不关闭议题。

docs/references/ 与 docs/REFERENCES.md 中已登记的公开来源保持为输入。对应模型经过科学核对之前，界面标记为未验证，这些登记不用作验证。此条保持 SAT-REQ-007。

## 排除范围

当前产品是硬件冻结前的方案权衡，供小卫星与微小卫星团队在采购硬件之前使用。交付不包括飞行运行控制台、任务控制、实时硬件控制，也不以正面替代 STK 或 GMAT 为目标。高风险操作和未经评审的精度声明不在范围内。

姿态控制建模、帆板驱动机构、充电控制器、CCSDS 交换和精密星历不在第一切片。上文的姿态模式词和帆板指向词是规定运动学，不是姿态控制建模，也不是驱动机构。上文的蓄电池容量和可用比例是一次地影的假定能量，不是充放电效率、温度模型、佩克特定律或健康状态。求解器形式、具体环境模型和适用域仍待合同与数据。变现不是工程里程碑，不在本草案中单列阶段或需求。科学验收未完成不构成「停止早期实现」的排除项；它只要求未验证标记保持可见。
