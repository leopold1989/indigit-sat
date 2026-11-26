# 显示夹具

这些文件由 Go 命令行生成，供 `workbench/` 显示。它们是模拟、未验证的显示夹具。

- 不是测量数据。
- 不是验证参考。
- `scientific_status` 为 `unverified`。
- 光照、地影、功率裕度、温度包络、能量/功率账本、地影焦耳收支和 glTF 标记为 `simulated`。
- 几何权威仍是参数化方案，不是 glTF，也不是 Three.js 场景图。

`compare.txt` 是 `go run ./cmd/sat compare` 的原文。`compare-altitude.txt`、`compare-ltan.txt`、`compare-attitude.txt`、`compare-array-pointing.txt`、`compare-battery.txt`、`compare-radiator.txt`、`compare-array-area.txt`、`compare-eclipse-load.txt` 与 `compare-radiator-emissivity.txt` 是 `compare-factor` 的原文。工作台用九个按钮在这九份单因素文本之间切换，并把每一份分成瓦特账本、地影焦耳与 `eclipse_verdict`、温度包络和 `unchanged_quantities`。散热发射率的锚点是 `#factor-radiator_emissivity`。`compare.json` 是这些原文加上两份方案 JSON 的结构化副本，浏览器不根据它重算，不把账本端口加总，不把地影焦耳加进功率裕度，不把宽度乘高度，不把地影负载乘地影时长，也不把发射率写进热辐射。命令行点名的不变的量在界面上写成不变。`scheme-a.gltf` 与 `scheme-b.gltf` 是 `export-gltf` 写出的网格。姿态模式、帆板指向、蓄电池容量、地影负载和红外发射率不写入网格顶点。散热面宽度和帆板宽度会改变参数化面板；已发布的显示网格仍是方案 A 和方案 B。
