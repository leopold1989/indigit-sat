# 第一切片工作台信息架构 · 草案

状态：结构草案。本文只描述第一切片操作台要呈现的分区、对照、来源和状态。它不是界面实现，不给定算法或精度，也不表示模型已经科学核对。模型实际核对之前，界面保持未验证。

操作台是浏览器工作台里供人比较两个方案的一层。它不是飞行运行控制台。主数值求解、冻结、回放与复算仍在 Go 核心和命令行。见 SAT-REQ-006 与 SAT-REQ-008。

在 `#compare` 的「公开卫星」可按编号读取 CelesTrak 单星 GP，或打开离线示例与本地 CSV。面板独立显示历元、来源和原始平均根数。只在提交查询时访问外站，不向仿真层写入轨道。见[查询与回放](PUBLIC_SATELLITES.md)。

## 与现有材料的关系

`prototype/` 已有四块工作区：系统总览、子系统模型、实验工作台、资料与证据。左侧是研发流程和模型层级，右侧是参数草稿。顶栏有「概念阶段 · 未验证」。`workbench/` 的视觉语言见 [DESIGN.md](../DESIGN.md)：浅色优先的墨蓝，深浅同一色相。待验证仍用琥珀色。桌面基准 1440×900，窄窗口纵向堆叠。

本草案保留这套分区和视觉语言，把第一切片的主任务收成两个冻结方案及其差值。不改写 `prototype/`，也不把原型里的播放示例当成求解器。

## 只借用的结构

起草时只参考公开任务设计或卫星工程软件里常见的信息分层，用来核对「配置」和「结果」是否分开。不复制其界面、截图、菜单文案或文档正文。这些工具也不是本产品要替代的对象。

- GMAT 的公开材料把资源配置、任务序列和结果报告分开。本操作台对应为：冻结方案是配置，对照表是结果。
- 基于 Orekit 的公开工具通常把时间尺度、参考系和传播结果分开展示。本操作台把坐标与时间合同放在来源一栏，不把节点地方时的定义藏进图里。
- Basilisk 的公开材料把仿真模块和可视化分开，可视化不代替内核。本操作台只读 Go 命令行已经给出的输出，不在浏览器里重算。

## 分区

操作台正文是模块卡片。一张卡片一个功能模块，共用 [DESIGN.md](../DESIGN.md) 的面板底、发丝边框、内边距和间隙。宽屏排成网格，窄窗口纵向堆叠。打开后第一屏只有四张根卡：区域成像、方案对照、依据、方案几何。点开一枝后路径更新，子卡换掉根卡，最多三层。Escape 返回上一层。回车或空格打开。区域成像的子卡是区域、过境、这趟母线。过境再进五拍播放。区域成像的下一层还有「覆盖与重访」，深链接是 `#coverage`。工作台只显示 Go 已经写出的覆盖结论。重访间隔没有发表时保持缺失。浏览器不求解覆盖，不重算重访。它不进入首屏读取，也不替换区域、过境和这趟母线。方案对照的子卡是功率裕度、地影能量、温度包络，只改一项和工况排在同一层后面，冻结方案（轨道高度和升交点地方时 LTAN）也在这一层。依据的子卡是来源和证据。依据的下一层还有「验证清单」，深链接是 `#validation`。工作台只显示已经发表的验证台账。浏览器不计算误差、残差或验证。它不进入首屏读取，也不替换来源和证据，也不是第五张根卡。方案几何一点开就是现有的宽卡和两个视口。同一层按内容高度对齐，较短的卡片不再被拉成等高空档。过境的可见主标签是判定、几何可达、光照差；已发表数值保持原样，合同键名只在拽开的详情里。来源列表和证据表默认折起。区域、过境、这趟母线只读已发表的 `imaging-access.json`。锚点是 `#access-region`、`#access-pass`、`#access-bus`，导出仍是这一份成像 JSON。`#compare` 展开方案对照。`#access` 展开五拍播放。`#provenance` 与 `#evidence` 展开依据。瓦特账本、地影参考和其余记录在方案对照下的「账本与记录」。五拍播放仍是 `#access`。卡片标题用这些中文模块名。重复的状态声明只放在顶栏「说明」里，不写在卡片上。轨道高度和升交点地方时 LTAN 仍是方案输入。方案对照的下一层还有「发射约束」，深链接是 `#launch`。工作台只显示已经发表的质量、包络、入轨假定和 Go 写出的一致性结论。浏览器不求解运载。方案对照的下一层还有「星间视线」，深链接是 `#isl`。工作台只显示已经发表的轨道正午距离和地球遮挡。浏览器不求解视线。方案对照的下一层还有「导热网络」，深链接是 `#conductance-network`。工作台只显示已经发表的对照。浏览器不解这个网络。

| 卡片 | 第一切片要回答的问题 | 与原型的对应 |
|---|---|---|
| 顶栏 | 这次打开的是哪两个方案；科学状态和数据标记是什么 | 顶栏状态 |
| 区域 | 已发表成像访问的目标是什么。夹具没有地名就不写地名 | 区域拍照 |
| 过境 | 这一次已发表访问的节拍时间窗和几何/光照是什么。不是星历预报 | 一次成像访问 |
| 这趟母线 | 该访问已发表的样本功率相对巡航姿态变了多少。不是轨道平均账本 | 过境母线样本 |
| 冻结方案 | 哪两个冻结方案正在对照；各自的高度、节点地方时和冻结身份是什么 | 左侧流程与模型层级 |
| 功率裕度、地影能量、温度包络、瓦特账本 | 同一组量上，方案 A、方案 B 和差值各是什么。这是方案级对照，不是这一趟过境的母线结论 | 实验工作台 |
| 来源 | 每个输入的来源、单位、假设和冻结身份是什么 | 右侧参数草稿 |
| 证据 | 哪些量缺失、哪些是公开登记、哪些是仿真；科学状态是否仍为未验证 | 资料与证据 |
| 验证清单 | 已发表方案量有没有匹配的参考测量、误差和不确定度。这一刀里它们保持缺失 | 资料与证据 |
| 工作区 | 链接能否到达对照、因素、工况、成像过境和地影参考 | 左侧流程入口 |

姿态控制、CCSDS 交换和精密星历不放进第一切片的主路径。模型层级里若仍留有这些条目，只显示「后续」，不提供本切片的编辑或求解入口。

## 对照视图

对照分在上面的卡片里，一次仍能读到两个方案和差值。行至少包括：

- 轨道高度
- 升交点地方时 LTAN，词为 `ltan`。LTDN 是降交点地方时的定义，本切片不把它当作方案输入，也不显示成待定
- 光照
- 地影
- 功率裕度
- 温度包络

这些量的定义和单位以 [DATA_CONTRACT.md](DATA_CONTRACT.md) 的第一切片合同为准。命令行输出未验证估算。未验证和仿真是顶栏常驻标记，并写在同一处说明里，不再在每个数字旁重复。光照、地影、功率裕度和温度包络的命令行标记仍是 simulated，不能写成测量；标记列保留该原文。节点地方时显示为升交 LTAN。数值只来自 Go 命令行。浏览器不另算一遍。方案级功率裕度、地影能量、温度包络在 `#compare`，是方案对照这一枝的子卡。同一层先列出已发表的日照分数、地影时长、发电、功率裕度和本体/帆板温度包络的两侧与差值。方向只读已发表差值原文的正负，不重算，也不把结论涂成通过或失败。关键差值直读区可复制精简 Markdown 摘要，随当前四维度聚焦只输出当前范围的直读项，写明方案 A / B 冻结身份前缀，缺值保持 `missing`，并写下 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。这不是科学验收。轨道高度和升交点地方时 LTAN 仍是方案输入，写在同一层的冻结方案里。`#compare` 在关键差值附近读取已经加载的方案 A 与方案 B 夹具，列出只读「方案 A / B 输入参数差异」。只展示夹具里真实存在的输入字段，缺值保持缺失，不编造默认值。默认「仅差异」，可切换「全部参数」。数值差值是中立的 B − A，文本字段写相同或文本变化。两方案在已提取字段上完全一致时给出中立空状态说明。可复制参数差异 Markdown，附带方案标识、源 SHA-256、冻结身份，以及 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。浏览器不求解，不排名。`#compare` 可以把已经加载的主对照格式化成中文 Markdown 简报，供复制或下载 `indigit-sat-compare.md`；同一操作栏还可复制「完整简报（Markdown）」或下载 `indigit-sat-full-brief.md`（主对照、四方案权衡表与两份扫频摘要已加载时组装，不重算）。简报只抄已发表字段，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。缺失保持 `missing`。四方案权衡表提供只读维度聚焦：**全部**、**轨道与地影**、**能源与功率**、**热控包络**；只隐藏列，不改数值与诚实标识。浏览器不重算。同一层还读取 Go 预计算的 `batch-compare.json`，列出方案 A、方案 B、6U 晨昏轨和 6U 上午轨已经发表的高度、升交点地方时 LTAN、日照分数、地影时长、发电、母线负载、功率裕度、地影结论和温度包络。这是中立工程表，不排名，不涂通过或失败。缺值保持 `missing`。工具栏可在「全部指标」与「核心指标」之间切换可见列；核心指标保留方案列与轨道–能源–热主线（高度、LTAN、日照分数、地影时长、功率裕度、温度包络）。切换只改可见列。若当前排序列被隐藏，回到默认预设顺序。每一有效数值列在至少有 2 个不同有限值时，以细标签标出本列最小与最大；`missing` 不参与，全列相同或仅 1 个有效值时不标注。最小与最大是中立数值极值，不是优劣排名。可排序数值列头按「默认预设顺序 → 升序 → 降序 → 默认预设顺序」循环；只解析 Go 已发表数字文本，`missing` 或非有限值在升序和降序下都排在末位，相等值保持原始预设顺序。表头使用 `aria-sort`。操作区提供「恢复默认顺序」，排序变化由 `aria-live="polite"` 播报。每行首列方案名称可切换参照高亮，最多同时高亮一行，再次触发取消。列排序与行高亮只改变阅读，不排名，也不改数值。可复制多方案权衡表 Markdown，或下载 `indigit-sat-batch-compare.csv`。CSV 每一行带 `simulated`、`unverified`、`not_satisfied` 和 `not_met`。复制与下载仍按 `batch-compare.json` 原始发表顺序。浏览器不重算多方案权衡。同一区域可任选两套已加载预设做只读差值对照：默认 `scheme-a` 对 `scheme-6u-dd`，可互换。差值是中立的对比 − 基准，只使用夹具里真实存在的数值字段；缺值保持缺失，不参与减法。两方案相同时给出中立提示。可复制该对方案差值 Markdown，附带两套方案标识、源 SHA-256、冻结身份，以及 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。不排名。同一层还读取方案 A 的 `sweep-altitude.json` 与 `sweep-ltan.json`，列出沿轨道高度或升交点地方时 LTAN 已经发表的日照分数、地影时长、发电、母线负载、功率裕度、地影结论和温度包络。这是中立工程表，不排名，不涂通过或失败。缺值保持 `missing`。表上方纯 SVG 趋势图只映射已发表点位，missing 处折线断开。点击趋势图数据点、点击表格行，或聚焦后用左右方向键、Home、End 切换选中工况点；Escape 或重置选中恢复未选中。选中后趋势图给出垂直辅助线与加粗描边圆环，对应表格行同步高亮，下方详情条列出该点自变量与全部已发表关键指标，missing 显示为缺失。可复制当前扫频维度的 Markdown 摘要表，或下载 `indigit-sat-sweep-altitude.csv` 或 `indigit-sat-sweep-ltan.csv`。Markdown 与 CSV 只抄已发表原文，缺值保持 `missing`，并写下 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。CSV 表头与每一行诚实列与 `sat sweep --format csv` 一致。浏览器不重算扫频，不插值，不排名。同一层还读取 Go 预计算的 `sweep-grid-altitude-ltan.json`，把方案 A 在 `altitude_m`（500000 到 600000，5 步）× `ltan_hours`（6 到 12，5 步）上的 25 个已发表点排成只读二维矩阵。可切换日照分数、地影时长、功率裕度、本体温度包络低值和帆板温度包络低值。表头与首列粘性，窄屏在卡片内横向滚动。低饱和底色按当前指标有效格的最小与最大值做展示层线性归一化，只表示相对层次，不涂红绿及格线，不排名。全相等时用统一低强度中性底色；缺值保持 `missing`，不插值。当前指标的最小格与最大格标「最小」「最大」，全相等或无有效格时不标。点选格子，或聚焦后用方向键、Enter、Space 切换选中格，对应行首、列首与同行同列给出克制的十字引导，选中格本身仍用强焦点样式；矩阵下方详情条列出该点轨道高度、升交点地方时 LTAN 和五项已发表指标原文，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。夹具存在方案 A 基线参照字段时，详情条附带中立的 `格子 − 基线` 差值；缺值保持缺失，不参与减法。详情条使用 `aria-live="polite"`。可复制当前矩阵 Markdown：当前指标 5×5 表（只抄已发表原文，缺值保持 `missing`，最小与最大用中立极值标注）加上当前选中格摘要，并随指标切换与选中格同步。Markdown 写下源夹具、指标单位、基线冻结身份与源 SHA-256，以及 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。浏览器不重算、不排名、不打分。也可复制/下载 `indigit-sat-sweep-grid-altitude-ltan.csv`。CSV 表头与每一行诚实列与 `sat sweep-grid --format csv` 一致，并带 `simulated`、`unverified`、`not_satisfied` 和 `not_met`。界面写下基础方案源 SHA-256，以及 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。浏览器不重算二维网格。首屏不读取这份夹具。

两个方案同时改变高度和节点地方时时，差值标成「方案差值」，不标成单因素结论。单因素对照另按 SAT-REQ-005 呈现：同一初态与输入，只改一项授权参数，采样时刻共享。工作台里的单因素对照来自 Go 的 `compare-factor` 文本，例如只改高度、只改 LTAN、只改姿态模式、只改帆板指向、只改蓄电池能量容量、只改蓄电池可用比例、只改第一块散热面的宽度、只改各翼共同的帆板宽度、只改各翼共同的电池效率、只改各翼共同的装填因子、只改各翼共同的帆板太阳吸收率、只改各翼共同的基板太阳吸收率、只改地影区间负载、只改第一块散热面的红外发射率、只改第一块散热面的太阳吸收率、只改日照区间负载，以及只改太阳赤纬。姿态模式、帆板指向、蓄电池容量、可用比例、散热面宽度、帆板宽度、电池效率、装填因子、帆板太阳吸收率、地影负载、散热面发射率、散热面太阳吸收率、日照负载和太阳赤纬的取值来自命令行原文和方案 JSON。浏览器不旋转法向，不把发电法向换成太阳方向，不把容量乘可用比例，不把可用比例乘进可用能量，不把宽度乘高度，不把电池效率乘进发电，不把装填因子乘进发电，不把帆板太阳吸收率写进热残差，不把基板太阳吸收率写进热残差，不把地影负载乘地影时长，不把发射率写进热辐射或地球红外吸收，不把太阳吸收率写进太阳直射或反照吸收，不把日照负载与地影负载合成轨道平均负载，不把赤纬写进 β，也不重算发电、地影焦耳或温度。主对照若同时改了高度和 LTAN，仍标成方案差值。蓄电池容量单因素、可用比例单因素、地影负载单因素和日照负载单因素的初态是方案 B。可用比例先试过方案 A，发电、功率裕度和温度端不到 1 W 或 1 K，所以改用方案 B。地影负载和日照负载用方案 B，因为方案 A 在命令行给出的圆柱本影里地影时长为 0、日照分数为 1。散热面积单因素、帆板面积单因素、电池效率单因素、装填因子单因素、帆板太阳吸收率单因素、基板太阳吸收率单因素、散热发射率单因素、太阳吸收率单因素和太阳赤纬单因素的初态是方案 A。命令行若列出 `unchanged_quantities`，这些量的差值是 0，不是变化。

同一屏还呈现命令行已经写出的能量/功率账本、账本旁的地影能量（焦耳）、模型适用域，以及一轨采样和时间细化。地影负载抽取、地影发电、可用能量、余量和 `carries` 或 `deficit` 都保留命令行原文，并标 simulated。这些焦耳数不并进功率裕度。浏览器不把功率端口加总，不把焦耳项加进瓦特合计，也不另算 ψ。

缺值保持缺失，不用别的数填上。

## 本地复核记录

进入「方案对照」（`#compare`），用「快速定位」跳到公开卫星、可行域筛选、参数差异、多方案权衡、一维扫频或二维网格。用 Tab 选按钮、Enter 执行，焦点跟随目标。公开卫星和筛选区都有「返回复核记录」。

1. 在[公开卫星](PUBLIC_SATELLITES.md)选择 Landsat 8，点「保留到对照」。再保留国际空间站。也可用在线查询或本地单星 CSV。只有主动保留的快照会进入复核文件。
2. 在[可行域筛选](SCREENING.md)选「3U 与 6U · 单项判定差异」，点「总判定相同，原因不同」。LTAN 9 h 时两个方案均未通过，只有 3U 超出示例的 20 °C 上限。切换左右顺序后，筛选保持不变。
3. 需要追踪具体采样点时，在[采样图](SCREENING.md#采样图和待复核清单)点「加入待复核」，可为每个点写备注。回到顶部，展开「复核备注」写下待核对的问题。可以只存备注或只存一类数据。出现「有改动未下载」时，点「下载复核文件」。自动草稿默认关闭。刷新或关闭前请下载，或在本机主动开启自动草稿并等待保存成功。
4. 下次打开工作台，点「打开复核文件」，确认预览中的卫星、方案、筛选和备注摘要，再点「恢复这份记录」。恢复会替换当前卫星查询结果、快照、筛选报告、复核清单与备注，包括清空文件中没有的项目。取消或校验失败保留原来的内容。恢复时不会请求公开目录或重新运行仿真。

**保存范围**　`indigit-sat-review.json` 含最多两份原始 GP CSV 和来源说明、两份完整筛选报告、左右顺序、筛选分类、复核清单及备注。只想分享当前分类时，请在筛选区导出 CSV 或 Markdown。复核文件明文包含未显示的采样点和备注，分享前请检查。卫星快照和筛选报告各自独立，保留顺序不会将公开根数写入设计方案。

**校验范围**　通过 HTTPS 或 localhost 使用，页面载入后可离线恢复。无标记时继续读写 `indigit-sat/review-v1`。有标记且全为待复核时使用 `indigit-sat/review-v2`，额外保存当前选中点与按序号排列的清单（每点备注上限 240 个 UTF-16 码元）。出现已复核或待补数据的点时使用 `indigit-sat/review-v3`，保存每个标记的人工处理状态。旧版清单默认全为待复核。空分类的选中点为 null。导入会拒绝重复、乱序、越界的序号和不属于当前分类的焦点，清单可包含其他分类的点。三版文件上限均为 10 MiB，单份 CSV 16 KiB、报告 2 MiB，备注上限为 2,000 个 UTF-16 码元。浏览器按 `JSON.stringify(content)` 的 UTF-8 字节核对 SHA-256，并重新检查快照、报告、两侧采样坐标与筛选条件。校验值能发现内容损坏，无法认证提供者。文件中的来源需要另行核对。公开根数保持 estimated / unverified，示例判定保持 simulated / unverified。

### 本机自动草稿

1. 在「复核记录」点「开启本机自动草稿」。浏览器在停止输入一小段时间后保存，看到「已自动保存到本机」再刷新。只保留一份最新的非空记录。清空当前页面不会自动删除草稿。
2. 下次从相同浏览器配置、协议、主机和端口进入「方案对照」，点「预览草稿」核对内容，选「恢复并续存草稿」。取消不会改动当前结果。确认打开外部复核文件时会暂停自动保存，已存草稿保留。
3. 多窗口编辑同一份草稿时，若另一窗口已更新或删除，较旧窗口会停止写入。先下载该窗口的复核文件保存分支，再预览最新草稿。页面不会自动合并不同版本。
4. 点「关闭自动草稿」会保留已存内容。要清除浏览器中的这一份记录，再点「删除草稿 → 确认删除」，当前页面和已下载的文件均保留。

草稿使用当前站点的 IndexedDB，明文保存与复核文件相同的内容，不上传。隐私模式、清理站点数据、禁用存储或空间不足可能导致草稿不可用。网址或端口变化会切换存储位置。跨设备、跨端口或需要长期存档时，请下载复核文件。公用设备上建议保持关闭。

## 单因素与四块结果

`#factors` 可用「全部」和现有五组领域筛选，也可用关键词检索因素名、编号或说明。命中计数写成「显示 X / 30 项」。筛选只暂时收起按钮，不删减、不改写三十项授权因素，也不改基线顺序。清空筛选后恢复全部三十项。可复制当前筛选摘要 Markdown，摘要只抄已发表的编号、名称、说明和分组，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。也可按当前筛选下载只读 Markdown 或 CSV 工程表 `indigit-sat-factors.md` / `indigit-sat-factors.csv`，只抄已发表的编号、名称、分组、类别、参数、单位、状态和说明；夹具没有单独发表单位时保持 `missing`。筛选结果为 0 项时仍输出完整表头与诚实说明。缺值保持 `missing`。搜索框按 Enter 聚焦第一条命中因素，按 Esc 清空检索词。筛选词与分组写入只读 hash 查询，例如 `#factors?q=...&group=...`；`#compare` 的四维度聚焦写成 `#compare?focus=...`。刷新或打开带参数链接时恢复视图。非法、超长或未知参数忽略并回退默认视图。纯 hash 路由 `#overview`、`#compare`、`#factors`、`#validation`、`#access` 保持原行为。

三十个授权因素已经由 Go 的 `compare-factor` 写成夹具：`altitude`、`ltan`、`attitude`、`array_pointing`、`battery_capacity`、`battery_usable_fraction`、`battery_charge_discharge_efficiency`、`radiator_area`、`array_area`、`array_cell_efficiency`、`array_efficiency_temperature_coeff`、`array_packing_factor`、`iam`、`eol`、`line_loss`、`design_margin`、`array_solar_absorptance`、`array_substrate_solar_absorptance`、`eclipse_load`、`radiator_emissivity`、`radiator_solar_absorptance`、`albedo`、`earth_ir`、`sunlit_load`、`solar_declination`、`array_ir_emissivity`、`body_solar_absorptance`、`body_ir_emissivity`、`body_radiator_conductance`、`array_body_conductance`。工作台按子系统把按钮分成五组后一次显示一份夹具：轨道与光照是 altitude、ltan、solar_declination；姿态与指向是 attitude、array_pointing；负载与蓄电池是 sunlit_load、eclipse_load、battery_capacity、battery_usable_fraction、battery_charge_discharge_efficiency；帆板发电是 array_area、array_cell_efficiency、array_efficiency_temperature_coeff、array_packing_factor、iam、eol、line_loss、design_margin、array_solar_absorptance、array_substrate_solar_absorptance；热控是 radiator_area、radiator_emissivity、radiator_solar_absorptance、array_ir_emissivity、body_ir_emissivity、body_solar_absorptance、albedo、earth_ir、body_radiator_conductance、array_body_conductance。「只改一项」卡片和工作区里的同名链接用同一分组指向同一组锚点。成像过境仍是独立的 `#access`。浏览器不派生方案，也不在浏览器里求解。可用比例夹具的锚点是 `#factor-battery_usable_fraction`。充放电效率夹具的锚点是 `#factor-battery_charge_discharge_efficiency`，分组在「负载与蓄电池」，排在可用比例之后。帆板面积夹具的锚点是 `#factor-array_area`。电池效率夹具的锚点是 `#factor-array_cell_efficiency`。装填因子夹具的锚点是 `#factor-array_packing_factor`。入射角修正夹具的锚点是 `#factor-iam`，分组在「帆板发电」，排在装填因子之后。浏览器不把入射角修正乘进发电，也不重算发电或温度。寿命末期退化夹具的锚点是 `#factor-eol`，分组在「帆板发电」，排在入射角修正之后。浏览器不把寿命末期退化乘进发电，也不重算发电或温度。线损夹具的锚点是 `#factor-line_loss`，分组在「帆板发电」，排在寿命末期退化之后。浏览器不把线损乘进发电。设计裕度夹具的锚点是 `#factor-design_margin`，分组在「帆板发电」，排在线损之后。浏览器不把设计裕度乘进发电，也不重算发电或温度。本体到散热面导热夹具的锚点是 `#factor-body_radiator_conductance`，分组在「热控」。浏览器不把这一导热写进温度，也不重算温度。帆板到本体导热夹具的锚点是 `#factor-array_body_conductance`，分组在「热控」末尾。浏览器只解析 Go 命令行原文，不把这一导热写进温度，也不重算温度、发电、光照或地影。帆板太阳吸收率夹具的锚点是 `#factor-array_solar_absorptance`。地影负载夹具的锚点是 `#factor-eclipse_load`。散热发射率夹具的锚点是 `#factor-radiator_emissivity`。太阳吸收率夹具的锚点是 `#factor-radiator_solar_absorptance`。地球反照率夹具的锚点是 `#factor-albedo`。地球红外夹具的锚点是 `#factor-earth_ir`。日照负载夹具的锚点是 `#factor-sunlit_load`。太阳赤纬夹具的锚点是 `#factor-solar_declination`。

每一份对照，包括同时改了高度和 LTAN 的主对照，把结果分成四块，不混在一张表里：

| 块 | 读什么 |
|---|---|
| 瓦特账本 | 命令行 ledger 里单位为 W 的行。光照、地影时长和温度不在这张表里 |
| 地影能量 | eclipse_energy 的焦耳行，契约名 eclipse_joule，以及两侧的 carries 或 deficit。这些焦耳不进入瓦特合计 |
| 温度包络 | 默认是 `body_temperature_envelope_low_k`、`body_temperature_envelope_high_k`、`array_temperature_envelope_low_k`、`array_temperature_envelope_high_k`，单位 K。顺序是本体低值、本体高值、帆板低值、帆板高值。所有者是 `body_node` 与 `array_node`。这两个稳态节点不交换热量。可选本体到散热面导热为正的对照再显示 `radiator_temperature_envelope_low_k` 与 `radiator_temperature_envelope_high_k`，所有者 `radiator_node`。导热为 0 的对照没有这两行。浏览器不重算。这不是一般热网络，也不是飞行预测，也不是 Thermal Desktop |
| unchanged_quantities | 命令行点名的量。差值为 0，界面写成「不变」，不写成变化 |

没有被点名的差值仍显示命令行原文。原文为 0 也不由浏览器改写成不变。科学状态、simulated 和 assumed 留在对应格子上。这不是飞行运行控制台。写进这里不等于议题 [#27](https://github.com/leopold1989/indigit-sat/issues/27) 关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

已发表线性导热网络挂在方案对照的下一层，锚点是 `#conductance-network`。它不是上面三十个按钮之一，也不进入首屏。页面只显示 `compare-conductance-network.txt` 里已经发表的温度、发电和地影焦耳。差值为 0 的格子仍显示命令行数字，不改写成不变。浏览器不解这个网络。授权因素仍是 30 项。`#conductance-network` 还可复制导热网络只读摘要 Markdown，或下载 `indigit-sat-conductance-network.md` / `indigit-sat-conductance-network.csv`，只转写已发表的对照头、两侧方案冻结身份、源 SHA-256、changed_inputs、样本网格身份与对照行，缺值保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。这不是科学验收。浏览器不解这个网络。这份已发表的线性导热网络对照不是第三十一个授权因素，也不是一般 N 节点热网络。这不是议题 #63 的完成。

## 假设与来源

右侧列出本屏用到的输入，而不是只给一个可编辑的示例质量。每一项能读到：来源类别、单位、参考系或作用点、适用域、不确定度（未知则缺失）、登记编号或原始来源、冻结配置身份。字段与 [DATA_CONTRACT.md](DATA_CONTRACT.md) 一致，本文不另造一套身份。

来源类别沿用 official_spec、measured、calibrated、estimated、assumed。计算得到的仿真数据另标 simulated，不并入 measured 或 calibrated。assumed 只表示明确写出的设计假设。

配置未冻结的项在来源一栏标「未冻结」。操作台可以展示 Go 已经跑完并留下身份的结果；它不在浏览器里完成冻结。

来源账本（`#provenance`）可复制只读摘要 Markdown，或下载 `indigit-sat-provenance.md` / `indigit-sat-provenance.csv`，只转写已发表的 30 项来源条目与方案 A / B 冻结身份、科学状态，缺值保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。这只转写已发表离线夹具，不构成科学验收或实测认证。浏览器不重算，不补造。

## 证据与状态

证据表保留原型的三列，并加上标记列：数据项、来源、标记、科学状态。

标记只用这些词：

| 标记 | 含义 |
|---|---|
| 公开登记 | 来源已在 docs/references/ 或 docs/REFERENCES.md，仍只是输入 |
| assumed | 明确的设计假设 |
| simulated | 公开检索后仍无来源，因而使用的计算仿真数据 |
| 缺失 | 没有该输入 |

科学状态在 SAT-REQ-007 完成前写「未验证」。公开登记、assumed 和 simulated 都可以同时是未验证。simulated 不进入验证参考。未验证不是开发停工；它是本屏必须看得见的诚实标记。见路线图中的工作规则。

顶栏同时容纳两枚标记：常驻「未验证」（核对完成前不撤下），以及当本屏任一数值来自仿真时的「仿真」。没有仿真数据时不显示仿真标记。契约词 unverified 与 simulated、以及重复的字段名，收在顶栏这一处说明里。紧邻的折叠摘要「冻结基线与已加载夹具」只读列出方案 A / B 冻结身份、三十项授权因素，以及主对照、`batch-compare.json`、`sweep-altitude.json`、`sweep-ltan.json`、`sweep-grid-altitude-ltan.json` 的已加载、待读取或读取失败；`#compare` 内夹具状态变化时摘要同步更新。窄屏（≤480 px，含典型约 390 px 手机宽度）下摘要与顶栏操作换行收拢，不撑出横向滚动。不使用「实测」或「已验证」来称呼仿真或未核对结果。

## 显示层

**[第七十轮工程基线（#554）](BUILD.md#第七十轮工程收官2026-12-26)**

- 非测试源码上限为 **270** 行。最长的 Go 文件 `internal/application/trade_pack.go` 为 **259** 行，最长的工作台 TS 文件 `workbench/src/ui/isl-export.ts` 为 **244** 行。
- `TestRound70StageSplitSourcesPresent` 检查 8 个 Go 文件（各 ≤ 189 行）和 8 个 TS 文件（各 ≤ 166 行）。20 个 Go 包中，**19** 个包的语句覆盖率 **≥ 94.0%**，最低为 `internal/models/environment` 的 **93.1%**。
- 首屏 JS **76,721 B**、主入口 JS **43,016 B**、主 CSS **42,086 B**、懒加载的 `three-vendor` **642,039 B**。

输出为 simulated，科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。

首屏树、顶栏与主视图由 `workbench/src/render.ts` 与 `render-view.ts`、`render-tree.ts`、`render-header.ts`、`render-types.ts`、`render-nodes.ts` 等源码子模块组装；主入口装配由 `main.ts` 与 `main-exports.ts`、`main-secondary-loaders.ts`、`main-view-state.ts`、`main-three-viewports.ts` 组装；第五十三轮拆出的方案几何视口在 `gltf-view-scene.ts` 与 `gltf-view-status.ts`，来源账本解析在 `provenance-parse.ts`，`#access` 场景与播放在 `access-view-scene.ts` 与 `access-view-playback.ts`；第五十轮拆出的 `#conductance-network` 导出解析在 `workbench/src/ui/conductance-network-export-parse.ts` 与同目录 `conductance-network-export-record.ts`、`conductance-network-export-normalize.ts`；第五十六轮拆出的 `parse-access-*`、`types-*`、`render-audit-*`、`render-factors-*`、`render-view-*` 等同目录子模块各 ≤ **300** 行（见 `TestRound56StageSplitSourcesPresent`），全仓非测试源码门禁 **400 → 350** 行（第五十六轮）、**350 → 300** 行（第五十七轮 #476）、**300 → 270** 行（第六十九轮 #548）；第五十一轮拆出的 `#compare` 主卡、参数差异与四方案表辅助在 `render-compare-lead.ts`、`render-compare-input-diff.ts`、`render-compare-scan.ts`、`render-compare-batch-table.ts`、`render-compare-batch-pair.ts` 与 `render-compare-batch-logic.ts`；`#validation` 与 `#isl` 摘要导出解析在 `ui/validation-export-parse.ts` 与 `ui/isl-export-parse.ts`；第五十二轮拆出的次级审计视图在 `render-secondary-launch.ts`、`render-secondary-coverage.ts`、`render-secondary-isl.ts`、`render-secondary-validation.ts`、`render-secondary-network.ts` 与 `render-secondary-shared.ts`，详情视图在 `render-detail-geometry.ts`、`render-detail-basis.ts`、`render-detail-schemes.ts`、`render-detail-chrome.ts` 与 `render-detail-imaging.ts`，扫频趋势坐标模型在 `ui/sweep-trend-chart-model.ts`，过境摘要解析在 `ui/access-export-parse.ts`；第五十四轮拆出的 `#geometry` / `#coverage` / `#cases` 导出解析在 `ui/geometry-export-parse.ts`、`ui/coverage-export-parse.ts` 与 `ui/cases-export-parse.ts`；`cmd/sat/repo_guards_test.go` 对 `workbench/src/` 非测试源码执行 ≤ **270** 行防漂移门禁（第六十九轮 #548 自 **300** 收紧），`cmd/sat/repo_round_splits_test.go` 对 `render-compare*.ts`（≤ 400 行）、`validation-export*.ts` / `isl-export*.ts`（≤ 360 行）以及 `render-secondary*.ts` / `render-detail-*.ts` / `sweep-trend-chart*.ts` / `access-export*.ts`（≤ 360 行，见 `TestRound52StageSplitSourcesPresent`）、第五十三轮 `main.ts` / `gltf-view.ts` / `provenance.ts` / `access-view.ts` 及其子模块（≤ 360 行，见 `TestRound53StageSplitSourcesPresent`）执行拆分门禁。`cmd/sat/repo_round_splits_late_test.go` 对第五十四轮 `geometry-export*.ts` / `coverage-export*.ts` / `cases-export*.ts`（≤ 320 行，见 `TestRound54StageSplitSourcesPresent`）执行拆分门禁；全仓 Go `*_test.go`（`cmd/` / `internal/` / `configs/`）≤ **700** 行见 `cmd/sat/repo_test_guards_test.go` 的 `TestGoTestSourcesUnderLineLimit` 与 `TestRound58StageSplitTestsPresent`；第五十九轮样式表入口 `styles.css`（**8** 行）与 `styles/` 分片（各 ≤ **400** 行，见 `TestRound59Stage1StylesSplitPresent` / `TestWorkbenchStylesheetsUnderLineLimit`），`check-*.ts` ≤ **600** 行见 `TestWorkbenchCheckSourcesUnderLineLimit`，`gofmt` 见 `TestGoSourcesAreGofmtClean`；第六十二轮 Go 单测与 `TestGoSourcesContainNoLintSuppressions`（PR #503 / PR #505 / #506）及第六十一轮扩展 `TestEveryGoPackageHasTestFiles`（PR #497 / PR #499 / #500）见 `docs/WORKBENCH_V4.md`；第六十三轮 Stage 1（PR #509）为 `internal/models/environment`（**89.2%→93.1%**）、`internal/models/geometry`（**89.2%→99.2%**）与 `internal/adapters/atomicfile`（**87.0%→95.7%**）补强单测；Stage 2（PR #511）为 `internal/application`（**86.0%→91.4%**）补强单测，**20** 包语句覆盖均 **≥ 90%**（最低 `internal/adapters/gltf` **90.6%**）；Stage 3（#512）在 `cmd/sat/repo_workbench_guards_test.go` 新增 `TestWorkbenchSourcesContainNoLintOrTsSuppressions`，扫描 `workbench/src/` 下 `.ts` / `.tsx` / `.js` / `.mjs` / `.cjs` 注释，禁止 `eslint-disable` / `@ts-ignore` / `@ts-expect-error` / `@ts-nocheck`。第六十四轮 Stage 1（PR #515）把 `workbench/src/render-access.ts` 从 **300** 行拆到 **184** 行并新增 `render-access-helpers.ts`（**120** 行），把 `workbench/src/styles/states-responsive.css` 从 **393** 行拆到 **259** 行并新增 `styles/responsive.css`（**134** 行）；主 CSS **42,086 B** 逐字节一致，首屏 JS **76,850 B**、主入口 JS **43,145 B** 不变。Stage 2（PR #517）用 `check-unit-pure-parse.ts`（**212** 行）与 `check-unit-pure-display.ts`（**240** 行）直接覆盖 **9** 个原先没有直接单测的纯逻辑工作台模块，并接入 `npm run check-unit`（**209** 条断言）。Stage 3（#518）加固 `cmd/sat/repo_workbench_guards_test.go`，使 `if` / `while` / `for` / `with (...) /regex/` 与 `satisfies /regex/` 按正则字面量扫描。第六十五轮 Stage 1（PR #521 / `d112523`）把 `internal/application/trade_pack_build.go` 从 **297** 行拆到 **173** 行并新增 `trade_pack_build_load.go`（**129** 行），把 `batch_compare.go` 从 **297** 行拆到 **115** 行并新增 `batch_compare_row.go`（**71** 行）与 `batch_compare_format.go`（**123** 行），把 `trade_pack_summary.go` 从 **293** 行拆到 **173** 行并新增 `trade_pack_summary_format.go`（**128** 行）。Stage 2（PR #523 / `8541b1d`）把 `workbench/src/render-cases-view.ts` 从 **292** 行拆到 **140** 行并新增 `render-cases-export.ts`（**62** 行）、`render-cases-panel.ts`（**82** 行）与 `render-cases-keys.ts`（**24** 行），把 `render-view.ts` 从 **290** 行拆到 **150** 行并新增 `render-view-export.ts`（**48** 行）与 `render-view-secondary.ts`（**129** 行），把 `access-view-math.ts` 从 **290** 行拆到 **171** 行并新增 `access-view-math-geom.ts`（**72** 行）与 `access-view-math-place.ts`（**75** 行）；首屏预加载 JS **76,719 B**（`< 80,000 B`），主入口 JS **43,014 B**（`< 45,000 B`），主 CSS **42,086 B**（`<= 46,080 B`），懒加载 `three-vendor` **642,039 B**（`<= 716,800 B`）。Stage 3（#524）加固 `cmd/sat/repo_workbench_guards_test.go`（**435** 行），使 `for await (...) /regex/` 按正则字面量扫描，同时 `await (a + b) / c` 仍按除法；并为 `internal/adapters/gltf` 补强单测，语句覆盖 **90.6%→93.2%**。`go test -cover ./...` 显示 **20** 个 Go 包语句覆盖均 **≥ 90%**，最低是 `internal/application` 的 **91.4%**。双模板 `verify-pack` 均为 **52/52**，`doctor` 均为 **12/12**。输出仍标记 simulated，科学状态仍是 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。第六十六轮 Stage 1（PR #527 / `f274696`）把 `internal/core/scheme.go` 从 **289** 行拆到 **116** 行并新增 `scheme_assumptions.go`（**115** 行）与 `scheme_geometry.go`（**60** 行），把 `internal/application/doctor_dist.go` 从 **288** 行拆到 **114** 行并新增 `doctor_dist_budget.go`（**88** 行）与 `doctor_dist_fixtures.go`（**101** 行），把 `internal/models/thermal/thermal.go` 从 **287** 行拆到 **108** 行并新增 `thermal_heat.go`（**126** 行）与 `thermal_isolated.go`（**73** 行）；上述 **9** 个文件均 ≤ **126** 行。Stage 2（PR #529 / `e971377`）把 `workbench/src/render-factors-section.ts` 从 **289** 行拆到 **195** 行并新增 `render-factors-tabs.ts`（**45** 行）、`render-factors-filter.ts`（**85** 行）与 `render-factors-actions.ts`（**83** 行），把 `workbench/src/ui/shortcut-help.ts` 从 **275** 行拆到 **202** 行并新增 `shortcut-help-bindings.ts`（**45** 行）与 `shortcut-help-focus.ts`（**39** 行），把 `workbench/src/ui/reference-eclipse-export.ts` 从 **274** 行拆到 **83** 行并新增 `reference-eclipse-export-parse.ts`（**79** 行）、`reference-eclipse-export-csv.ts`（**95** 行）与 `reference-eclipse-export-markdown.ts`（**45** 行）；上述 **11** 个文件均 ≤ **202** 行；首屏预加载 JS **76,719 B**，主入口 JS **43,014 B**，主 CSS **42,086 B**，懒加载 `three-vendor` **642,039 B**。Stage 3（#530）为 `internal/application` 补强单测，语句覆盖 **91.4%→93.1%**（**5276/5670**，**≥ 93.0%**）。`go test -cover ./...` 显示 **20** 个 Go 包语句覆盖均 **≥ 92.3%**，最低是 `configs/packs` 与 `configs/schemes` 的 **92.3%**。双模板 `verify-pack` 均为 **52/52**，`doctor` 均为 **12/12**。输出仍标记 simulated，科学状态仍是 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。第六十七轮 Stage 1（PR #533 / `6162b22`）把 `internal/models/thermal/array_body.go` 从 **282** 行拆到 **56** 行并新增 `array_body_coupled.go`（**235** 行），把 `internal/application/report.go` 从 **281** 行拆到 **139** 行并新增 `report_types.go`（**91** 行）与 `report_compare_quantity.go`（**54** 行），把 `internal/application/doctor_checks.go` 从 **275** 行拆到 **124** 行并新增 `doctor_checks_fixture.go`（**159** 行）；上述 **7** 个文件均 ≤ **235** 行，AST 与 `go doc -all` 与拆分前一致。Stage 2（PR #535 / `6288803`）把 `workbench/src/ui/launch-export.ts` 从 **274** 行拆到 **76** 行并新增 `launch-export-constants.ts`（**88** 行）、`launch-export-normalize.ts`（**31** 行）、`launch-export-markdown.ts`（**44** 行）与 `launch-export-csv.ts`（**62** 行），把 `workbench/src/export-view.ts` 从 **272** 行拆到 **61** 行并新增 `export-view-types.ts`（**41** 行）、`export-view-files.ts`（**53** 行）与 `export-view-resolve.ts`（**160** 行），把 `workbench/src/ui/coverage-export.ts` 从 **272** 行拆到 **19** 行并新增 `coverage-export-constants.ts`（**10** 行）、`coverage-export-markdown.ts`（**81** 行）与 `coverage-export-csv.ts`（**186** 行）；上述 **13** 个文件均 ≤ **186** 实际行，循环依赖 **0**；首屏预加载 JS **76,719 B**，主入口 JS **43,014 B**，主 CSS **42,086 B**，懒加载 `three-vendor` **642,039 B**。Stage 3（#536）为 `configs/packs`、`configs/schemes` 与 `internal/models/power` 补强单测，语句覆盖 **92.3%→100.0%**（**13/13**）、**92.3%→100.0%**（**13/13**）与 **92.5%→99.2%**（**253/255**，**≥ 94.0%**）。`go test -cover ./...` 显示 **20** 个 Go 包语句覆盖均 **≥ 93.1%**，最低是 `internal/application` 与 `internal/models/environment` 的 **93.1%**。双模板 `verify-pack` 均为 **52/52**，`doctor` 均为 **12/12**。输出仍标记 simulated，科学状态仍是 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。第六十九轮 Stage 1（PR #545 / `db2a368`）把 `internal/application/trade_pack_spec.go`、`internal/application/sweep_grid.go` 与 `internal/models/ledger/ledger.go` 拆成 **8** 个 Go 子模块（各 ≤ **208** 行）；Stage 2（PR #547 / `413a2f7`）把 `render-compare-sweep.ts`、`ui/geometry-export.ts` 与 `ui/access-export-parse.ts` 拆成 **8** 个 TS 子模块（各 ≤ **201** 行）；Stage 3（#548）将全仓非测试源码门禁 **300 → 270** 并登记 `TestRound69StageSplitSourcesPresent`；最长非测试文件 `internal/application/scheme_diff.go` **262** 行；`go test -cover ./...` 显示 **20** 个 Go 包均 **≥ 93.1%**（**19** 个 **≥ 94.0%**，最低 `internal/models/environment` **93.1%**）；首屏 JS **76,721 B**、主入口 JS **43,016 B**、主 CSS **42,086 B**、懒加载 `three-vendor` **642,039 B**。输出仍标记 **simulated**，科学状态 **unverified**；SAT-REQ-007: not_satisfied。Stage F: not_met。第六十八轮 Stage 1（PR #539 / `23e08f9`）把 `internal/application/compare_zip.go` 拆到 **44** 行并新增 `compare_zip_ledger.go`（**130** 行）与 `compare_zip_rows.go`（**112** 行），把 `internal/models/imaging/sample.go` 拆到 **79** 行并新增 `sample_access.go`（**93** 行）与 `sample_eval.go`（**114** 行），把 `internal/models/imaging/build.go` 拆到 **189** 行并新增 `build_request.go`（**90** 行）；上述 **8** 个文件均 ≤ **189** 物理行（`bufio.Scanner`）。Stage 2（PR #541 / `2b77557`）把 `workbench/src/ui/factors-export.ts` 拆到 **207** 行并新增 `factors-export-published.ts`（**60** 行），把 `workbench/src/render-tree.ts` 拆到 **91** 行并新增 `render-tree-controller.ts`（**171** 行），把 `workbench/src/access-view.ts` 拆到 **228** 行并新增 `access-view-mount-lifecycle.ts`（**106** 行）与 `access-view-mount-mesh.ts`（**69** 行）；上述 **7** 个文件均 ≤ **228** 物理行；首屏预加载 JS **76,721 B**，主入口 JS **43,016 B**，主 CSS **42,086 B**，懒加载 `three-vendor` **642,039 B**。Stage 3（#542）为 `internal/application`、`internal/adapters/gltf` 与 `cmd/sat` 补强单测，语句覆盖 **93.1%→94.0%**（**5332/5670**）、**93.2%→94.0%**（**110/117**）与 **93.2%→96.2%**（**1035/1076**）；`internal/models/environment` 仍为 **93.1%**（**121/130**）。`go test -cover ./...` 显示 **19** 个 Go 包语句覆盖 **≥ 94.0%**，最低仍是 `internal/models/environment` 的 **93.1%**。双模板 `verify-pack` 均为 **52/52**，`doctor` 均为 **12/12**。输出仍标记 simulated，科学状态仍是 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。`npm run check-demo-bundle` 仍核对首屏预加载 JS 低于 80,000 B、主入口 JS 低于 45,000 B、主 CSS 不超过 46,080 B。

工作台以后若显示方案几何，只加载 Go 从冻结方案导出的 glTF，并用 Three.js 0.187.0 显示对照。Three.js 只在打开方案几何或 `#access` 五拍播放时按需载入；首屏与 `#compare` 等纯表图视图不下载 `three-vendor` chunk。`#compare` 的对照表、参数差异、四方案表与扫频按需载入 `render-compare-*` 懒块（源码由 `render-compare.ts`、`render-compare-lead.ts`、`render-compare-input-diff.ts`、`render-compare-scan.ts`、`render-compare-batch.ts`、`render-compare-batch-table.ts`、`render-compare-batch-pair.ts`、`render-compare-batch-logic.ts`、`render-compare-sweep.ts`、`render-compare-sweep-grid.ts` 与 `render-compare-shared.ts` 组装）；`#factors` 与命名工况 `#cases` 按需载入独立的 `render-audit-views-*` 懒块（源码由 `render-audit-views.ts`、`render-cases-view.ts`、`render-factors-view.ts` 与 `render-audit-shared.ts` 组装）；账本与记录（含 `#reference-eclipse`）按需载入独立的 `render-audit-*` 懒块。过境只读摘要按需载入 `access-export-*`；对照悬停按需载入 `trade-inspect-*`。顶栏冻结基线摘要按需载入 `provenance-summary-*`；对照分区辅助按需载入 `partition-*`；主对照解析按需载入 `parse-compare-*`；`#compare` 的多方案、扫频与二维网格夹具按需载入 `load-compare-fixture-*`。三维视口加载助手按需载入 `viewport-load-*`。快捷键帮助表按需载入 `shortcut-help-*`。`#launch`、`#coverage`、`#isl`、`#validation` 与 `#conductance-network` 按需载入 `render-secondary-*`（源码由 `render-secondary.ts` 与 `render-secondary-launch.ts`、`render-secondary-coverage.ts`、`render-secondary-isl.ts`、`render-secondary-validation.ts`、`render-secondary-network.ts`、`render-secondary-shared.ts` 组装）。`#geometry`、`#provenance`、`#evidence`、`#schemes`、区域成像任务卡、`#ledger` 工作区与 `#reference-eclipse` 的非首屏视图按需载入 `render-detail-views-*`（源码由 `render-detail-views.ts` 与 `render-detail-geometry.ts`、`render-detail-basis.ts`、`render-detail-schemes.ts`、`render-detail-chrome.ts`、`render-detail-imaging.ts` 组装）。`#access` 五拍播放按需载入 `render-access-*`（源码视口数学由 `access-view.ts` 与 `access-view-math.ts` 组装）。非首屏视图的挂载与分发按需载入 `render-branch-*`（源码由 `render-branch.ts` 与 `render-branch-audit.ts`、`render-branch-detail.ts`、`render-branch-secondary.ts`、`render-branch-compare.ts`、`render-branch-shared.ts`、`render-branch-types.ts` 组装）。首屏主入口与 `dist/index.html` 不静态拉入这些视图及其解析器，也不预加载仅供导出使用的 `csv-*` 与 `summary-export-format-*`，也不预加载 `access-export-*`、`trade-inspect-*`、`provenance-summary-*`、`partition-*`、`parse-compare-*`、`load-compare-fixture-*`、`viewport-load-*`、`shortcut-help-*`、`render-detail-views-*`、`render-access-*` 或 `render-branch-*`。首屏预加载 JS 合计低于 80,000 B。主入口 JS 低于 45,000 B。主 CSS `index-*.css` 不超过 46,080 B（45 KiB）。`npm run check-demo-bundle` 在构建后核对上述拆分、首屏预加载 JS 低于 80,000 B 与体积预算，并断言 `render-access-*` 不在首屏预加载列表中。加载中视口内给出只读占位「正在加载三维视口」。`probeWebGL` 失败、无法创建 WebGL 渲染上下文，或 `webglcontextlost` / `webglcontextrestored` 时，视口内给出中文只读说明，并保留文字、表格与 SVG。Three.js 场景图不是几何权威，浏览器也不重算光照、地影、功率或温度。glTF 的尺寸来自参数化方案。文件元数据保持未验证；估算写出的数目标 simulated。材质颜色只用于分辨本体、帆板和散热面，不是光学属性。视口标题是正在使用的方案前缀。文件里的 scheme_id 与打开时的前缀不同时，标题改成文件里的前缀，并标「前缀不一致」。左侧只列出这份 glTF 已经发表的命名网格；点名称或点网格会互相点亮。没有命名网格时不编造节点。方案几何视口提供「重置视角」，幂等恢复默认相机位置与目标点；视口容器聚焦后按 `R` 做同一件事，输入框和文本框内不触发。重置后以 `aria-live="polite"` 提示「已重置默认视角」。WebGL 不可用或 `webglcontextlost` 时收起重置按钮，不留下失效控件。方案几何的视口光照只用于看清网格，不是轨道光照，也不是已发表太阳方向或晨昏线。方案几何可复制只读摘要 Markdown，或下载 `indigit-sat-geometry.md` / `indigit-sat-geometry.csv`，只转写已发表的参数化几何、glTF 节点与包络字段，缺值保持 `missing`，并写明 `parametric_scheme`、`simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。这只是参数化几何预览，不是 CAD/FreeCAD 详细结构件。浏览器不重算几何，不虚构尺寸。

加载实现在 [workbench/](../workbench/README.md)。本文仍是信息架构，不是那份实现，也不改写 `prototype/`，也不引入 FreeCAD、Blender 或 Python。见议题 [#11](https://github.com/leopold1989/indigit-sat/issues/11)、[#8](https://github.com/leopold1989/indigit-sat/issues/8) 与 [#9](https://github.com/leopold1989/indigit-sat/issues/9)。

## 命名工况

三份工况来自 Go 的 `sat apply-case`，不是浏览器套出来的。按钮是最热、最冷、整轨断电。锚点是 `#case-hottest`、`#case-coldest`、`#case-unpowered`。它们不占二十八个单因素按钮。`#factor-*` 与 `#access` 仍按原锚点工作。

对照列写成初态和工况，差值列写成工况差值。`difference_class` 是 `named_case`。因素和假定值读命令行 `case_factors`，来源保持 assumed。浏览器不把这些值写进方案，不重算温度包络、发电或地影焦耳。最热和最冷的初态是方案 A。整轨断电的初态是方案 B，只显示日照负载和地影负载都改为 0 W 之后的夹具；发电仍是命令行给出的原值。`#cases` 可复制只读摘要 Markdown，或下载 `indigit-sat-cases.md` / `indigit-sat-cases.csv`，只转写已发表字段并写明 `difference_class: named_case`（非单因素结论、非方案差值）以及 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。缺值保持 `missing`。科学状态保持未验证。写进这里不等于议题 [#56](https://github.com/leopold1989/indigit-sat/issues/56) 关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

## 成像过境

打开工作台先看到区域成像这张根卡。点开之后的三张卡片只使用 `imaging-access.json` 里已经发表的字段：

- 区域：`access_id`、假定目标的来源和标记、适用域、光照标签。夹具没有地名就不编一个地名。
- 过境：各拍的 `orbit_t0_s` 与 `orbit_t1_s`，以及光照标签。判定、几何可达、光照差是可见主标签，数值仍是已发表记号，例如 `target_eclipse`、`true`、`false`。合同键名 `verdict`、`geometry_reachable`、`lighting_poor` 只出现在拽开的「合同字段」里，不当主标签。界面写明这是已发表的一次访问，不是根据 TLE 或公开目录预测的下次过境。
- 这趟母线：`summary` 里的 `sample_power_margin_w`、`cruise_power_margin_w`、`power_margin_change_w`，以及对应的发电字段。必须保留 `not_orbit_average_ledger`。这些瓦特是稳住中点相对巡航姿态的变化，不是轨道平均账本，不得加进 `power_margin_w`，也不得写成方案级地影能量或温度包络。

这三张卡片的锚点导出同一份已加载的成像 JSON。五拍播放仍在 `#access`，可以从过境卡片进入。不得删掉这五拍。

工作台有一节播放一次成像访问。数值、姿态、万向架角、视线、足迹和样本功率都来自 Go 的 `sat access` 序列。浏览器加载该方案已经导出的 glTF，把网格放到序列给出的位置和本体轴上。样本之间可以插值，用来把播放看顺；读数仍用已发表样本。插值不是第二套轨道、姿态或成像几何。

五拍是序列里的播放日程，界面上是一个分段控件：远景、机动、稳住、沿视线放大、拉回巡航。远景里的轨道弧用序列给出的地影旗着色。稳住一拍读出离底角和目标光照。若序列写明几何可达但光照差，界面照写。放大一拍只沿已发表的相机点移动，并画出示意格网。格网标记 simulated，不是测量影像。足迹分辨率保持缺失，不写成已验证的 GSD。视口旁有「默认全景」「贴近卫星」「重置视角」，分别用已发表的 `wide_camera_f_m`、卫星位置加 `slew_camera_offset_f_m`，以及当前拍自己的视点。重置视角幂等回到当前拍默认视点。读数写出当前已发表样本的序号、时刻和日照或地影。焦点在播放控制或视口里时，空格播放或暂停，左右方向键按已发表样本前后各走一步；视口容器聚焦后按 `R` 重置默认视角。输入框、文本框和快捷键表打开时这些键不接手。重置后以 `aria-live="polite"` 提示「已重置默认视角」。WebGL 不可用或上下文丢失时收起视角按钮。`prefers-reduced-motion: reduce` 时样本之间不再插值，播放按已发表样本步进。地球仍是 Three.js 0.187.0 的球体，半径是已发表的 `earth_radius_m`。表面是 NASA Blue Marble 的自然色影像，标记 simulated，未验证。它贴在轨道几何帧上，是轨道系示意，不是地固坐标，非 ECEF，没有历元，界面不编造历元，也不编造地名。这不是谷歌地球，不使用谷歌影像或商标。明暗、晨昏线和淡淡的边缘晕光只按这份夹具已发表的太阳方向，远景相机点仍是已发表的 `wide_camera_f_m`，只把透视张角收到便于看全地球盘。视口信息区写明只读仿真示意，以及 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。这不是温度，不是地球红外，也不是 `#compare` 里的温度包络。浏览器不另解轨道、光照、热或温度。

若序列给出样本发电和样本功率裕度相对巡航姿态的变化，界面显示这组已发表的瓦特。它们不是轨道平均账本，界面不把它们加进 `power_margin_w`。目标位置、万向架限度和机动时长保持 assumed。科学状态保持未验证。这不是飞行运行控制台。写进这里不等于议题 [#34](https://github.com/leopold1989/indigit-sat/issues/34) 关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

工作台在区域成像下有一节覆盖与重访，锚点是 `#coverage`。它显示 `sat coverage` 对同一个假定区域的原文：已发表的沿轨角、跨轨角、每份访问的几何覆盖和光照结论，以及重访间隔。示例里重访间隔是 missing。标记是未验证、仿真 / simulated。目标角来源是 assumed。这一节不是三十个单因素按钮之一，也不是第五张根卡，也不进入首屏读取。浏览器不求解覆盖，不重算重访，也不根据星历目录预测下一次过境。高度和升交点地方时 LTAN 仍是方案输入。夹具读不到时，这一节显示错误，区域、过境和这趟母线仍在。这不是星座运行台，也不是星历预报。写进这里表示议题 [#107](https://github.com/leopold1989/indigit-sat/issues/107) 的第一刀已经显示。不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

覆盖与重访（`#coverage`）可复制只读摘要 Markdown，或下载 `indigit-sat-coverage.md` / `indigit-sat-coverage.csv`，只转写已发表的方案冻结身份、区域几何可达与光照结论、目标太阳高度与重访间隔，未发表保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。高度和 LTAN 仍是方案输入；覆盖不进入能量账，也不是授权因素。这不是星座运行台，也不是星历预报，也不是星间链路。浏览器不重算，不从轨道周期或 TLE 推算重访，不补造。

## 地影参考

工作台在成像过境之后有一节地影参考，锚点是 `#reference-eclipse`。它显示 `sat reference-eclipse` 对方案 A 和方案 B 的原文。标记是未验证、仿真 / simulated、参考 / 非权威。这一节不是二十八个单因素按钮之一，也不是三个命名工况之一。浏览器不重算光照、地影、发电或温度。权威地影时长仍是已发表的圆柱本影。参考圆锥本影单独标记，不写回能量账。夹具读不到时，这一节显示错误，其余分区仍在。`#reference-eclipse` 还可复制地影参考只读摘要 Markdown，或下载 `indigit-sat-reference-eclipse.md` / `indigit-sat-reference-eclipse.csv`，只转写已发表的方案冻结身份、源 SHA-256、圆柱本影时长、参考圆锥本影时长与已发表差值，缺值保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。权威地影时长仍是已发表的圆柱本影，参考圆锥本影单独标记，不写回光照、地影或能量账。这不是阶段 F，也不是飞行预测。浏览器不重算。写进这里只表示议题 [#62](https://github.com/leopold1989/indigit-sat/issues/62) 的第一切片已经显示。议题 #62 已经关闭。可选地影参考仍在。不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

工作台在方案对照下有一节发射约束，锚点是 `#launch`。它显示 `sat launch-constraint` 对两份示例方案的原文：已发表的质量、矩形包络、入轨假定，以及 Go 写出的一致性结论。标记是未验证、仿真 / simulated，数值来源是 assumed。这一节不是三十个单因素按钮之一，也不是三个命名工况之一，也不进入首屏读取。浏览器不求解运载能力，不重算入轨，也不改写轨道高度或升交点地方时 LTAN。夹具读不到时，这一节显示错误，其余分区仍在。这不是火箭飞行，也不是运载选型。写进这里表示议题 [#104](https://github.com/leopold1989/indigit-sat/issues/104) 的第一刀已经显示。不开始阶段 F，也不表示 SAT-REQ-007 已经满足。

发射约束（`#launch`）可复制只读摘要 Markdown，或下载 `indigit-sat-launch-constraint.md` / `indigit-sat-launch-constraint.csv`，只转写已发表的质量、包络、入轨高度 / LTAN 一致性结论与方案冻结身份，缺值保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。质量、包络与入轨假定不进入能量账，也不是授权单因素。这不是火箭飞行，也不是运载选型。浏览器不重算，不补造。

工作台在方案对照下有一节星间视线，锚点是 `#isl`。它显示 `sat isl` 对方案 A 与方案 B 的原文：假定轨道正午、距离和球地球遮挡。示例里距离是 8903637.954640 m，`geometric_los` 是 occulted。ψ 来源是 assumed。历元和地名是 missing。标记是未验证、仿真 / simulated。这一节不是三十个单因素按钮之一，也不是第五张根卡，也不进入首屏读取。浏览器不求解视线、距离或遮挡，也不根据星历目录预测下一次建链。高度和升交点地方时 LTAN 仍是方案输入。夹具读不到时，这一节显示错误，其余分区仍在。这不是星座运行台，也不是路由或调度。`#isl` 还可复制星间视线只读摘要 Markdown，或下载 `indigit-sat-isl.md` / `indigit-sat-isl.csv`，只转写已发表的方案冻结身份、源 SHA-256、高度、LTAN、半长轴、倾角，以及链路距离、地球遮挡与几何视线，未发表地名和历元保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。高度和 LTAN 仍是方案输入，视线不进入能量账，也不是授权因素。浏览器不求解距离或地球遮挡。写进这里表示 SAT-REQ-013 的第一问已经显示。不开始阶段 F，也不表示 SAT-REQ-007 已经满足。不扩展议题 #63 或 #74。

工作台在依据下有一节验证清单，锚点是 `#validation`。它显示 `sat validation-record` 对方案 A 与方案 B 的原文：已经发表的方案量、模型输出仍标 simulated、科学状态仍是 unverified、参考测量为 missing、误差和不确定度为 missing。校准来源与验证来源分开，两侧都是 missing。已登记文献的角色仍是 input，不升为校准集或独立验证集。方案 A 的功率裕度仍是已发表的 13.728951 W。方案 B 的帆板节点低值仍是 missing。方案 A 的冻结身份仍是 `sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92`。这一节不是三十个单因素按钮之一，也不是第五张根卡，也不进入首屏读取，也不替换来源和证据。浏览器不计算误差、残差或验证，也不把仿真写成测量。夹具读不到时，这一节显示错误，来源和证据仍在。`#validation` 还可复制验证清单只读摘要 Markdown，或下载 `indigit-sat-validation.md` / `indigit-sat-validation.csv`，只转写已发表的台账头、方案冻结身份、源 SHA-256 与每一行已发表量，缺值保持 `missing`，并写明 `simulated`、`unverified`、`SAT-REQ-007: not_satisfied`、`Stage F: not_met`。方案 B 的帆板低值保持 missing。同一已发表量若同时出现在对照表和能量账，两行都保留原文。这份台账不是科学验收。浏览器不计算误差、残差或验证。写进这里表示议题 [#114](https://github.com/leopold1989/indigit-sat/issues/114) 的第一刀已经显示。阶段 F 可以开始，因为科学验收不再是开工条件。SAT-REQ-007 仍未满足，阶段 F 的退出条件仍未达成。不扩展议题 #63 或 #74。

## 首屏读取

打开工作台时，浏览器并行读取主对照原文 `compare.txt`、两份方案 JSON 原文、两份 `export-gltf` 原文，以及 `imaging-access.json`，然后绘制。三十项单因素（`#factors` / `#factor-*`）与命名工况（`#cases` / `#case-*`）在展开对应工作区后再读夹具，并由 `render-audit-views-*` 懒块按需载入；首屏不下载该块。账本与记录（`#ledger` / `#reference-eclipse` / `#unchanged` / `#domains` / `#refinement`）打开后才载入 `render-audit-*`；首屏不下载该块。过境只读摘要打开后才载入 `access-export-*`；对照读数悬停才载入 `trade-inspect-*`。顶栏「冻结基线与已加载夹具」按需载入 `provenance-summary-*`；工作区工况与只改一项链接、账本对照量分区按需载入 `partition-*`；主对照解析按需载入 `parse-compare-*`。`batch-compare.json`、`sweep-altitude.json`、`sweep-ltan.json` 与 `sweep-grid-altitude-ltan.json` 在打开 `#compare` 后才由 `load-compare-fixture-*` 读取。方案几何与 `#access` 播放按需载入 `viewport-load-*`。顶栏快捷键帮助表按需载入 `shortcut-help-*`。方案几何、来源、证据、冻结方案、区域成像任务卡、账本工作区与地影参考的非首屏渲染打开后才载入 `render-detail-views-*`；首屏不下载该块。`#access` 五拍播放打开后才载入 `render-access-*`；非首屏挂载与分发打开后才载入 `render-branch-*`；首屏不下载这两块。首屏预加载 JS 合计低于 80,000 B。`reference-eclipse.txt`、`launch-constraint.txt`、`coverage.txt`、`isl.txt`、`compare-conductance-network.txt` 和 `validation-record.txt` 在打开对应锚点时再读；这些次级审计分区由独立的 `render-secondary-*` 懒加载块按需载入，首屏主入口与 `index.html` 不静态拉入对应解析器。地球影像也不在这次读取里，进到五拍播放才加载。`compare.json` 仍是 `npm run write-fixture` 的构建与测试副本，不是首屏门禁。过境夹具读失败时，区域成像下的任务卡片显示错误，不编造数字；主对照已经读入时，`#compare` 仍可绘制。导出仍只下载已经读入的原始字节，不重新序列化，文件名不变。夹具还没读入时，导出按钮不写出替代内容。绘制顺序是顶栏，然后四张根卡。点开之后才是对应的子卡。3D 与 glTF 在文字卡片绘制之后加载。`#compare`、`#access`、`#access-region`、`#access-pass`、`#access-bus`、`#launch`、`#provenance`、`#evidence` 会把树展到对应节点。`#coverage` 把树展到区域成像下的覆盖与重访，并在那时才读取 `coverage.txt`。`#isl` 把树展到方案对照下的星间视线，并在那时才读取 `isl.txt`。`#conductance-network` 把树展到方案对照下的导热网络，并在那时才读取 `compare-conductance-network.txt`。`#validation` 把树展到依据下的验证清单，并在那时才读取 `validation-record.txt`。来源和证据的长表默认折起，展开后仍是全部已登记行。

悬停、焦点和展开只用 150 ms 线性的颜色、背景、边框或透明度变化，可被下一次状态打断。树展开时进入是 150 ms ease-out，带 8 px 位移；离开是 120 ms ease-in。`prefers-reduced-motion: reduce` 时这些过渡是 0 s，树直接切换。浅色主题的 glTF 视口用底层色，不写死深色井。顶栏用实底。

## 交互（议题 #116）

这一节只规定这一刀怎么操作、怎么读状态。四张根卡、树的父子和锚点不变。锁定色板不变。夹具数字、授权因素和方案 A 的冻结身份不变。浏览器仍只显示，不求解。不开始阶段 F，不扩展议题 #63 或 #74。

三项目标，都要能在界面上指出来：

1. 控件状态。主按钮、默认、ghost、选中、按下、不可用各有可见差别。悬停、焦点、选中、按下只改颜色、背景、边框或透明度，150 ms 线性，可被下一次状态打断。焦点只用 `:focus-visible`。夹具未载入时，导出按钮仍可聚焦，外观是不可用，状态行写明不会写出替代内容。导出完成后，状态行写明文件名，并保留未验证与 simulated。
2. 树和路径。根卡和下一层入口是按钮，上面有「打开」。面包屑标出当前位置；当前项是位置，不用主按钮的实心底。回车或空格打开，Escape 返回上一层。进入是 150 ms ease-out、8 px 位移；离开是 120 ms ease-in。`prefers-reduced-motion: reduce` 时这些过渡是 0 s。
3. 同一种阅读。后加视图与前面的卡片同一套：标题、说明、诚实标记、数字保持一行。`#validation` 按已发表分组逐条读方案量，不再用十列宽表。和台账抬头相同的标记不再逐行重复。发射约束、覆盖与重访、导热网络、星间视线使用同一套加载、失败和缺失。缺失、未验证、仿真保持警告色，不改成弱化的灰字。加载写「正在读取」，尚未读取写「待读取」。这两句用强调色，不用警告色。「读取失败」才用警告色。缺值保持「缺失」。宽屏和窄屏都不出现页面横向滚动。`#compare` 内的工程简报操作栏、多方案权衡、参数扫频预览与二维权衡矩阵在 768 px 与 480 px 以下换行收拢；宽表仍在卡片内横向滚动，不让整页溢出。

## 打印工程简报（议题 #164）

`#compare` 的工程简报操作栏提供「打印简报」，调用浏览器原生打印。打印样式强制白底深字与高对比边框，去掉阴影；隐藏主题切换、导出、复制/下载、扫频切换、二维权衡矩阵指标切换、单因素筛选和 3D/成像操作控件，保留顶栏「未验证」「仿真」、当前路径、冻结身份、说明文字、二维权衡矩阵数字与选中格详情条，以及已经展开的数据表，并取消表格容器的滚动裁切以便完整打印。浏览器不重算，也不改写夹具数字。

静态卡片悬停不假装可点。只有按钮、链接和树卡才有悬停、按下和选中。诚实条留在顶栏。

## 动效、光照与读取进度（议题 #126）

折页、因素或工况面板、快捷键表层，以及方案几何里节点和网格的交叉高亮，走和树一样的短促运动：进入 150 ms ease-out、8 px，透明度 150 ms。下一次状态可以打断。`prefers-reduced-motion: reduce` 时这些时长是 0 s，不另写会把时长改回去的覆盖。

轨道视口的方向光和补光都沿已发表的太阳方向。补光的亮侧是向阳，暗侧是背阴，不跟世界 +Y，也不是第二盏太阳。地球贴图、终止器和自然色不变，不编历元，不改成地固坐标。地球着色不读这两盏灯。方案几何视口仍是看清网格的显示光，不是轨道光照。

首屏六份夹具按已经读完的份数显示确定进度。glTF 和自然色影像只有在浏览器给出可计算的总字节、并且已经收到过未完成的一块时，才显示确定进度。单份文本夹具没有分步，仍是待读取、正在读取或读取失败。不画没有测量的填充条。缺失、未验证和仿真仍用警告色。这不是科学验收。SAT-REQ-007 仍未满足，阶段 F 仍未退出。

已经画出的方案对照、单因素和工况读数可以悬停，焦点落在同一行上时也打开同一浮层。浮层只补这一行还没写出来的已发表字段，例如角色、符号、所有者，以及和格子不同的命令行原文。因素和工况按钮在夹具读入之前没有浮层；读入之后，悬停或焦点列出这一份已经发表的功率裕度、地影能量余量、温度包络和 eclipse_verdict。不把 carries 或 deficit 涂成通过或失败。没有多出来的已发表字段时不加浮层。适用域、工况因素表、发射约束、覆盖与重访、星间视线和验证清单不加这一层。

## 导出与键盘

顶栏有导出按钮。它下载当前锚点对应的、页面已经加载的那一份夹具，不调用 `sat`，不重算，也不另写数字。

| 当前锚点 | 下载的已加载内容 |
|---|---|
| 无锚点、`#compare`，以及瓦特账本、地影能量、温度包络等主对照分区 | 方案 A 与方案 B 的 `compare` 命令行原文 |
| `#factor-*` | 这一单因素的 `compare-factor` 原文 |
| `#case-hottest`、`#case-coldest`、`#case-unpowered` | 这一工况的 `apply-case` 原文 |
| `#access`、`#access-region`、`#access-pass`、`#access-bus` | 成像过境的已发表 JSON 原文 |
| `#reference-eclipse` | 地影参考原文 |
| `#launch` | 发射约束原文。只下载已经载入的 `launch-constraint.txt` 字节 |
| `#coverage` | 覆盖与重访原文。只下载已经载入的 `coverage.txt` 字节 |
| `#isl` | 星间视线原文。只下载已经载入的 `isl.txt` 字节 |
| `#conductance-network` | 导热网络对照原文。只下载已经载入的 `compare-conductance-network.txt` 字节 |
| `#validation` | 验证清单原文。只下载已经载入的 `validation-record.txt` 字节 |

夹具没有载入时，按钮仍可聚焦，但不写出替代内容。五组单因素的顺序和分组不改。卡片布局不改变这些锚点、导出字节或键盘角色。

键盘可以到达并切换：工作区卡片里的主对照、五组单因素按钮、三份命名工况、成像过境、地影参考、验证清单，以及顶栏导出。单因素和工况在各自标签组里用方向键、Home 和 End 切换。选中的标签是 `aria-selected`。工作区当前项是 `aria-current`。成像过境的拍按钮是 `aria-pressed`。焦点用 `:focus-visible` 可见。控件有可访问名称。顶栏「未验证」保留。输出仍标 simulated，科学状态仍是 unverified。`?` 与 Shift+/ 打开已经接上的快捷键帮助面板，可以搜索；表打开时键盘焦点留在表内，关表后回到打开前的控件；输入框聚焦时这些键不触发。三维视口容器聚焦后按 `R` 重置默认视角，输入框内不触发。打印工程简报走 `#compare` 操作栏的「打印简报」，样式由 `@media print` 提供白底深字并隐藏非打印控件。写进这里是阶段 E 里交互、可访问性与导出检查的第一刀，见议题 [#89](https://github.com/leopold1989/indigit-sat/issues/89)。不等于议题关闭，也不开始阶段 F，也不表示 SAT-REQ-007 已经满足。卡片布局见议题 [#93](https://github.com/leopold1989/indigit-sat/issues/93)。写进这里不等于该议题关闭，也不开始阶段 F。

## 本草案不规定的内容

坐标与时间以 DATA_CONTRACT 的第一切片合同为准，本文不另写一套，也不规定求解步骤、步长、图的标尺或误差门槛。本文不替换 `prototype/`。实现见 `workbench/`，那份界面不是科学核对。Qt 不在本切片。变现不是这一层的内容。
