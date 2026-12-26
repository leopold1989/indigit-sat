# 3U 太阳同步轨道示例的输入证据卡

编号 SAT-3U-01，关联 #556、#557 与 SAT-REQ-001、005、008。核对基线 `d3dea45`。本卡记录输入的选择和缺口。未开展独立复核、校准或科学验证。

## 选型依据

- [REF-021](../REFERENCES.md#ref-021)（Sorensen 与 Halliwell，[arXiv:2407.19356v1](https://arxiv.org/abs/2407.19356v1)，CC BY 4.0）第 1 页介绍 10 cm 级的 1U 模块，第 2 页 Solar Panel Design 描述 3U 平台上多种安装方式的帆板。用三个这样的模块构造便于讲解的矩形体。现有方案合同能表示相对两侧的固定板，未复现论文的五板构型。
- [REF-020](../REFERENCES.md#ref-020)（Sakamoto 等，[arXiv:2601.12851v1](https://arxiv.org/abs/2601.12851v1)，CC BY 4.0）第 2 页表 1 的具体航天器发射外形为 100 × 100 × 340.5 mm（0.100 × 0.100 × 0.3405 m），任务轨道与本例不同。该例说明简化的 3U 体积不能用于实物装配或发射适配。未移用该星质量或轨道。
- 在仓库根执行 `sha256sum docs/references/trade/arxiv-*.pdf`，两份本地原文均与登记的 SHA-256 一致。许可适用于论文。没有导入其他设计文件。

## 两个方案共用的输入

以下量均为 `assumed`，无测量不确定度资料。单位、地方时及 `nadir_body_axes` 见[数据合同](../DATA_CONTRACT.md)。示例沿用 6U 预设的环境与光学假定，便于使用相同的估算路径。以下圆整数值不代表任何具体型号的性能。

| 项目 | 设计假设或缺项 | 方案表示 |
|---|---|---|
| 本体 | X、Y、Z 为 30、10、10 cm | 0.30、0.10、0.10 m，长边沿 X |
| 圆轨道 | 高度 520 km，天底指向 | 520000 m，节点使用 LTAN 小时 |
| 帆板 | 两块固定板，各 30 × 10 cm，厚 4 mm，中心在 ±Y 52 mm | 0.30 × 0.10 × 0.004 m，中心 Y 为 ±0.052 m，法向 ±Y |
| 电源 | 电池片效率 30%，装填因子 85%，日照和地影负载 5、4 W | 0.30、0.85 和 5、4 W |
| 储能 | 10 Wh，可用份额 80%，理想充放电 | 36000 J，0.8 和 1 |
| 热 | 散热面 10 × 10 cm，厚 4 mm，位于 −Z 侧 | 0.10 × 0.10 × 0.004 m，中心 Z 为 −0.052 m |
| 光学 | 吸收率 / 发射率，本体 0.5 / 0.8，帆板 0.92 / 0.85，散热面 0.2 / 0.85 | 无量纲，帆板基底吸收率 0.4 |
| 质量 | 没有与这一构型匹配的质量清单 | 缺省，索引显示 missing，禁止用零或其他星型的 kg 数代填 |

排除 ID、名称和说明后，`scheme-3u-dd` 与 `scheme-3u-am` 只改变 `orbit.nodal_local_time_h.value`（6 h 和 10.5 h）。用 `sat compare-factor --base-preset scheme-3u-dd --other-preset scheme-3u-am --factor ltan` 核对单因素路径。实际输入哈希和冻结身份由 `sat list-presets --format json` 给出。

输出为 simulated，科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。
