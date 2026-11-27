# Agent 协同入口

工程目标为民用科研、教育与原型系统验证。产品定位、第一切片和工作规则见 docs/ROADMAP.md 与 docs/REQUIREMENTS.md。所有 Agent 先读 README、REQUIREMENTS、ARCHITECTURE、DATA_CONTRACT、ROADMAP；任务涉及工作台时再读 docs/WORKBENCH.md，然后核对任务范围。

- 角色：产品负责人界定需求与阶段门，研究员核对论文和数据，物理架构师出模型合同，Go 开发者按编号实现物理核心、命令行与可复算实验，TypeScript 开发者由 prototype/ 演进浏览器工作台，执行者记录命令与真实结果，独立评审员核对公式和科学证据。
- 已确认技术基线：物理核心、命令行和可复算/可回放实验使用 Go 1.27.4（`go.mod` 的 `go` 行。与之相同的 `toolchain` 行不重复写入，否则这一版 Go 的默认 `go test` 会在测试前退出）；浏览器工作台使用 TypeScript 7.0.2，并以 ESLint 10.15.0 检查（`workbench/package.json`），由当前 prototype/ HTML 界面演进而来。主数值求解路径在 Go。第一切片已有未验证的方案估算、命令行差值和 glTF 导出；工作台界面尚未实现。几何权威是带单位的参数化方案，不是 glTF、`.blend` 或 Three.js 场景图。FreeCAD 与 Blender 不进入主栈。C++20、CMake/CTest、Qt 6 不再作为拟议基线；Qt 可选且延后，不是主工作台。内部单位为 SI。第一切片的单位、坐标与时间合同见 docs/DATA_CONTRACT.md：节点地方时是升交点地方时 LTAN（方案里的词是 ltan），不再标 pending；LTDN 保留定义，但不是方案输入。该合同不是科学核对。任何状态或力、能量端口写明参考系、作用点、单位和所有者。
- 参数来源类别为 official_spec、measured、calibrated、estimated、assumed；缺失明确登记。需要数据时先用公开来源，包括 docs/references/ 与 docs/REFERENCES.md 已登记项。公开检索后仍不可得时，计算得到的仿真数据可以进入实验，但必须在数据文件、元数据和界面中标为 simulated。simulated 不得记为 measured 或 calibrated，不得当作验证参考。
- 单元测试、复算一致、独立模型意见、科学验证分别记录。科学验收（阶段 F、SAT-REQ-007）不是阶段 C 或第一切片的开发门；早期实现可以在模型未验证时推进。界面和已登记来源在实际核对前保持未验证。禁用虚构实测、把仿真写成测量、放宽未经批准的门槛或重复使用校准集为独立验证集。
- 任务和状态记在本仓库 GitHub issues。文档提及某议题，不因此关闭它。
- 提交源代码、配置与少量证据摘要。论文原件、数据包、大型轨迹按许可和仓库政策决定储存位置。禁止凭据或私人数据进入仓库或日志。
- 多 Agent 使用独立分支、明确派发编号和固定源码身份；同一文件单一写者。正式构建、验证须依据实际环境，未经审查的科学结论不得写成完成。
- 不得因 GitHub Actions 构建失败、账单、runner 或检查状态而暂停、退出或等待任务。拉取请求在 `mergeable` 为真时可以合并，即使 `mergeable_state` 为 unstable，或检查缺失、失败。不把 Actions 当作合并门。本地仍用已锁定工具版本自行运行 `go test ./...` 与工作台的 `npm run tsc`、`npm run eslint`、`npm run check-fixtures` 做工程验证；云端 Actions 不是门。
- 用户提供的论文和数据先登记到 docs/REFERENCES.md，再形成编号需求、设计合同、证据卡。不要通过代码自动改变既定验收要求。
- 当问题涉及数值方法、物理模型参数、算法选择或领域标准时，先搜索并阅读相关权威性论文/标准（优先公开来源与已登记的 docs/REFERENCES.md、docs/references/），再给出方案；所获文献在早期仍非已验收科学输入，不得发明哈希或将论文数值写成已验证。常规 API 用法与语法问题直接基于代码库和文档解决，不触发论文检索。
- 以后启动任务时按困难程度分配模型，不得开启 Fast。紧凑或低复杂度工作使用 Composer 2.5（`composer-2.5`，`fast=false`）；中等或高复杂度工程工作使用 Grok 4.7（`grok-4.7`，`fast=false`），更难的任务提高 Grok 推理强度。不得将模型留空，不得开启 Fast；除非另行要求，不得更改已在运行任务的模型。
