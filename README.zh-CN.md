# komari-agent

[English](README.md) · 简体中文

轻量级主机监控代理程序，采集系统指标并通过 WebSocket 上报到 Komari 面板。

本仓库（`dorokuma/komari-agent`）基于上游 [komari-monitor/komari-agent](https://github.com/komari-monitor/komari-agent) 维护，默认禁用自动更新，并对敏感操作采取更严格的默认策略。

## 快速开始

使用命令行参数直接启动：

```bash
./komari-agent --endpoint "https://monitor.example.com" --token "<your-token>" --disable-web-ssh
```

也可以通过环境变量传入（在 Linux 服务中更推荐，可避免 token 出现在 `ps` 进程参数里）：

```bash
export AGENT_ENDPOINT="https://monitor.example.com"
export AGENT_TOKEN="<your-token>"
export AGENT_DISABLE_WEB_SSH=true
./komari-agent
```

或者使用 JSON 配置文件：

```bash
./komari-agent --config ./config.json
```

`config.json` 示例：

```json
{
  "endpoint": "https://monitor.example.com",
  "token": "<your-token>",
  "interval": 3,
  "disable_auto_update": true,
  "disable_web_ssh": true,
  "ignore_unsafe_cert": false
}
```

使用 Docker 运行（基于 [Dockerfile](Dockerfile) 构建，提供 `linux/amd64` 和 `linux/arm64` 镜像）：

```bash
docker run -d --name komari-agent \
  -e AGENT_ENDPOINT="https://monitor.example.com" \
  -e AGENT_TOKEN="<your-token>" \
  ghcr.io/dorokuma/komari-agent:latest \
  --disable-web-ssh
```

`Dockerfile` 的默认 `CMD` 是 `--help`，须在镜像名后传入参数（或 `--`）才会常驻运行，否则只会打印帮助并退出。

## 安装方式

### Linux、macOS 和 FreeBSD

运行 [install.sh](install.sh) 从 `dorokuma/komari-agent` 下载二进制文件并注册系统服务（支持 `systemd`、非 root Linux 下的 `systemd-user`、`openrc`、OpenWrt 的 `procd`、`upstart` 和 macOS 的 `launchd`；NixOS 会输出声明式配置片段）：

```bash
curl -fsSL https://raw.githubusercontent.com/dorokuma/komari-agent/main/install.sh -o install.sh
sudo sh install.sh -e "https://monitor.example.com" -t "<your-token>" --disable-web-ssh
```

安装脚本常用选项：

- `--install-dir <path>`：指定安装目录（Linux/FreeBSD root 默认 `/opt/komari`，非 root 默认 `~/.local/share/komari`，macOS 默认 `/usr/local/komari` 或 `~/.komari`）。
- `--install-service-name <name>`：指定服务名称（默认 `komari-agent`）。
- `--install-version <tag|snapshot>`：安装指定版本 tag 或最新的 `Snapshot-*` 预发布版本。
- `--install-ghproxy <prefix>`：显式指定 GitHub 下载代理前缀。
- `--install-no-mirror`：保留的兼容参数；脚本默认只直连 GitHub，不再自动回退第三方镜像。

> [!NOTE]
> `install.sh` 会把传入的启动参数直接写入服务单元文件。生产环境安装后，建议按 [安全建议](#安全建议) 移除 `ExecStart` 中的 `-t`，改为通过权限为 `0600` 的 `EnvironmentFile` 传入 `AGENT_TOKEN`。

### Windows

在 PowerShell 中运行 [install.ps1](install.ps1)。它支持相同的 `--install-dir`、`--install-service-name`、`--install-ghproxy` 和 `--install-version` 参数，必要时会请求管理员提权，并通过 `nssm` 注册 Windows 服务。

## 配置说明

参数可通过以下四种来源传入，靠后的来源会覆盖靠前的来源（空环境变量会被忽略）：

1. 内置默认值
2. 命令行参数
3. 环境变量
4. JSON 配置文件（`--config` 或 `AGENT_CONFIG_FILE`）

### 常用参数

| JSON 字段 | 环境变量 | 命令行参数 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `endpoint` | `AGENT_ENDPOINT` | `--endpoint`, `-e` | `""` | 面板地址 |
| `token` | `AGENT_TOKEN` | `--token`, `-t` | `""` | Agent API token |
| `interval` | `AGENT_INTERVAL` | `--interval`, `-i` | `3` | 数据采集间隔（秒） |
| `disable_auto_update` | `AGENT_DISABLE_AUTO_UPDATE` | `--disable-auto-update` | `true` | 禁用自动更新（仅显式设为 `false` 时开启） |
| `disable_web_ssh` | `AGENT_DISABLE_WEB_SSH` | `--disable-web-ssh` | `false` | 禁用远程控制（Web SSH 和远程命令执行） |
| `ignore_unsafe_cert` | `AGENT_IGNORE_UNSAFE_CERT` | `--ignore-unsafe-cert`, `-u` | `false` | 跳过 TLS 证书校验 |
| `config_file` | `AGENT_CONFIG_FILE` | `--config` | `""` | JSON 配置文件路径 |

<details>
<summary>完整参数列表</summary>

| JSON 字段 | 环境变量 | 命令行参数 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `auto_discovery_key` | `AGENT_AUTO_DISCOVERY_KEY` | `--auto-discovery` | `""` | 自动发现注册密钥 |
| `max_retries` | `AGENT_MAX_RETRIES` | `--max-retries`, `-r` | `3` | 最大重试次数 |
| `reconnect_interval` | `AGENT_RECONNECT_INTERVAL` | `--reconnect-interval`, `-c` | `5` | 重连间隔（秒） |
| `info_report_interval` | `AGENT_INFO_REPORT_INTERVAL` | `--info-report-interval` | `5` | 基础信息上报间隔（分钟） |
| `include_nics` | `AGENT_INCLUDE_NICS` | `--include-nics` | `""` | 仅统计指定网卡（逗号分隔，支持通配符） |
| `exclude_nics` | `AGENT_EXCLUDE_NICS` | `--exclude-nics` | `""` | 排除指定网卡（逗号分隔，支持通配符） |
| `include_mountpoints` | `AGENT_INCLUDE_MOUNTPOINTS` | `--include-mountpoint` | `""` | 仅统计指定挂载点（分号分隔） |
| `month_rotate` | `AGENT_MONTH_ROTATE` | `--month-rotate` | `0` | 流量统计每月重置日期（`0` 表示禁用） |
| `memory_include_cache` | `AGENT_MEMORY_INCLUDE_CACHE` | `--memory-include-cache` | `false` | 内存占用统计包含缓存和缓冲区 |
| `memory_report_raw_used` | `AGENT_MEMORY_REPORT_RAW_USED` | `--memory-exclude-bcf` | `false` | 按 `Total - Free - Buffers - Cached` 计算已用内存 |
| `custom_dns` | `AGENT_CUSTOM_DNS` | `--custom-dns` | `""` | 自定义 DNS 服务器（留空则使用系统默认） |
| `enable_gpu` | `AGENT_ENABLE_GPU` | `--gpu` | `false` | 启用详细 GPU 监控 |
| `custom_ipv4` | `AGENT_CUSTOM_IPV4` | `--custom-ipv4` | `""` | 自定义 IPv4 地址 |
| `custom_ipv6` | `AGENT_CUSTOM_IPV6` | `--custom-ipv6` | `""` | 自定义 IPv6 地址 |
| `get_ip_addr_from_nic` | `AGENT_GET_IP_ADDR_FROM_NIC` | `--get-ip-addr-from-nic` | `false` | 从网卡读取 IP 地址 |
| `host_proc` | `HOST_PROC` | *（无）* | `""` | 容器环境下宿主机 `/proc` 挂载路径 |
| `disable_compression` | `AGENT_DISABLE_COMPRESSION` | `--disable-compression` | `false` | 禁用 v2 gzip 和 `permessage-deflate` 传输压缩 |
| `prefer_ip_version` | `AGENT_PREFER_IP_VERSION` | `--prefer-ip-version` | `""` | 连接面板时优先使用的 IP 版本（`4` 或 `6`） |
| `traffic_state_file` | `AGENT_TRAFFIC_STATE_FILE` | `--traffic-state-file` | `""` | 流量账本状态文件路径（默认为可执行文件同目录下的 `traffic-state.json`） |

</details>

运行 `./komari-agent --help` 可查看全部命令行选项，参数定义详见 [cmd/flags/flag.go](cmd/flags/flag.go) 和 [cmd/root.go](cmd/root.go)。注意命令行参数 `--include-mountpoint` 为单数，JSON 和环境变量名则为复数。

## 安全建议

- **生产环境关闭远程控制。** 建议统一开启 `--disable-web-ssh`（或设置 `AGENT_DISABLE_WEB_SSH=true`）。如需启用远程控制，请先将 `komari-server` 升级到 `v1.6.2+`（包含提交 `1f9f068`），并评估目标主机上的 `pty.Setsize` 和硬链接截断风险。
- **启用 GPU 监控前核对服务端版本。** 使用 `--gpu` 前，请确认 `komari-server` 已包含提交 `618534f`。
- **不要在命令行直接传 token。** 在 Linux `systemd` 环境中，建议把 `AGENT_TOKEN` 放进仅 root 可读的文件，避免 `-t` 参数暴露在进程列表里：

```ini
# /etc/komari-agent.env (chmod 0600)
AGENT_ENDPOINT=https://monitor.example.com
AGENT_TOKEN=<your-token>
AGENT_DISABLE_WEB_SSH=true
```

```ini
# /etc/systemd/system/komari-agent.service
[Service]
EnvironmentFile=/etc/komari-agent.env
ExecStart=/opt/komari/agent
Restart=always
```

- **收紧本地凭据文件权限。** 使用 `--auto-discovery` 时，程序会以 `0600` 权限在可执行文件同目录写入 `auto-discovery.json`。包含 token 的 `config.json` 也应设为 `0600`。
- **保持 TLS 证书校验。** 生产环境请将 `ignore_unsafe_cert` 保持为 `false`。
- **显式控制自动更新。** 本仓库默认将 `disable_auto_update` 设为 `true`，防止未配置参数的节点自动升级覆盖定制版本。容器镜像内还包含 `/.komari-agent-container` 标记，会在 snapshot 轨道下跳过二进制自更新。

## 开发与构建

构建要求 Go `1.24.0` 或更高版本（见 [go.mod](go.mod)）。

通过 [Makefile](Makefile) 运行仓库检查：

```bash
make check
```

`make check` 会依次执行：

- `go vet ./...`
- `go test -skip '^Test(ICMP|TCP|HTTP)Ping$' ./...`（跳过依赖外网的 ping 测试）
- `go build ./...`

运行 [build_all.sh](build_all.sh)（Windows PowerShell 下可用 [build_all.ps1](build_all.ps1)）可交叉编译静态二进制文件，输出到 `./build/` 目录：

- `linux`：`amd64`、`arm64`、`386`、`arm`、`loong64`
- `windows`：`amd64`、`arm64`、`386`
- `darwin`：`amd64`、`arm64`
- `freebsd`：`amd64`、`arm64`、`386`、`arm`

### 发版与提交规范

- **自更新兼容性：** `go-github-selfupdate v1.2.3` 在稳定轨道下只识别非 prerelease 的正式 GitHub Release。发布 `v<upstream>-fork.<N>` 时不要勾选 prerelease。
- **提交信息格式：** 遵循 Conventional Commits（`type: 主题` 或 `type(scope): 主题`）。`type` 限小写 `feat`、`fix`、`docs`、`style`、`refactor`、`perf`、`test`、`build`、`ci`、`chore`、`revert`；`scope` 可选，匹配 `[a-z0-9._-]+`；主题不超过 72 个字符。Merge、revert、`fixup!`、`squash!` 提交豁免。本机 `commit-msg` hook 会自动校验格式、扫描密钥并拦截噪声词。

## 许可证

MIT，详见 [LICENSE](LICENSE)。
