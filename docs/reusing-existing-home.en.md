# Existing DSH homes: keep your original installation

2026-12-30 · Legacy Bash, desktop, other CLI and early Go builds · [中文](reusing-existing-home.md)

**Missing chats?** Use the original binary and environment to run `doctor` and compare the data home with `DSH_HOME` or `~/.dsh`. Release `v0.1.0` defaults to `~/.local/share/dsh-web-cli-go/dsh-home`. Keep both roots. Do not merge, overwrite or edit the ownership files. Sessions and workspace storage live under the data home, not the process working directory. The desktop and Web profiles differ by design.

**Since v0.2.0:** new installations resolve `DSH_WEB_DSH_HOME`, then `DSH_HOME`, then `~/.dsh`, and listen on `127.0.0.1:3080`. Existing instances keep their saved settings. For isolation explicitly choose a different data root, manager root and port. On existing data, stop. `adopt` requires an independently confirmed source version, all writers stopped and a verified private offline copy. It binds the original data without starting it. Never run both writers. See the [handoff procedure](reusing-existing-home.md#复用已有官方目录). This command is not in v0.1.0.

**Legacy Bash installations.** A recognized, stopped legacy Bash installation with the default web profile can be copied into a new root without changing its version. For an existing external home, explicit same-version `migrate --reuse-home` with a verified offline copy can preserve a custom non-desktop profile. See [maintenance](maintenance.md#english). Keep your original launcher, version, data home, profile, checkout and service settings. Do not reinstall over them, point the new manager at `~/.dsh`, or copy files into a new instance to bypass the checks.

## Web model setup

Chats can be visible while the model picker only lists the built-in account. A provider such as Magpie may have configured `~/.dsh` while an older Web instance still uses its own data home. Even in one home, desktop and Web profiles can differ. A restart does not import providers.

Run `./dsh-web-cli help profile` in the original Go instance’s environment.

- If it lists `--data-home`, run `./dsh-web-cli profile --data-home` to check the installed layout and ownership and get the data root. Then check the profile directory with `./dsh-web-cli profile`. If validation fails, stop and run `doctor`. Do not fall back to plain `profile` or a default directory.
- Only if help succeeds but omits the option (v0.2.0 and v0.3.0), first require `./dsh-web-cli doctor --json` to succeed with `data.installed: true`, `data.mode` set to `isolated` or `adopted` and an empty `data.issues` array. Then verify `data.data_home` and `data.path` from a successful `./dsh-web-cli profile --json`. Plain `profile` can return prospective paths even before installation.
- Stop if any command fails, a field is missing, or the paths are empty or unexpected.

If a provider setup tool supports both targets, stop writers and make a private cold backup before directing it there. Do not start another Host. Otherwise configure the endpoint, protocol, models and credentials yourself in **Models** on the Web instance. Do not replace the entire profile or credential store. A tool integration like Magpie Artifacts MCP is optional and separate from model selection.

For DSH 0.3.0-rc.5, check `llm-pi-ai` → `config.providers` in the active profile's `cordis.patch.yml`. Each `apiKeyEnv` is a reference, not the key itself. The `provider` and `model` in `agent-default-model` must identify the same configured route. Do not import executable MCP commands from another profile without reviewing them.

Start the original instance if stopped, sign in with a fresh link and verify the default model in a new chat. `web_ready` does not verify model access. No reinstall, adoption or session transfer is required.

## Updating the CLI

Extract the verified v0.3.0 binary into a new directory and keep the old one. With the same user, manager root and environment, check `--version`, `doctor`, `version` and `status --json` using the new executable. Do not run `install` or `adopt` to upgrade an existing Go instance. The saved port and data root stay in effect.

Switching a shortcut does not replace a running supervisor. For a running manual instance, schedule a restart to load the new supervisor, then check `status --stable-for 15s` and get a fresh private login link. Leave stopped instances stopped. Handle managed services separately. If checks fail, keep both directories and all new data; do not force a restart or restore data over the original.

## Which command should I use?

- Legacy Bash: the generated launcher or `bin/dsh-web-cli` from its original checkout. Its default manager root is `~/.local/share/dsh-web-cli`. The generated launcher may remember a custom `DSH_WEB_DSH_HOME` and `DSH_WEB_PROFILE`. Use that launcher and the original environment to check `doctor` and `status --json`. Old logs may contain credentials. Do not rely on legacy autostart or runtime rollback as data recovery.
- Desktop or another CLI: continue to use that application. Never run two writers on the same data.
- Early Go snapshots: stop with the original binary. Earlier builds may lack the data ownership record and use a different control protocol. Do not synthesize the missing file or replace the running binary.
- Go v0.1.0 through v0.3.0: use the original manager root and check `data.mode` in `doctor --json`. An `isolated` instance may qualify for offline backup and side-by-side upgrade. An `adopted` instance uses external data and cannot use ordinary `backup` or `upgrade`. To try a separate copy, follow the [quick start](README.en.md) with explicit, distinct `DSH_WEB_HOME`, `DSH_WEB_DSH_HOME` and an unused port. Your old sessions will not appear there.

## Why not just switch versions?

DSH 0.4 may migrate workspace and schedule storage from v2 to v3. Older software may still serve a login page while failing to load workspaces. Rolling back the executable does not undo data changes.

Before considering any future migration, identify all writers and restart mechanisms, stop writes, preserve a complete restorable backup and rehearse on an isolated copy. Check nonempty workspaces, schedules, sessions, plugin paths and restarts. Never overwrite newer sessions with an older backup. Migration and restore create new offline copies. Switching writers is always manual.

## FAQ and references

A nonempty directory, missing owner record or stale lease is a reason to stop and investigate, not a prompt to delete files. See [security](security.md), [the upstream releases](https://github.com/deepseek-ai/deepseek-harness/releases) and [the Chinese guide](reusing-existing-home.md).
