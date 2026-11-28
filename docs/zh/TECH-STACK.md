# 技术选型

用什么、不用什么、选错了怎么办。2026-11-27 核对。有变化就改写这份文档，不要追加。

## 概要

| 部分 | 选择 |
|---|---|
| 应用 | [MyGo](https://github.com/egoist/mygo)，Go |
| 猫和设置窗口 | MyGo 原生 UI，没有 WebView |
| 画猫 | 分层的 SVG 美术，每帧用 `Painter` 变换移动 |
| 全局按键和鼠标 | `inputhook`，纯 Go 包：`purego`、`x/sys/windows`、`xgb`、`go-evdev` |
| lint、格式化、开发工具 | `golangci-lint` v2（lint + gofumpt/goimports），Go 的 `tool` 指令，用 `mise` 固定版本 |
| AI 编程助手状态 | 本机 HTTP 服务接 hook，再加会话日志 |
| 插件 | 独立进程，用插件协议第 1 版 |
| 平台 | macOS 12+、Windows 10/11、Linux（X11 和 Wayland）；x64 和 ARM64 |

全部是 Go。没有 JavaScript、TypeScript 或 Rust 代码：app 按 MyGo 的原生模板组织，配置在 `app/mygo.json`，MyGo CLI 是 Go 工具（[ADR-0004](../adr/0004-native-scaffold.md)）。只有退到 Web 前端时才会写 TypeScript（见[退路](#退路)）。

行为按 [BEHAVIORS.md](BEHAVIORS.md)，插件按 [PLUGINS.md](PLUGINS.md)。见 [PLAN.md](PLAN.md#规则)。

## 平台

第一版三个平台都支持。MyGo 能为每个平台构建和打包，它的文档讲点击穿透窗口时用的例子就是桌宠，覆盖三个平台。

| | macOS | Windows | Linux X11 | Linux Wayland |
|---|---|---|---|---|
| 透明、置顶、不进任务栏 | 可以 | 可以 | 可以 | 需要合成器支持 layer shell（KDE Plasma、Sway、Hyprland、COSMIC）并装了 `libgtk-layer-shell`。GNOME 不行 |
| 盖在全屏应用上 | 可以（辅助应用 + 所有工作区） | 置顶窗口；盖不住独占全屏的游戏 | 可以 | 有 layer shell 就可以 |
| 猫以外的地方点击穿透 | 可以 | 可以（MyGo 内部每 15.6 ms 查一次） | 可以（SHAPE 扩展） | 可以（输入区域） |
| 全局按键和鼠标按键 | 通过 `purego` 用 `CGEventTap`，要输入监控权限 | 底层钩子，不要权限 | 通过 `xgb` 用 XRecord | 通过 `go-evdev` 读 evdev，用户要在 `input` 组里 |
| 其他窗口的边（用于行走） | `CGWindowListCopyWindowInfo`，读位置不要权限 | `EnumWindows` + DWM 边框 | 通过 `xgb` 读 `_NET_CLIENT_LIST` | 读不到；只用屏幕边和 Dock/任务栏 |
| 视线需要的鼠标位置 | 可以 | 可以 | 可以 | 拿不到全局位置。只有鼠标在猫身上时视线才跟随 |

Linux 用同样的数值，减去表里说做不到的部分。

## 几种做法的比较

桌宠常见的三种做法：

| | SVG 图层 | Live2D | 精灵图 |
|---|---|---|---|
| 技术 | Electron | Rust：设置用 GPUI，猫用 NSPanel + Metal | 宿主应用的一部分 |
| 猫怎么动 | 代码移动、弯曲 SVG 图层 | Live2D 模型参数 | 精灵图，8 × 11 格，73 帧 |
| 视线 | 四层，连续 | 模型参数，连续 | 16 个固定方向 |
| 加动作要 | 写代码 | 在 Cubism Editor 里建模 | 重画精灵图 |
| 大小 | 安装后 274 MB（Electron 220 MB，ffmpeg 43 MB） | DMG 10.9 MB | — |

我们想要 SVG 图层的动作，不要 Electron 的体积；想要进程隔离的插件，不要 Live2D。所以：代码驱动分层 SVG 美术，原生绘制。

## 应用：MyGo

### 为什么

桌宠要很多特殊的窗口行为，MyGo 都有（`docs-zh/windows.md`、`docs-zh/native.md`、`docs-zh/app.md`）：

| 需要 | MyGo API |
|---|---|
| 透明、无边框、无阴影 | `Transparent`、`Frameless`、`DisableShadow` |
| 置顶 | `AlwaysOnTop` |
| 点猫给猫，其他地方穿透 | 猫上用 `HitTest`；窗口上用 `SetInputRegion`、`IgnoreMouseEvents` |
| 盖在全屏应用上 | `SetVisibleOnAllWorkspaces` + `ActivationPolicyAccessory` |
| 不显示 Dock 图标 | `ActivationPolicyAccessory` |
| 任意位置的鼠标坐标 | `mygo.Screen.CursorScreenPoint()` |
| 申请权限 | `permissionflow` 插件（辅助功能、屏幕录制、输入监控） |
| 托盘、快捷键、更新、打包、签名 | 自带 |

另外：

- 小：UI 是 MyGo 自己画的，没有浏览器引擎。
- 纯 Go，不用 cgo。从逻辑到绘制一种语言。
- `HitTest` 直接给出点击区域。Electron 要 `setIgnoreMouseEvents(true, { forward: true })` 加轮询；Tauri 要随鼠标移动切换穿透。

### 风险

- 很新：2026-09-26 创建，2026-11-17 发 v0.10.0，约 180 个未关 issue，API 还在变。
- 没找到用 MyGo 原生 UI 做悬浮窗口的公开项目。

### 退路

如果 MyGo 原生 UI 不再够用：

1. MyGo 加系统 WebView 里的 Web 前端，用 TypeScript 写（Solid 2 + Vite）。宿主、状态机、`inputhook` 不变，只重写绘制。
2. Tauri 2 加同样的前端。Tauri 能做透明、置顶、点击穿透的桌宠。输入改用 Rust（`rdev`）。

### 不选

- Electron：274 MB 的安装里有 220 MB 是它。整天开着的东西太大了。
- GPUI：为编辑器类应用设计；桌宠只会用它做设置，猫要画在单独的 NSPanel + Metal 窗口里。
- Swift / AppKit：控制力最强，但只有 macOS。
- 用 Swift 原生模块做输入：只有 macOS。
- 用 Rust 原生模块（`rdev`）做输入：能用，但多一种语言、多一个 cargo，还要用 MyGo 标着实验性的原生模块。纯 Go 能做同样的事。

## UI：MyGo 原生 UI

### 为什么不用 Web 前端

最初的方案是在 WebView 里用 Solid 2 + Vercel Labs UI SDK。原生 UI 更简单：

- 一种语言。没有 Vite，没有 npm 依赖树，没有生成的 TypeScript 绑定，没有 Go 和页面之间的桥。
- 不稳定的东西少。Web 方案要用 `vite-plugin-solid` 3.x（预发布）和 `@ui-sdk/solid`（beta），还叠在一个很新的宿主上。
- 绘制 API 够画猫（见下表），原生控件够做设置。

失去的是 Web 的动画和 SVG 工具，以及现成的组件库。分层视线、弹簧、晃动检测都是普通数学，可以直接搬。

### 用到的绘制功能

来自 `docs-zh/ui/drawing.md`、`docs-zh/ui/image.md`、`docs-zh/ui/motion.md`：

| 需要 | MyGo |
|---|---|
| 从美术读形状 | `ui.ParsePath` 读 SVG 路径数据；`ui.ParseSVG` 画路径、分组、`use`、变换、渐变、不透明度、裁剪、蒙版 |
| 移动、旋转图层 | `Painter.Transform` 加 `ui.Translation`、`ui.Scaling`、`ui.Rotation`，用 `Then` 组合 |
| 弯曲形状 | 每帧构造或修改 `ui.Path` 再 `FillPath` |
| 每帧动画 | 在 `Draw` 里读 `p.Now()`，在动时调用 `p.AnimationFrame()` |
| 弹簧和缓动 | 弹簧（刚度、阻尼、质量）、缓动曲线、关键帧、时间线 |
| 只在猫上响应点击 | `HitTest`、`Path.Contains` |
| 减少动效 | `c.Preferences().ReduceMotion` |

MyGo 不画 SVG 的文字、内嵌图片、图案、标记和滤镜。美术里不能用（[DESIGN.md](DESIGN.md#姿态文件)）。

## 猫的绘制：分层 SVG 美术

### 为什么不用 Live2D

- 每个新动作都要在 Cubism Editor 里做。一个人维护不过来。
- 要 Cubism Core 的 FFI 和单独的 GPU 路径，脱离 WebView。

### 为什么不用精灵图

- 视线变成一格一格的；精灵图集只有 16 格。
- 每个新动作都要新画。
- 适合生成的美术，不适合要调数值的动作。

精灵图仍然作为第二种样式保留，给整帧画的角色用（[DESIGN.md](DESIGN.md#精灵样式)）。每一帧当作一个图层来画，所以整只猫的运动对它照样有效。精灵图用 `golang.org/x/image/webp` 解码。

### 怎么做

- 猫是 SVG 像素画，拆成有名字的图层（[DESIGN.md](DESIGN.md#角色)）。
- 每帧按顺序画各层，每层有自己的变换；MyGo 没有 SVG 滤镜，所以描边是放大一圈的副本，先画在整只猫下面。
- 视线：每层以自己的偏移和速度跟着鼠标。

## 全局输入：纯 Go 包

MyGo 有 `GlobalShortcut`，但只能注册固定的快捷键组合，没有监听所有按键和鼠标按键的能力。所以自己写：`app/internal/inputhook`，一个纯 Go 包。

| 系统 | 做法 | 库 |
|---|---|---|
| macOS | 在单独锁定的系统线程上开一个只监听的 `CGEventTapCreate`，配 `CFRunLoop` | [`purego`](https://github.com/ebitengine/purego)（Apache-2.0），MyGo 本身就依赖它 |
| Windows | `SetWindowsHookEx` 的 `WH_KEYBOARD_LL` 和 `WH_MOUSE_LL`，在锁定线程上跑消息循环，`syscall.NewCallback` | `golang.org/x/sys/windows`（BSD-3） |
| Linux X11 | RECORD 扩展，只收按键和鼠标按键事件 | [`jezek/xgb`](https://github.com/jezek/xgb)（BSD-3） |
| Linux Wayland | 读键盘和鼠标的 `/dev/input/event*` | [`holoplot/go-evdev`](https://github.com/holoplot/go-evdev)（MIT） |

- 纯 Go，不用 cgo，和 MyGo 一样。任何机器上都能交叉编译。
- 系统回调里立刻把事件变成匿名边沿，丢掉键码。带按键身份的东西出不了回调（[ARCHITECTURE.md](ARCHITECTURE.md#输入隐私边界)）。
- 回调马上返回（事件塞进带缓冲的 channel）。回调慢了，系统会停掉 tap（macOS）或钩子（Windows）。macOS 收到 `kCGEventTapDisabledByTimeout` 时模块会重新打开 tap。
- macOS：用户授予输入监控权限，`permissionflow` 带着操作。Windows 和 X11 不需要。Wayland：用户要在 `input` 组里，设置里说明怎么做。
- 代价：每个系统要自己维护几百行。代码小，集中在一个模块里，单独测试。
- 不选：libuiohook（Node 里是 `uiohook-napi`）要 cgo，而且是 LGPL-3.0。`rdev` 要 Rust。

## AI 编程助手状态

见 [ARCHITECTURE.md](ARCHITECTURE.md#ai-编程助手接入)。删掉应用后，hook 不能留在 `~/.claude/settings.json` 里，所以设置里有"移除所有 hook"，README 写卸载步骤。

## 插件：协议第 1 版

- 独立进程，stdin/stdout 上带长度前缀的 JSON，声明能力，固定的视图模型，Minisign 签名的目录。动态库没有稳定 ABI，崩了会带垮宿主；WebAssembly 太早引入第二个运行时。Go 的 `plugin` 和 cgo 也是同样的问题。
- 按协议第 1 版写的插件能在 Purrch 里跑。
- MyGo 也有"插件"，比如 `permissionflow`。那些是编进应用的 Go 包，和 Purrch 插件无关。

## 工具链

仓库根目录的 `mise.toml` 固定所有工具：

| 工具 | 用途 |
|---|---|
| Go（当前稳定版，具体版本写在 `mise.toml`） | 构建所有模块；`go.work`；`tool` 指令（要 1.24+） |
| golangci-lint v2.15 | lint 和格式化，一个程序，到处同一个版本 |

本身是 Go 包的开发工具（`govulncheck`）用 `go get -tool` 写进 `tools/go.mod`，用 `go tool <名字>` 运行。golangci-lint 用 mise 固定的二进制，不放进 `go tool`，免得它的依赖混进 `tools/go.mod`。

MyGo CLI 是 `app/go.mod` 的 `tool`，和 MyGo 本身一起固定版本：`go tool mygo dev`、`go tool mygo build`，以及生成 i18n 访问函数的 `go tool mygo generate`。

除了 MyGo 和标准库，每个库只做一件事：

| 库 | 用途 |
|---|---|
| `ebitengine/purego` | macOS 上不用 cgo 调 CGEventTap 和 CGWindowList |
| `golang.org/x/sys/windows` | Windows 上的底层钩子和 EnumWindows |
| `jezek/xgb` | X11 的 RECORD 和窗口几何信息 |
| `holoplot/go-evdev` | Wayland 下读 `/dev/input` |
| `aead.dev/minisign` | 验证（tools 里还有签名）插件目录 |
| `go-json-experiment/json` | `sdk` 里插件协议的 JSON。API 和 `encoding/json/v2` 一样，等后者不再需要 `GOEXPERIMENT=jsonv2` 就换 import |

声音在启动时合成，用 MyGo 的 `audio` 包播放，不附带任何录音。文案是 MyGo 的 i18n 目录，只有英文。

mise 任务（本地和 CI 用同样的命令）：

| 任务 | 运行 |
|---|---|
| `mise run dev` | 在 `app` 里 `go tool mygo dev`：运行应用，改动后自动重新构建 |
| `mise run build` | 在 `app` 里 `go tool mygo build`：生产构建，输出到 `app/build` |
| `mise run icon` | 重画应用图标 |
| `mise run fmt` | 在每个模块里 `golangci-lint fmt`（gofumpt + 带仓库前缀的 goimports） |
| `mise run fmt:check` | `fmt` 会有改动时失败 |
| `mise run lint` | 每个模块 `golangci-lint run` |
| `mise run tidy` | 每个模块 `go mod tidy -diff` |
| `mise run vuln` | 每个模块 `go tool govulncheck ./...` |
| `mise run test` | 所有 Go 测试，再对 `app` 和 `sdk` 开竞态检测 |
| `mise run check` | `fmt:check`、`lint`、`tidy`、`vuln`、`test`：CI 跑的就是这个 |
| `mise run fuzz` | 对插件帧读取器做 30 秒模糊测试 |
| `mise run e2e` | 构建后的应用的端到端测试 |

`.golangci.yml`（v2 格式），所有模块共用：

- 格式化：`gofumpt`、`goimports`（本地前缀 `github.com/Pleasurecruise/purrch`）。
- Linter：标准集合（`govet`、`staticcheck`、`errcheck`、`ineffassign`、`unused`），加上 `revive`、`gocritic`、`errorlint`、`bodyclose`、`noctx`、`misspell`、`gosec`。
- `depguard` 守包边界：`sdk`、`inputhook` 和 `desktop` 不能引用 app 其余部分或 MyGo；`behavior` 不能引用 `view`。
- `forbidigo` 禁止 `behavior` 和 `view` 里用 `time.Now`（用注入的时钟），禁止 `tools` 以外用 `fmt.Print*`。

依赖更新：Dependabot 覆盖每个 `go.mod` 和 GitHub Actions，每周合成一组。CI 里的 `go mod tidy -diff` 抓没整理的模块。

发布版在 CI 里手动触发构建（[release.yml](../../.github/workflows/release.yml)）：macOS 在 macOS runner 上构建，用 Developer ID 签名并公证；Windows 和 Linux 在 Ubuntu 上构建，Windows 安装包用 `osslsigncode` 签名；更新包用 `mygo keygen` 生成的密钥签名。插件由 [plugins.yml](../../.github/workflows/plugins.yml) 发布。测试见 [TESTING.md](TESTING.md)。
