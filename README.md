# 数字卫星 · Satellite Lab

面向小卫星与微小卫星团队的硬件冻结前方案权衡台。在设计冻结、采购硬件之前，比较轨道、电源、热和姿态的早期方案取舍；每次对照必须可回放，每项假设必须可追溯。它不是飞行运行控制台，也不以正面替代 STK 或 GMAT 为目标。

当前处于 **原型和总体架构设计阶段**，开发工具链已经锁定。第一切片已有未验证的方案命令行和 glTF 导出。TypeScript 工作台在 [workbench/](workbench/README.md)，只呈现这一对照。第一技术切片是太阳同步轨道（SSO）小卫星的能量–轨道–热权衡：轨道高度和升交点地方时 LTAN 对光照、地影、功率裕度和温度包络的早期对照。单位、坐标与时间见 [数据合同](docs/DATA_CONTRACT.md)。阶段划分见 [阶段路线图](docs/ROADMAP.md)。

## 当前交付

- [交互原型](prototype/index.html)：浏览器打开即可，可切换系统/子系统/实验/证据，编辑假设参数及预演运行状态。
- [视觉规范](DESIGN.md)：组件、布局，以及由该 HTML 原型演进的 TypeScript 浏览器工作台。
- [需求草案](docs/REQUIREMENTS.md)、[总体架构](docs/ARCHITECTURE.md)、[数据合同](docs/DATA_CONTRACT.md)。
- [阶段路线图](docs/ROADMAP.md)；[论文与数据登记](docs/REFERENCES.md)；[证据登记](docs/evidence/README.md)。公开来源的可再分发文件和 SHA-256 清单在 [docs/references/](docs/references/README.md)。这些登记尚未用作科学验证。
- [第一切片工作台信息架构](docs/WORKBENCH.md)：操作台分区、对照、追溯，以及未验证和仿真数据的标记。界面在 [workbench/](workbench/README.md)，只呈现命令行结果。
- [TypeScript 工作台](workbench/README.md)：读取 Go 命令行对照和 glTF 显示夹具。不在浏览器里求解。
- 命令行 `cmd/sat`：读取两份冻结方案，打印未验证差值、能量/功率账本、账本旁的地影焦耳收支和单因素对照，并导出 glTF。用法见下文。

网页无外部服务依赖、没有真实卫星求解器。界面样例值、资产和播放数据属于产品交互示意，科学验证状态为未验证。

## 技术基线

已确认：物理核心、命令行和可复算/可回放实验使用 Go 1.27.4；浏览器工作台继续使用 TypeScript 7.0.2，并以 ESLint 10.15.0 检查，由当前 prototype/ HTML 界面演进而来。版本锁定在仓库根 `go.mod` 的 `go 1.27.4` 与 `workbench/package.json`。Go 1.27.4 会去掉与 `go` 行相同的 `toolchain` 指令，留着它时默认的 `go test` 会在进入测试前退出，因此 `go.mod` 不重复写这一行。主数值求解路径在 Go。C++20、CMake/CTest 与 Qt 6 不再作为拟议基线。Qt 可选且延后，不是主工作台。第一切片已有未验证估算和 glTF 导出。工作台在 `workbench/`，只呈现这些输出。

仍保持与语言无关的架构原则：物理核心与界面隔离、显式端口和单位、冻结配置、失败原子性（拒绝的试步不提交），以及基于命令行的回放与复算。

产品定位、第一切片和工作规则已记录。第一切片的单位、坐标与时间合同已写入 [数据合同](docs/DATA_CONTRACT.md)：节点地方时是升交点地方时 LTAN。该合同不是科学核对。模型适用域和精度门槛仍须经领域评审。科学验收不阻挡阶段 C 与第一切片开工；已登记公开来源只作为输入，界面在模型未经科学核对前保持未验证。需要数据时公开来源优先；计算得到的仿真数据必须标明，且不能当作实测或验证参考。

## 几何

权威几何是 Go 方案里带单位、可冻结的参数：本体、帆板和散热面的尺寸、法向、面积、光学与热属性。网格文件不是权威，`.blend` 和 Three.js 场景图也不是。命令行把这份参数导出为 glTF，TypeScript 工作台用 Three.js 显示。FreeCAD 和 Blender 不是依赖，也不进入运行时。见议题 [#11](https://github.com/leopold1989/indigit-sat/issues/11) 与 [阶段路线图](docs/ROADMAP.md)。

## 第一切片命令

下面命令打印的光照、地影、功率裕度和温度是 simulated，科学状态是 unverified。温度是两个稳态节点：帆板节点与本体节点，二者不交换热量。节点地方时标为升交点地方时 LTAN（词 `ltan`）。LTDN 不是方案输入。

```bash
go test ./...
go run ./cmd/sat compare --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json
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
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-packing-factor.json --factor array_packing_factor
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
go run ./cmd/sat cases
go run ./cmd/sat apply-case --case hottest --base configs/schemes/scheme-a.json
go run ./cmd/sat apply-case --case coldest --base configs/schemes/scheme-a.json
go run ./cmd/sat apply-case --case unpowered --base configs/schemes/scheme-b.json
go run ./cmd/sat access --scheme configs/schemes/scheme-b.json --access configs/access/imaging-access-b.json
go run ./cmd/sat export-gltf --scheme configs/schemes/scheme-a.json --out /tmp/scheme-a.gltf
```

`sat cases` 列出三份命名工况。`sat apply-case` 把其中一份套到它声明的初态上，并写出每一项假定值。`difference_class` 是 `named_case`，不是单因素结论，也不是方案差值。最热和最冷的初态是方案 A。最热不改装填因子：所选吸收率与效率下，降低装填因子会升温，与默认系数下装填因子下降则降温的已发表对照不同号。方案 A 的地影时长为 0，所以最热也不改地影负载。整轨断电的初态是方案 B，只把日照负载和地影负载设为 0 W；没有授权因素可以关掉帆板发电。这些数字是 simulated，科学状态 unverified。这仍不是阶段 F。

两份示例同时改变轨道高度和节点地方时，姿态模式都是假定的 `nadir_pointing`，帆板指向都是 `body_fixed`，蓄电池容量都是假定的 54000 J，可用比例都是 0.8，充放电效率都是 1。`compare` 打印的差值是方案差值，不是单因素结论。上面的 `compare-factor` 从这些方案派生：初态是方案 A 时，只改高度，只改升交点地方时 LTAN，只改姿态模式，或只改帆板指向。姿态模式的另一取值来自 `scheme-attitude.json` 的 `velocity_roll_to_zenith`。它把本体 +Y 转到假定天顶，使帆板发电和功率裕度出现差值。帆板指向的另一取值来自 `scheme-array-pointing.json` 的 `sun_facing`。它在每个 ψ 把发电法向换成假定 `nadir_body_axes` 里的太阳方向，日照样本上的入射余弦为 1，账本上的轨道平均发电和功率裕度因此出现差值。光照和地影不使用这个指向。蓄电池容量的另一取值来自 `scheme-battery.json` 的 108000 J。因为方案 A 在当前圆柱本影里地影时长为 0，这一单因素以方案 B 为初态，只改容量。可用比例的另一取值来自 `scheme-battery-usable-fraction.json` 的 0.5，无量纲，来源仍是 assumed，范围仍是 (0, 1]。默认方案保持 0.8。这一比例已经把假定容量读成一次地影的可用能量，所以没有另造电池动力学。先以方案 A 为初态试过：`array_generation_w` 保持 43.728951 W，`power_margin_w` 保持 13.728951 W，本体节点低值保持 255.729250 K，高值保持 260.176601 K，帆板节点两端保持 305.188877 K，绝对差不到 1 W 或 1 K，所以改用方案 B，也不改高度、LTAN、容量或负载。发表用的命令以方案 B 为初态，只改 `assumptions.battery.usable_fraction.value`。`battery_usable_energy_j` 从 43200.000000 J 变为 27000.000000 J，`eclipse_energy_margin_j` 从 -18677.410238 J 变为 -34877.410238 J，差值都是 -16200.000000 J。`eclipse_load_energy_j` 保持 61877.410238 J，`eclipse_generation_energy_j` 保持 0.000000 J。`array_generation_w` 保持 10.774676 W，`power_margin_w` 保持 -19.225324 W。本体节点低值保持 205.973620 K，高值保持 275.017099 K；帆板节点低值缺失，高值保持 239.983356 K。这六项差值为 0，写入 `unchanged_quantities`。`illumination_sunlit_fraction`、`eclipse_duration_s`、轨道高度和合成的 `bus_load_w` 即使差值为 0 也不写入 `unchanged_quantities`。两侧结论都是 deficit。这些数字是 simulated。这不是充放电效率，也不是电池 I-V 库，也不是多圈荷电状态。充放电效率的另一取值来自 `scheme-battery-charge-discharge-efficiency.json` 的 0.8，无量纲，来源仍是 assumed，范围仍是 (0, 1]。默认方案是 1。现有单圈地影账只有可用能量这一处可以乘入它，所以充电与放电合成一个因素。先以方案 A 为初态：地影时长是 0，但可用能量不乘地影时长，`battery_usable_energy_j` 与 `eclipse_energy_margin_j` 都从 43200.000000 J 变为 34560.000000 J，差值都是 -8640.000000 J，所以不改用方案 B，也不改高度、LTAN、容量或可用比例。`array_generation_w` 保持 43.728951 W，`power_margin_w` 保持 13.728951 W，本体节点低值保持 255.729250 K，高值保持 260.176601 K，帆板节点两端保持 305.188877 K。地影负载抽取和地影发电两侧都是 0.000000 J。这六项差值为 0，写入 `unchanged_quantities`。发表要求绝对差至少 1 J，不用 1 W 或 1 K 当作门槛。这些数字是 simulated。命令行在能量/功率账本旁边打印地影焦耳收支。这些焦耳数不加入 `power_margin_w`。散热面积的另一取值来自 `scheme-radiator.json` 的 `radiators[0].width_m` = 1 m。这一单因素以方案 A 为初态，只改这一宽度，高度保持 0.4 m，面积从 0.2 m² 变为 0.4 m²。温度包络因此出现差值。轨道平均发电、`power_margin_w` 和地影焦耳项不随这一面积改变，命令行写明差值为 0。帆板面积的另一取值来自 `scheme-array-area.json`：两翼共同的 `width_m` 从 0.4 m 改为 0.8 m，高度保持 0.3 m，每翼面积从 0.12 m² 变为 0.24 m²。这一单因素以方案 A 为初态，只改这一共同宽度。轨道平均发电和 `power_margin_w` 因此出现差值。差值为 0 的地影焦耳写入 `unchanged_quantities`。帆板电池效率的另一取值来自 `scheme-array-cell-efficiency.json`：两翼共同的 `cell_efficiency` 从 0.3 改为 0.4，无量纲，来源仍是 assumed。这一单因素以方案 A 为初态，只改这一共同效率。`packing_factor`、太阳吸收率、宽度、高度和帆板指向保持不变。`array_generation_w` 从 43.728951 W 变为 58.305268 W，`power_margin_w` 从 13.728951 W 变为 28.305268 W，差值都是 14.576317 W。四项地影焦耳差值为 0，写入 `unchanged_quantities`。`array_temperature_envelope_low_k` 从 305.188877 K 变为 294.438079 K，差值 -10.750798 K。`array_temperature_envelope_high_k` 从 305.188877 K 变为 294.438079 K，差值 -10.750798 K。本体节点两端差值为 0，写入 `unchanged_quantities`。这两端留在对照表。这些数字是 simulated。电热残差仍使用合成后的轨道平均 `bus_load_w`，不把发电余量当作热输入。这不是温度相关效率，也不是电池曲线库。以方案 B 为初态再核一次时，地影时长大于 0，地影焦耳的差值仍是 0；温度低值差值为 0，写入 `unchanged_quantities`，温度高值留在对照表。发表用的命令仍以方案 A 为初态。这仍不是阶段 F，也不表示 SAT-REQ-007 已经满足。帆板装填因子的另一取值来自 `scheme-array-packing-factor.json`：两翼共同的 `packing_factor` 从 0.9 改为 0.7，无量纲，来源仍是 assumed，范围仍是 (0, 1]。这一单因素以方案 A 为初态，只改这一共同装填因子。`cell_efficiency`、太阳吸收率、宽度、高度和帆板指向保持不变。`array_generation_w` 从 43.728951 W 变为 34.011407 W，`power_margin_w` 从 13.728951 W 变为 4.011407 W，差值都是 -9.717545 W。四项地影焦耳差值为 0，写入 `unchanged_quantities`。`array_temperature_envelope_low_k` 与 `array_temperature_envelope_high_k` 都从 305.188877 K 变为 298.993564 K，差值 -6.195313 K。本体节点两端差值为 0，写入 `unchanged_quantities`。这两端留在对照表。这些数字是 simulated。电热残差仍使用合成后的轨道平均 `bus_load_w`，不把发电余量当作热输入。发电表面的直射热残差按装填因子拆成电池区与基板区。默认基板太阳吸收率 0.4 低于电池区热系数，所以装填因子下降时温度下降。发电不乘太阳吸收率，残差不是功率账瓦特的补数。这不是遮挡模型，也不是电池曲线库。以方案 B 为初态再核一次时，地影时长大于 0，地影焦耳的差值仍是 0；温度低值差值为 0，写入 `unchanged_quantities`，温度高值留在对照表。发表用的命令仍以方案 A 为初态。这仍不是阶段 F，也不表示 SAT-REQ-007 已经满足。帆板太阳吸收率的另一取值来自 `scheme-array-solar-absorptance.json`：两翼共同的 `solar_absorptance` 从 0.92 改为 0.6，无量纲，来源仍是 assumed。这一单因素先以方案 A 为初态，只改这一共同吸收率。它是直射残差里电池区的 α_sc，也仍缩放未拆分的整面反照，不进入发电，所以没有另造热项。`array_generation_w` 保持 43.728951 W，`power_margin_w` 保持 13.728951 W，差值都是 0，写入 `unchanged_quantities`。`array_temperature_envelope_low_k` 与 `array_temperature_envelope_high_k` 都从 305.188877 K 变为 276.589009 K，差值 -28.599867 K。本体节点两端差值为 0，写入 `unchanged_quantities`。这两端留在对照表。四项地影焦耳差值为 0，写入 `unchanged_quantities`。`illumination_sunlit_fraction` 保持 1.000000，`eclipse_duration_s` 保持 0.000000 s，合成的 `bus_load_w` 两侧都是 30 W。这三项即使差值为 0 也不写入 `unchanged_quantities`。这些数字是 simulated。温度两端的绝对差已经至少 1 K，所以不改用方案 B，也不改高度、LTAN、面积、姿态或指向。以方案 B 再核时，地影时长为 2062.580341 s，四项地影焦耳的差值仍是 0；温度低值差值为 0，写入 `unchanged_quantities`，帆板节点高值从 239.983356 K 变为 217.494030 K，差值 -22.489326 K。本体节点两端差值为 0。这不是视角系数，也不是多节点热网络。发表用的命令仍以方案 A 为初态。这仍不是阶段 F，也不表示 SAT-REQ-007 已经满足。基板太阳吸收率的另一取值来自 `scheme-array-substrate-solar-absorptance.json`：两翼共同的 `substrate_solar_absorptance` 从 0.4 改为 0.9，无量纲，来源仍是 assumed，范围仍是 (0, 1]。默认 0.4 是假定的圆整值，低于电池区已有的 0.92，用来区分基板区，不是登记过的材料光谱。直射热残差是 `solar_absorptance*(1-cell_efficiency)*packing_factor` 加上 `substrate_solar_absorptance*(1-packing_factor)`。发电不乘太阳吸收率，残差不是功率账瓦特的补数。反照仍用整面太阳吸收率，不拆分。不再把负残差记 0。这一单因素先以方案 A 为初态，只改这一共同值。`array_generation_w` 保持 43.728951 W，`power_margin_w` 保持 13.728951 W，差值都是 0，写入 `unchanged_quantities`。`array_temperature_envelope_low_k` 与 `array_temperature_envelope_high_k` 都从 305.188877 K 变为 311.167843 K，差值 5.978967 K。本体节点两端差值为 0，写入 `unchanged_quantities`。这两端留在对照表。四项地影焦耳差值为 0，写入 `unchanged_quantities`。温度两端的绝对差已经至少 1 K，所以不改用方案 B，也不改高度、LTAN、面积、装填因子、电池效率、帆板太阳吸收率或负载。文献只告知残差写法，不是已接受的科学输入。这些数字是 simulated。这仍不是阶段 F，也不表示 SAT-REQ-007 已经满足。太阳赤纬的另一取值来自 `scheme-solar-declination.json` 的 `assumptions.solar_declination_rad` = 0.4 rad，来源仍是 assumed。默认方案保持 0。这一单因素先以方案 A 为初态，只改这一数值。0.4 rad 不是测量，也不是某一历日，也不引入历元。方案 A 上 `array_generation_w` 从 43.728951 W 变为 42.489233 W，`power_margin_w` 从 13.728951 W 变为 12.489233 W，差值都是 -1.239718 W。`illumination_sunlit_fraction` 保持 1.000000，`eclipse_duration_s` 保持 0.000000 s，差值都是 0，不写入 `unchanged_quantities`。四项地影焦耳差值为 0，写入 `unchanged_quantities`。`body_temperature_envelope_low_k` 从 255.729250 K 变为 256.337661 K，差值 0.608411 K，留在对照表，不写入 `unchanged_quantities`。`body_temperature_envelope_high_k` 从 260.176601 K 变为 265.271286 K，差值 5.094685 K。`array_temperature_envelope_low_k` 与 `array_temperature_envelope_high_k` 都从 305.188877 K 变为 303.002463 K，差值 -2.186414 K。合成的 `bus_load_w` 两侧都是 30 W。这些数字是 simulated。绝对差已经至少 1 W，所以不改用方案 B，也不改高度、LTAN 或姿态。以方案 B 再核时，地影时长从 2062.580341 s 变为 2053.036056 s，`eclipse_load_energy_j` 从 61877.410238 J 变为 61591.081691 J，`eclipse_energy_margin_j` 从 -18677.410238 J 变为 -18391.081691 J。两段负载仍都是 30 W，合成的 `bus_load_w` 仍是 30 W。合成公式不改。这不是精密星历。这仍不是阶段 F，也不表示 SAT-REQ-007 已经满足。地影区间负载的另一取值来自 `scheme-eclipse-load.json` 的 `assumptions.eclipse_load_w` = 60 W。日照区间负载是 `assumptions.sunlit_load_w`。默认方案里这两段都是 30 W，轨道平均 `bus_load_w` 由它们按已发表的 `illumination_sunlit_fraction` 合成，结果仍是 30 W，标记 simulated，不再是独立假定输入。不改这两段时，已有瓦特、温度和焦耳数不变。因为方案 A 在当前圆柱本影里地影时长为 0，地影负载这一单因素以方案 B 为初态，只改地影负载。`eclipse_load_energy_j` 与 `eclipse_energy_margin_j` 因此出现差值。合成之后，这一负载还通过 `bus_load_w` 改变功率裕度和温度包络：`bus_load_w` 从 30 W 变为 40.666254 W，`power_margin_w` 从 -19.225324 W 变为 -29.891577 W，本体节点低值从 205.973620 K 变为 220.639272 K，高值从 275.017099 K 变为 281.625931 K。帆板节点高值差值为 0；帆板节点低值两侧缺失。发电差值为 0。这些焦耳数不加入 `power_margin_w`。散热发射率的另一取值来自 `scheme-radiator-emissivity.json` 的 `radiators[0].ir_emissivity` = 0.5。默认方案保持 0.85。这一单因素以方案 A 为初态，只改这一发射率。它同时用于该散热面的热辐射和地球红外吸收，温度包络是净结果。`body_temperature_envelope_low_k` 从 255.729250 K 变为 271.434816 K，`body_temperature_envelope_high_k` 从 260.176601 K 变为 276.155300 K。帆板节点两端差值为 0。轨道平均发电、`power_margin_w` 和地影焦耳差值为 0，写入 `unchanged_quantities`。散热太阳吸收率的另一取值来自 `scheme-radiator-solar-absorptance.json` 的 `radiators[0].solar_absorptance` = 0.6。默认方案保持 0.2，无量纲，来源仍是 assumed。这一单因素以方案 A 为初态，只改这一吸收率。先试方案 A：天顶面的轨道平均太阳入射不大，但温度高值已经移动，所以不改用方案 B，也不改法向或面积。`body_temperature_envelope_low_k` 保持 255.729250 K，差值 0，写入 `unchanged_quantities`。最冷样本上这块面的太阳入射余弦为 0，吸收率不进入该样本的热流。`body_temperature_envelope_high_k` 从 260.176601 K 变为 270.007808 K，差值 9.831207 K。帆板节点两端差值为 0，也写入 `unchanged_quantities`。这些温度是 simulated。轨道平均发电保持 43.728951 W，`power_margin_w` 保持 13.728951 W，四项地影焦耳差值为 0，一并写入 `unchanged_quantities`。以方案 B 为初态再核一次时，地影时长大于 0，地影焦耳的差值仍是 0，温度高值仍出现差值。这仍是单节点稳态包络。暴露本体面、帆板和散热面的红外发射计入这一包络。没有视角系数，没有多节点热网络，也没有涂覆库。日照负载的另一取值来自 `scheme-sunlit-load.json` 的 60 W。因为方案 A 的日照分数为 1，这一单因素以方案 B 为初态，只改日照负载。`power_margin_w` 从 -19.225324 W 变为 -38.559070 W，合成的 `bus_load_w` 从 30 W 变为 49.333746 W。地影焦耳差值为 0。本体节点低值从 205.973620 K 变为 230.709620 K，高值从 275.017099 K 变为 286.672930 K。帆板节点高值差值为 0；帆板节点低值两侧缺失。这些数字是 simulated。账本、地影焦耳、光照、地影、功率裕度、温度包络和 glTF 仍是 simulated。这不是六自由度，也不是姿态控制，也不是帆板驱动，也不是充电控制器，也不是多圈荷电状态，也不是工作模式库，也不是热有限元。失败的对照或导出不写出半成品。

`sat access` 用方案 B 和 `configs/access/imaging-access-b.json` 发表一次成像访问的采样序列。方案 B 在当前圆柱本影里有地影，远景能看见日照和地影。目标沿轨角 1.85 rad、跨轨角 0.055 rad，万向架限度各 0.1 rad，可成像范围 0.85 rad，机动 12 s，稳住 8 s，视场半角 0.04 rad。这些都是 assumed。本体姿态和相机万向架分开；超出万向架限度的角由本体补足。稳住中点的离底角是 0.789135 rad，万向架沿迹和跨轨都是 -0.100000 rad，本体转角 0.651278 rad，本体 +Z 与视线相差 0.141303 rad。目标太阳高度 -0.279079 rad，结论是几何可达，但目标在地影里，光照差。卫星仍在日照里。样本发电从巡航同 ψ 的 16.719325 W 变为 15.506427 W，样本功率裕度从 -13.280675 W 变为 -14.493573 W，变化都是 -1.212899 W。这些瓦特是 simulated，不是轨道平均账本，也不加入 `power_margin_w`。足迹分辨率缺失，不是已验证的 GSD。地面格网是示意。这不是六自由度，也不是姿态控制。失败时不写出半成品。写进本节不等于议题 [#34](https://github.com/leopold1989/indigit-sat/issues/34) 关闭。

## 工作台

`workbench/` 只呈现上面的对照和 glTF。命名工况在「工况」一节，锚点是 `#case-hottest`、`#case-coldest`、`#case-unpowered`。浏览器不套用因素。单因素夹具在页面上按子系统分成五组：轨道与光照（轨道高度、升交点地方时 LTAN、太阳赤纬）、姿态与指向（姿态模式、帆板指向）、负载与蓄电池（日照负载、地影负载、蓄电池容量、可用比例、充放电效率）、帆板发电（帆板面积、电池效率、装填因子、帆板太阳吸收率）、热控（散热面积、散热发射率、太阳吸收率）。左侧「单因素夹具」用同一分组。成像过境仍是独立的 `#access`。可用比例的锚点是 `#factor-battery_usable_fraction`，分组在「负载与蓄电池」。充放电效率的锚点是 `#factor-battery_charge_discharge_efficiency`，也在这一组，排在可用比例之后。电池效率的锚点是 `#factor-array_cell_efficiency`。装填因子的锚点是 `#factor-array_packing_factor`。帆板太阳吸收率的锚点是 `#factor-array_solar_absorptance`。地影负载的锚点是 `#factor-eclipse_load`。散热发射率的锚点是 `#factor-radiator_emissivity`。太阳吸收率的锚点是 `#factor-radiator_solar_absorptance`。日照负载的锚点是 `#factor-sunlit_load`。太阳赤纬的锚点是 `#factor-solar_declination`。每一份对照分成瓦特账本、地影焦耳与 `eclipse_verdict`、温度包络，以及 `unchanged_quantities`。命令行点名且差值为 0 的量写成不变。进入该目录后：

```bash
npm ci
npm run tsc
npm run eslint
npm run check-fixtures
npm run dev
```

`npm run versions` 应打印 TypeScript 7.0.2 与 ESLint 10.15.0。显示夹具在 `workbench/public/fixtures/`，标记为 simulated 与 unverified，不是测量，也不是验证参考。`prototype/` 仍是交互原型。

工程验证在本地或 Agent 环境执行，不依赖 GitHub Actions。根目录运行 `go test ./...`（Go 1.27.4）。`workbench/` 用 `npm ci` 按锁定文件安装，再执行 `npm run tsc`、`npm run eslint` 和 `npm run check-fixtures`（Node.js 26.13.1 LTS，TypeScript 7.0.2，ESLint 10.15.0）。这些命令跑过只说明工程检查完成。不是科学验收，不表示阶段 F 或 SAT-REQ-007 已经完成。议题 [#19](https://github.com/leopold1989/indigit-sat/issues/19) 为 not_planned，仓库已不再保留 Actions 工作流（见 [#80](https://github.com/leopold1989/indigit-sat/issues/80)）。
