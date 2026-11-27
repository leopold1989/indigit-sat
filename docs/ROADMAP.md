# 阶段路线图

| 阶段 | 工作重点 | 退出条件 |
|---|---|---|
| A | 原型、总体架构、数据清单 | 本仓库已交付草案。应用场景已记入下文；文献已登记，仍待领域评审，尚未用作验证 |
| B | 问题需求、参考系/时间、单位、第一物理模型及数据来源合同 | 编号要求和冻结验收，经领域评审 |
| C | 可构建、可测试的 Go 核心和命令行。第一切片为太阳同步轨道（SSO）小卫星的能量–轨道–热权衡：可对照的方案对象、冻结的单位与配置，以及运行两个方案并显示差值 | 解析/守恒基准、负例、冻结输入、复算和记录。主数值路径在 Go。不把阶段 F 或 SAT-REQ-007 作为开工条件 |
| D | 多子系统组合与能量账本 | 各模型适用域、时间细化、失败原子性通过工程验证 |
| E | TypeScript 浏览器工作台。第一切片只呈现阶段 C 的方案对照；信息架构见 docs/WORKBENCH.md | 由 prototype/ 演进，ESLint；交互、可访问性与导出检查，数值与 Go 命令行对照。模型未经科学核对前界面保持未验证。Qt 可选且延后，不是本阶段主工作台 |
| F | 独立验证与对外研究报告 | 匹配的实验参考、独立复核、记录误差与不确定度 |

阶段 A 的草案、产品定位和来源登记已在仓库中。阶段 B 里，第一切片的单位、坐标与时间已经写入 [docs/DATA_CONTRACT.md](DATA_CONTRACT.md)（SAT-REQ-001，议题 [#5](https://github.com/leopold1989/indigit-sat/issues/5)）。精度门、第一物理模型的科学合同，以及用已登记文献做核对，仍未完成。公开来源只作为输入。科学精度仍待阶段 F；这不阻止阶段 C 开工。写进文档不等于议题关闭。

## 产品定位

indigit-sat 是面向小卫星与微小卫星团队的硬件冻结前方案权衡台。它帮助团队在设计冻结、采购硬件之前，比较轨道、电源、热和姿态方面的早期方案取舍。每次对照必须可回放，每项假设必须可追溯。

它不是飞行运行控制台，也不以正面替代 STK 或 GMAT 为目标。变现留待以后，不列入阶段 A–F。

## 第一技术切片

第一切片放在阶段 C，并由阶段 E 呈现，对应 SAT-REQ-008。范围是太阳同步轨道（SSO）小卫星的能量–轨道–热权衡。要比较的早期问题是：轨道高度和升交点地方时 LTAN 如何改变光照、地影、功率裕度和温度包络。所有者确认这是小卫星团队的常见早期问题。本切片不要求完整六自由度仿真，也不要求先具备精密星历。这里只记录问题范围。模型精度仍待科学核对。

光照是日照时间分数，地影是每轨地影时长，功率裕度是轨道平均发电减去负载，默认温度是两个稳态节点的包络。帆板节点拥有帆板平面。本体节点拥有暴露本体面和散热面。这两个节点不交换热量。可选本体到散热面导热大于 0 时，散热面成为第三个稳态节点，只与本体节点做假定线性导热。0 或 JSON 缺省时仍是两个节点。这不是一般热网络，也不是飞行预测，也不是 Thermal Desktop。单位、坐标和时间见 docs/DATA_CONTRACT.md。计算结果标记为 simulated，科学状态保持 unverified。节点地方时是升交点地方时 LTAN，方案和命令行的词是 `ltan`。LTDN 是降交点地方时，不是方案输入。圆轨道太阳同步轨道上，二者通常约差 12 小时；这是派生说明，不是另一项冻结输入，也不是已核对的结论。精度门仍待阶段 F。

阶段 C 的 Go 核心先提供可对照的方案对象、冻结的单位与配置，以及一条运行两个方案并显示其差值的命令行。阶段 E 的 TypeScript 工作台只呈现这一对照。姿态控制建模、CCSDS 交换和精密星历留待后续阶段。docs/references/ 与 docs/REFERENCES.md 的登记仍只是输入；模型未经科学核对前，界面保持未验证。

阶段 D 的第一段已经接到这条路径上，见议题 [#15](https://github.com/leopold1989/indigit-sat/issues/15)。Go 核心把光照、地影、发电、负载、功率裕度和温度包络组成能量/功率账本，给参与模型写下适用域，并给出一轨 360 个共享 ψ 样本和 720 样本的时间细化。对照或导出失败时不留下已接受状态或半成品文件。`scheme-a` 对 `scheme-b` 同时改高度和 LTAN，仍然只是方案差值。只改高度或只改 LTAN 的对照由 `compare-factor` 从这两份方案派生。这些是工程检查。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#17](https://github.com/leopold1989/indigit-sat/issues/17) 的第一增量把姿态模式写成冻结方案字段，并让它改变帆板法向在假定 `nadir_body_axes` 里的指向。模式词是 `nadir_pointing` 与 `velocity_roll_to_zenith`。后者是绕沿迹 +X 的固定右手旋转 −π/2，使示例方案里朝向 +Y 的帆板指向假定天顶，轨道平均发电和功率裕度因此出现差值。`compare-factor --factor attitude` 在方案 A 的初态上只改这一模式，取值来自 `scheme-attitude`。这不是六自由度，也不是姿态控制律。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#21](https://github.com/leopold1989/indigit-sat/issues/21) 的第一增量把帆板指向写成冻结方案字段 `assumptions.array_pointing`，并让它进入能量账本。模式词是 `body_fixed` 与 `sun_facing`。前者保持姿态模式已经写进假定 `nadir_body_axes` 的存储法向。后者在每个 ψ 把发电帆板的法向换成该坐标里的太阳方向，日照样本上的入射余弦为 1，两翼独立指向同一方向。轨道平均发电和功率裕度因此出现差值。光照和每轨地影时长不使用这个指向。`compare-factor --factor array_pointing` 在方案 A 的初态上只改这一模式，取值来自 `scheme-array-pointing`。这不是六自由度，也不是姿态控制律，也不是帆板驱动机构。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#23](https://github.com/leopold1989/indigit-sat/issues/23) 的第一增量把蓄电池能量容量和一次地影可用比例写成冻结方案字段 `assumptions.battery`。容量单位 J，可用比例无量纲，示例来源是 assumed。命令行在瓦特账本旁边给出地影区间的负载抽取、地影发电、可用能量和余量，单位 J，并给出 `carries` 或 `deficit`。地影发电按当前模型为 0 J。这些焦耳数不加入 `power_margin_w`。`compare-factor --factor battery_capacity` 以方案 B 为初态，只改容量，取值来自 `scheme-battery`。方案 A 在当前圆柱本影里地影时长为 0，所以不用它做这一单因素的初态。这不是充电控制器，不是充放电效率、温度模型、佩克特定律或健康状态，也不是六自由度。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#25](https://github.com/leopold1989/indigit-sat/issues/25) 的第一增量把第一块散热面的宽度写成 SAT-REQ-005 授权的几何尺寸。字段路径是 `radiators[0].width_m`，单位 m。平面面积是 `width_m` 乘保持不变的 `height_m`，单位 m²。`compare-factor --factor radiator_area` 以方案 A 为初态，只改这一宽度，取值来自 `scheme-radiator`。温度包络因此出现差值。轨道平均发电、`power_margin_w` 和地影焦耳项不随面积改变，命令行写明差值为 0。议题 [#59](https://github.com/leopold1989/indigit-sat/issues/59) 之后这是两个稳态节点，不是热有限元，也不是多节点热网络。暴露本体面和散热面在本体节点，帆板在帆板节点。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#27](https://github.com/leopold1989/indigit-sat/issues/27) 只细化工作台的对照结构。六个已有单因素夹具用按钮切换。对照分成瓦特账本、地影焦耳与 `eclipse_verdict`、温度包络，以及 `unchanged_quantities`。命令行点名且差值为 0 的量写成不变。工作台仍只显示 Go 命令行和夹具，不在 TypeScript 里求解，也不新增方案因素。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#29](https://github.com/leopold1989/indigit-sat/issues/29) 的第一增量把各翼共同的宽度写成 SAT-REQ-005 授权的几何尺寸。字段路径是 `solar_arrays.width_m`，单位 m。默认方案的两翼 `width_m` 必须相同。平面面积是 `width_m` 乘保持不变的 `height_m`，单位 m²。`compare-factor --factor array_area` 以方案 A 为初态，只改这一共同宽度，取值来自 `scheme-array-area`。轨道平均发电和 `power_margin_w` 因此出现差值。温度包络可以跟着变；差值为 0 的量写入 `unchanged_quantities`。地影焦耳不随这一面积改变。这是两个稳态节点。帆板面积可以在温度里相消。不是六自由度，也不是帆板驱动。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#31](https://github.com/leopold1989/indigit-sat/issues/31) 的第一增量把地影区间负载写成冻结字段 `assumptions.eclipse_load_w`，单位 W，来源 assumed。地影焦耳只使用它。议题 [#36](https://github.com/leopold1989/indigit-sat/issues/36) 之后，它通过合成的轨道平均 `bus_load_w` 进入瓦特账，并可能进入温度包络。默认方案把日照负载与地影负载都设成 30 W，已有对照的分类和地影焦耳因此保持不变。`compare-factor --factor eclipse_load` 以方案 B 为初态，只改 `assumptions.eclipse_load_w.value`，取值来自 `scheme-eclipse-load` 的 60 W。方案 A 在当前圆柱本影里地影时长为 0，所以不用它做这一单因素的初态。`eclipse_load_energy_j` 与 `eclipse_energy_margin_j` 因此出现差值。发电差值为 0。功率裕度和温度包络按实际差值留在对照表。这不是充电控制器，也不是多圈荷电状态。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#33](https://github.com/leopold1989/indigit-sat/issues/33) 的第一增量把第一块散热面的红外发射率写成 SAT-REQ-005 授权的光谱属性。字段路径是 `radiators[0].ir_emissivity`，无量纲。默认方案保持 0.85。`compare-factor --factor radiator_emissivity` 以方案 A 为初态，只改这一发射率，取值来自 `scheme-radiator-emissivity` 的 0.5。这一发射率同时用于该面的热辐射和地球红外吸收，温度包络是净结果。轨道平均发电、`power_margin_w` 和地影焦耳差值为 0，写入 `unchanged_quantities`。这是两个稳态节点。散热面在本体节点。没有视角系数，没有多节点热网络，也没有涂覆库。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#36](https://github.com/leopold1989/indigit-sat/issues/36) 的第一增量把日照区间负载写成冻结字段 `assumptions.sunlit_load_w`，单位 W，来源 assumed。轨道平均 `bus_load_w` 改为 simulated 派生量，等于日照负载乘已发表的 `illumination_sunlit_fraction`，再加上地影负载乘地影分数。它不再是独立假定输入。默认两段负载都是 30 W，合成结果仍是 30 W，不改这两段的已有对照保持原先的瓦特、温度和焦耳数。`compare-factor --factor sunlit_load` 以方案 B 为初态，只改 `assumptions.sunlit_load_w.value`，取值来自 `scheme-sunlit-load` 的 60 W。`power_margin_w` 因此出现差值。地影焦耳差值为 0，写入 `unchanged_quantities`。温度包络因电热残差使用合成负载而变化，留在对照表。这不是工作模式库，也不是充电控制器。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。成像过境演示不在这一增量里。

议题 [#34](https://github.com/leopold1989/indigit-sat/issues/34) 的第一刀是一次成像访问的工作台演示。命令是 `sat access`，初态用方案 B，因为当前圆柱本影里它有地影，方案 A 的地影时长为 0。一个假定地面目标。本体姿态和相机万向架分开，超出假定万向架限度的角由本体补足，并在假定时长里插值。若本体转动改变了帆板法向，序列给出该样本的发电和功率裕度，以及同一 ψ 巡航姿态下的对照。这些瓦特不是轨道平均账本。地面是示意格网，足迹分辨率缺失。工作台只播放 Go 的采样和已有 glTF。这不是六自由度，也不是姿态控制，也不开阶段 F。科学状态保持 unverified。写进这里不等于议题关闭，也不表示 SAT-REQ-007 已经满足。

议题 [#39](https://github.com/leopold1989/indigit-sat/issues/39) 的第一增量把第一块散热面的太阳吸收率写成 SAT-REQ-005 授权的光谱属性。字段路径是 `radiators[0].solar_absorptance`，无量纲，来源 assumed。默认方案保持 0.2。`compare-factor --factor radiator_solar_absorptance` 以方案 A 为初态，只改这一吸收率，取值来自 `scheme-radiator-solar-absorptance` 的 0.6。先试方案 A：温度高值已经出现至少 1 K 的差，所以不改用方案 B，也不改法向或面积。这一吸收率只缩放该面的太阳直射吸收和反照吸收。示例面朝向假定天顶，天底分量为 0，反照吸收仍是 0。最冷样本的入射余弦为 0，温度低值差值为 0，写入 `unchanged_quantities`。温度高值留在对照表。轨道平均发电、`power_margin_w` 和地影焦耳差值为 0，也写入 `unchanged_quantities`。这是两个稳态节点。散热面在本体节点。没有视角系数，没有多节点热网络，也没有涂覆库。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不改动已发表的成像访问序列。

议题 [#41](https://github.com/leopold1989/indigit-sat/issues/41) 的第一增量把各翼共同的电池效率写成 SAT-REQ-005 授权参数。字段路径是 `solar_arrays.cell_efficiency`，无量纲，来源 assumed。默认方案两翼保持 0.3。`compare-factor --factor array_cell_efficiency` 以方案 A 为初态，只改这一共同效率，取值来自 `scheme-array-cell-efficiency` 的 0.4。`changed_inputs` 列出每一翼的 `cell_efficiency`。装填因子、太阳吸收率、宽度、高度和帆板指向保持不变。轨道平均发电和 `power_margin_w` 因此出现差值。四项地影焦耳差值为 0，写入 `unchanged_quantities`。温度包络按实际差值留在对照表；差值为 0 的一端写入 `unchanged_quantities`。电热残差仍使用合成后的轨道平均 `bus_load_w`，不把发电余量当作热输入。这不是温度相关效率，也不是电池曲线库。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不改动已发表的成像访问序列。

议题 [#43](https://github.com/leopold1989/indigit-sat/issues/43) 的第一增量把各翼共同的装填因子写成 SAT-REQ-005 授权参数。字段路径是 `solar_arrays.packing_factor`，无量纲，来源 assumed，范围 (0, 1]。默认方案两翼保持 0.9。`compare-factor --factor array_packing_factor` 以方案 A 为初态，只改这一共同装填因子，取值来自 `scheme-array-packing-factor` 的 0.7。`changed_inputs` 列出每一翼的 `packing_factor`。电池效率、太阳吸收率、宽度、高度和帆板指向保持不变。轨道平均发电和 `power_margin_w` 因此出现差值。四项地影焦耳差值为 0，写入 `unchanged_quantities`。温度包络按实际差值留在对照表；差值为 0 的一端写入 `unchanged_quantities`。电热残差仍使用合成后的轨道平均 `bus_load_w`，不把发电余量当作热输入。这不是遮挡模型，也不是电池曲线库。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不改动已发表的成像访问序列。

议题 [#45](https://github.com/leopold1989/indigit-sat/issues/45) 的第一增量把已经存在的 `assumptions.solar_declination_rad` 写成 SAT-REQ-005 授权参数。单位 rad，来源 assumed。默认方案保持 0。`compare-factor --factor solar_declination` 先以方案 A 为初态，只改 `assumptions.solar_declination_rad.value`，取值来自 `scheme-solar-declination` 的 0.4 rad。0.4 rad 是假定值，不是测量，也不是某一历日，也不引入历元。方案 A 上发电和功率裕度的绝对差已经至少 1 W，温度两端的绝对差也至少 1 K，所以不改用方案 B，也不改高度、LTAN 或姿态。日照分数和地影时长在方案 A 上差值为 0，不写入 `unchanged_quantities`。四项地影焦耳差值为 0，写入 `unchanged_quantities`。温度包络留在对照表。以方案 B 再核时，几何地影时长移动，地影抽取和地影能量余量跟着移动；两段负载仍都是 30 W，合成的 `bus_load_w` 仍是 30 W。合成公式不改。这不是精密星历。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不改动已发表的成像访问序列。

议题 [#49](https://github.com/leopold1989/indigit-sat/issues/49) 的第一增量把已经写在两翼上的 `solar_absorptance` 做成 SAT-REQ-005 授权参数。字段路径是 `solar_arrays.solar_absorptance`，无量纲，来源 assumed。默认方案两翼保持 0.92。这个字段是直射残差里电池区的 α_sc，也仍缩放未拆分的整面反照；它不进入发电，所以没有另造热项。`compare-factor --factor array_solar_absorptance` 先以方案 A 为初态，只改这一共同吸收率，取值来自 `scheme-array-solar-absorptance` 的 0.6。`changed_inputs` 列出每一翼的 `solar_absorptance`。电池效率、装填因子、红外发射率、宽度、高度和帆板指向保持不变。温度两端的绝对差已经至少 1 K，所以不改用方案 B，也不改高度、LTAN、面积、姿态或指向。`array_generation_w` 与 `power_margin_w` 差值为 0，写入 `unchanged_quantities`。四项地影焦耳差值为 0，也写入 `unchanged_quantities`。温度包络留在对照表。日照分数、地影时长、高度和合成的 `bus_load_w` 即使差值为 0 也不改写成不变。以方案 B 再核时，地影时长大于 0，四项地影焦耳的差值仍是 0。这不是视角系数，也不是多节点热网络。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不改动已发表的成像访问序列。

议题 [#55](https://github.com/leopold1989/indigit-sat/issues/55) 的第一增量把帆板直射热残差改成电池区与基板区的装填因子拆分。电池区是 `solar_absorptance*(1-cell_efficiency)*packing_factor`，基板区是 `substrate_solar_absorptance*(1-packing_factor)`。发电不乘太阳吸收率，残差不是功率账瓦特的补数。反照仍用整面太阳吸收率，不拆分。不再把负残差记 0。字段 `substrate_solar_absorptance` 无量纲，来源 assumed，范围 (0, 1]，两翼共享，默认 0.4。这个 0.4 是假定圆整值，低于电池区的 0.92，不是登记过的材料光谱。`compare-factor --factor array_substrate_solar_absorptance` 先以方案 A 为初态，只改这一共同值，取值来自 `scheme-array-substrate-solar-absorptance` 的 0.9。温度两端绝对差都至少 1 K，所以不改用方案 B。`array_generation_w` 与 `power_margin_w` 差值为 0，写入 `unchanged_quantities`。四项地影焦耳差值为 0。`array_temperature_envelope_low_k` 与 `array_temperature_envelope_high_k` 都从 305.188877 K 变为 311.167843 K，差值 5.978967 K。本体节点两端差值为 0。日照分数、地影时长、高度和合成的 `bus_load_w` 即使差值为 0 也不改写成不变。文献只告知残差写法，不是已接受的科学输入。这不是视角系数，也不是夹胶因子，也不是温度相关效率，也不是多节点热网络。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#51](https://github.com/leopold1989/indigit-sat/issues/51) 的第一增量把已经写在方案里的 `assumptions.albedo` 做成 SAT-REQ-005 授权参数。无量纲，来源 assumed。默认方案保持 0.3。这个字段已经缩放进该面所在节点的稳态包络的反照吸收，没有另造热项。`compare-factor --factor albedo` 以方案 A 为初态，只改这一数值，取值来自 `scheme-albedo` 的 0.5。温度两端绝对差都至少 1 K。发电、功率裕度和地影焦耳差值为 0，写入 `unchanged_quantities`。没有视角系数库，也没有多节点热网络。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不改动已发表的成像访问序列。

议题 [#52](https://github.com/leopold1989/indigit-sat/issues/52) 的第一增量把已经写在方案里的 `assumptions.earth_ir_w_m2` 做成 SAT-REQ-005 授权参数。单位 W/m2，来源 assumed。默认方案保持 230 W/m2。这个字段已经进入该面所在节点的稳态包络的地球红外吸收，没有另造热项。`compare-factor --factor earth_ir` 先以方案 A 为初态，只改这一数值，取值来自 `scheme-earth-ir` 的 100 W/m2。拆成两个节点之后，100 W/m2 在方案 A 本体节点两端至少 1 K，重新发表。命名工况不改。温度两端绝对差都至少 1 K，所以不改用方案 B。发电、功率裕度和地影焦耳差值为 0，写入 `unchanged_quantities`。没有视角系数库，也没有多节点热网络。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不改动已发表的成像访问序列。

议题 [#53](https://github.com/leopold1989/indigit-sat/issues/53) 的第一增量把已经写在方案里的 `assumptions.battery.usable_fraction` 做成 SAT-REQ-005 授权参数。无量纲，来源 assumed，范围 (0, 1]。默认方案保持 0.8。这个字段已经把假定容量读成一次地影的可用能量，不进入瓦特账，也不进入温度包络，所以没有另造电池动力学。默认充放电效率是 1，这一对照的焦耳数不因此改变。`compare-factor --factor battery_usable_fraction` 先以方案 A 试过。发电、功率裕度和温度两端的绝对差是 0，不到 1 W 或 1 K，所以改用方案 B，也不改高度、LTAN、容量或负载。另一取值来自 `scheme-battery-usable-fraction` 的 0.5。可用能量和地影能量余量因此出现差值。差值为 0 的发电、功率裕度、温度包络端、地影负载抽取和地影发电写入 `unchanged_quantities`。日照分数、地影时长、高度和合成的 `bus_load_w` 即使差值为 0 也不改写成不变。这不是充放电效率，也不是电池 I-V 库，也不是多圈荷电状态。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不改动已发表的成像访问序列。

议题 [#54](https://github.com/leopold1989/indigit-sat/issues/54) 的第一增量把假定充放电效率写成 SAT-REQ-005 授权参数。字段路径是 `assumptions.battery.charge_discharge_efficiency.value`，无量纲，来源 assumed，范围 (0, 1]。默认方案是 1。此前账本没有这一项，等价于不另计损耗，所以默认不改变已有焦耳数。现有单圈地影账只有可用能量这一处可以乘入效率，地影发电是 0 J，也没有日照充电能量项，所以充电与放电合成一个因素。`compare-factor --factor battery_charge_discharge_efficiency` 先以方案 A 为初态，只改这一数值，取值来自 `scheme-battery-charge-discharge-efficiency` 的 0.8。容量和可用比例保持不变。方案 A 的地影时长是 0，但可用能量不乘地影时长，焦耳差已经至少 1 J，所以不改用方案 B。发电、功率裕度和温度包络差值为 0，写入 `unchanged_quantities`。不用 1 W 或 1 K 当作发表门槛。这不是电池 I-V 库，也不是多圈荷电状态，也不是峰值负载时段。科学状态保持 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不改动已发表的成像访问序列。李朋等 2024 与 NASA 电源讲义不作为已验收输入。

议题 [#56](https://github.com/leopold1989/indigit-sat/issues/56) 增加三份命名工况：最热、最冷、整轨断电。它们只组合当时已经授权的因素，不新增物理项或求解器。议题 [#58](https://github.com/leopold1989/indigit-sat/issues/58) 的三项光学不进入这三份工况。`sat cases` 列出，`sat apply-case` 套用。`difference_class` 是 `named_case`。最热和最冷以方案 A 为初态。最热不改装填因子，因为所选吸收率与效率下降低装填因子会升温，与默认系数下已发表的降温对照不同号。整轨断电以方案 B 为初态，只把两段负载设为 0 W，不关发电。温度包络按现有残差移动。输出标记 simulated，科学状态 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#58](https://github.com/leopold1989/indigit-sat/issues/58) 把本体面和帆板的红外发射计入现有单节点稳态包络。暴露本体面、帆板和散热面都按各自的红外发射率乘平面面积计入 εAσT⁴，用同一个节点温度。遮挡面不计入。帆板不另造背面发射率。当时这不是两节点，也不是多层隔热网络，也不是飞行预测。授权 `array_ir_emissivity`（默认 0.85，示例 0.5）、`body_ir_emissivity`（默认 0.8，示例 0.5）和 `body_solar_absorptance`（默认 0.5，示例 0.2）。三者都只改共享光学值。温度两端在方案 A 上都至少差 1 K。发电和地影焦耳差值为 0。地球红外发表对照回到 100 W/m2，因为两个节点之后本体节点两端至少差 1 K。命名工况的因素集合不改。工作台锚点在「热控」：`#factor-array_ir_emissivity`、`#factor-body_ir_emissivity`、`#factor-body_solar_absorptance`。文献只告知单节点写法，不是已接受的科学输入。输出标记 simulated，科学状态 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#59](https://github.com/leopold1989/indigit-sat/issues/59) 把帆板和本体拆成两个稳态节点。帆板节点拥有帆板平面，本体节点拥有暴露本体面和散热面。两个节点不交换热量：没有导热路径，也不算视角系数。这不是内外结构，不是多节点热网络，不是多层隔热网络，也不是飞行预测。合成的 `bus_load_w` 只加在本体节点。装填因子残差不改。不新增授权因素。方案 A 本体节点 255.729250 / 260.176601 K，帆板节点 305.188877 / 305.188877 K。方案 B 本体节点 205.973620 / 275.017099 K，帆板节点低值缺失，高值 239.983356 K。地球红外发表对照回到 100 W/m2。输出标记 simulated，科学状态 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#60](https://github.com/leopold1989/indigit-sat/issues/60) 在常效率之外增加一项可选的效率温度系数。默认 0，JSON 可以不写，0 不进入冻结身份，也不读取温度。允许范围是 [-0.006, 0] 1/K。非零时 η = cell_efficiency × (1 + coeff × (T_array − 300 K))。这条线性关系是靠近 300 K 的一阶形式，不是飞行预测。T_array 来自常效率残差下的帆板节点，不是本体节点。300 K 和示例系数 -0.005 1/K 都是假定圆整值，不是数据表，也不是已接受的科学输入。-0.005 1/K 是偏陡的假定灵敏度，不是 30% 这一类电池的估计。未核对的公开范围只写在适用域：硅电池相对功率系数常常约每 K −0.35% 到 −0.55%，三结空间电池常常约每 K −0.19% 到 −0.25%，参考温度靠近 25 °C 或 28 °C，数据表不到 240 K。这些百分数不写入求解器。修正不写回直射残差，温度也不再解一次。这是一次电修正，不是耦合热电迭代，不是电池 I-V 库，也不是 DET 电压模型。Gomez-San-Juan 等 IEEE TAES 2020 只作为流程边界。授权因素增为 24 项。方案 A 上发电从 43.728951 W 变为 42.594431 W，温度包络和地影焦耳不变。方案 B 上约 240 K 的瓦特差只是线性外推示意，不确定度大，不是可靠的冷况增益；帆板低值仍缺失。最热、最冷、整轨断电不改这一系数。输出标记 simulated，科学状态 unverified。写进这里不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#61](https://github.com/leopold1989/indigit-sat/issues/61) 的第一切片只增加可选线损分数 `assumptions.line_loss_fraction`。无量纲，来源 assumed，范围 [0, 1)。默认 0，JSON 可以不写，0 不进入冻结身份。0 时送到母线的电功率与缺省发电相同。非零时该电功率再乘 (1 − 分数)。它不写回直射残差，温度包络不随它改变。示例 0.05 是假定圆整值。方案 A 上 `array_generation_w` 从 43.728951 W 变为 41.542504 W，`power_margin_w` 从 13.728951 W 变为 11.542504 W，差值都是 -2.186448 W。温度包络和地影焦耳不变。方案 B 上同一 0.05 的发电差是 -0.538734 W，不到 1 W，不发表。授权因素增为 25 项。入射角、寿命末期和设计裕度留在议题 #61，本切片不做。NASA MSFC 讲义只说明线损在损耗栈里的位置，百分数不写入求解器。效率温度系数的模型、范围 [-0.006, 0] 和既有适用文字不改。最热、最冷、整轨断电不改这一分数。输出标记 simulated，科学状态 unverified。写进这里只表示议题 #61 已经开始，议题仍然开着。不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#61](https://github.com/leopold1989/indigit-sat/issues/61) 的第二切片只增加可选入射角修正系数 `assumptions.iam_b0`。无量纲，来源 assumed，范围 [0, 5]。默认 0，JSON 可以不写，0 不进入冻结身份。0 时直射因子仍是已有入射余弦。非零时，余弦为正的样本上再乘 max(0, 1 - iam_b0 * (1/cos - 1))，式子为负时取 0。同一因子写入发电和帆板直射热残差，帆板节点温度可以跟着变。反照、地球红外、本体面和散热面不乘。正入射时修正为 1。示例 3 是假定圆整值，不是盖板测量，也不是讲义里约 0.05 或 0.1 的系数。方案 A 上 `array_generation_w` 从 43.728951 W 变为 42.626605 W，`power_margin_w` 从 13.728951 W 变为 12.626605 W，差值都是 -1.102346 W。帆板节点两端从 305.188877 K 变为 303.247076 K，差值 -1.941801 K。本体温度和地影焦耳不变。方案 B 上同一 3 把发电从 10.774676 W 减到 0.000000 W，因为式子为负后直射取 0；绝对差超过 1 W，发表命令仍用方案 A。授权因素增为 26 项。寿命末期和设计裕度留在议题 #61，本切片不做。NASA MSFC 讲义只说明入射角在损耗栈里的位置，百分数和公式都不写入求解器。效率温度系数的模型、范围 [-0.006, 0] 和既有适用文字不改。线损分数的模型、范围 [0, 1) 和残差划分不改。最热、最冷、整轨断电不改这一系数。输出标记 simulated，科学状态 unverified。这不是飞行预测。写进这里只表示第二切片已经写入，议题仍然开着。不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#61](https://github.com/leopold1989/indigit-sat/issues/61) 的第三切片只增加可选寿命末期退化分数 `assumptions.eol_degradation`。无量纲，来源 assumed，范围 [0, 1)。默认 0，JSON 可以不写，0 不进入冻结身份。0 时仍用寿初电池效率。非零时有效电池效率等于 cell_efficiency 乘 (1 − 分数)。发电和帆板直射热残差的电池区使用同一有效效率，帆板节点温度可以跟着变。基板区、反照、地球红外、本体面和散热面不乘。它排在入射角修正之后、线损之前。示例 0.03 是假定圆整值，不是讲义里剩余 93% 或少掉的 7%。讲义算例少掉的 7% 在方案 A 上是 3.061027 W，高于 1 W，所以 0.03 不是为了跨过门槛而故意加大的陡峭假设。方案 A 上 `array_generation_w` 从 43.728951 W 变为 42.417083 W，`power_margin_w` 从 13.728951 W 变为 12.417083 W，差值都是 -1.311869 W。帆板节点两端从 305.188877 K 变为 306.102402 K，差值 0.913525 K，不到 1 K，但仍留在对照表。本体温度和地影焦耳不变。方案 B 上同一 0.03 的发电差是 -0.323240 W，不到 1 W，不发表。授权因素增为 27 项。设计裕度留在议题 #61，本切片不做。NASA MSFC 讲义只说明寿命末期在损耗栈里的位置，百分数不写入求解器。效率温度系数的模型、范围 [-0.006, 0] 和既有适用文字不改。线损分数的模型、范围 [0, 1) 和残差划分不改。入射角修正的模型、范围 [0, 5]、公式和残差写回不改。最热、最冷、整轨断电不改这一分数。输出标记 simulated，科学状态 unverified。这不是飞行预测。写进这里只表示第三切片已经写入，议题仍然开着。不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#61](https://github.com/leopold1989/indigit-sat/issues/61) 的第四切片只增加可选设计裕度分数 `assumptions.design_margin_fraction`。无量纲，来源 assumed，范围 [0, 1)。默认 0，JSON 可以不写，0 不进入冻结身份。0 时送到母线的电功率与缺省相同。非零时，线损已经缩放过的电功率再乘 (1 − 分数)。它是规划降额，不写回直射残差，温度包络不随它改变。示例 0.03 是假定圆整值，不是讲义里的 10% 或 20%。讲义算例的 designers margin 10% 在方案 A 上是 4.372895 W，growth margin 20% 在方案 A 上是 8.745790 W，都高于 1 W，所以 0.03 不是为了跨过门槛而故意加大的陡峭假设。方案 A 上 `array_generation_w` 从 43.728951 W 变为 42.417083 W，`power_margin_w` 从 13.728951 W 变为 12.417083 W，差值都是 -1.311869 W。温度包络和地影焦耳不变。方案 B 上同一 0.03 的发电差是 -0.323240 W，不到 1 W，不发表。授权因素增为 28 项。NASA MSFC 讲义只说明设计裕度在损耗栈最后的位置，百分数不写入求解器。效率温度系数的模型、范围 [-0.006, 0] 和既有适用文字不改。线损分数的模型、范围 [0, 1) 和残差划分不改。寿命末期退化的模型、范围 [0, 1) 和残差写回不改。入射角修正的模型、范围 [0, 5]、公式和残差写回不改。最热、最冷、整轨断电不改这一分数。输出标记 simulated，科学状态 unverified。这不是飞行预测。写进这里表示议题 #61 的四项都已写入。不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#62](https://github.com/leopold1989/indigit-sat/issues/62) 的第一切片增加可选的地影参考对照。权威光照和能量账仍是本仓库圆柱本影。参考只选 Orekit 13.1.10 的 EclipseDetector 本影，记成一份夹具，不把 Orekit 放进 Go 构建，也不做通用插件宿主。方案 A 两侧都是 0.000000 s。方案 B 已发表 2062.580341 s，参考 2053.227009 s，差值 -9.353332 s。这个差来自圆锥本影比圆柱本影短。参考不写回已发表地影。授权因素仍是 28 项。不运行该命令时，方案 A 冻结身份仍是 `sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92`。输出标记 simulated，科学状态 unverified。这不是飞行预测，也不是 STK 或 GMAT 的替代。写进这里只表示第一切片已经写入。议题仍然开着，所以不写 Fixes #62。不开始议题 #63 或暂缓的 #74。不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#63](https://github.com/leopold1989/indigit-sat/issues/63) 的第一切片只增加可选本体到散热面导热 `assumptions.body_radiator_conductance_w_per_k`。单位 W/K，来源 assumed，范围 [0, 20]。默认 0，JSON 可以不写，0 不进入冻结身份。0 时散热面仍留在本体节点，两个节点不交换热量。正数把散热面拆成第三个稳态节点 `radiator_node`，耦合是 Q = G (T_body - T_radiator)。没有视角系数。帆板节点仍不交换热量。示例 1 W/K 是假定圆整值。Selvadurai 等 2022 表 6 的 1.5 W/K 是手册螺栓界面表，不是本方案的测量，也不写入求解器。1.5 W/K 在方案 A 上已经超过 10 K，所以 1 不是故意加大的陡峭假设。方案 A 上本体节点从 255.729250 / 260.176601 K 变为 270.487378 / 273.683286 K，差值 14.758128 K 与 13.506685 K。散热节点在导热一侧是 239.022987 / 245.363470 K。帆板节点和发电不变。授权因素增为 29 项。最热、最冷、整轨断电不改这一导热。效率温度系数、入射角、寿命末期、线损和设计裕度的模型与范围不改。输出标记 simulated，科学状态 unverified。这不是飞行预测，也不是 Thermal Desktop。立案时“先完成两节点再开始”的那一句已经过时：两节点已在主线上。写进这里只表示第一切片已经写入。议题 #63 仍然开着。不写 Fixes #63。不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不开始暂缓的议题 #74，也不继续议题 #62。

## 几何与显示

权威几何是 Go 核心里带单位、可冻结的参数化方案，不是 `.blend`，也不是 Three.js 场景图。以后若需要交换实体，可以再加 STEP。Go 描述本体、帆板和散热面的尺寸、法向、面积、光学与热属性，并导出 glTF。TypeScript 工作台只用 Three.js 显示该网格和方案对照，不在浏览器里重算。FreeCAD 与 Blender 不是依赖，也不进入运行时；若使用，只作为后期的作者工具或演示，其 Python 脚本不进入 Go / TypeScript 主栈。见议题 [#11](https://github.com/leopold1989/indigit-sat/issues/11)。

第一切片已开始从冻结配置导出这种网格，并给出未验证估算。这不是科学核对，也不表示议题已经关闭。

## 工作规则

### 科学验收不是开发门

阶段 F 与 SAT-REQ-007 是科学验收，不是阶段 C 或第一切片的开工条件。模型仍未验证时，早期实现可以推进。界面，以及 docs/references/ 与 docs/REFERENCES.md 的登记，在模型实际核对前保持未验证。本规则不把未核对模型写成已验证，也不把登记来源提升为校准集或独立验证集。

### 数据政策

需要真实数据或仿真数据时，先使用公开来源，包括已经登记的来源。公开检索后仍找不到所需来源时，可以使用计算得到的仿真数据。仿真数据必须在数据文件、元数据和任何展示它的界面中标明 simulated。不得写成 measured，不得当作验证参考。缺失仍记为缺失。见 SAT-REQ-009。

### 工作台信息架构

第一切片操作台的分区、对照、追溯和状态标记见 [docs/WORKBENCH.md](WORKBENCH.md)。该文是结构草案。实现工作台不是本规则的一部分，也不改写 prototype/。

### 工具链

开发锁定 Go 1.27.4，以及 TypeScript 7.0.2 与 ESLint 10.15.0。记录位置见下方技术基线。版本锁定不表示物理模型已实现或已验证。工程检查在本地或 Agent 环境运行：根目录 `go test ./...`，以及工作台的 `npm ci`、`tsc`、`eslint`、`check-fixtures`。这是工程检查，不是科学验收，也不开始阶段 F。议题 [#19](https://github.com/leopold1989/indigit-sat/issues/19) 为 not_planned；此前由 PR #20 合入的 GitHub Actions 工作流已删除（[#80](https://github.com/leopold1989/indigit-sat/issues/80)）。不把 Actions 当作合并门。

### 任务记录

后续任务用本仓库的 GitHub issues 记录状态。写进文档不等于任务完成，也不等于关闭议题。是否关闭以 GitHub 状态为准。

| 议题 | 链接 | 关系 | 验收要点 |
|---|---|---|---|
| 锁定并记录 Go 与 TypeScript 开发版本 | [#4](https://github.com/leopold1989/indigit-sat/issues/4) | 实现基线 | 与 2026-11-26 读到的 Go 1.27.4、TypeScript 7.0.2、ESLint 10.15.0 一致，或改成另一个已发布稳定版。不实现物理核心 |
| 阶段 B：冻结单位、坐标与时间合同（含 LTAN 与 LTDN） | [#5](https://github.com/leopold1989/indigit-sat/issues/5) | 阶段 B，SAT-REQ-001 | 第一切片的单位、坐标、时间以及升交 LTAN 已写入 docs/DATA_CONTRACT.md。方案与命令行把该量标为 `ltan`。议题是否关闭以 GitHub 状态为准 |
| 数据政策：公开来源优先，仿真数据必须标明 | [#6](https://github.com/leopold1989/indigit-sat/issues/6) | SAT-REQ-009 | 先用公开来源。仿真数据标 simulated，不写成 measured，不作验证参考。缺失保持缺失 |
| 阶段 C：第一切片的方案对象、冻结配置与两方案差值 | [#7](https://github.com/leopold1989/indigit-sat/issues/7) | 阶段 C，SAT-REQ-004、005、008 | Go 方案对象、可冻结配置、命令行显示两方案差值，并导出 glTF。不开工条件不含阶段 F。写进文档不等于议题关闭 |
| 第一切片工作台信息架构（先文档） | [#8](https://github.com/leopold1989/indigit-sat/issues/8) | docs/WORKBENCH.md，SAT-REQ-006 | 分区、对照、追溯、未验证和 simulated 标记。不实现工作台，不改写 prototype/ |
| 阶段 E：TypeScript 工作台只呈现第一切片对照 | [#9](https://github.com/leopold1989/indigit-sat/issues/9) | 阶段 E，SAT-REQ-006、008 | 只呈现 Go 的对照结果。未验证标记保持。仿真数据在界面上标明 |
| 科学验收不作为早期开发门，未验证标记保持 | [#10](https://github.com/leopold1989/indigit-sat/issues/10) | 阶段 F，SAT-REQ-007、008 | 阶段 C 与第一切片不因科学验收未完成而停工。未核对模型、仿真和示例界面不写成科学结论 |
| 几何与显示：参数化为权威，glTF 加 Three.js 显示 | [#11](https://github.com/leopold1989/indigit-sat/issues/11) | 几何路线，SAT-REQ-004、008 | 文档写明分层。第一切片不引入 FreeCAD 或 Blender。冻结配置可复现几何并导出网格 |
| 阶段 D：多子系统组合与能量账本 | [#15](https://github.com/leopold1989/indigit-sat/issues/15) | 阶段 D，SAT-REQ-002、003、004、005 | 能量/功率账本、适用域、一轨采样与时间细化、失败原子性。不是科学验收，不因此关闭议题 |
| 后续切片：第一姿态方案参数 | [#17](https://github.com/leopold1989/indigit-sat/issues/17) | SAT-REQ-005、008 | 冻结姿态模式词，并让它进入能量账本。不是六自由度，不是姿态控制，不开阶段 F。写进文档不等于议题关闭 |
| 工程检查：为 Go 测试与工作台检查加上 GitHub Actions | [#19](https://github.com/leopold1989/indigit-sat/issues/19) | SAT-REQ-004 | not_planned。本地或 Agent 环境运行 `go test ./...` 与工作台 `tsc`、`eslint`、`check-fixtures`。不是科学验收，不开阶段 F。工作流已删除，见 [#80](https://github.com/leopold1989/indigit-sat/issues/80) |
| 后续切片：帆板指向作为能量账本的方案参数 | [#21](https://github.com/leopold1989/indigit-sat/issues/21) | SAT-REQ-005、008 | 冻结帆板指向词 `body_fixed` 与 `sun_facing`，并让它进入能量账本。同一初态只改这一项。不是六自由度，不是帆板驱动，不开阶段 F。写进文档不等于议题关闭 |
| 后续切片：地影蓄电池能量携带作为可对照方案参数 | [#23](https://github.com/leopold1989/indigit-sat/issues/23) | SAT-REQ-005、008 | 冻结蓄电池能量容量和可用比例。地影焦耳收支写在瓦特账本旁边，不加入 `power_margin_w`。同一初态只改容量。不是充电控制器，不开阶段 F。写进文档不等于议题关闭 |
| 后续切片：散热器面积作为温度包络的方案参数 | [#25](https://github.com/leopold1989/indigit-sat/issues/25) | SAT-REQ-005、008 | 授权几何尺寸是 `radiators[0].width_m`，单位 m。面积是该宽度乘以保持不变的高度。温度包络因此变化。发电、功率裕度和地影焦耳不变化。散热面在本体节点。不开阶段 F。写进文档不等于议题关闭 |
| 后续切片：细化工作台的方案对照结构 | [#27](https://github.com/leopold1989/indigit-sat/issues/27) | 阶段 E，SAT-REQ-006 | 六个已有单因素可切换。对照分成瓦特账本、地影焦耳与 eclipse_verdict、温度包络、unchanged_quantities。被点名且差值为 0 的量写成不变。不开阶段 F。写进文档不等于议题关闭 |
| 后续切片：帆板面积作为发电对照的方案参数 | [#29](https://github.com/leopold1989/indigit-sat/issues/29) | SAT-REQ-005、008 | 授权几何尺寸是各翼共同的 `width_m`，单位 m。面积是该宽度乘以保持不变的高度。发电和功率裕度因此变化。差值为 0 的温度或地影焦耳写入 unchanged_quantities。帆板面积可以在温度里相消。不开阶段 F。写进文档不等于议题关闭 |
| 后续切片：地影负载作为地影焦耳对照的方案参数 | [#31](https://github.com/leopold1989/indigit-sat/issues/31) | SAT-REQ-005、008 | 授权字段是 `assumptions.eclipse_load_w`，单位 W。地影焦耳只使用它。议题 #36 之后，它还通过合成的 `bus_load_w` 影响瓦特账和温度包络。默认与日照负载同为 30 W，已有焦耳数不变。初态用方案 B，因为方案 A 地影时长为 0。不开阶段 F。写进文档不等于议题关闭 |
| 后续切片：散热器红外发射率作为温度包络的方案参数 | [#33](https://github.com/leopold1989/indigit-sat/issues/33) | SAT-REQ-005、008 | 授权字段是 `radiators[0].ir_emissivity`。默认 0.85。只改这一项。同时用于热辐射和地球红外吸收，温度包络是净结果。发电、功率裕度和地影焦耳差值为 0 时写入 unchanged_quantities。不开阶段 F。写进文档不等于议题关闭 |
| 后续切片：由日照负载与地影负载合成轨道平均母线负载 | [#36](https://github.com/leopold1989/indigit-sat/issues/36) | SAT-REQ-005、008 | 授权字段是 `assumptions.sunlit_load_w`，单位 W。`bus_load_w` 由两段负载按已发表的日照分数合成，标记 simulated，不再是独立假定输入。默认两段都是 30 W。初态用方案 B。地影焦耳差值为 0。功率裕度必须出现至少 1 W 的差。不开阶段 F。写进文档不等于议题关闭 |
| 后续切片：工作台成像过境演示 | [#34](https://github.com/leopold1989/indigit-sat/issues/34) | 阶段 E，SAT-REQ-006 | 一次成像访问。Go 发表采样序列，工作台只播放。本体姿态与相机万向架分开。样本发电和功率裕度不是轨道平均账本。足迹分辨率缺失。不开阶段 F。写进文档不等于议题关闭 |
| 后续切片：散热器太阳吸收率作为温度包络的方案参数 | [#39](https://github.com/leopold1989/indigit-sat/issues/39) | SAT-REQ-005、008 | 授权字段是 `radiators[0].solar_absorptance`。默认 0.2。只改这一项，示例改为 0.6。初态用方案 A，因为温度高值已经出现至少 1 K 的差。温度低值差值为 0。发电、功率裕度和地影焦耳差值为 0 时写入 unchanged_quantities。不开阶段 F。写进文档不等于议题关闭 |
| 后续切片：帆板电池效率作为发电对照的方案参数 | [#41](https://github.com/leopold1989/indigit-sat/issues/41) | SAT-REQ-005、008 | 授权字段是各翼共同的 `cell_efficiency`，无量纲，来源 assumed。默认 0.3。只改这一项，示例改为 0.4。初态用方案 A。发电和功率裕度必须出现至少 1 W 的差。四项地影焦耳差值为 0。温度包络按实际差值读取。电热残差仍用合成的 `bus_load_w`。不开阶段 F。写进文档不等于议题关闭 |
| 后续切片：太阳赤纬作为光照与能量对照的方案参数 | [#45](https://github.com/leopold1989/indigit-sat/issues/45) | SAT-REQ-005、008 | 授权字段是 `assumptions.solar_declination_rad.value`，单位 rad，来源 assumed。默认 0。示例改为假定的 0.4 rad，不是测量，也不是某一历日，也不引入历元。先试方案 A。发电、功率裕度或温度包络出现可读差，或日照分数、地影时长出现非零差，才发表。差值为 0 的发电、温度和地影焦耳按既有规则写入 unchanged_quantities。日照分数、地影时长和高度即使差值为 0 也不改写成不变。合成母线负载公式不改。不开阶段 F。写进文档不等于议题关闭 |
| 后续切片：帆板太阳吸收率作为温度包络的方案参数 | [#49](https://github.com/leopold1989/indigit-sat/issues/49) | SAT-REQ-005、008 | 授权字段是各翼共同的 `solar_absorptance`，无量纲，来源 assumed。默认 0.92。示例改为 0.6。先试方案 A。这一吸收率是直射残差里电池区的 α_sc，也仍缩放未拆分的整面反照，不进入发电，不另造热项。发电、功率裕度或温度端出现至少 1 W 或 1 K 的差才发表。差值为 0 的发电、温度和地影焦耳写入 unchanged_quantities。日照分数、地影时长、高度和合成 bus_load_w 即使差值为 0 也不改写成不变。不开阶段 F。写进文档不等于议题关闭 |
| 后续切片：按装填因子拆分帆板直射热残差 | [#55](https://github.com/leopold1989/indigit-sat/issues/55) | SAT-REQ-005、008 | 授权字段是各翼共同的 `substrate_solar_absorptance`，无量纲，来源 assumed，范围 (0, 1]。默认 0.4。示例改为 0.9。先试方案 A。直射残差拆成电池区与基板区。发电不乘太阳吸收率。反照不拆分。温度两端都至少 1 K 才发表。差值为 0 的发电和地影焦耳写入 unchanged_quantities。不开阶段 F。写进文档不等于议题关闭 |
| 后续切片：蓄电池可用比例作为地影焦耳对照的方案参数 | [#53](https://github.com/leopold1989/indigit-sat/issues/53) | SAT-REQ-005、008 | 授权字段是 `assumptions.battery.usable_fraction.value`，无量纲，来源 assumed，范围 (0, 1]。默认 0.8。示例改为 0.5。这一比例已经进入可用能量，不进入瓦特账或温度包络，不另造电池动力学。先试方案 A。发电、功率裕度和温度端不到 1 W 或 1 K，所以改用方案 B。可用能量和地影能量余量出现至少 1 J 的差才发表。差值为 0 的发电、功率裕度、温度端、地影抽取和地影发电写入 unchanged_quantities。日照分数、地影时长、高度和合成 bus_load_w 即使差值为 0 也不改写成不变。不开阶段 F。写进文档不等于议题关闭 |
| 后续切片：充放电效率作为单圈能量账对照的方案参数 | [#54](https://github.com/leopold1989/indigit-sat/issues/54) | SAT-REQ-005、008 | 授权字段是 `assumptions.battery.charge_discharge_efficiency.value`，无量纲，来源 assumed，范围 (0, 1]。默认 1。示例改为 0.8。现有账只有可用能量这一处可以乘入它，所以充电与放电合成一个因素。先试方案 A。地影时长为 0，但可用能量仍出现至少 1 J 的差，所以不改用方案 B。不用 1 W 或 1 K 当作门槛。差值为 0 的发电、功率裕度、温度端、地影抽取和地影发电写入 unchanged_quantities。不开阶段 F。写进文档不等于议题关闭 |
| 后续切片：由已授权因素组成命名工况 | [#56](https://github.com/leopold1989/indigit-sat/issues/56) | SAT-REQ-005、008 | 三份工况：最热、最冷、整轨断电。不新增因素。`difference_class` 是 named_case。最热和最冷用方案 A。整轨断电用方案 B，只把两段负载设为 0 W，不关发电。最热不改装填因子。浏览器只显示命令行夹具。不开阶段 F。写进文档不等于议题关闭 |
| 后续切片：本体与帆板红外发射进入单节点热账 | [#58](https://github.com/leopold1989/indigit-sat/issues/58) | SAT-REQ-005、008 | 暴露本体面、帆板和散热面的红外发射计入现有单节点包络。遮挡面不计入。帆板不另造背面发射率。授权 `array_ir_emissivity`、`body_ir_emissivity`、`body_solar_absorptance`，只改共享光学值。地球红外发表对照回到 100 W/m2，因为两个节点之后本体节点两端至少差 1 K。命名工况的因素集合不改。当时不是两节点。议题 #59 拆成两个节点。不开阶段 F，不是飞行预测。写进文档不等于议题关闭 |
| 后续切片：帆板与本体拆成两个稳态节点 | [#59](https://github.com/leopold1989/indigit-sat/issues/59) | SAT-REQ-005、008 | 帆板节点与本体节点分开求温度。散热面留在本体节点。两个节点不交换热量。不是多节点热网络，不是飞行预测，不开阶段 F。地球红外发表对照回到 100 W/m2。写进文档不等于议题关闭 |
| 后续切片：可选效率温度系数 | [#60](https://github.com/leopold1989/indigit-sat/issues/60) | SAT-REQ-005、008 | 默认 0 仍是常效率，范围 [-0.006, 0]。-0.005 1/K 是偏陡的假定灵敏度，不是 30% 类电池的估计。非零时用帆板节点温度做一次电修正，不写回热残差，不再解温度。约 240 K 只是不确定度大的线性外推。不是 I-V，不是 DET，不是飞行预测，不开阶段 F。写进文档不等于议题关闭 |
| 后续切片：电源损耗栈的第一项，可选线损分数 | [#61](https://github.com/leopold1989/indigit-sat/issues/61) | SAT-REQ-005、008 | 只做 `assumptions.line_loss_fraction`，默认 0。示例 0.05 是假定圆整值。方案 A 上发电和功率裕度各差 -2.186448 W。方案 B 上差 -0.538734 W，不到 1 W，不发表。不写回热残差。寿命末期和设计裕度仍留在议题 #61。议题仍然开着。不是飞行预测，不开阶段 F |
| 后续切片：电源损耗栈的第二项，可选入射角修正 | [#61](https://github.com/leopold1989/indigit-sat/issues/61) | SAT-REQ-005、008 | 只做 `assumptions.iam_b0`，默认 0，范围 [0, 5]。示例 3 是假定圆整值。方案 A 上发电和功率裕度各差 -1.102346 W，帆板温度两端各差 -1.941801 K。同一修正写入帆板直射残差。方案 B 上发电差 -10.774676 W，发表命令仍用方案 A。不替换余弦。寿命末期和设计裕度仍留在议题 #61。议题仍然开着。不是飞行预测，不开阶段 F |
| 后续切片：电源损耗栈的第三项，可选寿命末期退化 | [#61](https://github.com/leopold1989/indigit-sat/issues/61) | SAT-REQ-005、008 | 只做 `assumptions.eol_degradation`，默认 0，范围 [0, 1)。示例 0.03 是假定圆整值。方案 A 上发电和功率裕度各差 -1.311869 W，帆板温度两端各差 0.913525 K，留在对照表。同一有效效率写入电池区直射残差。方案 B 上发电差 -0.323240 W，不到 1 W，不发表。不抄讲义剩余 93%。设计裕度当时仍留在议题 #61。不是飞行预测，不开阶段 F |
| 后续切片：电源损耗栈的第四项，可选设计裕度 | [#61](https://github.com/leopold1989/indigit-sat/issues/61) | SAT-REQ-005、008 | 只做 `assumptions.design_margin_fraction`，默认 0，范围 [0, 1)。示例 0.03 是假定圆整值。方案 A 上发电和功率裕度各差 -1.311869 W。温度包络和地影焦耳不变。方案 B 上发电差 -0.323240 W，不到 1 W，不发表。讲义 10% 在方案 A 上是 4.372895 W，20% 是 8.745790 W，都不写入求解器。四项都已写入。不是飞行预测，不开阶段 F |
| 后续切片：可选地影参考的第一刀 | [#62](https://github.com/leopold1989/indigit-sat/issues/62) | SAT-REQ-008 | 只读一份 Orekit 13.1.10 圆锥本影记录。方案 B 上参考减已发表是 -9.353332 s。不写回圆柱本影，不新增授权因素。议题仍然开着。不是飞行预测，不开阶段 F |
| 后续切片：多节点热网络的第一刀，可选散热节点 | [#63](https://github.com/leopold1989/indigit-sat/issues/63) | SAT-REQ-005、008 | 只做 `assumptions.body_radiator_conductance_w_per_k`，默认 0，范围 [0, 20] W/K。0 时散热面仍留在本体节点。示例 1 W/K 是假定圆整值。方案 A 上本体节点变为 270.487378 / 273.683286 K，差值 14.758128 K 与 13.506685 K。散热节点在导热一侧是 239.022987 / 245.363470 K。帆板温度、发电和地影焦耳不变。表 6 的 1.5 W/K 不写入求解器。议题仍然开着。不是飞行预测，不开阶段 F |

技术基线已确认：阶段 C 及可复算实验使用 Go 1.27.4（仓库根 `go.mod` 的 `go` 行）；阶段 E 的主工作台为 TypeScript 7.0.2，并以 ESLint 10.15.0 检查（`workbench/package.json` 与 `package-lock.json`）。与 `go` 行相同的 `toolchain` 指令不重复写入，否则这一版 Go 的默认 `go test` 会在进入测试前退出。界面来源是当前 prototype/，信息架构草案是 docs/WORKBENCH.md。2026-11-26 读取的版本：Go 取自 https://go.dev/VERSION?m=text 的当前稳定版；TypeScript 与 ESLint 取自 npm dist-tag `latest`。同日 go.dev 的稳定列表里还有 Go 1.26.11，本仓库开发只锁定较新的 1.27.4。C++20、CMake/CTest、Qt 6 不再作为拟议基线。物理核心与界面隔离、显式端口和单位、冻结配置、失败原子性，以及基于命令行的回放与复算保持不变。第一切片已有未验证的方案估算、命令行差值和 glTF 导出。TypeScript 工作台在 `workbench/`，只呈现这一对照。这些输出不是科学验收。
