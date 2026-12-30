# komari-agent

English · [简体中文](README.zh-CN.md)

A lightweight monitoring agent that collects host metrics and reports them to a Komari dashboard over WebSocket.

This repository (`dorokuma/komari-agent`) is a maintained fork of upstream [komari-monitor/komari-agent](https://github.com/komari-monitor/komari-agent), with automatic updates disabled by default and tighter defaults for security-sensitive operations.

## Quick Start

Start the agent directly with CLI flags:

```bash
./komari-agent --endpoint "https://monitor.example.com" --token "<your-token>" --disable-web-ssh
```

Or pass credentials through environment variables (preferred on Linux services so the token does not appear in `ps`):

```bash
export AGENT_ENDPOINT="https://monitor.example.com"
export AGENT_TOKEN="<your-token>"
export AGENT_DISABLE_WEB_SSH=true
./komari-agent
```

Or load settings from a JSON file:

```bash
./komari-agent --config ./config.json
```

Example `config.json`:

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

Run with Docker (images are published for `linux/amd64` and `linux/arm64` from [Dockerfile](Dockerfile)):

```bash
docker run -d --name komari-agent \
  -e AGENT_ENDPOINT="https://monitor.example.com" \
  -e AGENT_TOKEN="<your-token>" \
  ghcr.io/dorokuma/komari-agent:latest \
  --disable-web-ssh
```

`Dockerfile` sets `CMD ["--help"]` by default, so pass at least one flag (or `--`) after the image name to keep the agent running instead of printing help and exiting.

## Installation

### Linux, macOS, and FreeBSD

Run [install.sh](install.sh) to download a release binary from `dorokuma/komari-agent` and register a system service (`systemd`, `systemd-user` for non-root Linux, `openrc`, `procd` on OpenWrt, `upstart`, or `launchd` on macOS; NixOS prints a declarative snippet):

```bash
curl -fsSL https://raw.githubusercontent.com/dorokuma/komari-agent/main/install.sh -o install.sh
sudo sh install.sh -e "https://monitor.example.com" -t "<your-token>" --disable-web-ssh
```

Installer options:

- `--install-dir <path>`: Override the binary directory (default `/opt/komari` for root on Linux/FreeBSD, `~/.local/share/komari` for non-root Linux/FreeBSD, `/usr/local/komari` or `~/.komari` on macOS).
- `--install-service-name <name>`: Override the service name (default `komari-agent`).
- `--install-version <tag|snapshot>`: Install a specific release tag or the latest `Snapshot-*` prerelease.
- `--install-ghproxy <prefix>`: Route downloads through an explicit GitHub proxy prefix.
- `--install-no-mirror`: Kept for compatibility; direct GitHub download with no third-party mirror fallback is already the default.

> [!NOTE]
> `install.sh` writes forwarded flags directly into the generated service unit. For production hosts, remove `-t` from `ExecStart` after installation and move `AGENT_TOKEN` into a restricted `EnvironmentFile` as shown in [Security](#security).

### Windows

Use [install.ps1](install.ps1) in PowerShell. It accepts the same `--install-dir`, `--install-service-name`, `--install-ghproxy`, and `--install-version` options and installs the agent as a Windows service via `nssm` (requesting administrator elevation if needed).

## Configuration

Settings can come from four sources. Later entries override earlier ones (empty environment variables are ignored):

1. Built-in defaults
2. CLI flags
3. Environment variables
4. JSON config file (`--config` or `AGENT_CONFIG_FILE`)

### Common Options

| JSON key | Environment variable | CLI flag | Default | Description |
| --- | --- | --- | --- | --- |
| `endpoint` | `AGENT_ENDPOINT` | `--endpoint`, `-e` | `""` | Dashboard URL |
| `token` | `AGENT_TOKEN` | `--token`, `-t` | `""` | Agent API token |
| `interval` | `AGENT_INTERVAL` | `--interval`, `-i` | `3` | Metric collection interval in seconds |
| `disable_auto_update` | `AGENT_DISABLE_AUTO_UPDATE` | `--disable-auto-update` | `true` | Disable automatic updates (enabled only if explicitly set to `false`) |
| `disable_web_ssh` | `AGENT_DISABLE_WEB_SSH` | `--disable-web-ssh` | `false` | Disable remote control (Web SSH and remote execution) |
| `ignore_unsafe_cert` | `AGENT_IGNORE_UNSAFE_CERT` | `--ignore-unsafe-cert`, `-u` | `false` | Skip TLS certificate verification |
| `config_file` | `AGENT_CONFIG_FILE` | `--config` | `""` | Path to a JSON config file |

<details>
<summary>Full Parameter Reference</summary>

| JSON key | Environment variable | CLI flag | Default | Description |
| --- | --- | --- | --- | --- |
| `auto_discovery_key` | `AGENT_AUTO_DISCOVERY_KEY` | `--auto-discovery` | `""` | Auto-discovery key for registering this node |
| `max_retries` | `AGENT_MAX_RETRIES` | `--max-retries`, `-r` | `3` | Maximum number of retries |
| `reconnect_interval` | `AGENT_RECONNECT_INTERVAL` | `--reconnect-interval`, `-c` | `5` | Reconnect interval in seconds |
| `info_report_interval` | `AGENT_INFO_REPORT_INTERVAL` | `--info-report-interval` | `5` | Basic info report interval in minutes |
| `include_nics` | `AGENT_INCLUDE_NICS` | `--include-nics` | `""` | Network interfaces to include (comma-separated, supports wildcards) |
| `exclude_nics` | `AGENT_EXCLUDE_NICS` | `--exclude-nics` | `""` | Network interfaces to exclude (comma-separated, supports wildcards) |
| `include_mountpoints` | `AGENT_INCLUDE_MOUNTPOINTS` | `--include-mountpoint` | `""` | Mount points to include for disk stats (semicolon-separated) |
| `month_rotate` | `AGENT_MONTH_ROTATE` | `--month-rotate` | `0` | Day of month to reset traffic stats (`0` disables it) |
| `memory_include_cache` | `AGENT_MEMORY_INCLUDE_CACHE` | `--memory-include-cache` | `false` | Include cache and buffers in memory usage |
| `memory_report_raw_used` | `AGENT_MEMORY_REPORT_RAW_USED` | `--memory-exclude-bcf` | `false` | Report raw used memory (`Total - Free - Buffers - Cached`) |
| `custom_dns` | `AGENT_CUSTOM_DNS` | `--custom-dns` | `""` | Custom DNS server (uses system DNS when empty) |
| `enable_gpu` | `AGENT_ENABLE_GPU` | `--gpu` | `false` | Enable detailed GPU monitoring |
| `custom_ipv4` | `AGENT_CUSTOM_IPV4` | `--custom-ipv4` | `""` | Custom IPv4 address |
| `custom_ipv6` | `AGENT_CUSTOM_IPV6` | `--custom-ipv6` | `""` | Custom IPv6 address |
| `get_ip_addr_from_nic` | `AGENT_GET_IP_ADDR_FROM_NIC` | `--get-ip-addr-from-nic` | `false` | Read IP address from a network interface |
| `host_proc` | `HOST_PROC` | *(none)* | `""` | Host `/proc` mount point when running in a container |
| `disable_compression` | `AGENT_DISABLE_COMPRESSION` | `--disable-compression` | `false` | Disable v2 gzip and `permessage-deflate` compression |
| `prefer_ip_version` | `AGENT_PREFER_IP_VERSION` | `--prefer-ip-version` | `""` | Preferred IP version for dashboard connections (`4` or `6`) |
| `traffic_state_file` | `AGENT_TRAFFIC_STATE_FILE` | `--traffic-state-file` | `""` | Traffic ledger state file path (defaults to `traffic-state.json` next to the resolved executable) |

</details>

Run `./komari-agent --help` for the CLI list, or inspect [cmd/flags/flag.go](cmd/flags/flag.go) and [cmd/root.go](cmd/root.go). Note that `--include-mountpoint` is singular while the JSON and env keys are plural.

## Security

- **Disable remote control in production.** Pass `--disable-web-ssh` (or set `AGENT_DISABLE_WEB_SSH=true`). Before turning remote control on, upgrade `komari-server` to `v1.6.2+` (including commit `1f9f068`) and review `pty.Setsize` and hardlink truncation behavior on the target host.
- **Check server support before enabling GPU metrics.** Enable `--gpu` only when `komari-server` includes commit `618534f`.
- **Keep tokens out of process arguments.** On Linux with `systemd`, store `AGENT_TOKEN` in a root-only file instead of passing `-t` on the command line:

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

- **Protect local credential files.** When using `--auto-discovery`, the agent writes `auto-discovery.json` with mode `0600` next to the executable. Use mode `0600` for any `config.json` holding a token as well.
- **Verify TLS certificates.** Leave `ignore_unsafe_cert` at `false` in production.
- **Keep auto-update explicit.** This fork sets `disable_auto_update` to `true` by default so unmanaged upgrades do not replace custom builds. Container images also create `/.komari-agent-container` and skip binary self-update on the snapshot track.

## Development

Requires Go `1.24.0` or newer (see [go.mod](go.mod)).

Run the repository check suite via [Makefile](Makefile):

```bash
make check
```

`make check` runs:

- `go vet ./...`
- `go test -skip '^Test(ICMP|TCP|HTTP)Ping$' ./...` (skips network ping tests)
- `go build ./...`

Build static release binaries for all supported platforms with [build_all.sh](build_all.sh) (or [build_all.ps1](build_all.ps1) on Windows PowerShell). Outputs go to `./build/`:

- `linux`: `amd64`, `arm64`, `386`, `arm`, `loong64`
- `windows`: `amd64`, `arm64`, `386`
- `darwin`: `amd64`, `arm64`
- `freebsd`: `amd64`, `arm64`, `386`, `arm`

### Release and Commit Conventions

- **Self-update compatibility:** `go-github-selfupdate v1.2.3` only recognizes non-prerelease GitHub Releases on the stable track. Do not mark `v<upstream>-fork.<N>` release tags as prerelease.
- **Commit format:** Use Conventional Commits (`type: subject` or `type(scope): subject`) with lowercase type in `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`, optional scope matching `[a-z0-9._-]+`, and a subject of 72 characters or fewer. Merge, revert, `fixup!`, and `squash!` commits are exempt. Local `commit-msg` hooks validate format, scan for secrets, and block noise words.

## License

MIT. See [LICENSE](LICENSE).
