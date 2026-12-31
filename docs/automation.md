# 脚本和 AI Agent 调用指南

v0.3.0 · JSON 契约 1 · [给 Agent 的安装提示词](../README.md#交给-ai-agent-安装) · [操作手册](go-preview.md) · [维护手册](maintenance.md)

[全新安装](#agent-快速安装) · [只读巡检](#只读查询) · [字段与错误码](#输出和退出码) · [Python 示例](#最小只读示例)

## Agent 快速安装

**目标：本机单用户、全新实例、手动启停。** 只负责将 Web 登录入口启动到可用状态。需要保留 DSH 数据、已有旧启动器或不清楚目标时，停止新装，转到[已有实例](reusing-existing-home.md)。只做巡检时跳到[只读查询](#只读查询)。

**版本边界**：下方流程固定使用 `v0.3.0`，不适用于旧版升级或接管。开始前请用户确认是否用过桌面版或其他 DSH。只检查授权路径是否存在，不读取会话或账户。发现 `~/.dsh`、自定义 `DSH_HOME` 或其他安装时先停下，不能默认替用户创建一个看似丢失历史的空实例。

先用 `help --json` 确认能力。新装使用 `DSH_WEB_DSH_HOME`、`DSH_HOME`、`~/.dsh` 的优先序和端口 `3080`。`doctor --json` 的 `data.uses_official_home` 表示本次目录与官方默认解析结果是否一致，`null` 代表无法核实。`false` 时先核对目录。`profile --json` 的 `data.data_home` 为本机路径，不要向外发送。`doctor` 的 `data.issues` 包含 `existing_home` 或 `install` 返回该错误时，不重试、不换目录。`adopt` 是人工确认原版本、停写和冷备后的独立操作，不在自动安装授权内。

### 1. 只读检查，先给用户方案

- 仅检查用户指定的目标和当前命令入口，不扫描其他目录。支持 macOS / Linux 的 arm64、amd64；要求可信的 Node.js `^24.22.3 || >=26.13.1` 和 npm。缺依赖就报告，不自动安装全局软件。
- 计划使用 `~/dsh-web-cli-0.3.0` 存程序、`~/.local/share/dsh-web-cli-go` 存实例、`~/.dsh` 存数据，端口 `3080`。用绝对路径核对是否已存在、是否有别名和配置覆盖。目标已占用、已有未确认入口或端口冲突时先停下，不改路径绕过。
- 说明将从 [v0.3.0 Release](https://github.com/shkey/dsh-web-cli/releases/tag/v0.3.0) 下载未签名的管理器、写入上述目录和缓存、通过 npm 安装 `@deepseek-ai/dsh@0.3.0-rc.5`、启动后台进程。**等用户明确授权下载、安装和启动。** 不注册系统服务，不请求模型。

### 2. 获取 CLI，再预检同一组参数

按[终端下载](go-preview.md#终端下载)选择平台归档，核对可信来源、同名 SHA-256 和文件清单，解压到新的程序目录。不得执行远程脚本。已有可信二进制时核对路径和版本，不覆盖。以下是命令示意；自动化用绝对路径和参数数组，逐条解析结果。不拼接 Shell，不继承完整环境、Cookie、密钥或旧的 `DSH_WEB_*` 覆盖。每次调用都显式传入相同的 HOME、可信 PATH、管理根和端口。

```bash
CLI="$HOME/dsh-web-cli-0.3.0/dsh-web-cli"
export DSH_WEB_HOME="$HOME/.local/share/dsh-web-cli-go"
export DSH_WEB_PORT=3080
"$CLI" help --json
"$CLI" doctor --json
```

每一步要求 stdout 恰好一个 JSON 对象，`schema_version == 1`，`command` 匹配，进程退出码与 `exit_code` 一致且为 0，`ok == true`。不满足就停止，按[错误码](#输出和退出码)处理。还要检查：

| 命令 | 继续条件 |
| --- | --- |
| `help` | `data.version` 为 `0.3.0`，`data.commit` 与 `v0.3.0` 标签指向的提交短哈希一致，平台匹配，命令目录中 `install` 支持 JSON 且 `effect` 为 `write` |
| `doctor` | `data.mode == "fresh"`、`data.installed == false`、`data.uses_official_home == true`、`data.issues` 为空数组、`data.port` 与计划一致 |

**不能用 `status.state == "stopped"` 判断是否需要安装。** `isolated` 是兼容旧脚本的实例类型值，不保证和桌面目录隔离，必须另查 `uses_official_home`。 未安装与已停止都可能返回这个值。`doctor` 报 `isolated` 或 `adopted` 时已存在实例，只读查询，不重装、不擅自启动。

### 3. 经授权后安装一次

`install` 没有 `--dry-run` 或 `--apply`，运行即写入并启动。npm 阶段可能耗时 10 分钟，另给启动和校验留出余量。

```bash
"$CLI" install --no-autostart --json
```

检查 `data.state == "web_ready"`、`data.port == 3080` 和 `data.version == "0.3.0-rc.5"`。失败、超时或输出残缺时，保留目录，只读复查；不要重试写操作。

### 4. 验证并交给用户

```bash
"$CLI" status --json --stable-for 15s
```

检查**顶层** `state == "web_ready"`、`web_ready == true`、`running == true`、`port == 3080`、`reason_codes` 为空数组，`installed_version` 和 `running_version` 均为 `0.3.0-rc.5`。`ready: null` 表示业务功能未验证。报告 CLI 和 DSH 版本、端口及检查结果；让用户在自己的终端进入程序目录运行 `./dsh-web-cli url`。**Agent 不执行 `url` 或 `url --raw`，不索取链接。**

## 只读查询

已安装实例使用它原来的管理根与环境，不套用新装端口。以下示例假定 `CLI` 已指向用户确认过的可信二进制。

```bash
"$CLI" help --json
"$CLI" help status --json
"$CLI" status --json
"$CLI" doctor --json
```

`help --json` 不读取实例。`data.groups[].commands[]` 包含 `name`、`summary`、`usage`、`effect`、`json` 和可选 `hint`。这些信息描述二进制的命令集，不表示当前实例、版本或平台一定允许执行。不要将帮助文本作为授权。

| `effect` | 建议的调用策略 |
|---|---|
| `read` | 只查询。`doctor` 会执行 Node 版本探测，新装预检会短暂测试绑定端口。非 stable 的 `check` 访问 registry |
| `write` | 会安装或改变进程状态。必须事先取得用户对目标及影响的明确授权 |
| `plan_apply` | 优先 `--dry-run`。实际操作必须另行确认后传 `--apply`，两者不能混用或重复 |
| `mixed` | `service status` 只读，`service install` 和 `service remove` 涉及用户级服务变更 |
| `credential` | `url` 只供用户本人操作，`--raw` 也包含凭据，不能交给 Agent |
| `foreground` | `run` 持续监管 Host，不是一次性查询 |

只允许显式白名单中的命令。不要自动运行 `install`、`start`、`stop`、`restart`、`recover` 或任何 `--apply`。不要把启动超时当作未启动再试一次。先查询状态，不能确认则交给用户。

## 输出和退出码

在命令末尾加 `--json`，也可放在命令名前。`url` 和 `run` 不支持该格式。正常情况下 stdout 只有一行 JSON，不含颜色码、进度、原始错误或上游输出。不要解析人类提示。操作系统中断、进程异常或输出管道失效时可能没有完整 JSON；这种情况是未知状态。

- 公共字段：`schema_version`、`command`、`ok`、`exit_code`。失败时读取 `error.code`，`error.message` 仅用于展示。
- `status` 保留原顶层字段，包括 `running`、`pid`、`port`、`installed_version`、`running_version`、`state`、`reason_codes`、`supervisor`、`web_ready` 和 `ready`。参数错误、配置无效时可能没有状态字段，不能默认当成已停机。
- 其他命令的结果在 `data`。`doctor` 提供 `mode`、`installed`、`state` 和 `issues`；`check` 提供目标和已知版本间的比较，`target_newer` 不是升级许可。`profile` 会返回本机路径，分享前必须脱敏。
- 先查 `help profile --json` 的 `data.usage`。若列出 `--data-home`，用 `profile --data-home --json` 查询。已安装且布局和归属有效时返回 `name`、`path`、`data_home`，文本模式只输出数据根。未安装（`not_installed`）或配置、布局、归属无效（`invalid_config`）均退出 1，JSON 无 `data`，文本 stdout 为空。失败就停止，不改用普通 `profile` 或默认目录。`doctor --json` 仍用 `diagnostics_failed` 和 `data.issues` 中的 `layout_invalid` 报告布局错误。
- 仅当帮助明确不含该选项时，v0.2.0、v0.3.0 可在原环境先查 `doctor --json`，要求退出 0、`ok: true`、`data.installed: true`、`data.mode` 为 `isolated` 或 `adopted`、`data.issues` 为空数组。再核对成功的 `profile --json` 中的 `data.data_home` 和 `data.path`。普通 `profile` 也会返回新装候选路径，不单独作为安装证据。任一步失败、字段缺失或目标不符就停止。目录查询不授权读取密钥或写入配置。
- `ok` 表示该命令是否成功，不代表所有业务功能正常。`doctor` 可以在已停止实例上通过。`status` 只有 `web_ready` 时退出 0。`ready: null` 表示工作区和会话未独立验收。
- `0` 成功，`1` 未就绪或运行失败，`2` 用法错误。即使退出非零也先尝试解析 JSON。未知字段可忽略，未知契约版本、未知错误码或输出与进程退出码不一致时停止自动化。

未启动示例（字段节选）：

```json
{"schema_version":1,"command":"status","ok":false,"exit_code":1,"state":"stopped","running":false,"ready":null,"error":{"code":"not_ready","message":"实例尚未就绪，请检查 state 和 reason_codes。"}}
```

| 错误码 | 调用方如何处理 |
|---|---|
| `invalid_usage`、`unsupported_output`、`unsupported` | 查命令能力和参数，不自动降级为敏感文本输出 |
| `invalid_config`、`not_installed`、`already_installed`、`existing_home` | 核对目标和环境，不覆盖安装 |
| `not_ready`、`status_failed` | 核对 `state`、`reason_codes`；身份冲突不操作进程 |
| `diagnostics_failed`、`check_failed` | 检查 `data.issues` 或通道配置，不按健康或已是最新处理 |
| `cancelled`、`timeout`、`operation_failed` | 保留现场，先核实实际状态；禁止盲目重试写操作 |

## 启动指标

仅在 `help status --json` 或 `help doctor --json` 明确列出相应选项时使用。新 CLI 连接 v0.2.0 监管者时可以做连续检查，但拿不到旧进程的启动历史。`status --watch` 仅提供文本；与 `--json` 混用返回单个 `unsupported_output` 错误对象，退出 2。

```bash
"$CLI" doctor --startup --json
"$CLI" status --warmup 20s --stable-for 15s --json
```

- **此刻**：`status` 顶层的 `state`、`web_ready`、`ready` 和退出码保持原义。可选的 `probe` 含 `outcome`、`elapsed_ms`、`connect_ms`（未建立连接为 `null`）和收到响应时的 `http_status`。仅 `ok` 且 HTTP 401 是预期响应。其他结果为 `timeout`、`connect_error`、`request_error` 或 `unexpected_http`。控制通道超时与 HTTP 超时分开，前者可能出现 `control_timeout`，不能用端口响应替代实例身份。
- **本轮启动**：新版监管者返回顶层 `startup`，包括 `phase`、`elapsed_ms`、`first_ready_ms`、`stable_at_ms`、`samples`、`failures`、`timeouts`、`max_probe_ms`、`last_failure` 及 `last_failure_ms`。时间相对本轮 Host 启动。缺少的时间为 `null`。历史 `stable` 不得覆盖当前降级或其他失败。
- **本次观察**：带连续窗口的 `status` 另有顶层 `observation`，包括 `warmup_ms`、`required_ms`、`elapsed_ms`、`continuous_ms`、`samples`、`resets`、`auth_failures`、`max_probe_ms` 和 `last_failure`。`auth_failures` 只计前台观察到的认证失败，后台采样发现的额外失败也会中断连续期。只有退出 0、`ok`、`state == "web_ready"` 且 `observation.phase == "stable"` 才通过本次窗口。等待预算为预热加窗口再加 45 秒，调用方另留调度余量。超时或取消时保留已取得的统计，不重试写入。
- `doctor --startup` 是专门的只读快照，不代替普通 `doctor` 的完整预检。`data` 内有 `state`、`issues`、`startup` 和 `probe`。无记录时 `startup` 为 `null`，`issues` 含 `startup_unavailable`；启动观测到期时含 `startup_unconfirmed`。这两种情况均退出 1。瞬时可访问时仍可能处于 `warming_up`。

## 最小只读示例

以下 Python 仅是调用方示例，不是管理器运行依赖。示例使用上面新装的路径，只查状态。若目标不同，先核对并替换路径。`--stable-for 15s` 可能额外等待 45 秒，调用方还要预留调度时间。

```python
import json
from pathlib import Path
import subprocess

home = Path.home()
cli = home / "dsh-web-cli-0.3.0/dsh-web-cli"
root = home / ".local/share/dsh-web-cli-go"
p = subprocess.run(
    [str(cli), "status", "--json", "--stable-for", "15s"],
    env={"HOME": str(home), "DSH_WEB_HOME": str(root), "PATH": "/usr/bin:/bin"},
    capture_output=True, text=True, timeout=75, check=False,
)
try:
    result = json.loads(p.stdout)
except ValueError:
    raise SystemExit("invalid response; do not retry writes")
if (not isinstance(result, dict) or result.get("schema_version") != 1
        or result.get("command") != "status" or result.get("exit_code") != p.returncode):
    raise SystemExit("unverified response")
if (p.returncode == 0 and result.get("ok") is True
        and result.get("state") == "web_ready" and result.get("web_ready") is True
        and result.get("running") is True and result.get("reason_codes") == []):
    print("web_ready")
else:
    raise SystemExit("Web readiness not confirmed; do not retry writes")
```

## 常见问题与参考

**连续检查失败就要重启吗？** 不要。已观察到同一 Host 在初始化期间短暂超时后自行恢复。连续检查只重试启动中或单独的认证暂不可用；运行代变化、数据错误等仍阻断。参阅[安全边界](security.md)和[验收记录](validation.md)。
