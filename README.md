# GPM

**English** · [简体中文](./README_CN.md) · [Download](https://github.com/lzh-1625/go-process-manager/releases/latest) · [Quick start](#quick-start) · [Build from source](#build-from-source)

GPM (Go Process Manager) runs and monitors long-lived services and scripts. A single binary includes the web UI and CLI. GPM uses SQLite by default, so you can get started without a separate database server.

- **[Manage processes](./docs/wiki/Managing-Processes.md)** with custom commands, working directories, environment variables and automatic restarts. Monitor CPU and memory usage and set limits on Linux with [cgroups](./docs/wiki/Platform-Differences.md).
- **[Connect hosts in a cluster](./docs/wiki/Cluster-Management.md)** to view processes in one dashboard. Filter by node, start or stop individual processes and open remote terminals.
- **[Automate tasks](./docs/wiki/Task-Automation.md)** on a cron schedule, through an API call or when a process changes state. Chain tasks to run the next step only after the previous one succeeds.
- **[Share access](./docs/wiki/Roles-and-Permissions.md)** with per-process permissions for starting, stopping, reading logs and using the terminal. Create temporary links for read-only or interactive terminal sessions.
- **[Investigate failures](./docs/wiki/Events-and-Retention.md)** with process logs and an audit trail. Receive process status notifications through GET or POST webhooks.

The [online demo](http://gpm.xcon.top/) uses `root` for both the username and password. Keep real credentials and private data out of this shared environment. If the demo is offline, follow the local setup below.

## Quick start

### 1. Download and initialize GPM

Choose a binary for your OS and processor from [Releases](https://github.com/lzh-1625/go-process-manager/releases/latest) or download it directly below. Slim builds (`_slim`) omit Bleve.

| Platform | Standard download |
| --- | --- |
| Linux x86-64 | [`gpm_linux_amd64`](https://github.com/lzh-1625/go-process-manager/releases/latest/download/gpm_linux_amd64) |
| Linux ARM64 | [`gpm_linux_arm64`](https://github.com/lzh-1625/go-process-manager/releases/latest/download/gpm_linux_arm64) |
| macOS (Apple silicon) | [`gpm_darwin_arm64`](https://github.com/lzh-1625/go-process-manager/releases/latest/download/gpm_darwin_arm64) |
| macOS (Intel) | [`gpm_darwin_amd64`](https://github.com/lzh-1625/go-process-manager/releases/latest/download/gpm_darwin_amd64) |
| Windows x86-64 | [`gpm_windows_amd64.exe`](https://github.com/lzh-1625/go-process-manager/releases/latest/download/gpm_windows_amd64.exe) |

On Linux and macOS, rename the downloaded file to `gpm` and run `chmod +x ./gpm`. On Windows, rename it to `gpm.exe` and use `.\gpm.exe` in place of `./gpm` in PowerShell.

For Linux x86-64, you can download and initialize GPM in an empty directory with these commands.

```bash
curl -fL https://github.com/lzh-1625/go-process-manager/releases/latest/download/gpm_linux_amd64 -o gpm
chmod +x ./gpm
./gpm --help
```

Running `./gpm --help` for the first time creates `~/.gpm/config.json`. **GPM listens on port 8797 on all network interfaces by default.** For local use, change `"Listen": ":8797"` to `"Listen": "127.0.0.1:8797"` in that file before starting GPM.

### 2. Start the server and sign in

```bash
./gpm run
```

Keep this terminal open and visit [http://127.0.0.1:8797](http://127.0.0.1:8797) on the same machine. Sign in with `root` as both the username and password. Change the password immediately under **Settings → Change Password**.

### 3. Run your first process

Open **Processes → Create Process**, fill in the following fields and click **Confirm**. Leave the other settings at their defaults.

| Field | Example for Linux |
| --- | --- |
| Process Name | `demo-worker` |
| Working Directory | `/tmp` |
| Start Command | `/bin/sh -c 'while true; do echo "worker alive"; sleep 2; done'` |
| Log Report | Enable this to save output for later searches. |

Open a second terminal in the same directory and run these commands as the same OS user that started GPM.

```bash
./gpm process start demo-worker
./gpm process list
```

The list should show `demo-worker` as `Running`. It prints `worker alive` every two seconds. After a few seconds, open **Logs** and search for `"worker alive"` to see the saved output.

Run `./gpm process stop demo-worker` to stop the example. Press `Ctrl+C` in the first terminal to stop GPM. See the [CLI reference](./docs/wiki/CLI-Reference.md) for more commands.

## Search logs

Separate conditions with spaces. Each result must satisfy every condition. Use double quotes to group words into one condition. A prefix applies only to the condition that follows it.

| Query | What it matches |
| --- | --- |
| `error timeout` | Both `error` and `timeout`. |
| `^error` | The default match for `error`, just like a bare term. |
| `~"GET /api"` | The substring `GET /api`, including the space. |
| `error !debug` | Matches for `error` that exclude `debug`. The prefixes `!^` and `^!` also exclude a term. |
| `error !~/health` | Matches for `error` that exclude the substring `/health`. The prefix `~!` is equivalent to `!~`. |

SQLite uses `LIKE` for both default and `~` searches. Bleve provides local full-text indexing. You can also connect GPM to Elasticsearch or VictoriaLogs. Tokenization and matching vary by backend. See [Log storage and search](./docs/wiki/Log-Storage-and-Search.md).

## System service and data directory

Stop any foreground instance first. Put the binary in a permanent location and run these commands with permission to manage system services.

GPM stores data in `~/.gpm/`, where `~` is the home directory of the OS user running GPM. **A different service account may use a different configuration and database.** Check the service account's listening address before starting GPM. If the database is new, change the default password on first login.

```bash
./gpm service install
./gpm service start
```

| Path | Contents |
| --- | --- |
| `~/.gpm/config.json` | Settings such as the listening address, log backend and restart limit |
| `~/.gpm/data.db` | Processes, tasks, users, permissions, events and any process logs stored in SQLite |
| `~/.gpm/info.log` | GPM's own diagnostic log |
| `~/.gpm/log.diskqueue/` | Process logs waiting to be written to the storage backend |
| `~/.gpm/log.bleve/` | Local search index when using Bleve |

[Running the service](./docs/wiki/Running-the-Service.md) · [Configuration reference](./docs/wiki/Configuration-Reference.md) · [Platform differences](./docs/wiki/Platform-Differences.md)

## Build from source

Install Node.js, npm and the Go toolchain specified in [go.mod](./go.mod). From the repository root, build the web UI first so Go can embed `resources/dist` in the binary.

```bash
npm ci --prefix resources
npm run build --prefix resources
CGO_ENABLED=0 go build -o gpm ./cmd/go_process_manager
```

For a slim build, add `-tags slim` after `go build`.

## Contributing

[Open an issue](https://github.com/lzh-1625/go-process-manager/issues) to report a bug or suggest a feature. Pull requests are welcome. GPM is available under the [MIT License](./LICENSE).
