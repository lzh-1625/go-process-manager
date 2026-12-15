# Cluster management

[User guide](./Home.md) · [简体中文](./zh/集群管理.md)

Open **Processes** on the master to view processes on multiple hosts, start or stop individual processes and open remote terminals. Every host runs the same GPM binary.

- The **master** accepts registrations and combines its own process list with those of connected nodes.
- Each **worker** opens an outbound WebSocket connection to the master. It uses that connection to send process lists, receive commands and relay terminal data.
- **Processes stay on their original hosts.** If the master goes offline, workers continue supervising their processes. GPM does not move workloads to another host.

## Try a cluster on one Linux host

Use two separate home directories to simulate two hosts. Start in a directory containing only the executable `gpm`. Check that local ports `8797` and `8798` are available. Run all commands from that directory.

### 1. Generate separate configurations

```bash
umask 077
mkdir -p master worker-a
HOME="$PWD/master" ./gpm --help
HOME="$PWD/worker-a" ./gpm --help
openssl rand -hex 32
```

The last command generates a random token. Replace both occurrences of `REPLACE_WITH_SHARED_HEX` with **the same generated value**. Merge the fields below into the generated files. Keep all other settings, especially each instance's own `SecretKey`.

For the **master**, edit `master/.gpm/config.json`. Leave `ClusterName` empty so the master skips outbound registration.

```json
{
  "Listen": "127.0.0.1:8797",
  "ClusterName": "",
  "ClusterToken": "REPLACE_WITH_SHARED_HEX"
}
```

For the **worker**, edit `worker-a/.gpm/config.json`. A nonempty `ClusterName` tells GPM to register with `ClusterMasterAddr` at startup.

```json
{
  "Listen": "127.0.0.1:8798",
  "ClusterName": "worker-a",
  "ClusterMasterAddr": "ws://127.0.0.1:8797",
  "ClusterToken": "REPLACE_WITH_SHARED_HEX"
}
```

### 2. Start both instances and verify registration

Start the master in the first terminal.

```bash
HOME="$PWD/master" ./gpm run
```

Start the worker in a second terminal.

```bash
HOME="$PWD/worker-a" ./gpm run
```

1. Open the [master](http://127.0.0.1:8797) and [worker](http://127.0.0.1:8798). Each has its own accounts. On a new instance, sign in with `root` as both the account and password. [Change the password](./Running-the-Service.md) on each instance.
2. On the master, open **Events** and select **Cluster Connection**. Look for a `ClusterConnect` event named `worker-a` with `role:master` in its details. The corresponding event on the worker has `role:node`.
3. On the **worker**, [create the `demo-worker` process](./Managing-Processes.md) and leave it stopped. The node filter uses the process list, so a worker without process definitions may be absent from the filter.
4. On the master, open **Processes → Filter → Node** and select `worker-a`. Start the `demo-worker` process labeled with that node, open its terminal and check for `worker alive` every two seconds. Then stop the example process.

When finished, press `Ctrl+C` in both terminals. Each instance keeps its data in its own home directory.

## Deploy across hosts

[Install GPM](./Running-the-Service.md) on each host and edit the service account's `~/.gpm/config.json`. Start with the master and worker settings above and adapt the addresses using the table below. Separate hosts can use the same port and their regular `HOME` directories.

| Deployment | Master `Listen` | Worker `ClusterMasterAddr` |
| --- | --- | --- |
| TLS reverse proxy on the master host | `127.0.0.1:8797` | `wss://gpm.example.com` |
| Direct connection on a trusted, isolated network | `10.0.0.10:8797` | `ws://10.0.0.10:8797` |

- Replace the example hostname or IP with an address the worker can reach. The worker's `Listen` controls its own management UI. Outbound registration requires no inbound connection from the master.
- Give each worker a unique name such as `worker-a` or `worker-b`. Prefer letters, digits and hyphens. Use the same nonempty `ClusterToken` on all instances and keep their `SecretKey` values separate.
- Set `ClusterMasterAddr` to the WebSocket base URL without a trailing slash. GPM appends `/api/cluster` and the registration parameters. The proxy must support WebSocket upgrades on that path and preserve the query string. Browser terminals also need WebSocket support on `/api/ws`.
- Prefer `wss://` across networks and restrict access to management ports. The registration query contains the token, so redact query strings from proxy logs. Process lists can include environment variables. Connect only to a trusted master.

Start the master first, then the workers. Restart running instances to load file changes. To add another worker later, configure and start just the new instance and check for its `ClusterConnect` event on the master.

## Choose where to perform an operation

| Operation | Where to perform it |
| --- | --- |
| View remote processes, start or stop one, or attach to its terminal | Sign in to the master as `root` or `admin`. Regular users only see their assigned local processes. |
| Edit an existing remote process | Use `root` on the master. Commands and working directories resolve on the worker. |
| Create or delete a process, share a terminal or take control | Sign in to the instance that owns the process. |
| Start all, stop all or run tasks | These actions apply only to local processes on the current instance, regardless of the node filter. |
| Search historical logs or events, manage users, or configure webhooks | Each instance manages these separately. The cluster connection does not aggregate this data. |

**Edit processes with webhook assignments on the worker.** The master's edit dialog lists the master's notification destinations and saves the selected IDs on the worker. The same ID can refer to different destinations on the two instances.

**Check the instance before using the CLI.** On the master, `./gpm process list` can include remote processes but has no node column. The `start`, `stop` and `exec` commands look up local names. Run [CLI commands](./CLI-Reference.md) on the worker that owns the process. In the single-host example, use `HOME="$PWD/worker-a" ./gpm process list` to query the worker.

For API operations, read `node` and `uuid` from the target row of `GET /api/processes` on the master. Include both fields in `POST /api/processes/start` or `POST /api/processes/stop`, for example `{"node":"worker-a","uuid":7}`. Different instances can reuse the same `uuid`. Omitting `node` targets a local process on the master.

## Reconnect, remove a worker or troubleshoot

- **After a disconnect**, workers reconnect automatically with increasing retry delays capped at 60 seconds. Each worker sends its current process list after reconnecting.
- **To remove a worker**, clear its `ClusterName` and restart it. This stops outbound registration. Continue to restrict inbound access to the instance's registration endpoint.
- **To rotate the shared token**, update `ClusterToken` on the master and all workers, then restart each instance. Schedule downtime for the processes managed by each host.

| Symptom | What to check |
| --- | --- |
| Registration fails | Read `~/.gpm/info.log` on both hosts. Check the address, token, proxy and node name. The master rejects a name already in use by a connected node. |
| Registration succeeds but the list is empty | Confirm the worker has a process definition. Use an administrator account on the master, clear the name and node filters, then refresh. |
| A remote action times out | The master waits its own `KillWaitTime` plus 3 seconds for a response, 8 seconds by default. Check the actual process state on the worker before retrying. |
| The process appears but its terminal is unavailable | Confirm the process is running and check the proxy for `/api/ws`. Reopen the terminal after the worker reconnects. |

See also [Configuration reference](./Configuration-Reference.md), [Events and retention](./Events-and-Retention.md) and [Roles and permissions](./Roles-and-Permissions.md).
