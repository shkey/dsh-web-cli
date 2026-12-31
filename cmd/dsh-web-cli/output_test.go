package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"

	"github.com/shkey/dsh-web-cli/internal/manager"
	"github.com/shkey/dsh-web-cli/internal/snapshot"
)

func jsonCall(t *testing.T, code int, args ...string) map[string]any {
	t.Helper()
	var out, diagnostic bytes.Buffer
	err := invoke(t.Context(), args, &out, &diagnostic)
	if exitCode(err) != code || diagnostic.Len() != 0 || bytes.Count(out.Bytes(), []byte("\n")) != 1 || bytes.Contains(out.Bytes(), []byte("?token=")) || bytes.Contains(out.Bytes(), []byte("TEST_ONLY_")) {
		t.Fatalf("%s 输出契约不匹配：exit=%d, stderr=%d", args[0], exitCode(err), diagnostic.Len())
	}
	var doc map[string]any
	if json.Unmarshal(out.Bytes(), &doc) != nil || doc["schema_version"] != float64(1) || doc["exit_code"] != float64(code) || doc["ok"] != (code == 0) || doc["command"] == nil {
		t.Fatalf("%s 结果结构不匹配", args[0])
	}
	if code != 0 {
		e, ok := doc["error"].(map[string]any)
		if !ok || e["code"] == nil || e["message"] == nil {
			t.Fatal("缺少稳定错误码")
		}
	}
	return doc
}

func TestHelpMatchesCatalog(t *testing.T) {
	t.Setenv("DSH_WEB_HOME", "invalid")
	var out bytes.Buffer
	if err := invoke(t.Context(), []string{"help"}, &out, &out); err != nil {
		t.Fatal(err)
	}
	root := out.String()
	for line := range strings.SplitSeq(root, "\n") {
		width := 0
		for _, r := range line {
			width++
			if unicode.Is(unicode.Han, r) || strings.ContainsRune("，。·（）", r) {
				width++
			}
		}
		if width > 50 {
			t.Fatalf("顶层帮助过宽：%s", line)
		}
	}
	if strings.Contains(root, "--backup") || strings.Contains(root, "--apply") {
		t.Fatal("顶层帮助不应堆叠维护参数")
	}
	doc := jsonCall(t, 0, "help", "--json")
	if len(doc["data"].(map[string]any)["groups"].([]any)) != len(catalog) {
		t.Fatal("命令目录不同步")
	}
	for _, group := range catalog {
		for _, cmd := range group.Commands {
			if !strings.Contains(root, "  "+cmd.Name+" ") {
				t.Errorf("缺少命令 %s", cmd.Name)
			}
			for _, args := range [][]string{{"help", cmd.Name}, {cmd.Name, "--help"}} {
				out.Reset()
				if err := invoke(t.Context(), args, &out, &out); err != nil || !strings.Contains(out.String(), cmd.Usage) {
					t.Errorf("帮助入口异常：%v", args)
				}
			}
			d := jsonCall(t, 0, "--json", "help", cmd.Name)["data"].(map[string]any)
			if d["name"] != cmd.Name || d["json"] != cmd.JSON || d["effect"] != cmd.Effect {
				t.Errorf("机器帮助不一致：%s", cmd.Name)
			}
		}
	}
	jsonCall(t, 0, "service", "install", "--help", "--json")
	jsonCall(t, 0, "node", "import", "--help", "--json")
}

func TestMachineLifecycle(t *testing.T) {
	c := testInstance(t)
	defer func() {
		if err := manager.Stop(t.Context(), c); err != nil {
			t.Error(err)
		}
	}()
	put(t, filepath.Join(c.ProfilePath(), "package.json"), "{}")
	if got := jsonCall(t, 1, "status", "--json"); got["state"] != "stopped" || got["running"] != false {
		t.Fatal("已停止状态丢失")
	}
	jsonCall(t, 0, "start", "--json")
	got := jsonCall(t, 0, "status", "--json", "--stable-for", "1s")
	for _, key := range []string{"running", "pid", "port", "installed_version", "running_version", "ready", "supervisor", "reason_codes"} {
		if _, ok := got[key]; !ok {
			t.Errorf("旧字段缺失：%s", key)
		}
	}
	if got["state"] != "web_ready" || got["ready"] != nil || got["running"] != true {
		t.Fatal("健康语义改变")
	}
	for _, cmd := range []string{"doctor", "version", "check", "profile", "logs", "--version"} {
		jsonCall(t, 0, "--json", cmd)
	}
	if jsonCall(t, 0, "service", "status", "--json")["data"].(map[string]any)["registered"] != false {
		t.Fatal("未注册被误报")
	}
	for _, cmd := range []string{"url", "run"} {
		if jsonCall(t, 2, cmd, "--json")["error"].(map[string]any)["code"] != "unsupported_output" {
			t.Fatal("敏感或前台命令不能进入 JSON")
		}
	}
	jsonCall(t, 0, "restart", "--json")
	jsonCall(t, 0, "stop", "--json")
	put(t, c.Log(), "not an event: private-value\n")
	jsonCall(t, 1, "logs", "--json")
}

func TestProfileDataHomeForProviderSetup(t *testing.T) {
	c := testInstance(t)
	official := filepath.Join(os.Getenv("HOME"), "other DSH")
	t.Setenv("DSH_HOME", official)
	put(t, filepath.Join(c.ProfilePath(), "package.json"), "{}")
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"profile"}, c.ProfilePath()},
		{[]string{"profile", "--data-home"}, c.Data},
	} {
		var out bytes.Buffer
		if err := invoke(t.Context(), tc.args, &out, &out); err != nil || out.String() != tc.want+"\n" {
			t.Fatalf("%v: expected only the saved path, err=%v", tc.args, err)
		}
	}
	data := jsonCall(t, 0, "profile", "--data-home", "--json")["data"].(map[string]any)
	if data["data_home"] != c.Data || data["path"] != c.ProfilePath() || data["name"] != c.Profile {
		t.Fatal("profile JSON changed")
	}
	jsonCall(t, 2, "profile", "--data-home", "extra", "--json")
	var out bytes.Buffer
	if err := invoke(t.Context(), []string{"doctor"}, &out, &out); err != nil || !strings.Contains(out.String(), "profile --data-home") {
		t.Fatal("missing isolated provider setup hint", err)
	}
	if _, err := os.Stat(official); !os.IsNotExist(err) {
		t.Fatal("created another DSH home")
	}
	t.Setenv("DSH_HOME", c.Data)
	out.Reset()
	if err := invoke(t.Context(), []string{"doctor"}, &out, &out); err != nil || strings.Contains(out.String(), "profile --data-home") {
		t.Fatal("unexpected isolated provider hint", err)
	}
}

func TestProfileDataHomeRequiresInstallation(t *testing.T) {
	testInstance(t)
	root := filepath.Join(os.Getenv("HOME"), "fresh")
	t.Setenv("DSH_WEB_HOME", root)
	jsonCall(t, 0, "profile", "--json")
	if jsonCall(t, 1, "profile", "--data-home", "--json")["error"].(map[string]any)["code"] != "not_installed" {
		t.Fatal("returned a prospective path as a configuration target")
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatal("created manager root")
	}
}

func TestProfileDataHomeRejectsInvalidLayout(t *testing.T) {
	other := testInstance(t)
	for _, scenario := range []string{"moved-root", "empty-replacement", "missing-owner", "foreign-owner"} {
		t.Run(scenario, func(t *testing.T) {
			c := testInstance(t)
			put(t, filepath.Join(c.ProfilePath(), "package.json"), "{}")
			moved := c.Owner()
			if scenario == "moved-root" || scenario == "empty-replacement" {
				moved = c.Data
			}
			if err := os.Rename(moved, moved+".saved"); err != nil {
				t.Fatal(err)
			}
			switch scenario {
			case "empty-replacement":
				if err := os.Mkdir(c.Data, 0700); err != nil {
					t.Fatal(err)
				}
			case "foreign-owner":
				if err := os.Rename(other.Owner(), c.Owner()); err != nil {
					t.Fatal(err)
				}
			}

			home := filepath.Dir(c.Root)
			before, err := snapshot.Digest(t.Context(), home, false)
			if err != nil {
				t.Fatal(err)
			}
			var out, diag bytes.Buffer
			err = invoke(t.Context(), []string{"profile", "--data-home"}, &out, &diag)
			if exitCode(err) != 1 || out.Len() != 0 || diag.Len() == 0 || strings.Contains(diag.String(), home) {
				t.Errorf("无效目标应仅向 stderr 输出无路径错误：exit=%d，返回保存路径=%t", exitCode(err), out.String() == c.Data+"\n")
			}
			t.Run("json", func(t *testing.T) {
				doc := jsonCall(t, 1, "profile", "--data-home", "--json")
				problem := doc["error"].(map[string]any)
				if _, ok := doc["data"]; ok || problem["code"] != "invalid_config" || strings.Contains(problem["message"].(string), home) {
					t.Error("无效目标应返回 invalid_config，不含 data 或路径")
				}
			})

			out.Reset()
			if err := invoke(t.Context(), []string{"profile"}, &out, &out); err != nil || out.String() != c.ProfilePath()+"\n" {
				t.Error("普通 profile 应保留预期路径供排障")
			}
			if data := jsonCall(t, 0, "profile", "--json")["data"].(map[string]any); data["data_home"] != c.Data || data["path"] != c.ProfilePath() {
				t.Error("普通 profile 的诊断字段改变")
			}
			out.Reset()
			err = invoke(t.Context(), []string{"doctor"}, &out, &out)
			if exitCode(err) != 1 || !strings.Contains(out.String(), "layout_invalid") || strings.Contains(out.String(), "profile --data-home") {
				t.Error("doctor 应报告 layout_invalid，不应推荐配置目标")
			}
			doc := jsonCall(t, 1, "doctor", "--json")
			issues := doc["data"].(map[string]any)["issues"].([]any)
			if doc["error"].(map[string]any)["code"] != "diagnostics_failed" || len(issues) != 1 || issues[0] != "layout_invalid" {
				t.Error("doctor 布局诊断契约改变")
			}
			if after, err := snapshot.Digest(t.Context(), home, false); err != nil || after != before {
				t.Fatal("只读查询改变了临时 HOME 或无法复核摘要", err)
			}
		})
	}
}

func TestAgentErrorsDoNotMutateOrEcho(t *testing.T) {
	c := testInstance(t)
	dst := filepath.Join(filepath.Dir(c.Root), "unused")
	for _, args := range [][]string{{"status", "--json", "--json"}, {"backup", "--dest", dst, "--apply", "--dry-run", "--json"}, {"backup", "--dest", dst, "--apply=false", "--dry-run", "--json"}, {"backup", "--dest", dst, "--apply", "--apply", "--json"}, {"upgrade", "--to", "0.4.0-rc.2", "--apply", "--json"}, {"--json", "TEST_ONLY_UNKNOWN"}, {"--json", "url", "--raw"}, {"verify", "--json"}} {
		jsonCall(t, 2, args...)
	}
	plan := jsonCall(t, 0, "backup", "--dest", dst, "--dry-run", "--json")
	if plan["data"].(map[string]any)["dry_run"] != true {
		t.Fatal("预检输出错误")
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Fatal("预检或用法错误写入磁盘")
	}
	t.Setenv("DSH_WEB_PORT", "invalid")
	if jsonCall(t, 1, "status", "--json")["error"].(map[string]any)["code"] != "invalid_config" {
		t.Fatal("配置错误丢失")
	}
}
