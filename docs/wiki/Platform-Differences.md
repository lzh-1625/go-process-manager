# Platform differences

[User guide](./Home.md) · [简体中文](./zh/系统差异.md)

Choose the [release](https://github.com/lzh-1625/go-process-manager/releases/latest) that matches the host running GPM. Check the host OS, executable paths and working directories when moving a process between machines.

## Choose a binary

| Host | Standard binary | Help after renaming |
| --- | --- | --- |
| Linux x86-64 | `gpm_linux_amd64` | `./gpm --help` |
| Linux ARM64 | `gpm_linux_arm64` | `./gpm --help` |
| macOS on Apple silicon | `gpm_darwin_arm64` | `./gpm --help` |
| macOS on Intel | `gpm_darwin_amd64` | `./gpm --help` |
| Windows x86-64 | `gpm_windows_amd64.exe` | `.\gpm.exe --help` |

Rename the download to `gpm` on Linux and macOS, then run `chmod +x ./gpm`. Use `gpm.exe` on Windows. The `_slim` variants omit [Bleve](./Log-Storage-and-Search.md). The examples using `/bin/sh` and `/tmp` assume a Unix-like host.

## Stop a process

| Host | Normal Stop behavior |
| --- | --- |
| Linux and macOS | GPM sends `SIGINT`. If the process is still running after `KillWaitTime` seconds (default `5`), GPM forces it to stop. |
| Windows | Go cannot deliver `SIGINT` through this process API. GPM immediately falls back to forced termination. |

If sending the interrupt fails, GPM skips the wait. An explicit force stop also skips it. The internal name `Kill9` refers to forced termination, which uses `SIGKILL` on Unix and `TerminateProcess` on Windows. For applications that must flush data, use their own shutdown command before stopping them on Windows.

## Limit CPU and memory on Linux

Enable **Resource Limit** in the [process configuration](./Managing-Processes.md), set the desired limits and restart the process. On macOS and Windows these settings have no effect.

- **CPU Limit (%)** uses one logical CPU as `100`. With the default `CgroupPeriod` of `100000` microseconds, a limit of `50` permits `50000` microseconds of CPU time per period.
- **Memory Limit (MB)** is multiplied by `1024 × 1024` bytes. For example, `512` sets a limit of 512 MiB.
- GPM needs permission to create cgroups and attach processes. The v1 path supports legacy and hybrid layouts. The v2 path uses a systemd slice.

**A process can run without its requested limits if cgroup setup fails.** Check `~/.gpm/info.log` for `enable cgroup failed` or `add process to cgroup failed` before relying on these limits.

## Follow a Docker container on Linux

The [`./gpm docker CONTAINER` command](./CLI-Reference.md) requires access to Docker and an existing container. It follows standard output, starting the container if necessary. Sending `SIGINT` or `SIGTERM` to this command requests a container stop with the configured `KillWaitTime`.
