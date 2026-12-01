# 人工构建

本文是人可以按顺序做的工程构建：取得私有仓库，核对 Go 与 Node，测试并构建命令行，安装并检查工作台，再开开发服务器或生产预览。

这些步骤只说明工程构建。命令行和工作台打印的光照、地影、功率裕度、温度包络、能量账和 glTF 仍是 simulated，科学状态仍是 unverified。SAT-REQ-007 仍未满足，阶段 F 仍未退出。写入本文不是科学验收。

命令清单的权威位置仍是根 [README.md](../README.md) 的「第一切片命令」和 [workbench/README.md](../workbench/README.md) 的「命令」。本文不另抄三十个因素命令。

## 本次核对的环境

核对日期是 2026-12-01。`uname -srmo` 的输出是 `Linux 6.12.113+ x86_64 GNU/Linux`。`/etc/os-release` 的 `PRETTY_NAME` 是 `Ubuntu 24.04.5 LTS`。

当时 main 的提交是 `960400bd1824aee139dc065e084590047a2a4847`。Go 测试、命令行构建和工作台命令在工作副本 `/agent/repos/indigit-sat` 上执行，该副本就停在这个提交。这个绝对路径只属于这台虚拟机。

macOS：未在本文验证。Windows：未在本文验证。

## 1. 取得私有仓库

仓库是 https://github.com/leopold1989/indigit-sat ，私有。需要能读取它的 GitHub 权限。本文不记录凭据。

在空目录执行：

```bash
git clone https://github.com/leopold1989/indigit-sat.git
cd indigit-sat
```

本次在 `/tmp/indigit-clone-full` 执行了上面的 `git clone`，退出码 0。日志是 `Cloning into 'indigit-sat'...`。克隆出的 HEAD 是 `960400bd1824aee139dc065e084590047a2a4847`，因为当时 main 就是这个提交。后面的测试和构建没有在这个克隆目录里再跑一遍，它们跑在已经位于同一提交的工作副本上。以后的 main 会往前走；构建步骤不要求把工作区停在这个提交。

## 2. 核对 Go 与 Node

在仓库根执行：

```bash
go version
node --version
npm --version
```

Go 的锁定是仓库根 `go.mod` 的 `go 1.27.4`。与这一行相同的 `toolchain` 行不写入 `go.mod`。本次 `go version` 的输出是：

```text
go version go1.27.4 linux/amd64
```

这台机器上已经是这一版，本文没有另做 Go 的安装。`linux/amd64` 是这次的目标。其他操作系统和架构未在本文验证。

Node.js 以根 README 已写的 26.13.1 LTS 为准。本次查询 https://nodejs.org/dist/index.json ，`v26.13.1` 的 `lts` 字段是 `Lithium`，`npm` 字段是 `11.20.0`。

这台机器上最初的 `node --version` 是 `v22.23.4`，`command -v node` 是 `/exec-daemon/node`。工作台命令没有用这一版。随后在这台机器上执行：

```bash
export NVM_DIR="$HOME/.nvm"
. "$NVM_DIR/nvm.sh"
nvm install 26.13.1
```

`nvm install 26.13.1` 下载了 `https://nodejs.org/dist/v26.13.1/node-v26.13.1-linux-x64.tar.xz`，打印 `Checksums matched!`。同一 shell 里接着执行 `nvm use 26.13.1` 之后，`node --version` 仍是 `v22.23.4`。把这一版的 bin 放到 `PATH` 最前之后才改过来：

```bash
export PATH="$HOME/.nvm/versions/node/v26.13.1/bin:$PATH"
hash -r
node --version
npm --version
```

这时的输出是 `v26.13.1` 和 `11.20.0`，`command -v node` 是 `/home/ubuntu/.nvm/versions/node/v26.13.1/bin/node`。下面的工作台命令都用这一 PATH。`$HOME/.nvm` 和 `/exec-daemon/node` 是这台虚拟机的路径，不是通用安装说明。macOS 与 Windows 的安装步骤未在本文验证。人在自己的机器上要先让 `node --version` 打印 `v26.13.1`，再进入 `workbench/`。

## 3. Go 测试与命令行

在仓库根执行：

```bash
go test ./...
mkdir -p build
go build -o build/sat ./cmd/sat
./build/sat help
```

本次 `go test ./...` 退出码 0。输出是：

```text
ok  	github.com/leopold1989/indigit-sat/cmd/sat	0.281s
?   	github.com/leopold1989/indigit-sat/internal/adapters/accessjson	[no test files]
ok  	github.com/leopold1989/indigit-sat/internal/adapters/atomicfile	0.014s
ok  	github.com/leopold1989/indigit-sat/internal/adapters/gltf	0.010s
ok  	github.com/leopold1989/indigit-sat/internal/adapters/schemejson	0.009s
ok  	github.com/leopold1989/indigit-sat/internal/application	0.205s
ok  	github.com/leopold1989/indigit-sat/internal/core	0.011s
ok  	github.com/leopold1989/indigit-sat/internal/kernel	0.002s
ok  	github.com/leopold1989/indigit-sat/internal/math	0.002s
ok  	github.com/leopold1989/indigit-sat/internal/models/arraypoint	0.002s
ok  	github.com/leopold1989/indigit-sat/internal/models/attitude	0.003s
ok  	github.com/leopold1989/indigit-sat/internal/models/battery	0.005s
ok  	github.com/leopold1989/indigit-sat/internal/models/environment	0.002s
ok  	github.com/leopold1989/indigit-sat/internal/models/geometry	0.002s
ok  	github.com/leopold1989/indigit-sat/internal/models/imaging	0.006s
ok  	github.com/leopold1989/indigit-sat/internal/models/ledger	0.017s
ok  	github.com/leopold1989/indigit-sat/internal/models/power	0.002s
ok  	github.com/leopold1989/indigit-sat/internal/models/thermal	0.002s
```

`[no test files]` 是这次的原样输出，不是失败。输出里没有 `workbench`。`workbench/go.mod` 是独立模块，用来让根目录的 `go test ./...` 不走进 `node_modules`。本文没有在 `workbench/` 里另跑 `go test`。

`go build -o build/sat ./cmd/sat` 退出码 0。产物是仓库根下的 `build/sat`。`git check-ignore -v build/sat` 的输出是 `.gitignore:1:build*/	build/sat`。本次文件大小 5821360 字节。`file build/sat` 报告它是 ELF 64-bit LSB executable, x86-64, statically linked。不要把这个二进制提交进仓库。大小和 ELF 描述只属于这次 linux/amd64 构建。

`./build/sat help` 退出码 0，标准错误为空，标准输出以「用法:」开头。这只说明这次构建出的二进制能打印用法。输出仍是未验证估算。

用法里的对照、因素、工况和导出命令见根 README「第一切片命令」。普通构建不必把那些命令逐条跑一遍。

## 4. 工作台安装与检查

进入 `workbench/` 后执行：

```bash
npm ci
npm run versions
npm run tsc
npm run eslint
npm run check-fixtures
```

上面五条命令的退出码都是 0。`node --version` 在这些命令前是 `v26.13.1`，`npm --version` 是 `11.20.0`。

`npm ci` 先跑了 `package.json` 里的 `postinstall`：`node ./tools/link-tsc.mjs`。随后打印 `added 125 packages, and audited 126 packages in 2s`，以及 `1 critical severity vulnerability` 和升级到 npm 12 的 notice。退出码仍是 0。本文没有运行 `npm audit fix`，也没有改 `package-lock.json`。这一行审计提示留在安装日志里，不把 `npm ci` 记成失败。

`npm run versions` 的脚本是 `node ./node_modules/typescript/bin/tsc --version && eslint --version`。本次打印：

```text
Version 7.0.2
v10.15.0
```

这是 TypeScript 7.0.2 与 ESLint 10.15.0，与 `workbench/package.json` 里锁定的依赖一致。

`npm run tsc` 与 `npm run eslint` 没有诊断输出，退出码 0。

`npm run check-fixtures` 打印 `fixtures ok: 9 value rows, 30 provenance items`，退出码 0。夹具仍标记为 simulated 与 unverified，不是测量，也不是验证参考。

## 5. 开发服务器

仍在 `workbench/`：

```bash
npm run dev
```

`package.json` 里这条脚本是 `vite --host 127.0.0.1 --port 5173`。本次日志是：

```text
> vite --host 127.0.0.1 --port 5173

  VITE v8.4.0  ready in 215 ms

  ➜  Local:   http://127.0.0.1:5173/
```

`ss -ltnp` 显示 `127.0.0.1:5173` 在监听。`curl -sS http://127.0.0.1:5173/` 返回 HTTP 200，`Content-Type: text/html`，正文 550 字节。标题是「数字卫星 · 第一切片对照」。HTML 引用 `/@vite/client` 和 `/src/main.ts`。`curl` 请求 `/src/main.ts` 返回 HTTP 200，`text/javascript`，26412 字节。

这次用 curl 看页面壳和模块响应，没有在图形浏览器里点选界面。检查之后结束了这个进程，端口不再监听。人在本机打开 http://127.0.0.1:5173/ 。用完后在该终端结束进程。

开发服务器不依赖下一节的生产构建。本次它与预览服务器曾同时监听，因为端口不同。

## 6. 生产构建与预览

仍在 `workbench/`。先构建，再预览已经写出的目录：

```bash
npm run build
npm run preview
```

`npm run build` 的脚本是 `vite build`。`workbench/vite.config.js` 把 `build.outDir` 设为 `dist`。本次退出码 0。日志：

```text
vite v8.4.0 building client environment for production...
transforming...
✓ 35 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                   0.59 kB │ gzip:   0.43 kB
dist/assets/index-C_putaue.css   16.07 kB │ gzip:   3.79 kB
dist/assets/index-qaal_ODf.js   788.05 kB │ gzip: 201.68 kB │ map: 3,663.69 kB

✓ built in 278ms
```

日志没有打印 chunk size 警告。产物目录是 `workbench/dist/`。`git check-ignore -v workbench/dist` 的输出是 `.gitignore:2:dist/	workbench/dist`。不要把 `dist/` 提交进仓库。

上面三个带内容哈希的文件名只属于这次构建，不是冻结身份，下次构建可以不同。`dist/` 里还有从 `public/` 复制的 fixtures、earth 和 fonts。本次 `du -sh dist` 是 15M。

`npm run preview` 的脚本是 `vite preview --host 127.0.0.1 --port 4173 --strictPort`。本次日志：

```text
> vite preview --host 127.0.0.1 --port 4173 --strictPort

  ➜  Local:   http://127.0.0.1:4173/
```

`ss -ltnp` 显示 `127.0.0.1:4173` 在监听。`curl` 的结果：

| 请求 | HTTP | 类型 | 大小 |
|---|---|---|---|
| `http://127.0.0.1:4173/` | 200 | text/html | 592 字节 |
| `http://127.0.0.1:4173/assets/index-qaal_ODf.js` | 200 | text/javascript | 788053 字节 |
| `http://127.0.0.1:4173/assets/index-C_putaue.css` | 200 | text/css | 16079 字节 |
| `http://127.0.0.1:4173/fixtures/compare.txt` | 200 | text/plain | 63440 字节 |

首页标题是「数字卫星 · 第一切片对照」，并引用这次构建的那两份 assets。检查之后结束了预览进程，端口不再监听。人在本机打开 http://127.0.0.1:4173/ 。预览的是已经构建的 `dist/`，浏览器仍只呈现夹具，不在页面里求解。

## 7. 何时再生夹具

普通人工构建停在上面几节。已提交的 `workbench/public/fixtures/` 直接给 `check-fixtures`、`npm run dev` 和 `npm run build` 使用。本次没有再生夹具，也没有改夹具字节。

只有命令行输出或方案变了、需要更新工作台显示的原文时，才在仓库根按 [workbench/README.md](../workbench/README.md)「重新生成夹具」一节的命令清单重定向到 `workbench/public/fixtures/`，然后在 `workbench/` 运行 `npm run write-fixture`。因素命令的说明也在根 README「第一切片命令」。本文不抄那一套命令。

`npm run write-fixture` 不在第 4 节的常规检查里。本次没有运行它。

## 常规人工构建不包含这些

- Qt。它可选且延后，不是主工作台，不在上面的命令里。
- 工作台运行时里的 Python，以及 `workbench/package.json` 的 npm scripts。本次读到的 scripts 是 `versions`、`postinstall`、`tsc`、`eslint`、`check-fixtures`、`write-fixture`、`dev`、`build`、`preview`。其中没有 Python。
- `workbench/tools/rasterize-land-mask.py`。它是离线作者工具，必须留在工作台运行时和 npm scripts 之外。常规构建不运行它。
- FreeCAD 与 Blender。它们不是依赖，也不进入运行时。
- GitHub Actions。工程验证在本地或 Agent 环境执行。本文不恢复工作流，也不把 Actions 的检查状态当作这些步骤的结果。
- 科学验收。跑完本文的命令只说明这次工程构建和检查的退出码。SAT-REQ-007 仍未满足，阶段 F 仍未退出。输出仍是 simulated，科学状态仍是 unverified。

## 相关文档

- 根 [README.md](../README.md)：技术基线和第一切片命令。
- [workbench/README.md](../workbench/README.md)：工作台命令和夹具再生清单。
- [阶段路线图](ROADMAP.md)：阶段 F 与 SAT-REQ-007 的退出条件。写入构建步骤不改变那些条件。
