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

## 在工作台中查看与导出

1. 打开工作台的 `#compare`，进入「可行域筛选」。选择方案 A、6U、3U 的地方时扫频示例，或 3U 的二维网格示例。示例只在选择时读取。
2. 也可以点「打开本地 JSON」，选择上面命令生成的文件（最大 2 MiB）。工作台在本机读取，核对判定结构、计数、顺序及状态，不重跑物理估算。要更改阈值，请在 CLI 重新生成报告。原来的无条件扫频和矩阵预览仍独立保留。
3. 用 Tab 移动到分类按钮，按 Enter 或空格选择。查看未通过和数据不足的具体指标。网格按原来的点序号和双轴坐标列出。点开「源方案与报告身份」可复查源文件和冻结身份。
4. 下载 CSV 或 Markdown 仅包含当前分类。无匹配点时禁用下载。导出保留原始序号、坐标、逐项结果、每点冻结身份、约束、完整计数和科学状态。温度缺失在表中显示「缺失」，导出仍为 `missing`。

工作台内置示例位于 `workbench/public/fixtures/screening/`。前两条命令生成 3U 示例，一维命令替换为 `scheme-a` 和 `scheme-6u-dd` 可生成其余两份。执行 `go test ./cmd/sat -run TestScreeningWorkbenchFixtures -count=1` 可逐字节比对。

## 用一份清单复现 3U 与 6U 对照

在 `sweeps` 或 `sweep_grids` 的单个条目内增加 `"limits": {"min_power_margin_w": 3, "min_temp_c": -60, "max_temp_c": 70}`。条件只作用于该条目。三个数值可任选至少一个，零有效。省略整个 `limits` 可沿用无筛选报告。空对象、`null`、字符串、未知或重复的条件名及倒置温度区间均会在写出前被拒绝。

[示例清单](../configs/packs/screening-3u-6u.json) 使用内置晨昏轨方案，清单可单独复制到其他目录。以下命令从仓库根执行。最后一步需要已构建的工作台 `workbench/dist`。

```sh
go run ./cmd/sat trade-pack --spec configs/packs/screening-3u-6u.json --out-dir screening-pack
go run ./cmd/sat verify-pack --dir screening-pack
go run ./cmd/sat doctor --dist workbench/dist --pack screening-pack
```

生成的 `sweep-3u-ltan.json` 和 `sweep-6u-ltan.json` 各含 7 个点，`sweep-grid-3u.json` 和 `sweep-grid-6u.json` 各含 12 个点。每份报告都附带 CSV 和 Markdown。执行 `go test ./cmd/sat -run TestScreeningPack -count=1` 可逐字节对照独立命令的 12 份输出和工作台的 4 份示例 JSON。这里演示的功率裕度下限是 3 W，与上方单份示例的 0 W 不同。

## 并排核对两份报告

在 `#compare` 的「可行域筛选」选择「3U 与 6U · 地方时对照」或「3U 与 6U · 高度与地方时对照」。也可以用「打开本地 JSON」一次选中上面生成的两份扫频或两份网格报告。每份最大 2 MiB，按浏览器返回的文件顺序标为 A 和 B。展开「源方案与报告身份」核对两侧的方案 ID、冻结身份和源文件哈希。

两份报告的模型、节点类型、筛选条件、轴顺序与范围、步长或步数以及逐点发表坐标都要一致。工作台按原序号对齐，拒绝错位，不重排、不插值。若提示不一致，请重新选择两份报告。其他输入仍可能有差别，不能据此把差异归因于星型。

| 分类 | 含义 | 一维示例 | 二维示例 |
|---|---|---:|---:|
| 全部 | 相同采样坐标的点对 | 7 | 12 |
| 判定不同 | 两侧总状态不同 | 1 | 3 |
| 均通过 | 两侧总状态均为 pass | 2 | 3 |
| 约束值缺失 | 任一侧有筛选项为 unknown，含总状态为 fail 的点 | 5 | 9 |

分类有重叠。以 LTAN 8 h 的一维点为例，两侧最低温度都缺失。3U 裕度为 2.087384 W，低于 3 W，判为未通过。6U 裕度为 4.174769 W，已知指标满足条件，因缺温度判为数据不足。两份报告的判定均来自 Go。

下载当前分类时，CSV 和 Markdown 每行保留公共序号、坐标以及带 `a_` 和 `b_` 前缀的原始值、状态、逐项结果和采样点身份。导出同时记录两侧来源、共同筛选条件、分类计数与科学状态。零匹配时两种下载均禁用。

## 检查离线演示包

在 `workbench/` 下执行 `npm run build:demo` 会同步核对菜单所需的 10 份 JSON。仓库根执行 `go run ./cmd/sat doctor --dist workbench/dist` 也会逐字节检查这些文件。两者发现漏打包或内容变化都会列出路径并以非零状态退出。仅执行默认 `doctor` 不读取演示包。

## 总判定相同时找出不同原因

选择「3U 与 6U · 单项判定差异」。示例把最高温度演示上限调为 20 °C，其他条件与上文的 3 W 示例一致。点击「总判定相同，原因不同」只显示序号 3。这个点的 LTAN 为 9 h，两侧功率裕度都不足，最低温度均缺失。3U 最高温度为 23.508040 °C，6U 为 14.392472 °C，Go 给出的最高温度判定不同。

点击「最高温度」可同时查看序号 2 和 3 的差异。各按钮是独立视图，计数可重叠。只列出本次报告包含的筛选指标，按指标名匹配逐项判定。数值不同但判定相同时不算差异。「交换 A/B」保留当前分类，并更新表格和导出顺序。CSV 和 Markdown 的 `changed_checks` 列列出发生变化的指标名，完全相同时为 `none`。

用 `go test ./cmd/sat -run TestScreeningCheckDifferenceExample -count=1` 可对照两份 Go 输出的原始字节。

## 采样图和待复核清单

打开「方案对照 → 可行域筛选」，选「3U 与 6U · 高度与地方时对照」。采样图保留报告原始顺序，一维显示单行，二维横纵轴对应报告的 x、y 参数。每格左侧为 A、右侧为 B。单份报告每格只显示一个判定。图中「未过」表示未通过，「缺项」表示总判定为数据不足。未通过的点也可能有缺失值。

1. 选「均通过」，点击高度 520000 m、LTAN 6 h 的格子（序号 1）。点「加入待复核」，在下方填写逐点备注。
2. 选「判定不同」，只有 LTAN 8 h 的三个点保持高亮。点击同一高度的序号 4。3U 的功率裕度 2.087384 W 低于示例要求的 3 W。6U 为 4.174769 W，最低温度缺失，总判定为数据不足。再点「加入待复核」。
3. 点「查看表格行」核对原始数值。点清单中的「序号 1」回到该点，若它在当前分类外，视图会切回「全部」。单击「移出待复核」可移除当前点，误删后点「撤销移除」恢复最近移除的点与备注。
4. 「清单 CSV」或「清单 Markdown」按原始序号导出两个标记点，含 `review_note` 列，与正在显示的分类无关。表格下方的下载按钮仍只导出当前分类，不含逐点备注。备注写入 CSV 时会防止表格软件将其当成公式，Markdown 中的换行显示为空格。
5. 点「返回复核记录」下载[完整复核文件](WORKBENCH.md#本地复核记录)。清单绑定本次报告的采样坐标。「交换 A/B」保留标记和备注，建议在备注中写方案名。换报告时先核对提示，确认后才清空原清单。

Tab 进入采样图，方向键只移动到同行或同列下一处命中的点，Home 和 End 定位当前分类首末点。横向空间不足时可在图内滚动。右上角三角形标记待复核点。筛选后图中保留完整坐标，未命中点淡化，空分类可以直接回到全部。以上判定均取自 Go 的输出，图中未采样的位置不会补点。
