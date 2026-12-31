//go:build !windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/shkey/dsh-web-cli/internal/dsh"
	"github.com/shkey/dsh-web-cli/internal/instance"
	"github.com/shkey/dsh-web-cli/internal/manager"
)

func TestAdoptExternalHome(t *testing.T) {
	c := testInstance(t)
	ctx := t.Context()
	home := filepath.Dir(c.Root)
	old := filepath.Join(home, "legacy")
	data := filepath.Join(home, ".dsh")
	backup := filepath.Join(home, "cold")
	dest := filepath.Join(home, "adopted")
	if err := os.Mkdir(old, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(c.Runtime(), filepath.Join(old, "runtime")); err != nil {
		t.Fatal(err)
	}
	for _, root := range []string{data, backup} {
		put(t, filepath.Join(root, "profiles", "dsh-cli", "package.json"), `{"dependencies":{"fixture":"1"}}`)
		put(t, filepath.Join(root, "profiles", "dsh-cli", "cordis.patch.yml"), "- id: custom")
		put(t, filepath.Join(root, "dsh-runtimes", "dsh-primary-runtime", "cache.db"), "opaque database fixture")
		if err := os.Symlink("../unmanaged", filepath.Join(root, "link")); err != nil {
			t.Fatal(err)
		}
	}
	put(t, filepath.Join(old, "install.json"), fmt.Sprintf(`{"version":%q,"source":"registry.npmmirror.com"}`, c.Version))
	pidFile := filepath.Join(old, "legacy-home-migration-20261201-0000.launcher.pid")
	put(t, pidFile, fmt.Sprint(os.Getpid()))
	launcher := fmt.Sprintf(`#!/bin/sh
# Local instance: existing external data
export DSH_WEB_HOME='%s'
export DSH_WEB_DSH_HOME='%s'
export DSH_HOME='%s'
: "${DSH_WEB_PROFILE:=dsh-cli}"
: "${DSH_WEB_PORT:=%d}"
: "${DSH_WEB_VERSION:=%s}"
: "${DSH_PRIMARY_RUNTIME:=$DSH_HOME/dsh-runtimes/dsh-primary-runtime}"
: "${DSH_WEB_AUTOUPDATE:=0}"
export DSH_WEB_PROFILE DSH_WEB_PORT DSH_WEB_VERSION DSH_PRIMARY_RUNTIME DSH_WEB_AUTOUPDATE
exec '/test/bin/dsh-web-cli' "$@"
`, old, data, data, c.Port, c.Version)
	path := filepath.Join(old, "bin", "dsh-web-cli")
	put(t, path, launcher)
	args := []string{"migrate", "--from", old, "--dest", dest, "--reuse-home", "--node", c.Node, "--backup", backup, "--work-dir", home}
	dry := func() error { return execute(ctx, append(args, "--dry-run")) }
	if dry() == nil {
		t.Fatal("仍在运行的历史进程被忽略")
	}
	put(t, pidFile, "2147483646\n")
	put(t, path, launcher+"exit 1\n")
	if dry() == nil {
		t.Fatal("接受未知启动器")
	}
	put(t, path, launcher)
	if err := dry(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("预检写入目标")
	}
	wrong := slices.Clone(args)
	wrong[9] = data
	if execute(ctx, append(wrong, "--apply")) == nil {
		t.Fatal("源目录不能充当备份")
	}
	if err := execute(ctx, append(args, "--apply")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DSH_WEB_HOME", dest)
	node, err := filepath.EvalSymlinks(c.Node)
	if err != nil {
		t.Fatal(err)
	}
	adopted, installed, err := instance.Load("")
	if err != nil || !installed || adopted.Data != data || adopted.Profile != "dsh-cli" || adopted.Version != c.Version || adopted.Node != node {
		t.Fatalf("接管配置不匹配：%+v，%v", adopted, err)
	}
	profile := jsonCall(t, 0, "profile", "--data-home", "--json")["data"].(map[string]any)
	if profile["data_home"] != data || profile["name"] != "dsh-cli" || profile["path"] != adopted.ProfilePath() {
		t.Fatal("未保留接管实例的数据根和自定义 profile")
	}
	host := dsh.Command(adopted, "entry")
	if host.Dir != home || !slices.Contains(host.Env, "DSH_PRIMARY_RUNTIME="+filepath.Join(data, "dsh-runtimes", "dsh-primary-runtime")) {
		t.Fatal("原运行上下文未保留")
	}
	if err := manager.Start(ctx, adopted); err != nil {
		t.Fatal(err)
	}
	if manager.Detach(ctx, adopted, true) == nil {
		t.Fatal("正在运行却解除管理权")
	}
	if err := manager.Stop(ctx, adopted); err != nil {
		t.Fatal(err)
	}
	if err := execute(ctx, []string{"detach", "--apply"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(adopted.Owner()); !os.IsNotExist(err) {
		t.Fatal("未移出归属记录")
	}
	if manager.Start(ctx, adopted) == nil {
		t.Fatal("已撤回的实例仍可启动")
	}
}
