# 查询公开卫星与回放轨道记录

公开卫星目录独立于设计方案。输入一个 NORAD 编号即可查看 CelesTrak 发布的单星 GP 平均根数。要复核一次结果，请保存查询时的原始 CSV。相同编号在下次更新后可能返回不同历元。

## 在工作台查看

1. 打开工作台的「方案对照」页（`#compare`），找到「公开卫星」。点击「Landsat 8 · 39084」或「国际空间站 · 25544」可查看离线样本。
2. 需要联网时，在「NORAD 编号」中输入 `49260`（Landsat 9）或 `40697`（Sentinel-2A），按 Enter 或点「在线查询」。查看卫星名称、国际编号和 **UTC 历元**。获取时间是本次下载或缓存时间，根数对应的时间以历元为准。
3. 点「下载原始 CSV」保存原始字节。「打开本地 CSV」可在本机回放文件。命令行与工作台共用这份 CSV，文件不会上传。工作台用 Web Crypto 计算 SHA-256，核对固定样本哈希。非安全上下文缺少 Web Crypto 时会提示无法核验，可使用 localhost、HTTPS 或命令行复核。

## 命令行

在仓库根执行。下列前两条命令无需访问外部目录。

```sh
go run ./cmd/sat catalog --csv docs/references/orbit/gp-catnr-39084.csv
go run ./cmd/sat catalog --csv docs/references/orbit/gp-catnr-25544.csv
go run ./cmd/sat catalog --norad 49260 --format csv --out landsat9.csv
go run ./cmd/sat catalog --csv landsat9.csv --out landsat9.json
```

`--norad` 与 `--csv` 二选一。编号为 1 至 9 位十进制正整数，无前导零。默认 `--format json` 报告保留数字原文和原始文件的 `source_sha256`。`--format csv` 原样输出响应。`--out` 额外原子写出，不允许覆盖输入文件。参数错误返回 2，读取、解析或写出失败返回 1。

在线来源为 `celestrak`，缓存为 `cache`，二者给出请求 URL 和获取时间。离线文件为 `local_csv`，不推断其提供者或下载时间。哈希只能比对内容，无法为任意本地文件认证来源。

## 访问规则与适用范围

- 仅在明确查询时访问 [CelesTrak GP](https://celestrak.org/NORAD/documentation/gp-data-formats.php) 的 `CATNR` 单星接口。依据[使用政策](https://celestrak.org/usage-policy.php)，同一编号的成功响应复用两小时。命令行缓存在操作系统用户缓存目录的 `indigit-sat/gp` 下。工作台使用当前站点的本地存储，存储不可用时退回页面内存。两端缓存独立。跨端复查请传递 CSV，避免同一更新周期重复请求。
- 不轮询、不跟随重定向、不自动重试。超时 15 秒，非 200 响应停止读取。网络异常时可以打开已保存的文件，服务端错误应先查阅上游状态与政策。仅接受 UTF-8 的单条公开 GP 记录，最大 16 KiB，表头和顺序见[样本](references/orbit/gp-catnr-39084.csv)。不接受多星列表或传统 TLE。
- 依据 [REF-009、REF-011、REF-035](REFERENCES.md)，CelesTrak CSV 省略的固定元数据为地球、TEME、UTC、SGP4。按 CCSDS 502.0-B-3 表 4-3 读取平均运动（圈/日）、偏心率（无量纲）、倾角、升交点赤经、近地点幅角和平近点角（度）。不换算到方案内部 SI 量。缺失的名称或国际编号保留为空，缺失的不确定度不作估计。
- 目录根数标为 `estimated`、`unverified`。平均根数会随历元更新，未给出当前经纬度、下一次过境或链路预测。REF-008 说明了平均根数与配套传播模型的关系。这里不做轨道传播、坐标转换或方案回填。`sat isl`、`coverage` 和原有仿真输出保持不变。公开数据不作校准或独立验证，SAT-REQ-007 仍为 `not_satisfied`，Stage F 仍为 `not_met`。

## 并排复核两份快照

点「保留到对照」后再查询或打开另一份 CSV，第一份保留在页面中。第二份也保留后，即可查看两侧的名称、编号、历元、六个平均根数、来源与文件身份。可交换顺序、移除单侧、下载各自原始 CSV 或导出对照 CSV。相同字节的快照不会重复占位，满两份时先移除一份。

页面会区分不同卫星、同星不同历元、同星同历元但文件不同，以及 NORAD 相同而国际编号冲突。历元的先后按 UTC 原文比较到小数秒，经过时间按查看时的本机时钟提示，不表示精度或有效期。工作台不会把两份数据外推到同一时刻。
