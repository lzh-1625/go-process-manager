# Running the service

[User guide](./Home.md) · [简体中文](./zh/服务运行.md)

For a first run, start GPM in the foreground. For unattended operation, register it as a system service. Use one instance per data directory.

## Prepare the binary and configuration

1. Download the binary for your [platform](./Platform-Differences.md) from [Releases](https://github.com/lzh-1625/go-process-manager/releases/latest). Place it in a permanent directory and rename it to `gpm` or `gpm.exe`. Choose a standard build if you need Bleve.
2. Choose an OS account with a writable home directory and permission to run the programs you plan to manage. Use a dedicated account for production.
3. On Linux or macOS, run the following in the binary's directory. On Windows, use `.\gpm.exe --help` in PowerShell.

```bash
chmod +x ./gpm
./gpm --help
```

The first invocation creates `~/.gpm/config.json`. **By default, GPM listens on all interfaces on port 8797.** For local access, set `Listen` to `127.0.0.1:8797` in the generated file before starting the server. Keep the other fields, including `SecretKey`. Review the [configuration reference](./Configuration-Reference.md) before allowing remote access.

## Start and verify

```bash
./gpm run
```

1. Open [http://127.0.0.1:8797](http://127.0.0.1:8797) on the host. Adjust the URL if you changed the port.
2. On a fresh database, use `root` for both the account and password. Go to **Settings → Change Password** immediately.
3. In another terminal, run `./gpm process list` as the same OS user. An empty table is normal on a new installation.
4. [Create a test process](./Managing-Processes.md) and verify its output before adding production services.

Press `Ctrl+C` to shut down GPM. This also stops the processes it manages on this host. When GPM starts again, it launches processes with **Auto Restart** enabled.

## Register a system service

Stop the foreground instance first. Run the following commands with permission to manage OS services.

```bash
./gpm service install
./gpm service start
```

**Check which account runs the service.** A different home directory means a different `~/.gpm/`. Verify the service account's configuration before startup. If the process list is unexpectedly empty or the password no longer works, check that account's `data.db` before resetting anything.

| Goal | Command |
| --- | --- |
| Stop the service | `./gpm service stop` |
| Apply startup settings | `./gpm service restart` |
| Remove the registration after stopping | `./gpm service uninstall` |

## Upgrade an existing installation

1. Schedule downtime for the managed processes. Stop GPM and [back up its data](./Log-Storage-and-Search.md).
2. Keep the current executable for rollback. Replace it at the registered path and check execution permissions.
3. Start GPM and check `./gpm process list`, the web UI and a recent log entry. Start any required processes that have **Auto Restart** disabled.
4. If startup fails, check `~/.gpm/info.log` and the OS service manager's logs. For a rollback, stop GPM and restore the matching binary and data backup.
