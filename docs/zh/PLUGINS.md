# 插件

Purrch 的插件系统：进程模型、线协议（第 1 版）、清单文件、能力声明、视图模型和签名目录。协议有 Rust 参考 SDK；按协议第 1 版写的插件，和 Purrch 之间交换的帧和消息完全相同。宿主和 Go SDK 用 Go 写。

和协议参考实现不同的地方，记在文末的"差异"一节。

## 进程模型

- 插件是一个独立的可执行文件，从不加载进 Purrch 进程。
- 宿主启动插件时，把它的 stdin 和 stdout 接成管道。stdout 只用来传协议帧；插件的日志写到 stderr。
- 插件崩溃或卡死不会拖垮 Purrch。违反协议的插件会被宿主停止。
- 插件可以用任何语言写。Purrch 提供 Go SDK；用 Rust 参考 SDK 写的插件同样兼容。

## 帧格式

- 每一帧是 4 字节小端长度，后面跟这么多字节的 UTF-8 JSON。
- 每帧最大 262,144 字节（256 KiB），超过即为错误。
- 宿主发送 `Request { sequence, message }`；插件对每个请求回且只回一个 `Response { sequence, result }`，`result` 要么是 `PluginOutput`，要么是错误字符串。
- JSON 是 Rust serde 的写法，Purrch 的输出逐字节一致（用从参考 SDK 录下的帧测试）：
  - 请求是 `{"sequence":7,"message":{"type":"tick","elapsed_ms":1000}}`：宿主消息是内部标签，字段和 `type` 并列。
  - 回复是 `{"sequence":7,"result":{"Ok":{…输出…}}}` 或 `{"sequence":7,"result":{"Err":"handshake required"}}`。
  - 视图节点也是内部标签（`{"type":"button","id":…}`）；配置值、插件图标和状态图标是相邻标签（`{"type":"text","value":"…"}`）。
  - 字节字段（`state`、RGBA 图标）是数字数组，map 按 key 排序，不做 HTML 转义。

## 握手

1. 宿主发送 `handshake { protocol_version, id }`。
2. 插件只在以下条件都满足时接受：还没握过手、`protocol_version` 是 `1`、`id` 与自己的 id 相同。否则返回 `"incompatible plugin handshake"`。
3. 握手成功前收到的任何消息，都回复 `"handshake required"`。

## 宿主消息

| 消息 | 内容 | 含义 |
|---|---|---|
| `handshake` | `protocol_version`、`id` | 见上 |
| `start` | `config`、`state`（字节） | 用保存的配置和状态启动 |
| `tick` | `elapsed_ms` | 定时步进 |
| `input_events` | `events`、`overflow` | 按顺序的物理输入边沿（能力 `input_events_v1`） |
| `input_activity` | `elapsed_ms`、`activity` | 匿名输入计数（能力 `input_activity_v1`） |
| `action` | `id` | 用户点了插件的按钮 |
| `preview` | `key`、`value` | 用户正在预览某个下拉选项 |
| `configure` | `config` | 配置变了 |
| `locale` | `locale` | 解析后的语言标签（能力 `localized_views_v1`） |
| `reset` | | 重置插件状态 |
| `pause`、`resume` | | 猫从托盘被隐藏或重新显示 |
| `stop` | | 插件回复后退出 |

## 插件输出

每个回复都带一个 `PluginOutput`：

| 字段 | 类型 | 限制 |
|---|---|---|
| `model` | 显示在宠物旁的 `PluginView` | 最多 16 个节点 |
| `settings` | 显示在设置里的 `PluginView` | 最多 16 个节点 |
| `config` | 键 → `ConfigValue` 的映射 | 最多 64 项；文本值 ≤ 4096 字节 |
| `state` | 字节，由宿主持久保存 | ≤ 65,536 字节 |
| `errors` | `{ id, message }` 列表 | 最多 8 条；id 唯一；消息 ≤ 1024 字节，不含控制字符 |

`ConfigValue` 是 `boolean`、`integer`、`text` 三者之一。

## 视图模型

`PluginView` 是 `{ anchor, nodes }`。`anchor` 是宠物周围的四个角之一：`top_left`、`top_right`（默认）、`bottom_left`、`bottom_right`。

| 节点 | 字段 | 限制 |
|---|---|---|
| `text` | `text` | ≤ 1024 字节 |
| `icon_text` | `icon`、`text` | 文本 ≤ 512 字节，不含控制字符；需要能力 `icon_text_v1` |
| `button` | `id`、`label`、`icon`、`loading` | 标签 ≤ 128 字节 |
| `toggle` | `key`、`label`、`value` | 标签 ≤ 128 字节 |
| `integer` | `key`、`label`、`value`、`min`、`max` | `min ≤ value ≤ max` |
| `select` | `key`、`label`、`value`、`options`、`preview` | 最多 64 个选项；选项值和标签 ≤ 128 字节 |

- 同一个视图里，按钮 id 和设置项 key 必须唯一，并且是合法的 key。
- `icon_text` 的 `icon` 是一张 32 × 32 的 RGBA 图像（正好 4096 字节），或一个简短的徽标字符串。
- 按钮图标只有 `play`、`pause`、`restart`、`volume` 四种。

插件改变不了猫本身：不能切换姿态，不能改图层变换，不能控制动作。它只能在猫周围和设置里放这些节点。这是有意为之。

## 能力

插件声明自己能处理什么；没声明的能力，宿主不会发对应的消息。

| 能力 | 允许 |
|---|---|
| `model_ui` | 在宠物旁显示视图 |
| `push_output_v1` | 用保留序号 `0` 主动推送最新输出 |
| `configuration` | 由宿主保存和编辑的设置 |
| `persistent_state` | 跨次运行保存的不透明状态字节 |
| `input_activity_v1` | 匿名输入计数 |
| `input_events_v1` | 按顺序的物理输入边沿 |
| `icon_text_v1` | `icon_text` 节点 |
| `localized_views_v1` | 接收 `locale` 消息并本地化自己的文字 |

## 输入隐私

插件拿不到字母、符号、文字、鼠标位置，也拿不到下面字段之外的鼠标按键信息。这与 Purrch 自己的输入边界一致，见 [ARCHITECTURE.md](ARCHITECTURE.md#输入隐私边界)。

`input_activity` 带的是宿主启动以来的累计计数（插件拿它和上次看到的值比较，所以丢了一条消息也不会算错）：

- `keyboard_down`、`keyboard_up`、`mouse_down`、`mouse_up`；
- `space`、`enter`、`backspace`、`tab`、`shift_left`、`shift_right`、`ctrl_left` 的按下和松开计数（例如 `space_down`、`space_up`）。协议版本 1 只暴露这几个按键身份，而且每个计数都必须存在。

`input_events` 带的是按顺序的边沿 `{ control, pressed, captured_ms }`，`control` 是 `keyboard`、`space`、`enter`、`backspace`、`tab`、`shift_left`、`shift_right`、`ctrl_left`、`mouse_left`、`mouse_right` 之一。普通按键统一归为 `keyboard`。

## 清单文件

每个插件包里有一个 `plugin.json`：

```json
{
  "metadata": {
    "id": "com.example.counter",
    "name": "Counter",
    "description": "Counts keystrokes today.",
    "version": "1.0.0",
    "app_versions": ">=0.1.0",
    "protocol_version": 1,
    "entry": "counter",
    "icon": { "type": "local_image", "value": "resources/icon.png" },
    "capabilities": ["model_ui", "persistent_state", "input_activity_v1"],
    "localizations": {
      "zh-CN": { "name": "计数器", "description": "统计今天的按键次数。" }
    }
  }
}
```

- 不认识的字段会被拒绝。
- `id` 由两段或更多段组成，用点分隔，每段是字母、数字、`_` 和 `-`。它也是插件文件夹的名字。
- `icon` 是 `emoji`、`local_image` 或 `remote_image`。
- `entry` 是包里的可执行文件。
- `app_versions` 是一个 semver 范围，与 Purrch 的版本比对。
- 默认语言是 `en-US`。

## 打包与目录

- 每个插件按平台各发布一个 ZIP，外加一个图标。平台有 `macos-aarch64`、`macos-x86_64`、`windows-x86_64`、`windows-aarch64`、`linux-x86_64`、`linux-aarch64`。插件可以跳过不支持的平台。
- 插件目录是一个 JSON 条目列表：id、名称、描述、本地化、版本、`app_versions`、`protocol_version`、图标、图标地址、下载地址、包的 SHA-256 和可选的主页。每个条目只有一个平台的下载，所以一个插件每个平台一个条目。
- 目录用 Minisign 签名：文件是 `{"catalog": {…}, "signature": "<签名盒的 base64>"}`，签名覆盖目录的规范 JSON，密钥存成 Minisign 盒的 base64。Purrch 的目录是 `plugins-latest` 发布里的 `plugins.json`，由 [plugins.yml](../../.github/workflows/plugins.yml) 里的 `tools/plugincatalog` 生成。正式版用编译进 Purrch 的公钥校验目录，并用签名目录里的 SHA-256 校验每个包。正式版没有"未签名"或"本地文件"的退路。
- 开发版从用户数据目录的 `plugins-dev/` 发现插件 ZIP，不走目录。
- 插件发布用 `plugins-v*` 标签，和应用的发布分开。Plugins 工作流手动运行，填入版本号。

## 生命周期

- 发现插件不会安装或启用任何东西。
- 安装（包括卸载后重装）会通过握手、`start`、`locale` 和持久化把校验过的包启用。启用失败时，包保持已安装，等用户手动重试，并显示错误。
- 更新保留用户的启用或停用选择，以及插件的配置和状态；替换元数据并重启插件。被拒绝的包保留之前的版本。
- 目录按插件 id 选择版本，而不是取全部发布里最新的那个。
- 启动时刷新目录，但不会重新安装已被移除的包。

## 差异

| 方面 | 参考 SDK | Purrch | 原因 |
|---|---|---|---|
| 宿主和 SDK 语言 | Rust | Go | Purrch 的宿主是 Go；线协议不变 |
| 目录 | 参考实现自己的目录和密钥 | Purrch 自己的插件和签名密钥 | 插件由 Purrch 审核和签名 |
| 包的平台 | macOS（Apple Silicon、Intel）、Windows x64 | 另加 Windows ARM64、Linux x64 和 ARM64 | Purrch 三个平台都跑；只多了平台键，线协议不变 |
| 缺失或为 null 的成员 | 拒绝 | 按零值读入 | JSON v2 没有必填成员；输出照样按限制检查 |
