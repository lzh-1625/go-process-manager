# Task automation

[User guide](./Home.md) · [简体中文](./zh/任务自动化.md)

Use **Tasks** as `root` or `admin` to automate operations on local processes. A trigger starts the task, a condition decides whether to act, and the action determines when the next step can run.

## Schedule a one-shot job

1. As `root`, [create a process](./Managing-Processes.md) named `report`. On Linux or macOS, use `/tmp` as the working directory and `/bin/sh -c 'echo report-ready; sleep 1'` as the command. Enable **Log Report** and leave **Auto Restart** off.
2. In **Tasks → New Task**, name the task `daily-report`. Set both **Condition Target** and **Action Target** to `report`. Choose **Stopped** and **Complete Start**.
3. Enter `30 3 * * *` in **Cron Job** and save. Start the task manually once. Check for `report-ready` in **Logs** and find the matching `TaskStop` in [Events](./Events-and-Retention.md).
4. Turn on **Enable Cron** in the task list. The job now runs daily at `03:30` in the host's local time.

## Choose an action

| Action | When the task can continue |
| --- | --- |
| Async Start | After requesting a start. Check process state separately for readiness. |
| Complete Start | After the started process exits. The default wait is `60` seconds, set by `TaskTimeout`. |
| Async Stop | As soon as the stop request is dispatched. |
| Complete Stop | After the stop operation returns. The normal stop uses `KillWaitTime`. |
| Restart | After requesting a stop and starting the process again. Avoid this while the target is starting or stopping. |

Use **Complete Start** for short jobs. Any exit code satisfies the wait, including a nonzero one. If the wait times out, the task fails and the process can keep running. Use **Async Start** for a long-running service.

## Conditions and task chains

- Leave **Condition Target** empty or select **No Condition** to skip the check. In the current implementation, the condition tests the **Action Target** even when another condition target is selected. Set both targets to the same process.
- **Stopped** matches any state other than running or starting, including warnings. **Error** matches the warning state.
- Create the downstream task first, then select its ID under **Next Task**. An unmet condition skips the action and the next task. Avoid cycles. Tasks in a chain share a `traceID`.
- A running task skips overlapping scheduled runs. Wait until it finishes before editing or deleting it.

## Trigger options

| Trigger | Setup |
| --- | --- |
| Schedule | Use five fields for minute through weekday, or prepend seconds. `*/10 * * * * *` runs every ten seconds. Disable Cron before changing an active expression, save it, then re-enable Cron. |
| Process state | Set **Trigger Target** and **Trigger Event**. **Start** fires as startup begins, **Stop** on entering the stopped state, and **Exception** on warning. Allow time for a service to become ready. |
| API | Turn on **Enable API** for the saved task. Edit it to copy or regenerate the private URL. Send a `GET` request to trigger a background run. Check events for the result. |

Turning off Cron leaves other triggers available. Protect the API URL like a password. Request paths can appear in diagnostic and proxy logs.

## Run or stop a task from the CLI

Find the task ID with `./gpm task list`. For example, if the ID is `12`, use `./gpm task start 12` to run it or `./gpm task stop 12` to request cancellation.

Stopping a task stops its current scheduler and can prevent later steps. It does not terminate the target process or interrupt an active exit wait. To resume scheduled runs, switch Cron off and on after the task finishes. To stop the process itself, use [process commands](./CLI-Reference.md).
