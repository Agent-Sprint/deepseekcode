# deepseekcode

[English](README.md) · [简体中文](README.zh-CN.md)

A coding agent for DeepSeek models, built in Go with terminal, web, and desktop interfaces.

## Maintenance status

**Maintenance ended on 2026-10-01.** Following the release of
[DeepSeek Harness](https://github.com/deepseek-ai/deepseek-harness), this project
is retained for historical reference. No further features, fixes, or releases are planned.

For new use, see DeepSeek Harness and its [official documentation](https://deepseek-harness.github.io/deepseek-harness/).
Homebrew, Scoop, and the project website are retired. See the [retirement notes](docs/retirement.md) for cleanup details.

## Historical use

- [GitHub Releases](https://github.com/amemiya02/deepseekcode/releases) — last published binary: **v0.4.1**.
- [Documentation](docs/README.md) — installation, configuration, usage, and architecture.
- [Benchmarks](bench/README.md) — cache and cost measurements.

Build from source with Go 1.26.3 or later:

```sh
git clone https://github.com/amemiya02/deepseekcode.git
cd deepseekcode
make build
./bin/dsc -version
```

## License

[MIT](LICENSE). Forks are welcome.
