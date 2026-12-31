# 用户操作手册：Go 版 v0.3.0

2026-12-31 · 本机单用户，默认手动启停 · [English](#english) · [源码与打包](../CONTRIBUTING.md) · [已有数据请先读这里](reusing-existing-home.md)

- **第一次用**：[交给 Agent 安装](../README.md#交给-ai-agent-安装) · [手动获取程序](#1-获取程序) · [安装与登录](#2-首次安装与登录)
- **已经装好**：[更新已有 Go 实例](#更新已有-go-实例) · [日常管理](#3-日常管理) · [配置与多实例](#4-配置版本与多实例) · [跟进官方版本](#跟进官方版本)
- **遇到问题**：[启动诊断](#启动诊断) · [常见问题](#常见问题faq) · [状态与退出码](#5-状态与退出码) · [自动化错误码](automation.md#输出和退出码)

## 1. 获取程序

**三选一**：[浏览器下载](../README.md#1-下载并校验)、[终端下载](#终端下载)或[源码构建](#源码构建)。先看[新装默认值](#新装默认值)，有历史的用户不要直接执行第 2 节。程序目录只放 CLI 和许可文件，不是保存会话的管理目录。

使用当前用户的干净终端，勿用 sudo。检查 Node.js（`^24.22.3 || >=26.13.1`，不含 25.x）和 npm。预留 npm 缓存与 DSH 运行包所需的空间。

```bash
node --version
npm --version
```

### 终端下载

下面的 Bash 示例只下载 [v0.3.0](https://github.com/shkey/dsh-web-cli/releases/tag/v0.3.0)，不会启动 DSH。使用可信的 `curl`、`tar`、`awk` 和 `shasum` 或 `sha256sum`。在原生终端执行，确认系统架构，保留下载目录以便核查。摘要用于检查完整性，不能代替来源验证、签名或公证。

<details>
<summary>展开 Bash 命令：识别平台、下载、校验并解压 CLI</summary>

```bash
(
  set -eu
  case "$(uname -s)-$(uname -m)" in
    Darwin-arm64) platform=darwin_arm64 ;;
    Darwin-x86_64) platform=darwin_amd64 ;;
    Linux-aarch64|Linux-arm64) platform=linux_arm64 ;;
    Linux-x86_64) platform=linux_amd64 ;;
    *) printf 'Unsupported platform\n' >&2; exit 1 ;;
  esac
  base=https://github.com/shkey/dsh-web-cli/releases/download/v0.3.0
  file="dsh-web-cli_0.3.0_${platform}.tar.gz"
  dest="$HOME/dsh-web-cli-0.3.0"
  tmp=$(mktemp -d "$HOME/dsh-download.XXXXXXXX")
  printf 'Download: %s\n' "$tmp"
  cd "$tmp"
  for name in checksums.txt "$file"; do
    curl -qfsSL --proto '=https' --proto-redir '=https' -o "$name" "$base/$name"
  done
  expected=$(awk -v f="$file" '$2 == f && NF == 2 {print $1}' checksums.txt)
  if command -v sha256sum >/dev/null; then
    actual=$(sha256sum "$file")
  else
    actual=$(shasum -a 256 "$file")
  fi
  [ "${actual%% *}" = "$expected" ] || { printf 'SHA-256 mismatch\n' >&2; exit 1; }
  tar -tzf "$file" > contents.txt
  [ "$(LC_ALL=C sort contents.txt)" = "$(printf 'LICENSE\nNOTICE\ndsh-web-cli')" ] || exit 1
  mkdir -m 700 "$dest"
  tar -xzf "$file" -C "$dest"
  "$dest/dsh-web-cli" --version
)
```

</details>

预期显示 `0.3.0` 和 `v0.3.0` 标签所指提交的短哈希。首次使用请跳到[首次安装与登录](#2-首次安装与登录)，已有 Go 实例请跳到[更新步骤](#更新已有-go-实例)，不用再编译。目标已存在时不要覆盖；系统阻止运行时不要关闭安全检查。

### 源码构建

在可信的主线仓库根目录用 Go 1.25+ 构建。源码版使用单独的程序目录，不覆盖发行包。若目录已存在，先停下核对，不要在旧目录中继续。直接构建的版本显示 `dev unknown`，通过命令帮助确认是否支持官方目录交接。

```bash
mkdir -m 700 "$HOME/dsh-web-cli-dev" &&
  go build -trimpath -o "$HOME/dsh-web-cli-dev/dsh-web-cli" ./cmd/dsh-web-cli &&
  cd "$HOME/dsh-web-cli-dev" &&
  ./dsh-web-cli help adopt
```

程序目录和管理根是两回事。换了程序目录，默认仍会找到已有的 Go 实例，不会自动切换数据。

### 新装默认值

| 项目 | v0.1.0 新装 | v0.2.0 和 v0.3.0 新装 |
| --- | --- | --- |
| 数据目录 | 管理根下的 `dsh-home` | 优先 `DSH_WEB_DSH_HOME`，其次 `DSH_HOME`，默认 `~/.dsh` |
| Web 监听 | `127.0.0.1:7788` | `127.0.0.1:3080`，端口占用时报错，不自动换端口 |

管理根仍是 `~/.local/share/dsh-web-cli-go`。`DSH_HOME` 为空白时忽略，支持 `~/` 和相对路径，后者按执行命令时的目录解析；建议使用绝对路径。`DSH_WEB_HOME` 只选择管理根，不再自动隔离数据。要隔离试用须另设空白的 `DSH_WEB_DSH_HOME` 和空闲端口。

### 更新已有 Go 实例

**不要重新执行 `install` 或 `adopt`。** 这个流程只更换管理器，不升级 DSH，不搬移会话，不更改原来的端口。`v0.1.0` 的旧独立实例也不会自动改用 `~/.dsh`。若希望使用另一套已有会话，先看[历史会话指引](reusing-existing-home.md)。

1. 记下原命令路径、`DSH_WEB_HOME`、启动环境和实例状态，保留旧程序。将核验过的 v0.3.0 解压到新程序目录，不覆盖旧二进制。以下示例只用于手动实例；已登记自启的实例按[托管说明](maintenance.md#5-用户级登录自启实验)核对原登记，不直接替换已登记的程序。
2. 用同一用户和原管理根，检查新 CLI 是否能正确识别原实例。不要套用新装端口或强行设置其他数据目录。

```bash
cd "$HOME/dsh-web-cli-0.3.0" && ./dsh-web-cli --version
./dsh-web-cli doctor
./dsh-web-cli version
./dsh-web-cli status --json
```

3. 对照数据根、profile、端口、DSH 版本和原运行状态。若不一致或状态未知，停下排查。已停止的实例保持停止。仅切换快捷入口不会热更新常驻监管者；不便中断时，等下次正常启动即可。
4. 对运行中的手动实例，确认可中断连接和任务后，使用**新版程序**在原环境中重启。若使用官方目录，先确认所有其他写入者均已退出。

```bash
./dsh-web-cli restart && ./dsh-web-cli status --stable-for 15s
```

5. 确认仍是原数据根、版本和端口，监管者与 Host 已换代。本人私下执行 `./dsh-web-cli url` 获取新链接，核对工作区和历史对话。`web_ready` 只表示登录入口可用。

**失败时**：先查状态，不盲目重复重启。仅换了快捷入口时可切回保留的旧程序。若已启动新监管者，必须先核实身份、正常停止并确认没有残留写入者，才考虑用兼容的原程序启动。v0.1.0 不识别从 v0.2.0 起由 `adopt` 接管的官方目录，不能直接用它打开。不要回灌或合并两边的数据。

## 2. 首次安装与登录

仅限全新实例。确认 `DSH_HOME`、`DSH_WEB_*` 没有意外覆盖，默认管理根和数据目录尚不存在，端口 3080 空闲。若已有官方数据，先看[受保护的交接](reusing-existing-home.md#复用已有官方目录)。不要让桌面和 Web 同时写同一目录。源码构建请改用对应的程序目录。

```bash
cd "$HOME/dsh-web-cli-0.3.0" &&
  ./dsh-web-cli doctor &&
  ./dsh-web-cli install --no-autostart
```

预检会短暂尝试绑定端口，不会启动 Host。安装使用独立 npm 前缀，禁用安装脚本，不改全局包。`--no-autostart` 指不注册登录自启，不是只装不启动。npm 阶段最长约 10 分钟。成功后：

```bash
./dsh-web-cli status --stable-for 15s && ./dsh-web-cli url
```

在个人浏览器打开返回的完整登录链接。直接访问根地址看到 401 并不表示安装失败。登录后在官方 Models 页面配置账户或模型提供方。链接等同于凭据，不能发给别人、录屏或粘贴到 Issue。页面可访问不代表模型路由、费用、会话或插件已经验证。

## 3. 日常管理

顶层帮助按任务分组。查看参数时可用 `help <命令>` 或 `<命令> --help`，无需已安装实例。例如：

```bash
./dsh-web-cli help backup
./dsh-web-cli migrate --help
./dsh-web-cli service install --help
```

新终端中使用同一程序和管理根。默认根无需再导出；非默认根需每次指定。安装后端口、数据目录、profile 和版本已固定。程序不生成全局启动器。

```bash
# 在所用版本的程序目录中运行。
./dsh-web-cli status
```

按需选择一条命令。`stop` 和 `restart` 会中断当前连接和运行中的任务。

| 目的 | 命令 |
| --- | --- |
| 查命令、版本、配置位置 | `./dsh-web-cli help`、`./dsh-web-cli version`、`./dsh-web-cli profile` |
| 查看最近 20 条管理事件 | `./dsh-web-cli logs 20` |
| 启动已停止的实例 | `./dsh-web-cli start` |
| 停止手动实例 | `./dsh-web-cli stop` |
| 重启并更换登录链接 | `./dsh-web-cli restart` |

- `start` 后台启动，Web 正常时重复调用不再创建 Host。`run` 是前台监管，先停止后台实例再使用，退出用 Ctrl-C。
- `stop` 只请求本次 Host 优雅退出，等待约 30 秒，不自动强杀。已安装但停止的实例再次停止也成功。`restart` 会中断当前页面，重新执行 `url` 获取本轮链接。
- `url --raw` 只打印链接，勿用于公开流水线。`logs` 默认 40 条，数量允许 1 至 10000，仅展示管理事件，不提供上游原始输出。
- `--version` 仅显示管理器版本和提交；源码直编默认 `dev unknown`。`version` 另列推荐、磁盘安装与运行版本。`profile` 输出预期目录，不保证目录已经生成。
- 已有官方数据用 `adopt`；旧 Bash 迁移用 `migrate`。其他操作如 `upgrade`、`backup`、`restore`、`recover`、私有 Node 及实验性用户服务见[维护手册](maintenance.md)。不提供原地回灌或自动更新。手动实例停用只需停止，系统托管实例先注销。退回旧入口仅适用于旧数据一直独立且未迁移的情况。

## 4. 配置、版本与多实例

| 变量 | v0.3.0 新装规则 |
|---|---|
| `DSH_WEB_NODE` | 可选私有 Node 绝对路径；已安装实例使用原路径 |
| `DSH_WEB_HOME` | 默认 `~/.local/share/dsh-web-cli-go`，保存 `instance.json`、`runtime`、`work`、`run`、`logs` |
| `DSH_WEB_DSH_HOME` | 显式选择数据目录，优先级高于 `DSH_HOME`。普通安装仅接受空白目录 |
| `DSH_HOME` | 官方数据根，默认 `~/.dsh`；不能重定向已安装实例 |
| `DSH_WEB_PORT` | 1024 至 65535，默认 3080；首次安装的 `--port` 优先，之后清除冲突覆盖 |
| `DSH_WEB_PROFILE` | 仅 `web`，不自动选择已有 profile |
| `DSH_WEB_VERSION` | 默认 `0.3.0-rc.5`；新目录另可选 `0.4.0-rc.1` 或 `0.4.0-rc.2` |
| `DSH_WEB_CHANNEL` | `stable` 为离线固定值；`latest`、`next`、`alpha` 可查询，非默认通道安装仍须指定允许的精确版本 |
| `DSH_WEB_REGISTRY` | 默认 `https://registry.npmjs.org`，另允许 `https://registry.npmmirror.com`，使用镜像前自行核实信任关系 |
| `DSH_WEB_AUTOUPDATE` | 安装时仅允许未设置、空值或 `0`。旧版 Python、服务标签配置不用于 Go 版 |

### 跟进官方版本

**CLI 和 DSH 是两套版本。** `--version` 显示管理器本身，`version` 还会列出磁盘上和实际运行中的 DSH。替换 CLI 不会升级 DSH，也不会热更新运行中的监管进程。

```bash
./dsh-web-cli version
./dsh-web-cli check
DSH_WEB_CHANNEL=latest ./dsh-web-cli check --json
```

前两条只查本机。最后一条访问所选 npm registry，查询 `latest`，不安装。也可以把 `latest` 换成 `next` 或 `alpha`。**默认 `stable` 是本项目固定版本，不是 npm 的 `latest`。**

| 查询结果 | 如何判断 |
| --- | --- |
| `data.target` | 本次查询的目标版本。移动标签会变，不把它当成固定升级参数 |
| `data.supported: false` | 该 CLI 还没有验证这个版本。即使命令退出 0，也不能安装；等待支持它的管理器版本 |
| `data.target_newer: true` | 目标在验证列表中高于已装版本。仍需检查实例类型和数据兼容性 |
| `data.adopted: true` | 正在接管外部数据，不走普通 `backup` 或 `upgrade`，先看[交接说明](reusing-existing-home.md) |

例如，v0.3.0 管理的独立 `web` 实例可以从 `0.3.0-rc.5` 评估升级到 `0.4.0-rc.2`。先确认停机窗口、退出系统托管并停写，再按[旁路升级与撤回](maintenance.md#3-旁路升级与撤回)做预检。执行时会先备份，再创建新副本；你决定何时切换。未知版本不判断新旧，不要靠修改 `instance.json` 或全局 npm 安装来绕过检查。

要另试 0.4，在子 Shell 中使用**另一套空目录和端口**，退出后不会切换原终端的管理根。以下示例试完即停。

```bash
(
  export DSH_WEB_HOME="$HOME/.local/share/dsh-web-cli-go-04"
  export DSH_WEB_DSH_HOME="$DSH_WEB_HOME/dsh-home"
  export DSH_WEB_PORT=18789 DSH_WEB_VERSION=0.4.0-rc.2
  ./dsh-web-cli doctor && ./dsh-web-cli install --no-autostart || exit 1
  ./dsh-web-cli status --json
  ./dsh-web-cli stop
)
```

## 5. 状态与退出码

`status --json` 返回 `schema_version`、`state`、`running`、`pid`（Node Host）、`supervisor`（Go PID）、`port`、`installed_version`、`running_version`、`web_ready`、`ready`、`reason_codes`，有原因时另带首个 `reason`。未核实的 PID 和版本为 `null`。判断成功必须看 `state` 和退出码，不要只看单个布尔值。

| `state` | 含义与处理 |
|---|---|
| `web_ready` | 本轮链接已识别，未认证根请求返回 401，未发现已知降级原因。业务探针未实现，`ready` 为 `null` |
| `starting` / `stopping` | 正在变化，稍后再查，不要并行切换 |
| `degraded` | 监管者可达但发现异常。查看 `reason_codes`，例如 `workspace_unavailable`、`auth_unavailable`、`runtime_changed` 或 `layout_changed` |
| `unknown` | 归属不明或记录冲突。`running: false` 不证明已停止，不要强杀或删除锁 |
| `stopped` | 未发现本实例的运行记录和租约；不表示端口一定空闲 |

`status --json --stable-for 15s` 要求同一启动代连续采样就绪。可指定 1 秒到 5 分钟的窗口，最多额外等待 45 秒。短时 `auth_unavailable` 会重新计时；身份、配置或存储异常不会被当成正常。未完成连续验证可能返回 `stabilizing`。普通 `status` 仍是即时检查。

`status` 仅在 `web_ready` 退出 0，其他状态退出 1。一般命令成功为 0，操作失败为 1，用法错误通常为 2。显式指定 `--json` 时，配置冲突和用法错误也返回结构化错误。参阅[脚本与 AI Agent 指南](automation.md)。

### 启动诊断

**以下选项从 v0.3.0 开始提供。** 在新版程序目录中运行。更新 CLI 后可以观察旧监管者，但只有使用 v0.3.0 或更新的监管者启动 Host 后，才有本轮启动记录。不要为了补采样擅自重启。

先区分两个问题：**现在能否打开登录入口**看 `state`；**启动后是否经历过超时**看本轮记录。后者只在监管者内存中保留，停止或换代后不能回看上一次的数据。

```bash
./dsh-web-cli doctor --startup
```

| 启动阶段 | 含义 |
| --- | --- |
| `starting` | Host 已启动，尚未同时观察到登录入口和未认证的 HTTP 401 |
| `warming_up` | 已有首次响应，正在观察连续 15 秒的认证响应 |
| `stable` | 启动期间已观察到连续 15 秒的成功样本。不是对当前状态或业务数据的保证 |
| `unconfirmed` | 首次就绪后约两分钟仍未确认稳定，停止后台采样。检查当前状态和失败原因，不自动重启 |

启动耗时从本次 Host 进程启动算起，不含 npm 安装。TCP 已连接但 HTTP 超时表示未及时取得响应，不能据此判定某个插件或账户有问题。重定向或意外状态码不会被当成成功。未安装、已停止或旧监管者没有启动记录时，诊断会报告不可用，不补造时间。

要现场观察，在自己的终端运行：

```bash
./dsh-web-cli status --watch
```

约每秒显示一次当前状态、连接和 HTTP 耗时。按 Ctrl-C 结束观察，不停止 Host。停止、换代、身份冲突或非暂时性故障会结束观察。实时输出只面向人，脚本使用[单对象 JSON](automation.md#启动指标)。

升级后需要更严格的验收时，可以先观察预热，再开始连续计时。例如：

```bash
./dsh-web-cli status --watch --warmup 45s --stable-for 45s
```

`--warmup` 仅与 `--stable-for` 一起使用，范围 1 秒至 2 分钟，省略则不预热。预热从本次查询开始，不计入连续窗口，也不跳过身份、配置或存储故障。两次采样间隔超过 2.5 秒或观察到认证失败会重置连续计时。上例总时限为 135 秒（预热 45 秒、连续窗口 45 秒、额外等待 45 秒）。到期未完成不是成功，也不代表实例停止。

## 常见问题（FAQ）

- **看不到历史对话或收到 `existing_home`**：先核对[数据目录和工作区](reusing-existing-home.md)。不要换空目录绕过检查，也不要让旧客户端和 Web 同时写入。
- **会话在，自定义模型不在**：先看 `help profile`。只有列出 `--data-home` 的版本才能用 `profile --data-home` 查询已核验布局和归属的数据根；失败就停下。v0.2.0 和 v0.3.0 请按[恢复 Web 模型配置](reusing-existing-home.md#恢复-web-模型配置)先确认已安装，再核对路径。普通 `profile` 显示的是预期 profile 目录。

- **预检端口被占用**：新装时换空闲端口，再跑预检。已安装实例不要临时改端口。不会按端口停止其他程序。
- **目录非空、缺少归属记录或配置冲突**：确认选择的是正确根、正确版本的程序。保留原目录，换新目录试用，不要拷贝、伪造或手改归属文件。
- **安装中断**：若已有有效 `instance.json`，先检查 `status`、`doctor` 和 `logs`；确认停止且安装完整后使用 `start`，不要重复安装。残留 `.installing` 或候选目录时保留现场。
- **换了 Node 或找不到 npm**：启动使用首次安装时的绝对 Node 路径。恢复兼容的原路径后重新预检；`status` 和 `stop` 不要求当前 PATH 能找到 Node。不要直接改 JSON。
- **启动超时或控制连接失败**：先查状态和管理事件。Host 可能仍在写数据；保留 `run/go.json`、`.dsh-web-cli-active` 及数据目录，确认实际归属后再处理。可用 `recover --dry-run` 检查能否隔离失效记录；不能强制接管。
- **工作区或会话不可用**：停止继续写入，保留完整数据和原版本。仅换回旧程序不等于恢复数据。详见[已有实例说明](reusing-existing-home.md)。

## 参考资料

[设计和平台验证](design.md) · [隐私与故障报告](security.md) · [本地 GoReleaser 打包](../CONTRIBUTING.md) · [官方发行记录](https://github.com/deepseek-ai/deepseek-harness/releases)

## English

See the [English quick start](README.en.md) and [maintenance notes](maintenance.md#english). Select one new private manager root per instance. On a fresh install, use the same `DSH_WEB_PORT` for preflight and installation. Use `run` for foreground operation or `start` for background supervision. Only `status` with `state=web_ready` exits zero; `ready` remains unknown. On identity conflicts preserve the files and check for other writers. Never publish the output of `url --raw`. See [existing users](reusing-existing-home.en.md) before changing versions.
