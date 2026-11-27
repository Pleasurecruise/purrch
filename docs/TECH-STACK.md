# 技术栈与选型理由

本文记录 Purrch 为什么选这套技术栈、放弃了哪些方案，以及每项选择的风险和退路。所有版本和能力都在 2026-11-27 核实过，后续如有变化，直接改写本文，不追加修订记录。

## 结论

| 层 | 选择 |
|---|---|
| 桌面框架 | [MyGo](https://github.com/egoist/mygo)（Go），使用 Web 前端模式 |
| 宠物渲染 | 分层 SVG，由 `requestAnimationFrame` 循环直接写 transform |
| 前端框架 | Solid 2 + Vite |
| 交互组件 | Vercel Labs UI SDK（`@ui-sdk/solid`），只用于设置界面 |
| 全局键盘监听 | MyGo 原生模块，macOS 上用 Swift 调 `CGEventTap` |
| AI 编程助手状态 | Go 侧本机 HTTP 服务接收 hook，必要时监听会话日志 |
| 首发平台 | macOS 12+（Apple Silicon 与 Intel） |

## 先看三个参考项目

做这个项目之前，拆解了三个同类产品。它们的差别决定了 Purrch 的取舍。

| | Comnyang 0.2.3 | BongoCat v2 | Codex Pets |
|---|---|---|---|
| 框架 | Electron 28 | 纯 Rust：GPUI 画设置界面，猫的窗口用 NSPanel + Metal | Codex 应用内置功能 |
| 猫怎么动 | 程序化 SVG：代码实时移动、变形各图层 | Live2D 网格变形，驱动模型参数 | 逐帧雪碧图：8 × 11 格，73 帧 |
| 视线跟随 | 四层视差，连续 | 模型参数绑定，连续 | 16 个方向的预画帧，离散 |
| 加一个新动作 | 写代码 | 在 Cubism Editor 里给模型补动作 | 重新生成雪碧图 |
| 安装体积 | 274 MB（Electron 220 MB，ffmpeg 43 MB） | DMG 10.9 MB | 不适用 |

Purrch 要的是 Comnyang 那种细腻程度，但不想要它的体积；想要 BongoCat 的工程结构，但不想背 Live2D 的建模成本。所以选择：**系统 WebView + 程序化 SVG**。

## 桌面框架：MyGo

### 为什么选它

桌宠对窗口的要求很特殊。下表列出 MyGo 文档里对应的能力（见 `docs-zh/windows.md`、`docs-zh/native.md`、`docs-zh/app.md`）。

| 桌宠需要 | MyGo 提供 |
|---|---|
| 透明、无边框、无阴影 | `Transparent`、`Frameless`、`DisableShadow` |
| 始终置顶 | `AlwaysOnTop` |
| 猫身上能点，空白处穿透 | `SetInputRegion`：只让指定区域接收点击，其余穿透；另有 `IgnoreMouseEvents` |
| 全屏应用上方也可见 | 应用设为 `ActivationPolicyAccessory` 后调用 `SetVisibleOnAllWorkspaces` |
| 不在 Dock 显示 | `ActivationPolicyAccessory` |
| 读取全局鼠标位置 | `mygo.Screen.CursorScreenPoint()` |
| 引导用户开权限 | 官方 `permissionflow` 插件：辅助功能、屏幕录制、输入监控 |
| 托盘、全局快捷键、自动更新、打包签名 | 内置 |

另外几个因素：

- **体积**：使用系统 WebView（macOS 上是 WKWebView），不自带浏览器内核，量级和 Tauri 相当。
- **纯 Go、不需要 cgo**：可以交叉编译，后端逻辑（状态机、hook 服务、日志监听）用 Go 写起来很直接。
- **`SetInputRegion` 是关键优势**：Electron 要靠 `setIgnoreMouseEvents(true, { forward: true })` 加轮询，Tauri 要自己根据鼠标位置反复切换穿透状态。MyGo 可以直接声明"这块区域接收点击"。

### 风险

- **项目很新**：2026-09-26 建仓，当前版本 v0.10.0（2026-11-17），约 180 个未关闭 issue，API 还在变。
- **原生模块是实验性的**：文档明确写"可能在任意发布版本中出现破坏性变化"。而全局键盘监听正好要靠它。
- **透明窗口里的 WebView 行为没有现成案例**：没找到用 MyGo 做透明悬浮窗口的公开项目。

### 退路

P0 阶段专门验证上述风险（见 [PLAN.md](PLAN.md#p0-可行性验证)）。如果 MyGo 不行，退到 **Tauri 2**：

- 前端代码（Solid + SVG）原样保留，只替换宿主。
- BongoCat v1 已经证明 Tauri 能做透明、置顶、穿透的桌宠。
- 全局键盘用 Rust 的 `rdev` 或直接调 `CGEventTap`。

### 放弃的方案

- **Electron**：Comnyang 的 274 MB 里有 220 MB 是 Electron 本身。对一个常驻后台的小工具，这个体积和内存占用不划算。
- **GPUI**：能画静态 SVG 图标，但没有 DOM，也没有 CSS 和 JS 动画；每一帧都得自己算变换、再交给 `resvg` 之类重新光栅化。透明悬浮窗口也没有现成支持，BongoCat v2 用了 GPUI，但猫的窗口还是另写了 NSPanel + Metal（见其 ADR-0003）。
- **原生 Swift / AppKit**：渲染上限最高，但放弃了跨平台，也放弃了 Web 生态里成熟的 SVG 动画能力。

## 宠物渲染：分层 SVG

### 为什么不用 Live2D

- 每加一个新动作都要在 Cubism Editor 里建模，个人项目维护不动。
- 还要引入 Cubism Core 的 FFI 和单独的 GPU 渲染路径，正是 BongoCat 离开 WebView 的原因。

### 为什么不用逐帧雪碧图

- 视线跟随只能做成离散方向。Codex Pets 是 16 个方向，看起来是"跳着转"。
- 每加一个动作都要重新出图。
- 适合 AI 生成美术，但不适合需要连续、可调参数的动作。

### 分层 SVG 的做法

- 猫按语义拆成图层，例如身体、脸、眼睛、左右瞳孔、耳朵、尾巴、四条腿，每层一个固定的 `id`。图层规范见 [PLAN.md](PLAN.md#美术与图层规范)。
- 动作就是改这些图层的 `transform`、透明度和少量路径。
- 视线跟随用分层视差：不同图层朝鼠标方向偏移的幅度和跟随速度不同，眼睛动得多、身体动得少，层与层之间的速度差就产生了"转头看你"的立体感。
- 美术用矢量，绕开像素画这个短板。

## 前端：Solid 2 + Vite

### 为什么不是 Svelte

不是非用 Svelte 不可。MyGo 文档写明不限制前端工具：开发时给一个可加载的 URL，构建时给一个产物目录就行。新项目默认的是 TypeScript + Vite。

选 Solid 2 的理由：

- **细粒度响应式，没有虚拟 DOM**：桌宠的状态变化很频繁（鼠标、按键、AI 状态），Solid 只更新真正变化的节点。
- **和我其他项目统一**：vesper-cloud 也在 Solid 上，之前就计划迁到 Solid 2 + UI SDK。
- **之前的阻碍在这里不存在**：vesper-cloud 升不了 Solid 2，是因为 Void 框架的 `@void/solid` 只支持 Solid 1，难点在 SSR 和 islands 延迟水合。Purrch 是纯客户端单页应用，没有 SSR，也不用 Void。

### 当前版本状态（2026-11-27）

| 包 | 版本 | 说明 |
|---|---|---|
| `solid-js`、`@solidjs/web` | 2.0.4 | 2.0.0 于 2026-11-17 正式发布 |
| `vite-plugin-solid` | 3.0.0-next.27 | 支持 Solid 2 的 3.x **仍是预发布**；正式版 2.11.x 只支持 Solid 1 |
| `@ui-sdk/solid`、`@ui-sdk/core` | 0.1.0-beta.17 | **仍是 beta**，peer 依赖要求 Solid 2 |

### 使用规则

- **动画循环不走响应式**：`requestAnimationFrame` 里直接写 SVG 元素的 `transform`，不通过 signal。Solid 2 的更新是批量的，`set` 之后要到下一个微任务才能读到新值，放进逐帧循环会引入不必要的延迟和调度开销。
- **响应式只管"状态"**：当前行为（睡觉、打字、AI 思考中等）、设置项、面板开关用 signal；"这一帧瞳孔偏移多少"不用。

## 交互组件：Vercel Labs UI SDK

- UI SDK 是 headless 交互行为库，负责键盘操作、焦点管理、关闭逻辑和 ARIA，不带样式。注意它不是 Vercel AI SDK。
- **只用在设置界面和菜单**：对话框、下拉框、开关、标签页等。宠物窗口里不用任何组件库。
- 样式自己写，跟随系统强调色（MyGo 通过 `--mygo-accent` CSS 变量提供）。
- **退路**：如果 `@ui-sdk/solid` 的 beta 版有问题，可以改用只依赖 `@ui-sdk/core` 的 `@ui-sdk/web` 自定义元素，或者设置界面先手写。

## 全局键盘监听：MyGo 原生模块

- MyGo 没有内置全局键盘监听，需要写一个原生模块：在 Go 里声明接口，用 Swift 实现，内部调 `CGEventTap`。
- 需要用户授予"输入监控"权限，用 `permissionflow` 引导。
- **隐私边界**：原生模块只向 Go 侧报告"有一次按键""按下或松开"，外加少数几个特殊键（空格、回车、退格、Esc）。字母、符号和输入内容从一开始就不读取。这一条借鉴 BongoCat v2 插件协议的做法：键位信息在最底层就丢掉，后面的任何代码都拿不到。

## AI 编程助手状态

- Go 侧在 `127.0.0.1` 上起一个只监听本机的 HTTP 服务。
- 给 Claude Code、Codex 等注册 hook：hook 命令把事件名、session ID、工作目录 POST 过来。可以直接用一行 `curl`，不依赖 Node。
- 作为补充，可以监听 `~/.claude/projects/*.jsonl` 和 `~/.codex/sessions`，只读取消息类型、是否调用了工具、`stop_reason`，用来推断"思考中""工作中""完成""等待输入"。
- **不读取也不保存对话内容。**
- **卸载**：Comnyang 的教训是直接删除应用不会移除 hook。Purrch 在设置里提供"移除所有 hook"，并在文档里写明卸载步骤。

## 工具链

- Go 和 Bun 用 mise 管理，与本机其他项目一致。
- MyGo 新项目默认用 Bun 跑前端脚本（`devCommand`、`buildCommand`）。是否换成 pnpm，在 P0 阶段确认：如果 MyGo 的代码生成或打包依赖 Bun，就保留 Bun。
- 代码检查和测试的具体工具，在项目脚手架建立时确定，并写入 README。
