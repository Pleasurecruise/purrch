# 代码规范

Purrch 的代码风格。优先用清楚的领域命名、明确的边界和普通的 Go，不要花哨的抽象。拿不准时照着附近的代码写，改动保持小。

## 范围

- 适用于仓库里所有模块。
- 美术规则见 [DESIGN.md](DESIGN.md)。

## 工具

- 格式以 `mise run fmt` 的结果为准（gofumpt + goimports）。不要手动排版。
- `mise run lint` 必须通过。用 `//nolint` 时同一行写上原因。

## 基本规则

- 可读优先于巧妙。
- 项目约定优先于个人习惯。
- 先用 MyGo、平台和标准库的 API，再考虑包一层。
- 辅助函数放在用它的功能旁边。
- 只有在去掉真实的重复、隔离外部边界、或给领域操作起个有用的名字时，才加抽象。
- 功能改动里不夹带无关的重构。
- 注释写为什么，不写做了什么。不要写复述代码的注释。

## 命名

名字说明值在领域里的角色，不说明它的实现类型。

```go
heat := typingHeat(frames)
canPounce := shakeEnergy > pounceThreshold
pupilOffset := parallaxOffset(cursor, layers.pupil)
```

不要只说明"有个东西"的名字：

```go
data := getData()
flag := check(snapshot)
layerSlice := collectLayers()
```

- 导出的标识符用 `PascalCase`，其他用 `camelCase`。
- 包名短，不带下划线：`behavior`、`agent`、`input`。
- 函数用动词（`nextSnapshot`、`installHooks`），布尔值用判断式（`isAsleep`、`hasPermission`）。
- 不用含糊的名字：`data`、`info`、`payload`、`result`、`item`、`obj`、`temp`、`utils`。
- 不用把类型写进名字：`layerSlice`、`nameString`、`eventMap`。
- 不用下划线开头，不用长的 snake_case。

允许的后缀：`Options`、`Config`、`Error`、`Request`、`Response`。

## 类型

类型描述约定，不重复显而易见的推断。

- 局部变量用 `:=` 推断。
- 消息类型（`InputFrame`、`CursorSample`、`AgentEvent`、`Snapshot`）在产生它的包里定义一次，按值传递。
- 插件协议的类型只在 `sdk/protocol` 定义，app 引用它。
- 不为了好看起类型别名，除非名字跨包复用或代表稳定的约定。
- 包里的数据类型放在 `types.go`。带方法的类型和它的方法放在同一个文件。
- 能用具体类型的地方不用 `any`、`interface{}` 或类型断言。对封闭集合（协议消息、视图节点）做 type switch 没问题。

## 文件

- 一个文件做一件事：类型、主对象、输入、安装等。同一类东西的读写（加载、保存、安装、移除）放在一起。
- 文件控制在 500 行左右。到这之前就按职责拆，不要只按行数切。

## 校验

外部输入在边界校验一次，往里传有类型的值。

- 外部输入指 hook 请求、会话日志行、设置文件、插件帧，以及 `inputhook` 传来的一切。
- 在边界解析成命名类型；输入不合法就返回错误，不要猜。
- 不用 `any` 和不检查的类型断言；用 type switch 或解析函数。

## 辅助函数与抽象

满足以下之一才写辅助函数：

- 去掉三处或以上的重复逻辑；
- 隔离 `inputhook`、文件系统、hook 服务或其他外部边界；
- 给一个真实的领域操作起名字；
- 让错误处理或清理保持一致。

不写只是给一行代码改个名的辅助函数。不建通用工具包。

## 常量

常量用来命名共享的规则，不用来包普通字面量。

- 行为数值放在 [DESIGN.md](DESIGN.md#行为参数) 说的 `Tuning` 结构里，不散落成常量。
- 一次性的字面量比名字更清楚时，直接写。

## 兜底

兜底是有意的产品行为，不是掩盖错误状态。

- 显示上的兜底可以，比如姿态里没有的图层就不画。
- 权限、hook 安装状态、设置解析失败不要兜底；把问题显示出来。
- 不要大范围捕获错误然后返回空值或成功。

## 错误与并发

- 返回错误并带上上下文：`fmt.Errorf("install claude hook: %w", err)`。启动以外不 panic。
- 会阻塞或在后台跑的都传 `context.Context`。
- 接口定义在使用的地方，不在实现的地方。
- 每份可变状态只归一个 goroutine；用 channel 或状态机通信，不共享变量。
- 绘制和 UI 状态在主线程；其他 goroutine 用 `Window.Update` 交结果。

## View

- `Draw` 只负责画。它从 `p.Now()`、最新的 snapshot 和鼠标采样算位置；不改行为状态。
- 只在有东西动时用 `AnimationFrame` 请求下一帧。
- 按 [DESIGN.md](DESIGN.md#图层约定) 的 id 找图层，不按绘制顺序或下标。
- 设置窗口的颜色用 MyGo 主题；共享颜色定义和猫的美术之外不出现颜色字面量。

## 测试

- 测试和代码放一起（`foo_test.go`），同一个包，除非测的是 `sdk` 的公开 API。
- 超过两种情况就写表驱动测试。
- 时间来自注入的时钟，`behavior` 和 `view` 里不直接调 `time.Now()`。
- 测试里不 sleep。推进假时钟（view 测试里用 `tt.Advance`）。
- 测试数据放 `testdata/`。不要放真实的对话日志，自己写合成的。
- 见 [TESTING.md](TESTING.md)。

## 提交前检查

提交较大的代码前，检查有没有：

- 含糊的名字，或把实现类型写进名字
- 只有一处调用、也不在边界上的辅助函数
- 掩盖明显字面量的常量，或 `Tuning` 之外的行为数值
- 改了行为却没改对应测试
- `any` 或不检查的类型断言
- 掩盖权限、hook 或设置状态的兜底
- 在 `Draw` 里做行为决定，或没东西动时还在请求帧
- 在规定边界之外读取按键身份或对话内容
