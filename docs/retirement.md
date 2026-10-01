# 停止维护说明

deepseekcode 于 **2026-10-01** 停止维护。随着
[DeepSeek Harness](https://github.com/deepseek-ai/deepseek-harness) 发布，
本项目结束开发，不再提供新功能、bug 修复、安全更新或新版本，也不再处理
issue 和 pull request。新用户请参阅 DeepSeek Harness 的
[官方文档](https://deepseek-harness.github.io/deepseek-harness/)。

## 保留内容

- 主仓库的源码、提交历史、标签和 MIT 许可证。
- 仓库内的 `docs/`、开发说明与基准测试材料，供历史参考及 fork 使用。
- 已有 [GitHub Releases](https://github.com/amemiya02/deepseekcode/releases) 及附件。
  最后发布的二进制版本为 **v0.4.1**；`main` 包含此后合入的源码改动，
  这些改动不会重新打包成新版本。
- `install.sh` 和 Go 安装入口，继续用于获取历史版本。

自动发布已停用，GoReleaser 配置保留供 fork 构建使用。

## 撤销的渠道

- Homebrew tap：`amemiya02/homebrew-deepseekcode`。
- Scoop bucket：`amemiya02/deepseekcode-scoop`。
- 官网仓库：`amemiya02/amemiya02.github.io`，原官网域名为 `deep-seek.codes`。
- 主仓库的 GitHub Pages。

文档请直接查阅本仓库，不再依赖官网。已安装的 `dsc` 不会因为这些渠道撤销
而自动卸载；旧二进制中的包管理器升级提示已失效。

## 清理已有安装

如准备切换工具，请先备份 `~/.deepseek/`（会话、配置、记忆与快照），以及
需要保留的项目级 `.deepseek/`。不要把包含 API key 的配置提交到公开仓库。
DeepSeek Harness 的安装和配置请按其官方文档操作。

通过 Homebrew 安装的用户，可在备份完成后执行：

```sh
brew uninstall deepseekcode
brew untap amemiya02/deepseekcode
```

通过 Scoop 安装的用户，可在 PowerShell 中执行：

```powershell
scoop uninstall deepseekcode
scoop bucket rm deepseekcode
```

通过安装脚本或 Go 安装的用户，可先用 `command -v dsc` 查明实际二进制位置，
再删除相应文件。卸载二进制无需删除 `~/.deepseek/` 或项目级配置。

如仍需使用历史二进制，请从 GitHub Releases 下载并核对同一版本的
`checksums.txt`；Windows 用户使用 Releases 中的 `.zip` 压缩包。
