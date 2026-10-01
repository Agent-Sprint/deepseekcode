# deepseekcode

[English](README.md) · [简体中文](README.zh-CN.md)

面向 DeepSeek 模型的编码 Agent，使用 Go 构建，提供终端、Web 和桌面界面。

## 维护状态

**本项目于 2026-10-01 停止维护。** 随着
[DeepSeek Harness](https://github.com/deepseek-ai/deepseek-harness) 发布，
本项目保留为历史参考，不再提供新功能、修复或新版本。

新用户请参阅 DeepSeek Harness 及其[官方文档](https://deepseek-harness.github.io/deepseek-harness/)。
Homebrew、Scoop 和项目官网已停用，清理方法见[停止维护说明](docs/retirement.md)。

## 历史使用

- [GitHub Releases](https://github.com/amemiya02/deepseekcode/releases) — 最后发布的二进制版本：**v0.4.1**。
- [文档](docs/README.md) — 安装、配置、使用及架构说明。
- [基准测试](bench/README.md) — 缓存与成本测量。

使用 Go 1.26.3 或更高版本从源码构建：

```sh
git clone https://github.com/amemiya02/deepseekcode.git
cd deepseekcode
make build
./bin/dsc -version
```

## 许可证

[MIT](LICENSE)，欢迎 fork。
