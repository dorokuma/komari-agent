# AGENTS.md
- 档位：L1
- 唯一检查入口：`make check`
- `origin` 允许推，`upstream`（`pushurl=DISABLED`）严禁推送
- 严禁改动运行实例目录 `../komari`
- 现网部署红线：统一启用 --disable-web-ssh；启用远程控制前须先升 komari-server 至 v1.6.2+（含 1f9f068）并评估 pty.Setsize/硬链接截断；启用 --gpu 须先确保服务端含 618534f
- 发版约束：go-github-selfupdate v1.2.3 仅识别非 prerelease 正式 GitHub Release（v<upstream>-fork.<N> 禁标 prerelease）
