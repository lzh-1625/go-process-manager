# Log storage and search

[User guide](./Home.md) · [简体中文](./zh/日志存储与检索.md)

The process terminal shows live output. For searchable history, enable **Log Report** on the [process](./Managing-Processes.md). GPM queues new output on disk and writes it in batches. Enabling reporting later cannot recover earlier output.

## Find a log entry

1. In **Logs**, open the filter panel. Select the process and time range. Start with a broad range if you are unsure when the issue occurred.
2. Enter a query and press Enter. Use the context controls on a result to read the surrounding lines.
3. If the list is empty, clear the filters, verify that the process is producing new output, then check [log permissions](./Roles-and-Permissions.md) and `~/.gpm/info.log` for write errors.

Spaces separate conditions. Every condition must hold. Quotes group words into one search term. A prefix only affects the next term.

| Query | Result |
| --- | --- |
| `error timeout` | Both terms match in the same entry. |
| `^error` | Same default match as `error`. |
| `"out of memory"` | One search term containing spaces. |
| `~"GET /api"` | Finds the substring `GET /api`, including the space. |
| `~GET /api` | Two conditions. Only `GET` uses substring matching. |
| `error !debug` | Excludes default matches for `debug`. The prefixes `!^` and `^!` also work. |
| `error !~/health` | Excludes the substring `/health`. The prefix `~!` is equivalent to `!~`. |

## Choose a backend

Set `StorgeType` in [Settings](./Configuration-Reference.md). Use that exact spelling. The setting applies to process output. GPM always keeps its users, tasks and [events](./Events-and-Retention.md) in SQLite.

| Backend | `StorgeType` | Search and setup |
| --- | --- | --- |
| SQLite | `sqlite` | Default. Both ordinary and `~` searches use SQL `LIKE`. No extra service required. |
| Bleve | `bleve` | Local full-text index with wildcard matching for `~`. Requires the standard build. |
| Elasticsearch | `es` | Set `EsUrl` and `EsIndex`. Full-text queries use `log` and wildcard queries use `log.keyword`. |
| VictoriaLogs | `victorialogs` | Set `VictoriaLogsUrl` to the base URL. GPM uses case-insensitive text and substring queries. |

**Switching backends leaves existing logs in the old backend.** Record the original settings and back up the data. Restart GPM after switching, then generate and search for a new line. To read older entries, keep the previous backend and its configuration available. Switch away from Bleve before installing a slim binary.

## Back up local data

Stop GPM before copying the entire `~/.gpm/` directory of the account running it. Keep the backup private. Back up Elasticsearch and VictoriaLogs separately.

| Entry | Contents |
| --- | --- |
| `config.json` | Settings, credentials and signing key |
| `data.db` | Process definitions, accounts, permissions, tasks, events and SQLite process logs |
| `log.diskqueue/` | Output waiting to be written to the selected backend |
| `log.bleve/` | Local index if Bleve has been used |
| `info.log` | GPM diagnostics, including API request paths |

[Event retention](./Events-and-Retention.md) only cleans up system events. Plan disk capacity and log retention for the selected backend separately.
