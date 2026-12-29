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

# 如果包里带了 Trae4054Watch.app，拷到 /Applications，方便从启动台 / Spotlight 打开
if [ -d Trae4054Watch.app ]; then
  rm -rf /Applications/Trae4054Watch.app 2>/dev/null || true
  if cp -R Trae4054Watch.app /Applications/ 2>/dev/null; then
    xattr -dr com.apple.quarantine /Applications/Trae4054Watch.app 2>/dev/null || true
    codesign --force --deep --sign - /Applications/Trae4054Watch.app >/dev/null 2>&1 || true
    echo "已安装 /Applications/Trae4054Watch.app（可从启动台 / Spotlight 打开）"
  fi
fi

echo "安装完成。菜单栏会出现 T4054 状态项，点开即可看到菜单。"
