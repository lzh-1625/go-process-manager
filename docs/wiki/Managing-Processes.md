# Managing processes

[User guide](./Home.md) · [简体中文](./zh/进程管理.md)

Sign in as `root` to create, edit or delete process definitions. In **Processes**, choose the local host for this example. If you already created `demo-worker` in the README, reuse it.

## Create and check a process

Open **Processes → Create Process**. On Linux or macOS, enter these values and click **Confirm**.

| Field | Value |
| --- | --- |
| Process Name | `demo-worker` |
| Working Directory | `/tmp` |
| Start Command | `/bin/sh -c 'while true; do echo "worker alive"; sleep 2; done'` |
| Auto Restart | Off |
| Log Report | On |

Start the process from its card or run the following commands in the GPM directory.

```bash
./gpm process start demo-worker
./gpm process list
```

Check that the state is `Running`. The terminal should print `worker alive` every two seconds. In **Logs**, search for `"worker alive"`. Stop the example with `./gpm process stop demo-worker`.

## Configure a real service

- Choose a unique name. GPM associates saved logs with the process name, so keep the old name handy after a rename.
- Use an existing working directory and run the program in the foreground. GPM splits the command into arguments and launches the executable directly. Shell features such as pipes and variable expansion require an explicit shell, as in the example above.
- Add environment variables as key/value pairs. The form stores pairs separated by semicolons, so avoid semicolons inside a value.
- Restart the process after changing the command, working directory, environment or [resource limits](./Platform-Differences.md). Stop it before deleting its definition.

## Choose a restart policy

| Settings | When GPM starts | When the process exits on its own |
| --- | --- | --- |
| Auto Restart off | Waits for a manual start or task | Stays stopped |
| Auto Restart on | Starts the process | Stops after exit code zero. Retries nonzero exits up to `ProcessRestartsLimit`, then enters `Warning`. |
| Auto Restart and Force Restart on | Starts the process | Retries after both normal and abnormal exits, with increasing delays and no retry limit. |

Use the normal **Stop** action to keep the process stopped until the next start. For one-shot jobs, leave **Auto Restart** off and schedule a [task](./Task-Automation.md). If the executable fails to launch, inspect the command, directory and permissions in `~/.gpm/info.log` before retrying.

## Send status notifications

1. As `root` or `admin`, open **Push**, create a GET or POST destination and enable it.
2. As `root`, select that destination under **Status Notifications** in the process settings.
3. Start and stop a test process. Look for `PushRequest` in [Events](./Events-and-Retention.md) and check the HTTP response code.

GPM substitutes `{$name}`, `{$status}`, `{$pid}` and `{$user}` in the URL and POST body. The operator may be empty for automatic actions. A POST body can look like this.

```json
{
  "process": "{$name}",
  "state": "{$status}",
  "pid": "{$pid}",
  "operator": "{$user}"
}
```

GPM sends notifications for `running`, `stopped` and `warning`. URL values are encoded. POST values are substituted directly, so test names containing quotes or backslashes before relying on JSON parsing.
