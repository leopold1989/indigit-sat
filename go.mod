// 开发工具链锁定为 Go 1.27.4。2026-11-26 取自 https://go.dev/VERSION?m=text 的当前稳定版 go1.27.4。
// 与 go 行相同的 toolchain 指令会被这一版 Go 删去；留着它时，默认的 go test 会在进入测试前退出。
// 版本锁定就是下面的 go 行。TypeScript 与 ESLint 的锁定仍在 workbench/package.json。
module github.com/leopold1989/indigit-sat

go 1.27.4
