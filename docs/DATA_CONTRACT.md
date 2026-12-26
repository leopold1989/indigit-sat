# 数据和证据合同

第一切片的单位、坐标与时间按本文冻结，对应 SAT-REQ-001。合同记录这一切片实际接受的单位词、本体坐标和时间表达，以及命令行已经在算的那些量用什么单位。它是工程合同。它不是科学验证，也不给出精度门。已登记文献仍只是输入，不把 assumed 改写成 measured、calibrated 或 official_spec。

公开卫星记录由独立的 [GP 读取合同](PUBLIC_SATELLITES.md) 约束。按源单位保留单历元平均根数及源字节身份。UTC、TEME 仅标识目录数据，不进入方案时间、坐标转换或能量账。

输入必须记录：数据项、来源类型、原始文献或下载页、许可、版本、原始哈希、原始单位、SI 单位、转换说明、参考系或作用点、适用域、校准/验证角色、不确定度、自动检查结果、异常原因及可用范围。缺值记录为缺失。本切片不在入口做单位换算：单位词与下表不一致就拒绝。

| 数据依赖 | 主要输入 | 所需验证 | 当前 |
|---|---|---|---|
| 全局基础 | 单位、参考系、时标、配置身份 | 转换和源身份检查 | 第一切片的单位、坐标与时间见下文。精度与文献核对仍未做 |
| 机械定义 | 质量、质心、惯量、构型 | 数据来源、物理一致性 | 缺失 |
| 环境输入 | 经批准的文献/公共数据 | 时间与参考系一致性 | 缺失。本切片不读这些文献来填方案 |
| 电源系统 | 功耗、储能、损耗数据 | 台架独立对照 | 缺失 |
| 热系统 | 材料热物性、边界与实测温度 | 独立温度/能量对照 | 缺失 |
| 整体联合 | 同一工况、各组件数据和参考测量 | 守恒、步长细化、独立实测 | 尚未验证 |

状态枚举建议：missing、format_pass、physical_consistency_pass、reference_agreement_pass、unverified。单项状态依具体证据更新，缺乏独立参考时不晋升为科学验证。第一切片的方案科学状态只能是 unverified。

大文件记录原始下载页、数据包 SHA256、提取脚本版本与产物身份。配置及 manifest 的冻结身份定义待评审。模版见 docs/REFERENCES.md 和 docs/evidence/README.md。

## 第一切片合同（SAT-REQ-001）

范围只到太阳同步轨道小卫星能量–轨道–热权衡这一切片已经在用的量，加上冻结的姿态模式词、帆板指向词、蓄电池能量容量和一次地影可用比例，以及只写入地影焦耳账的地影区间负载。姿态控制律、帆板驱动机构、充电控制器、六自由度积分、CCSDS 交换、精密星历、绝对时间尺度和星历参考系不在本切片。写进本节不等于议题关闭，也不等于 SAT-REQ-007 完成。

### 单位

内部计算使用 SI。方案文件里的单位词必须已经是下表这一列，入口不换算。

| 单位词 | 量 | 说明 |
|---|---|---|
| m | 轨道高度、地球半径、本体尺寸、帆板与散热面的宽、高、厚和中心，以及发射包络的三条边 | 米。`km` 拒绝。包络不是体积，也不做整流罩适配 |
| kg | 发射约束里的质量 | 千克。只用于已发表的 `launch.mass_kg`。入口不换算。机械质量、质心和惯量仍缺失 |
| s | 轨道周期、每轨地影时长、`sun_sync_period_s` | 秒 |
| h | 升交点地方时 LTAN | 小时，取值 [0, 24)。这是本切片为地方时接受的单位词。估算把小时写成角度 (LTAN − 12) × π/12 |
| rad | 太阳赤纬、倾角、β、地影半角、从轨道正午量起的 ψ | 弧度 |
| m3/s2 | 引力参数 | |
| W/m2 | 太阳常数、地球红外 | |
| W | 发电、负载、功率裕度 | 轨道平均功率。地影焦耳不进入这一合计 |
| W/K | 可选本体到散热面导热 | 来源 assumed。0 表示散热面仍留在本体节点。范围 [0, 20] |
| J | 蓄电池能量容量、地影区间能量 | 焦耳。只用于冻结容量和账本旁的地影收支 |
| K | 温度包络 | |
| 1 | J2、反照率、日照分数、地影分数、吸收率、发射率、效率、填充因子 | 无量纲 |

示例方案里的地球半径、引力参数、J2、太阳同步周期、太阳常数、赤纬、反照率、地球红外和负载，来源保持 `assumed`。合同冻结的是单位和参考系，不用 docs/references 里的数值替换这些假设，也不把它们标成 `official_spec`。

温度估算内部使用 `internal/models/thermal/thermal.go` 里写出的系数。该系数不是方案输入。算出来的温度仍然是 simulated。

### 坐标

本体坐标由 `assumptions.attitude` 标明，本切片只接受 `nadir_body_axes`。三个分量按 X、Y、Z 存储。`internal/math` 的叉乘是右手叉乘。本切片不把这套轴称作某一个已经验收的航天器标准参考系。

- +X 沿迹，来源是假定。
- +Y 轨道法向，来源是假定。
- +Z 天底，来源是假定。
- 原点在本体长方体的几何中心。长度单位 m。
- 面名 `+X`、`-X`、`+Y`、`-Y`、`+Z`、`-Z` 是该长方体的外法向，不在文件里另写一套法向。
- 帆板和散热面的 `normal_body` 必须已经是单位向量，本切片不另行归一化。`center_body_m` 是该面中心，单位 m。
- 这是假定的对地指向，不是姿态控制输出，也不是六自由度状态。

轨道几何只服务这个估算，不是星历参考系：

- 圆轨道，球地球。半长轴 a 等于方案里的地球半径加轨道高度，二者单位都是 m，来源保持方案所写。
- 倾角由 `internal/models/environment/estimate.go` 里的 J2 太阳同步式计算。该式给出的倾角标记为 simulated。式子是 cos i = −(2/3) × ω / (n J2 (R/a)²)，其中 ω = 2π / `sun_sync_period_s`，n = √(μ / a³)。这里只记录估算在算什么，不是已核对的倾角。
- 不计算 GCRF、ITRF、TEME 或地固坐标。已登记的参考系文献不进入方案数值。

太阳方向写在本体坐标里，供光照和热估算使用，标记为 simulated：

- ψ 从轨道正午量起，单位 rad，范围 (−π, π]。
- 方向为 (cos β sin ψ, sin β, −cos β cos ψ)。
- β = 0 且 ψ = 0 时，方向是 (0, 0, −1)，也就是假定天顶。

### 姿态模式

`assumptions.attitude` 仍只接受 `nadir_body_axes`。它标明假定的本体坐标，不是姿态模式。

`assumptions.attitude_mode` 是冻结的姿态模式。字段是 `mode`、`source` 和 `note`。`source` 用来源类别。示例方案写 `assumed`。`note` 不能为空。这不是姿态控制输出，也不是六自由度状态。没有角速度，没有控制力矩，没有积分，没有历元。每个 ψ 使用同一个旋转。表面中心不平移。

| `mode` | 运动学 |
|---|---|
| `nadir_pointing` | 本体轴与假定的 `nadir_body_axes` 重合。表面法向按方案所写进入光照和热估算。示例方案的默认值 |
| `velocity_roll_to_zenith` | 把本体向量 (x, y, z) 写成假定 `nadir_body_axes` 里的 (x, z, −y)。这是绕沿迹 +X 的固定右手旋转 −π/2，本体 +Y 因此指向假定天顶 |

发电的余弦和热估算的太阳余弦、天底分量都使用上表写好的法向。地影半角、日照分数和每轨地影时长不使用这个旋转，因为它们只由圆轨道几何决定。glTF 仍导出未旋转的本体坐标网格。`velocity_roll_to_zenith` 会改变示例方案里朝向 ±Y 的帆板入射，从而改变轨道平均发电和功率裕度。温度包络使用同一组法向，所以也可以跟着变。这些输出仍是 simulated。

单因素对照的授权参数包括这个模式词。`compare-factor --factor attitude` 保持初态，只把 `assumptions.attitude_mode.mode` 换成另一份方案的模式词。本体坐标和来源类别必须相同。模式词相同则拒绝。说明文字不参与单因素分类。

### 帆板指向

`assumptions.array_pointing` 是冻结的帆板指向。字段是 `mode`、`source` 和 `note`。`source` 用来源类别。示例方案写 `assumed`。`note` 不能为空。这不是帆板驱动机构，也不是姿态控制输出，也不是六自由度状态。没有角速度，没有作动力矩，没有积分，没有历元。表面中心不平移。glTF 仍导出本体坐标网格，顶点法向仍是方案里存储的法向。

指向作用在姿态模式已经把存储法向写进假定 `nadir_body_axes` 之后。它只选择发电表面的入射法向。本体面和散热面保持姿态模式写出的法向。

| `mode` | 运动学 |
|---|---|
| `body_fixed` | 发电表面继续使用姿态模式写进假定 `nadir_body_axes` 的存储法向。示例方案的默认值。这是本切片原先的本体固定帆板 |
| `sun_facing` | 每个 ψ 样本，把每个发电表面的法向换成当时的太阳方向。太阳方向已经写在假定的 `nadir_body_axes` 里，为 (cos β sin ψ, sin β, −cos β cos ψ)。日照样本上的入射余弦因此是 1。两翼各自指向同一个太阳方向，不是共用铰链。地影样本的发电仍是 0 |

发电的余弦使用上表选出的法向。热估算里，发电表面的太阳余弦和天底分量也使用同一条法向，包括地影样本，所以温度包络可以跟着变。光照、地影半角、日照分数和每轨地影时长不使用这个指向，因为它们只由圆轨道几何决定。

适用域在圆轨道太阳同步近似、无历元和假定的 `nadir_body_axes` 之外，再写明：这是规定的指向词，不是机构模型；`body_fixed` 保持存储法向；`sun_facing` 在每个 ψ 用太阳方向替换发电法向；两翼独立、无共用铰链；无驱动积分、无角速度、无作动力矩；表面中心不移动；本体面和散热面不改指向；网格仍用存储法向。

单因素对照的授权参数包括这个模式词。`compare-factor --factor array_pointing` 保持初态，只把 `assumptions.array_pointing.mode` 换成另一份方案的模式词。本体坐标、姿态模式词和来源类别必须相同。模式词相同则拒绝。说明文字不参与单因素分类。

### 蓄电池

`assumptions.battery` 是冻结的蓄电池能量。字段是 `energy_capacity_j`、`usable_fraction`、`charge_discharge_efficiency` 和 `note`。容量是带单位和来源的量，单位词只能是 `J`，值大于或等于 0。可用比例和充放电效率的单位词都是 `1`，值都在 (0, 1]。`source` 用来源类别。示例方案写 `assumed`。充放电效率的默认值是 1。`note` 不能为空。说明文字不参与单因素分类。

这不是充电控制器。可用比例只是假定的一次地影可取出份额。充放电效率是另一个假定字段。现有单圈地影账只有可用能量这一处可以乘入效率：地影发电在当前模型里是 0 J，也没有日照充电能量项，所以充电与放电合成一个因素，不分成两个授权路径。它不是温度降额，不是佩克特定律，也不是健康状态。没有多轨荷电状态，没有电池 I-V 库。

地影区间用的是已经发表的几何地影时长 `eclipse_duration_s`，等于地影分数乘轨道周期，单位 s。它不是整轨周期。负载抽取等于 `assumptions.eclipse_load_w` 乘这一时长，单位 J，不使用日照负载。默认方案里日照负载与地影负载都是 30 W，合成后的轨道平均 `bus_load_w` 仍是 30 W，所以不改这两段时地影焦耳与原先一致。地影发电等于发表用 360 个 ψ 样本里、地影样本功率的平均乘同一时长。当前发电模型在地影样本上贡献 0 W，所以地影发电能量是 0 J。几何地影里没有样本时，模型仍然没有地影内发电项，能量也记 0 J。可用能量等于容量乘可用比例再乘充放电效率。默认效率是 1，所以不改这一项时，已有焦耳数与原先一致。余量等于可用能量加地影发电再减负载抽取。余量大于或等于 0 时结论词是 `carries`，小于 0 时是 `deficit`。

这些焦耳项的角色是 `eclipse_joule`，符号是 `not_in_power_total`，标记 simulated。它们写在瓦特账本旁边，不加入 `power_margin_w`。轨道平均功率仍然不按整轨再写成焦耳。

单因素对照的授权参数包括容量数值和可用比例。`compare-factor --factor battery_capacity` 保持初态，只把 `assumptions.battery.energy_capacity_j.value` 换成另一份方案的容量。单位、来源类别和可用比例必须相同。容量相同则拒绝。示例初态是方案 B：方案 A 在当前圆柱本影里地影时长为 0，容量变化不会改变 `carries`；方案 B 有地影。另一容量来自 `scheme-battery`。

`compare-factor --factor battery_usable_fraction` 遵守 SAT-REQ-005：保持初态，只把 `assumptions.battery.usable_fraction.value` 换成另一份方案的数值。单位和来源类别必须相同，能量容量的数值、单位和来源必须相同。数值相同则拒绝。`changed_inputs` 只有这一条路径。可用比例已经进入可用能量，不进入瓦特账，也不进入温度包络。先以方案 A 为初态试过：发电、功率裕度和温度两端的绝对差是 0，不到 1 W 或 1 K，所以发表用方案 B，不改高度、LTAN、容量或两段负载。另一取值来自 `scheme-battery-usable-fraction` 的 0.5，来源仍是 assumed。方案 B 上 `battery_usable_energy_j` 从 43200.000000 J 变为 27000.000000 J，`eclipse_energy_margin_j` 从 -18677.410238 J 变为 -34877.410238 J，差值都是 -16200.000000 J。`eclipse_load_energy_j` 保持 61877.410238 J，`eclipse_generation_energy_j` 保持 0.000000 J。`array_generation_w` 保持 10.774676 W，`power_margin_w` 保持 -19.225324 W。本体节点低值保持 205.973620 K，高值保持 275.017099 K；帆板节点低值缺失，高值保持 239.983356 K。这六项差值为 0，写入 `unchanged_quantities`。日照分数、地影时长、轨道高度和合成的 `bus_load_w` 即使差值为 0 也不写入 `unchanged_quantities`。两侧结论都是 deficit。这些数字是 simulated。绝对差至少 1 J 才发表。这不是充放电效率，也不是电池 I-V 库，也不是多圈荷电状态。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

议题 [#54](https://github.com/leopold1989/indigit-sat/issues/54) 的授权参数是假定充放电效率的数值。路径是 `assumptions.battery.charge_discharge_efficiency.value`。`compare-factor --factor battery_charge_discharge_efficiency` 遵守 SAT-REQ-005：保持初态，只把这个数值换成另一份方案的数值。单位和来源类别必须相同，能量容量和可用比例的数值、单位和来源必须相同。数值相同则拒绝。`changed_inputs` 只有这一条路径。现有单圈地影账在加入这一字段之前没有效率项，可用能量等于容量乘可用比例，等价于效率 1。地影发电恒为 0 J，账上也没有日照充电能量项，所以充电与放电不能分别进入两个已有项。这一效率只乘进可用能量：`battery_usable_energy_j = energy_capacity_j × usable_fraction × charge_discharge_efficiency`。它不进入瓦特账，也不进入温度包络，所以不用 1 W 或 1 K 当作发表门槛。绝对差至少 1 J 才发表，对象是可用能量和地影能量余量。先以方案 A 为初态：圆柱本影里地影时长是 0，但可用能量不乘地影时长，焦耳差已经可读，所以不改用方案 B，也不改高度、LTAN、容量、可用比例或两段负载。另一取值来自 `scheme-battery-charge-discharge-efficiency` 的 0.8，来源仍是 assumed。方案 A 上 `battery_usable_energy_j` 从 43200.000000 J 变为 34560.000000 J，`eclipse_energy_margin_j` 从 43200.000000 J 变为 34560.000000 J，差值都是 -8640.000000 J。`eclipse_load_energy_j` 与 `eclipse_generation_energy_j` 两侧都是 0.000000 J。`array_generation_w` 保持 43.728951 W，`power_margin_w` 保持 13.728951 W。本体节点低值保持 255.729250 K，高值保持 260.176601 K，帆板节点两端保持 305.188877 K。这六项差值为 0，写入 `unchanged_quantities`。日照分数、地影时长、轨道高度和合成的 `bus_load_w` 即使差值为 0 也不写入 `unchanged_quantities`。两侧结论都是 carries。这些数字是 simulated。这不是电池 I-V 库，也不是多圈荷电状态，也不是峰值负载时段。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。李朋等 2024 与 NASA 电源讲义只用来核对单圈能量平衡该把效率放进哪一项，不作为已验收输入。

### 日照负载与轨道平均母线负载

`assumptions.sunlit_load_w` 是日照区间负载。字段是 `value`、`unit`、`source` 和 `note`。单位词只能是 `W`，值大于或等于 0。`source` 用来源类别。示例方案写 `assumed`。`note` 不能为空。说明文字不参与单因素分类。

轨道平均 `bus_load_w` 不再是方案里的第三个假定输入。它是派生量，标记 simulated：

`bus_load_w = sunlit_load_w × illumination_sunlit_fraction + eclipse_load_w × (1 - illumination_sunlit_fraction)`

`illumination_sunlit_fraction` 用已经发表的圆轨道圆柱本影几何，不另建照度模型。功率裕度是轨道平均发电减去这个合成负载。温度包络的电热残差也使用它。日照负载和地影负载都不是瓦特端口；它们只通过合成后的 `bus_load_w` 进入瓦特账。地影焦耳仍只使用 `eclipse_load_w`，不使用日照负载。

默认方案，包括方案 A、方案 B，以及不改这两段负载的因素对照方案，把两段都设成 30 W。合成后的 `bus_load_w` 仍是 30 W。因此这些对照的分类，以及瓦特、温度和焦耳数，与合成之前一致。新增字段会改变方案冻结身份和源 SHA-256。这是允许的。

方案 JSON 若仍写 `assumptions.bus_load_w`，只把它当作与合成结果一致的记录。单位必须是 `W`，来源必须是 `simulated`。数值与合成结果不一致则拒绝，不发表结果。默认方案不写这个字段。

这不是工作模式库，也不是负载调度器。没有充电控制器，也没有多圈荷电状态。

议题 [#36](https://github.com/leopold1989/indigit-sat/issues/36) 的授权参数是日照负载的数值。路径是 `assumptions.sunlit_load_w.value`。`compare-factor --factor sunlit_load` 遵守 SAT-REQ-005：保持初态，只把这个数值换成另一份方案的数值。单位和来源类别必须相同。数值相同则拒绝。`changed_inputs` 只有这一条路径。

示例初态是方案 B。方案 A 在当前圆柱本影里地影时长为 0、日照分数为 1，两段负载的拆分看不出来，所以不用它做这一单因素的初态。另一取值来自 `scheme-sunlit-load`：30 W 改为 60 W，来源仍是 assumed。`power_margin_w` 从 -19.225324 W 变为 -38.559070 W，绝对差 19.333746 W。合成的 `bus_load_w` 从 30 W 变为 49.333746 W。`array_generation_w` 保持 10.774676 W。`eclipse_load_energy_j` 保持 61877.410238 J，`eclipse_energy_margin_j` 保持 -18677.410238 J，差值为 0，写入 `unchanged_quantities`。电热残差使用合成后的平均负载，温度包络因此移动：`body_temperature_envelope_low_k` 从 205.973620 K 变为 230.709620 K，差值 24.736001 K，`body_temperature_envelope_high_k` 从 275.017099 K 变为 286.672930 K，差值 11.655830 K。帆板节点高值差值为 0，写入 `unchanged_quantities`；帆板节点低值两侧缺失，留在对照表里。绝对差至少 1 W 才发表这一单因素。没有被点名且差值为 0 的量不改写成不变。这些数字是 simulated。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

### 地影负载

`assumptions.eclipse_load_w` 是地影区间负载。字段是 `value`、`unit`、`source` 和 `note`。单位词只能是 `W`，值大于或等于 0。`source` 用来源类别。示例方案写 `assumed`。`note` 不能为空。说明文字不参与单因素分类。

地影焦耳抽取只使用它，不使用日照负载。它不是瓦特端口。轨道平均 `bus_load_w` 由它与日照负载合成，所以只改它也会通过合成负载改变 `power_margin_w`，并可能改变温度包络。这是议题 [#36](https://github.com/leopold1989/indigit-sat/issues/36) 之后的预期行为。

默认方案把 `eclipse_load_w` 与 `sunlit_load_w` 都设成 30 W。因此不改这两段时，合成负载仍是 30 W，地影焦耳与原先用 30 W 乘地影时长的结果一致，已有对照的分类也不变。

这不是充电控制器，也不是多圈荷电状态。没有把荷电状态带到下一圈。

议题 [#31](https://github.com/leopold1989/indigit-sat/issues/31) 的授权参数是这一负载的数值。路径是 `assumptions.eclipse_load_w.value`。`compare-factor --factor eclipse_load` 遵守 SAT-REQ-005：保持初态，只把这个数值换成另一份方案的数值。单位和来源类别必须相同。数值相同则拒绝。`changed_inputs` 只有这一条路径。

示例初态是方案 B。方案 A 在当前圆柱本影里地影时长为 0，负载变化不会改变地影焦耳，所以不用它做这一单因素的初态。另一取值来自 `scheme-eclipse-load`：30 W 改为 60 W。`eclipse_load_energy_j` 从 61877.410238 J 变为 123754.820476 J，`eclipse_energy_margin_j` 从 -18677.410238 J 变为 -80554.820476 J。绝对差至少 1 J 才发表这一单因素。发电不随这一负载改变，`array_generation_w` 保持 10.774676 W。合成后的 `bus_load_w` 从 30 W 变为 40.666254 W，`power_margin_w` 从 -19.225324 W 变为 -29.891577 W。温度包络也移动：本体节点低值从 205.973620 K 变为 220.639272 K，差值 14.665652 K，高值从 275.017099 K 变为 281.625931 K，差值 6.608832 K。帆板节点高值差值为 0，写入 `unchanged_quantities`；帆板节点低值两侧缺失。这些有差值的瓦特和温度留在对照表里。差值为 0 的发电、地影发电和可用能量写入 `unchanged_quantities`。这些数字是 simulated。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

### 本体与帆板红外发射

议题 [#58](https://github.com/leopold1989/indigit-sat/issues/58) 把本体面和帆板的红外发射计入已经存在的单节点稳态包络。散热面的 εAσT⁴ 仍在。暴露本体面和帆板使用同一节点温度，面积仍是各自已经用于吸收的平面。遮挡本体面不吸收也不发射。帆板不另造背面发射率，发射也不乘视角系数。当时这不是两节点。文献只告知外表面发射写法，不是已接受的科学输入。

议题 [#59](https://github.com/leopold1989/indigit-sat/issues/59) 把同一套面积拆成两个稳态节点。账本温度是 `body_temperature_envelope_low_k`、`body_temperature_envelope_high_k`、`array_temperature_envelope_low_k`、`array_temperature_envelope_high_k`。所有者分别是 `body_node` 和 `array_node`。符号仍是 `not_in_power_total`。两个节点不交换热量。合成的 `bus_load_w` 只进入本体节点。缺一端保持缺失，不写成 0 K。这不是多节点热网络，也不是飞行预测。输出标记 simulated，科学状态 unverified。写进本节不等于议题关闭，也不开始阶段 F。

`array_ir_emissivity` 只改各翼共同的 `ir_emissivity`。默认 0.85，范围 [0, 1]，来源 assumed。示例 `scheme-array-ir-emissivity` 改为 0.5。命令是 `go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-ir-emissivity.json --factor array_ir_emissivity`。`array_temperature_envelope_low_k` 从 305.188877 K 变为 348.482466 K，差值 43.293589 K；`array_temperature_envelope_high_k` 从 305.188877 K 变为 348.482466 K，差值 43.293589 K。本体节点两端差值为 0，写入 `unchanged_quantities`。两端都至少 1 K。发电、功率裕度和四项地影焦耳差值为 0，写入 `unchanged_quantities`。它不进入发电。

`body_ir_emissivity` 只改六个本体面共同的 `ir_emissivity`。默认 0.8，示例改为 0.5。`body_temperature_envelope_low_k` 从 255.729250 K 变为 267.719128 K，差值 11.989878 K；`body_temperature_envelope_high_k` 从 260.176601 K 变为 272.454581 K，差值 12.277980 K。帆板节点两端差值为 0，写入 `unchanged_quantities`。

`body_solar_absorptance` 只改六个本体面共同的 `solar_absorptance`。默认 0.5，示例改为 0.2。它只缩放暴露面的太阳直射和反照。遮挡面的数值一起改变，但不进入热账。`body_temperature_envelope_low_k` 从 255.729250 K 变为 229.840708 K，差值 -25.888541 K；`body_temperature_envelope_high_k` 从 260.176601 K 变为 236.561801 K，差值 -23.614799 K。帆板节点两端差值为 0，写入 `unchanged_quantities`。

地球红外发表对照在拆成两个节点之后回到 100 W/m2，因为方案 A 本体节点两端绝对差都至少 1 K。10 W/m2 只是上一版单节点包络上的权宜取值。命名工况里的 100 W/m2 与 300 W/m2 不改。这些数字是 simulated。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

### 散热面面积

每块散热面和帆板的平面面积是 `width_m` 乘 `height_m`，单位 m²。厚度不进入这个面积。带厚度的网格表面积不是这个面积，也不是几何权威。

议题 [#25](https://github.com/leopold1989/indigit-sat/issues/25) 的授权几何尺寸是第一块散热面的 `radiators[0].width_m`，单位 m。`compare-factor --factor radiator_area` 遵守 SAT-REQ-005：保持初态，只把这个宽度换成另一份方案的宽度。高度、厚度、法向、中心、太阳吸收率、红外发射率、长度单位、来源类别，以及其余散热面，必须相同。宽度相同则拒绝。高度不同则拒绝，因为那样就不是只改决定面积的那一个尺寸。说明文字不参与单因素分类。

示例初态是方案 A。另一宽度来自 `scheme-radiator`：`width_m` 从 0.5 m 改为 1 m，`height_m` 保持 0.4 m，所以这块散热面的面积从 0.2 m² 变为 0.4 m²。示例来源类别是 assumed。

温度是两个稳态节点，单位 K。每个节点向外辐射是该节点自己的红外发射率乘平面面积，再乘该节点温度的 σT⁴。遮挡本体面不吸收，也不发射。帆板只用已经用于吸收的那一个平面，不另造背面发射率。同一平面面积也用于这块散热面自己的太阳、反照和地球红外吸收，所以吸收热流不是另用一个固定值。示例散热面法向是假定天顶，天底分量为 0，因此它自己的反照和地球红外吸收为 0；太阳吸收仍随面积变化。两个节点不交换热量，没有视角系数，没有相互遮挡，不是热有限元，也不是多层隔热网络。文献里的外表面发射写法只告知这一步，不是已接受的科学输入。

帆板发电不使用散热面积。因此 `array_generation_w`、辅助输出里的 `generated_power_w`、`power_margin_w` 和地影焦耳项不随这一宽度改变。命令行用 `unchanged_quantities` 列出这些量，并写明差值为 0，不是变化。温度包络的差值另行打印。这些输出仍是 simulated。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

适用域在圆轨道太阳同步近似、无历元和假定的 `nadir_body_axes` 之外，再写明：默认路径是两个稳态节点、节点之间不交换热量、无有限元、默认路径不是多节点热网络、暴露本体面和散热面计入本体节点、帆板计入帆板节点、遮挡面不计入、帆板不另造背面发射率、平面面积是 `width_m` 乘 `height_m`、授权尺寸是第一块散热面的宽度且高度保持不变、这块面的吸收使用同一面积、发电不使用散热面积、无视角系数、无相互遮挡。可选本体到散热面导热为正时，散热面另成一个节点，见下文；这一散热面积因素不改那一项。

### 散热面红外发射率

第一块散热面的 `ir_emissivity` 无量纲，范围是 (0, 1]。示例方案写 `assumed`。默认方案，包括方案 A 和方案 B，保持 0.85。不改这一项时，已有对照的分类以及温度、瓦特和焦耳数与原先一致。

议题 [#33](https://github.com/leopold1989/indigit-sat/issues/33) 的授权光谱属性是 `radiators[0].ir_emissivity`。`compare-factor --factor radiator_emissivity` 遵守 SAT-REQ-005：保持初态，只把这个发射率换成另一份方案的发射率。太阳吸收率、宽度、高度、厚度、法向、中心、长度单位、来源类别，以及其余散热面，必须相同。发射率相同则拒绝。说明文字不参与单因素分类。`changed_inputs` 只有这一条路径。

这一发射率同时用于该散热面的热辐射（εAσT⁴）和它自己的地球红外吸收。地球红外吸收还乘该面朝向天底的分量。分量为 0 时，这块面自己的地球红外吸收不随发射率改变。温度包络打印的是这两项一起算出的净结果。没有视角系数，没有多节点热网络，也没有涂覆库。

示例初态是方案 A。另一取值来自 `scheme-radiator-emissivity`：`ir_emissivity` 从 0.85 改为 0.5，来源仍是 assumed。示例散热面法向是假定天顶，天底分量为 0，所以这块面自己的地球红外吸收仍是 0；净温度变化来自热辐射项。`body_temperature_envelope_low_k` 从 255.729250 K 变为 271.434816 K，差值 15.705566 K。`body_temperature_envelope_high_k` 从 260.176601 K 变为 276.155300 K，差值 15.978700 K。帆板节点两端差值为 0，写入 `unchanged_quantities`。绝对差至少 1 K 才发表这一单因素。这些温度仍是 simulated。

帆板发电不使用这一发射率。因此 `array_generation_w`、辅助输出里的 `generated_power_w`、`power_margin_w` 和地影焦耳项不随它改变。命令行用 `unchanged_quantities` 列出这些量，并写明差值为 0，不是变化。若其中某一项有差值，它留在对照表里，不写入 `unchanged_quantities`。方案 A 在当前圆柱本影里地影时长为 0，地影焦耳两侧都是 0 J。以方案 B 为初态再核一次时，地影时长大于 0，地影焦耳的差值仍是 0。发表用的单因素命令仍以方案 A 为初态。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

### 散热面太阳吸收率

第一块散热面的 `solar_absorptance` 无量纲，范围是 [0, 1]。示例方案写在散热面的 `source` 上，类别是 `assumed`。默认方案，包括方案 A 和方案 B，保持 0.2。不改这一项时，已有对照的分类以及温度、瓦特和焦耳数与原先一致。不改宽度、高度、法向或 `ir_emissivity`。

议题 [#39](https://github.com/leopold1989/indigit-sat/issues/39) 的授权光谱属性是 `radiators[0].solar_absorptance`。`compare-factor --factor radiator_solar_absorptance` 遵守 SAT-REQ-005：保持初态，只把这个吸收率换成另一份方案的吸收率。红外发射率、宽度、高度、厚度、法向、中心、长度单位、来源类别，以及其余散热面，必须相同。吸收率相同则拒绝。说明文字不参与单因素分类。`changed_inputs` 只有这一条路径。

这一吸收率只缩放该散热面的太阳直射吸收和反照吸收。反照吸收还乘该面朝向天底的分量。分量为 0 时，这块面自己的反照吸收不随吸收率改变。它不缩放地球红外吸收，也不进入帆板发电。入射余弦为 0 的样本不因吸收率改变热流，所以温度包络可以只有低值或高值出现差值。差值为 0 的一端写入 `unchanged_quantities`。没有视角系数，没有多节点热网络，也没有涂覆库。

示例初态是方案 A。另一取值来自 `scheme-radiator-solar-absorptance`：`solar_absorptance` 从 0.2 改为 0.6，来源仍是 assumed。先试方案 A。示例散热面法向是假定天顶，天底分量为 0。温度高值已经出现至少 1 K 的差，所以不改用方案 B，也不改法向或面积。`body_temperature_envelope_low_k` 保持 255.729250 K，差值 0.000000 K，写入 `unchanged_quantities`。`body_temperature_envelope_high_k` 从 260.176601 K 变为 270.007808 K，差值 9.831207 K。帆板节点两端差值为 0，也写入 `unchanged_quantities`。这些温度仍是 simulated，科学状态 unverified。

帆板发电不使用这一吸收率。因此 `array_generation_w` 保持 43.728951 W，辅助输出里的 `generated_power_w` 与它相同，`power_margin_w` 保持 13.728951 W。四项地影焦耳差值为 0：`eclipse_load_energy_j`、`eclipse_generation_energy_j`、`battery_usable_energy_j`、`eclipse_energy_margin_j`。命令行用 `unchanged_quantities` 列出这些量，并写明差值为 0，不是变化。方案 A 在当前圆柱本影里地影时长为 0，地影负载抽取和地影发电两侧都是 0 J，可用能量和余量两侧都是 43200.000000 J。以方案 B 为初态再核一次时，地影时长大于 0，地影焦耳的差值仍是 0，温度高值仍出现差值。发表用的单因素命令仍以方案 A 为初态。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

### 帆板平面面积

每块帆板的平面面积同样是 `width_m` 乘 `height_m`，单位 m²。厚度不进入这个面积。带厚度的网格表面积不是这个面积，也不是发电用的面积。

议题 [#29](https://github.com/leopold1989/indigit-sat/issues/29) 的授权几何尺寸是各翼共同的 `width_m`，单位 m。默认方案有两翼，两翼的 `width_m` 必须相同。命令行把这一共同宽度写成 `solar_arrays.width_m`。`changed_inputs` 列出 `solar_arrays[0].width_m` 与 `solar_arrays[1].width_m`。这是一个尺寸，不是两个独立尺寸。`compare-factor --factor array_area` 遵守 SAT-REQ-005：保持初态，只把这个共同宽度换成另一份方案的宽度。高度、厚度、法向、中心、太阳吸收率、红外发射率、光电转换效率、封装系数、长度单位、来源类别，以及翼的数量，必须相同。宽度相同则拒绝。只改其中一翼则拒绝。两翼宽度变得不同则拒绝。高度不同则拒绝。说明文字不参与单因素分类。

示例初态是方案 A。另一宽度来自 `scheme-array-area`：两翼 `width_m` 从 0.4 m 改为 0.8 m，`height_m` 保持 0.3 m，所以每翼面积从 0.12 m² 变为 0.24 m²。示例来源类别是 assumed。

这一面积进入帆板发电。轨道平均发电 `array_generation_w`、辅助输出里的 `generated_power_w` 和 `power_margin_w` 因此出现差值。热模型是两个稳态节点。帆板直射热残差按装填因子拆成电池区与基板区，并使用同一平面面积。这一面积同时进入发电和帆板节点的 εA，温度里可以相消。地影样本的发电仍是 0 W，地影时长不使用帆板面积，因此地影焦耳项不随这一宽度改变。差值为 0 的量写入 `unchanged_quantities`，不是变化。有差值的量留在对照表里。这些输出仍是 simulated。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

方案 A 在当前圆柱本影里地影时长为 0，地影负载抽取和地影发电都是 0 J。以方案 B 为初态再核一次时，地影时长大于 0，地影焦耳的差值仍是 0。帆板面积同时进入红外发射，所以同一宽度同时进入帆板发电和帆板节点的 εA。面积在温度里相消：方案 B 上本体节点两端和帆板节点高值差值为 0，写入 `unchanged_quantities`；帆板节点低值两侧都缺失，不写成 0 K，也不列入不变。这一核对不是发表用的命令。发表用的单因素命令仍以方案 A 为初态。散热面积在方案 B 上本体节点两端绝对差都至少 1 K，那一次核对现在可以发表；发表对照仍用方案 A。

电源适用域在圆轨道太阳同步近似、无历元和假定的 `nadir_body_axes` 之外，再写明：发电表面的平面面积是 `width_m` 乘 `height_m`，授权几何尺寸是各翼共同的 `width_m` 且 `height_m` 保持不变，这一面积是发电的几何输入。

### 帆板电池效率

每块帆板的 `cell_efficiency` 无量纲，范围是 [0, 1]。它写在帆板对象上，来源类别用该翼的 `source`。示例方案写 `assumed`。默认方案，包括方案 A 和方案 B，两翼都是 0.3。不改这一项时，已有对照的分类以及瓦特、温度和焦耳数与原先一致。

议题 [#41](https://github.com/leopold1989/indigit-sat/issues/41) 的授权参数是各翼共同的 `cell_efficiency`。默认方案有两翼，两翼的 `cell_efficiency` 必须相同。命令行把这一共同效率写成 `solar_arrays.cell_efficiency`。`changed_inputs` 列出 `solar_arrays[0].cell_efficiency` 与 `solar_arrays[1].cell_efficiency`。这是一个效率，不是两个独立效率。`compare-factor --factor array_cell_efficiency` 遵守 SAT-REQ-005：保持初态，只把这个共同效率换成另一份方案的效率。装填因子、太阳吸收率、红外发射率、宽度、高度、厚度、法向、中心、长度单位、来源类别、帆板指向，以及翼的数量，必须相同。效率相同则拒绝。只改其中一翼则拒绝。两翼效率变得不同则拒绝。说明文字不参与单因素分类。

这一效率进入帆板发电，比例是太阳常数乘平面面积乘 `cell_efficiency` 乘 `packing_factor` 乘入射余弦。它不是温度相关效率，也不是电池 I-V 曲线库。电热残差仍使用合成后的轨道平均 `bus_load_w`。发电表面的直射热残差按装填因子拆成电池区 `solar_absorptance*(1-cell_efficiency)*packing_factor` 与基板区 `substrate_solar_absorptance*(1-packing_factor)`。效率升高时电池区热系数变小，温度包络可以跟着变。发电不乘太阳吸收率，所以残差不是功率账瓦特的补数。发电余量不作为热输入。地影样本的发电仍是 0 W，地影时长不使用电池效率，因此四项地影焦耳不随它改变。差值为 0 的量写入 `unchanged_quantities`。有差值的温度端留在对照表里。

示例初态是方案 A。另一取值来自 `scheme-array-cell-efficiency`：两翼 `cell_efficiency` 从 0.3 改为 0.4，来源仍是 assumed。`packing_factor` 保持 0.9，`solar_absorptance` 保持 0.92，宽度保持 0.4 m，高度保持 0.3 m，帆板指向保持 `body_fixed`。`array_generation_w` 从 43.728951 W 变为 58.305268 W，辅助输出里的 `generated_power_w` 与它相同，`power_margin_w` 从 13.728951 W 变为 28.305268 W。差值都是 14.576317 W。绝对差至少 1 W 才发表这一单因素。合成的 `bus_load_w` 两侧都是 30 W，差值 0，不写入 `unchanged_quantities`。`array_temperature_envelope_low_k` 从 305.188877 K 变为 294.438079 K，差值 -10.750798 K。`array_temperature_envelope_high_k` 从 305.188877 K 变为 294.438079 K，差值 -10.750798 K。本体节点两端差值为 0，写入 `unchanged_quantities`。两端都有差值，留在对照表里。这些温度和瓦特是 simulated。

四项地影焦耳差值为 0：`eclipse_load_energy_j`、`eclipse_generation_energy_j`、`battery_usable_energy_j`、`eclipse_energy_margin_j`。方案 A 在当前圆柱本影里地影时长为 0，前两项两侧都是 0.000000 J，后两项两侧都是 43200.000000 J。命令行用 `unchanged_quantities` 列出这四项，并写明差值为 0，不是变化。以方案 B 为初态再核一次时，地影时长大于 0，四项地影焦耳的差值仍是 0。该次核对里 `array_generation_w` 从 10.774676 W 变为 14.366235 W，`power_margin_w` 从 -19.225324 W 变为 -15.633765 W，差值都是 3.591559 W。本体节点低值保持 205.973620 K、高值保持 275.017099 K，差值 0，写入 `unchanged_quantities`。帆板节点低值两侧缺失。帆板节点高值从 239.983356 K 变为 231.529533 K，差值 -8.453822 K，留在对照表。发表用的单因素命令仍以方案 A 为初态。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不改动已发表的成像访问序列。

电源适用域在圆轨道太阳同步近似、无历元和假定的 `nadir_body_axes` 之外，再写明：授权的无量纲电池效率是各翼共同的 `cell_efficiency`，来源 assumed，装填因子、太阳吸收率、宽度、高度、厚度和法向保持不变，这一效率缩放发电，不是温度相关效率，也不是电池 I-V 曲线库。热适用域再写明：发电表面的直射热残差含 `(1-cell_efficiency)`，所以共同效率可以移动温度包络；电热仍使用合成的 `bus_load_w`；发电余量不是热输入。残差不是功率账瓦特的补数。

### 可选效率温度系数

每块帆板的 `efficiency_temperature_coeff_per_k` 单位 1/K，范围是 [-0.006, 0]。它写在帆板对象上，来源类别用该翼的 `source`。示例方案写 `assumed`。默认方案，包括方案 A 和方案 B，两翼都是 0。JSON 可以不写这一字段；0 不进入冻结身份。不改这一项时，已有对照的分类以及瓦特、温度和焦耳数与原先一致。常效率路径不读取温度。-0.01 不再允许。

议题 [#60](https://github.com/leopold1989/indigit-sat/issues/60) 的授权参数是各翼共同的 `efficiency_temperature_coeff_per_k`。默认方案有两翼，两翼必须相同。命令行把这一共同系数写成 `solar_arrays.efficiency_temperature_coeff_per_k`。`changed_inputs` 列出 `solar_arrays[0].efficiency_temperature_coeff_per_k` 与 `solar_arrays[1].efficiency_temperature_coeff_per_k`。这是一个系数，不是两个独立系数。`compare-factor --factor array_efficiency_temperature_coeff` 遵守 SAT-REQ-005：保持初态，只把这个共同系数换成另一份方案的系数。`cell_efficiency`、装填因子、太阳吸收率、基板太阳吸收率、红外发射率、宽度、高度、厚度、法向、中心、长度单位、来源类别、帆板指向，以及翼的数量，必须相同。系数相同则拒绝。只改其中一翼则拒绝。两翼系数变得不同则拒绝。正值或小于 -0.006 则拒绝。说明文字不参与单因素分类。

0 时发电仍是太阳常数乘平面面积乘 `cell_efficiency` 乘 `packing_factor` 乘入射余弦。非零时 η = cell_efficiency × (1 + coeff × (T_array − 300 K))，再按同样的面积、装填因子和入射余弦进入发电。这条线性关系是靠近 300 K 的一阶形式，不是飞行预测。T_array 是常效率残差下该 ψ 的帆板节点温度，不是本体节点温度。300 K 和示例系数 -0.005 1/K 都是假定圆整值，不是数据表温度，也不是已接受的科学输入，也不是从文献抄来的数。温度缺失或非正时，这一样本的修正不适用，不写成 0 K，也不改用本体温度。地影样本和入射余弦不大于 0 的样本仍是 0 W。修正后的效率必须留在 [0, 1]，超出则拒绝，不钳位。修正后的效率不写回直射残差，温度也不再解一次。这是一次电修正，不是耦合热电迭代，也不是电池 I-V 曲线库，也不是 DET 电压模型。Gomez-San-Juan 等 IEEE TAES 2020 只作为流程边界：只随温度变化的效率对应固定最优电压；DET 还依赖蓄电池电压，需要 I-V 模型，本切片不建。文献数字不是输入。成像访问样本仍用常效率。

未核对的公开范围只出现在适用域说明里。较老或常规硅电池的相对功率系数常常约每 K −0.35% 到 −0.55%。当前三结空间电池常常约每 K −0.19% 到 −0.25%，参考温度靠近 25 °C 或 28 °C，数据表范围不到 240 K。默认 `cell_efficiency` 0.3 落在三结效率附近，所以 −0.005 1/K 是偏陡的假定灵敏度，大约是那一类的两倍，不是 30% 这一类电池的估计。这些百分数不写入求解器，也不写成方案或夹具里的数值。

示例初态是方案 A。另一取值来自 `scheme-array-efficiency-temperature-coeff`：两翼系数从缺省的 0 改为 -0.005 1/K，来源仍是 assumed。这是偏陡的假定灵敏度，不是 30% 这一类电池的估计。`cell_efficiency` 保持 0.3，`packing_factor` 保持 0.9。`array_generation_w` 从 43.728951 W 变为 42.594431 W，`power_margin_w` 从 13.728951 W 变为 12.594431 W，差值都是 -1.134521 W。绝对差至少 1 W 才发表这一单因素。本体节点保持 255.729250 / 260.176601 K，帆板节点保持 305.188877 / 305.188877 K，四项地影焦耳差值为 0，都写入 `unchanged_quantities`。合成的 `bus_load_w` 两侧都是 30 W，差值 0，不写入 `unchanged_quantities`。以方案 B 为初态再核一次，只是线性外推的示意，不确定度大，不是可靠的冷况增益。帆板低值两侧缺失，不写入不变，也不写成 0 K；帆板高值保持 239.983356 K；该次外推里 `array_generation_w` 从 10.774676 W 变为 14.007976 W，差值 3.233300 W。帆板约 240 K，比 300 K 低约 60 K，超出常见数据表范围。发表用的命令仍以方案 A 为初态。这些数字是 simulated，科学状态 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不改动已发表的成像访问序列。

电源适用域在圆轨道太阳同步近似、无历元和假定的 `nadir_body_axes` 之外，再写明：可选系数单位 1/K，来源 assumed，范围 [-0.006, 0]，默认 0 且 0 不进入冻结身份；0 不读取温度；300 K 与示例系数 -0.005 1/K 是假定圆整值；线性关系是靠近 300 K 的一阶形式，不是飞行预测；-0.005 1/K 是偏陡的假定灵敏度，不是 30% 这一类电池的估计；未核对的公开范围是硅电池相对功率系数常常约每 K −0.35% 到 −0.55%，三结空间电池常常约每 K −0.19% 到 −0.25%，参考温度靠近 25 °C 或 28 °C，数据表范围不到 240 K，这些百分数不是求解器输入；约 240 K 的结果是不确定度大的线性外推，不是可靠的冷况增益；非零时使用上面的一次电修正，不是 DET。热适用域再写明：直射残差仍用常效率，这一系数不写回吸收热，节点温度不与效率迭代。

### 可选线损分数

`assumptions.line_loss_fraction` 无量纲，来源 assumed，范围 [0, 1)。它写在方案的 `assumptions` 上，不是每块帆板各自的字段。默认是 0。JSON 可以不写这一字段；0 不进入冻结身份。不改这一项时，已有对照的分类以及瓦特、温度和焦耳数与原先一致。方案 A 与方案 B 都不写这一字段。最热、最冷、整轨断电三份命名工况也不写它。

议题 [#61](https://github.com/leopold1989/indigit-sat/issues/61) 的第一切片只做这一项。命令行因素名是 `line_loss`。`compare-factor --factor line_loss` 遵守 SAT-REQ-005：保持初态，只把这个分数换成另一份方案的分数。`changed_inputs` 只有 `assumptions.line_loss_fraction`。几何、轨道、姿态、帆板指向、电池效率、装填因子、效率温度系数、吸收率、发射率、负载和蓄电池保持不变。分数相同则拒绝。1 或负值则拒绝。说明文字不参与单因素分类。

0 时送到母线的电功率与缺省发电相同，不再另乘。非零时，该电功率等于电池效率、装填因子、入射余弦、可选入射角修正和可选温度修正已经算出的电功率再乘 (1 − line_loss_fraction)。它排在这些项之后，不写回直射热残差，温度包络不随它改变。地影样本仍是 0 W。这不是入射角，也不是寿命末期退化，也不是设计裕度，也不是 MPPT，也不是二极管压降，也不是线束电阻网络。成像访问样本使用同一乘数；字段缺省时已发表序列不改。

示例 0.05 是假定圆整值，用来让方案 A 的发电跨过 1 W，不是讲义里的百分数，也不是已接受的科学输入。NASA MSFC 立方星电源讲义（REF-023，NTRS 20180007969）把线损写在入射角和寿命末期之后、设计裕度之前，并与 MPPT 和二极管合在一组。本因素只取线损这一项。讲义里的百分数不写入求解器、方案或夹具。

示例初态是方案 A。另一取值来自 `scheme-line-loss`：分数从缺省的 0 改为 0.05。`array_generation_w` 从 43.728951 W 变为 41.542504 W，`power_margin_w` 从 13.728951 W 变为 11.542504 W，差值都是 -2.186448 W。本体节点保持 255.729250 / 260.176601 K，帆板节点保持 305.188877 / 305.188877 K，四项地影焦耳差值为 0，都写入 `unchanged_quantities`。合成的 `bus_load_w` 两侧都是 30 W，差值 0，不写入 `unchanged_quantities`。以方案 B 为初态、同一 0.05 再核一次时，`array_generation_w` 从 10.774676 W 变为 10.235942 W，`power_margin_w` 从 -19.225324 W 变为 -19.764058 W，差值都是 -0.538734 W。绝对差不到 1 W，所以 `compare-factor` 拒绝发表。不把示例改成讲义里的更大百分数，也不改用方案 B 做发表初态。该次四项地影焦耳差值为 0。温度包络不随这一分数改变。发表用的命令仍以方案 A 为初态。这些数字是 simulated，科学状态 unverified。写进本节不等于议题关闭。议题 #61 仍开着：入射角、寿命末期和设计裕度不在本切片。不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

电源适用域在效率温度系数之外，再写明：可选线损分数无量纲，来源 assumed，范围 [0, 1)，默认 0 且 0 不进入冻结身份；0 不再另乘；非零时只乘已经算出的电功率；示例 0.05 是假定圆整值；讲义只说明损耗栈里线损的位置，百分数不是输入。热适用域再写明：这一分数不写进残差，线束欧姆热不是本切片的节点。效率温度系数的模型、范围 [-0.006, 0] 和既有适用文字不改。

### 可选入射角修正

`assumptions.iam_b0` 无量纲，来源 assumed，范围 [0, 5]。它写在方案的 `assumptions` 上，不是每块帆板各自的字段。默认是 0。JSON 可以不写这一字段；0 不进入冻结身份。不改这一项时，已有对照的分类以及瓦特、温度和焦耳数与原先一致。方案 A 与方案 B 都不写这一字段。最热、最冷、整轨断电三份命名工况也不写它。

议题 [#61](https://github.com/leopold1989/indigit-sat/issues/61) 的第二切片只做这一项。命令行因素名是 `iam`。`compare-factor --factor iam` 遵守 SAT-REQ-005：保持初态，只把这个系数换成另一份方案的系数。`changed_inputs` 只有 `assumptions.iam_b0`。几何、轨道、姿态、帆板指向、电池效率、装填因子、效率温度系数、线损分数、吸收率、发射率、负载和蓄电池保持不变。系数相同则拒绝。超出 [0, 5] 或负值则拒绝。说明文字不参与单因素分类。

已有入射余弦仍在。0 时不再另乘，发电与缺省相同。非零时，余弦为正的样本上修正等于 1 - iam_b0 * (1/cos - 1)；式子为负时取 0。发电和帆板直射热残差使用同一修正后的直射因子，所以帆板节点温度可以跟着变。反照、地球红外、本体面和散热面不乘这一修正。正入射时修正为 1，所以 `sun_facing` 的日照样本不因这一系数改变。它排在入射余弦之后、可选温度修正和线损之前。效率温度系数的公式、范围 [-0.006, 0] 和既有适用文字不改，修正仍不写回残差。线损仍只缩放已经算出的电功率，不写回残差。地影样本仍是 0 W。这不是寿命末期退化，也不是设计裕度，也不是电池 I-V 库，也不是光学光线追踪。成像访问样本在字段出现时使用同一修正；字段缺省时已发表序列不改。

范围上沿 5 是假定的圆整上限，不是盖板测量。常见文献里约 0.05 或 0.1 的系数不是本求解器的输入。方案 A 的晨昏轨道上，发电翼的入射余弦接近 1，那样的小系数过不了 1 W 的发表门槛。示例 3 是假定圆整值，用来让方案 A 跨过 1 W，不是盖板测量，也不是讲义百分数，也不是已接受的科学输入。NASA MSFC 立方星电源讲义（REF-023，NTRS 20180007969）把入射角写在寿命末期、线损那一组和设计裕度之前。本因素只取入射角修正。讲义里的百分数不写入求解器、方案或夹具。公式是假定的单参数式，不是该讲义给出的公式。

示例初态是方案 A。另一取值来自 `scheme-iam`：系数从缺省的 0 改为 3。命令是 `go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-iam.json --factor iam`。`array_generation_w` 从 43.728951 W 变为 42.626605 W，`power_margin_w` 从 13.728951 W 变为 12.626605 W，差值都是 -1.102346 W。`array_temperature_envelope_low_k` 与 `array_temperature_envelope_high_k` 都从 305.188877 K 变为 303.247076 K，差值 -1.941801 K，留在对照表。本体节点保持 255.729250 / 260.176601 K，四项地影焦耳差值为 0，都写入 `unchanged_quantities`。合成的 `bus_load_w` 两侧都是 30 W，差值 0，不写入 `unchanged_quantities`。`illumination_sunlit_fraction`、`eclipse_duration_s` 和轨道高度即使差值为 0 也不写入不变。

以方案 B 为初态、同一 3 再核一次时，`array_generation_w` 从 10.774676 W 变为 0.000000 W，`power_margin_w` 从 -19.225324 W 变为 -30.000000 W，差值都是 -10.774676 W。绝对差超过 1 W，所以这次核对可以算出对照。该轨道上入射余弦更小，式子为负后直射取 0，发电变为 0。不把示例加大，也不改用方案 B 做发表初态。帆板低值两侧缺失，不写入不变，也不写成 0 K。帆板高值从 239.983356 K 变为缺失，不写入不变，也不写成 0 K。本体温度差值为 0，写入 `unchanged_quantities`。发表用的命令仍以方案 A 为初态。这些数字是 simulated，科学状态 unverified。这不是飞行预测。写进本节只表示议题 #61 的第二切片已经写入，议题仍然开着。寿命末期退化和设计裕度不在本切片。不写 Fixes #61。不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不开始议题 #62、#63 或暂缓的 #74。

电源适用域再写明：可选入射角修正系数无量纲，来源 assumed，范围 [0, 5]，默认 0 且 0 不进入冻结身份；0 不再另乘；非零时把已有余弦乘上 max(0, 1 - iam_b0 * (1/cosine - 1))，不替换余弦；同一因子写入发电表面的直射残差。热适用域再写明：这一修正只进入发电表面的直射残差，反照、地球红外、本体面和散热面不乘；式子为负时直射取 0。效率温度系数的模型、范围 [-0.006, 0] 和既有适用文字不改。线损分数的模型、范围 [0, 1) 和残差划分不改。

### 可选寿命末期退化

`assumptions.eol_degradation` 无量纲，来源 assumed，范围 [0, 1)。它写在方案的 `assumptions` 上，不是每块帆板各自的字段。默认是 0。JSON 可以不写这一字段；0 不进入冻结身份。不改这一项时，已有对照的分类以及瓦特、温度和焦耳数与原先一致。方案 A 与方案 B 都不写这一字段。最热、最冷、整轨断电三份命名工况也不写它。

议题 [#61](https://github.com/leopold1989/indigit-sat/issues/61) 的第三切片只做这一项。命令行因素名是 `eol`。`compare-factor --factor eol` 遵守 SAT-REQ-005：保持初态，只把这个分数换成另一份方案的分数。`changed_inputs` 只有 `assumptions.eol_degradation`。几何、轨道、姿态、帆板指向、电池效率、装填因子、效率温度系数、入射角修正、线损分数、吸收率、发射率、负载和蓄电池保持不变。分数相同则拒绝。1 或负值则拒绝。说明文字不参与单因素分类。

0 时仍用寿初电池效率，发电与缺省相同。非零时有效电池效率等于 cell_efficiency × (1 − eol_degradation)。发电使用这一有效效率。帆板直射热残差的电池区使用同一有效效率，所以少转换的阳光留在残差里，帆板节点温度可以跟着变。基板区、反照、地球红外、本体面和散热面不乘这一分数。它排在入射余弦和可选入射角修正之后、线损之前。效率温度系数的公式仍是 η = cell_efficiency × (1 + coeff × (T_array − 300 K))，范围 [-0.006, 0] 和既有适用文字不改，这一修正仍不写回残差；系数非零时再乘 (1 − eol_degradation)，所读温度可以因残差里的有效效率而移动。线损仍只缩放已经算出的电功率，不写回残差。入射角修正的公式、范围 [0, 5] 和残差写回不改。地影样本仍是 0 W。这不是盖板透过率，也不是设计裕度，也不是电池 I-V 库，也不是光学光线追踪。成像访问样本在字段出现时使用同一有效效率；字段缺省时已发表序列不改。

示例 0.03 是假定圆整值，用来让方案 A 的发电跨过 1 W，不是讲义里的百分数，也不是已接受的寿命末期估计。NASA MSFC 立方星电源讲义（REF-023，NTRS 20180007969）的算例把寿命末期环境写成剩余 93%，少掉的 7% 在方案 A 上是 3.061027 W，高于 1 W，所以 0.03 不是为了跨过门槛而故意加大的陡峭假设。讲义只说明寿命末期在损耗栈里的位置：写在入射角之后、线损那一组和设计裕度之前。本因素只取寿命末期。讲义里的百分数不写入求解器、方案或夹具。

示例初态是方案 A。另一取值来自 `scheme-eol`：分数从缺省的 0 改为 0.03。命令是 `go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-eol.json --factor eol`。`array_generation_w` 从 43.728951 W 变为 42.417083 W，`power_margin_w` 从 13.728951 W 变为 12.417083 W，差值都是 -1.311869 W。`array_temperature_envelope_low_k` 与 `array_temperature_envelope_high_k` 都从 305.188877 K 变为 306.102402 K，差值 0.913525 K。这一温度差不到 1 K，但仍是非零差值，留在对照表，不写入 `unchanged_quantities`。本体节点保持 255.729250 / 260.176601 K，四项地影焦耳差值为 0，都写入 `unchanged_quantities`。合成的 `bus_load_w` 两侧都是 30 W，差值 0，不写入 `unchanged_quantities`。`illumination_sunlit_fraction`、`eclipse_duration_s` 和轨道高度即使差值为 0 也不写入不变。

以方案 B 为初态、同一 0.03 再核一次时，`array_generation_w` 从 10.774676 W 变为 10.451436 W，`power_margin_w` 从 -19.225324 W 变为 -19.548564 W，差值都是 -0.323240 W。绝对差不到 1 W，所以 `compare-factor` 拒绝发表。不把示例加大，也不改用方案 B 做发表初态。帆板低值两侧缺失，不写入不变，也不写成 0 K。帆板高值从 239.983356 K 变为 240.701701 K，差值 0.718345 K。这是假定律在另一条轨道上的较小差值，发电没有归零。本体温度差值为 0。发表用的命令仍以方案 A 为初态。这些数字是 simulated，科学状态 unverified。这不是飞行预测。写进本节只表示议题 #61 的第三切片已经写入，议题仍然开着。设计裕度不在本切片。不写 Fixes #61。不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不开始议题 #62、#63 或暂缓的 #74。

电源适用域再写明：可选寿命末期退化分数无量纲，来源 assumed，范围 [0, 1)，默认 0 且 0 不进入冻结身份；0 仍用寿初电池效率；非零时有效效率等于 cell_efficiency × (1 − eol_degradation)，发电和电池区直射残差使用同一有效效率。热适用域再写明：这一分数只替换电池区里的 cell_efficiency，基板区、反照、地球红外、本体面和散热面不乘。效率温度系数的模型、范围 [-0.006, 0] 和既有适用文字不改。线损分数的模型、范围 [0, 1) 和残差划分不改。入射角修正的模型、范围 [0, 5] 和残差写回不改。

### 可选设计裕度

`assumptions.design_margin_fraction` 无量纲，来源 assumed，范围 [0, 1)。它写在方案的 `assumptions` 上，不是每块帆板各自的字段。默认是 0。JSON 可以不写这一字段；0 不进入冻结身份。不改这一项时，已有对照的分类以及瓦特、温度和焦耳数与原先一致。方案 A 与方案 B 都不写这一字段。最热、最冷、整轨断电三份命名工况也不写它。

议题 [#61](https://github.com/leopold1989/indigit-sat/issues/61) 的第四切片只做这一项。命令行因素名是 `design_margin`。`compare-factor --factor design_margin` 遵守 SAT-REQ-005：保持初态，只把这个分数换成另一份方案的分数。`changed_inputs` 只有 `assumptions.design_margin_fraction`。几何、轨道、姿态、帆板指向、电池效率、装填因子、效率温度系数、入射角修正、寿命末期退化、线损分数、吸收率、发射率、负载和蓄电池保持不变。分数相同则拒绝。1 或负值则拒绝。说明文字不参与单因素分类。

0 时送到母线的电功率与缺省发电相同，不再另乘。非零时，该电功率等于线损已经缩放过的电功率再乘 (1 − design_margin_fraction)。它排在线损之后。它是规划降额，不写回直射热残差，温度包络不随它改变。地影样本仍是 0 W。这不是入射角，也不是寿命末期，也不是线损，也不是 MPPT，也不是二极管压降，也不是把负载加大，也不是把帆板面积加大。效率温度系数的公式、范围 [-0.006, 0] 和既有适用文字不改。线损仍只缩放已经算出的电功率，不写回残差。寿命末期退化的公式、范围 [0, 1)、有效效率模型和残差写回不改。入射角修正的公式、范围 [0, 5]、残差写回和既有适用文字不改。成像访问样本使用同一乘数；字段缺省时已发表序列不改。

示例 0.03 是假定圆整值，用来让方案 A 的发电跨过 1 W，不是讲义里的百分数，也不是已接受的设计裕度。NASA MSFC 立方星电源讲义（REF-023，NTRS 20180007969）的阵列尺寸算例把 designers margin 写成 10%，加在算出来的阵列面积上；把 growth margin 写成 20%，加在所需平均功率上。10% 在方案 A 上是 4.372895 W，20% 在方案 A 上是 8.745790 W，都高于 1 W，所以 0.03 不是为了跨过门槛而故意加大的陡峭假设。讲义只说明这两项裕度在损耗栈里的位置：写在线损那一组之后。本因素只取一个设计裕度降额。讲义里的百分数不写入求解器、方案或夹具。公式不是讲义给出的。

示例初态是方案 A。另一取值来自 `scheme-design-margin`：分数从缺省的 0 改为 0.03。命令是 `go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-design-margin.json --factor design_margin`。`array_generation_w` 从 43.728951 W 变为 42.417083 W，`power_margin_w` 从 13.728951 W 变为 12.417083 W，差值都是 -1.311869 W。本体节点保持 255.729250 / 260.176601 K，帆板节点保持 305.188877 / 305.188877 K，四项地影焦耳差值为 0，都写入 `unchanged_quantities`。合成的 `bus_load_w` 两侧都是 30 W，差值 0，不写入 `unchanged_quantities`。`illumination_sunlit_fraction`、`eclipse_duration_s` 和轨道高度即使差值为 0 也不写入不变。

以方案 B 为初态、同一 0.03 再核一次时，`array_generation_w` 从 10.774676 W 变为 10.451436 W，`power_margin_w` 从 -19.225324 W 变为 -19.548564 W，差值都是 -0.323240 W。绝对差不到 1 W，所以 `compare-factor` 拒绝发表。不把示例加大，也不改用方案 B 做发表初态。帆板低值两侧缺失，不写入不变，也不写成 0 K。帆板高值保持 239.983356 K，差值 0。本体温度差值为 0。这是同一假定降额在另一条轨道上的较小差值，发电没有归零。发表用的命令仍以方案 A 为初态。这些数字是 simulated，科学状态 unverified。这不是飞行预测。写进本节表示议题 #61 的四项都已写入。前三切片保持不变。不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不开始议题 #62、#63 或暂缓的 #74。

电源适用域再写明：可选设计裕度分数无量纲，来源 assumed，范围 [0, 1)，默认 0 且 0 不进入冻结身份；0 不再另乘；非零时把线损之后的电功率再乘 (1 − design_margin_fraction)，不写回热残差。热适用域再写明：这一分数不进入残差，也不是线束欧姆热节点。效率温度系数的模型、范围 [-0.006, 0] 和既有适用文字不改。线损分数的模型、范围 [0, 1) 和残差划分不改。寿命末期退化的模型、范围 [0, 1) 和残差写回不改。入射角修正的模型、范围 [0, 5] 和残差写回不改。

### 可选本体到散热面导热

`assumptions.body_radiator_conductance_w_per_k` 单位 W/K，来源 assumed，范围 [0, 20]。它写在方案的 `assumptions` 上。默认是 0。JSON 可以不写这一字段；0 不进入冻结身份。不改这一项时，已有对照的分类以及瓦特、温度和焦耳数与原先一致。方案 A 与方案 B 都不写这一字段。最热、最冷、整轨断电三份命名工况也不写它。

议题 [#63](https://github.com/leopold1989/indigit-sat/issues/63) 的第一切片只做这一项。命令行因素名是 `body_radiator_conductance`。`compare-factor --factor body_radiator_conductance` 遵守 SAT-REQ-005：保持初态，只把这个导热换成另一份方案的导热。`changed_inputs` 只有 `assumptions.body_radiator_conductance_w_per_k`。几何、轨道、姿态、帆板指向、电池效率、装填因子、效率温度系数、入射角修正、寿命末期退化、线损分数、设计裕度、吸收率、发射率、负载和蓄电池保持不变。导热相同则拒绝。大于 20 或负值则拒绝。说明文字不参与单因素分类。

0 时散热面的吸收和 εA 仍留在本体节点。两个节点不交换热量。正数把全部散热面拆成第三个稳态节点 `radiator_node`。本体节点只保留暴露本体面，并继续接收合成后的 `bus_load_w`。耦合是 Q = G (T_body - T_radiator)，单位 W。没有视角系数，也没有辐射导体。帆板节点不参与这一耦合，包络与导热为 0 时相同。包络取各样本温度的最低和最高，不是先取热流极值再做一次平衡。样本得不到两个正的有限温度时不进入包络，也不写成 0 K。导热为正的一侧才有 `radiator_temperature_envelope_low_k` 与 `radiator_temperature_envelope_high_k`。另一侧缺失，不写成 0 K，也不写入 `unchanged_quantities`。

示例 1 W/K 是假定圆整值。Selvadurai 等 2022（REF-029）表 6 把散热器到结构写成 1.5 W/K，作者把它归到航天器热控手册的螺栓界面表，不是本方案的测量，也不写入求解器。1.5 W/K 在方案 A 上把本体节点变为 266.692574 / 270.199019 K，相对孤立的 255.729250 / 260.176601 K 两端都超过 10 K，所以 1 不是为了跨过 1 K 门槛而故意加大的陡峭假设。ECSS-E-ST-31C 把热数学模型写成由导热、辐射和换热导体连接的集总节点；ECSS-E-HB-31-01 Part 4A 把线性导热写成 Q = G (T2 - T1)。这两份标准只说明节点和线性导热的写法，全文不入库，式子里的视角系数不计算。它们不是已接受的科学输入。

示例初态是方案 A。另一取值来自 `scheme-body-radiator-conductance`：导热从缺省的 0 改为 1 W/K。命令是 `go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-body-radiator-conductance.json --factor body_radiator_conductance`。本体节点从 255.729250 / 260.176601 K 变为 270.487378 / 273.683286 K，差值 14.758128 K 与 13.506685 K。散热节点在导热一侧是 239.022987 / 245.363470 K。帆板节点保持 305.188877 / 305.188877 K。`array_generation_w` 保持 43.728951 W，`power_margin_w` 保持 13.728951 W，四项地影焦耳差值为 0，都写入 `unchanged_quantities`。合成的 `bus_load_w` 两侧都是 30 W，差值 0，不写入 `unchanged_quantities`。`illumination_sunlit_fraction`、`eclipse_duration_s` 和轨道高度即使差值为 0 也不写入不变。

热适用域再写明：默认发表路径仍是两个孤立节点，仍没有多节点热网络；可选导热单位 W/K，来源 assumed，范围 [0, 20]，默认 0 且 0 不进入冻结身份；正数把散热面拆成一个节点，并用 Q = G (T_body - T_radiator) 与本体节点耦合。效率温度系数、入射角修正、寿命末期退化、线损分数和设计裕度仍不写回这一残差。输出标记 simulated，科学状态 unverified。这不是飞行预测，也不是 Thermal Desktop。写进本节只表示议题 #63 的第一切片已经写入。议题仍然开着。不写 Fixes #63。不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不开始暂缓的议题 #74。

`assumptions.array_body_conductance_w_per_k` 单位 W/K，来源 assumed，范围 [0, 20]。它写在方案的 `assumptions` 上。默认是 0。JSON 可以不写这一字段；0 不进入冻结身份。不改这一项时，已有对照的分类以及瓦特、温度和焦耳数与原先一致。方案 A 与方案 B 都不写这一字段。最热、最冷、整轨断电三份命名工况也不写它。

议题 [#63](https://github.com/leopold1989/indigit-sat/issues/63) 的第二切片只做这一项。命令行因素名是 `array_body_conductance`。`compare-factor --factor array_body_conductance` 遵守 SAT-REQ-005：保持初态，只把这个导热换成另一份方案的导热。`changed_inputs` 只有 `assumptions.array_body_conductance_w_per_k`。几何、轨道、姿态、帆板指向、电池效率、装填因子、效率温度系数、入射角修正、寿命末期退化、线损分数、设计裕度、本体到散热面导热、吸收率、发射率、负载和蓄电池保持不变。导热相同则拒绝。大于 20 或负值则拒绝。说明文字不参与单因素分类。

0 时帆板节点仍不与本体交换热量。本体到散热面导热仍按上一节：只有那一项为正才拆出 `radiator_node`，帆板包络仍抄自孤立求解。正数按 Q = G (T_array - T_body) 耦合，单位 W。没有视角系数，也没有辐射导体。只有这一项为正时，散热面留在本体节点，吸收和 εA 仍算在本体上。两条导热都为正时，解三个节点。包络取各样本温度的最低和最高。失败样本保持缺失，不写成 0 K。只在一侧出现的节点不是 0 K，也不写入 `unchanged_quantities`。

示例初态是方案 A。另一取值来自 `scheme-array-body-conductance`：导热从缺省的 0 改为 0.04 W/K。0.04 是偏陡的假定 what-if。Fernández-Soler 等 2023 把展开帆板铰链每处写成 0.0021 W/K，三处并列是 0.0063 W/K。0.0063 W/K 在方案 A 上本体差 0.246146 K 与 0.212820 K，帆板差 -0.234877 K 与 -0.213788 K，都不到 1 K。同一文估计的展开帆板导热索是 0.2 W/K，方案 A 上本体变为 261.554995 / 265.264561 K，帆板变为 299.282665 / 299.796613 K，已经超过 5 K，所以 0.04 不是把示例抬到这条导热索。0.03 W/K 的本体高值差是 0.974267 K。这些数只在文档和内存测试里核对，不写入求解器或夹具。命令是 `go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-body-conductance.json --factor array_body_conductance`。本体节点从 255.729250 / 260.176601 K 变为 257.204205 / 261.454796 K，差值 1.474955 K 与 1.278196 K。帆板节点从 305.188877 / 305.188877 K 变为 303.762947 / 303.890047 K，差值 -1.425930 K 与 -1.298830 K。`array_generation_w` 保持 43.728951 W，`power_margin_w` 保持 13.728951 W，四项地影焦耳差值为 0，都写入 `unchanged_quantities`。合成的 `bus_load_w` 两侧都是 30 W，差值 0，不写入 `unchanged_quantities`。`illumination_sunlit_fraction`、`eclipse_duration_s` 和轨道高度即使差值为 0 也不写入不变。

方案 B 上同一 0.04 不发表。本体节点变为 201.255035 / 274.185740 K，高值差不到 1 K。帆板低值只在耦合一侧出现，是 126.709654 K，不是 0 K。帆板高值变为 241.973298 K。发电保持 10.774676 W。这是不确定度大的外推，不是可靠的冷况预测，也不为了发表方案 B 而加大示例。

效率温度系数仍不写回直射残差。导热为 0 时，它读取的仍是孤立帆板节点温度。导热为正时，它读取的是该样本上耦合后的帆板节点温度，不是孤立温度。方案 A 上 -0.005 1/K 与 0.04 W/K 一起时，温度包络仍是 303.762947 / 303.890047 K，发电是 42.893038 W。导热为 0 时同一系数的发电仍是 42.594431 W。这不是新的热电迭代，也不是 DET。

热适用域再写明：默认路径仍不把帆板连到本体；可选导热单位 W/K，来源 assumed，范围 [0, 20]，默认 0 且 0 不进入冻结身份；正数用 Q = G (T_array - T_body)。两条导热都为正才是三个节点。输出标记 simulated，科学状态 unverified。这不是飞行预测，也不是 Thermal Desktop。0 或 JSON 缺省时，方案 A 冻结身份仍是 `sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92`。写进本节只表示议题 #63 的第二切片已经写入。议题仍然开着。不写 Fixes #63。不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不开始暂缓的议题 #74。

`assumptions.conductance_network` 是可选对象。它只连接已经授权的节点：`array`、`body`，以及方案里已经有散热面时的 `radiator`。每条 `couplings` 写 `from`、`to` 和 `conductance_w_per_k`。导热单位 W/K，来源 assumed，范围 [0, 20]。对象还要有非空 `note`。0 的边在读入时丢掉。全部为 0 或没有正的边时，整个对象收成缺省，不进入冻结身份。缺省时两个稳态节点仍不交换热量，两条单项导热仍走原来的求解。同一对节点不能写两次。单项字段里已经写下的边不能再写进网络。没有散热面时不能写到 `radiator` 的边。正的帆板到散热面导热才由 Go 解这个网络。导体是 Q = G (T_i - T_j)，单位 W。没有视角系数，也没有辐射导体。这不是第三十一个授权因素，也不是任意 N 节点。样本瓦特不写入轨道账。

发表对照的两侧都有帆板到本体 0.04 W/K 和本体到散热面 1 W/K。网络一侧只多帆板到散热面 0.04 W/K。0.04 是假定圆整值。0.03 W/K 的本体高值差不到 1 K，所以 0.04 是六端都跨过 1 K 的最小 0.01 步。命令是 `go run ./cmd/sat compare --a configs/schemes/scheme-conductance-paths.json --b configs/schemes/scheme-conductance-network.json`。`difference_class` 是 scheme。`changed_inputs` 只有 `assumptions.conductance_network.couplings[0]` 的三个叶子。本体节点从 271.703093 / 274.746738 K 变为 273.031096 / 275.886106 K，差值 1.328003 K 与 1.139368 K。帆板节点从 304.195855 / 304.286505 K 变为 302.427273 / 302.679933 K，差值 -1.768582 K 与 -1.606571 K。散热节点从 239.817996 / 246.045721 K 变为 242.243634 / 248.139790 K，差值 2.425638 K 与 2.094069 K。`array_generation_w` 保持 43.728951 W，`power_margin_w` 保持 13.728951 W，四项地影焦耳差值为 0，都不写入 `unchanged_quantities`。0 或 JSON 缺省时，方案 A 冻结身份仍是 `sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92`。输出标记 simulated，科学状态 unverified。这不是飞行预测，也不是 Thermal Desktop。写进本节只表示议题 #63 的第三切片已经写入。议题仍然开着。不写 Fixes #63。不开始阶段 F，也不表示 SAT-REQ-007 已经满足。议题 #74 的第一切片和议题 #107 的覆盖与重访已经在主线上。这一切片不扩展它们。议题 #74 仍为后来的进程外发现开着。

### 帆板装填因子

每块帆板的 `packing_factor` 无量纲，范围是 (0, 1]。它写在帆板对象上，来源类别用该翼的 `source`。示例方案写 `assumed`。默认方案，包括方案 A 和方案 B，两翼都是 0.9。不改这一项时，已有对照的分类以及瓦特、温度和焦耳数与原先一致。

议题 [#43](https://github.com/leopold1989/indigit-sat/issues/43) 的授权参数是各翼共同的 `packing_factor`。默认方案有两翼，两翼的 `packing_factor` 必须相同。命令行把这一共同装填因子写成 `solar_arrays.packing_factor`。`changed_inputs` 列出 `solar_arrays[0].packing_factor` 与 `solar_arrays[1].packing_factor`。这是一个装填因子，不是两个独立数值。`compare-factor --factor array_packing_factor` 遵守 SAT-REQ-005：保持初态，只把这个共同装填因子换成另一份方案的装填因子。电池效率、太阳吸收率、红外发射率、宽度、高度、厚度、法向、中心、长度单位、来源类别、帆板指向，以及翼的数量，必须相同。装填因子相同则拒绝。只改其中一翼则拒绝。两翼装填因子变得不同则拒绝。说明文字不参与单因素分类。

这一装填因子进入帆板发电，比例是太阳常数乘平面面积乘 `cell_efficiency` 乘 `packing_factor` 乘入射余弦。它不是遮挡模型，也不是电池 I-V 曲线库。电热残差仍使用合成后的轨道平均 `bus_load_w`。发电表面的直射热残差按装填因子拆成电池区与基板区。默认基板太阳吸收率 0.4 低于电池区热系数 `solar_absorptance*(1-cell_efficiency)`，所以装填因子从 0.9 降到 0.7 时直射热变小，温度包络下降。这不是把少发的电功率加回热账。发电余量不作为热输入。地影样本的发电仍是 0 W，地影时长不使用装填因子，因此四项地影焦耳不随它改变。差值为 0 的量写入 `unchanged_quantities`。有差值的温度端留在对照表里。

示例初态是方案 A。另一取值来自 `scheme-array-packing-factor`：两翼 `packing_factor` 从 0.9 改为 0.7，来源仍是 assumed。`cell_efficiency` 保持 0.3，`solar_absorptance` 保持 0.92，宽度保持 0.4 m，高度保持 0.3 m，帆板指向保持 `body_fixed`。`array_generation_w` 从 43.728951 W 变为 34.011407 W，辅助输出里的 `generated_power_w` 与它相同，`power_margin_w` 从 13.728951 W 变为 4.011407 W。差值都是 -9.717545 W。绝对差至少 1 W 才发表这一单因素。合成的 `bus_load_w` 两侧都是 30 W，差值 0，不写入 `unchanged_quantities`。`array_temperature_envelope_low_k` 与 `array_temperature_envelope_high_k` 都从 305.188877 K 变为 298.993564 K，差值 -6.195313 K。本体节点两端差值为 0，写入 `unchanged_quantities`。两端都有差值，留在对照表里。这些温度和瓦特是 simulated。

四项地影焦耳差值为 0：`eclipse_load_energy_j`、`eclipse_generation_energy_j`、`battery_usable_energy_j`、`eclipse_energy_margin_j`。方案 A 在当前圆柱本影里地影时长为 0，前两项两侧都是 0.000000 J，后两项两侧都是 43200.000000 J。命令行用 `unchanged_quantities` 列出这四项，并写明差值为 0，不是变化。以方案 B 为初态再核一次时，地影时长大于 0，四项地影焦耳的差值仍是 0。该次核对里 `array_generation_w` 从 10.774676 W 变为 8.380304 W，`power_margin_w` 从 -19.225324 W 变为 -21.619696 W，差值都是 -2.394373 W。本体节点低值保持 205.973620 K、高值保持 275.017099 K，差值 0，写入 `unchanged_quantities`。帆板节点低值两侧缺失。帆板节点高值从 239.983356 K 变为 235.111710 K，差值 -4.871645 K，留在对照表。发表用的单因素命令仍以方案 A 为初态。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不改动已发表的成像访问序列。

电源适用域在圆轨道太阳同步近似、无历元和假定的 `nadir_body_axes` 之外，再写明：授权的无量纲装填因子是各翼共同的 `packing_factor`，来源 assumed，范围 (0, 1]，电池效率、太阳吸收率、宽度、高度、厚度和法向保持不变，这一装填因子缩放发电，不是遮挡模型，也不是电池 I-V 曲线库。热适用域再写明：共同装填因子同时进入发电和直射残差的电池区、基板区权重，所以可以移动温度包络；电热仍使用合成的 `bus_load_w`；发电余量不是热输入。

### 帆板太阳吸收率

每块帆板的 `solar_absorptance` 无量纲，范围是 [0, 1]。它写在帆板对象上，来源类别用该翼的 `source`。示例方案写 `assumed`。默认方案，包括方案 A 和方案 B，两翼都是 0.92。不改这一项时，已有对照的分类以及瓦特、温度和焦耳数与原先一致。这个字段是直射残差里电池区的 α_sc，也仍缩放未拆分的整面反照。直射残差是 `solar_absorptance*(1-cell_efficiency)*packing_factor` 加上 `substrate_solar_absorptance*(1-packing_factor)`，不再把吸收低于电转换的部分记 0。它不进入帆板发电。这里不另造热项，也不做视角系数或多节点网络。

议题 [#49](https://github.com/leopold1989/indigit-sat/issues/49) 的授权参数是各翼共同的 `solar_absorptance`。默认方案有两翼，两翼的 `solar_absorptance` 必须相同。命令行把这一共同吸收率写成 `solar_arrays.solar_absorptance`。`changed_inputs` 列出 `solar_arrays[0].solar_absorptance` 与 `solar_arrays[1].solar_absorptance`。这是一个吸收率，不是两个独立数值。`compare-factor --factor array_solar_absorptance` 遵守 SAT-REQ-005：保持初态，只把这个共同吸收率换成另一份方案的吸收率。电池效率、装填因子、红外发射率、宽度、高度、厚度、法向、中心、长度单位、来源类别、帆板指向，以及翼的数量，必须相同。吸收率相同则拒绝。只改其中一翼则拒绝。两翼吸收率变得不同则拒绝。说明文字不参与单因素分类。

发电、功率裕度或温度包络某一端的绝对差至少达到 1 W 或 1 K，才发表这一单因素。差值为 0 的发电、功率裕度、温度端和地影焦耳写入 `unchanged_quantities`。`illumination_sunlit_fraction`、`eclipse_duration_s`、轨道高度和合成的 `bus_load_w` 即使差值为 0 也不改写成不变。

先以方案 A 为初态。另一取值来自 `scheme-array-solar-absorptance`：两翼 `solar_absorptance` 从 0.92 改为 0.6，来源仍是 assumed。`cell_efficiency` 保持 0.3，`packing_factor` 保持 0.9，宽度保持 0.4 m，高度保持 0.3 m，帆板指向保持 `body_fixed`。命令是 `go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-solar-absorptance.json --factor array_solar_absorptance`。`array_generation_w` 保持 43.728951 W，辅助输出里的 `generated_power_w` 与它相同，`power_margin_w` 保持 13.728951 W。这三项差值都是 0，写入 `unchanged_quantities`。温度两端都超过 1 K，所以发表用方案 A，不改用方案 B，也不改高度、LTAN、面积、姿态或指向。`array_temperature_envelope_low_k` 与 `array_temperature_envelope_high_k` 都从 305.188877 K 变为 276.589009 K，差值 -28.599867 K。本体节点两端差值为 0，写入 `unchanged_quantities`。两端留在对照表。这些温度和瓦特是 simulated。合成的 `bus_load_w` 两侧都是 30 W，差值 0，不写入 `unchanged_quantities`。`illumination_sunlit_fraction` 两侧都是 1.000000，`eclipse_duration_s` 两侧都是 0.000000 s，差值都是 0，也不写入 `unchanged_quantities`。

四项地影焦耳差值为 0：`eclipse_load_energy_j`、`eclipse_generation_energy_j`、`battery_usable_energy_j`、`eclipse_energy_margin_j`。方案 A 在当前圆柱本影里地影时长为 0，前两项两侧都是 0.000000 J，后两项两侧都是 43200.000000 J。命令行用 `unchanged_quantities` 列出这四项，并写明差值为 0，不是变化。以方案 B 为初态再核一次时，地影时长为 2062.580341 s，大于 0，四项地影焦耳的差值仍是 0：`eclipse_load_energy_j` 两侧都是 61877.410238 J，`eclipse_generation_energy_j` 两侧都是 0.000000 J，`battery_usable_energy_j` 两侧都是 43200.000000 J，`eclipse_energy_margin_j` 两侧都是 -18677.410238 J。该次核对里 `array_generation_w` 保持 10.774676 W，`power_margin_w` 保持 -19.225324 W。本体节点低值保持 205.973620 K、高值保持 275.017099 K，差值 0，写入 `unchanged_quantities`。帆板节点低值两侧缺失。帆板节点高值从 239.983356 K 变为 217.494030 K，差值 -22.489326 K，留在对照表。日照分数两侧都是 0.644458，合成的 `bus_load_w` 两侧都是 30 W。这两项和地影时长即使差值为 0 也不写入 `unchanged_quantities`。发表用的单因素命令仍以方案 A 为初态。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不改动已发表的成像访问序列。

电源适用域再写明：各翼共同的 `solar_absorptance` 不缩放发电。热适用域再写明：这一吸收率是直射残差电池区的 α_sc，也缩放未拆分的整面反照。SAT-REQ-005 的 `array_solar_absorptance` 只改这一共同吸收率。

议题 [#55](https://github.com/leopold1989/indigit-sat/issues/55) 的授权参数是各翼共同的 `substrate_solar_absorptance`。默认方案有两翼，两翼必须相同。命令行把这一共同值写成 `solar_arrays.substrate_solar_absorptance`。`changed_inputs` 列出 `solar_arrays[0].substrate_solar_absorptance` 与 `solar_arrays[1].substrate_solar_absorptance`。无量纲，来源 assumed，范围 (0, 1]。默认两翼都是 0.4。这个 0.4 是假定的圆整值，低于电池区已有的 0.92，用来区分基板区，不是登记过的材料光谱。`compare-factor --factor array_substrate_solar_absorptance` 遵守 SAT-REQ-005：保持初态，只把这个共同值换成另一份方案的值。电池效率、装填因子、太阳吸收率、红外发射率、宽度、高度、厚度、法向、中心、长度单位、来源类别、帆板指向，以及翼的数量，必须相同。数值相同则拒绝。只改其中一翼则拒绝。两翼数值变得不同则拒绝。说明文字不参与单因素分类。

直射热残差是太阳常数乘平面面积乘太阳入射余弦，再乘 `solar_absorptance*(1-cell_efficiency)*packing_factor + substrate_solar_absorptance*(1-packing_factor)`。这与常见的两区写法一致。发电仍不乘太阳吸收率，所以残差不是功率账瓦特的补数。反照仍用整面 `solar_absorptance`，不拆分，也不乘 `(1-cell_efficiency)`。授权范围内系数非负，不再把负残差记 0。文献只告知残差写法，不是已接受的科学输入。

先以方案 A 为初态。另一取值来自 `scheme-array-substrate-solar-absorptance`：两翼从 0.4 改为 0.9，来源仍是 assumed。`cell_efficiency` 保持 0.3，`packing_factor` 保持 0.9，`solar_absorptance` 保持 0.92，宽度保持 0.4 m，高度保持 0.3 m。命令是 `go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-substrate-solar-absorptance.json --factor array_substrate_solar_absorptance`。两端绝对差都至少 1 K，瓦特差值为 0，所以发表用方案 A，不改高度、LTAN、面积、装填因子、电池效率、帆板太阳吸收率或负载。`array_generation_w` 保持 43.728951 W，`power_margin_w` 保持 13.728951 W，写入 `unchanged_quantities`。`array_temperature_envelope_low_k` 与 `array_temperature_envelope_high_k` 都从 305.188877 K 变为 311.167843 K，差值 5.978967 K。本体节点两端差值为 0，写入 `unchanged_quantities`。四项地影焦耳差值为 0，写入 `unchanged_quantities`。`illumination_sunlit_fraction`、`eclipse_duration_s` 和合成的 `bus_load_w` 即使差值为 0 也不写入 `unchanged_quantities`。这些数字是 simulated。科学状态保持 unverified。

电源适用域再写明：共同的 `substrate_solar_absorptance` 不缩放发电。热适用域再写明：它只进入直射残差的基板区。SAT-REQ-005 的 `array_substrate_solar_absorptance` 只改这一共同值。发表要求温度包络两端的绝对差都至少 1 K；瓦特量若同时移动，绝对差也至少 1 W。

`assumptions.solar_declination_rad` 单位 rad，来源示例为 assumed。默认方案，包括方案 A 和方案 B，都是 0。它进入已经写下的 LTAN β 公式，不是精密星历，不由日期算出，也不引入历元。

议题 [#45](https://github.com/leopold1989/indigit-sat/issues/45) 的授权参数是这一赤纬的数值。路径是 `assumptions.solar_declination_rad.value`。`compare-factor --factor solar_declination` 遵守 SAT-REQ-005：保持初态，只把这个数值换成另一份方案的数值。单位必须同为 rad，来源类别必须相同。数值相同则拒绝。`changed_inputs` 只有这一条路径。高度、LTAN、姿态、帆板指向、帆板与散热几何、电池效率、装填因子和光学属性保持初态。说明文字不参与单因素分类。

先以方案 A 为初态。另一取值来自 `scheme-solar-declination`：赤纬从 0 rad 改为 0.4 rad，来源仍是 assumed。0.4 rad 不是测量，也不是某一历日。命令是 `go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-solar-declination.json --factor solar_declination`。`array_generation_w` 从 43.728951 W 变为 42.489233 W，`power_margin_w` 从 13.728951 W 变为 12.489233 W，差值都是 -1.239718 W。绝对差至少 1 W，所以发表用方案 A，不改高度、LTAN 或姿态。`illumination_sunlit_fraction` 两侧都是 1.000000，差值 0。`eclipse_duration_s` 两侧都是 0.000000 s，差值 0。这两项不写入 `unchanged_quantities`。四项地影焦耳差值为 0，写入 `unchanged_quantities`：`eclipse_load_energy_j` 与 `eclipse_generation_energy_j` 两侧都是 0.000000 J，`battery_usable_energy_j` 与 `eclipse_energy_margin_j` 两侧都是 43200.000000 J。合成的 `bus_load_w` 两侧都是 30 W，差值 0，因为两段负载都是 30 W，而且日照分数没有移动；它也不写入 `unchanged_quantities`。`body_temperature_envelope_low_k` 从 255.729250 K 变为 256.337661 K，差值 0.608411 K，留在对照表，不写入 `unchanged_quantities`。`body_temperature_envelope_high_k` 从 260.176601 K 变为 265.271286 K，差值 5.094685 K。`array_temperature_envelope_low_k` 与 `array_temperature_envelope_high_k` 都从 305.188877 K 变为 303.002463 K，差值 -2.186414 K。两端都有差值，留在对照表。这些数字是 simulated。

以方案 B 为初态再核一次时，不改发表用的方案文件，也不改高度或 LTAN。日照分数从 0.644458 变为 0.646103，差值 0.001645。地影时长从 2062.580341 s 变为 2053.036056 s，差值 -9.544285 s。这两项仍不写入 `unchanged_quantities`。`eclipse_load_energy_j` 从 61877.410238 J 变为 61591.081691 J，差值 -286.328547 J。`eclipse_energy_margin_j` 从 -18677.410238 J 变为 -18391.081691 J，差值 286.328547 J。地影发电仍是 0 J，可用能量仍是 43200.000000 J，这两项写入 `unchanged_quantities`。`array_generation_w` 从 10.774676 W 变为 11.423648 W，`power_margin_w` 从 -19.225324 W 变为 -18.576352 W，差值都是 0.648972 W。本体节点低值保持 205.973620 K，差值 0，写入 `unchanged_quantities`。本体节点高值从 275.017099 K 变为 275.253827 K，差值 0.236727 K，留在对照表。帆板节点低值两侧缺失。帆板节点高值从 239.983356 K 变为 243.518112 K，差值 3.534756 K，留在对照表。两段负载仍都是 30 W，所以日照分数虽然移动，合成的 `bus_load_w` 仍是 30 W，差值 0，不写入 `unchanged_quantities`。合成公式不改。发表用的单因素命令仍以方案 A 为初态。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不改动已发表的成像访问序列。

环境适用域在圆轨道太阳同步近似、无历元和假定的 `nadir_body_axes` 之外，再写明：假定的 `solar_declination_rad` 单位 rad，进入已有的 LTAN β 映射，不是带日期的季节，不是精密星历，也不是历元；SAT-REQ-005 的 `solar_declination` 只改 `assumptions.solar_declination_rad.value`。

`assumptions.albedo` 无量纲，来源 assumed，范围是 [0, 1]。默认方案，包括方案 A 和方案 B，都是 0.3。不改这一项时，已有对照的分类以及瓦特、温度和焦耳数与原先一致。这个字段已经进入该面所在节点的稳态包络里各面在日照样本上的反照吸收，反照项还乘该面朝向天底的分量。这里不另造热项。

议题 [#51](https://github.com/leopold1989/indigit-sat/issues/51) 的授权参数是假定地球反照率的数值。路径是 `assumptions.albedo.value`。`compare-factor --factor albedo` 遵守 SAT-REQ-005：保持初态，只把这个数值换成另一份方案的数值。单位和来源类别必须相同，数值必须在 [0, 1]。数值相同则拒绝。`changed_inputs` 只有这一条路径。太阳常数、地球红外通量、几何、光学属性和负载保持初态。说明文字不参与单因素分类。

示例初态是方案 A。另一取值来自 `scheme-albedo`：反照率从 0.3 改为 0.5，来源仍是 assumed。命令是 `go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-albedo.json --factor albedo`。`array_generation_w` 保持 43.728951 W，`power_margin_w` 保持 13.728951 W，差值都是 0，写入 `unchanged_quantities`。温度两端都超过 1 K：`body_temperature_envelope_low_k` 从 255.729250 K 变为 257.876561 K，差值 2.147312 K；`body_temperature_envelope_high_k` 从 260.176601 K 变为 262.217358 K，差值 2.040757 K。帆板节点两端差值为 0，写入 `unchanged_quantities`。这些温度留在对照表。四项地影焦耳差值为 0，写入 `unchanged_quantities`。`illumination_sunlit_fraction`、`eclipse_duration_s` 和合成的 `bus_load_w` 即使差值为 0 也不写入 `unchanged_quantities`。这些数字是 simulated。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不改动已发表的成像访问序列。

热适用域再写明：假定反照率已经缩放日照样本上的反照吸收；SAT-REQ-005 的 `albedo` 只改 `assumptions.albedo.value`。

`assumptions.earth_ir_w_m2` 单位 W/m2，来源 assumed，值必须大于或等于 0。默认方案，包括方案 A 和方案 B，都是 230 W/m2。不改这一项时，已有对照的分类以及瓦特、温度和焦耳数与原先一致。这个字段已经进入该面所在节点的稳态包络里各面的地球红外吸收，吸收项还乘该面的红外发射率和朝向天底的分量，在日照与地影样本上都计入。这里不另造热项，也不做视角系数或多节点网络。

议题 [#52](https://github.com/leopold1989/indigit-sat/issues/52) 的授权参数是假定地球红外通量的数值。路径是 `assumptions.earth_ir_w_m2.value`。`compare-factor --factor earth_ir` 遵守 SAT-REQ-005：保持初态，只把这个数值换成另一份方案的数值。单位和来源类别必须相同。数值相同则拒绝，非正数值也拒绝。`changed_inputs` 只有这一条路径。太阳常数、反照率、几何、光学属性和负载保持初态。说明文字不参与单因素分类。

示例初态是方案 A。另一取值来自 `scheme-earth-ir`：通量从 230 W/m2 改为 100 W/m2，来源仍是 assumed。本体和帆板红外计入同一包络之后，拆成两个节点之后，100 W/m2 在方案 A 本体节点两端绝对差都至少 1 K，重新发表。命名工况里的 100 W/m2 与 300 W/m2 不改。命令是 `go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-earth-ir.json --factor earth_ir`。先试方案 A：改为 100 W/m2 后温度两端绝对差都至少 1 K，所以不改用方案 B，也不改高度、LTAN 或反照率。`array_generation_w` 保持 43.728951 W，`power_margin_w` 保持 13.728951 W，差值都是 0，写入 `unchanged_quantities`。`body_temperature_envelope_low_k` 从 255.729250 K 变为 254.051166 K，差值 -1.678083 K；`body_temperature_envelope_high_k` 从 260.176601 K 变为 258.584164 K，差值 -1.592437 K。帆板节点两端差值为 0，写入 `unchanged_quantities`。发表对照改回 100 W/m2。这些温度留在对照表。四项地影焦耳差值为 0，写入 `unchanged_quantities`。`illumination_sunlit_fraction`、`eclipse_duration_s` 和合成的 `bus_load_w` 即使差值为 0 也不写入 `unchanged_quantities`。这些数字是 simulated。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不改动已发表的成像访问序列。

热适用域再写明：假定地球红外通量已经缩放各面的地球红外吸收；SAT-REQ-005 的 `earth_ir` 只改 `assumptions.earth_ir_w_m2.value`。

显示坐标不是权威。glTF 为 Y 轴向上，变换是 glTF (x, y, z) = (本体 x, −本体 z, 本体 y)，因此 glTF +Y 对应假定天顶。顶点用 float32，单位 m。文件元数据的 `scientific_status` 为 unverified，`output_marking` 为 simulated，`geometry_authority` 为 `parametric_scheme`。

### 时间

本切片没有历元，也不使用 UTC、TT、TDB、UT1 或 CCSDS 时间码。时间只包括下面三项。

升交点地方时：

- 字段是 `orbit.nodal_local_time_h`。
- `node_kind` 只能是 `ltan`。`ltan` 表示升交点地方时 LTAN。
- 单位词 `h`，值在 [0, 24)。
- 示例方案里这个小时的 `source` 是 `assumed`。
- `pending`、`ltdn` 以及其他词都拒绝。
- 运行和对照命令打印 `node_kind: ltan`。小时那一行的标记是 `ltan`，不再使用 `pending`。
- 这个小时进入的就是估算里原来的升交公式槽。β 的映射打印为 `beta_mapping: ltan`。

β 使用估算里已经写下的式子，不是另行核对过的轨道结论：

- sin β = cos δ sin i sin(Ω−α) + sin δ cos i。
- Ω−α = (LTAN 的小时数 − 12) × π/12。
- δ 是 `assumptions.solar_declination_rad`。示例方案里它是 `assumed`，不由日期算出。默认方案保持 0 rad。议题 [#45](https://github.com/leopold1989/indigit-sat/issues/45) 的单因素只改 `assumptions.solar_declination_rad.value`。0.4 rad 仍是假定值，不是测量，也不是某一历日。不引入历元。

降交点地方时：

- LTDN 表示降交点地方时。
- 它不是方案字段。`node_kind` 不接受 `ltdn`。
- 派生说明：圆轨道太阳同步轨道上，降交点地方时与升交点地方时通常约差 12 小时。这句话不是另一项冻结输入，也不是已经科学核对的结论。估算不并行计算 LTDN。把降交小时放进上面的 LTAN 槽时，角度会再差约 12 小时，β 变号；本切片拒绝这种输入，不算那一支。

轨道内的时间：

- 平均运动 n = √(μ / a³)，周期 2π/n，单位 s。
- 发表用的轨道平均每轨 360 个固定样本。时间细化再用 720 个样本，并记录绝对差。两者都是方法参数，不是精度门。
- 第 i 个样本的 ψ = −π + (i + 0.5) × 2π/N。发表路径的 N 是 360，细化路径的 N 是 720。i 从 0 到 N−1。
- 方案对照使用同一组 ψ。这是共享采样时刻。它不是 UTC，本切片也没有历元。高度不同时轨道周期可以不同，对照仍对齐 ψ，而不是对齐一条绝对时间轴。
- |ψ| 大于 π − φ 时记为地影内。φ 是圆柱本影半角，cos φ = √(h (2R + h)) / (a cos β)。无半影，无大气。β 的符号不改变这个地影分数。这些是估算的定义，结果标记为 simulated。

可选地影参考不进入上面的式子，也不进入方案字段或冻结身份。`sat reference-eclipse` 另读一份记录：Orekit 13.1.10 的 EclipseDetector，模式 withUmbra，角裕度 0。遮挡体扁率设为 0，半径用方案里的地球半径，所以仍是球。太阳半径用 Orekit 的 SUN_RADIUS，即 6.957e8 m，距离用 IAU 2012 天文单位 149597870700 m，方向固定在自建惯性系的 +X。有限日面半径使参考影子成为圆锥本影。传播是偏心率为 0 的开普勒圆轨道，倾角只在写入根数时用与本仓库相同的 J2 太阳同步式算一次，传播不再加 J2。升交点赤经等于 (LTAN 的小时数 − 12) 乘 π/12。没有历元，没有太阳星历。事件检测用默认最大检查间隔 600 s、阈值 1e-6 s。记录只覆盖方案 A 和方案 B 在赤纬为 0 时的轨道。别的轨道拒绝，不另算参考时长。夹具字节的 SHA-256 必须与 `configs/reference/SHA256SUMS` 和 Go 里记下的散列一致，否则拒绝。方案 A 两侧都是 0.000000 s。方案 B 已发表圆柱本影是 2062.580341 s，参考圆锥本影是 2053.227009 s，参考减已发表是 -9.353332 s。同一次运行里的圆柱检测器只核对几何，方案 B 上它在 6 位小数与已发表时长相同，不进入对照列。参考时长不写回 `eclipse_duration_s`、`illumination_sunlit_fraction` 或能量账。差值为 0 也不把这几项或合成的 `bus_load_w` 写成不变。这份报告没有温度端。标记仍是 simulated，科学状态仍是 unverified。这不是阶段 F，也不是飞行预测。

### 作用点

下面只说明本切片这些量写在哪个参考系、作用在哪里、用什么单位。所有者是方案里写出该量的字段或表面。输出仍是 simulated 或保持其 `source`，科学状态仍是 unverified。

- 轨道高度：从方案里的球地球半径量到圆轨道半径，单位 m。
- LTAN：升交点的地方时，单位 h。不是降交点，也不是星上时钟。
- 太阳赤纬：方案里的 `assumptions.solar_declination_rad`，单位 rad，来源示例为 assumed。它进入已有的 LTAN β 公式。单因素 `solar_declination` 只改这个数值。它不是精密星历，不由日期算出，也没有历元。
- 本体尺寸、表面中心和法向：本体坐标，单位 m；法向无量纲。进入发电和热估算之前，法向先按 `assumptions.attitude_mode` 写进假定的 `nadir_body_axes`。发电表面再按 `assumptions.array_pointing` 选择入射法向。`body_fixed` 保持上一步的法向。`sun_facing` 在每个 ψ 换成该坐标里的太阳方向。发电只取该法向朝向太阳的一侧，所有者是标成发电的帆板。发电用的面积是该帆板的 `width_m` 乘 `height_m`，单位 m²。单因素只改各翼共同的 `width_m`，单位 m，高度保持初态。电池效率 `cell_efficiency` 无量纲，来源 assumed，默认两翼都是 0.3。单因素 `array_cell_efficiency` 只改各翼共同的这一效率。装填因子 `packing_factor` 无量纲，来源 assumed，范围 (0, 1]，默认两翼都是 0.9。单因素 `array_packing_factor` 只改各翼共同的这一装填因子。帆板太阳吸收率 `solar_absorptance` 无量纲，来源 assumed，默认两翼都是 0.92。单因素 `array_solar_absorptance` 只改各翼共同的这一吸收率。它是直射残差里电池区的 α_sc，也仍缩放未拆分的整面反照，不进入发电。基板太阳吸收率 `substrate_solar_absorptance` 无量纲，来源 assumed，范围 (0, 1]，默认两翼都是 0.4。单因素 `array_substrate_solar_absorptance` 只改各翼共同的这一值。它只进入直射残差的基板区，不进入发电。本体面和散热面不因帆板指向改法向。
- 太阳方向：本体坐标，见上文。
- 日照负载：方案里的日照区间功率，单位 W，所有者是 `assumptions.sunlit_load_w`，来源示例为 assumed。它不是瓦特端口。
- 轨道平均负载：派生的 `bus_load_w`，单位 W，标记 simulated。它等于日照负载乘已发表的日照分数，再加上地影负载乘地影分数。功率裕度是轨道平均发电减去这个合成负载。它不是第三个假定输入。
- 地影负载：方案里的地影区间功率，单位 W，所有者是 `assumptions.eclipse_load_w`。地影焦耳只使用它。它不是瓦特端口；它通过合成后的 `bus_load_w` 影响瓦特账和温度包络。
- 蓄电池：方案里的能量容量，单位 J，作用在一次地影区间。可用比例无量纲。地影负载抽取、地影发电、可用能量和余量的单位是 J，所有者分别是 `assumptions.eclipse_load_w`、发电帆板和 `assumptions.battery`。它们不进入瓦特合计。
- 温度：默认是两个稳态节点，单位 K。帆板节点拥有帆板平面，本体节点拥有暴露本体面和散热面。每个节点用自己的温度做 εAσT⁴。默认这两个节点不交换热量。可选 `assumptions.body_radiator_conductance_w_per_k` 大于 0 时，散热面成为第三个稳态节点，耦合是 Q = G (T_body - T_radiator)，单位 W，G 的单位是 W/K。没有视角系数。0 或 JSON 缺省时散热面仍留在本体节点。可选 `assumptions.array_body_conductance_w_per_k` 大于 0 时，帆板节点与本体节点按 Q = G (T_array - T_body) 耦合，没有视角系数，也没有辐射导体。0 或 JSON 缺省时帆板节点仍不交换热量。两条导热都为正时才是三个节点。方案还可以发表 `assumptions.conductance_network`，只连接这三个已授权节点；缺省或全部为 0 时不改变上面的路径。正的帆板到散热面导热才解这个网络。这不是第三十一个授权因素。遮挡本体面不计入。帆板只用已有的一面平面。散热面面积是 `width_m` 乘 `height_m`，单位 m²。这不是一般热网络，也不是飞行预测，也不是 Thermal Desktop。散热面积单因素只改第一块散热面的 `width_m`，单位 m，高度保持初态。同一块面的 `ir_emissivity` 无量纲，同时用于热辐射和地球红外吸收；发射率单因素只改 `radiators[0].ir_emissivity`，默认 0.85。帆板平面面积进入吸收热残差，所以发电面积的单因素可以改变温度包络。发电表面的热残差还减去使用 `cell_efficiency` 与 `packing_factor` 的电功率，所以共同电池效率或共同装填因子也可以改变温度包络。发电表面吸收的太阳已经乘该面的 `solar_absorptance`，所以共同帆板太阳吸收率也可以改变温度包络，但不改变发电。电热残差仍使用合成后的轨道平均 `bus_load_w`，发电余量不是热输入。缺温度保持缺失，不写成 0 K。

### 对照量的标记

| 输出名 | 单位 | 标记 |
|---|---|---|
| `illumination_sunlit_fraction` | 1 | simulated。日照时间分数，等于 1 减地影分数 |
| `eclipse_duration_s` | s | simulated。每轨地影时长，等于地影分数乘周期 |
| `power_margin_w` | W | simulated。轨道平均发电减去合成的 `bus_load_w`。不含蓄电池，也不加地影焦耳 |
| `bus_load_w` | W | simulated。日照负载与地影负载按 `illumination_sunlit_fraction` 合成的轨道平均。默认两段都是 30 W 时仍是 30 W |
| `eclipse_load_energy_j` | J | simulated。地影区间负载抽取，等于 `assumptions.eclipse_load_w` 乘几何地影时长。不使用日照负载。默认两段负载都是 30 W 时，数值与原先一致。不进入瓦特合计 |
| `eclipse_generation_energy_j` | J | simulated。地影区间发电。当前模型的地影样本为 0 W，所以这项为 0 J |
| `battery_usable_energy_j` | J | simulated。假定容量乘假定可用比例再乘假定充放电效率。默认效率是 1 |
| `eclipse_energy_margin_j` | J | simulated。可用能量加地影发电再减负载抽取。不进入 `power_margin_w` |
| `eclipse_verdict` | `carries` 或 `deficit` | simulated。余量大于或等于 0 为 carries，小于 0 为 deficit |
| `body_temperature_envelope_low_k`、`body_temperature_envelope_high_k` | K | simulated。本体节点稳态包络的低值和高值。所有者 `body_node`。默认路径上暴露本体面和散热面的红外发射计入这一节点。可选导热为正时，本体节点只保留暴露本体面 |
| `array_temperature_envelope_low_k`、`array_temperature_envelope_high_k` | K | simulated。帆板节点稳态包络的低值和高值。所有者 `array_node`。帆板只用已有的一面平面。可以缺失，不写成 0 K |
| `radiator_temperature_envelope_low_k`、`radiator_temperature_envelope_high_k` | K | simulated。只在可选本体到散热面导热为正时列出。所有者 `radiator_node`。导热为 0 的一侧缺失，不写成 0 K，也不写入 unchanged_quantities |
| glTF 元数据 | m（顶点） | `scientific_status` 为 unverified，`output_marking` 为 simulated |

方案的 `scientific_status` 只能是 `unverified`。`output_marking` 只能是 `simulated`，表示计算输出的标记，不把输入来源改成 simulated。

### 能量与功率账本

命令行把光照、地影、帆板发电、合成后的轨道平均负载、功率裕度和温度包络组成一份账。每一项都有名称、上表里的单位词和符号。账本上的数标记为 simulated。辅助输出里的日照负载和地影负载保留方案自己的 `source`。辅助输出里的 `bus_load_w` 是合成结果，标记 simulated。账本里的对应端口也是 simulated。

功率以送入母线为正。

| 名称 | 单位 | 角色 | 符号 | 所有者 |
|---|---|---|---|---|
| `illumination_sunlit_fraction` | 1 | `context` | `not_in_power_total` | 环境。日照时间分数，不进入瓦特合计 |
| `eclipse_duration_s` | s | `context` | `not_in_power_total` | 环境。每轨地影时长，不进入瓦特合计 |
| `array_generation_w` | W | `power_port` | `positive_supply` | 标成发电的帆板。轨道平均电功率 |
| `bus_load_w` | W | `power_port` | `negative_draw` | `composed.bus_load_w`。账本记合成轨道平均负载的相反数 |
| `power_margin_w` | W | `system_total` | `sum_of_power_ports` | 账本。只等于各 `power_port` 之和 |
| `body_temperature_envelope_low_k`、`body_temperature_envelope_high_k` | K | `thermal` | `not_in_power_total` | `body_node`。本体节点稳态包络，不进入瓦特合计 |
| `array_temperature_envelope_low_k`、`array_temperature_envelope_high_k` | K | `thermal` | `not_in_power_total` | `array_node`。帆板节点稳态包络，不进入瓦特合计 |
| `radiator_temperature_envelope_low_k`、`radiator_temperature_envelope_high_k` | K | `thermal` | `not_in_power_total` | `radiator_node`。只在可选导热为正时列入账本。不进入瓦特合计。缺值不写成 0 K |

系统功率合计只加角色为 `power_port` 的项。`power_margin_w` 就是这个合计，不再加一次。光照、地影和温度不是瓦特端口。轨道平均功率已经覆盖一个交点周期，账本不再另列同一功率的焦耳数。地影区间的焦耳收支写在账本旁边，角色是 `eclipse_joule`，不加入这个合计。辅助输出里的容量和可用比例保留方案自己的 `source`；算出来的地影焦耳标记为 simulated。辅助输出和对照表里的同名功率是这一账的视图，不另外加入合计。缺温度保持缺失，不写成 0 K，也不改功率合计。

热模型里的电功率残差只进入热流。它不是账本上的第二个发电端口。

### 适用域

环境、几何、姿态、帆板指向、电源、蓄电池和热各自写一行适用域。每一行至少包括 `circular SSO approximation`、`no epoch` 和 `assumed nadir_body_axes`，并写上该模型在本切片已经声明的简化：圆轨道、球地球、圆柱本影、无半影、无大气、无精密星历、固定样本轨道平均、两个稳态节点且节点之间不交换热量、暴露本体面和散热面计入本体节点、帆板计入帆板节点、遮挡面不计入、帆板不另造背面发射率。姿态一行再写明两个模式词、固定旋转、每个 ψ 用同一个旋转、无积分、无角速度、无控制力矩，以及网格仍在本体坐标。帆板指向一行再写明 `body_fixed` 与 `sun_facing`、每个 ψ 用太阳方向替换发电法向、两翼独立、无共用铰链、无驱动积分、无角速度、无作动力矩、表面中心不移动、本体面和散热面不改指向，以及网格仍用存储法向。电源一行写明轨道平均瓦特没有蓄电池项，地影样本仍贡献 0 W，这些瓦特也不再写成焦耳，`power_margin_w` 减去合成的 `bus_load_w`，`bus_load_w` 等于 `assumptions.sunlit_load_w` 乘已发表的日照分数再加 `assumptions.eclipse_load_w` 乘地影分数，这两段负载都不是瓦特端口、只通过合成负载改变功率裕度、都不改变发电，并写明发电表面的平面面积是 `width_m` 乘 `height_m`、授权尺寸是各翼共同的宽度且高度保持不变、这一面积是发电的几何输入、授权的无量纲电池效率是各翼共同的 `cell_efficiency` 且来源 assumed、它缩放发电而不是温度相关效率或电池 I-V 曲线库、授权的无量纲装填因子是各翼共同的 `packing_factor` 且来源 assumed、范围 (0, 1]、它缩放发电而不是遮挡模型或电池 I-V 曲线库。授权的无量纲帆板太阳吸收率是各翼共同的 `solar_absorptance`，来源 assumed，默认 0.92；它不缩放发电。授权的无量纲基板太阳吸收率是各翼共同的 `substrate_solar_absorptance`，来源 assumed，范围 (0, 1]，默认 0.4；它只进入直射残差的基板区，不缩放发电。蓄电池一行写明地影区间的焦耳收支在账本旁边，负载抽取使用 `assumptions.eclipse_load_w` 且不使用日照负载，默认方案里两段负载都是 30 W 因而合成的 `bus_load_w` 仍是 30 W，0 J 的地影发电、假定可用比例，以及余量不加入 `power_margin_w`，地影负载只通过合成负载影响瓦特账。授权的可用比例是 `assumptions.battery.usable_fraction.value`，来源 assumed，范围 (0, 1]，默认 0.8；`battery_usable_fraction` 只改这一数值并保持能量容量和充放电效率；它已经缩放可用能量，不进入瓦特账，也不进入温度包络。授权的充放电效率是 `assumptions.battery.charge_discharge_efficiency.value`，来源 assumed，范围 (0, 1]，默认 1；现有账只有可用能量这一处可以乘入它，所以充电与放电合成一个因素；`battery_charge_discharge_efficiency` 只改这一数值并保持能量容量和可用比例；它已经缩放可用能量，不进入瓦特账，也不进入温度包络；发表要求可用能量和地影能量余量的绝对差都至少 1 J。热一行再写明平面面积是 `width_m` 乘 `height_m`、授权尺寸是第一块散热面的宽度且高度保持不变、吸收使用同一面积、第一块散热面的 `ir_emissivity` 同时用于该面的热辐射和地球红外吸收、温度包络是这两项的净结果、授权光谱属性只改 `radiators[0].ir_emissivity` 并保持太阳吸收率、宽度、高度和法向、发电不使用散热面积、电热残差使用合成的 `bus_load_w`、日照负载和地影负载都不是热端口且只通过这一合成负载进入温度包络、发电表面的热残差是吸收的太阳功率减去使用 `cell_efficiency` 与 `packing_factor` 的电功率、共同电池效率或共同装填因子因此可以移动温度包络、发电表面吸收的太阳已经乘该面的 `solar_absorptance` 所以共同帆板太阳吸收率可以移动温度包络但不改变发电、吸收低于电转换时残差记 0、发电余量不是热输入、无涂覆库、无多节点热网络、无视角系数、无相互遮挡。环境一行再写明：假定的 `solar_declination_rad` 单位 rad，进入已有的 LTAN β 映射，不是带日期的季节，不是精密星历，也不是历元；SAT-REQ-005 的 `solar_declination` 只改 `assumptions.solar_declination_rad.value`。这是工程记录，不是领域评审通过，也不把已登记文献变成验证参考。

### 成像访问演示

议题 [#34](https://github.com/leopold1989/indigit-sat/issues/34) 的采样序列使用上面已经列出的单位词：角用 rad，时长用 s，位置用 m，功率用 W。它不新增单位词，也不把目标写进冻结方案。访问 JSON 的来源是 assumed。序列的计算量标记 simulated。科学状态仍是 unverified。

轨道几何帧 F 只用于这一次演示。原点在球地球中心。+X 从地心指向 ψ = 0 的卫星。+Z 是天底指向时的本体 +Y。+Y = +Z × +X。这不是 GCRF、ITRF、TEME 或地固坐标，也没有历元。目标固定在这个帧里，不随地球自转。合同里的本体 +X 仍是假定沿迹轴。ψ 仍从轨道正午量起，公式仍是环境包那一条。

本体姿态和相机万向架是两个量。万向架角限制在假定限度内，单位 rad。超出的部分写成本体相对巡航姿态的转角，单位 rad。二者都在假定时长里插值，单位 s。没有角速度，没有控制力矩。

`sample_generation_w` 和 `sample_power_margin_w` 是该 ψ 的瞬时量，单位 W，标记 simulated。功率裕度等于该样本发电减去当时的日照负载或地影负载。同一 ψ 的巡航姿态另给一组对照，差值来自本体旋转后的帆板法向。万向架不转帆板。这些瓦特不是轨道平均账本，也不加入 `power_margin_w`。

视线与球地球的交点和视场足迹单位是 m，标记 simulated。`footprint_resolution` 只能是 missing。视场半角只用于画这个足迹，不把它写成已验证的地面采样距离。地面格网是示意，标记 simulated，不是测量影像。

目标处太阳高度是球地球上、沿用已有太阳方向的几何高度，单位 rad，标记 simulated。低于假定阈值，或高度不大于 0，都写成几何可达但光照差。这不是测量辐照。

写进本节不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

### 命名工况

议题 [#56](https://github.com/leopold1989/indigit-sat/issues/56) 不增加方案字段。三份工况只改已经授权的因素，假定值的来源类别保持 `assumed`。合成量 `bus_load_w` 仍是 simulated。`difference_class` 写成 `named_case`，不写成 `single_factor`，也不写成同时改高度和 LTAN 时的 `scheme`。

| 工况 | 初态 | 改变的因素和假定值 |
|---|---|---|
| `hottest`（最热） | scheme-a | `radiators[0].ir_emissivity` 0.5；`radiators[0].width_m` 0.25 m；`radiators[0].solar_absorptance` 0.6；各翼 `width_m` 0.8 m；`cell_efficiency` 0.2；`solar_absorptance` 1；`substrate_solar_absorptance` 0.9；`assumptions.albedo.value` 0.5；`assumptions.earth_ir_w_m2.value` 300 W/m2；`assumptions.sunlit_load_w.value` 60 W |
| `coldest`（最冷） | scheme-a | `radiators[0].ir_emissivity` 0.95；`radiators[0].width_m` 1 m；`radiators[0].solar_absorptance` 0.05；各翼 `width_m` 0.2 m；`cell_efficiency` 0.4；`packing_factor` 0.7；`solar_absorptance` 0.6；`substrate_solar_absorptance` 0.2；`assumptions.albedo.value` 0.1；`assumptions.earth_ir_w_m2.value` 100 W/m2 |
| `unpowered`（整轨断电） | scheme-b | `assumptions.sunlit_load_w.value` 0 W；`assumptions.eclipse_load_w.value` 0 W |

最热不改装填因子，也不改地影负载。在它选用的吸收率与效率下，基板太阳吸收率 0.9 高于电池区热系数 0.8，降低装填因子会升温，与默认系数下已发表的降温对照不同号，所以这一因素不进入该工况。方案 A 的地影时长为 0，地影负载不会进入合成负载或地影焦耳。整轨断电不关发电：没有授权因素表达帆板断电。直射残差、反照和发电公式都不因工况而改变。派生方案的编号是初态编号加 `-case-` 再加工况编号。科学状态保持 unverified。写进本节不等于议题关闭，也不开始阶段 F。

### 发射约束

议题 [#104](https://github.com/leopold1989/indigit-sat/issues/104)。可选对象 `launch`。缺省或空时不进入冻结身份，也不进入能量/功率账本，也不是 SAT-REQ-005 的授权因素。方案 A 与方案 B 不写这个对象，冻结身份保持原样。

写上时必须同时给出说明、质量、矩形包络和入轨假定。`launch.mass_kg` 的单位词是 `kg`，数值大于 0，来源用已有的五类词。`launch.envelope_m` 的单位词是 `m`，三条边都是大于 0 的有限长度，来源同样用这五类词。这是已发表的矩形包络，不是算出的收纳外形，也不是整流罩适配。`launch.injection.altitude_m` 的单位词是 `m`，数值大于 0。`launch.injection.nodal_local_time_h` 的单位词是 `h`，`node_kind` 只能是 `ltan`，取值 [0, 24)。LTDN 不是入轨约束输入。

`sat launch-constraint` 把这些已发表字段打出来，并与同一方案的 `orbit.altitude_m`、`orbit.nodal_local_time_h` 做精确相等比较。两个数都相同则 `injection_consistency` 是 `consistent`，`disagreement` 是 `none`。否则是 `inconsistent`，`disagreement` 列出 `altitude_m`、`ltan` 或二者。没有容差。方案轨道不被改写。报告写明 `orbit_inputs: not_rewritten`、`energy_ledger: not_entered`、`authorized_factors: not_added`、`mass_properties: missing`。

本切片没有登记到可引用的运载包络，示例保持 `assumed`：质量 8 kg，包络 0.3 m、0.2 m、0.4 m。输出标记 simulated，科学状态 unverified。这不是火箭飞行，也不是运载选型。质量、质心和惯量仍不在这里冻结。

### 同一假定区域的覆盖与重访

议题 [#107](https://github.com/leopold1989/indigit-sat/issues/107)。`sat coverage` 读取至少两份已经写下的成像访问。第 n 个方案配第 n 份访问。沿轨角 `target_orbit_angle_rad` 与跨轨角 `target_cross_track_rad` 必须相同，单位 rad，来源 assumed。这是同一个假定区域，在各自的轨道几何帧里。不是地名，也没有历元。报告只抄已经发表序列里的 `geometry_reachable`、光照判定和目标太阳高度。太阳高度单位 rad，标记 simulated。`coverage` 在几何可达时是 `covered`，否则是 `not_covered`。`coverage_count` 是 `covered` 的份数。访问夹具没有重访间隔，所以 `revisit_interval_s` 是 missing，单位 s，来源 missing。不从 `orbit.period_s`、TLE 或公开星历目录推导。方案轨道的高度和升交点地方时 LTAN 只按方案输入打出，单位仍是 m 和 h，`node_kind` 仍是 `ltan`。报告写明 `orbit_inputs: not_rewritten`、`energy_ledger: not_entered`、`authorized_factors: not_added`、`place_name: missing`、`epoch: missing`。这些字段不进入能量/功率账本，也不是 SAT-REQ-005 的授权因素。示例两份都是 `covered`，判定都是 `target_eclipse`。方案 A 的目标太阳高度是 -0.090086 rad，方案 B 是 -0.279079 rad。输出标记 simulated，科学状态 unverified。这不是星座运行台，也不是星历预报，也不是星间链路。

### 设计轨道上的几何星间视线

SAT-REQ-013。`sat isl` 读取两份或三份已经写下的方案。输入是各方案已有的 `orbit.altitude_m`、`orbit.nodal_local_time_h`，以及必须彼此相同的 `assumptions.earth_radius_m` 和 `assumptions.solar_declination_rad`。高度单位 m，升交点地方时单位 h，`node_kind` 仍是 `ltan`。地球半径单位 m。太阳赤纬单位 rad。这些来源按方案里已经写下的词打出。示例两侧地球半径都是 6378137.000000 m，太阳赤纬都是 0.000000 rad，来源 assumed。

报告把这些圆轨道放在同一个球地球中心，帧名 `shared_spherical_earth`。太阳赤经取 0，只为使用合同里已经写下的升交点地方时角度。这不是历元，也不是 GCRF、ITRF 或 TEME。半长轴是地球半径加轨道高度，单位 m，标记 simulated。倾角用已经发表的太阳同步式，单位 rad，标记 simulated。轨道正午是太阳在该轨道面上的投影。方案没有沿轨相位，所以样本是 `orbit_noon`，`psi_rad` 是 0，单位 rad，来源 assumed。`place_name` 与 `epoch` 是 missing。

`range_m` 是这两个位置之差的长度，单位 m，标记 simulated。`earth_occulted` 用成像访问里已经有的球地球射线。挡住时 `geometric_los` 是 `occulted`，否则是 `clear`，标记 simulated。示例是方案 A 与方案 B：半长轴 6878137.000000 m 与 6978137.000000 m，倾角 1.699982 rad 与 1.706716 rad，距离 8903637.954640 m，`earth_occulted` 是 true，`geometric_los` 是 occulted。`spacecraft_count` 是 2，`link_count` 是 1。这一问最多三份方案。

报告写明 `catalog: not_ingested`、`next_pass: not_predicted`、`orbit_inputs: not_rewritten`、`energy_ledger: not_entered`、`authorized_factors: not_added`。这些字段不进入能量/功率账本，也不是 SAT-REQ-005 的授权因素。方案 A 的冻结身份仍是 `sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92`。输出标记 simulated，科学状态 unverified。这不是星座运行台，也不是路由或调度，也不读取 TLE 或公开星历目录。

### 本切片不冻结的内容

- 精度门，以及用已登记文献做的核对（SAT-REQ-007）。
- UTC、TT、TDB、UT1、历元和 CCSDS 时间码。
- GCRF、ITRF、TEME、地固坐标，以及任何星历参考系之间的转换。
- 姿态控制律、帆板驱动机构、充电控制器、分开的充电效率与放电效率、蓄电池温度模型、佩克特定律、健康状态、多圈荷电状态、热有限元、视角系数、相互遮挡、涂覆库、多节点热网络、六自由度积分和精密星历。本切片只冻结姿态模式上表的两个运动学模式词、帆板指向上表的 `body_fixed` 与 `sun_facing`、蓄电池的能量容量、一次地影可用比例和合成的充放电效率（容量、可用比例和这一效率都是 SAT-REQ-005 授权对照量）、日照区间负载 `assumptions.sunlit_load_w`、地影区间负载 `assumptions.eclipse_load_w`、第一块散热面的 `width_m` 作为改变其平面面积的几何尺寸、第一块散热面的 `ir_emissivity` 作为只改这一光谱属性的对照量，各翼共同的 `width_m` 作为改变发电表面平面面积的几何尺寸，以及各翼共同的 `cell_efficiency` 作为只改这一无量纲电池效率的对照量，以及各翼共同的 `packing_factor` 作为只改这一无量纲装填因子的对照量，以及 `assumptions.solar_declination_rad` 作为只改这一假定赤纬的对照量，以及 `assumptions.albedo` 作为只改这一假定地球反照率的对照量，以及 `assumptions.earth_ir_w_m2` 作为只改这一假定地球红外通量的对照量，各翼共同的 `solar_absorptance` 作为只改这一无量纲帆板太阳吸收率的对照量，第一块散热面的 `solar_absorptance` 作为只改这一散热面太阳吸收率的对照量。轨道平均 `bus_load_w` 由这两段负载合成，不是单独冻结的假定输入。没有工作模式库，没有负载调度器，没有温度相关的电池效率，也没有电池 I-V 曲线库，也没有遮挡模型。成像访问演示里的本体转角和万向架角是假定时长上的插值，不是姿态控制律，也不进入冻结方案。
- 把已登记 SPICE 文本里的 km 或 km³/s² 换进方案。那些文件仍不进入冻结数值。
- 假设常数的具体数字。它们继续按方案里的 `source` 记录；示例保持 `assumed`。
- 火箭飞行动画、运载选型、飞行程序和发射场流程。已发表的发射约束只是质量、矩形包络、入轨假定，以及相对方案轨道的一致性结论。它们不进入能量账，也不是 SAT-REQ-005 的授权因素。质量、质心和惯量仍不冻结。
- 星座运行、实时星历预报、TLE 或公开星历目录轨迹，以及星间链路的路由或调度。同一假定区域的覆盖结论只抄已经发表的成像访问。访问夹具没有重访间隔时保持缺失，不从轨道周期推导。它不进入能量账，也不是 SAT-REQ-005 的授权因素。SAT-REQ-013 只发表两份或三份设计轨道在假定轨道正午的几何距离和球地球遮挡。历元和地名保持缺失。它不读取星历目录，不预报下一次建链，不进入能量账，也不是授权因素。
