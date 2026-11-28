# ADR-0002：X11 输入用 RECORD 加 xgb

## 背景

`app/internal/inputhook` 在 X11 上通过 `jezek/xgb` 用 RECORD 扩展读取全局输入。RECORD 对一个 `EnableContext` 请求返回一串回复；xgb 只接受一个请求对应一个回复。

## 决定

数据连接是套在 `net.Conn` 包装 `recordTap` 上的 xgb 连接。连接建立、认证和扩展请求由 xgb 完成。开始录制后，包装层按 X11 分帧切分服务端数据：回复交给 `inputhook`，只保留边沿和特殊键；错误和事件继续交给 xgb。

## 后果

- 不手写 X11 协议，不用 cgo，不用 libXtst。
- 包装层依赖 X11 的分帧（32 字节单位加回复长度），这由协议固定。
- RECORD 只能看到 X 客户端，所以 Wayland 下 `inputhook` 改读 `/dev/input`。
