# ADR-0003：插件兼容和目录

## 背景

Purrch 的插件使用协议第 1 版，这一版有 Rust 参考 SDK。为别的宿主做的插件，声明的是那个宿主的应用版本，并带有各自的授权声明。

## 决定

- `sdk/protocol` 按字节对照参考 SDK 录下的帧测试。目录用 Minisign 签名，和参考实现的签名方式一致。
- Purrch 的目录只列 Purrch 自己的插件，用 Purrch 的密钥签名。不重新打包或重新签名第三方插件。
- `tools/plugincheck` 可以手动用协议检查任意插件包或程序。

## 后果

- 不能从 Purrch 的目录安装第三方插件；开发构建里可以把它们放进 `plugins-dev` 文件夹运行。
- [plugins.yml](../../../.github/workflows/plugins.yml) 把目录发布为 `plugins-latest` release。
