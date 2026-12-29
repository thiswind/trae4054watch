#!/usr/bin/env bash
# trae4054watch 一键安装（macOS arm64）
set -euo pipefail
cd "$(dirname "$0")"

mkdir -p ~/.local/bin
cp trae4054watch trae4054-countdown ~/.local/bin/
chmod +x ~/.local/bin/trae4054watch ~/.local/bin/trae4054-countdown

# 去掉下载隔离标记，并做 ad-hoc 签名
xattr -dr com.apple.quarantine ~/.local/bin/trae4054watch ~/.local/bin/trae4054-countdown 2>/dev/null || true
codesign --force --sign - ~/.local/bin/trae4054watch ~/.local/bin/trae4054-countdown >/dev/null 2>&1 || true

# 安装 LaunchAgent（登录后自动启动）
~/.local/bin/trae4054watch -install

echo "安装完成。菜单栏会出现 T4054 状态项，点开即可看到菜单。"
