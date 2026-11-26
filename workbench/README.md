# 第一切片工作台

浏览器只呈现 Go 命令行已经打印的方案对照，并用 Three.js 加载 Go 导出的 glTF。这里没有数值求解器，不重算光照、地影、功率或温度。目录里的 `go.mod` 只让仓库根的 `go test ./...` 停在这里，不进入 `node_modules`。

科学状态保持 `unverified`。光照、地影、功率裕度、温度包络、能量/功率账本、地影焦耳收支和 glTF 标记为 `simulated`。节点地方时是升交点地方时 LTAN，词是 `ltan`。示例常数保持 `assumed`。浏览器不把地影焦耳加进功率裕度。

`public/fixtures/` 里的 JSON 和 glTF 是显示夹具，不是测量数据，也不是验证参考。

## 命令

```bash
npm ci
npm run versions
npm run tsc
npm run eslint
npm run check-fixtures
npm run dev
```

`npm run versions` 应打印 TypeScript 7.0.2 与 ESLint 10.15.0。`typescript` 依赖保持这一版，`npm run tsc` 调用这一版的 `tsc`。ESLint 的解析器仍需要 TypeScript 6 的编译器接口，因此 lint 进程把 `typescript` 这个导入指到 `@typescript/typescript6`。那个包会带进另一份带 `tsc` 命令的 TypeScript 6；安装后的 `tools/link-tsc.mjs` 把 `node_modules/.bin/tsc` 指回 7.0.2。

重新生成夹具时，在仓库根运行：

```bash
go run ./cmd/sat compare --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json > workbench/public/fixtures/compare.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-b.json --factor altitude > workbench/public/fixtures/compare-altitude.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-b.json --factor ltan > workbench/public/fixtures/compare-ltan.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-attitude.json --factor attitude > workbench/public/fixtures/compare-attitude.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-array-pointing.json --factor array_pointing > workbench/public/fixtures/compare-array-pointing.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-b.json --other configs/schemes/scheme-battery.json --factor battery_capacity > workbench/public/fixtures/compare-battery.txt
go run ./cmd/sat compare-factor --base configs/schemes/scheme-a.json --other configs/schemes/scheme-radiator.json --factor radiator_area > workbench/public/fixtures/compare-radiator.txt
go run ./cmd/sat export-gltf --scheme configs/schemes/scheme-a.json --out workbench/public/fixtures/scheme-a.gltf > workbench/public/fixtures/export-a.txt
go run ./cmd/sat export-gltf --scheme configs/schemes/scheme-b.json --out workbench/public/fixtures/scheme-b.gltf > workbench/public/fixtures/export-b.txt
```

然后在 `workbench/` 运行 `npm run write-fixture`。`compare.json` 只是命令行文本和方案 JSON 的结构化副本。单因素文本也来自上面的命令，浏览器不派生方案。
