# 用自定约束查看采样点

`sat sweep` 与 `sat sweep-grid` 支持相同的三个可选条件。下面的数值仅用于演示。省略所有条件时沿用原来的报告格式。

| 选项 | 比较的已发表值 | 单位 |
|---|---|---|
| `--min-power-margin-w` | `power_margin_w` ≥ 下限 | W |
| `--min-temp-c` | `temp_min_c` ≥ 下限 | °C |
| `--max-temp-c` | `temp_max_c` ≤ 上限 | °C |

在仓库根执行以下命令，或在命令末尾增加 `--out 文件名.json` 保存报告。

```sh
go run ./cmd/sat sweep --preset scheme-3u-dd --param ltan_hours --from 6 --to 12 --step 1 --min-power-margin-w 0 --min-temp-c -60 --max-temp-c 70 --format json
go run ./cmd/sat sweep-grid --preset scheme-3u-dd --x-param altitude_m --x-min 500000 --x-max 540000 --x-steps 3 --y-param ltan_hours --y-min 6 --y-max 12 --y-steps 4 --min-power-margin-w 0 --min-temp-c -60 --max-temp-c 70 --format json
```

Go 用已发表的六位小数文本转回有限浮点数与给定阈值比较，等号通过。温度来自原有节点温度包络。零是有效条件，未提供的约束不参与判定。拒绝非有限输入与倒置的温度区间。

JSON 的 `screening.constraints` 给出指标、比较符、阈值、单位。每点的 `screening.checks` 按条件顺序列出对应指标与判定。任何一项违反约束时总状态为 `fail`。其余点中，必需量为 `missing` 的点是 `unknown`，余下是 `pass`。三个计数之和等于 `point_count`。所有原始点、序号、参数、身份与指标都保留。Markdown 附逐点判定表，CSV 在原有列后附筛选字段。

第一条示例返回 2 个通过、3 个未通过、2 个数据不足。LTAN 8 h 的功率裕度达标，但温度下界缺失。LTAN 10 h 的裕度低于 0 W，即使温度缺失仍列为未通过。结论仅覆盖实际采样点，不能推断两点之间的可行性或用于飞行放行。

输出为 simulated，科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。
