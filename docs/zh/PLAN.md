# 计划

Purrch 是一只住在桌面上的猫。你打字它就跟着敲，你晃鼠标它会扑，你走开它就睡觉，AI
编程助手在思考、干活或等你时，它也会有反应。

| 文档 | 内容 |
|---|---|
| [BEHAVIORS.md](BEHAVIORS.md) | 姿态、交互、时长 |
| [PLUGINS.md](PLUGINS.md) | 插件进程和协议 |
| [ARCHITECTURE.md](ARCHITECTURE.md) | 模块、边界、消息类型 |
| [TECH-STACK.md](TECH-STACK.md) | 技术选择及理由 |
| [DESIGN.md](DESIGN.md) | 美术、图层、动效规则 |
| [TESTING.md](TESTING.md) | 测试方式和每类测试证明什么 |
| [STYLEGUIDE.md](STYLEGUIDE.md) | 代码风格 |

英文文档是源文件，中文版与之保持一致。

## 规则

- 行为以 [BEHAVIORS.md](BEHAVIORS.md) 为准。与基线不同的地方列在它的“分歧”一节。
- 新交互写进它的“扩展”一节，不改基线数值，不占用基线的触发方式，缓动和节奏风格保持一致。
- 插件遵循 [PLUGINS.md](PLUGINS.md)：协议版本 1、清单、权限、视图模型、签名目录。
- 内置美术仅供私人使用（[DESIGN.md](DESIGN.md#角色)）。代码和音效是我们自己的。

## 目标

- 动作每帧计算，不是播放固定片段。
- 交互有生气，并且能继续加。
- 外观可换：内置样式（分层或精灵）和用户自制样式。
- 对 Claude Code、Codex 等 AI 编程助手有反应。
- 在 macOS、Windows、Linux 上运行，各平台做到它允许的程度（[TECH-STACK.md](TECH-STACK.md#平台)）。
- 下载小、内存低，可以整天开着。
- 隐私：不读按键内容，不读对话内容。

## 不做的事

- Live2D。每加一个动作都要在 Cubism Editor 里做（[TECH-STACK.md](TECH-STACK.md#猫的绘制分层-svg-美术)）。
- 账号、付费、云同步、统计。所有数据留在本机。
- 录屏。需要几十 MB 的 ffmpeg。

## 已有功能

- 悬浮窗口：透明、置顶，除了猫本身，点击都会穿透。全局键鼠由纯 Go 的 `inputhook` 提供。托盘。
- [BEHAVIORS.md](BEHAVIORS.md) 里的全部基线交互、表面（下落、在窗口顶上行走、在窗口间跳跃）和扩展。
- 四个形象：分层像素猫，以及精灵角色月薪猫、Clawd、Capoo。每个形象都能演出每个 act（[DESIGN.md](DESIGN.md#猫的样式)）。用户可以从文件夹添加样式。
- AI 编程助手：Claude Code 和 Codex 的 hook，在设置或右键菜单里开关，移除后不留痕迹（[ARCHITECTURE.md](ARCHITECTURE.md#hook-的安装与清理)）。
- 对话气泡、提醒、番茄钟。
- 插件：宿主、Go SDK 和签名目录。已启用的插件随应用启动；设置窗口里没有插件页。
- 设置窗口：样式、开机启动、声音、编程助手、权限。
- 由 CI 发布：签名，macOS 公证，自动更新。

macOS 由人工检查。Windows、X11、Wayland 在 CI 里能编译并通过单元测试。CI 证明不了的部分在[手动清单](TESTING.md#手动清单)里。

## 决策记录

重大技术决策以编号 ADR 写在 `docs/adr/`：背景、决定、后果。文档只描述现状：行为变了就重写对应小节，不追加说明。

## 已定问题

- 图层：每个样式每个姿态一个 SVG；加载时每个 `<g id>` 组成为一层，组之间的美术成为小 SVG，渐变、遮罩和颜色槽都能保留。拎起时悬挂的身体逐层移动（[ADR-0001](adr/0001-layered-svg.md)）。
- 目录只收录 Purrch 自己的插件。任何协议 v1 插件都能运行，`tools/plugincheck` 可以检查它，但要收录就得重新打包、重新签名（[ADR-0003](adr/0003-plugin-catalog.md)）。
