# GPM user guide

[Project README](../../README.md) · [简体中文](./zh/Home.md)

Start with the host where your service or script will run. GPM includes a web UI, a local CLI and SQLite storage in one binary.

## Run your first process

1. [Start GPM locally](./Running-the-Service.md), sign in and change the initial password.
2. [Create `demo-worker`](./Managing-Processes.md) and enable **Log Report**.
3. Search for `"worker alive"` in [Logs](./Log-Storage-and-Search.md). Stop the example when you're done.

## Find a guide

| I want to… | Guide |
| --- | --- |
| Install a background service or upgrade an existing one | [Running the service](./Running-the-Service.md) |
| Start a service at boot, limit restarts or send a webhook | [Managing processes](./Managing-Processes.md) |
| Connect workers to a master and manage remote processes | [Cluster management](./Cluster-Management.md) |
| Run a job on a schedule or after another job | [Task automation](./Task-Automation.md) |
| Choose a backend, find output or back up data | [Log storage and search](./Log-Storage-and-Search.md) |
| Trace a task, find who started a process or change retention | [Events and retention](./Events-and-Retention.md) |
| Give a teammate read-only access or share a terminal | [Roles and permissions](./Roles-and-Permissions.md) |
| Operate GPM from the host terminal | [CLI reference](./CLI-Reference.md) |
| Look up a setting, its default value and units | [Configuration reference](./Configuration-Reference.md) |
| Check CPU limits or how a process stops on my OS | [Platform differences](./Platform-Differences.md) |

## Where to look when something goes wrong

- **Processes** shows the current state, resource usage and live terminal output.
- **Logs** shows saved output from processes with log reporting enabled.
- **Events** records operations, task runs and state changes.
- `~/.gpm/info.log` contains GPM's own diagnostics. Check the home directory of the OS account running GPM.
