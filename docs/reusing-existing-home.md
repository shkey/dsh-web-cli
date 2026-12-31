# 找回历史对话：先核对数据目录，再选择入口

2026-12-30 · 适用于原 Bash、桌面版、独立 CLI 和早期 Go 快照用户 · [English](reusing-existing-home.en.md)

**Web 列表空了不等于文件被删除。** 在安装 CLI 的目录，用原来的终端环境只读检查：

```bash
./dsh-web-cli --version
./dsh-web-cli doctor
./dsh-web-cli profile
```

- `doctor` 的「数据目录」是会话和工作区所在的根。官方默认是 `~/.dsh`，也可以由 `DSH_HOME` 指定。会话通常在 `sessions/`，工作区等状态在 `storages/`。切换终端当前目录不是找回会话的方法。
- **如果看到 `~/.local/share/dsh-web-cli-go/dsh-home`**，这是 `v0.1.0` 的独立数据。保留它和官方目录，两边都可能有新增会话。确认两边没有共享写入后，可以先回到原客户端、原版本和原目录查看历史。不要覆盖目录、单拷会话文件、改写 `instance.json` 或伪造归属。
- 即使根目录相同，还要核对工作区、归档筛选、存储版本和插件。Web 用 `profiles/web`，桌面用 `profiles/desktop`；官方 CLI 不允许启动 `desktop`。会话共用不代表桌面插件、权限或界面设置完全相同。

## 恢复 Web 模型配置

对话在数据根中，模型提供方和默认模型由当前 profile 配置，认证信息又由 DSH 单独管理。比如 Magpie 已在本机运行，但它配置的是 `~/.dsh`，而旧版独立实例仍使用自己的 `dsh-home`，此时 Web 可能只列出 DeepSeek 账号的模型。重启不会导入另一处配置。

1. 在原 Go 实例的终端环境中执行 `./dsh-web-cli help profile`，按帮助选择查询方式：
   - **列出 `--data-home`**：执行 `./dsh-web-cli profile --data-home`，成功后再用 `./dsh-web-cli profile` 核对 profile 目录。前者核验安装布局和数据归属。失败就停下，用 `doctor` 排查，不要改用普通 `profile` 的结果或默认目录。
   - **帮助正常但未列出该选项（v0.2.0、v0.3.0）**：先运行 `./dsh-web-cli doctor --json`，必须成功且 `data.installed` 为 `true`、`data.mode` 为 `isolated` 或 `adopted`、`data.issues` 为空数组。再运行 `./dsh-web-cli profile --json`，成功后核对 `data.data_home` 和 `data.path`。单独查询 `profile` 可能得到未安装时的候选路径。
   - 帮助或查询失败、字段缺失、路径为空或与原实例不符时，不要继续配置。
2. 若提供方工具支持同时选择数据根和 profile，先确认可以中断任务、停写并冷备，再按工具说明指定核实过的两个目标。不要同时启动第二个 Host。
3. 若工具不支持选择目标，在当前 Web 的 **Models** 中按提供方说明添加端点、协议和模型，并由本人录入对应凭据。不要整份覆盖 `cordis.patch.yml` 或 `.credentials.yaml`，也不要把密钥放进命令行、日志或 Issue。选好默认模型后用新对话验证。Magpie 的 Artifacts MCP 是独立的工具集成，不是显示模型列表的前提；仅在需要且信任该程序时另行启用。
4. 若停过机，用原环境 `./dsh-web-cli start`，重新获取登录链接。检查提供方、默认模型和原有对话；`web_ready` 不验证模型调用。仅为恢复模型无需 `install`、`adopt` 或搬移会话。

**针对 DSH 0.3.0-rc.5 的核对清单**（其他版本以官方说明为准）：

| 现象 | 在当前实例中核对 |
| --- | --- |
| 模型列表没有 Magpie | 当前 profile 的 `cordis.patch.yml` 中，`llm-pi-ai` 的 `config.providers` 是否包含所需协议和模型。不能只看本地服务端口。 |
| 列表可见但提示缺少凭据 | 对应的 `apiKeyEnv` 是引用名，不是密钥。通过当前实例的 Models 设置该引用，不要从另一数据根复制整个凭据库。 |
| 新建对话仍选错模型 | `agent-default-model` 的 `provider` 和 `model` 应匹配同一条已配置路由，旧对话可能保留单独的选择。 |
| 能聊天但没有 Artifacts 工具 | 单独检查当前 profile 的 MCP 客户端及受信任的 Magpie 程序，勿批量导入其他 profile 的启动命令。 |

## 复用已有官方目录

使用 [v0.3.0 发行包](go-preview.md#1-获取程序)，进入新版程序目录，先确认 `help adopt` 可用。已有 Go 实例如果只需更换管理器，请改看[更新已有 Go 实例](go-preview.md#更新已有-go-实例)。这条路径只适用于可信的普通官方 `desktop` 或 `web` 配置，不合并已有 Go 数据。旧 Bash 用户请用下方旧版流程。

1. 独立确认最后写入该目录的 DSH 精确版本。`--source-version` 是你的确认，工具无法从会话文件自动证明它正确。版本未知、未支持或目录曾被更高版本升级，先停下。
2. 彻底退出桌面 App、其他 CLI 和所有共享这个目录的 Host，确认不会自动重启。关窗口不一定代表退出。`--confirm-stopped` 是人工确认；端口空闲和管理器租约都不能排除外部写入者。
3. 停写后，按系统备份方式把**完整数据根**复制到另一个全新私有目录，包含隐藏文件、数据库和伴随文件。源与备份目录均要求权限 0700。保管好凭据，不要上传、不要用硬链接。交接会拒绝软链接（包括目录内的相对链接）。若有软链接、自定义插件或非默认配置，先人工核查，不要绕过检查。
4. 将 `DATA`、`COLD`、`NEW`、`VERSION` 分别设为原数据根绝对路径、冷副本根绝对路径、全新管理根绝对路径、已核实的原版本。`NEW` 与数据根须支持同卷硬链接，便于日后撤回。下面用独立管理根，保留旧 Go 实例。先清除冲突的版本和端口覆盖，检查 3080 空闲。

```bash
export DSH_WEB_HOME="${NEW:?set NEW}"
export DSH_WEB_DSH_HOME="${DATA:?set DATA}"
./dsh-web-cli adopt --from "$DATA" --source-version "${VERSION:?set VERSION}" \
  --backup "${COLD:?set COLD}" --confirm-stopped --dry-run
```

核对预检显示的原数据路径、管理根、精确版本和端口。若原程序重新写过数据，必须再次停写并重做冷备。只有在同一终端、同一组参数下预检通过且用户同意绑定后才能执行。安装会联网获取同版本官方运行包，复查冷副本并写入管理描述和归属，不自动启动、不导入或删除会话。

```bash
./dsh-web-cli adopt --from "$DATA" --source-version "$VERSION" \
  --backup "$COLD" --confirm-stopped --apply
```

确认其他写入者仍已退出，再在相同环境中启动。首次启动可能创建 `profiles/web`，也可能运行原有任务。每次重新启动前都要排除并发写入。

```bash
./dsh-web-cli doctor && ./dsh-web-cli start && ./dsh-web-cli status --stable-for 15s
```

确认 `doctor` 显示的是刚绑定的目录和 `web` profile。由本人在该终端私下执行 `./dsh-web-cli url` 登录，检查原工作区和多条已知对话。只看到 `web_ready` 不能确认历史完整。出现异常先停写、保留双方数据和冷备。新终端始终指定同一 `DSH_WEB_HOME`；已有实例不随 `DSH_HOME` 自动切换。

**撤回**：保留 `NEW` 和原程序目录，先用 `doctor` 核对目标，再在正确的管理根下 `stop`，确认没有残留写入者，执行 `detach --dry-run`，经确认后 `detach --apply`。这只撤销管理归属，不还原数据、不自动启动旧版。确认数据兼容再回原应用。接管后不允许安装自启服务，不能用普通 `backup` 或 `upgrade` 处理。

## 旧 Bash 实例

对已停止、已识别且使用默认 `web` 的 Bash 实例，可按[维护手册](maintenance.md)预检并生成同版本独立副本。对已经使用独立外部数据根和自定义 profile 的旧实例，可在完整停机冷备后使用专门的 `migrate --reuse-home` 同版本交接；普通新装仍不能使用已有目录。如果已有会话、插件或工作区，保留原入口、管理根、数据根、版本和 profile。不要用安装命令重建现有运行环境，也不要将 Go 管理目录指向 `~/.dsh`。

## 确认现在用的是哪个入口

| 入口 | 如何辨认 | 继续使用 |
|---|---|---|
| Bash | 仓库 `bin/dsh-web-cli` 或旧安装生成的启动器，默认根 `~/.local/share/dsh-web-cli` | 保持原启动器和源码检出路径有效；不要覆盖原 runtime |
| 桌面或其他 CLI | 可能共享 `~/.dsh`、独立 profile 或插件 | 继续由原软件管理，不能同时写同一数据根 |
| 早期 Go 快照 | 曾使用不同默认根、控制协议或没有归属文件 | 保留原程序；用原程序停止。不要直接替换二进制或补写归属文件 |
| Go 普通安装 | `doctor --json` 的 `data.mode` 为 `isolated` | 使用原管理根；符合条件时可做停机备份、旁路升级和恢复 |
| Go 外部数据接管 | `doctor --json` 的 `data.mode` 为 `adopted` | 保留原版本和数据路径，不支持普通 `backup` 或 `upgrade` |

旧 Bash 启动器保存了安装时的配置。请在原终端、原环境下用**实际启动器**查询。例如仅在使用旧默认安装路径时：

```bash
"$HOME/.local/share/dsh-web-cli/bin/dsh-web-cli" doctor
"$HOME/.local/share/dsh-web-cli/bin/dsh-web-cli" status --json
```

旧版 `DSH_WEB_DSH_HOME` 可指向已有数据，`DSH_WEB_PROFILE` 需与之匹配。这是旧行为说明，不是新装步骤。旧版日志可能含登录凭据；旧版自启、自动更新和跨代回滚不作为可靠恢复方法。不要用端口是否可访问来判断数据目录归属。

## 不迁移，如何并行试用？

使用干净终端，按[用户手册](go-preview.md)显式指定不同的 `DSH_WEB_HOME`、`DSH_WEB_DSH_HOME` 和 `DSH_WEB_PORT`。只更换管理根不能保证数据隔离。两个实例的管理根、实际数据根和端口必须全部不同。停止试用时仅对新根执行 Go 的停止命令；原实例继续通过原入口操作。

## 为什么不能只回退二进制？

0.4 可能把非空工作区和任务写成 v3，0.3 的 v2 读取器不能据此恢复数据。即使能登录并打开首页，工作区仍可能不可用。程序回退和数据恢复是两件事。

进行独立迁移评估前，先核对所有写入者、服务重拉机制、精确版本、数据根、profile、插件及其绝对路径。停止写入后保留完整且可恢复的备份，包括会话、存储、凭据、插件数据和启动配置。只在隔离副本上演练，核对非空工作区、任务、会话及重启后的数据；不要覆盖升级后新增的会话。程序不自动切换写入者，也不自动验证所有业务数据。

## 常见问题与参考

- **看到目录非空或缺少归属文件**：这是保护性拒绝。不要删目录或把旧文件移到新目录中绕过检查。
- **旧目录一直被重建**：检查是否仍有旧进程、登录启动项或插件引用。不要批量替换聊天记录或索引中的路径。
- [安全说明](security.md) · [上游工作区变更](https://github.com/deepseek-ai/deepseek-harness/blob/dsh-v0.4.0-rc.1/docs/upgrade-guide/v0.4.0-alpha.1/workspace-identity-by-id/guide.zh.md) · [返回首页](../README.md)
