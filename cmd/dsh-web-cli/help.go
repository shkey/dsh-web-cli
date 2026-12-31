package main

import (
	"fmt"
	"io"
	"strings"
)

// 人类帮助与 Agent 能力清单使用同一份公开命令表，不暴露内部握手开关。
type commandSpec struct {
	Name    string `json:"name"`
	Summary string `json:"summary"`
	Usage   string `json:"usage"`
	Effect  string `json:"effect"`
	JSON    bool   `json:"json"`
	Hint    string `json:"hint,omitempty"`
}

type section struct {
	Title    string        `json:"title"`
	Commands []commandSpec `json:"commands"`
}

var catalog = []section{
	{"日常使用", []commandSpec{
		{"status", "查看运行状态", "status [--watch] [--stable-for DURATION [--warmup DURATION]]", "read", true, "例：dsh-web-cli status --watch --warmup 20s --stable-for 15s\n--watch 仅文本，未指定窗口时持续到 Ctrl-C 或状态异常。\n连续窗口 1s 至 5m；可选预热 1s 至 2m，不计入窗口。Web 就绪不代表工作区正常。"},
		{"url", "获取登录链接（敏感）", "url [--raw]", "credential", false, "--raw 仅输出链接。不要把链接交给 Agent、日志或工单。"},
		{"start", "后台启动", "start", "write", true, "仅启动已安装的手动实例。首次安装请查看 help install。"},
		{"stop", "优雅停止", "stop", "write", true, "等待约 30 秒，不按端口强杀。托管实例请查看 help service。"},
		{"restart", "重启并更换登录链接", "restart", "write", true, "会中断当前连接。重启后重新执行 dsh-web-cli url。"},
		{"logs", "查看管理事件", "logs [N]", "read", true, "默认 40 条，范围 1 至 10000。不输出上游原始日志。"},
	}},
	{"安装与诊断", []commandSpec{
		{"doctor", "检查环境和启动状态", "doctor [--startup]", "read", true, "新装前请先选定 DSH_WEB_HOME 和 DSH_WEB_PORT。不会启动 Host。\n--startup 查看本轮启动阶段、耗时和当前认证探测，不会重启。"},
		{"install", "在空目录安装并启动", "install [--port PORT] [--no-autostart]", "write", true, "管理目录 ~/.local/share/dsh-web-cli-go，端口 3080。数据目录按 DSH_WEB_DSH_HOME、DSH_HOME、~/.dsh 选择。已有数据先看 help adopt。\n需要兼容的 Node 和 npm。新装仅支持 web，不注册系统自启。"},
		{"version", "查看管理器和 DSH 版本", "version", "read", true, "--version 只显示管理器版本；version 另查磁盘和运行中的 DSH。"},
		{"check", "检查版本，不升级", "check", "read", true, "stable 查询本地固定版本；latest、next、alpha 访问 registry。"},
		{"profile", "显示 profile 或数据目录", "profile [--data-home]", "read", true, "默认显示预期的 profile 目录，不验证是否存在。\n--data-home 仅在已安装且目录布局和归属校验通过时输出数据根。失败请用 doctor 排查，不要改用默认目录。\n路径可能含用户名，对外分享前请脱敏。"},
		{"run", "前台监管", "run", "foreground", false, "使用 Ctrl-C 退出。日常后台启动请用 start。"},
	}},
	{"维护与恢复", []commandSpec{
		{"backup", "创建停机快照", "backup --dest SNAP", "plan_apply", true, "包含凭据和会话，保存在私有目录。仅支持可验证的隔离实例。"},
		{"verify", "校验快照完整性", "verify --from SNAP", "read", true, "校验摘要，不证明来源可信或业务可用。"},
		{"restore", "恢复到新目录", "restore --from SNAP --dest NEW", "plan_apply", true, "保留原实例和新会话，不自动切换。"},
		{"upgrade", "备份并创建升级副本", "upgrade --to VERSION --backup SNAP --dest NEW", "plan_apply", true, "仅接受已验证的更高精确版本。不会原地降级或启动用户副本。"},
		{"adopt", "复用已有官方 DSH 数据", "adopt --from DATA --source-version VERSION --backup COPY --confirm-stopped", "plan_apply", true, "核实最后写入版本；退出桌面和其他 Host，禁止重拉，制作独立停机冷备。使用 web，保留原数据，不自动启动。"},
		{"migrate", "从旧版迁移", "migrate --from OLD --dest NEW", "plan_apply", true, "默认复制同版本实例。若必须保留外部数据路径，另加：\n  --reuse-home --backup COLD --node NODE [--work-dir DIR]\n必须先停写并准备独立冷副本。接管后旧入口不能继续写入。"},
		{"detach", "撤回外部数据接管", "detach", "plan_apply", true, "先停止实例。仅撤回归属，不回灌数据或切换快捷入口。"},
		{"recover", "隔离失效运行记录", "recover", "plan_apply", true, "必须确认监管者和 Host 均已退出，不会终止未知进程。"},
		{"service", "管理用户级自启", "service status | service install MODE | service remove MODE", "mixed", true, "status 仅读取；install 和 remove 的 MODE 必须是 --dry-run 或 --apply。\n仅限 macOS launchd 和 Linux systemd 用户会话，仍为实验功能。"},
		{"node", "导入私有 Node", "node import --from FILE --sha256 HEX --dest NEW", "plan_apply", true, "仅使用可信官方归档及独立核对的摘要。新装时可设置 DSH_WEB_NODE。"},
	}},
}

func lookup(name string) (commandSpec, bool) {
	for _, group := range catalog {
		for _, cmd := range group.Commands {
			if cmd.Name == name {
				return cmd, true
			}
		}
	}
	return commandSpec{}, false
}

func help(w io.Writer, topic string) (any, error) {
	if topic != "" {
		cmd, ok := lookup(topic)
		if !ok {
			return nil, errUsage
		}
		fmt.Fprintf(w, "%s · %s\n\n  dsh-web-cli %s\n", topic, cmd.Summary, cmd.Usage)
		if cmd.Effect == "plan_apply" {
			fmt.Fprintln(w, "  必选：--dry-run 只预检，或 --apply 执行。路径须为绝对路径。")
		}
		if cmd.JSON {
			fmt.Fprintln(w, "  可选：--json 输出机器可读结果。")
		}
		fmt.Fprintln(w, "\n"+cmd.Hint)
		return cmd, nil
	}
	fmt.Fprintf(w, "dsh-web-cli %s  ·  本机 DSH Web 管理器\n\n用法  dsh-web-cli <命令> [参数]\n", version)
	for _, g := range catalog {
		fmt.Fprintln(w, "\n"+g.Title)
		for _, cmd := range g.Commands {
			fmt.Fprintf(w, "  %-10s%s\n", cmd.Name, cmd.Summary)
		}
	}
	fmt.Fprintln(w, "\n首次使用  dsh-web-cli doctor\n命令详情  dsh-web-cli help migrate\n自动化    dsh-web-cli help --json")
	return map[string]any{"version": version, "commit": commit, "platform": currentPlatform(), "groups": catalog, "status_fields": "top_level", "json_flag": "--json", "modes": []string{"--dry-run", "--apply"}, "exit_codes": map[string]string{"0": "ok", "1": "not_ready_or_failed", "2": "invalid_usage"}}, nil
}

func helpArgs(args []string) (string, bool) {
	if len(args) == 3 {
		group, sub, flag := args[0], args[1], args[2]
		if group == "help" {
			group, sub, flag = args[1], args[2], "--help"
		}
		if (flag == "--help" || flag == "-h") && (group == "node" && sub == "import" || group == "service" && (sub == "status" || sub == "install" || sub == "remove")) {
			return group, true
		}
	}
	if len(args) == 0 {
		return "", true
	}
	switch args[0] {
	case "help", "--help", "-h":
		if len(args) == 1 {
			return "", true
		}
		if len(args) == 2 && !strings.HasPrefix(args[1], "-") {
			return args[1], true
		}
	default:
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			return args[0], true
		}
	}
	return "", false
}
