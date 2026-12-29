> **给 AI 智能体**：把下面这段直接交给你的智能体，它就能自动下载并安装（点代码块右上角可复制）。

```text
帮我在这台 Mac 上安装 trae4054watch（macOS arm64 菜单栏工具）：
1. 先读 https://raw.githubusercontent.com/thiswind/trae4054watch/main/README.md
2. 按其中「方式一：下载 Release」：下载最新 Release（https://github.com/thiswind/trae4054watch/releases/latest）里的 trae4054watch_*_darwin_arm64.tar.gz
3. 解压后执行 bash install.sh
4. 用 launchctl list | grep trae4054watch 验证已安装并运行，最后告诉我结果
```

<p align="center">
  <img src="docs/icon.png" width="128" alt="Trae4054Watch icon">
</p>

# trae4054watch

Trae CN 自定义模型 4054 报错的自动恢复工具（macOS 菜单栏常驻）。

检测到 Trae 日志里出现 `errorCode: 4054` 时，自动精准重启 `ai-server` 子进程（重建到 Trae 云网关的 WebSocket 长连接）——等效于重启 Trae，但**不用重启整个 Trae**，聊天窗口和会话状态都还在。

## 背景

在 Trae CN 里配置自定义模型（DeepSeek 官方 API、第三方中转站等）时，会隔一段时间复发一次 4054：

```
Custom model internal error occurred. Please check the proxy response for details.
```

之后该会话就"死"了：发消息要么 60 秒 `request_timeout`，要么报 `session has no active turn`，压缩上下文也失败。重启 Trae 能恢复，但代价是丢掉整个窗口状态。

原因在 Trae 自定义模型的代理链路：请求不是从本机直连你的模型端点，而是本机 `ai-server` 通过一条 WebSocket 长连接交给 Trae 云网关转发；这条长连接老化后就会一直报 4054。杀掉 `ai-server` 让主进程重新拉起它，连接就会重建。

## 截图

菜单栏菜单：

![菜单](docs/menu.png)

触发后的 60 秒倒计时浮窗（右上角，不抢焦点）：

![倒计时浮窗](docs/countdown.png)

## 功能

- **自动监控**：每 2 秒增量读取 Trae CN 最新日志的 `renderer*.log`，命中 `"errorCode":4054` 即触发
- **精准重启**：只 `pkill` `ai-server` 子进程，由 Trae 主进程重新拉起，不重启整个 Trae
- **手动触发**：菜单栏里随时可以点「手动重启 ai-server」
- **触发反馈**：提示音 + 菜单栏标题闪 + 菜单里记录「上次触发: HH:MM:SS（自动/手动）」
- **60 秒倒计时浮窗**：触发后屏幕右上角弹出小进度窗，走完提示"应该可以用了，去发消息吧"，期间菜单项禁用防连点
- **开机自启**：LaunchAgent 常驻

## 安装

### 方式一：下载 Release（推荐）

只提供 **macOS arm64（Apple Silicon）** 的预编译包，和作者本机环境一致（macOS 27 / Apple Silicon）。

从 [Releases](../../releases) 下载 `trae4054watch_<版本>_darwin_arm64.tar.gz`，解压后：

```bash
tar -xzf trae4054watch_0.1.0_darwin_arm64.tar.gz
cd trae4054watch_0.1.0_darwin_arm64
bash install.sh
```

脚本会：把两个二进制装到 `~/.local/bin/`、去掉下载隔离标记并做 ad-hoc 签名、安装 LaunchAgent（登录自启）。

> 如果 macOS 提示「无法验证开发者」：在终端执行 `xattr -dr com.apple.quarantine ~/.local/bin/trae4054watch ~/.local/bin/trae4054-countdown`，再跑一次 `~/.local/bin/trae4054watch -install`。

### 方式二：App 包（从启动台 / Spotlight 打开）

如果不想每次都在终端敲命令，可以做一个 `Trae4054Watch.app` 放进 `/Applications`：

```bash
# 在源码目录里（或 Release 包解压目录里）
bash make_app.sh /Applications
```

之后可以在启动台或 Spotlight 搜 `Trae4054Watch` 双击启动；它是 `LSUIElement` 应用，只在菜单栏驻留、不占 Dock。

- **单实例保护**：LaunchAgent 已经拉起一份时，再点 App 会提示「已在运行，无需重复启动」并退出，不会起两份。
- 菜单栏里点「退出」后，**下次开机仍会由 LaunchAgent 自动启动**；想手动再起就点 App 或终端跑 `~/.local/bin/trae4054watch`。

### 方式三：从源码编译

要求：macOS、Go 1.21+、Xcode 命令行工具（`swiftc`）、CGO。

```bash
git clone https://github.com/thiswind/trae4054watch.git
cd trae4054watch

# 编译主程序（菜单栏 + 日志监控）
CGO_ENABLED=1 go build -o trae4054watch .

# 编译倒计时浮窗助手
swiftc -O countdown.swift -o trae4054-countdown

mkdir -p ~/.local/bin
cp trae4054watch trae4054-countdown ~/.local/bin/

# macOS 上自行编译的二进制需要 ad-hoc 签名，否则运行会被系统 SIGKILL（exit 137）
codesign --force --sign - ~/.local/bin/trae4054watch ~/.local/bin/trae4054-countdown

# 安装 LaunchAgent（登录后自动启动）
~/.local/bin/trae4054watch -install
```

卸载：

```bash
~/.local/bin/trae4054watch -uninstall
```

## 使用

菜单栏右侧会出现 `T4054●`（● 表示正在监控，○ 表示已暂停）。点开：

- **停止监控 / 启动监控** —— 暂停或恢复日志监控
- **手动重启 ai-server** —— 立即执行一次重启（会进入 60 秒倒计时）
- **上次触发: HH:MM:SS（自动/手动）** —— 最近一次触发的记录
- **退出** —— 停止监控并退出（LaunchAgent 不会自动拉起）

触发后的时间线：

1. `pkill` ai-server（约 1.5 秒后主进程把它重新拉起）
2. 右上角弹出 60 秒倒计时浮窗，菜单栏标题显示剩余秒数
3. 倒计时结束：浮窗变绿并提示"应该可以用了，去发消息吧"，菜单项恢复可点

**注意**：触发后需要等约 30–60 秒再发消息（Trae 会话状态刷回来需要时间），期间发消息可能仍然失败。

## 命令行参数

| 参数 | 默认 | 说明 |
|---|---|---|
| `-dry-run` | false | 只检测和记录，不执行 kill |
| `-once` | false | 扫描一次后退出（排查用） |
| `-cooldown` | 90s | 两次触发之间的最短间隔，防连杀 |
| `-countdown` | 60s | 触发后倒计时提示的时长 |
| `-no-sound` | false | 触发时不播放提示音 |
| `-install` | | 安装 LaunchAgent（登录自启） |
| `-uninstall` | | 卸载 LaunchAgent |

## 工作方式

```
Trae CN 日志 ~/Library/Application Support/Trae CN/logs/<最新>/window1/renderer*.log
        │  每 2 秒增量读取（从文件尾开始，不处理历史）
        ▼
检测 "errorCode":4054 + "Handling error event"
        │
        ▼
pkill -f "process-type=ai-server"   ← 只杀 ai-server 子进程
        │
        ▼
Trae 主进程重新拉起 ai-server → 重建 WebSocket
        │
        ▼
菜单栏倒计时 60s → 提示可以发消息
```

源码只有两个文件：

- `main.go` —— Go 菜单栏程序 + 日志监控 + LaunchAgent 安装
- `countdown.swift` —— 右上角倒计时浮窗（NSStatusBar 级别的小面板）

日志文件：`~/Library/Logs/trae4054watch.log`

## 已知限制

- 只针对 **Trae CN macOS 版**：日志路径 `~/Library/Application Support/Trae CN/logs`、进程标识 `process-type=ai-server` 都是该版本特有的
- 触发后恢复需要 30–60 秒，不是瞬间生效
- 如果主进程没有自动拉起 ai-server，日志会提示，需要手动重启 Trae
- 这是针对 Trae 自身 bug 的绕行方案，Trae 官方修复后就不再需要

## License

MIT
