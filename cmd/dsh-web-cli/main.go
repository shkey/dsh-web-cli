package main

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"syscall"

	"github.com/shkey/dsh-web-cli/internal/dsh"
	"github.com/shkey/dsh-web-cli/internal/instance"
	"github.com/shkey/dsh-web-cli/internal/manager"
	"github.com/shkey/dsh-web-cli/internal/service"
)

var version = "dev"
var commit = "unknown"
var errUsage = errors.New("用法错误，请查看 dsh-web-cli help")
var errUnhealthy = errors.New("实例未就绪")

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := execute(ctx, os.Args[1:])
	cancel()
	if err != nil {
		os.Exit(exitCode(err))
	}
}

func (o *output) dispatch(ctx context.Context, args []string) error {
	op, rest := args[0], args[1:]
	if runtime.GOOS == "windows" && os.Getenv("DSH_WEB_EXPERIMENTAL_WINDOWS") != "1" {
		switch op {
		case "--version", "--help", "-h", "help", "status", "version", "doctor", "profile", "check", "stop":
		default:
			o.code = "unsupported"
			return errors.New("Windows 仍为原型，须在隔离测试机显式设置 DSH_WEB_EXPERIMENTAL_WINDOWS=1")
		}
	}
	var port string
	var needsInstance bool
	var dataHome bool
	logCount := 40
	var opts manager.ObserveOptions
	switch op {
	case "--version":
		if len(rest) > 0 {
			return errUsage
		}
		o.data = map[string]string{"version": version, "commit": commit}
		fmt.Fprintln(o.text, version, commit)
		return nil
	case "install":
		f := flag.NewFlagSet(op, flag.ContinueOnError)
		f.SetOutput(io.Discard)
		f.Func("port", "端口", func(v string) error {
			if v == "" || port != "" {
				return errUsage
			}
			port = v
			return nil
		})
		manual := f.Bool("no-autostart", true, "不登记系统服务")
		if err := f.Parse(rest); err != nil || f.NArg() != 0 || !*manual {
			return fmt.Errorf("%w；只支持手动 install [--no-autostart] [--port PORT]", errUsage)
		}
	case "status":
		var err error
		opts, err = o.statusOptions(rest)
		if err != nil {
			return err
		}
	case "doctor":
		if len(rest) != 0 && (len(rest) != 1 || rest[0] != "--startup") {
			return errUsage
		}
	case "url":
		needsInstance = true
		if len(rest) > 1 || len(rest) == 1 && rest[0] != "--raw" {
			return errUsage
		}
	case "logs":
		needsInstance = true
		if len(rest) == 1 {
			n, e := strconv.Atoi(rest[0])
			if e != nil || n < 1 || n > 10000 {
				return errUsage
			}
			logCount = n
		}
		if len(rest) > 1 {
			return errUsage
		}
	case "service":
		needsInstance = true
		if !(len(rest) == 1 && rest[0] == "status" || len(rest) == 2 && (rest[0] == "install" || rest[0] == "remove") && (rest[1] == "--apply" || rest[1] == "--dry-run")) {
			return errUsage
		}
	case "run":
		needsInstance = true
		if len(rest) > 1 || len(rest) == 1 && rest[0] != "--managed" && rest[0] != "--handshake" {
			return errUsage
		}
	case "profile":
		if len(rest) != 0 && (len(rest) != 1 || rest[0] != "--data-home") {
			return errUsage
		}
		dataHome = len(rest) == 1
		needsInstance = dataHome
	case "start", "stop", "restart":
		needsInstance = true
		fallthrough
	case "version", "check":
		if len(rest) > 0 {
			return errUsage
		}
	case "node":
		return o.importNode(ctx, rest)
	case "adopt", "migrate", "backup", "restore", "verify", "upgrade", "recover", "detach":
		return o.maintain(ctx, op, rest)
	case "auto-upgrade", "remove", "rollback":
		o.code = "unsupported"
		return errors.New("不支持此操作。恢复请用 restore，注销托管请用 service remove。")
	default:
		return errUsage
	}
	c, installed, err := instance.Load(port)
	if err == nil && dataHome && installed {
		err = c.CheckLayout()
	}
	if err != nil {
		o.code = "invalid_config"
		if dataHome {
			// 配置和布局错误可能包含本机路径，不作为配置目标输出。
			return errors.New("无法核实实例配置或数据目录归属，请运行 doctor 排查")
		}
		return err
	}
	if needsInstance && !installed {
		o.code = "not_installed"
		return errors.New("未找到 Go 实例描述，请在空目录安装；不会接管旧脚本的进程")
	}
	switch op {
	case "install":
		if installed {
			o.code = "already_installed"
			return errors.New("已安装，未重装或降级。使用 start 启动")
		}
		if err := manager.Install(ctx, c); err != nil {
			if errors.Is(err, manager.ErrExistingHome) {
				o.code = "existing_home"
			}
			return err
		}
		c, installed, err = instance.Load(port)
		if err != nil || !installed {
			return errors.Join(errors.New("无法读取新安装"), err)
		}
		fmt.Fprintln(o.text, "已安装 DSH", c.Version, c.Root)
		return o.start(ctx, c)
	case "profile":
		o.data = map[string]string{"name": c.Profile, "path": c.ProfilePath(), "data_home": c.Data}
		if dataHome {
			fmt.Fprintln(o.text, c.Data)
		} else {
			fmt.Fprintln(o.text, c.ProfilePath())
		}
		return nil
	case "version":
		fmt.Fprintf(o.text, "dsh-web-cli  %s (%s)\n", version, commit)
		st, err := manager.Inspect(ctx, c)
		if err != nil {
			return err
		}
		o.data = map[string]any{"version": version, "commit": commit, "default_dsh": instance.Pin, "installed_version": st.Installed, "running_version": st.RunningVersion}
		fmt.Fprintf(o.text, "DSH 运行     %s\nDSH 安装     %s\n新装默认     %s（不会自动切换）\n", display(st.RunningVersion), display(st.Installed), instance.Pin)
		return nil
	case "check":
		channel := cmp.Or(os.Getenv("DSH_WEB_CHANNEL"), "stable")
		target, err := dsh.Target(ctx, channel)
		if err != nil {
			o.code = "check_failed"
			return err
		}
		var pinned *string
		if installed {
			pinned = &c.Version
		}
		o.data = map[string]any{"channel": channel, "target": target, "supported": dsh.Supported(target), "configured_version": pinned, "target_newer": installed && dsh.Forward(c.Version, target), "adopted": c.Adopted()}
		fmt.Fprintf(o.text, "通道目标  %s  (%s)\n", target, channel)
		if installed {
			fmt.Fprintf(o.text, "当前固定  %s\n", c.Version)
			fmt.Fprintln(o.text, dsh.CompareTarget(c.Version, target))
		}
		if !dsh.Supported(target) {
			fmt.Fprintln(o.text, "目标尚未验证，不能安装。")
		}
		return nil
	case "status":
		st, err := manager.Observe(ctx, c, opts)
		if opts.Progress != nil && opts.StableFor == 0 && errors.Is(err, context.Canceled) {
			fmt.Fprintln(o.text, "已结束观察，未操作实例。")
			return nil
		}
		o.showStatus(st, installed)
		if err != nil {
			o.code = "status_failed"
			return err
		}
		if st.State != "web_ready" || !st.WebReady || len(st.ReasonCodes) != 0 {
			return errUnhealthy
		}
		return nil
	case "doctor":
		if len(rest) == 1 {
			return o.startupDoctor(ctx, c, installed)
		}
		return o.doctor(ctx, c, installed)
	case "start":
		return o.start(ctx, c)
	case "run":
		if len(rest) > 0 && rest[0] == "--handshake" {
			watch, cancel := context.WithCancel(ctx)
			defer cancel()
			go func() {
				var b [1]byte
				if _, err := io.ReadFull(os.Stdin, b[:]); err != nil || b[0] != 1 {
					cancel()
				}
			}()
			return manager.Run(watch, c, false)
		}
		return manager.Run(ctx, c, len(rest) > 0)
	case "service":
		if rest[0] == "status" && o.machine {
			registered, err := service.Registered(ctx, c)
			if err != nil {
				o.code = "status_failed"
				return err
			}
			o.data = map[string]any{"action": "status", "registered": registered}
			return nil
		}
		o.data = map[string]any{"action": rest[0], "dry_run": len(rest) == 2 && rest[1] == "--dry-run"}
		return manager.Service(ctx, c, rest[0], len(rest) == 2 && rest[1] == "--apply", o.text)
	case "stop", "restart":
		if op == "restart" {
			if _, err := manager.CheckStart(ctx, c); err != nil {
				return fmt.Errorf("重启预检失败，未停止：%w", err)
			}
			if err := dsh.DataCheck(c); err != nil {
				return fmt.Errorf("存储预检失败，未停止：%w", err)
			}
		}
		if err := manager.Stop(ctx, c); err != nil {
			return err
		}
		o.data = map[string]string{"state": "stopped"}
		fmt.Fprintln(o.text, "已停止。")
		if op == "restart" {
			return o.start(ctx, c)
		}
		return nil
	case "url":
		u, err := manager.URL(ctx, c)
		if err != nil {
			return err
		}
		if len(rest) == 0 {
			fmt.Fprintln(o.text, "以下链接等同登录凭据，请勿分享：")
		}
		fmt.Fprintln(o.text, u)
		return nil
	case "logs":
		return o.logs(c, logCount)
	}
	return errUsage
}
func display(s *string) string {
	if s == nil {
		return "—"
	}
	return *s
}
func (o *output) start(ctx context.Context, c instance.Config) error {
	if err := manager.Start(ctx, c); err != nil {
		o.data = map[string]any{"state": "unknown", "port": c.Port}
		return err
	}
	o.data = map[string]any{"state": "web_ready", "port": c.Port, "version": c.Version}
	fmt.Fprintf(o.text, "Web 已就绪  ·  %s（首次可访问，不代表持续稳定）\n持续检查：dsh-web-cli status --stable-for 15s\n登录：dsh-web-cli url（链接请勿分享）\n", c.Address())
	return nil
}
func (o *output) doctor(ctx context.Context, c instance.Config, installed bool) error {
	mode := "fresh"
	label := "安装前检查"
	if installed {
		mode = "isolated"
		label = "已安装实例"
		if c.Adopted() {
			mode = "adopted"
			label = "同版本接管"
		}
	}
	fmt.Fprintf(o.text, "%s  ·  %s\n\n管理目录  %s\n数据目录  %s\nProfile   %s\n", label, c.Address(), c.Root, c.Data, c.Profile)
	var official *bool
	if home, err := instance.OfficialHome(); err == nil {
		same := c.Data == home
		official = &same
		if !same {
			fmt.Fprintln(o.text, "注意：当前数据目录与官方 DSH 默认目录不同。历史会话可能在另一目录；不会自动切换或合并。")
		}
	}
	codes := []string{}
	var problems []error
	add := func(code string, err error) {
		if err != nil {
			codes = append(codes, code)
			problems = append(problems, fmt.Errorf("%s：%w", code, err))
		}
	}
	if installed {
		add("layout_invalid", c.CheckLayout())
	}
	var state *string
	if len(codes) == 0 {
		if installed && official != nil && !*official {
			fmt.Fprintln(o.text, "找不到自定义模型？用 dsh-web-cli profile --data-home 核对提供方配置工具的目标目录，再检查当前 profile 的 Models 设置。")
		}
		node, nodeErr := dsh.Node(ctx, c.Node)
		add("node_unavailable", nodeErr)
		if nodeErr == nil {
			fmt.Fprintln(o.text, "Node      ", node)
		}
		if !installed {
			if nodeErr == nil {
				_, err := dsh.NPM(node)
				add("npm_unavailable", err)
			}
			err := manager.Preflight(c)
			if errors.Is(err, manager.ErrExistingHome) {
				add("existing_home", err)
			} else {
				add("preflight_failed", err)
			}
		} else {
			if c.Schema == instance.OfficialAdoption {
				add("adoption_invalid", dsh.OfficialProfiles(c))
			} else if c.Schema == instance.LegacyAdoption {
				add("adoption_invalid", c.ValidateAdoption())
			}
			_, err := dsh.Entry(c.Runtime(), c.Version)
			add("runtime_invalid", err)
			add("storage_incompatible", dsh.DataCheck(c))
			st, err := manager.Inspect(ctx, c)
			state = &st.State
			add("identity_unverified", err)
			fmt.Fprintln(o.text, "状态      ", stateLabels[st.State])
			if st.State == "degraded" {
				for _, code := range st.ReasonCodes {
					add(code, errors.New("实例降级"))
				}
			}
			_, err = os.Stat(filepath.Join(c.ProfilePath(), "package.json"))
			if c.Schema != instance.OfficialAdoption || !errors.Is(err, os.ErrNotExist) || st.State != "stopped" {
				add("profile_missing", err)
			}
		}
	}
	o.data = map[string]any{"mode": mode, "uses_official_home": official, "installed": installed, "port": c.Port, "state": state, "issues": codes, "ready": nil}
	if len(codes) > 0 {
		o.code = "diagnostics_failed"
		return errors.Join(problems...)
	}
	if installed {
		fmt.Fprintln(o.text, "\n基础检查通过。工作区和会话未独立验证。")
	} else {
		fmt.Fprintln(o.text, "\n预检通过。下一步：dsh-web-cli install")
	}
	return nil
}

var eventLine = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:]{8}Z (host_started|web_ready|stop_requested|host_stopped|startup_timeout|workspace_unavailable|host_exited_unexpectedly code=-?[0-9]+)$`)

func (o *output) logs(c instance.Config, n int) error {
	f, err := manager.OpenLog(c, false)
	if err != nil {
		return err
	}
	defer f.Close()
	ring := make([]string, n)
	i := 0
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		if !eventLine.MatchString(scan.Text()) {
			return errors.New("发现非管理事件，拒绝输出原始日志")
		}
		ring[i%n] = scan.Text()
		i++
	}
	if err := scan.Err(); err != nil {
		return err
	}
	events := make([]string, 0, min(i, n))
	for j := max(0, i-n); j < i; j++ {
		events = append(events, ring[j%n])
		fmt.Fprintln(o.text, ring[j%n])
	}
	o.data = map[string]any{"events": events}
	return nil
}
