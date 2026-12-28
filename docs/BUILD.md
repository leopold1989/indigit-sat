# 人工构建

本文是人可以按顺序做的工程构建：取得私有仓库，核对 Go 与 Node，测试并构建命令行，安装并检查工作台，再开开发服务器或生产预览。

这些步骤只说明工程构建。命令行和工作台打印的光照、地影、功率裕度、温度包络、能量账和 glTF 仍是 simulated，科学状态仍是 unverified。SAT-REQ-007 仍未满足，阶段 F 仍未退出。写入本文不是科学验收。静态演示包同样如此：打开 `dist/` 不要求阶段 F 退出，也不要求 SAT-REQ-007 满足。

命令清单的权威位置仍是根 [README.md](../README.md) 的「第一切片命令」和 [workbench/README.md](../workbench/README.md) 的「命令」。本文不另抄三十个因素命令。`sat sweep`、`sat sweep-grid`、`sat batch-compare`、`sat doctor`、`sat trade-pack`、`sat verify-pack`、`sat show-pack`、`sat validate`、`sat show-scheme`、`sat list-presets`、`sat compare-report`、`sat diff-scheme`、`sat init-pack` 与 `sat list-packs` 的入口也在根 README。`cmd/sat` 当前注册 29 个子命令。

Windows 11 机器 leiwu 上的测量写在下面标了 leiwu 的段落里。那些句子是这次补进本文的，不是原先这篇文章里已经写过的。低配机器先读「低配机器上的精简路径」。那里推迟的检查不算通过。本文没有在超低配机器上构建过。

## 本次核对的环境

核对日期是 2026-12-01。`uname -srmo` 的输出是 `Linux 6.12.113+ x86_64 GNU/Linux`。`/etc/os-release` 的 `PRETTY_NAME` 是 `Ubuntu 24.04.5 LTS`。

当时 main 的提交是 `960400bd1824aee139dc065e084590047a2a4847`。Go 测试、命令行构建和工作台命令在工作副本 `/agent/repos/indigit-sat` 上执行，该副本就停在这个提交。这个绝对路径只属于这台虚拟机。

macOS：未在本文验证。

Windows：2026-12-01 的这次 Linux 核对没有在 Windows 上做。其后有人在 Windows 11 机器 leiwu 上构建了当时的 main `ac5c309752891733c3a842e862eeda6d7795d00c`，克隆目录是 `C:\Users\leiwu\indigit-sat-build`。测量在下面标了 leiwu 的段落。写进本文时没有在 leiwu 或另一台 Windows 上再跑。超低配机器未测。

## 1. 取得私有仓库

仓库是 https://github.com/leopold1989/indigit-sat ，私有。需要能读取它的 GitHub 权限。本文不记录凭据。

在空目录执行。`-c core.autocrlf=false` 让这次克隆不把文本换成 CRLF：

```bash
git clone -c core.autocrlf=false https://github.com/leopold1989/indigit-sat.git
cd indigit-sat
```

2026-12-01 在 `/tmp/indigit-clone-full` 执行的是不带 `-c` 的 `git clone https://github.com/leopold1989/indigit-sat.git`，退出码 0。日志是 `Cloning into 'indigit-sat'...`。克隆出的 HEAD 是 `960400bd1824aee139dc065e084590047a2a4847`，因为当时 main 就是这个提交。后面的测试和构建没有在这个克隆目录里再跑一遍，它们跑在已经位于同一提交的工作副本上。以后的 main 会往前走；构建步骤不要求把工作区停在这个提交。那次 Linux 克隆没有带 `-c`。带 `-c` 的这一行没有在那台虚拟机上再克隆一次，也不是 leiwu 上记下的原命令。leiwu 的恢复步骤在下一小节。

### 换行：让夹具保持 LF

系统 `core.autocrlf=true` 时，Git 会把没有标成 `-text` 的文本在检出时换成 CRLF。leiwu 的系统 Git 就是这个值。那样检出的夹具是 CRLF，`go test` 失败，输出里有 SHA 对不上，也有「拒绝输入」。

当时 main 的 `.gitattributes` 已经对这些路径写了 `-text`：`/tests/data/**`、`/data/raw/**`、`/docs/references/**`、`/workbench/public/earth/*.png`、`/workbench/public/earth/*.jpg`、`/workbench/public/fonts/*.woff2`、`/docs/references/land/*.jpg`。没有写 `/workbench/public/fixtures/**`。夹具不在那份清单里。

只执行 `git config --local core.autocrlf false`，再执行 `git checkout --` 或 `git reset --hard`，工作区不会回到 LF。索引把已经换成 CRLF 的内容当成干净的。

leiwu 上有效的做法是：新克隆里把本地 `core.autocrlf` 设为 false，删掉除 `.git` 以外的工作区，再用 `git -c core.autocrlf=false checkout` 重新检出。这之后第 3 节的 `go test ./...` 才是退出码 0。

已经用系统 `core.autocrlf=true` 克隆过的目录，按 leiwu 上有效的做法处理：本地设为 false，删掉除 `.git` 以外的工作区，再 `git -c core.autocrlf=false checkout`。上面空目录里的 `git clone -c` 用的是同一个本地设置。leiwu 上记下的是这套恢复，不是那一行 `git clone -c`。

本文现在的 `.gitattributes` 增加了：

```text
/workbench/public/fixtures/** -text
```

`-text` 让 Git 不做换行转换，这些夹具保持入库时的字节。`go test` 里有的测试把 `workbench/public/fixtures/` 的原文和命令行写出的 LF 文本逐字节对照，CRLF 会使对照失败。`check-fixtures` 会按磁盘上的原始字节重算方案等文件的 SHA-256，再和夹具里已经写下的哈希比对。方案 JSON 如果被换成 CRLF，这个哈希会变。方案 JSON 和这份属性没有点名的其他文本，在 `core.autocrlf=true` 时仍会转换。普通路径仍然把这次克隆的 `core.autocrlf` 设为 false。加上这条属性之后，没有在 Windows 上再跑测试。夹具文件的内容没有因这条属性而改写。

### 命令块按 bash 写

上面的命令块，以及后面的命令块，按 bash 写。2026-12-01 那次 Linux 核对用的是 bash。leiwu 上哪一个外壳跑了 `git`、`go` 和 `npm`，记录里没有写外壳的名字。写明了的是 PowerShell 对 `.\build\sat` 的捕获，见第 3 节。

在 PowerShell 的当前窗口里：

- `git clone` 仍用已安装的 `git`。
- `export PATH="目录:$PATH"` 写成 `$env:PATH = "目录;" + $env:PATH`。这只改当前窗口。leiwu 上记下的是「只加在那个会话的 PATH 前面」，没有记下这一行的原文。
- `./build/sat help` 写成 `& .\build\sat help`。捕获结果见第 3 节。
- `mkdir -p build` 在 PowerShell 里的原命令没有记下来。先让 `build` 目录存在，再执行 `go build`。

`go` 和 `npm` 的子命令在两个外壳里相同。

## 2. 核对 Go 与 Node

在仓库根执行：

```bash
go version
node --version
npm --version
```

Go 的锁定是仓库根 `go.mod` 的 `go 1.27.4`。与这一行相同的 `toolchain` 行不写入 `go.mod`。

工作台依赖版本锁在 `workbench/package.json`：`TypeScript 7.0.2`、`ESLint 10.15.0`、`Vite 8.4.0`、`three 0.187.0`（Three.js）。Node.js 以根 README 为准，当前核对使用 **26.13.1** LTS；`npm run versions` 应打印 TypeScript 7.0.2 与 ESLint 10.15.0。

本次 `go version` 的输出是：

```text
go version go1.27.4 linux/amd64
```

这台机器上已经是这一版，本文没有另做 Go 的安装。`linux/amd64` 是 2026-12-01 这次 `go version` 的目标。Windows 上的 Go 见本节后面的 leiwu 记录。macOS 以及其他处理器架构未在本文验证。Windows 上 `go version` 的整行原文没有记下。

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

这时的输出是 `v26.13.1` 和 `11.20.0`，`command -v node` 是 `/home/ubuntu/.nvm/versions/node/v26.13.1/bin/node`。下面的工作台命令都用这一 PATH。`$HOME/.nvm` 和 `/exec-daemon/node` 是这台虚拟机的路径，不是通用安装说明。人在自己的机器上要先让 `node --version` 打印 `v26.13.1`，再进入 `workbench/`。

### 不替换系统里的 Go 与 Node

没有管理员权限时，不要往系统目录里覆盖 Go 或 Node，也不要改用户级或机器级 PATH。只使用当前会话能看见的程序。

leiwu 上的系统 Go 是 go1.23.4，位置 `C:\Program Files\Go`。GOTOOLCHAIN=auto 下载了 go1.27.4，没有替换这份系统安装。下载落在哪个目录、有多大，没有记下。随后在该克隆里 `go test ./...` 退出码 0。比 Go 1.21 更旧的系统 `go` 会不会自己下载工具链，这次没有验证。用户目录里单独解压的 Go 压缩包，leiwu 上没有使用。

同一台机器的系统 Node 是 v24.14.1，npm 11.11.0，位置 `C:\Program Files\nodejs`。官方压缩包是 `https://nodejs.org/dist/v26.13.1/node-v26.13.1-win-x64.zip`，SHA-256 为 `e2edda75bfb089654705cf65a13b58933bfd5f57148e8ebda916f58a2474f1f7`，与该版本的 `SHASUMS256.txt` 一致。解压到 `C:\Users\leiwu\toolchains\node-v26.13.1-win-x64`，只把这个目录加到当时那个会话的 PATH 前面。用户级和机器级 PATH 没有改。系统 Node 仍在 `C:\Program Files\nodejs`。这个会话里的 npm 是 11.20.0。下面标了 leiwu 的工作台命令用的是这一 PATH。解压之后 `node --version` 的整行原文没有记下；用的是这份 v26.13.1 压缩包。

macOS 上怎样安装而不覆盖系统程序，未在本文验证。Linux 上 2026-12-01 那次没有覆盖 `/exec-daemon/node`，用的是用户目录里的 nvm，见本节前面。那是那台虚拟机上的做法。

## 3. Go 测试与命令行

内存或时间不够跑完整测试时，先读「低配机器上的精简路径」。不要用空输出代替 `go test`。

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

工作台发布时可用 `./build/sat doctor --all-presets --dist workbench/dist`。按内置清单核对含 3U 的全部六份本地方案及源文件 SHA-256。校验源文件包含空白，使用与仓库同版的可执行文件。若打包入口引用独立对照样式，也核对该文件是否存在、非空且不超过 8 KiB。

开箱后可用 `./build/sat doctor` 做只读自检。默认根目录是当前目录，默认格式是中文 Markdown。JSON 用 `--format json`。`--root` 指定仓库根。可选 `--dist <dir>` 再只读核验离线静态演示包。可选 `--pack <资料包目录>` 再只读核验离线权衡资料包。不传 `--all-presets`、`--dist` 和 `--pack` 时输出与原先逐字节一致。全部通过返回 0；任一检查项失败仍先打印完整报告，再返回非 0。它核对 Go 运行时、四份预设方案与方案 A/B 冻结身份、三十项授权因素、工作台关键夹具，以及已发表 JSON 与当前 Go 计算结果的逐字节一致性。传入 `--dist` 时还核对演示包 `index.html` 相对路径、`assets/` 无 sourcemap、体积预算，以及关键夹具与仓库 `workbench/public/fixtures/` 逐字节一致。传入 `--pack` 时还核对资料包目录与 `manifest.json` 可读、产物数与 SHA-256 完整性，以及诚实边界。不改仓库文件，也不改演示包或资料包目录。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

需要一次写出对照、权衡表和扫频时，可用 `./build/sat trade-pack --spec configs/packs/default-sso-trade-pack.json --out-dir /tmp/sso-trade-pack`，或 `./build/sat trade-pack --preset default-sso --out-dir /tmp/sso-trade-pack`，或 `./build/sat trade-pack --preset 6u-sso --out-dir /tmp/6u-sso-trade-pack`。`--spec` 与 `--preset` 二选一。`--preset` 只接受 `default-sso` 或 `6u-sso`，从嵌入清单与方案加载，不依赖当前工作目录，因此可在 `/tmp` 等仓外目录运行。不传 `--preset` 时，既有纯文件路径 `--spec` 输出与原先逐字节一致。自定义 `--spec` 里的方案引用可以写成 `preset:scheme-a`、`preset:scheme-b`、`preset:scheme-6u-dd` 或 `preset:scheme-6u-am`，也可与磁盘路径混用。非法 `preset:` 引用返回 2，不留下半成品。仓外目录可先 `./build/sat init-pack --out /tmp/p.json --from default-sso`，再用 `./build/sat trade-pack --spec /tmp/p.json --out-dir /tmp/p-out`。`--from` 默认 `default-sso`，也可取 `6u-sso`。`--preset default-sso` 与默认清单写出的 13 份产物逐字节一致。方案相对路径默认相对清单所在目录解析。清单可另写可选字段 `sweep_grids`，按项复用 `sat sweep-grid` 写出二维网格产物；也可另写可选字段 `scheme_summaries` 与 `scheme_diffs`，按项复用 `sat show-scheme` 与 `sat diff-scheme` 写出方案卡与参数差异产物。未写这些可选字段时默认资料包仍是 13 份产物。成功时打印产物数与输出目录，返回 0。同时传入或都未传入 `--spec`/`--preset`、未知 `--preset` 返回 2。失败时输出中文错误并返回非 0，不留下半成品。不要把临时输出目录提交进仓库。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

一维扫频可用 `./build/sat sweep --scheme configs/schemes/scheme-a.json --param ltan_hours --from 6 --to 12 --step 1.5`，或 `./build/sat sweep --preset scheme-a --param ltan_hours --from 6 --to 12 --step 1.5`。`--scheme` 与 `--preset` 二选一。`--preset` 只接受 `scheme-a`、`scheme-b`、`scheme-6u-dd`、`scheme-6u-am`，从嵌入预设加载，不依赖当前工作目录。不传 `--preset` 时，既有 `--scheme` 输出与原先逐字节一致。JSON 用 `--format json`，CSV 用 `--format csv`。`--out` 写出文件，stdout 仍打印同一份报告。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

二维网格可用 `./build/sat sweep-grid --scheme configs/schemes/scheme-a.json --x-param altitude_m --x-min 500000 --x-max 600000 --x-steps 3 --y-param ltan_hours --y-min 6 --y-max 10.5 --y-steps 3`，或 `./build/sat sweep-grid --preset scheme-a --x-param altitude_m --x-min 500000 --x-max 600000 --x-steps 3 --y-param ltan_hours --y-min 6 --y-max 10.5 --y-steps 3`。`--scheme` 与 `--preset` 二选一。`--preset` 只接受 `scheme-a`、`scheme-b`、`scheme-6u-dd`、`scheme-6u-am`，从嵌入预设加载，不依赖当前工作目录。不传 `--preset` 时，既有 `--scheme` 输出与原先逐字节一致。两轴参数必须不同，步数 2 到 11，总点数不超过 64。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

多方案权衡可用 `./build/sat batch-compare --scheme configs/schemes/scheme-a.json --scheme configs/schemes/scheme-b.json --scheme configs/schemes/scheme-6u-dd.json --scheme configs/schemes/scheme-6u-am.json`，或 `./build/sat batch-compare --preset scheme-a --preset scheme-b --preset scheme-6u-dd --preset scheme-6u-am`。`--scheme` 与 `--preset` 均可重复且可混用，按命令行出现的先后顺序保留。`--preset` 只接受 `scheme-a`、`scheme-b`、`scheme-6u-dd`、`scheme-6u-am`，从嵌入预设加载，不依赖当前工作目录。不传 `--preset` 时，既有 `--scheme` 输出与原先逐字节一致。至少两份，最多 20 份。JSON 用 `--format json`，CSV 用 `--format csv`。`--out` 写出文件，stdout 仍打印同一份报告。不排名，不写推荐方案。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

单次运行可用 `./build/sat run --scheme configs/schemes/scheme-a.json`，或 `./build/sat run --preset scheme-a`。`--scheme` 与 `--preset` 二选一必填。`--preset` 只接受 `scheme-a`、`scheme-b`、`scheme-6u-dd`、`scheme-6u-am`，从嵌入预设加载，不依赖当前工作目录。不传 `--preset` 时，既有 `--scheme` 输出与原先逐字节一致。`--out` 写出文件，stdout 仍打印同一份运行文本。输出标记 simulated，科学状态 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这不是科学验收。

方案校验可用 `./build/sat validate --scheme configs/schemes/scheme-a.json`，或 `./build/sat validate --preset scheme-a`。`--scheme` 与 `--preset` 二选一必填。`--preset` 只接受 `scheme-a`、`scheme-b`、`scheme-6u-dd`、`scheme-6u-am`，从嵌入预设加载，不依赖当前工作目录。不传 `--preset` 时，既有 `--scheme` 输出与原先逐字节一致。默认格式是中文文本。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。它只读核对结构、参数边界、源 SHA-256 与冻结身份预览，不执行完整仿真。校验通过只代表输入格式与工程约束成立，不是科学验收。

方案摘要可用 `./build/sat show-scheme --preset scheme-a`，或 `./build/sat show-scheme --scheme configs/schemes/scheme-a.json`。`--scheme` 与 `--preset` 二选一必填。默认格式是中文 Markdown。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。它只读展示静态方案输入参数与冻结身份，不跑仿真求解。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

内置预设索引可用 `./build/sat list-presets`。默认格式是中文文本。Markdown 用 `--format markdown`。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。它只读列出四套嵌入预设的 ID、名称、轨道高度、升交点地方时 LTAN、总质量（未发表时为 missing）、源 SHA-256 与冻结身份，不跑仿真求解。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

内置资料包模板索引可用 `./build/sat list-packs`。默认格式是中文文本。Markdown 用 `--format markdown` 或 `--format md`。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。它只读列出 `default-sso` 与 `6u-sso` 的结构摘要与 SHA-256 身份，其中 `init_spec_sha256` 与 `sat init-pack` 实测 `source_sha256` 一致。不跑仿真求解，不依赖当前工作目录。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

资料包核验可用 `./build/sat verify-pack --dir /tmp/sso-trade-pack`。`--dir` 必填。默认格式是中文文本。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。它只读核对清单、磁盘字节、SHA-256、未登记多余文件与诚实边界，不改资料包目录。`--out` 不能指向被核验资料包目录内部。全部通过返回 0；任一检查项失败仍先打印完整报告并写出 `--out`，再返回非 0。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

资料包摘要可用 `./build/sat show-pack --dir /tmp/sso-trade-pack`。`--dir` 必填。默认格式是中文文本。Markdown 用 `--format markdown`。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。它只读展示静态清单摘要与产物索引，不核验磁盘哈希。完整性与磁盘哈希校验请运行 `sat verify-pack`。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

可存档对照可用 `./build/sat compare-report --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json`，或 `./build/sat compare-report --a-preset scheme-a --b-preset scheme-6u-dd`。每一侧 `--a` 与 `--a-preset`、`--b` 与 `--b-preset` 二选一。默认格式是中文 Markdown。`--format md` 与 `--format markdown` 与默认输出逐字节一致。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。可选、可重复的 `--sweep` 读取已经写出的 `sat sweep --format json` 扫频报告。不传 `--sweep` 时输出与原先逐字节一致。不传 `--a-preset` 与 `--b-preset` 时，既有 `--a` / `--b` 输出与原先逐字节一致。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

方案参数差异可用 `./build/sat diff-scheme --base configs/schemes/scheme-a.json --head configs/schemes/scheme-b.json`，或 `./build/sat diff-scheme --base-preset scheme-a --head-preset scheme-6u-dd`。每一侧 `--base` 与 `--base-preset`、`--head` 与 `--head-preset` 二选一。默认格式是中文 Markdown。JSON 用 `--format json`。`--out` 写出文件，stdout 仍打印同一份报告。它只读对比两份合法方案 JSON 的全部参数字段，不跑物理求解，不改写源文件。无论有无差异，正常对比返回 0。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。

leiwu 上，换行按第 1 节恢复之后，`go test ./...` 退出码 0。各包耗时没有记下来。`go build -o build/sat ./cmd/sat` 写出 `build\sat`，没有 `.exe` 后缀。文件开头是 PE（MZ），大小 5933056 字节。根目录 `.gitignore` 的 `build*/` 忽略这个产物；2026-12-01 的 `git check-ignore -v build/sat` 对上的是 `.gitignore:1:build*/`。leiwu 上没有记下 `git check-ignore` 的原文。不要把这个二进制提交进仓库。5933056 字节和 PE 只属于这次 Windows 构建。

PowerShell 里 `& .\build\sat help` 捕获到的标准输出是空的。对同一个文件用 UTF-8 的 ProcessStartInfo 重定向标准输出，读到的正文以「用法:」开头。空的 PowerShell 捕获不能当成这个二进制没有打印用法。在 cmd.exe 里运行 `build\sat help` 没有记录。把文件改名为 `sat.exe` 再运行，也没有记录。

用法里的对照、因素、工况和导出命令见根 README「第一切片命令」。`sat sweep`、`sat sweep-grid`、`sat batch-compare`、`sat doctor`、`sat trade-pack`、`sat verify-pack --out`、`sat show-pack`、`sat run --preset scheme-a`、`sat validate --preset scheme-a`、`sat validate --format json --out`、`sat show-scheme`、`sat list-presets`、`sat compare-report --sweep`、`sat diff-scheme`、`sat init-pack` 与 `sat list-packs` 也在那一节。`cmd/sat` 当前注册 29 个子命令。普通构建不必把那些命令逐条跑一遍。

本地性能自查：在仓库根执行 `go test -bench=. -benchmem -run=^$ ./internal/application`。

离线核对公开卫星时用 `go run ./cmd/sat catalog --csv docs/references/orbit/gp-catnr-39084.csv`。常规构建和测试不访问 CelesTrak，在线查询见[公开卫星](PUBLIC_SATELLITES.md)。

## 4. 工作台安装与检查

进入 `workbench/` 后执行：

```bash
npm ci
npm run versions
npm run tsc
npm run eslint
npm run check-fixtures
npm run check-unit
```

2026-12-01 这次，上面当时的五条命令（`npm ci`、`npm run versions`、`npm run tsc`、`npm run eslint`、`npm run check-fixtures`）的退出码都是 0。`npm run check-unit` 是后来加入的工作台纯逻辑检查，当时那次没有跑。当前人工构建要把这一条一并跑过。`node --version` 在这些命令前是 `v26.13.1`，`npm --version` 是 `11.20.0`。

`npm ci` 先跑了 `package.json` 里的 `postinstall`：`node ./tools/link-tsc.mjs`。随后打印 `added 125 packages, and audited 126 packages in 2s`，以及 `1 critical severity vulnerability` 和升级到 npm 12 的 notice。退出码仍是 0。本文没有运行 `npm audit fix`，也没有改 `package-lock.json`。这一行审计提示留在安装日志里，不把 `npm ci` 记成失败。

`npm run versions` 的脚本是 `node ./node_modules/typescript/bin/tsc --version && eslint --version`。本次打印：

```text
Version 7.0.2
v10.15.0
```

这是 TypeScript 7.0.2 与 ESLint 10.15.0，与 `workbench/package.json` 里锁定的依赖一致。

`npm run tsc` 与 `npm run eslint` 没有诊断输出，退出码 0。

`npm run check-fixtures` 打印 `fixtures ok: 9 value rows, 30 provenance items`，退出码 0。夹具仍标记为 simulated 与 unverified，不是测量，也不是验证参考。

leiwu 上当时那五条命令的退出码都是 0。当时会话里的 npm 是 11.20.0。`npm ci` 的记录是 124 added、125 audited、1 critical。没有运行 `npm audit fix`，`package-lock.json` 没有改。`npm run versions` 对上 TypeScript 7.0.2 和 ESLint v10.15.0。`npm run check-fixtures` 打印 `fixtures ok: 9 value rows, 30 provenance items`。`npm run tsc` 和 `npm run eslint` 的诊断原文没有记下来，退出码是 0。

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

leiwu 上开发服务器的 vite 是 8.4.0，地址 `127.0.0.1:5173`。GET `/` 为 HTTP 200、550 字节，标题是「数字卫星 · 第一切片对照」。GET `/src/main.ts` 为 HTTP 200、26412 字节。检查是 curl 一类的请求。进程在检查之后已停。图形界面里的点选没有记录。人在本机打开同一个地址。低配机器上这一节和下一节不要同时开着。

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

leiwu 上 `npm run build` 退出码 0，vite 8.4.0，35 个模块。`dist/index.html` 592 字节，`index-C_putaue.css` 16079 字节，`index-qaal_ODf.js` 788053 字节，另外有 source map。`dist/` 里一共 63 个文件。map 的字节数没有单独记下。`npm run preview` 监听 `127.0.0.1:4173`。首页、上面的 js 与 css，以及 fixtures 的请求都是 HTTP 200。其中 `isl.txt` 2562 字节，`reference-eclipse.txt` 7291 字节，`validation-record.txt` 10169 字节。开发服务器和预览在这些检查之后都已停掉。图形浏览器里打开预览页，没有记录。文件名里的内容哈希只属于这次构建。

## 6.1 静态演示包

展示机只放已经构建的静态文件时，在构建机的 `workbench/` 执行：

```bash
npm run build:demo
```

`npm run build:demo` 的脚本是 `vite build && npm run check-demo-bundle`。`npm run build`、`npm run dev` 和 `npm run preview` 仍按原来的名字使用。`workbench/vite.config.js` 把 `base` 设为 `./`，生产构建不写出 sourcemap。`publicUrl` 读取 `import.meta.env.BASE_URL`，夹具、glTF 和地球贴图相对当前页面目录解析。

`npm run build:demo` 先 `vite build`（`base: "./"`，无 sourcemap），再跑 `npm run check-demo-bundle`。校验包括：`dist/` 无 `.map`；各 JS/CSS chunk 小于 800 kB；主入口 `index-*.js` 原始字节不超过 200 KiB，主 CSS `index-*.css` 不超过 45 KiB，懒加载 `three-vendor-*.js` 不超过 700 KiB；`index.html` 里列出的首屏 `<script>` 与 `modulepreload` JS 合计低于 80,000 B；主入口 `index-*.js` 低于 45,000 B；`three` 拆成独立 `three-vendor-*` chunk，且 `index.html` 与主入口 **不** 静态引用 `three-vendor`（首屏与 `#compare` 不下载三维库，打开方案几何或 `#access` 时才懒加载）；首屏也不预加载 `provenance-summary-*`、`partition-*`、`parse-compare-*`、`load-compare-fixture-*`、`viewport-load-*`、`shortcut-help-*`、`render-detail-views-*`、`render-access-*`、`render-branch-*` 等已迁出懒块（清单与 [WORKBENCH.md](WORKBENCH.md) 一致），并断言 `render-access-*` 不在首屏预加载列表中；`index.html` 与打包产物不用 `"/fixtures/"`、`"/assets/"` 等绝对根路径；`public/` 原文（含夹具与地球贴图）与 `dist/` 逐字节一致。打开 `#compare` 后，工作台只呈现已发表的 `sweep-grid-altitude-ltan.json` 二维权衡矩阵。低饱和色阶只表示当前指标相对层次，最小与最大用中立极值标注，点选或键盘选中格子后下方详情条列出该点已发表原文。浏览器不重算。通过时打印 `demo bundle ok: … public files, … js, … css`，并另起一行打印 entry JS、CSS 与 `three-vendor` 的实际字节、预算上限和余量。不要把 `dist/` 提交进仓库。文件名里的内容哈希只属于当次构建。

没有 Node.js 的展示机或低配机器，可在仓库根用 Go 只读核验已经写出的演示包：`go run ./cmd/sat doctor --dist workbench/dist`。不传 `--all-presets`、`--dist` 和 `--pack` 时 `sat doctor` 输出与原先逐字节一致。`--dist` 核对 `index.html` 相对路径且不静态引用 `three-vendor`、`assets/` 不含 `.map`、上述三项体积预算（并报出实际字节），以及 `dist/fixtures/` 关键已发表夹具与仓库 `workbench/public/fixtures/` 逐字节一致。它不改演示包目录。已经写出离线权衡资料包时，可用 `go run ./cmd/sat doctor --pack /tmp/sso-trade-pack` 只读核验目录与清单、产物数与 SHA-256 完整性，以及诚实边界；也可与 `--dist` 组合。全部通过返回 0；任一检查项失败仍先打印完整报告，再返回非 0。这不是科学验收。

人工构建与议题核对时，在 `workbench/` 执行 `npm run build:demo`，`node --version` 应为 `v26.13.1`。退出码 0 只表示工程打包护栏通过，不表示科学验收。

把整个 `workbench/dist/` 目录交给任意静态 HTTP 服务。本机仍可用：

```bash
npm run preview
```

也可以把 `dist/` 放到站点根路径，或放到子路径例如 `/demo/`。打开子路径时地址要带末尾 `/`，例如 `http://127.0.0.1:8091/demo/`。展示机不需要 Go，也不需要 Vite 开发服务器。本次用 Node 内置 `http` 分别在 `127.0.0.1:8090/` 和 `127.0.0.1:8091/demo/` 提供 `dist/`。首屏夹具、`scheme-a.gltf`、`scheme-b.gltf` 和 `earth/land-ocean-ice-2048.jpg` 都是 HTTP 200。浏览器打开后仍显示顶栏「未验证」和「仿真」。

演示包不以阶段 F 退出或 SAT-REQ-007 满足为前置。输出仍是 simulated，科学状态仍是 unverified。方案 A 与方案 B 的冻结身份仍是 `sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92` 与 `sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f`。授权因素仍是三十项。

## 7. 何时再生夹具

普通人工构建停在上面几节。已提交的 `workbench/public/fixtures/` 直接给 `check-fixtures`、`npm run dev` 和 `npm run build` 使用。本次没有再生夹具，也没有改夹具字节。

只有命令行输出或方案变了、需要更新工作台显示的原文时，才在仓库根按 [workbench/README.md](../workbench/README.md)「重新生成夹具」一节的命令清单重定向到 `workbench/public/fixtures/`，然后在 `workbench/` 运行 `npm run write-fixture`。因素命令的说明也在根 README「第一切片命令」。本文不抄那一套命令。

`npm run write-fixture` 不在第 4 节的常规检查里。本次没有运行它。leiwu 那次也没有运行它，也没有改夹具字节。

## 常规人工构建不包含这些

- Qt。它可选且延后，不是主工作台，不在上面的命令里。
- 工作台运行时里的 Python，以及 `workbench/package.json` 的 npm scripts。本次读到的 scripts 是 `versions`、`postinstall`、`tsc`、`eslint`、`check-fixtures`、`check-unit`、`check-demo-bundle`、`write-fixture`、`dev`、`build`、`build:demo`、`preview`。其中没有 Python。
- `workbench/tools/rasterize-land-mask.py`。它是离线作者工具，必须留在工作台运行时和 npm scripts 之外。常规构建不运行它。
- FreeCAD 与 Blender。它们不是依赖，也不进入运行时。
- GitHub Actions。工程验证在本地或 Agent 环境执行。本文不恢复工作流，也不把 Actions 的检查状态当作这些步骤的结果。
- 科学验收。跑完本文的命令只说明这次工程构建和检查的退出码。SAT-REQ-007 仍未满足，阶段 F 仍未退出。输出仍是 simulated，科学状态仍是 unverified。

## 低配机器上的精简路径

这一节给内存、CPU、磁盘或网络紧张、并且可能没有管理员权限的人一条能走完的路：编出命令行，或在浏览器里打开工作台。本文没有在超低配机器上执行过这些步骤。leiwu 上的测量不表示那台机器是低配机器。

精简路径仍然使用仓库里的 `go test`、`tsc`、`eslint`、`check-fixtures` 和 `check-unit`。跑不动就停，并把没跑完的检查写成未通过。不要换成空测试或替身命令，也不要改 `package-lock.json`。

这一节仍然不运行 Qt、工作台运行时里的 Python、`workbench/tools/rasterize-land-mask.py`、FreeCAD、Blender、GitHub Actions、`npm run write-fixture` 和 `npm audit fix`。不要覆盖系统里的 Go 或 Node，也不要改用户级或机器级 PATH。

按这个顺序做。命令和已经记下的输出在对应的节里。

1. 按第 1 节取得仓库，并让这次克隆的 `core.autocrlf` 为 false。不需要管理员。
2. 按第 2 节准备 Go 1.27.4 和 Node.js 26.13.1。系统 Go 留在原地，由 GOTOOLCHAIN=auto 下载 go1.27.4。Node 用官方 zip 解压到自己能写的目录，只加到当前会话的 PATH。leiwu 上这两件事都这样做了，系统安装没有被换掉。
3. `go test ./...` 如果机器撑不住：不要跑。这一检查未通过。需要命令行二进制时，仍执行第 3 节的 `mkdir` 和 `go build -o build/sat ./cmd/sat`。构建退出码 0 只说明编出了文件，不说明测试通过。Windows 上这个文件没有 `.exe` 后缀。看用法时记住第 3 节的 PowerShell 捕获是空的；UTF-8 重定向读到的正文以「用法:」开头。
4. 要打开工作台时，第 4 节的命令都要真跑：`npm ci`、`npm run versions`、`npm run tsc`、`npm run eslint`、`npm run check-fixtures`、`npm run check-unit`。任何一条不是退出码 0 就停。不要运行 `npm audit fix`。
5. 第 5 节的 `npm run dev` 起来之后，在浏览器打开 http://127.0.0.1:5173/ 。用完结束该进程。不要同时开着预览服务器。2026-12-01 那次 Linux 核对曾经两个端口一起听着；低配机器上不要照那样同时开。
6. 第 6 节的 `npm run build` 和 `npm run preview` 可以不做。没做的时候，生产构建和预览未通过。页面从第 5 节打开。要把演示包拿到另一台只提供静态文件的机器时，在构建机执行第 6.1 节的 `npm run build:demo`（含 `check-demo-bundle`），再复制整个 `dist/`。
7. 不要运行 `npm run write-fixture`。已提交的 `workbench/public/fixtures/` 直接给检查和开发服务器用。

若仍要跑真正的测试，只是并行进程太多，可以试：

```bash
go test -p 1 ./...
```

这仍是仓库里的测试，不是跳过。本文没有测量这条命令的内存或耗时，也没有在 leiwu 上跑过。退出码不是 0 就是未通过。

`npm ci` 会在 `workbench/node_modules/` 写下锁定的依赖。这是打开工作台要占用的磁盘。本文没有记下这个目录的大小，也没有记下 Go 工具链下载或模块缓存的大小。磁盘满了就停。不要删夹具、方案或 `package-lock.json` 来腾地方。

网络慢时，工具链 zip、`GOTOOLCHAIN` 的下载和 `npm ci` 都会等网络。本文没有记录镜像站。官方地址连不上时，这次没有验证过的替代地址不要写进构建结果。

## 第七十轮工程收官（2026-12-26）

本节记录第七十轮收官时的工程核对，不改写上文 2026-12-01 的构建快照，也不改写第六十九轮收官记录。阶段一（PR #551 / `ecb4800`）把 `internal/application/scheme_diff.go` 拆到 **79** 行并新增 `scheme_diff_format.go`（**73** 行）与 `scheme_diff_load.go`（**120** 行），把 `run_accepted.go` 拆到 **108** 行并新增 `run_accepted_result.go`（**189** 行），把 `reference.go` 拆到 **120** 行并新增 `reference_format.go`（**63** 行）与 `reference_validate.go`（**89** 行）；上述 **8** 个 Go 文件均 ≤ **189** 物理行（`bufio.Scanner`）。阶段二（PR #553 / `e233419`）把 `workbench/src/render-compare.ts` 拆到 **155** 行并新增 `render-compare-key-delta.ts`（**111** 行），把 `workbench/src/ui/sweep-trend-chart-model.ts` 拆到 **34** 行并新增 `sweep-trend-chart-model-build.ts`（**165** 行）与 `sweep-trend-chart-model-types.ts`（**84** 行），把 `gltf-view.ts` 拆到 **166** 行并新增 `gltf-view-mount-load.ts`（**136** 行）与 `gltf-view-mount-lifecycle.ts`（**102** 行）；上述 **8** 个 TS 文件均 ≤ **166** 物理行；首屏预加载 JS **76,721 B**（`< 80,000 B`），主入口 JS **43,016 B**（`< 45,000 B`），主 CSS **42,086 B**（`<= 46,080 B`），懒加载 `three-vendor` **642,039 B**（`<= 716,800 B`）。阶段三（#554）把 `cmd/sat/repo_guards_test.go`（**643** → **140** 行）的历史轮次拆分登记迁至 `repo_round_splits_test.go`（**273** 行）与 `repo_round_splits_late_test.go`（**296** 行）并登记 `TestRound70StageSplitSourcesPresent`，把 `internal/application/sweep_test.go`（**668** 行）拆到 `sweep_test.go`（**333** 行）与 `sweep_test_more_test.go`（**344** 行）；`maxNonTestSourceLines` 仍为 **270**，最长非测试文件 `internal/application/trade_pack.go` **259** 行，最长工作台非测试 TS `workbench/src/ui/isl-export.ts` **244** 行。`gofmt -l .` 为空，`go vet ./...` 与 `go test -race -count=1 ./...` 通过。`go test -cover ./...` 显示 **19** 个 Go 包语句覆盖 **≥ 94.0%**（最低 `internal/models/environment` **93.1%**）。工作台 `npm run tsc`、`npm run eslint`、`npm run check-unit`、`npm run check-fixtures`、`npm run build:demo` 通过。`default-sso` 与 `6u-sso` 资料包的 `sat verify-pack` 均为 **52/52**，`sat doctor --dist workbench/dist --pack <dir>` 均为 **12/12**。命令行和工作台输出仍标记 simulated，科学状态仍是 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这不是科学验收。

## 第六十九轮工程收官（2026-12-26）

本节记录第六十九轮收官时的工程核对，不改写上文 2026-12-01 的构建快照，也不改写第六十八轮收官记录。阶段一（PR #545 / `db2a368`）把 `internal/application/trade_pack_spec.go` 拆到 **208** 行并新增 `trade_pack_spec_artifacts.go`（**71** 行），把 `internal/application/sweep_grid.go` 拆到 **147** 行并新增 `sweep_grid_axis.go`（**56** 行）与 `sweep_grid_validate.go`（**76** 行），把 `internal/models/ledger/ledger.go` 拆到 **103** 行并新增 `ledger_audit.go`（**103** 行）与 `ledger_compose.go`（**66** 行）；上述 **8** 个 Go 文件均 ≤ **208** 物理行（`bufio.Scanner`）。阶段二（PR #547 / `413a2f7`）把 `workbench/src/render-compare-sweep.ts` 拆到 **182** 行并新增 `render-compare-sweep-table.ts`（**78** 行），把 `workbench/src/ui/geometry-export.ts` 拆到 **115** 行并新增 `geometry-export-markdown.ts`（**142** 行），把 `workbench/src/ui/access-export-parse.ts` 拆到 **80** 行并新增 `access-export-parse-value.ts`（**52** 行）、`access-export-parse-csv.ts`（**201** 行）与 `access-export-parse-constants.ts`（**1** 行）；上述 **8** 个 TS 文件均 ≤ **201** 物理行；首屏预加载 JS **76,721 B**（`< 80,000 B`），主入口 JS **43,016 B**（`< 45,000 B`），主 CSS **42,086 B**（`<= 46,080 B`），懒加载 `three-vendor` **642,039 B**（`<= 716,800 B`）。阶段三（#548）将 `maxNonTestSourceLines` **300 → 270**，登记 **16** 个拆分文件于 `TestRound69StageSplitSourcesPresent`；最长非测试文件 `internal/application/scheme_diff.go` **262** 行。`gofmt -l .` 为空，`go vet ./...` 与 `go test -race -count=1 ./...` 通过。`go test -cover ./...` 显示 **20** 个 Go 包语句覆盖均 **≥ 93.1%**（**19** 个 **≥ 94.0%**，最低 `internal/models/environment` **93.1%**）。工作台 `npm run tsc`、`npm run eslint`、`npm run check-unit`、`npm run check-fixtures`、`npm run build:demo` 通过。`default-sso` 与 `6u-sso` 资料包的 `sat verify-pack` 均为 **52/52**，`sat doctor --dist workbench/dist --pack <dir>` 均为 **12/12**。命令行和工作台输出仍标记 simulated，科学状态仍是 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这不是科学验收。

## 第六十八轮工程收官（2026-12-26）

本节记录第六十八轮收官时的工程核对，不改写上文 2026-12-01 的构建快照，也不改写第六十七轮收官记录。阶段一（PR #539 / `23e08f9`）把 `internal/application/compare_zip.go` 拆到 **44** 行并新增 `compare_zip_ledger.go`（**130** 行）与 `compare_zip_rows.go`（**112** 行），把 `internal/models/imaging/sample.go` 拆到 **79** 行并新增 `sample_access.go`（**93** 行）与 `sample_eval.go`（**114** 行），把 `internal/models/imaging/build.go` 拆到 **189** 行并新增 `build_request.go`（**90** 行）；上述 **8** 个文件均 ≤ **189** 物理行（`bufio.Scanner`）。阶段二（PR #541 / `2b77557`）把 `workbench/src/ui/factors-export.ts` 拆到 **207** 行并新增 `factors-export-published.ts`（**60** 行），把 `workbench/src/render-tree.ts` 拆到 **91** 行并新增 `render-tree-controller.ts`（**171** 行），把 `workbench/src/access-view.ts` 拆到 **228** 行并新增 `access-view-mount-lifecycle.ts`（**106** 行）与 `access-view-mount-mesh.ts`（**69** 行）；上述 **7** 个文件均 ≤ **228** 物理行；首屏预加载 JS **76,721 B**（`< 80,000 B`），主入口 JS **43,016 B**（`< 45,000 B`），主 CSS **42,086 B**（`<= 46,080 B`），懒加载 `three-vendor` **642,039 B**（`<= 716,800 B`）。阶段三（#542）为 `internal/application`、`internal/adapters/gltf`、`cmd/sat` 与 `internal/models/environment` 补强单测，语句覆盖 **93.1%→94.0%**（**5332/5670**）、**93.2%→94.0%**（**110/117**）、**93.2%→96.2%**（**1035/1076**）与仍为 **93.1%**（**121/130**）。`gofmt -l .` 为空，`go vet ./...` 与 `go test -race -count=1 ./...` 通过。`go test -cover ./...` 显示 **19** 个 Go 包语句覆盖 **≥ 94.0%**，最低仍是 `internal/models/environment` 的 **93.1%**。工作台在 Node.js 22.24.0 下 `npm run tsc`、`npm run eslint`、`npm run check-unit`、`npm run check-fixtures`、`npm run build:demo` 通过；本次演示包首屏 JS **76,721 B**、主入口 JS **43,016 B**、主 CSS **42,086 B**、懒加载 `three-vendor` **642,039 B**。`default-sso` 与 `6u-sso` 资料包的 `sat verify-pack` 均为 **52/52**，`sat doctor --dist workbench/dist --pack <dir>` 均为 **12/12**。命令行和工作台输出仍标记 simulated，科学状态仍是 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这不是科学验收。

## 第六十七轮工程收官（2026-12-26）

本节记录第六十七轮收官时的工程核对，不改写上文 2026-12-01 的构建快照，也不改写第六十六轮收官记录。阶段一（PR #533 / `6162b22`）把 `internal/models/thermal/array_body.go` 从 **282** 行拆到 **56** 行并新增 `array_body_coupled.go`（**235** 行），把 `internal/application/report.go` 从 **281** 行拆到 **139** 行并新增 `report_types.go`（**91** 行）与 `report_compare_quantity.go`（**54** 行），把 `internal/application/doctor_checks.go` 从 **275** 行拆到 **124** 行并新增 `doctor_checks_fixture.go`（**159** 行）；上述 **7** 个文件均 ≤ **235** 行，AST 与 `go doc -all` 与拆分前一致。阶段二（PR #535 / `6288803`）把 `workbench/src/ui/launch-export.ts` 从 **274** 行拆到 **76** 行并新增 `launch-export-constants.ts`（**88** 行）、`launch-export-normalize.ts`（**31** 行）、`launch-export-markdown.ts`（**44** 行）与 `launch-export-csv.ts`（**62** 行），把 `workbench/src/export-view.ts` 从 **272** 行拆到 **61** 行并新增 `export-view-types.ts`（**41** 行）、`export-view-files.ts`（**53** 行）与 `export-view-resolve.ts`（**160** 行），把 `workbench/src/ui/coverage-export.ts` 从 **272** 行拆到 **19** 行并新增 `coverage-export-constants.ts`（**10** 行）、`coverage-export-markdown.ts`（**81** 行）与 `coverage-export-csv.ts`（**186** 行）；上述 **13** 个文件均 ≤ **186** 实际行，循环依赖 **0**；首屏预加载 JS **76,719 B**（`< 80,000 B`），主入口 JS **43,014 B**（`< 45,000 B`），主 CSS **42,086 B**（`<= 46,080 B`），懒加载 `three-vendor` **642,039 B**（`<= 716,800 B`）。阶段三（#536）为 `configs/packs`、`configs/schemes` 与 `internal/models/power` 补强单测，语句覆盖 **92.3%→100.0%**（**13/13**）、**92.3%→100.0%**（**13/13**）与 **92.5%→99.2%**（**253/255**，**≥ 94.0%**）。`gofmt -l .` 为空，`go vet ./...` 与 `go test -race -count=1 ./...` 通过。`go test -cover ./...` 显示 **20** 个 Go 包语句覆盖均 **≥ 93.1%**，最低是 `internal/application` 与 `internal/models/environment` 的 **93.1%**，`configs/packs` 与 `configs/schemes` 为 **100.0%**，`internal/models/power` 为 **99.2%**。工作台在 Node.js 26.13.1 下 `npm run tsc`、`npm run eslint`、`npm run check-unit`、`npm run check-fixtures`、`npm run build:demo` 通过；本次演示包首屏 JS **76,719 B**、主入口 JS **43,014 B**、主 CSS **42,086 B**、懒加载 `three-vendor` **642,039 B**。`default-sso` 与 `6u-sso` 资料包的 `sat verify-pack` 均为 **52/52**，`sat doctor --dist workbench/dist --pack <dir>` 均为 **12/12**。命令行和工作台输出仍标记 simulated，科学状态仍是 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这不是科学验收。

## 第六十六轮工程收官（2026-12-26）

本节记录第六十六轮收官时的工程核对，不改写上文 2026-12-01 的构建快照，也不改写第六十五轮收官记录。阶段一（PR #527 / `f274696`）把 `internal/core/scheme.go` 从 **289** 行拆到 **116** 行并新增 `scheme_assumptions.go`（**115** 行）与 `scheme_geometry.go`（**60** 行），把 `internal/application/doctor_dist.go` 从 **288** 行拆到 **114** 行并新增 `doctor_dist_budget.go`（**88** 行）与 `doctor_dist_fixtures.go`（**101** 行），把 `internal/models/thermal/thermal.go` 从 **287** 行拆到 **108** 行并新增 `thermal_heat.go`（**126** 行）与 `thermal_isolated.go`（**73** 行）；上述 **9** 个文件均 ≤ **126** 行。阶段二（PR #529 / `e971377`）把 `workbench/src/render-factors-section.ts` 从 **289** 行拆到 **195** 行并新增 `render-factors-tabs.ts`（**45** 行）、`render-factors-filter.ts`（**85** 行）与 `render-factors-actions.ts`（**83** 行），把 `workbench/src/ui/shortcut-help.ts` 从 **275** 行拆到 **202** 行并新增 `shortcut-help-bindings.ts`（**45** 行）与 `shortcut-help-focus.ts`（**39** 行），把 `workbench/src/ui/reference-eclipse-export.ts` 从 **274** 行拆到 **83** 行并新增 `reference-eclipse-export-parse.ts`（**79** 行）、`reference-eclipse-export-csv.ts`（**95** 行）与 `reference-eclipse-export-markdown.ts`（**45** 行）；上述 **11** 个文件均 ≤ **202** 行；首屏预加载 JS **76,719 B**（`< 80,000 B`），主入口 JS **43,014 B**（`< 45,000 B`），主 CSS **42,086 B**（`<= 46,080 B`），懒加载 `three-vendor` **642,039 B**（`<= 716,800 B`）。阶段三（#530）为 `internal/application` 补强单测，语句覆盖 **91.4%→93.1%**（**5276/5670**，**≥ 93.0%**）。`gofmt -l .` 为空，`go vet ./...` 与 `go test -race -count=1 ./...` 通过。`go test -cover ./...` 显示 **20** 个 Go 包语句覆盖均 **≥ 92.3%**，最低是 `configs/packs` 与 `configs/schemes` 的 **92.3%**，`internal/application` 为 **93.1%**。工作台在 Node.js 26.13.1 下 `npm run tsc`、`npm run eslint`、`npm run check-unit`、`npm run check-fixtures`、`npm run build:demo` 通过；本次演示包首屏 JS **76,719 B**、主入口 JS **43,014 B**、主 CSS **42,086 B**、懒加载 `three-vendor` **642,039 B**。`default-sso` 与 `6u-sso` 资料包的 `sat verify-pack` 均为 **52/52**，`sat doctor --dist workbench/dist --pack <dir>` 均为 **12/12**。命令行和工作台输出仍标记 simulated，科学状态仍是 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这不是科学验收。

## 第六十五轮工程收官（2026-12-26）

本节记录第六十五轮收官时的工程核对，不改写上文 2026-12-01 的构建快照，也不改写第六十四轮收官记录。阶段一（PR #521 / `d112523`）把 `internal/application/trade_pack_build.go` 从 **297** 行拆到 **173** 行并新增 `trade_pack_build_load.go`（**129** 行），把 `batch_compare.go` 从 **297** 行拆到 **115** 行并新增 `batch_compare_row.go`（**71** 行）与 `batch_compare_format.go`（**123** 行），把 `trade_pack_summary.go` 从 **293** 行拆到 **173** 行并新增 `trade_pack_summary_format.go`（**128** 行）。阶段二（PR #523 / `8541b1d`）把 `workbench/src/render-cases-view.ts` 从 **292** 行拆到 **140** 行并新增 `render-cases-export.ts`（**62** 行）、`render-cases-panel.ts`（**82** 行）与 `render-cases-keys.ts`（**24** 行），把 `render-view.ts` 从 **290** 行拆到 **150** 行并新增 `render-view-export.ts`（**48** 行）与 `render-view-secondary.ts`（**129** 行），把 `access-view-math.ts` 从 **290** 行拆到 **171** 行并新增 `access-view-math-geom.ts`（**72** 行）与 `access-view-math-place.ts`（**75** 行）；首屏预加载 JS **76,719 B**（`< 80,000 B`），主入口 JS **43,014 B**（`< 45,000 B`），主 CSS **42,086 B**（`<= 46,080 B`），懒加载 `three-vendor` **642,039 B**（`<= 716,800 B`）。阶段三（#524）加固 `cmd/sat/repo_workbench_guards_test.go`（**435** 行），使 `for await (...) /regex/` 按正则字面量扫描，同时 `await (a + b) / c` 仍按除法；并为 `internal/adapters/gltf` 补强单测，语句覆盖 **90.6%→93.2%**。`gofmt -l .` 为空，`go vet ./...` 与 `go test -race -count=1 ./...` 通过。`go test -cover ./...` 显示 **20** 个 Go 包语句覆盖均 **≥ 90%**，最低是 `internal/application` 的 **91.4%**，`internal/adapters/gltf` 为 **93.2%**。工作台在 Node.js 22.24.0 下 `npm run tsc`、`npm run eslint`、`npm run check-unit`、`npm run check-fixtures`、`npm run build:demo` 通过；本次演示包首屏 JS **76,719 B**、主入口 JS **43,014 B**、主 CSS **42,086 B**、懒加载 `three-vendor` **642,039 B**。`default-sso` 与 `6u-sso` 资料包的 `sat verify-pack` 均为 **52/52**，`sat doctor --dist workbench/dist --pack <dir>` 均为 **12/12**。命令行和工作台输出仍标记 simulated，科学状态仍是 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这不是科学验收。

## 第六十四轮工程收官（2026-12-26）

本节记录第六十四轮收官时的工程核对，不改写上文 2026-12-01 的构建快照，也不改写第六十三轮收官记录。阶段一（PR #515 / `06c3795`）把 `workbench/src/render-access.ts` 从 **300** 行拆到 **184** 行并新增 `render-access-helpers.ts`（**120** 行），把 `workbench/src/styles/states-responsive.css` 从 **393** 行拆到 **259** 行并新增 `styles/responsive.css`（**134** 行）；主 CSS **42,086 B** 逐字节一致，首屏 JS **76,850 B**、主入口 JS **43,145 B** 不变。阶段二（PR #517 / `9b8ad60`）用 `check-unit-pure-parse.ts`（**212** 行）与 `check-unit-pure-display.ts`（**240** 行）直接覆盖 **9** 个原先没有直接单测的纯逻辑工作台模块，并接入 `npm run check-unit`（**209** 条断言）。阶段三（#518）加固 `cmd/sat/repo_workbench_guards_test.go`（**426** 行），使 `if` / `while` / `for` / `with (...) /regex/` 与 `satisfies /regex/` 按正则字面量扫描。`gofmt -l .` 为空，`go vet ./...` 与 `go test -race -count=1 ./...` 通过。`go test -cover ./...` 显示 **20** 个 Go 包语句覆盖均 **≥ 90%**，最低是 `internal/adapters/gltf` 的 **90.6%**。工作台在 Node.js 26.13.1 下 `npm run tsc`、`npm run eslint`、`npm run check-unit`、`npm run check-fixtures`、`npm run build:demo` 通过；本次演示包首屏 JS **76,850 B**、主入口 JS **43,145 B**、主 CSS **42,086 B**、懒加载 `three-vendor` **642,039 B**。`default-sso` 与 `6u-sso` 资料包的 `sat verify-pack` 均为 **52/52**，`sat doctor --dist workbench/dist --pack <dir>` 均为 **12/12**。命令行和工作台输出仍标记 simulated，科学状态仍是 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这不是科学验收。

## 第六十三轮工程收官（2026-12-26）

本节记录第六十三轮收官时的工程核对，不改写上文 2026-12-01 的构建快照。阶段一（PR #509 / `85b5b00`）把 `internal/models/environment` 提到 **93.1%**、`internal/models/geometry` 提到 **99.2%**、`internal/adapters/atomicfile` 提到 **95.7%**。阶段二（PR #511 / `fc21f90`）把 `internal/application` 提到 **91.4%**。`go test -cover ./...` 显示 **20** 个 Go 包语句覆盖均 **≥ 90%**，最低是 `internal/adapters/gltf` 的 **90.6%**。阶段三（#512）在 `cmd/sat/repo_workbench_guards_test.go` 新增 `TestWorkbenchSourcesContainNoLintOrTsSuppressions`。`gofmt -l .` 为空，`go vet ./...` 与 `go test -race -count=1 ./...` 通过。工作台在 Node.js 26.13.1 下 `npm run tsc`、`npm run eslint`、`npm run check-unit`、`npm run check-fixtures`、`npm run build:demo` 通过；本次演示包首屏 JS **76,850 B**、主入口 JS **43,145 B**、主 CSS **42,086 B**、懒加载 `three-vendor` **642,039 B**。`default-sso` 与 `6u-sso` 资料包的 `sat verify-pack` 均为 **52/52**，`sat doctor --dist workbench/dist --pack <dir>` 均为 **12/12**。命令行和工作台输出仍标记 simulated，科学状态仍是 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这不是科学验收。

## 相关文档

- 根 [README.md](../README.md)：技术基线和第一切片命令。
- [workbench/README.md](../workbench/README.md)：工作台命令和夹具再生清单。
- [阶段路线图](ROADMAP.md)：阶段 F 与 SAT-REQ-007 的退出条件。写入构建步骤不改变那些条件。
