# 架构

Purrch 打算怎么组织。先于代码写。代码和这份文档对不上时，在同一次改动里改掉其中一个。

## 仓库结构

Go monorepo：一个仓库里有几个 Go 模块，用 `go.work` 连在一起。

```
purrch/
├── go.work                     use ./app ./sdk ./plugins/counter ./tools
├── mise.toml                   固定 Go 和 golangci-lint；dev、build、icon 和各项检查
├── .golangci.yml               所有模块共用的 lint 和格式化规则
├── .github/                    三平台 CI、应用发布、插件发布、Dependabot
├── app/                        模块 github.com/Pleasurecruise/purrch/app
│   ├── go.mod                  MyGo 的 CLI 是这里的 Go 工具：go tool mygo dev|build|generate
│   ├── mygo.json               MyGo 应用配置（原生模板）
│   ├── main.go                 运行 shell，或 `purrch hooks remove`
│   ├── cmd/icon/               生成 assets/icon.png
│   ├── e2e/                    通过 MyGo automation 插件做端到端测试（标签 e2e）
│   ├── locales/                MyGo i18n 目录（en）和生成的 Go 代码
│   ├── internal/
│   │   ├── shell/              组装：窗口、右键菜单、托盘、输入、助手、插件；
│   │   │                       PURRCH_DEBUG=1 时记录手势和状态切换
│   │   ├── brain/              持有行为状态机和调度器的 goroutine
│   │   ├── platform/           各系统的窗口设置、权限检查（构建标签）
│   │   ├── inputhook/          全局按键和鼠标边沿：CGEventTap（purego）、底层钩子
│   │   │                       （x/sys/windows）、RECORD（xgb，[ADR-0002](../adr/0002-x11-record.md)）、
│   │   │                       /dev/input（go-evdev）；不用 cgo，不依赖 MyGo
│   │   ├── desktop/            其他窗口的矩形：CGWindowList、EnumWindows + DWM、
│   │   │                       _NET_CLIENT_LIST_STACKING；不用 cgo，不依赖 MyGo
│   │   ├── input/              匿名输入帧、鼠标采样
│   │   ├── agent/              hook 服务、会话日志、hook 安装和移除
│   │   ├── act/                交互注册表，按类别分组
│   │   ├── behavior/           状态机、Tuning 数值、带当前 act 的 Snapshot
│   │   ├── ease/               缓动曲线
│   │   ├── routine/            提醒、伸懒腰定时、番茄钟
│   │   ├── world/              用显示器和窗口算表面；重力、行走、跳跃
│   │   ├── style/              加载猫的样式（分层 SVG 或精灵图）并检查
│   │   ├── sound/              合成的呼噜、猫叫、低吼和提示音
│   │   ├── update/             启动时和每 6 小时检查新版本，安装后询问是否重启
│   │   ├── store/              设置和保存的状态
│   │   ├── plugin/             插件宿主：进程、签名目录、安装
│   │   └── view/
│   │       ├── pet/            猫：图层、动作、绘制、指针输入
│   │       └── settings/       设置窗口、输入框、提醒列表
│   └── assets/                 内置文件：styles/<name>/（style.json 加十个姿态 SVG 或一张精灵图，打进程序）、
│                               extensions/（嫁接进每个样式的扩展美术）、icon.png、
│                               windows.nsh（安装器钩子）；画托盘和应用图标
├── sdk/                        模块 github.com/Pleasurecruise/purrch/sdk
│   ├── go.mod
│   ├── protocol/               线格式类型、分帧、限制、清单、目录、semver
│   └── plugin/                 Go 插件 SDK：握手、主循环、主动推送
├── plugins/                    示例插件，每个一个模块
│   └── counter/                go.mod、plugin.json、main.go
├── tools/                      开发命令的模块（go run ./tools/...）
│   ├── plugincheck/            用协议检查任意插件程序或 ZIP
│   └── plugincatalog/          签名密钥、插件 ZIP、签名目录
└── docs/                       本文档；adr/ 放决策记录
```

为什么这样分：

- `sdk` 单独成模块，因为插件作者要引用它。它有自己的版本标签（`sdk/v0.1.0`），不能依赖 MyGo 或 app。
- `sdk/protocol` 是线格式唯一的定义。`app/internal/plugin` 里的宿主引用它，宿主和 SDK 不会各写一套。
- 每个示例插件都是独立模块，和第三方插件一样。这能证明 SDK 在 app 外面也能用。
- `inputhook` 和 `desktop` 是包，不是模块：只有 app 用它们。depguard 保证它们不依赖 app 其余部分和 MyGo。
- `tools` 用 `go.mod` 里的 `tool` 指令放 Go 开发工具，不进 app 的 `go.mod`。
- app 不对外的代码都放在 `app/internal/` 下。
- `go.work` 提交进仓库。CI 用它跑，改 `sdk` 时会在同一个提交里一起测 `app`。

app 按 `mygo init -template native` 组织：`mygo.json`，CLI 作为 Go 工具，不需要 Node（[ADR-0004](../adr/0004-native-scaffold.md)）。

## 概览

一个 Go 进程，加插件进程。同一份代码跑在 macOS、Windows、Linux 上；只有 `platform/` 和 `inputhook` 里有按系统区分的文件。

```
  platform/                  input                    agent
  ├ 透明窗口                  ├ 按键边沿               ├ 本机 HTTP 接 hook
  ├ 窗口标志                  ├ 特殊键                 ├ 会话日志
  └ （用 inputhook）─────────▶ └ 鼠标采样 ──┐           └ AgentEvent
                                   │       │                │
                                   ▼       │                │
                               behavior ◀──┼────────────────┘
                               └ Snapshot  │
                                   │       │
                                   ▼       ▼
                           view/pet（MyGo 原生 UI）
                           ├ 按 Snapshot 选姿态
                           └ 每帧按鼠标采样画各层

  store：设置、保存的状态           view/settings：设置窗口

  plugin ◀── 来自 input 的 InputActivity / InputEvents
     │  stdin/stdout 帧 ⇄ 插件进程
     └─▶ PluginView 给 view/pet 和 view/settings
```

## 模块

| 模块 | 负责 | 不负责 |
|---|---|---|
| `platform/` | 各系统的窗口选项、输入区域、权限 | 产品决定 |
| `inputhook` | 各系统的全局按键和鼠标按键边沿；丢掉按键身份 | 知道任何关于猫的事 |
| `input` | 把原始事件变成匿名的 `InputFrame` 和鼠标采样 | 决定猫做什么 |
| `agent` | 接 hook、看会话日志，转成 `AgentEvent` | 读或存对话内容 |
| `plugin` | 用 `sdk/protocol` 运行插件进程，处理签名目录、安装、更新（[PLUGINS.md](PLUGINS.md)） | 给插件协议以外的东西 |
| `act` | 把每种交互按类别登记一次；样式和 view 都引用它 | 决定或绘制任何东西 |
| `behavior` | 状态机：切换、优先级、规则。持有 `Tuning`。输出带当前 act 的 `Snapshot` | 绘制，或知道美术 |
| `ease` | 缓动曲线 | |
| `desktop` | 各系统上其他可见窗口的矩形 | 读标题、应用名或窗口内容 |
| `world` | 用显示器、Dock/任务栏和窗口矩形算表面；执行下落、行走和跳到别的表面 | 绘制，或决定什么时候闲逛 |
| `style` | 加载内置和用户样式，分层或精灵；拒绝不符合约定的；构建姿态和精灵 clip | 决定行为 |
| `update` | 检查、安装并提示新版本；同一时间只检查一次；拒绝过的版本只在手动检查时再提示 | 依赖 MyGo 或对话框 |
| `store` | 读写设置和保存的状态 | |
| `routine` | 给提醒、伸懒腰定时和番茄钟计时 | 决定猫怎么表现 |
| `sound` | 合成并播放呼噜、猫叫、低吼和提示音 | 决定什么时候播 |
| `view/pet` | 画出 snapshot 的 act：分层样式选姿态、算图层变换，精灵样式播动画、加整体动作和道具。推进 `world`，把身体状态（`Body`）报给 behavior | 决定猫做什么 |
| `view/settings` | 用 MyGo 原生控件做的设置窗口 | |

## 边界规则

1. `behavior` 决定，`view` 画。view 不会决定猫该睡了，只会画一只睡着的猫。这样状态机不开窗口也能测，view 也能换掉（换成[退路](TECH-STACK.md#退路)）而不碰状态机。
2. 每帧变的值不走状态机。鼠标采样直接给 view，在 `Draw` 里缓动，用 `AnimationFrame` 请求下一帧。状态机只管慢的切换。
3. Snapshot 只读。用户操作（拖、点、改设置）作为事件回到 `behavior` 和 `store`。
4. 在主线程画。输入、agent、行为各在自己的 goroutine 里跑，用 `Window.Update` 把结果交给 view。

## 消息类型

普通的 Go 类型。有代码后名字可能会改。

| 类型 | 从 → 到 | 内容 |
|---|---|---|
| `InputFrame` | `inputhook` → `input` → `behavior` | 按键和鼠标按键的边沿、滚轮转动、是哪个特殊键或哪个按键、是否自动重复、时间 |
| `CursorSample` | `input` → `view/pet` | 鼠标相对猫的位置、时间 |
| `AgentEvent` | `agent` → `behavior` | agent id、会话 id、事件名、状态（`idle`、`thinking`、`working`、`notification`、`complete`、`error`），对应关系见 [BEHAVIORS.md](BEHAVIORS.md#ai-编程助手状态) |
| `InputActivity`、`InputEvents` | `input` → `plugin` | [PLUGINS.md](PLUGINS.md#输入隐私) 里的匿名计数和边沿 |
| `PluginView` | `plugin` → `view/pet`、`view/settings` | 插件放在猫旁边或设置里的节点 |
| `Snapshot` | `behavior` → `view/pet` | 当前 act、行为状态和开始时间、打字热度 |
| `Body` | `view/pet` → `behavior` | 是否在走和朝向、是否在空中、上升、蹲下 |

## 桌面几何

`desktop` 按从前到后的顺序返回其他可见普通窗口的矩形。只有这个：没有标题、没有应用名、没有窗口内容。macOS 上读窗口位置不需要屏幕录制权限（读标题才需要，我们不读）。Wayland 上它返回"不支持"，`world` 只用屏幕边和 Dock/任务栏。最多每秒查 4 次，而且只在猫站在窗口上、正往窗口上落、或在闲逛时才查。

## 输入隐私边界

`inputhook` 在最底层、在系统回调里就丢掉按键身份。它只报告：

- 某个键或鼠标按键按下或松开，或者滚轮转动；
- 这个键是不是 `Space`、`Return`、`Delete`、`Tab`、左 `Shift`、右 `Shift`、左 `Control` 或 `Escape`；
- 鼠标按键是左键还是右键。

前七个键和两个鼠标按键正好是插件协议暴露的那些（[PLUGINS.md](PLUGINS.md#输入隐私)）。`Escape` 用来取消遮屏动作。字母、符号和输入的文字从不读取，所以后面的代码，包括插件，都看不到。

鼠标位置只用于视线和行为，不记录，不保存。

## AI 编程助手接入

- `agent` 只监听 `127.0.0.1`，端口 47821，被占用时用到 47830 为止的第一个空闲端口；启动时按实际端口改写 hook。
- 用 hook 加会话日志（`~/.claude/projects/*.jsonl` 和 `~/.codex/sessions`），只读消息类型、有没有调用工具、`stop_reason`。
- hook 的数据从 stdin 原样发过来。服务端只解码到一个只有 `session_id`、`hook_event_name`、`cwd` 和通知类型的结构；其他内容（包括提示词）在解码时就丢掉，不记录也不保存。超过 64 KiB 的请求直接拒绝。

## hook 的安装与清理

应用删掉后，hook 不能留在 `~/.claude/settings.json` 里。规则：

安装：

- 只在用户打开某个 agent 时装。第一次启动不会装。
- Claude Code 的 hook 在 `~/.claude/settings.json`，Codex 的在 `~/.codex/hooks.json`（结构相同）。每个 hook 是一条 `curl`，请求 `http://127.0.0.1:<端口>/purrch/v1/hook?agent=<agent>&v=<标记版本>`，带 `--max-time 1`、静默，最后加 `|| true`。Purrch 没在运行时，agent 只会看到一次很快的、静默的成功：不会卡住、变慢或报错。
- URL 路径 `/purrch/v1/hook` 就是标记，以后靠它找到我们的条目。只认这个，不带标记的条目一律不碰。
- 配置文件读出、修改、原子写回（先写临时文件再改名）。写之前先把原文件复制成 `<文件>.purrch-backup`。文件解析不了就停下并告诉用户，不覆盖。
- 装了什么记在 store 里（agent、文件、事件、标记版本）。

移除：

- 在设置里关掉某个 agent，就删掉它的条目。
- "移除所有 hook"会在所有已知配置文件里删掉带标记的条目，包括 store 里没记的。
- 应用程序也支持命令行 `purrch hooks remove`，界面打不开时 README 里的卸载步骤也能用。
- 只删我们的条目。如果某个事件的列表因此变空，空列表也一起删，文件恢复到我们改之前的样子。

保持干净：

- 每次启动时对账：去重、把旧版本标记的条目改写成新的、为打开的 agent 补上条目、删掉关掉的 agent 的条目。
- 卸载：删应用时没法运行代码。README 把"移除 hook"放在卸载的第一步。平台卸载程序能执行步骤的（MyGo 生成的 Windows 卸载程序），为当前用户运行 `purrch hooks remove`（`app/assets/windows.nsh`）。
- 直接删应用后残留的 hook 没有害处（很快的静默 `curl`），以后再装 Purrch，启动时会清理掉。

## 保存的数据

全部留在本机，放在 MyGo 的用户数据目录：

- [DESIGN.md](DESIGN.md#设置窗口) 里那几项设置；
- 窗口位置；
- 装过的 hook（agent、文件、事件、标记版本），方便移除；
- 用户自己的样式（`styles/`）和装好的插件（`plugins/`）；开发构建还会从 `plugins-dev/` 读插件 ZIP。

除了检查更新（和插件目录），不发网络请求。没有统计。
