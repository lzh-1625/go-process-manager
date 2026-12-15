# CLI reference

[User guide](./Home.md) · [简体中文](./zh/命令行参考.md)

Examples use `./gpm` from the directory containing the binary. Use `gpm` if it is on your `PATH`, or `.\gpm.exe` in PowerShell. Replace `NAME`, `ID`, `ACCOUNT` and `CONTAINER` with actual values.

## Help and service management

These commands work without a running GPM server. On first use, even a help command can initialize `~/.gpm/config.json`.

| Command | Purpose |
| --- | --- |
| `./gpm --help` | List commands available on this platform. |
| `./gpm process --help` | Show help for a command group. |
| `./gpm version` | Print the version embedded at build time. This can be empty. |
| `./gpm run` | Run GPM in the foreground. Press `Ctrl+C` to stop it. |
| `./gpm service install` | Register the executable at its current location. |
| `./gpm service start` | Start the registered service. |
| `./gpm service stop` | Stop the service and its managed processes. |
| `./gpm service restart` | Stop and start the service. |
| `./gpm service uninstall` | Remove the service registration after stopping it. |
| `./gpm config reset` | Overwrite settings with defaults and regenerate the signing key. |

**Before resetting configuration**, stop GPM and back up [`config.json`](./Configuration-Reference.md). The new key invalidates existing login tokens when the server loads it. Resetting settings leaves user passwords in `data.db` unchanged.

## Manage a running instance

The CLI uses `Listen` and `SecretKey` from the current OS account's configuration. It acts as the privileged `console` account, independently of browser logins. Keep the file private. If a command cannot connect or reports an invalid token, check the [service account and address](./Running-the-Service.md).

### Processes and tasks

| Command | Purpose |
| --- | --- |
| `./gpm process list` | List names, states, connected users and resource usage. |
| `./gpm process start NAME` | Start a configured local process by name. |
| `./gpm process stop NAME` | Request a normal stop. |
| `./gpm process exec NAME` | Attach to the process terminal. Press `Ctrl+D` to detach. |
| `./gpm task list` | Show task IDs, schedules and running status. |
| `./gpm task start ID` | Request a background run. Confirm the outcome in [Events](./Events-and-Retention.md). |
| `./gpm task stop ID` | Request cancellation and stop the current scheduler. See [Task automation](./Task-Automation.md). |

On a [cluster master](./Cluster-Management.md), the list can include remote processes without a node label. Run commands that take a process name on the host that owns it.

Create processes and tasks in the web UI. If a process name contains spaces, quote it, for example `./gpm process start "web worker"`.

For automation, verify the resulting process state or task event. Some CLI errors print a message and return exit code `0`.

### Users, notifications and links

| Inspect | Remove | Identifier |
| --- | --- | --- |
| `./gpm user list` | `./gpm user delete ACCOUNT` | Account name |
| `./gpm push list` | `./gpm push delete ID` | Webhook configuration ID |
| `./gpm wsshare list` | `./gpm wsshare delete ID` | Share ID |

Check the identifier before deletion. Share listings can include expired entries and display tokens. Redact tokens and webhook URLs before sharing output.

## Docker on Linux

`./gpm docker CONTAINER` connects directly to Docker. It starts an existing container if necessary and follows its output. **Interrupting this command with `Ctrl+C` requests a container stop**, even if the container was already running. See [Platform differences](./Platform-Differences.md).
