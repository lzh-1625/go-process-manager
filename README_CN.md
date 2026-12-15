# GPM

[English](./README.md) · **简体中文** · [下载](https://github.com/lzh-1625/go-process-manager/releases/latest) · [快速开始](#快速开始) · [从源码构建](#从源码构建)

GPM（Go Process Manager）用于运行和监控常驻服务与脚本。Web 界面和命令行工具打包在同一个可执行文件中，默认使用 SQLite，无需额外部署数据库。

- 为[进程](./docs/wiki/zh/进程管理.md)配置启动命令、工作目录、环境变量和自动重启策略，查看 CPU 和内存占用。Linux 上还可通过 [cgroup](./docs/wiki/zh/系统差异.md) 限制资源用量。
- 通过[集群管理](./docs/wiki/zh/集群管理.md)在同一界面查看多台主机上的进程，按节点筛选、启停单个进程或连接远程终端。
- 通过 Cron 定时计划、API 请求或进程状态变化[触发任务](./docs/wiki/zh/任务自动化.md)，并在任务成功后执行下一步。
- 按进程[分配权限](./docs/wiki/zh/角色与权限.md)，分别控制进程启停、日志查看和终端读写。临时协作时，可以分享限时有效的只读或可写终端。
- 通过 GET 或 POST Webhook 接收进程状态通知，结合进程日志和[系统事件](./docs/wiki/zh/事件记录.md)排查故障。

[在线演示](http://gpm.xcon.top/)的账号和密码均为 `root`。请勿在共享环境中输入真实凭据或业务数据。演示站离线时，可按下方步骤在本机试用。

## 快速开始

### 1. 下载并初始化

根据操作系统和处理器架构，从 [Releases](https://github.com/lzh-1625/go-process-manager/releases/latest) 或下表下载对应版本。精简版（`_slim`）不含 Bleve。

| 平台 | 标准版下载 |
| --- | --- |
| Linux x86-64 | [`gpm_linux_amd64`](https://github.com/lzh-1625/go-process-manager/releases/latest/download/gpm_linux_amd64) |
| Linux ARM64 | [`gpm_linux_arm64`](https://github.com/lzh-1625/go-process-manager/releases/latest/download/gpm_linux_arm64) |
| macOS（Apple 芯片） | [`gpm_darwin_arm64`](https://github.com/lzh-1625/go-process-manager/releases/latest/download/gpm_darwin_arm64) |
| macOS（Intel） | [`gpm_darwin_amd64`](https://github.com/lzh-1625/go-process-manager/releases/latest/download/gpm_darwin_amd64) |
| Windows x86-64 | [`gpm_windows_amd64.exe`](https://github.com/lzh-1625/go-process-manager/releases/latest/download/gpm_windows_amd64.exe) |

手动下载后，Linux 和 macOS 用户可将文件重命名为 `gpm`，执行 `chmod +x ./gpm`。Windows 用户可将文件重命名为 `gpm.exe`，在 PowerShell 中用 `.\gpm.exe` 替换下文的 `./gpm`。

也可以直接在空目录中运行以下命令，下载并初始化 Linux x86-64 版。

```bash
curl -fL https://github.com/lzh-1625/go-process-manager/releases/latest/download/gpm_linux_amd64 -o gpm
chmod +x ./gpm
./gpm --help
```

首次运行 `./gpm --help` 会生成 `~/.gpm/config.json`。**GPM 默认在所有网络接口上监听 8797 端口。** 仅在本机使用时，请在启动前将文件中的 `"Listen": ":8797"` 改为 `"Listen": "127.0.0.1:8797"`。

### 2. 启动并登录

```bash
./gpm run
```

保持终端开启，在本机浏览器访问 [http://127.0.0.1:8797](http://127.0.0.1:8797)。首次登录的账号和密码均为 `root`。登录后请立即在 **系统设置 → 修改密码** 中更换密码。

### 3. 运行第一个进程

在 **进程管理 → 创建进程** 中填写以下内容，其他选项保留默认值，然后点击 **确认**。

| 字段 | 示例值（Linux） |
| --- | --- |
| 进程名称 | `demo-worker` |
| 工作目录 | `/tmp` |
| 启动命令 | `/bin/sh -c 'while true; do echo "worker alive"; sleep 2; done'` |
| 日志上报 | 开启，以便检索历史输出 |

在同一目录另开一个终端，使用运行 GPM 的系统账号执行以下命令。

```bash
./gpm process start demo-worker
./gpm process list
```

列表中应显示 `demo-worker` 的状态为 `Running`。进程每两秒输出一次 `worker alive`。稍等几秒，在 **日志查看** 中搜索 `"worker alive"` 即可看到记录。

执行 `./gpm process stop demo-worker` 停止示例进程。在第一个终端按 `Ctrl+C` 可停止 GPM。更多命令见[命令行参考](./docs/wiki/zh/命令行参考.md)。

## 日志检索

用空格分隔的条件需要同时满足。双引号把含空格的内容合为一个条件，前缀只作用于紧随其后的条件。

| 查询 | 含义 |
| --- | --- |
| `error timeout` | 同时匹配 `error` 和 `timeout`。 |
| `^error` | 与 `error` 相同，使用默认匹配方式。 |
| `~"GET /api"` | 查找包含连续文本 `GET /api` 的日志。 |
| `error !debug` | 匹配 `error`，排除匹配 `debug` 的日志。`!^` 和 `^!` 也表示排除。 |
| `error !~/health` | 匹配 `error`，排除包含 `/health` 的日志。`~!` 与 `!~` 等价。 |

SQLite 使用 `LIKE`，普通匹配和 `~` 都可查找子串。需要本地全文索引时可选用 Bleve。GPM 也支持接入 Elasticsearch 或 VictoriaLogs。各后端的分词和匹配规则有所不同，详见[日志存储与检索](./docs/wiki/zh/日志存储与检索.md)。

## 后台运行与数据目录

注册系统服务前，先停止前台实例，将可执行文件放到固定目录，并确认有权限管理系统服务。

GPM 默认将数据存放在 `~/.gpm/`，其中 `~` 指运行 GPM 的系统账号的主目录。**如果服务账号不同，配置和数据库也可能不同。** 启动前请检查服务账号的监听配置。如果使用的是新数据库，首次登录后也要修改默认密码。

```bash
./gpm service install
./gpm service start
```

| 路径 | 用途 |
| --- | --- |
| `~/.gpm/config.json` | 监听地址、日志后端、重启次数等设置 |
| `~/.gpm/data.db` | 进程、任务、用户、权限、事件及使用 SQLite 存储的进程日志 |
| `~/.gpm/info.log` | GPM 自身的运行日志 |
| `~/.gpm/log.diskqueue/` | 等待写入存储后端的进程日志 |
| `~/.gpm/log.bleve/` | 使用 Bleve 时生成的本地索引 |

[服务运行](./docs/wiki/zh/服务运行.md) · [配置参考](./docs/wiki/zh/配置参考.md) · [系统差异](./docs/wiki/zh/系统差异.md)

## 从源码构建

安装 Node.js 和 npm，并按 [go.mod](./go.mod) 中的版本要求安装 Go。在仓库根目录执行以下命令，先构建 Web 界面，再将 `resources/dist` 嵌入可执行文件。

```bash
npm ci --prefix resources
npm run build --prefix resources
CGO_ENABLED=0 go build -o gpm ./cmd/go_process_manager
```

构建精简版时，在 `go build` 后加上 `-tags slim`。

## 参与贡献

欢迎通过 [Issues](https://github.com/lzh-1625/go-process-manager/issues) 报告问题或提出建议，也欢迎提交 Pull Request。项目采用 [MIT 许可证](./LICENSE)。
