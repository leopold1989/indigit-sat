# 显示夹具

这些文件由 Go 命令行生成，供 `workbench/` 显示。它们是模拟、未验证的显示夹具。

- 不是测量数据。
- 不是验证参考。
- `scientific_status` 为 `unverified`。
- 光照、地影、功率裕度、温度包络、能量/功率账本、地影焦耳收支和 glTF 标记为 `simulated`。
- 几何权威仍是参数化方案，不是 glTF，也不是 Three.js 场景图。

`imaging-access.json` 是 `go run ./cmd/sat access` 的原文。它是一次成像访问的采样，不是轨道平均账本，也不是测量影像。足迹分辨率在文件里是 missing。

`reference-eclipse.txt` 是 `go run ./cmd/sat reference-eclipse` 对方案 A 和方案 B 的原文。它是可选的 Orekit 圆锥本影地影时长记录，标记 simulated，科学状态 unverified。不是测量，不是验证参考，也不是三十个授权因素或三个命名工况。浏览器不重算地影。权威地影时长仍是已发表的圆柱本影。

`launch-constraint.txt` 是 `go run ./cmd/sat launch-constraint` 对两份示例方案的原文。质量、包络和入轨假定来源是 assumed，标记 simulated，科学状态 unverified。不是测量，不是验证参考，也不是三十一个授权因素。浏览器不求解运载，不重算入轨。首屏不读取它。

`coverage.txt` 是 `go run ./cmd/sat coverage` 对方案 A 与方案 B 的原文。目标角来源是 assumed。几何覆盖和太阳高度标记 simulated，科学状态 unverified。重访间隔是 missing。不是测量，不是验证参考，也不是三十一个授权因素。浏览器不求解覆盖，不重算重访。首屏不读取它。

`isl.txt` 是 `go run ./cmd/sat isl --scheme configs/schemes/scheme-a.json --scheme configs/schemes/scheme-b.json` 的原文。ψ 来源是 assumed。历元和地名是 missing。距离 8903637.954640 m，地球遮挡，`geometric_los` 是 occulted，标记 simulated，科学状态 unverified。不是测量，不是验证参考，也不是三十一个授权因素。浏览器不求解视线。首屏不读取它。

`validation-record.txt` 是 `go run ./cmd/sat validation-record --scheme configs/schemes/scheme-a.json --scheme configs/schemes/scheme-b.json` 的原文。模型输出标记 simulated，科学状态 unverified。参考测量、误差和不确定度是 missing。已登记文献仍是 input。不是测量，不是验证参考，也不是第三十一个授权因素。浏览器不计算误差。首屏不读取它。SAT-REQ-007 仍未满足。

`compare-conductance-network.txt` 是 `go run ./cmd/sat compare --a configs/schemes/scheme-conductance-paths.json --b configs/schemes/scheme-conductance-network.json` 的原文。它只比较已授权节点上的一条新导热。标记 simulated，科学状态 unverified。不是测量，不是验证参考，也不是第三十一个授权因素。浏览器不解这个网络。首屏不读取它。

`batch-compare.json` 是 `go run ./cmd/sat batch-compare --scheme configs/schemes/scheme-a.json --scheme configs/schemes/scheme-b.json --scheme configs/schemes/scheme-6u-dd.json --scheme configs/schemes/scheme-6u-am.json --format json` 的原文。四套冻结预设按这一固定顺序输出。数值只抄各方案 `Run` 已经发表的量。方案 B 与 6U 上午轨的帆板温度低值保持 missing。标记 simulated，科学状态 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。不是测量，不是验证参考，也不是第三十一个授权因素。浏览器不重算，不排名。首屏不读取它。打开 `#compare` 才读。

`sweep-altitude.json` 是方案 A 沿 `altitude_m` 从 450000 到 650000、步长 25000 的 `sat sweep --format json` 原文，共 9 点。`sweep-ltan.json` 是方案 A 沿 `ltan_hours` 从 6 到 12、步长 1 的原文，共 7 点。数值只抄各点 `Run` 已经发表的量。缺值保持 missing。标记 simulated，科学状态 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。不是测量，不是验证参考，也不是第三十一个授权因素。浏览器不重算，不排名。首屏不读取它们。打开 `#compare` 才读。

`sweep-grid-altitude-ltan.json` 是方案 A 在 `altitude_m` 从 500000 到 600000、5 步，与 `ltan_hours` 从 6 到 12、5 步上的 `sat sweep-grid --format json` 原文，共 25 点。数值只抄各点 `Run` 已经发表的量。缺值保持 missing。标记 simulated，科学状态 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。不是测量，不是验证参考，也不是第三十一个授权因素。浏览器不重算，不排名。首屏不读取它。打开 `#compare` 才读。

`case-hottest.txt`、`case-coldest.txt` 与 `case-unpowered.txt` 是 `go run ./cmd/sat apply-case` 的原文。工作台在 `#case-hottest`、`#case-coldest`、`#case-unpowered` 之间切换。浏览器不套用因素，不重算温度包络。`difference_class` 是 `named_case`。

`compare.txt` 是 `go run ./cmd/sat compare` 的原文。`compare-altitude.txt`、`compare-ltan.txt`、`compare-attitude.txt`、`compare-array-pointing.txt`、`compare-battery.txt`、`compare-battery-usable-fraction.txt`、`compare-battery-charge-discharge-efficiency.txt`、`compare-radiator.txt`、`compare-array-area.txt`、`compare-array-cell-efficiency.txt`、`compare-array-efficiency-temperature-coeff.txt`、`compare-array-packing-factor.txt`、`compare-iam.txt`、`compare-eol.txt`、`compare-line-loss.txt`、`compare-design-margin.txt`、`compare-array-solar-absorptance.txt`、`compare-array-substrate-solar-absorptance.txt`、`compare-eclipse-load.txt`、`compare-radiator-emissivity.txt`、`compare-radiator-solar-absorptance.txt`、`compare-albedo.txt`、`compare-earth-ir.txt`、`compare-sunlit-load.txt`、`compare-solar-declination.txt`、`compare-array-ir-emissivity.txt`、`compare-body-solar-absorptance.txt`、`compare-body-ir-emissivity.txt`、`compare-body-radiator-conductance.txt` 与 `compare-array-body-conductance.txt` 是 `compare-factor` 的原文。工作台按子系统把三十个按钮分成轨道与光照、姿态与指向、负载与蓄电池、帆板发电和热控，在这三十份单因素文本之间切换，并把每一份分成瓦特账本、地影能量（焦耳，契约名 eclipse_joule）与 `eclipse_verdict`、温度包络和 `unchanged_quantities`。可用比例的锚点是 `#factor-battery_usable_fraction`，分组在「负载与蓄电池」。充放电效率的锚点是 `#factor-battery_charge_discharge_efficiency`，也在这一组，排在可用比例之后。电池效率的锚点是 `#factor-array_cell_efficiency`。效率温度系数的锚点是 `#factor-array_efficiency_temperature_coeff`，分组在「帆板发电」，排在电池效率之后。浏览器不把这一系数乘进发电。装填因子的锚点是 `#factor-array_packing_factor`。入射角修正的锚点是 `#factor-iam`，分组在「帆板发电」，排在装填因子之后。浏览器不把入射角修正乘进发电，也不重算发电或温度。寿命末期退化的锚点是 `#factor-eol`，分组在「帆板发电」，排在入射角修正之后。浏览器不把寿命末期退化乘进发电，也不重算发电或温度。线损的锚点是 `#factor-line_loss`，分组在「帆板发电」，排在寿命末期退化之后。浏览器不把线损乘进发电。帆板太阳吸收率的锚点是 `#factor-array_solar_absorptance`，分组在「帆板发电」。基板太阳吸收率的锚点是 `#factor-array_substrate_solar_absorptance`，也在这一组，排在帆板太阳吸收率之后。散热发射率的锚点是 `#factor-radiator_emissivity`。太阳吸收率的锚点是 `#factor-radiator_solar_absorptance`。地球反照率的锚点是 `#factor-albedo`，分组在「热控」。地球红外的锚点是 `#factor-earth_ir`，分组在「热控」。帆板红外发射率的锚点是 `#factor-array_ir_emissivity`，本体红外发射率的锚点是 `#factor-body_ir_emissivity`，本体太阳吸收率的锚点是 `#factor-body_solar_absorptance`，都在「热控」。浏览器不把这三项光学写进热账。本体到散热面导热的锚点是 `#factor-body_radiator_conductance`，在「热控」。浏览器不把这一导热写进温度。帆板到本体导热的锚点是 `#factor-array_body_conductance`，在「热控」末尾。浏览器不把这一导热写进温度。日照负载的锚点是 `#factor-sunlit_load`。太阳赤纬的锚点是 `#factor-solar_declination`。`compare.json` 是这些原文加上两份方案 JSON 的结构化副本，供构建和测试对照。浏览器首屏不读取它，而读取 `compare.txt`、`scheme-a.json`、`scheme-b.json`、两份 export 原文和 `imaging-access.json`；因素、工况、地影参考、发射约束和覆盖与重访按打开的锚点再读。浏览器不根据它重算，不把账本端口加总，不把地影焦耳加进功率裕度，不把容量乘可用比例，不把可用比例乘进可用能量，不把充放电效率乘进可用能量，不把宽度乘高度，不把地影负载乘地影时长，不把日照负载与地影负载合成轨道平均负载，也不把电池效率乘进发电，也不把装填因子乘进发电，也不把入射角修正乘进发电，也不把帆板太阳吸收率写进热残差，也不把发射率写进热辐射，也不把太阳吸收率写进太阳直射或反照吸收，也不把地球反照率写进包络反照吸收，也不把假定地球红外通量写进包络地球红外吸收，也不把赤纬写进 β。命令行点名的不变的量在界面上写成不变。`scheme-a.gltf` 与 `scheme-b.gltf` 是 `export-gltf` 写出的网格。姿态模式、帆板指向、蓄电池容量、地影负载、日照负载、红外发射率和太阳吸收率不写入网格顶点。散热面宽度和帆板宽度会改变参数化面板；已发布的显示网格仍是方案 A 和方案 B。
