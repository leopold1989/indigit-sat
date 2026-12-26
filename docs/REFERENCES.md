# 文献与数据登记

本页登记可公开取得、并且许可足以支持科研与教学引用的来源。可再分发的原始文件和 `SHA256SUMS` 在 [docs/references/](references/README.md)。2026-11-26 那一批里，版权不许可再分发全文、但当时能够稳定下载的出版物，只记录官方 URL 和本地算出的 SHA-256，见同目录 `EXTERNAL.tsv`。

2026-11-26 下载并计算了 REF-001 至 REF-016 的哈希。哈希来自当时取得的字节，不是估计值。正文没有通读，没有改写需求验收门槛，也没有把任何来源标成科学验证、校准集或独立验证集。

2026-11-27 增补 REF-017 至 REF-026，用作早期权衡的公开论文。这一批只把许可明确允许再分发的全文写入 `docs/references/trade/`，并且只为这些入库文件计算 SHA-256。下载被拒绝，或者版权声明不允许再分发的条目，只登记公开出处，不入库，也不记录哈希。没有编造散列。每条的 scientific_status 都是 unverified，都不是已经科学验收的项目输入。除 REF-017 在议题 #59 里读过流程以外，正文没有通读。那一次阅读没有摘录数字，也没有写入求解器。没有改写需求验收门槛，也没有把论文中的温度、功率或材料数字写入求解器、夹具或方案。这次登记是 SAT-REQ-009 的公开来源记录，不开始阶段 F，也不代替 SAT-REQ-007。

第一切片的单位、坐标与时间合同写在 [docs/DATA_CONTRACT.md](DATA_CONTRACT.md)。那份合同记录本切片实际使用的单位词、本体坐标和升交点地方时 LTAN。它不是用下列文献核对后的科学结论。这些登记仍然只是输入。文献里的参考系、时间尺度和换算没有被抄进方案配置，方案里的常数仍是 assumed。

| ID | 标题/机构 | DOI 或原始链接 | 许可 | 本地文件或哈希 | 关联模型 | 适用域 | 状态 |
|---|---|---|---|---|---|---|---|
| REF-001 | NIST SP 330-2019，国际单位制 | https://doi.org/10.6028/NIST.SP.330-2019 | 美国政府出版物；BIPM 英文文本经许可编入 | `references/nist/NIST.SP.330-2019.pdf` | 单位 | SI 定义，2019 修订 | 已登记，未用作验证 |
| REF-002 | NIST SP 811，2008，SI 使用指南 | https://doi.org/10.6028/NIST.SP.811e2008 | 美国政府作品 | `references/nist/nistspecialpublication811e2008.pdf` | 单位写法与换算 | 未按 2019 年 SI 修订更新 | 已登记，未用作验证 |
| REF-003 | USNO Circular 179，Kaplan 2005 | https://aa.usno.navy.mil/downloads/Circular_179.pdf | 美国政府作品 | `references/usno/Circular_179.pdf` 及勘误 | 坐标与时间 | IAU 1997/2000 决议的说明；不等于 IERS Conventions (2010) | 已登记，未用作验证 |
| REF-004 | NAIF 通用文本核 | https://naif.jpl.nasa.gov/naif/rules.html | NAIF 允许未修改再分发其内核 | `references/naif/` 中的 LSK、PCK、FK | 时间、GM、天体半径、地球固连框架名 | 文本核；高精度地球指向另需 EOP | 已登记，未用作验证 |
| REF-005 | NAIF Time 与 Frames 必读文档快照 | https://naif.jpl.nasa.gov/pub/naif/toolkit_docs/C/req/time.html | SPICE 文档可公开取得；快照未改 | `references/naif/time.html`、`frames.html` | 时间与参考系说明 | CSPICE 必读页的 HTML 快照 | 已登记，未通读 |
| REF-006 | IERS Conventions (2010)，TN 36 | https://www.iers.org/TN36/ | Verlag des BKG，2010；全文未入库 | `EXTERNAL.tsv` 中 `iers-tn36-2010.pdf` | 坐标、时间、EOP 约定 | 2010 正式版，179 页 | 已登记并哈希，未用作验证 |
| REF-007 | USNO/IERS Bulletin A，`finals2000A.all` 快照 | https://maia.usno.navy.mil/ser7/finals2000A.all | 美国政府作品 | `references/usno/finals2000A.all` | 地球指向 | 1973-01-02 至文件末行 2028-01-15；含预报 | 已登记快照，未用作验证 |
| REF-008 | Spacetrack Report No. 3 | https://celestrak.org/NORAD/documentation/spacetrk.pdf | 批准公开发布，发行不受限 | `references/orbit/spacetrk.pdf` | SGP4/SDP4 平均根数 | 与 NORAD/GP 根数配套的解析模型，不是数值星历 | 已登记，未用作验证 |
| REF-009 | CelesTrak GP 快照，NORAD 25544 | https://celestrak.org/NORAD/elements/gp.php?CATNR=25544&FORMAT=CSV | 公开 GP；见条目中的使用政策 | `references/orbit/gp-catnr-25544.csv` | 轨道平均根数 | 单颗卫星、单个历元；不是独立定轨 | 已登记快照，未用作验证 |
| REF-010 | CCSDS 301.0-B-4 时间码 | https://ccsds.org/Pubs/301x0b4e1.pdf | CCSDS“合理复用”声明；全文未入库 | `EXTERNAL.tsv` 中 `ccsds-301x0b4e1.pdf` | 时间交换格式 | 2010-11 第 4 版 | 已登记并哈希，未用作验证 |
| REF-011 | CCSDS 502.0-B-3 轨道数据电文 | https://ccsds.org/Pubs/502x0b3e1.pdf | 同上 | `EXTERNAL.tsv` 中 `ccsds-502x0b3e1.pdf` | 轨道交换格式 | Issue 3，2023-04；编辑性修改 1，2023-05 | 已登记并哈希，未用作验证 |
| REF-012 | CCSDS 504.0-B-2 姿态数据电文 | https://ccsds.org/Pubs/504x0b2.pdf | 同上 | `EXTERNAL.tsv` 中 `ccsds-504x0b2.pdf` | 姿态交换格式 | 2024-01 第 2 版 | 已登记并哈希，未用作验证 |
| REF-013 | NOAA SWPC 太阳周指数 JSON 快照 | https://services.swpc.noaa.gov/json/solar-cycle/observed-solar-cycle-indices.json | 美国政府公开数据；文件内无许可字段 | `references/environment/observed-solar-cycle-indices.json` | 太阳活动环境输入 | 月值；`f10.7` 在本文件中大量为缺测哨兵 | 已登记快照，未用作验证 |
| REF-014 | GFZ Kp 与 ap | https://doi.org/10.5880/Kp.0001 | CC BY 4.0 | `references/environment/Kp_ap_since_1932.txt` | 地磁环境输入 | 1932-01-01 起的三小时指数；末行为初步值 | 已登记快照，未用作验证 |
| REF-015 | Markley，航天器姿态表示，1999 | https://ntrs.nasa.gov/citations/19990110711 | NTRS：美国政府作品，允许公共使用 | `references/attitude/19990110711.pdf` | 姿态表示 | 方向余弦、四元数、欧拉角等表示的讲稿 | 已登记，未通读 |
| REF-016 | NASA 小卫星技术现状 2024，电源、热、GNC 章 | https://ntrs.nasa.gov/citations/20250000142 | NASA 报告；电源章含第三方获准转载图，全文未入库 | `EXTERNAL.tsv` 中三个章节 PDF | 电源、热、GNC 范围说明 | 公开文献与厂商资料综述，不是本构模型 | 已登记并哈希，未用作验证 |
| REF-017 | Totani 等，2014，对地指向微纳卫星热设计流程 | https://doi.org/10.2322/tastj.12.Pf_11 | JSASS 与 ISTS 版权所有；全文未入库 | 仅引用，无 SHA-256 | 早期热设计权衡，未接入模型 | 期刊论文，10 页 | unverified，不是科学验收输入 |
| REF-018 | Wallace 等，2018，EIRSAT-1 稳态热分析 | https://doi.org/10.2514/6.2018-5285 | AIAA 版权保留；机构库版本未入库 | 仅引用，无 SHA-256 | 早期热设计权衡，未接入模型 | AIAA 2018-5285 | unverified，不是科学验收输入 |
| REF-019 | 李朋等，2024，立方星模块化电源与在轨试验 | https://doi.org/10.16791/j.cnki.sjg.2024.09.004 | 期刊声明保留所有权利；全文未入库 | 仅引用，无 SHA-256 | 早期电源权衡，未接入模型 | 实验技术与管理，2024 | unverified，不是科学验收输入 |
| REF-020 | Sakamoto 等，可展开太阳电池阵，arXiv:2601.12851 | https://arxiv.org/abs/2601.12851 | CC BY 4.0 | `references/trade/arxiv-2601.12851.pdf` | 早期电源与结构权衡，未接入模型 | 预印本 v1，8 页 | unverified，不是科学验收输入 |
| REF-021 | Sorensen 与 Halliwell，开源立方星太阳电池板，arXiv:2407.19356 | https://arxiv.org/abs/2407.19356 | CC BY 4.0 | `references/trade/arxiv-2407.19356.pdf` | 早期电源权衡，未接入模型 | 预印本 v1，9 页 | unverified，不是科学验收输入 |
| REF-022 | Vaz 等，COBEM 2009，空间太阳电池板热设计 | https://www.abcm.org.br/anais/cobem/2009/pdf/COB09-2602.pdf | ABCM 版权所有；全文未入库 | 仅引用，无 SHA-256 | 早期太阳电池板热权衡，未接入模型 | 会议论文，8 页 | unverified，不是科学验收输入 |
| REF-023 | NASA MSFC，立方星电源系统讲稿，2018 | https://ntrs.nasa.gov/citations/20180007969 | NTRS：公共使用允许，公开发行 | `references/trade/ntrs-20180007969.pdf` | 早期电源权衡，未接入模型 | 讲稿，78 页 | unverified，不是科学验收输入 |
| REF-024 | Gomez-San-Juan 等，小卫星太阳电池板热电模型 | https://doi.org/10.1109/TAES.2020.3048797 | IEEE 版本无开放许可；ICES 稿为 UPM 版权 | 仅引用，无 SHA-256 | 早期太阳电池板热电权衡，未接入模型 | 期刊论文与相关会议稿 | unverified，不是科学验收输入 |
| REF-025 | Dalibot 与 Tustain，SPEQTRE 初步热设计 | https://ttu-ir.tdl.org/server/api/core/bitstreams/6b3a5d50-0483-427d-afad-63e1433bc0c9/content | UKRI STFC RAL Space 版权；全文未入库 | 仅引用，无 SHA-256 | 早期热设计权衡，未接入模型 | ICES-2020-167 | unverified，不是科学验收输入 |
| REF-026 | Huang 与 Bu，2025，轻量微卫星热设计 | https://doi.org/10.3390/aerospace12010052 | CC BY 4.0 | `references/trade/mdpi-aerospace-12-00052.pdf` | 早期热设计权衡，未接入模型 | Aerospace，2025 | unverified，不是科学验收输入 |
| REF-029 | Selvadurai 等，2022，6U 低温制冷热控 | https://doi.org/10.3390/app12062858 | CC BY 4.0 | `references/trade/mdpi-applsci-12-02858.pdf` | 可选散热节点的导热数量级，1.5 W/K 不写入求解器 | Applied Sciences，2022 | unverified，不是科学验收输入 |
| REF-030 | ECSS-E-ST-31C，热控制 | https://ecss.nl/standard/ecss-e-st-31c-thermal-control/ | ECSS 版权；全文未入库 | 仅引用，无 SHA-256 | 集总热节点的流程说明 | 2008-11-15 | unverified，不是科学验收输入 |
| REF-031 | ECSS-E-HB-31-01 Part 4A，热分析手册 | https://ecss.nl/hbstms/ecss-e-hb-31-01-part-4a-thermal-design-data-analysis-guidelines-and-thermal-analysis-handbook/ | ECSS 版权；全文未入库 | 仅引用，无 SHA-256 | 线性导热写法，视角系数不计算 | 手册部分 | unverified，不是科学验收输入 |
| REF-032 | Fernández-Soler 等，2023，热解石墨片作为立方星被动热控 | https://doi.org/10.1016/j.asr.2023.03.019 | CC BY-NC-ND 4.0；全文未入库 | 仅引用，无 SHA-256 | 展开帆板铰链与导热索的数量级，不写入求解器 | Advances in Space Research 71 (2023) 4431–4442 | unverified，不是科学验收输入 |
| REF-033 | Natural Earth 1:110m 陆地，Kelso、Patterson 等 | https://github.com/nvkelso/natural-earth-vector/tree/v5.1.2/geojson | 公有领域 | `references/land/ne_110m_land.geojson` | 先前的示意海陆掩膜，工作台不再用它填色 | 1:110m 岸线。贴到轨道几何帧上不是地固坐标 | 已登记，未用作验证 |
| REF-034 | NASA Blue Marble，陆地、浅水与晕渲地形 | https://visibleearth.nasa.gov/images/57752/blue-marble-land-surface-shallow-water-and-shaded-topography | 美国政府作品，一般不受版权保护 | `references/land/land_ocean_ice_2048.jpg` | 工作台自然色地球示意，不进入轨道或热模型 | 2048×1024 等经纬度。贴到轨道几何帧上不是地固坐标 | 已登记，未用作验证 |
| REF-035 | CelesTrak GP，Landsat 8 | https://celestrak.org/NORAD/elements/gp.php?CATNR=39084&FORMAT=CSV | 公开 GP，遵循使用政策 | `references/orbit/gp-catnr-39084.csv` | 公开平均根数 | 单星单历元 | 已登记，未用于验证 |

## 每条引用

状态对全部条目相同：已登记，许可已记录，未用于校准或独立验证。缺的量记为缺失，不补造。除 REF-017 在议题 #59 里读过流程以外，REF-017 至 REF-026 的正文未通读。REF-017 的流程阅读没有摘录光学数或温度，也没有计算 SHA-256。REF-017 至 REF-026 的 scientific_status 写明为 unverified，并且不是已经科学验收的项目输入。

2026-11-27 增补 REF-032，供议题 #63 的第二切片选择可选帆板到本体导热的数量级。读过 Fernández-Soler、Torralbo、Pérez-Grande、Tubío Pardavila 与 Anzai，*Study of pyrolitic graphite sheet potential as thermal passive element in CubeSats*，*Advances in Space Research* 71 (2023) 4431–4442，DOI https://doi.org/10.1016/j.asr.2023.03.019 。许可是 CC BY-NC-ND 4.0，不允许再分发全文，所以不入库，不计算 SHA-256，也不写入 `EXTERNAL.tsv`。没有编造散列。第 3.3.1 节把展开帆板与本体之间的铝铰链每处写成 0.0021 W/K，文中用了三处。第 3.3.4 节把估计的导热索写成展开帆板 0.2 W/K、本体安装帆板 0.4 W/K，这是模型估计，不是对本方案的测量。这些数不写入求解器、默认方案或夹具。发表示例是偏陡的假定 what-if 0.04 W/K。scientific_status 是 unverified，不是已经科学验收的项目输入。不开始阶段 F，也不代替 SAT-REQ-007。

2026-11-27 增补 REF-029 至 REF-031，供议题 #63 的第一切片选择可选散热节点。REF-029 按 CC BY 4.0 入库，SHA-256 来自当天下载的出版者 PDF，不是估计值。读过该文表 6：散热器到结构写成 1.5 W/K，作者把它归到手册螺栓界面，不是本方案的测量。这个 1.5 不写入求解器。发表示例是假定圆整值 1 W/K。REF-030 与 REF-031 只登记公开出处。ECSS 版权不允许把全文放进本仓库，所以不入库，也不计算 SHA-256，也不写入 `EXTERNAL.tsv`。没有编造散列。这三条的 scientific_status 都是 unverified，都不是已经科学验收的项目输入。不开始阶段 F，也不代替 SAT-REQ-007。

### REF-001

- 发布机构：NIST。编辑 David B. Newell、Eite Tiesinga。2019 年 8 月，NIST Special Publication 330，2019 Edition。美国对 BIPM SI 手册第九版英文文本的版本。DOI：https://doi.org/10.6028/NIST.SP.330-2019 。下载地址：https://nvlpubs.nist.gov/nistpubs/SpecialPublications/NIST.SP.330-2019.pdf 。138 页。
- SHA-256：`57fadf9d4d086bd167634afc02ed9cb71278d16a676f36bc89f7148cbe64bf78`。格式 PDF。1 098 279 字节。NIST 免费发行该特种出版物。第 iv 页 BIPM 版权说明写明：BIPM 作品受版权保护，本 NIST 文本在取得 BIPM 许可后编写，需要权威文本时以 BIPM 法文原文为准。本仓库保存的是未经修改的 NIST PDF。
- 内容是 SI 基本单位和导出单位的定义，不是卫星状态量。内部计算仍应使用 SI。本文件没有给出从本项目假设参数到 SI 的换算表。
- 适用 2019-05-20 起的 SI 修订。它不规定坐标参考系或时间尺度。NIST SP 811（REF-002）仍是单位书写指南，但尚未按这次修订更新。
- 不作为校准集或独立验证集。
- 关联 SAT-REQ-001。第一切片的单位词和入口拒绝规则见 DATA_CONTRACT：单位词必须已经符合该表，入口不换算，例如不接受 km。这一选择没有把本文用作验证。本文仍不规定坐标或时间尺度。

### REF-002

- 发布机构：NIST。Ambler Thompson、Barry N. Taylor。NIST Special Publication 811，2008 Edition，2008 年 3 月，2008 年 11 月第二次印刷。DOI：https://doi.org/10.6028/NIST.SP.811e2008 。下载地址：https://nvlpubs.nist.gov/nistpubs/legacy/sp/nistspecialpublication811e2008.pdf 。说明页：https://www.nist.gov/pml/special-publication-811 。90 页。
- SHA-256：`788dd8f0bcb0ec06e40c300690266742532a7e760a93be57764b77ed0ef3482f`。格式 PDF。2 027 518 字节。美国政府作品。文件中没有单独的第三方版权页。
- 内容是 SI 的书写、单位符号和非 SI 单位的使用说明。本登记不从中摘出换算系数，也不把 2008 年的说明当成 2019 年之后的定义。
- NIST 说明页写明：本出版物尚未反映 2019-05-20 生效的 SI 修订。定义以 REF-001 为准。书写规则是否仍可沿用，留待评审。
- 不作为校准集或独立验证集。
- 关联 SAT-REQ-001、SAT-REQ-002。第一切片的拒绝规则是单位词必须与 DATA_CONTRACT 一致，入口不做换算。本登记仍不摘出换算系数。

### REF-003

- 发布机构：U.S. Naval Observatory。George H. Kaplan。Circular No. 179，2005-10-20。题名 *The IAU Resolutions on Astronomical Reference Systems, Time Scales, and Earth Rotation Models: Explanation and Implementation*。官方地址：https://aa.usno.navy.mil/downloads/Circular_179.pdf ，介绍页：https://aa.usno.navy.mil/publications/Circular_179 。118 页。勘误与更新：George H. Kaplan，2006 年 9 月，2 页，https://aa.usno.navy.mil/downloads/Circular_179_Errata.pdf 。arXiv:astro-ph/0602086 是另一份预印本，没有当作本条目的入库文件。
- 2026-11-26 直接连接 `aa.usno.navy.mil:443` 时 TLS 握手失败。入库字节来自 Wayback 对上述官方 URL 的原始内容捕获：Circular 为 https://web.archive.org/web/20261011221403id_/https://aa.usno.navy.mil/downloads/Circular_179.pdf （捕获时间 2026-10-11T22:14:03Z，1 647 125 字节）；勘误为 https://web.archive.org/web/20250301110022id_/https://aa.usno.navy.mil/downloads/Circular_179_Errata.pdf （捕获时间 2025-03-01T11:00:22Z，56 871 字节）。USNO 介绍页写的文件大小约为 1.6M 和 56k，与这两个字节数同量级。这不是 USNO 发布的密码学校验和。
- SHA-256：Circular `25c55dc02d2d839e1799529c938db9106501daf9abfca355979b44dc4ba13e38`；勘误 `ed2c249b6b450adbfc55d893f4d71d7da5ea28194c1b9971d3057802dbbd5b58`。格式 PDF。美国政府作品。
- 题名页说明它解释 IAU 关于参考系、时间尺度和地球自转模型的决议，包括 ICRS、TT/TDB/TCG/TCB、UT1、CIP/CIO。本登记不摘录公式，也不把 2005 年文本中的变换当成当前合同。勘误首页记录了两处页码勘误，并说明 2006 年 IAU 决议（P03 岁差、CIO/TIO 名称、TDB 定义）在编写时已被考虑到。
- 已知局限：它不是 IERS Conventions (2010)，也不替代此后的 IAU 决议、EOP 序列或闰秒表。实现级的时间转换见 REF-004，当前约定文本见 REF-006。
- 不作为校准集或独立验证集。
- 关联 SAT-REQ-001。第一切片不冻结地心或太阳系质心参考系，也不规定与 UTC、TT、TDB 的关系。切片内的时间是 LTAN 小时、从轨道正午量起的角度，以及以秒计的时长，见 DATA_CONTRACT。IAU 时间尺度与参考系仍待以后的切片，须由领域文献和负责人确认后才能写入。

### REF-004

- 发布机构：NASA JPL NAIF。内核按 NAIF 规则未修改再分发：https://naif.jpl.nasa.gov/naif/rules.html 。规则写明，NAIF 分发的 SPICE 内核在未修改时可再分发；若修改，必须更换原生产者署名和文件名。本目录中的内核和随附 `aareadme` 均未改。
- 文件、版本和 SHA-256：
  - `naif/naif0012.tls`，闰秒核，文件头版本 NAIF0012，最近一次闰秒记录为 2016-12-31。SHA-256 `678e32bdb5a744117a467cd9601cd6b373f0e9bc9bbde1371d5eee39600a039b`。5 257 字节。随附 `naif/lsk-aareadme.txt`，SHA-256 `08c828ec92a0ff465f4184a6cd97968cf32e8e1e4e8e7411eb96d795308fbf8f`。
  - `naif/gm_de440.tpc`，NAIF 2022-12-14 由 Boris Semenov 整理的 DE440 GM 文本核。SHA-256 `924ddf4fb9ead9fe8a1aa55780bcabde40b09d00065d58226e24b68d8092f140`。12 406 字节。文件写明单位为 km³/s²，并引用 Park 等，*The Astronomical Journal* 161:105，2021，https://doi.org/10.3847/1538-3881/abd414 。该论文没有入库。`BODY399_GM = 3.9860043550702266D+05`，单位仍是文件中的 km³/s²，未换算成 m³/s²。
  - `naif/pck00011.tpc`，Nat Bachman，2022-12-27。SHA-256 `3dff7b1dbeceaa01f25467767d3fa25816051c85d162d1edf04acb310ee28bb1`。131 226 字节。随附 `naif/pck-aareadme.txt`，SHA-256 `edc4fb94a9db7b295e21de9a542daf644db7b27dea83b135574374063d4099da`。文件给出 `BODY399_RADII = ( 6378.1366  6378.1366  6356.7519 )`。该赋值行没有重复写出单位；文件别处用 km 讨论天体半径。本登记不把它换算成米，也不把它当成已验收的地球半径。主来源在文件中指向 IAU 制图坐标与自转要素工作组报告，该期刊论文没有入库。文件警告：火星系统指向需要 SPICE N0067 或更新版本。
  - `naif/earth_assoc_itrf93.tf`，Nat Bachman，2007-04-02。SHA-256 `aab7bbc19b8a69bad11988ee1b4812a3963812a03a029c2776863e680719b336`。7 522 字节。随附 `naif/fk-planets-aareadme.txt`，SHA-256 `233f683a5bf68f3d833c2cfe7664a652db805fcd8e36a714e22c22a517feaccc`。
- 该 FK 把地球默认固连框架从 `IAU_EARTH` 指到 `ITRF93`，并写明 `IAU_EARTH` 不适合高精度工作。它不包含地球指向时间序列。高精度指向需要 NAIF 二进制地球 PCK；该二进制文件经常更新且未入库。ASCII EOP 快照是 REF-007。
- LSK 文件自己的说明写道，其 ET−TAI 周期项忽略短周期起伏，准确到约 0.000030 秒。这是文件中的陈述，不是本项目的测试结果。
- 不作为校准集或独立验证集。来源类别在将来使用时应标为 `official_spec`。第一切片不采用这些内核的数值。
- 关联 SAT-REQ-001、SAT-REQ-002。第一切片不采用 SPICE 的 km、km³/s² 或 TDB 秒作为方案输入。方案里的地球半径和引力参数仍是 assumed 的 SI 数，不是本内核的换算结果。将来入口是否转换这些内核，仍待决定。在那之前，这些内核不进入冻结方案的数值。

### REF-005

- 发布机构：NASA JPL NAIF。CSPICE 必读文档的 HTML 快照，2026-11-26 从下列地址原样保存：https://naif.jpl.nasa.gov/pub/naif/toolkit_docs/C/req/time.html ，https://naif.jpl.nasa.gov/pub/naif/toolkit_docs/C/req/frames.html 。页面标题分别为 “SPICE Time Subsystem” 和 “Reference Frames”。Time 页的修订记录可见 1997-07-22 和 1996-10-15 条目；没有把页面标题日期写成整个工具包的当前版本。
- SHA-256：`naif/time.html` `025bd684a9997feca2f51a54550a52898e1d7686d500fee0e7b0ff3c9ebc54a1`（122 505 字节）；`naif/frames.html` `c9a03998b4d1c652d7dba8154ae0c90a4c5bf9f4654ac8624c59a8687937df36`（203 675 字节）。页内相对链接指向没有一并保存的工具包页面。NAIF 规则将相关文档的出口与软件一并视为可公开取得；这两份是未修改的页面快照。
- 文档讨论 UTC、TAI、TDB、闰秒核和 SPICE 参考系。本登记不摘录其中的转换式，也不把 HTML 快照当成已冻结合同。
- 不作为校准集或独立验证集。
- 关联 SAT-REQ-001。姿态核（CK）和星历核（SPK）的必读页没有下载。

### REF-006

- 发布机构：IERS Conventions Centre。编辑 Gérard Petit（BIPM）、Brian Luzum（USNO）。IERS Technical Note No. 36，*IERS Conventions (2010)*，Verlag des Bundesamts für Kartographie und Geodäsie，Frankfurt am Main，2010。在线页：https://www.iers.org/TN36/ 。本次哈希所用 URL：https://www.iers.org/fileadmin/SharedDocs/Publikationen/EN/IERS/Publications/tn/TechnNote36/tn36.pdf 。179 页。工作更新见 https://iers-conventions.obspm.fr/conventions_versions.php ，那些更新页没有下载，也不等于 2010 正式版。
- SHA-256：`b0570ff245a6d76977dc56918c64130cc5bf68b679fa8fffb989137f2b833eea`。2 926 081 字节。格式 PDF。检索时间 2026-11-26T09:06:19Z。版权页为 Verlag des Bundesamts für Kartographie und Geodäsie，2010。全文没有入库。
- 这是参考系、时间尺度和地球指向模型的约定文本。本登记不摘录章节公式，也不把它标成已经评审通过的项目合同。
- 相对 REF-003，它是更后的正式约定；它仍不是“当前 IERS 工作更新”的同义词。软件收集的许可与 PDF 的版权不同，软件没有下载。
- 不作为校准集或独立验证集。
- 关联 SAT-REQ-001。第一切片的坐标与时间合同不采用本约定，也不在 2010 正式版与其后更新之间做选择。该选择仍待以后的切片。

### REF-007

- 发布机构：IERS Rapid Service/Prediction Centre，由 USNO 发行。产品说明：https://maia.usno.navy.mil/ser7/readme 。文件：https://maia.usno.navy.mil/ser7/finals2000A.all 。格式说明一并保存为 `references/usno/readme.finals2000A`，来源 https://maia.usno.navy.mil/ser7/readme.finals2000A 。
- 检索批次结束于 2026-11-26T09:06:19Z。同一时刻取得的 https://maia.usno.navy.mil/ser7/checksums.md5 将 `finals2000A.all` 的 MD5 列为 `3cf1304be75a27b5caba8bbd9b664747`。对本仓库字节计算的 MD5 与该行一致。该 MD5 是 USNO 当时发布的校验值；SHA-256 是本地计算的。`checksums.md5` 还包含没有下载的其他产品，因此没有入库。
- SHA-256：`usno/finals2000A.all` `9f01acb5a8b50465913ad423212d409f309e4a7b9401197a52fe258304417fb0`，3 779 176 字节，20 102 行；`usno/readme.finals2000A` `3efb2c610012360391aed5c057489ff74539b78494a66b7f9b342d1843db9254`，1 830 字节。美国政府作品。
- 按保存的格式说明，首行是 1973-01-02、MJD 41684.00。末行按同一列定义是 2028-01-15、MJD 61785.00。量包括 Bulletin A 的极移 x/y（角秒）、UT1−UTC（秒）、日长（毫秒，并非每行都有）以及相对 IAU 2000A 的 dX/dY（毫角秒）。I 与 P 标志区分 IERS 值与预报值。没有换算到 SI 弧度或内部时间尺度。
- USNO 说明该序列每周更新，并含约一年预报。本文件是当天快照。它不是卫星测量，不能单独证明轨道或姿态模型。高精度 SPICE 二进制地球 PCK 没有入库。
- 不作为校准集或独立验证集。将来若用于参考系转换，角色应事先定为环境输入，而不是用它既生成模型又充当独立验证。
- 关联 SAT-REQ-001、SAT-REQ-002。待决：预报段是否允许进入实验，以及与 REF-004 中 `ITRF93` 的配套关系。

### REF-008

- 发布机构：DoD Spacetrack。Felix R. Hoots、Ronald L. Roehrich，1980 年 12 月，*Models for Propagation of NORAD Element Sets*，Spacetrack Report No. 3。本次 PDF 是 T.S. Kelso 于 1988-12-31 整理的公开包装，下载地址 https://celestrak.org/NORAD/documentation/spacetrk.pdf 。CelesTrak 文档页给出的大小为 484 938 字节，与下载结果一致。91 页。
- SHA-256：`0ac48df7724b857c14431764a7baa0bf9aa64e570e3941b7244a15cdaea708bd`。484 938 字节。格式 PDF。封面页有 “APPROVED FOR PUBLIC RELEASE; DISTRIBUTION UNLIMITED”。
- 报告给出与 NORAD 平均根数配套的 SGP、SGP4、SDP4、SGP8、SDP8 传播模型，并附有当时的 FORTRAN 与测试用例。本项目没有编译或运行这些程序。报告自己强调：根数必须用生成它们的同类模型传播，不能直接当作密切开普勒根数送入另一个数值积分器。
- 适用域是地球轨道一般摄动根数。它不是高精度数值星历，也没有给出特定卫星的实测误差。2006 年 Vallado 等修订实现的 AIAA 论文没有入库，因为没有确认可再分发全文的许可。
- 不作为校准集或独立验证集。报告中的样例只能在将来单独设计复算时使用，不能事先称为已通过。
- 关联 SAT-REQ-003。待决：若第一阶段做轨道传播，是否采用与 REF-009 一类 GP 配套的 SGP4，而不是把 GP 输入进别的力模型。

### REF-009

- 数据路径：CelesTrak 对美国太空军 18th Space Defense Squadron / Space-Track 公开 GP 的查询接口。URL：https://celestrak.org/NORAD/elements/gp.php?CATNR=25544&FORMAT=CSV 。格式说明：https://celestrak.org/NORAD/documentation/gp-data-formats.php 。使用政策：https://celestrak.org/usage-policy.php （页上日期 2026-05-15，更新 2026-11-16）。政策要求只下载需要的数据，GP 更新周期内不要重复拉取。本次只请求了一个目录号，并保存未修改的 CSV 响应。
- HTTP `Date` 为 2026-11-26T09:06:18Z。SHA-256：`9d7ff8d22563b61423afc52939e71d480b4af3e50a998620a1b0dc3cea6e13d5`。377 字节。CSV 列名是 OMM 关键字。唯一数据行的身份字段为：`OBJECT_NAME=ISS (ZARYA)`，`OBJECT_ID=1998-067A`，`NORAD_CAT_ID=25544`，`EPOCH=2026-11-25T21:53:31.475904`。
- 文件内没有许可字段，也没有单位或参考系字段。CelesTrak 格式说明写明，CSV 省略了若干被视作常数的必填 OMM 字段，其中包括 `CENTER_NAME=EARTH`、`REF_FRAME=TEME`、`TIME_SYSTEM=UTC`、`MEAN_ELEMENT_THEORY=SGP4`。这些默认值不在本 CSV 里。单位解释属于 REF-011，本条目不预先写入换算。
- 这是一个历元上的公开平均根数，不是独立测量，也不是数值星历。它会在上游下一次 GP 更新后过时。不能用这一行同时充当模型输入和验证真值。
- 不作为校准集或独立验证集。
- 关联 SAT-REQ-002、SAT-REQ-003、REF-008、REF-011。待决：是否只把此类快照用于格式和回归夹具，验证轨道另找独立来源。

### REF-010

- 发布机构：CCSDS。*Time Code Formats*，Recommended Standard CCSDS 301.0-B-4，Blue Book，2010 年 11 月。稳定地址：https://ccsds.org/Pubs/301x0b4e1.pdf 。43 页。2026-11-26 对 `301x0b4.pdf` 和 `301x0b5.pdf` 的请求返回 404，因此哈希对应的是当时可取得的 `301x0b4e1.pdf`。
- SHA-256：`d431183dbe57548dd4384d0e0cc4e8cbd9b14317972355d3012d14e72ab897f5`。218 354 字节。检索时间 2026-11-26T09:06:19Z。全文未入库。
- CCSDS 蓝皮书页面 https://ccsds.org/publications/bluebooks/ 上的 Reproduction Permission Statement 原文是：合理复用 CCSDS 出版物中的材料一般可以，但须署名；需要正式许可声明的机构可向 secretariat@mailman.ccsds.org 申请书面转载许可。该声明不是把全文再分发进本仓库的明确许可。网站页脚同时标有版权保留。
- 标准规定空间数据交换用的时间码，不规定稳定度或某一任务的计时精度。本登记不摘录码结构。
- 不作为校准集或独立验证集。
- 关联 SAT-REQ-001、SAT-REQ-002。第一切片没有历元，也不使用这里的时间码。内部时间记录用哪一种码，以及它与 REF-003、REF-004 的尺度如何对应，仍待以后的切片。

### REF-011

- 发布机构：CCSDS。*Orbit Data Messages*，CCSDS 502.0-B-3，Blue Book，2023 年 4 月，编辑性修改 1 为 2023 年 5 月。稳定地址：https://ccsds.org/Pubs/502x0b3e1.pdf 。221 页。文件控制页写明 EC 1 修正的是交叉引用和版式。2026-11-26，`https://ccsds.org/Pubs/502x0b3e2.pdf` 返回 404。另有一个非常规上传路径上的 EC 2 文本，没有当作本条的哈希对象。
- SHA-256：`97d1687b4a461ffdf965b9b65923820cc6aa9d1d1c4d4df77a598a53d4a49d81`。2 346 017 字节。检索时间 2026-11-26T09:06:19Z。许可同 REF-010。全文未入库。
- 标准定义 OPM、OMM、OEM 和 OCM，用于机构之间交换轨道数据。它是格式合同，不是力模型。REF-009 的列名与 OMM 关键字一致，但本条目不把标准中的单位表抄入仓库。
- 不作为校准集或独立验证集。
- 关联 SAT-REQ-002、SAT-REQ-004。第一切片的内部坐标是 DATA_CONTRACT 里的本体坐标，不是电文参考系。将来轨道产品采用哪一种电文，以及电文中的参考系名称如何映射到该本体坐标，仍待决定。

### REF-012

- 发布机构：CCSDS。*Attitude Data Messages*，CCSDS 504.0-B-2，Blue Book，2024 年 1 月。稳定地址：https://ccsds.org/Pubs/504x0b2.pdf 。126 页。
- SHA-256：`0869187cb326dbf009e6f17a1fd6e920b7b4a4f8f6446706b314e2d9a6121214`。1 179 220 字节。检索时间 2026-11-26T09:06:19Z。许可同 REF-010。全文未入库。
- 标准定义 APM、AEM 和 ACM。它规定姿态交换字段，不规定本项目的动力学或控制器。表示法的公开 NASA 讲稿是 REF-015，二者没有在本次登记中对齐。
- 不作为校准集或独立验证集。
- 关联 SAT-REQ-002、SAT-REQ-003。待决：姿态状态用四元数、方向余弦还是其他参数，以及轨道系姿态是否必须同时携带轨道电文。

### REF-013

- 发布机构：NOAA Space Weather Prediction Center。URL：https://services.swpc.noaa.gov/json/solar-cycle/observed-solar-cycle-indices.json 。产品页：https://www.swpc.noaa.gov/products/solar-cycle-progression 。检索批次结束于 2026-11-26T09:06:19Z。
- SHA-256：`80420cb26de225fa7215a4650f3f3545994466a6620af5a5d390f932b11f9ff9`。512 601 字节。JSON 数组，3 334 个对象。文件内没有许可字段。按美国政府公开数据保存未修改快照。
- 观察到的字段为 `time-tag`、`ssn`、`smoothed_ssn`、`observed_swpc_ssn`、`smoothed_swpc_ssn`、`f10.7`、`smoothed_f10.7`。`time-tag` 从 `1749-01` 到 `2026-10`。`ssn` 没有出现 `-1.0`。`f10.7` 在 `2004-10` 之前为 `-1.0`，自 `2004-10` 的 137.56 至 `2026-10` 的 108.47 为数值；3 334 条中 3 069 条 `f10.7` 为 `-1.0`。`-1.0` 在文件中充当缺测哨兵。这不是“10.7 cm 流量自 2004 年才开始测量”的结论。JSON 没有写出单位，本登记不做 sfu 或其他换算。
- 月值太阳活动指数可用于将来的阻力或太阳阵环境输入设计。它不是卫星遥测，也不能单独验证电源或轨道模型。上游会更新，本文件是快照。
- 不作为校准集或独立验证集。
- 关联 SAT-REQ-002。待决：单位、缺测哨兵的拒绝规则，以及它与 REF-014 的时间对齐。

### REF-014

- 发布机构：GFZ Helmholtz Centre for Geosciences，Niemegk 地磁台。文件 URL：https://kp.gfz.de/app/files/Kp_ap_since_1932.txt 。数据出版物：Matzka、Bronkalla、Tornow、Elger、Stolle，2021，*Geomagnetic Kp index*，V. 1.0，GFZ Data Services，https://doi.org/10.5880/Kp.0001 。文件要求引用的说明论文：Matzka 等，2021，*Space Weather*，https://doi.org/10.1029/2020SW002641 。论文 PDF 没有下载，也没有阅读。
- 文件头写明 `LICENSE: CC BY 4.0`。SHA-256：`002039b5472952e897d799849fa640b9850b0e87ac2252f11de9e2825b3d3ea9`。16 640 202 字节。277 334 行。检索批次结束于 2026-11-26T09:06:19Z。保存的是未修改全文，以便哈希可以离线复核。GFZ 会继续追加，此文件是当天快照，不应被后来的下载覆盖。
- 文件头定义：Kp 无量纲；ap 与 Ap 无量纲，可乘以 2 nT 得到地磁纬度 50° 处的平均扰动，该换算是文件中的陈述，本项目没有使用。时间是 UT。缺测为 Kp `-1.000`、ap `-1`。`D=1` 为确定值，`D=0` 为初步值。数据行 277 304 条，其中确定值 277 104 条、初步值 200 条。末行是 `2026 11 25 21.0`，Kp 0.667，ap 3，`D=0`。
- 这是地磁活动指数，不是卫星磁场测量或热试验。可用于将来的阻力或空间环境输入，不能充当电源、热或姿态的验证真值。
- 不作为校准集或独立验证集。
- 关联 SAT-REQ-002。待决：初步值是否可进入实验，以及与 REF-013 的采样是否允许插值。

### REF-015

- 发布机构：NASA Goddard Space Flight Center。F. Landis Markley，Guidance, Navigation, and Control Systems Engineering Branch，Code 571。*Spacecraft Attitude Representations*。NTRS 19990110711，https://ntrs.nasa.gov/citations/19990110711 。下载地址：https://ntrs.nasa.gov/api/citations/19990110711/downloads/19990110711.pdf 。NTRS 记录写明 “Work of the US Gov. Public Use Permitted.”，会议信息为 1999 年 10 月 27 日 Aalborg 报告。19 页。
- SHA-256：`bed18ab8678b177d9ddf463194f883994ef6f59f44c2a0f543f7ca7da7495385`。455 172 字节。格式 PDF。该 PDF 没有可用的文本层；身份是从首页标题和作者单位核对的，不是从全文检索核对的。正文未通读。
- 首页之外的公式、符号约定和参考系没有摘录，因此本条目不指定四元数分量顺序、主动或被动旋转，也不指定本体与惯性系。这些都必须在合同中单独写明。
- 这是表示法讲稿，不是飞轮、磁力矩器或具体卫星的测量。
- 不作为校准集或独立验证集。
- 关联 SAT-REQ-001、SAT-REQ-003、REF-012。待决：姿态状态的参数化、单位和参考系。

### REF-016

- 发布机构：NASA。*State-of-the-Art Small Spacecraft Technology*，NTRS 20250000142，https://ntrs.nasa.gov/citations/20250000142 。本次没有下载整本报告。哈希对应 NASA 网站上的三章，检索时间 2026-11-26T09:06:19Z：
  - 电源，https://www.nasa.gov/wp-content/uploads/2025/02/3-soa-power-2024.pdf ，31 页，1 980 145 字节，SHA-256 `166efeac64ec884151425a73c29974b4f1db9e4b29e6ac6a84aec886b0c00088`。
  - 热控，https://www.nasa.gov/wp-content/uploads/2025/02/7-soa-thermal-2024.pdf ，24 页，1 322 524 字节，SHA-256 `6fb6e34bb1b64a75e62e27f79fb4fa3f0aa69168943c1f87b4943ebab51f543b`。
  - GNC，https://www.nasa.gov/wp-content/uploads/2025/02/5-soa-gnc-2024.pdf ，32 页，773 239 字节，SHA-256 `70c242e02239dfef4b45cf8271ffd0f773ef67705fc85faf1691ff822649ef49`。
- 三份 PDF 都没有入库。电源章有一张 Ragone 图，图注写明转载自 Aravindan 等并注明 Copyright (2014) American Chemical Society。因此不能把该 PDF 当作纯粹可再分发的政府全文保存。热控章和 GNC 章属于同一综述，一并只保留哈希。
- NTRS 摘要写明这是截至 2024-09-30 的小卫星公开技术综述，不是原始来源，也不覆盖非公开资料。GNC 章写明所列性能来自厂商或公开资料，NASA 主题专家没有独立核实。本登记不采纳其中的功率、温度或指向数字作为模型参数。
- 综述讨论光伏、电池、热控硬件和 ADCS 部件的公开范围。它不提供本项目的集总热容、功率端口符号或能量守恒基准。
- 不作为校准集或独立验证集。厂商数字尤其不能当作 `measured` 或独立验证。
- 关联 SAT-REQ-003。待决：第一阶段物理模型仍须另选可审计的方程和数据；本条目只标记电源、热和 GNC 的公开技术范围。

### REF-017

- 作者：Tsuyoshi Totani、Ryota Inoue、Hiroto Ogawa、Tilok Kumar Das、Masashi Wakita、Harunori Nagata。题名 *New Procedure for Thermal Design of Micro- and Nano-satellites Pointing to Earth*。*Transactions of the Japan Society for Aeronautical and Space Sciences, Aerospace Technology Japan*，Vol. 12, No. ists29, pp. Pf_11–Pf_20，2014。DOI：https://doi.org/10.2322/tastj.12.Pf_11 。文章页：https://www.jstage.jst.go.jp/article/tastj/12/ists29/12_Pf_11/_article 。PDF：https://www.jstage.jst.go.jp/article/tastj/12/ists29/12_Pf_11/_pdf 。10 页。
- 2026-11-27 文章页写明 “JOURNAL FREE ACCESS”。PDF 首页版权行是 “Copyright© 2014 by the Japan Society for Aeronautical and Space Sciences and ISTS. All rights reserved.” 免费阅读不是再分发许可。全文没有入库。没有计算 SHA-256，也没有编造哈希。
- 这是对地指向微纳卫星热设计流程的期刊论文，用作早期权衡参考。本登记不摘录公式、光学性质或温度范围，也不把文中的卫星尺寸写成方案输入。
- scientific_status：unverified。不是已经科学验收的项目输入。不作为校准集或独立验证集。2026-11-27 为议题 #59 读了流程：文中的两节点是内结构与外结构，由视角系数耦合。本切片的两个节点是帆板与本体，节点之间不交换热量。没有摘录光学数或温度，没有计算 SHA-256。
- 不写入求解器、夹具或方案。不改验收门槛，也不开始阶段 F / SAT-REQ-007。

### REF-018

- 作者：Peter Wallace、Aby Kalapura、Sung In Kim。题名 *Thermal Modelling and Analysis of a Cube Satellite, EIRSAT-1: Steady Analysis*。2018 AIAA SPACE and Astronautics Forum and Exposition，AIAA 2018-5285。DOI：https://doi.org/10.2514/6.2018-5285 。Queen's University Belfast 机构库 PDF：https://pureadmin.qub.ac.uk/ws/portalfiles/portal/157779664/AIAA_2018_5285.pdf 。
- 2026-11-27 该 PDF 可以下载。封面写明 Copyright 2018 AIAA，并写明机构库版本是按出版者政策提供访问，版权仍由作者和/或其他版权人保留。这不是把全文再分发进本仓库的许可。全文没有入库。没有计算 SHA-256，也没有编造哈希。
- 这是 CubeSat 稳态热分析的会议论文，用作早期权衡参考。本登记不摘录温度或功耗数字。
- scientific_status：unverified。不是已经科学验收的项目输入。不作为校准集或独立验证集。正文未通读。
- 不写入求解器、夹具或方案。不改验收门槛，也不开始阶段 F / SAT-REQ-007。

### REF-019

- 文章页署名：Peng Li、Xiaolin Li、Jiateng Zhang、Ruidong Xu、Jianguo Guo。中文引文格式写李朋、李晓林、张家腾等。中文题名《一种立方星模块化电源系统的设计与在轨试验》，英文题名 *Design and on-orbit testing of a CubeSat modular electric power system*。*实验技术与管理*，2024，41(9): 22–27。出版者：清华大学出版社。DOI：https://doi.org/10.16791/j.cnki.sjg.2024.09.004 。文章页：https://www.sciopen.com/article/10.16791/j.cnki.sjg.2024.09.004 ，写明收稿日期 2024-04-29、发布日期 2024-09-20。PDF：https://www.sciopen.com/local/article_pdf/10.16791/j.cnki.sjg.2024.09.004.pdf ，6 页。
- 文章页版权行是 “© 2024 Experimental Technology and Management. All rights reserved.” 页面没有知识共享许可，也没有把全文再分发进第三方仓库的授权。全文没有入库。没有计算 SHA-256，也没有编造哈希。
- 这是立方星模块化电源设计与在轨试验的期刊论文，用作早期权衡参考。本登记不摘录功率、电压或在轨结论，也不把文中的卫星写成验证对象。
- scientific_status：unverified。不是已经科学验收的项目输入。不作为校准集或独立验证集。正文未通读。
- 不写入求解器、夹具或方案。不改验收门槛，也不开始阶段 F / SAT-REQ-007。

### REF-020

- #556 已核对第 2 页表 1 的发射包络与轨道，并复算原件哈希。用途与适用范围见 [3U 输入证据卡](evidence/3u-sso.md)。

- 作者：Yuji Sakamoto、Masaki Aoi、Sho Suzuki、Takumi Haga、Shumpei Hosokawa、Yuma Abe、Yuya Tasaki、Tsuyoshi Totani、Sou Nakamura、Masaharu Uchiumi、Shinya Fujita。题名 *System Analysis and Pre-Flight Evaluation of Deployable Solar Panels for 3U CubeSat HOKUSHIN-1*。arXiv:2601.12851v1，2026-01-19 提交。摘要页注明会议为 ISTS 34th，2023-06-03 至 2023-06-09。8 页。摘要页：https://arxiv.org/abs/2601.12851 。下载：https://arxiv.org/pdf/2601.12851 。
- 2026-11-27 摘要页的许可图标指向 https://creativecommons.org/licenses/by/4.0/ 。当时记录只有 v1。入库文件是该 PDF URL 的未修改字节。
- SHA-256：`b125af9432c74e2fc96487626d31d9b05c54268cd67bd592f2851c0d27e2c406`。路径 `references/trade/arxiv-2601.12851.pdf`。格式 PDF。724 800 字节。检索时间 2026-11-27T03:33:16Z。
- 这是 3U 可展开太阳电池阵的预印本，用作早期权衡参考。本登记不摘录结构、热或振动试验数字。
- scientific_status：unverified。不是已经科学验收的项目输入。不作为校准集或独立验证集。正文未通读。
- 不写入求解器、夹具或方案。不改验收门槛，也不开始阶段 F / SAT-REQ-007。

### REF-021

- #556 已核对第 1–2 页的模块尺度与帆板构型，并复算原件哈希。用途与适用范围见 [3U 输入证据卡](evidence/3u-sso.md)。

- 作者：Nicholas J. Sorensen、Erik F. Halliwell。题名 *Open-Source CubeSat Solar Panels: Design, Assembly, Testing, and On-Orbit Demonstration*。arXiv:2407.19356v1，2024-07-28 提交。PDF 首页有 SmallSat 编号 SSC24-WP2-33。摘要页注明 2024 SmallSat Conference，Logan, Utah。9 页。摘要页：https://arxiv.org/abs/2407.19356 。下载：https://arxiv.org/pdf/2407.19356 。
- 2026-11-27 摘要页的许可图标指向 https://creativecommons.org/licenses/by/4.0/ 。arXiv HTML 页同时写明 “License: CC BY 4.0”。当时记录只有 v1。入库文件是该 PDF URL 的未修改字节。文中提到设计文件以 Apache 2.0 另存；那些设计文件没有在本批下载，也不代替本文的许可。
- SHA-256：`d65a6892cf7410ada27050461604d353aa88284da5ea4129933a3f63b5bace52`。路径 `references/trade/arxiv-2407.19356.pdf`。格式 PDF。6 449 233 字节。检索时间 2026-11-27T03:33:16Z。
- 这是开源立方星太阳电池板的预印本，用作早期权衡参考。本登记不摘录电池片数量、功率或在轨数字。
- scientific_status：unverified。不是已经科学验收的项目输入。不作为校准集或独立验证集。正文未通读。
- 不写入求解器、夹具或方案。不改验收门槛，也不开始阶段 F / SAT-REQ-007。

### REF-022

- 作者：Célio Costa Vaz、Bruno Nunes Vaz、Jaqueline Nunes Vaz。题名 *Thermal Design of Photovoltaic Solar Panels for Space Applications*。Proceedings of COBEM 2009，20th International Congress of Mechanical Engineering，2009-11-15 至 2009-11-20，Gramado。8 页。URL：https://www.abcm.org.br/anais/cobem/2009/pdf/COB09-2602.pdf 。没有找到 DOI。
- 2026-11-27 该 PDF 可以下载。每页页眉为 “Copyright © 2009 by ABCM”。没有开放许可。全文没有入库。没有计算 SHA-256，也没有编造哈希。
- 这是空间太阳电池板热设计的会议论文，用作早期权衡参考。本登记不摘录吸收率、发射率或温度。
- scientific_status：unverified。不是已经科学验收的项目输入。不作为校准集或独立验证集。正文未通读。
- 不写入求解器、夹具或方案。不改验收门槛，也不开始阶段 F / SAT-REQ-007。

### REF-023

- 作者：Karen Cunningham、John Carr、Brandon Lewis，NASA Marshall Space Flight Center。题名 *MSFC Electrical Power Systems for Cubesats*。讲稿，2018-11-09，CubeSat Workshop with Auburn University，Huntsville。NTRS 20180007969。引用页：https://ntrs.nasa.gov/citations/20180007969 。下载：https://ntrs.nasa.gov/api/citations/20180007969/downloads/20180007969.pdf 。78 页。PDF 元数据题名为 *Spacecraft Electrical Power Systems*，首页标题是 *MSFC Electrical Power Systems for Cubesats*。
- 2026-11-27 从上述官方下载地址取得未修改 PDF。NTRS API 的字段为：`distribution` = PUBLIC，`copyright.determinationType` = GOV_PUBLIC_USE_PERMITTED，`copyright.containsThirdPartyMaterial` = false，出口管制标记为 NO。这些字段是把该讲稿入库的依据。全文入库。PDF 文本层没有另写 “all rights reserved”。
- SHA-256：`0d788235ec8fb844e1d477b292b4c3c5943adc777c095802479b09ba81c47079`。路径 `references/trade/ntrs-20180007969.pdf`。格式 PDF。6 872 618 字节。检索时间 2026-11-27T03:33:16Z。
- 这是立方星电源分系统的讲稿，用作早期权衡参考。本登记不摘录功率、降额或电池数字，也不把讲稿中的定义写成方案合同。
- scientific_status：unverified。不是已经科学验收的项目输入。不作为校准集或独立验证集。阵列尺寸估算那几页已读，见下条；其余正文未通读。
- 2026-11-27 读过已入库 PDF 里阵列尺寸估算那几页（讲稿日期 2018-11-09，约第 39–42 页），只当作损耗栈的流程说明。那几页先写太阳常数、电池效率、温度系数、寿命末期、装填和入射角，然后有一组 “MPPT efficiency, line loss, diode etc.”，再往后是 growth margin 与 designers margin。另有一页把 “Battery recharge efficiency, line loss, etc.” 写在蓄电池再充电侧。全文其余页仍未通读。没有把这些百分数抄进求解器、方案或夹具，也没有另造 SHA-256。议题 #61 的第一切片只取阵列送到电源的线损分数，默认 0；不取那一组，不取入射角，不取寿命末期，不取设计裕度，也不改已经存在的充放电效率。第二切片只取入射角这一项的位置：假定单参数修正写在寿命末期、线损那一组和设计裕度之前。仍不抄讲义百分数，不把约 0.05 或 0.1 的常见系数写成输入，不取寿命末期，不取设计裕度。公式不是讲义给出的。第三切片只取寿命末期这一项的位置：假定退化分数写在入射角之后、线损那一组和设计裕度之前。仍不抄讲义百分数，不把算例里的剩余 93% 或少掉的 7% 写成求解器、方案或夹具里的数，不取设计裕度。有效效率公式不是讲义给出的。第四切片只取设计裕度这一项的位置：假定分数写在线损那一组之后。讲义同一页先把 growth margin 写成 20%，加在所需平均功率上，再把 designers margin 写成 10%，加在算出来的阵列面积上。仍不抄这两个百分数，不把 0.10 或 0.20 写成求解器、方案或夹具里的数。本切片的公式是规划降额：已经算出的电功率再乘 (1 − 分数)，不写回热残差，也不是把面积或负载改成另一项。公式不是讲义给出的。
- 不写入求解器、夹具或方案。不改验收门槛，也不开始阶段 F / SAT-REQ-007。

### REF-024

- 期刊论文：Alejandro M. Gomez-San-Juan、Javier Cubas、Santiago Pindado。题名 *On the Thermo-Electrical Modeling of Small Satellite's Solar Panels*。*IEEE Transactions on Aerospace and Electronic Systems*，Vol. 57, No. 3，2021 年 6 月，pp. 1672–1684。DOI：https://doi.org/10.1109/TAES.2020.3048797 。2026-11-27 的 Crossref 记录没有开放许可。期刊排版稿没有下载。
- 公开副本 URL：https://ttu-ir.tdl.org/server/api/core/bitstreams/f955c3d4-7fb9-482e-a2cb-d38836005165/content 。2026-11-27，`docs/references/fetch-and-verify.sh` 使用的标识得到 CloudFront 403；浏览器标识得到 PDF。文件名是 `ICES-2020-257.pdf`，12 页。首页题名是 *On the thermo-electric modelling of smallsats*，版权行是 “Copyright © 2020 Universidad Politécnica de Madrid”。全文没有知识共享许可。它是相关会议稿，不是 IEEE 期刊排版稿。两份全文都没有入库。没有计算 SHA-256，也没有编造哈希。TTU 接口另有 MD5，没有写入本清单。
- 这是小卫星太阳电池板热电模型的文献，用作早期权衡参考。本登记不摘录效率、电压或温度差。
- 2026-11-27 读过上述 ICES 会议稿正文，只把它当作流程边界：只随温度变化的线性效率，对应电池板被保持在最优电压；DET 还依赖蓄电池电压，需要厂家 I-V 模型。IEEE 期刊排版稿仍未下载。没有把文中的电压、温差或效率数字抄进方案、夹具或求解器。没有计算 SHA-256，也没有编造哈希。
- scientific_status：unverified。不是已经科学验收的项目输入。不作为校准集或独立验证集。
- 议题 #60 的可选效率温度系数使用这一边界：默认关闭，非零时只做一次电修正，不建 I-V，不建 DET，不把修正写回热残差。不改验收门槛，也不开始阶段 F / SAT-REQ-007。

### REF-025

- 作者：C. Dalibot、S. Tustain，RAL Space。题名 *The Preliminary Thermal Design for the SPEQTRE CubeSat*。ICES-2020-167。URL：https://ttu-ir.tdl.org/server/api/core/bitstreams/6b3a5d50-0483-427d-afad-63e1433bc0c9/content 。10 页。
- 2026-11-27，目录登记所用标识得到 CloudFront 403；浏览器标识得到 PDF。版权行是 “Copyright © 2020 UKRI STFC RAL Space”。全文没有开放许可。全文没有入库。没有计算 SHA-256，也没有编造哈希。TTU 接口另有 MD5，没有写入本清单。
- 这是 SPEQTRE 立方星初步热设计的会议稿，用作早期权衡参考。本登记不摘录温度、功率或轨道地方时。
- scientific_status：unverified。不是已经科学验收的项目输入。不作为校准集或独立验证集。正文未通读。
- 不写入求解器、夹具或方案。不改验收门槛，也不开始阶段 F / SAT-REQ-007。

### REF-026

- 作者：Hongzhou Huang、Changgen Bu。题名 *Thermal Design and Experimental Validation of a Lightweight Microsatellite*。*Aerospace* 2025, 12(1), 52。出版日期 2025-01-14。DOI：https://doi.org/10.3390/aerospace12010052 。Crossref 许可 URL：https://creativecommons.org/licenses/by/4.0/ 。
- 2026-11-27，https://www.mdpi.com/2226-4310/12/1/52 与 https://www.mdpi.com/2226-4310/12/1/52/pdf 返回 403。入库字节来自出版者附件地址 https://mdpi-res.com/d_attachment/aerospace/aerospace-12-00052/article_deploy/aerospace-12-00052.pdf?version=1736858368 。PDF 首页写明 Copyright © 2025 by the authors，Licensee MDPI, Basel, Switzerland，并按 Creative Commons Attribution (CC BY) 许可发行，链接为 https://creativecommons.org/licenses/by/4.0/ 。14 页。未修改。
- SHA-256：`79966a66ac8644620f470da94be7be000f19859840c35c8ef4c8a69b6b92403b`。路径 `references/trade/mdpi-aerospace-12-00052.pdf`。格式 PDF。6 377 564 字节。检索时间 2026-11-27T03:33:16Z。
- 这是轻量微卫星热设计与热平衡试验的开放获取论文，用作早期权衡参考。本登记不摘录温度差、材料或功率，也不把文中试验写成已经复核的验证。
- scientific_status：unverified。不是已经科学验收的项目输入。不作为校准集或独立验证集。正文未通读。
- 不写入求解器、夹具或方案。不改验收门槛，也不开始阶段 F / SAT-REQ-007。

### REF-029

- 作者：Shanmugasundaram Selvadurai、Amal Chandran、David Valentini、Bret Lamphrecht。题名 *Thermal Design, Analysis and Test of a 6U CubeSat with a Cryocooled Infrared Spectrometer*。PDF 信息页的作者拼写是 Lamphrecht。*Applied Sciences* 2022, 12, 2858。DOI：https://doi.org/10.3390/app12062858 。许可：Creative Commons Attribution (CC BY) 4.0，https://creativecommons.org/licenses/by/4.0/ 。
- 2026-11-27，https://www.mdpi.com/2076-3417/12/6/2858/pdf 返回 403。入库字节来自出版者附件地址 https://mdpi-res.com/d_attachment/applsci/applsci-12-02858/article_deploy/applsci-12-02858.pdf 。PDF 信息写明作者为上述四人，并含 https://creativecommons.org/ 链接。10 页。未修改。
- SHA-256：`dc8c473c22461cf99a36286e757c61c86bf8b9eceec0ac3abde6a1aacb8ef102`。路径 `references/trade/mdpi-applsci-12-02858.pdf`。格式 PDF。9 214 410 字节。检索时间 2026-11-27T13:45:31Z。
- 读过表 6 的接触导热。散热器到结构一栏是 1.5 W/K。作者写明这些值来自航天器热控手册的螺栓界面，不是对本方案的测量。求解器不抄入 1.5。发表示例是假定圆整值 1 W/K。1.5 W/K 在方案 A 上已经让本体节点两端都移动超过 10 K，所以 1 不是为了跨过 1 K 门槛而故意加大的陡峭假设。
- scientific_status：unverified。不是已经科学验收的项目输入。不作为校准集或独立验证集。不是热真空验收，也不是飞行预测。
- 不改验收门槛，也不开始阶段 F / SAT-REQ-007。

### REF-030

- 标准：ECSS-E-ST-31C，*Thermal control*，2008-11-15。公开页：https://ecss.nl/standard/ecss-e-st-31c-thermal-control/ 。公开 PDF 曾于 2026-11-27 读过条文位置：热数学模型是集总热容节点，由辐射、导热和对流导体连接。
- ECSS 版权不允许把全文放进本仓库。全文没有入库。没有计算 SHA-256，也没有编造哈希，也没有写入 `EXTERNAL.tsv`。
- 只用来确认集总节点是公开标准里的写法。不把标准里的网络规模、材料或试验门槛写入求解器。
- scientific_status：unverified。不是已经科学验收的项目输入。不作为校准集或独立验证集。
- 不改验收门槛，也不开始阶段 F / SAT-REQ-007。

### REF-033

- 数据集：Natural Earth 1:110m Land。主要作者 Nathaniel Vaughn Kelso、Tom Patterson 等。项目条款：https://www.naturalearthdata.com/about/terms-of-use/ 。条款写明 Natural Earth 的矢量与栅格地图数据属于公有领域，使用、修改和再分发不需要许可。本仓库保存的是未修改的 GeoJSON。
- 2026-11-28 从 natural-earth-vector 标签 v5.1.2 下载：https://raw.githubusercontent.com/nvkelso/natural-earth-vector/v5.1.2/geojson/ne_110m_land.geojson 。入库文件 `references/land/ne_110m_land.geojson`。SHA-256：`9e0729ee253ca7d7a5c4ae9395fb1902264c5377c52e224d13dd85010e2835d9`。138 160 字节。这个散列是本地下载字节算出来的，不是上游发布的校验和。
- 工作台曾用 `workbench/tools/rasterize-land-mask.py` 把它栅格成 1024×512 的示意掩膜，放在 `workbench/public/earth/land-ocean-mask.png`。红通道是陆地，绿通道是岸线。这份掩膜还在，但成像过境不再用它填色。当前贴图是 REF-034。
- 不作为校准集或独立验证集。不改验收门槛，也不开始阶段 F / SAT-REQ-007。

### REF-034

- 数据集：NASA Visible Earth，Blue Marble，陆地、浅水与晕渲地形。Reto Stöckli 作地表与浅水，Robert Simmon 作海洋配色与合成。NASA Goddard Space Flight Center。照片编号 G57730。公开页：https://visibleearth.nasa.gov/images/57752/blue-marble-land-surface-shallow-water-and-shaded-topography 。
- 许可：美国政府作品。NASA 影像一般不受版权保护。不使用 NASA 标识，也不使用谷歌地球或谷歌地图的影像、SDK 或商标。
- 2026-11-28 入库 2048×1024 JPEG `references/land/land_ocean_ice_2048.jpg`。SHA-256：`d4dc80a6ef571939d0abe04a9bed3d3d1e6cd63e59514be1c5e43a6b069e6f1e`。266 599 字节。这个散列是本地文件算出来的，不是上游发布的校验和。工作台副本是同一份字节，路径 `workbench/public/earth/land-ocean-ice-2048.jpg`。
- 直接的 eoimages 主机当时没有连上。字节取自维基共享资源上的同名文件：https://upload.wikimedia.org/wikipedia/commons/c/cd/Land_ocean_ice_2048.jpg 。该页还带有许可迁移留下的 CC BY-SA 3.0 标签。本仓库依据 NASA 对这幅政府作品的公开地位，并署名 NASA GSFC、Stöckli 与 Simmon。
- 贴在成像过境的轨道几何帧上，只为了在远景里看出自然色的海陆。帧 F 不是地固坐标，没有历元。界面不编造地名。明暗只按 `imaging-access.json` 已发表的 `sun_direction_f`。这不是温度，不是地球红外，也不是方案级温度包络。标 simulated，科学状态 unverified。不是测量影像，也不是验证参考。
- 不作为校准集或独立验证集。不改验收门槛，也不开始阶段 F / SAT-REQ-007。

### REF-032

- 作者：Alejandro Fernández-Soler、Ignacio Torralbo、Isabel Pérez-Grande、Ricardo Tubío Pardavila、Taka Anzai。题名 *Study of pyrolitic graphite sheet potential as thermal passive element in CubeSats*。*Advances in Space Research* 71 (2023) 4431–4442。DOI：https://doi.org/10.1016/j.asr.2023.03.019 。许可：Creative Commons Attribution-NonCommercial-NoDerivatives (CC BY-NC-ND) 4.0。
- 2026-11-27 读过第 3.3.1 节和第 3.3.4 节的导热数量级。展开帆板与本体之间的铝铰链每处是 0.0021 W/K，文中按三处并列。估计的导热索是展开帆板 0.2 W/K、本体安装帆板 0.4 W/K。这些是该文模型里的数，不是对本方案的测量。求解器不抄入 0.0021、0.0063、0.2 或 0.4。发表示例是偏陡的假定 what-if 0.04 W/K。0.0063 W/K 在方案 A 上四端都不到 1 K。0.2 W/K 在方案 A 上已经超过 5 K，所以 0.04 不是把示例抬到这条导热索。
- CC BY-NC-ND 4.0 不允许再分发全文。全文没有入库。没有计算 SHA-256，也没有编造哈希，也没有写入 `EXTERNAL.tsv`。
- scientific_status：unverified。不是已经科学验收的项目输入。不作为校准集或独立验证集。不是飞行预测。
- 不改验收门槛，也不开始阶段 F / SAT-REQ-007。

### REF-031

- 手册：ECSS-E-HB-31-01 Part 4A，*Thermal analysis handbook*。公开页：https://ecss.nl/hbstms/ecss-e-hb-31-01-part-4a-thermal-design-data-analysis-guidelines-and-thermal-analysis-handbook/ 。2026-11-27 读过线性导热的写法：Q = k (A/l) (T2 − T1)，也就是 Q = G (T2 − T1)。
- ECSS 版权不允许把全文放进本仓库。全文没有入库。没有计算 SHA-256，也没有编造哈希，也没有写入 `EXTERNAL.tsv`。
- 只用来确认线性导热可以写成 G 乘温差。手册里的视角系数、形状因子表和材料数据不写入求解器。
- scientific_status：unverified。不是已经科学验收的项目输入。不作为校准集或独立验证集。
- 不改验收门槛，也不开始阶段 F / SAT-REQ-007。

### REF-027

- 软件：Orekit 13.1.10，Apache-2.0。坐标 `org.orekit:orekit:13.1.10`。它依赖 Hipparchus 4.0.3，也是 Apache-2.0。项目页：https://www.orekit.org/ 。Maven Central：https://repo1.maven.org/maven2/org/orekit/orekit/13.1.10/ 。
- 2026-11-27 从 Maven Central 下载未修改 jar，并用 `sha256sum` 计算下面这些散列。jar 没有入库，也没有写入 `docs/references/SHA256SUMS` 或 `EXTERNAL.tsv`。`fetch-and-verify.sh --fetch-external` 不会去下载它们。
- `orekit-13.1.10.jar` SHA-256：`fa1bce7ce87ee53764597b139cd7f4cef0e6be851fd0e81878b4432853832f53`。8 538 689 字节。
- `orekit-13.1.10-sources.jar` SHA-256：`ced9e6d420b268a26755f58f4216ef1fe2493ec6de6c288862de58dc330ddf73`。7 466 619 字节。只用来读检测器源码，不放进运行时类路径。
- Hipparchus 4.0.3：`hipparchus-core` `5af54dc3c21b8d85e1264157ee91d93fa67e68c825cfb38834dc2bbb9b0f6583`，`hipparchus-filtering` `279eece43411f372bd8340355cb89101def0bf9b1b6824231b76181d1ec63a81`，`hipparchus-fitting` `3712c3b4f43d9c12bf7b7aad187764f4b3c09cc962504899d8951eb310b1e4be`，`hipparchus-geometry` `19594d5106ec6a46951e859e2924bfcade02a834c06c56bd3d2130a74f0fbb7e`，`hipparchus-ode` `75f0f0b3fdcd99d13e9c394b7ae809cce5a9c22f1c14b1b90a5109ed951467fe`，`hipparchus-optim` `4bc0dbb5c6d5fefda5db9d92141c6cbb807174a1d491a85df46bcc57a67b8992`，`hipparchus-stat` `8b066e3060dc119efcce241fb0720a3b9e59c026d0f5fe9e70abfd5e22d3817b`。
- 2026-11-27 读过 EclipseDetector、OccultationEngine 和 CylindricalShadowEclipseDetector 的源码。EclipseDetector 的 withUmbra 用有限被遮挡体半径，影子是圆锥本影。CylindricalShadowEclipseDetector 自己的说明把圆柱模型写成比圆锥模型粗、但算得更快。这次基准只用 withUmbra 作为参考量。圆柱检测器只核对轨道是否设成同一几何，不进入发表对照。半影没有使用。源码里的 Montenbruck 与 Gill 2000 只出现在光通量模型的注释里；本切片没有使用那个通量模型，也没有把那本书当作算法依据。
- 运行环境是 OpenJDK 21.0.13.0.3。确认运行时间 2026-11-27T12:49:27Z。记下的时长在 `configs/reference/orekit-eclipse-umbra.json`。该 JSON 的 SHA-256 是 `5d80fcdb72c9518023d700be350b50e47d1b46728c1d341f3fc971653d13be64`，写在同目录 `SHA256SUMS` 和 Go 常量里。这是夹具字节的散列，不是科学验收编号。
- scientific_status：unverified。不是已经科学验收的项目输入。不作为校准集或独立验证集。不是与 STK 或 GMAT 等价，也不是飞行预测。
- 不进入默认求解路径。不改验收门槛，也不开始阶段 F / SAT-REQ-007。

### REF-028

- 作者：Beny Neta、David Vallado。题名 *On Satellite Umbra/Penumbra Entry and Exit Positions*。*Journal of the Astronautical Sciences*，Vol. 46, No. 1，1998 年 1–3 月，pp. 91–103。公开教员 PDF：https://faculty.nps.edu/bneta/papers/UmbraPenumbra.pdf 。
- 2026-11-27 读过该公开 PDF 的网页文本。文章区分平行光下的圆柱影和有限日面半径下的圆锥本影、半影。期刊排版稿有版权。全文没有入库。没有计算 SHA-256，也没有编造哈希，也没有写入 `EXTERNAL.tsv`。
- 这次只用来选择圆锥本影作为唯一参考量，并记下它和已发表圆柱本影的设置差。文中的式子没有抄进求解器。不是已接受的科学输入。
- scientific_status：unverified。不是已经科学验收的项目输入。不作为校准集或独立验证集。
- 不改验收门槛，也不开始阶段 F / SAT-REQ-007。

### REF-035

- [CelesTrak](https://celestrak.org/NORAD/elements/gp.php?CATNR=39084&FORMAT=CSV) 的 Landsat 8 单星 GP 请求。HTTP Date 为 2026-12-26T16:03:26Z，原始 367 字节，SHA-256 为 `a4b6ebdb13027121311b2bdf67b8bcbc18ff3187b1fbb7ea5c56af429b98fc8f`。NORAD 39084，国际编号 2013-008A，UTC 历元 2026-12-26T03:54:20.443104Z。
- [格式说明](https://celestrak.org/NORAD/documentation/gp-data-formats.php) 和[使用政策](https://celestrak.org/usage-policy.php) 与 REF-009 同源。CSV 未附单独许可字段，保存单条原始响应作格式回归和离线展示。GP 每两小时更新，按需查询，不批量抓取。
- #565 对照 REF-011 的表 4-3 核对单位，复核该版原文哈希。参见 REF-008 的平均根数适用限制。数据标为 estimated，误差与独立真值缺失。与 REF-009 一样，仅用于独立的[公开卫星目录](PUBLIC_SATELLITES.md)，不作方案输入或验证参考。

## 明确没有入库的邻近来源

DE440/DE441 行星历二进制、NAIF 高精度地球 PCK，以及整份 SATCAT 或大批 GP，体积和更新方式都不适合直接提交。需要时按下载页、版本和 SHA-256 另行登记。付费墙论文和未确认许可的全文没有下载。Caltech SSL 热方法 PDF 在更早一次检索中因服务器返回 500 没有取得。本批不登记该文件，也不为它补造哈希。
