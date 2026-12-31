# dsh-web-cli

**在浏览器里用 DeepSeek Harness（DSH），不用常开桌面 App。** 这个非官方 CLI 在 macOS 和 Linux 上管理本机的官方 DSH。用时开一个标签页，关掉页面后后台仍可运行。

[English](docs/README.en.md) · [手动安装](#第一次安装) · [已有实例](docs/reusing-existing-home.md) · [日常命令](#日常使用) · [升级 DSH](#能跟进官方-dsh-的新版本吗)

<a name="交给-ai-agent-安装"></a>

## TL;DR：交给 AI Agent 安装

**已经用过 DSH？** [先确认历史会话在哪](docs/reusing-existing-home.md)。新装默认使用 `DSH_HOME` 或 `~/.dsh`，遇到已有数据会停下。**已装旧版 Go CLI？** [只更新 CLI](docs/go-preview.md#更新已有-go-实例)，不重装、不自动切换目录。

把这段话复制给能操作本机终端的 Agent。它负责安装和检查，你自己登录并在 **Models** 里配置账户或 API 密钥。

```text
请按以下指南在本机安装 dsh-web-cli v0.3.0，确认是全新环境后启动 DSH：
https://github.com/shkey/dsh-web-cli/blob/v0.3.0/docs/automation.md
先只读检查依赖、目录和端口，说明下载来源、写入位置和启动影响，等我确认。
发现 ~/.dsh、DSH_HOME、已有实例或检查失败就停下。不要覆盖、迁移、注册自启或获取登录链接。
完成后报告版本、端口和连续 15 秒的 Web 检查结果，告诉我如何自行登录。
```

装好后直接[打开网页](#3-打开网页)，不用再手动安装。想先看 Agent 会做什么？查看[安装步骤与权限](docs/automation.md#agent-快速安装)。

## 内存实测

**只让 DSH 在后台待命，不必一直开着图形界面。** 在 v0.1.0 的测试中，CLI 和 Node Host 合计占用 **156.5 MiB**。

![空闲进程树 RSS：桌面 App 507.3 MiB，CLI 加独立 Chrome 662.4 MiB，CLI 后台 156.5 MiB](docs/diagrams/02-idle-memory.svg)

同一台 M1 Mac、同一版 DSH `0.3.0-rc.5`，三轮空闲测试的进程树 RSS 中位数。桌面 App 为 **507.3 MiB**；专门启动 Chrome 打开一个 DSH 页面后，CLI 和浏览器合计 **662.4 MiB**，高于桌面版。未测已有浏览器新增标签页的开销。[测试方法与各轮结果](docs/memory.md)

## 第一次安装

适用于 macOS 和 Linux 单用户环境。需要 npm 和 Node.js **24.22.3 至 24.x** 或 **26.13.1 及以上**，不支持 25.x。下载发行包无需 Go，也不用克隆仓库。

> 只在全新环境执行安装。需要沿用桌面会话时，先看[同版本交接](docs/reusing-existing-home.md#复用已有官方目录)。不要让桌面和 Web 同时写同一目录。

### 1. 下载并校验

按系统和芯片选**一个**压缩包，和 [checksums.txt](https://github.com/shkey/dsh-web-cli/releases/download/v0.3.0/checksums.txt) 放进同一个新目录。也可以[用终端下载并自动校验](docs/go-preview.md#终端下载)。

| 系统 | ARM64 | x86-64 |
| --- | --- | --- |
| macOS | [Apple Silicon（M 系列）](https://github.com/shkey/dsh-web-cli/releases/download/v0.3.0/dsh-web-cli_0.3.0_darwin_arm64.tar.gz) | [Intel](https://github.com/shkey/dsh-web-cli/releases/download/v0.3.0/dsh-web-cli_0.3.0_darwin_amd64.tar.gz) |
| Linux | [arm64 / aarch64](https://github.com/shkey/dsh-web-cli/releases/download/v0.3.0/dsh-web-cli_0.3.0_linux_arm64.tar.gz) | [amd64 / x86_64](https://github.com/shkey/dsh-web-cli/releases/download/v0.3.0/dsh-web-cli_0.3.0_linux_amd64.tar.gz) |

在下载目录打开终端，计算 SHA-256（Linux 没有 `shasum` 时改用 `sha256sum`，去掉 `-a 256`）。

```bash
shasum -a 256 dsh-web-cli_0.3.0_*.tar.gz
```

与清单里**同名文件**的摘要完全一致后，再解压到新目录。发行包未签名、未公证，请核实来源，不要关闭系统安全检查。

```bash
mkdir -m 700 "$HOME/dsh-web-cli-0.3.0" &&
  tar -xzf dsh-web-cli_0.3.0_*.tar.gz -C "$HOME/dsh-web-cli-0.3.0"
```

### 2. 安装并启动 DSH

在未设置 `DSH_HOME` 或 `DSH_WEB_*` 的干净终端中，检查管理目录 `~/.local/share/dsh-web-cli-go` 和数据目录 `~/.dsh` 尚不存在，端口 `3080` 空闲。预检失败就停下，查看[常见问题](docs/go-preview.md#常见问题faq)。

```bash
cd "$HOME/dsh-web-cli-0.3.0" &&
  ./dsh-web-cli doctor &&
  ./dsh-web-cli install --no-autostart
```

安装会通过 npm 下载官方 DSH（默认 `0.3.0-rc.5`），然后在后台启动。`--no-autostart` 表示不注册系统登录自启。看到 **Web 已就绪** 后，不用再运行 `start`。

### 3. 打开网页

无论是自己安装还是由 Agent 代装，按本文路径装好后，在自己的终端执行：

```bash
"$HOME/dsh-web-cli-0.3.0/dsh-web-cli" url
```

在本机浏览器打开完整链接。**链接就是登录凭据，不要发给他人或 Agent。**

登录后，在 **Models** 页面配置模型提供方。直接访问 `127.0.0.1:3080` 返回 `401` 时，请使用上面的完整链接。服务只监听本机，但模型请求和插件仍可能联网。

**对话还在，却找不到 Magpie 等自定义模型？** 先用 `./dsh-web-cli help profile` 查看可用参数。v0.3.0 尚不支持 `--data-home`，请按[恢复 Web 模型配置](docs/reusing-existing-home.md#恢复-web-模型配置)核对实例和目录，不要直接使用默认路径。

## 日常使用

新开终端后回到 `~/dsh-web-cli-0.3.0`，按需选一条。端口已保存，不用重新安装。

| 我想…… | 命令 |
| --- | --- |
| 查看是否在运行 | `./dsh-web-cli status` |
| 重新获取登录链接 | `./dsh-web-cli url` |
| 停止实例，保留数据 | `./dsh-web-cli stop` |
| 启动已停止的实例 | `./dsh-web-cli start` |
| 排查启动失败 | `./dsh-web-cli doctor` |

**启动后一会儿能访问、一会儿超时？** 先检查状态，不要连续重启。v0.3.0 可用 `doctor --startup` 回看启动耗时，或用 `status --watch` 观察恢复。[启动诊断说明](docs/go-preview.md#启动诊断)。

## 能跟进官方 DSH 的新版本吗？

**可以查新版，验证过的版本可以手动升级。** 不会在后台自动更新。下面两条命令分别查看本机版本和 npm 的 `latest`，都不改安装：

```bash
./dsh-web-cli version
DSH_WEB_CHANNEL=latest ./dsh-web-cli check
```

CLI `v0.3.0` 默认安装 DSH `0.3.0-rc.5`，也支持 `0.4.0-rc.1` 和 `0.4.0-rc.2`。查到更高版本不等于能直接装。独立实例可停机备份后[升级到新目录](docs/maintenance.md#3-旁路升级与撤回)，保留原实例；接管了外部数据的实例不适用。[如何判断能否升级](docs/go-preview.md#跟进官方版本)

## 更多文档

- **使用和排障**：[用户手册](docs/go-preview.md) · [迁移、备份与恢复](docs/maintenance.md) · [安全与隐私](docs/security.md)
- **自动化**：[Agent 安装步骤与 JSON 契约](docs/automation.md)
- **开发和维护**：[设计与平台支持](docs/design.md) · [参与开发](CONTRIBUTING.md) · [交接与发布 SOP](docs/go-handoff-sop.md) · [历史验证记录](docs/validation.md) · [更新记录](CHANGELOG.md)

[上游项目](https://github.com/deepseek-ai/deepseek-harness) · [官方 npm 包](https://www.npmjs.com/package/@deepseek-ai/dsh) · [报告问题](.github/ISSUE_TEMPLATE/bug_report.yml) · [私密报告漏洞](.github/SECURITY.md) · [MIT 许可](LICENSE) · [第三方归属](NOTICE)
