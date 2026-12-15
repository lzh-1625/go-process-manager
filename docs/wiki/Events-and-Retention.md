# Events and retention

[User guide](./Home.md) · [简体中文](./zh/事件记录.md)

Open **Events** as `root` or `admin`. GPM stores events in the `event` table in `~/.gpm/data.db`, independently of the [process log backend](./Log-Storage-and-Search.md).

## Trace a task run

1. Select a time range and enter the task name, for example `daily-report`. **Name** accepts a partial match. **User** and **Event Type** require exact matches.
2. Find `TaskStart` and click its `traceID` value. Clear the name and type filters, then click **Search** to include other tasks in the same chain.
3. Find `TaskStop` and inspect `success` and `time`. A skipped condition can still produce `success:true`. Check the target's process events and output separately to confirm the work ran.

## Filter by additional details

Use a key alone to check for its presence or `key:value` to match a value. Comma-separated conditions all apply to the same event.

| Filter | Finds |
| --- | --- |
| `traceID` | Task events with a trace ID |
| `traceID,success:false` | Failed task runs |
| `method:POST,uri:/api/processes/start` | Requests to start a process |
| `role:master` | Node registrations seen by the cluster master |
| `code:500` | Webhook responses with HTTP status 500 |

If **API Request** returns no results, clear the type filter and search for `method` or `uri`. The current dropdown sends `ApiRequest` while GPM stores `APIRequest`.

## Event types

| Type | Recorded when | What to inspect |
| --- | --- | --- |
| `ProcessStart` | A process enters the running state | `restartTimes` |
| `ProcessStop` | A process exits, including an unexpected exit | `startTime` and `wait` |
| `ProcessWarning` | A launch fails or the retry limit is reached | `reason` and `startTime` when available |
| `ProcessConnect` | A terminal attaches to a process | User or shared connection identity |
| `TaskStart` | A task starts | `traceID` |
| `TaskStop` | A task finishes | `traceID`, `success` and `time` |
| `APIRequest` | An authenticated `POST`, `PUT` or `DELETE` finishes, including failures | `uri`, `method` and `status` |
| `PushRequest` | GPM attempts an enabled webhook | Substituted values and `code` or `err` |
| `ClusterConnect` | A node registers with the master | `role` on each side and `ip` on the master |

A single action can produce several events. A successful `APIRequest` confirms the HTTP response. Look for `ProcessStart` to confirm the process ran. For a webhook, `success:true` means a response arrived, so check `code` as well.

## Set retention

At startup, GPM reads [`EventStorageTime`](./Configuration-Reference.md) to decide whether to schedule cleanup. The job runs at `03:00` each day in the host's local time.

| Value in days | Effect |
| --- | --- |
| Positive, default `30` | Deletes events older than the specified number of days. |
| `0` | Deletes all events created before each cleanup run. |
| Negative | Disables automatic cleanup when GPM starts. |

Back up `data.db` before shortening retention. Restart GPM after changing the setting, especially when enabling or disabling cleanup. The next scheduled run applies the threshold. Restoring deleted events requires a backup.
