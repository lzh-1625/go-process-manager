# Configuration reference

[User guide](./Home.md) · [简体中文](./zh/配置参考.md)

As `root`, use **Settings → System Configuration**, or edit `~/.gpm/config.json` under the service account. The tables show defaults for a new installation. Use exact field names, including `StorgeType` and `StaticResourceCahce`. An empty string is shown as `""`.

## Change a setting safely

1. Back up the current file. If editing it directly, stop GPM first. On a new host, run `./gpm --help` to generate a complete file.
2. Change only the relevant fields. Keep numbers and booleans unquoted in JSON. A partial file can leave missing values at zero. If GPM cannot read or decode the file, it can overwrite it with defaults.
3. Keep the generated `SecretKey` private. GPM uses it to sign login tokens and authenticate the local CLI. The web settings page omits this key.
4. [Restart GPM](./Running-the-Service.md) after file edits. Changes to the listener, middleware, log backend, worker count and cluster registration take effect at startup. Restarting also stops managed processes.
5. Verify the address, sign in and run `./gpm process list`. After changing [log storage](./Log-Storage-and-Search.md), confirm a new log entry is searchable.

## Network and access

| Key | Default | Meaning |
| --- | --- | --- |
| `Listen` | `:8797` | HTTP address for the UI, API and local CLI. Use `127.0.0.1:8797` for local access. |
| `TokenExpirationTime` | `720` | Login token lifetime in hours. Applies to new logins. |
| `UserPassWordMinLength` | `4` | Minimum password length in bytes when creating or updating an account. |
| `PprofEnable` | `true` | Expose Go profiling endpoints. Disable when diagnostics are unnecessary. |
| `GZipEnable` | `true` | Compress HTTP responses. |
| `StaticResourceCahce` | `true` | Allow browsers to cache static assets. |
| `CondWaitTime` | `30` | Maximum seconds a process or task list update request waits for changes. |

## Process and task behavior

| Key | Default | Meaning |
| --- | --- | --- |
| `ProcessRestartsLimit` | `2` | Retries after nonzero exits with Auto Restart enabled. Force Restart bypasses the limit. |
| `KillWaitTime` | `5` | Seconds to wait after a successful interrupt before forcing a stop. |
| `TaskTimeout` | `60` | Seconds that Complete Start waits for exit. |
| `PerformanceInfoListLength` | `30` | Number of historical samples kept per process. |
| `PerformanceInfoInterval` | `60` | Seconds between performance samples. Use a positive value. |
| `CgroupPeriod` | `100000` | Linux CPU quota period in microseconds. |
| `CgroupSwapLimit` | `false` | Also configure swap limits when a Linux memory limit is set. |

## Terminal sessions

| Key | Default | Meaning |
| --- | --- | --- |
| `ProcessMsgCacheBufLimit` | `4096` | Bytes of recent terminal output buffered for a new connection. |
| `TerminalConnectTimeout` | `10` | Minutes before a local terminal connection times out. Output to the client resets the timer. |
| `WsHealthCheckInterval` | `3` | Seconds between WebSocket health checks. |

## Logs and events

| Key | Default | Meaning |
| --- | --- | --- |
| `LogLevel` | `info` | GPM diagnostic level. Use `debug` for detailed troubleshooting. |
| `StorgeType` | `sqlite` | Process log backend. Choose `sqlite`, `bleve`, `es` or `victorialogs`. |
| `LogHandlerPoolSize` | `1` | Number of workers writing process logs. Keep at least one to drain the queue. |
| `LogReportOptimization` | `true` | Collect complete lines where possible. Split long output at 4096 bytes. |
| `EventStorageTime` | `30` | Event retention in days. Zero clears history daily. Negative disables scheduled cleanup at startup. |

## External log services

| Key | Default | Meaning |
| --- | --- | --- |
| `EsUrl` | `""` | Elasticsearch base URL. |
| `EsIndex` | `server_log_v1` | Index used for both writes and searches. |
| `EsUsername` | `""` | Elasticsearch username. |
| `EsPassword` | `""` | Elasticsearch password. |
| `EsWindowLimit` | `true` | Set to `false` to request exact total hits. The server still controls the result window. |
| `VictoriaLogsUrl` | `""` | Base URL. GPM appends the write and query paths. |
| `VictoriaLogsUsername` | `""` | Optional HTTP Basic authentication username. |
| `VictoriaLogsPassword` | `""` | HTTP Basic authentication password. |

## Cluster registration

| Key | Default | Meaning |
| --- | --- | --- |
| `ClusterName` | `""` | Unique name for this node. Leave empty to skip outbound registration. |
| `ClusterMasterAddr` | `ws://:8797` | WebSocket base URL of the master. Set the actual host and port on each joining node. |
| `ClusterToken` | `""` | Shared registration credential. Set the same private, nonempty value on the master and each joining node. |

See [Cluster management](./Cluster-Management.md) for master and worker configuration examples, proxy settings and troubleshooting. A successful connection creates a [`ClusterConnect` event](./Events-and-Retention.md) on each side.
