# dsh-web-cli

**Use DeepSeek Harness (DSH) in your browser without keeping the desktop app open.** This unofficial CLI manages a local copy of the official DSH package on macOS and Linux. Open a tab when you need it. Close the tab and DSH can keep running.

[中文](../README.md) · [Manual install](#first-installation) · [Existing users](reusing-existing-home.en.md) · [Daily use](#daily-use) · [Upgrades](#can-i-upgrade-dsh)

<a name="ai-agents-and-scripts"></a>

## TL;DR: Ask an AI agent to install it

**Used DSH before?** [Locate your existing history first](reusing-existing-home.en.md). New installations use `DSH_HOME` or `~/.dsh` and stop on existing data. [Updating an existing Go installation?](reusing-existing-home.en.md#updating-the-cli) Keep your existing instance and replace only the CLI.

Copy this into an agent with local terminal access. Sign in yourself and configure your account or API key in **Models**.

```text
Install dsh-web-cli v0.3.0 on a fresh system using:
https://github.com/shkey/dsh-web-cli/blob/v0.3.0/docs/automation.md
Check dependencies, paths and port read-only. Explain the download source,
files to be written and startup impact. Wait for my approval.
Stop if ~/.dsh, DSH_HOME or a previous installation exists, or checks fail. Do not overwrite, migrate,
register services or fetch login links. Report versions, port and the
15-second Web readiness result. Tell me how to sign in myself.
```

Once installed, skip to [sign-in](#3-sign-in-privately). See [what the agent will do](automation.md#agent-快速安装).

## Idle memory

**DSH can stay available without a window.** The CLI supervisor and Node Host together used **156.5 MiB** in our v0.1.0 idle test.

![Idle process-tree RSS: Desktop App 507.3 MiB, CLI with a dedicated Chrome tab 662.4 MiB, CLI without a browser 156.5 MiB](diagrams/02-idle-memory.svg)

On one M1 Mac with DSH `0.3.0-rc.5`, the desktop app used **507.3 MiB**. Running a dedicated Chrome instance with one DSH tab brought the CLI total to **662.4 MiB**, more than the desktop app. These are median process-tree RSS values over three idle runs. We did not measure an extra tab in an existing browser. [Method and per-run results](memory.md)

## First installation

For one user on macOS or Linux. You need npm and Node.js 24.x starting at 24.22.3, or 26.13.1 or later. Node 25.x is not supported. No Go toolchain or checkout is needed for the release binary.

> **Need your existing sessions or plugins?** [Keep your original installation](reusing-existing-home.en.md). Never let the desktop app and Web Host write to the same data home at the same time.

### 1. Download and verify the CLI

From [v0.3.0](https://github.com/shkey/dsh-web-cli/releases/tag/v0.3.0), save `checksums.txt` and **one** archive in a new directory. Use `darwin` for macOS or `linux` for Linux, and `arm64` for Apple Silicon or aarch64, `amd64` for Intel Macs or x86-64 Linux. There is no Windows release.

In that directory, compute the digest. On Linux without `shasum`, use `sha256sum` without `-a 256`.

```bash
shasum -a 256 dsh-web-cli_0.3.0_*.tar.gz
```

Verify the source and match the digest against the **exact filename** in the manifest before extracting. The binaries are unsigned and not notarized. Do not disable OS protections. For [source builds](go-preview.md#源码构建) with Go 1.25+, use a separate program directory and check the [new installation defaults](go-preview.md#新装默认值).

```bash
mkdir -m 700 "$HOME/dsh-web-cli-0.3.0" &&
  tar -xzf dsh-web-cli_0.3.0_*.tar.gz -C "$HOME/dsh-web-cli-0.3.0"
```

### 2. Install and start DSH

Use a clean terminal without `DSH_HOME` or `DSH_WEB_*` overrides. Check that `~/.local/share/dsh-web-cli-go` and `~/.dsh` are unused and port 3080 is free. Stop if preflight fails.

```bash
cd "$HOME/dsh-web-cli-0.3.0" &&
  ./dsh-web-cli doctor &&
  ./dsh-web-cli install --no-autostart
```

npm installs DSH `0.3.0-rc.5` by default. The CLI starts a background supervisor and Node Host immediately, without registering a login service. Keep the original Node path available.

### 3. Sign in privately

After the agent confirms Web readiness or you see `Web 已就绪`, run this yourself in a private terminal. **Never share the output with an agent, log or issue tracker.**

```bash
"$HOME/dsh-web-cli-0.3.0/dsh-web-cli" url
```

Open the entire link in your local browser. A bare request to the root can return 401. Configure your provider in **Models**. Listening on `127.0.0.1` does not prevent outbound requests.

**Chats visible but custom models missing?** Check `./dsh-web-cli help profile` first. v0.3.0 does not support `--data-home`. [Verify the instance and provider setup target](reusing-existing-home.en.md#web-model-setup) instead of assuming the default directory.

## Daily use

Return to `~/dsh-web-cli-0.3.0` in a new terminal. The port is saved. Choose one command at a time.

| Task | Command |
| --- | --- |
| Check the Web login endpoint | `./dsh-web-cli status` |
| Get a new login link after restarting | `./dsh-web-cli url` |
| Stop without deleting data | `./dsh-web-cli stop` |
| Start a stopped instance | `./dsh-web-cli start` |
| Diagnose a problem | `./dsh-web-cli doctor` |

**Intermittent timeouts right after startup?** Check status before restarting. v0.3.0 adds `doctor --startup` for the current supervisor’s startup history and `status --watch` for live text output. With `status --warmup 20s --stable-for 15s`, the warm-up does not count toward the 15-second window. No plugin changes are required. [Details](go-preview.md#启动诊断)

## Can I upgrade DSH?

Yes, manually. These commands show installed and running versions, then query npm without changing anything:

```bash
./dsh-web-cli version
DSH_WEB_CHANNEL=latest ./dsh-web-cli check
```

The default `stable` channel is the project pin, not npm's `latest`. CLI v0.3.0 supports DSH `0.3.0-rc.5`, `0.4.0-rc.1` and `0.4.0-rc.2`. An unknown version may be discoverable but not installable. For a compatible isolated instance, [stop, back up and upgrade into a new directory](maintenance.md#english). This does not apply to adopted external data. Replacing the CLI does not upgrade DSH.

## More documentation

CLI messages are in Chinese. Use [JSON output](automation.md) for scripts. `web_ready` verifies the Web login endpoint only. `ready: null` leaves session and workspace health unknown.

[Manual](go-preview.md#english) · [Maintenance](maintenance.md#english) · [Security](security.md) · [Platform coverage](design.md) · [Changes](../CHANGELOG.md) · [Contributing](../CONTRIBUTING.md)

[Upstream](https://github.com/deepseek-ai/deepseek-harness) · [npm package](https://www.npmjs.com/package/@deepseek-ai/dsh) · [Report a vulnerability](../.github/SECURITY.md) · [MIT license](../LICENSE) · [Attribution](../NOTICE)
