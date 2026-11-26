# 数字卫星 · Satellite Lab

独立的民用卫星科研与教学数字孪生工程。当前处于 **原型和总体架构设计阶段**，目标是用可追溯的物理模型和输入，支持系统方案比较及可重复的科学验证。

## 当前交付

- [交互原型](prototype/index.html)：浏览器打开即可，可切换系统/子系统/实验/证据，编辑假设参数及预演运行状态。
- [视觉规范](DESIGN.md)：组件、布局，以及由该 HTML 原型演进的 TypeScript 浏览器工作台。
- [需求草案](docs/REQUIREMENTS.md)、[总体架构](docs/ARCHITECTURE.md)、[数据合同](docs/DATA_CONTRACT.md)。
- [阶段路线图](docs/ROADMAP.md)；[论文与数据登记](docs/REFERENCES.md)；[证据登记](docs/evidence/README.md)。公开来源的可再分发文件和 SHA-256 清单在 [docs/references/](docs/references/README.md)。这些登记尚未用作科学验证。

网页无外部服务依赖、没有真实卫星求解器。界面样例值、资产和播放数据属于产品交互示意，科学验证状态为未验证。

## 技术基线

已确认：物理核心、命令行和可复算/可回放实验使用 Go；浏览器工作台继续使用 TypeScript，并以 ESLint 检查，由当前 prototype/ HTML 界面演进而来。主数值求解路径在 Go。C++20、CMake/CTest 与 Qt 6 不再作为拟议基线。Qt 可选且延后，不是主工作台。

仍保持与语言无关的架构原则：物理核心与界面隔离、显式端口和单位、冻结配置、失败原子性（拒绝的试步不提交），以及基于命令行的回放与复算。

后续将根据所有者提供的论文、数据及预期应用场景冻结要求、坐标/时间约定、模型适用域和验收门槛，再按上述基线实现 Go 核心与 TypeScript 工作台。
