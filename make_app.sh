#!/usr/bin/env bash
# 构建 Trae4054Watch.app（macOS arm64）
# 用法：bash make_app.sh            # 生成 ./Trae4054Watch.app
#       bash make_app.sh /Applications   # 直接装到指定目录
set -euo pipefail
cd "$(dirname "$0")"

APP=Trae4054Watch.app
VERSION=0.2.0

# 1. 图标
if [ -f gen_icon.py ]; then
  python3 gen_icon.py >/dev/null
fi
if [ -f icon.png ]; then
  rm -rf AppIcon.iconset
  mkdir -p AppIcon.iconset
  for sz in 16 32 128 256 512; do
    sips -z $sz $sz icon.png --out AppIcon.iconset/icon_${sz}x${sz}.png >/dev/null 2>&1
    sips -z $((sz*2)) $((sz*2)) icon.png --out AppIcon.iconset/icon_${sz}x${sz}@2x.png >/dev/null 2>&1
  done
  iconutil -c icns AppIcon.iconset -o AppIcon.icns >/dev/null 2>&1 || true
  rm -rf AppIcon.iconset
fi

# 2. 编译
rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
go build -o "$APP/Contents/MacOS/trae4054watch" .
swiftc -O countdown.swift -o "$APP/Contents/MacOS/trae4054-countdown"

if [ -f AppIcon.icns ]; then
  cp AppIcon.icns "$APP/Contents/Resources/AppIcon.icns"
fi

# 3. Info.plist（LSUIElement=true：只驻留菜单栏，不占 Dock）
cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key><string>Trae4054Watch</string>
  <key>CFBundleDisplayName</key><string>Trae 4054 Watch</string>
  <key>CFBundleIdentifier</key><string>com.thiswind.trae4054watch</string>
  <key>CFBundleVersion</key><string>$VERSION</string>
  <key>CFBundleShortVersionString</key><string>$VERSION</string>
  <key>CFBundleExecutable</key><string>trae4054watch</string>
  <key>CFBundleIconFile</key><string>AppIcon</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>LSMinimumSystemVersion</key><string>11.0</string>
  <key>LSUIElement</key><true/>
  <key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
PLIST

# 4. ad-hoc 签名
codesign --force --deep --sign - "$APP" >/dev/null 2>&1 || true

if [ $# -ge 1 ]; then
  DEST="$1"
  rm -rf "$DEST/$APP"
  cp -R "$APP" "$DEST/"
  echo "已安装到 $DEST/$APP"
else
  echo "已生成 $(pwd)/$APP"
fi
