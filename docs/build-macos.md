# Voicemore v2 macOS 打包指南

> 最近一次验证: 2026-04-20, macOS 26.0, Go 1.25.0, arm64

## 前置条件

1. **Go 1.25+** — 且 `go env GOMODCACHE` 下有 `sherpa-onnx-go-macos@v1.12.24`
2. **Node.js / npm** — 用于构建前端（Vite + Svelte 5）
3. **Xcode Command Line Tools** — 提供 `codesign`、`hdiutil`、`install_name_tool`、`iconutil`
4. **go-task**（可选，仅日常开发用）— 安装: `brew install go-task`

### 正式发布额外需要

- Developer ID 证书已导入钥匙串
- 公证凭据已存储: `xcrun notarytool store-credentials "voicemore" --apple-id "your@apple.id" --team-id "3HY4G7M2AL" --password "app-specific-password"`

---

## 日常开发构建

代码变更后（Go 或前端），执行：

```bash
cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2
task build
```

这会依次完成：
1. `go mod tidy`
2. `npm install` + `npm run build`（前端编译）
3. `go build`（Go 编译）
4. 生成 `icon.icns`
5. 组装 `bin/Voicemore.app/` 包（含 Info.plist、icon.icns、二进制）

本地运行：

```bash
task run
```

---

## 离线 DMG 打包（含模型，可分发）

将 SenseVoice 模型打入 `.app/Contents/Resources/` 内，同事拿到 DMG 即可离线使用，无需下载模型。

> **原理**: `internal/engine/engine.go` 的 `ModelDir()` 会依次检查 `DataDir()/models/sensevoice` → `.app/Contents/Resources/models/sensevoice`，bundle 内有模型即直接加载。

### 一键脚本

```bash
cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2

# 构建前端
cd frontend && npm install --prefer-offline && npm run build && cd ..

# 编译 Go 二进制（arm64）
CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 \
  go build -buildvcs=false -gcflags=all="-l" -ldflags="-s -w" \
  -o build/release/arm64/Voicemore

# 组装 .app bundle（含模型）
APP=build/release/arm64/Voicemore.app
rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Frameworks" "$APP/Contents/Resources/models/sensevoice"
cp build/darwin/Info.plist          "$APP/Contents/Info.plist"
cp build/release/arm64/Voicemore   "$APP/Contents/MacOS/Voicemore"
cp build/darwin/icon.icns           "$APP/Contents/Resources/icon.icns" 2>/dev/null || echo "WARN: icon.icns not found"

# 复制动态库
SHERPA_LIB="$(go env GOMODCACHE)/github.com/k2-fsa/sherpa-onnx-go-macos@v1.12.24/lib/aarch64-apple-darwin"
cp "$SHERPA_LIB/libsherpa-onnx-c-api.dylib"  "$APP/Contents/Frameworks/"
cp "$SHERPA_LIB/libonnxruntime.1.23.2.dylib"  "$APP/Contents/Frameworks/"

# 复制模型文件
cp bin/models/sensevoice/model.int8.onnx  "$APP/Contents/Resources/models/sensevoice/"
cp bin/models/sensevoice/tokens.txt       "$APP/Contents/Resources/models/sensevoice/"

# 修复 rpath
install_name_tool -add_rpath @executable_path/../Frameworks "$APP/Contents/MacOS/Voicemore" 2>/dev/null || true
install_name_tool -id @rpath/libsherpa-onnx-c-api.dylib "$APP/Contents/Frameworks/libsherpa-onnx-c-api.dylib"
install_name_tool -id @rpath/libonnxruntime.1.23.2.dylib "$APP/Contents/Frameworks/libonnxruntime.1.23.2.dylib"

# Ad-hoc 签名（由内而外）
codesign --force --sign - "$APP/Contents/Frameworks/libonnxruntime.1.23.2.dylib"
codesign --force --sign - "$APP/Contents/Frameworks/libsherpa-onnx-c-api.dylib"
codesign --force --sign - "$APP/Contents/MacOS/Voicemore"
codesign --force --sign - "$APP"

# 创建 DMG
VERSION=$(defaults read "$PWD/build/darwin/Info.plist" CFBundleShortVersionString 2>/dev/null || echo "1.0.0")
DMG_DIR=build/release/arm64
DMG_TEMP="$DMG_DIR/dmg-staging"
rm -rf "$DMG_TEMP"
mkdir -p "$DMG_TEMP"
cp -R "$APP" "$DMG_TEMP/"
ln -s /Applications "$DMG_TEMP/Applications"
hdiutil create -volname "Voicemore" -srcfolder "$DMG_TEMP" -ov -format UDZO "$DMG_DIR/Voicemore-v${VERSION}-arm64.dmg"
rm -rf "$DMG_TEMP"
```

产出: `build/release/arm64/Voicemore-v1.0.0-arm64.dmg`（约 177MB，含模型）

### x86_64 (Intel) 构建

将上方脚本中的架构相关部分替换：

```bash
# Go 编译
CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 \
  go build -buildvcs=false -gcflags=all="-l" -ldflags="-s -w" \
  -o build/release/x86_64/Voicemore

# dylib 路径用 x86_64-apple-darwin
SHERPA_LIB="$(go env GOMODCACHE)/github.com/k2-fsa/sherpa-onnx-go-macos@v1.12.24/lib/x86_64-apple-darwin"

# APP、DMG 输出目录和文件名
APP=build/release/x86_64/Voicemore.app
DMG_DIR=build/release/x86_64
# DMG 文件名: Voicemore-v1.0.0-x86_64.dmg
```

> **注意**: Go 编译时会出现 ld warning（`was built for newer 'macOS' version`），这是 Go 1.25 + macOS 26 的已知 warning，不影响运行。

### 同事安装说明

Ad-hoc 签名的 DMG 在其他 Mac 上会被 Gatekeeper 拦截，需执行一次：

```bash
xattr -cr /Applications/Voicemore.app
```

或: 右键点击 Voicemore.app → 打开 → 确认。

---

## 正式签名 DMG 打包（发布用）

确保 Developer ID 证书已导入钥匙串后，执行一键脚本：

```bash
cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2

# 单架构
./scripts/build-release-macos.sh arm64     # Apple Silicon
./scripts/build-release-macos.sh x86_64    # Intel

# 双架构
./scripts/build-release-macos.sh all
```

> **注意**: 正式脚本目前不含模型打包步骤。如需含模型发布，需手动在 Step 4（组装 .app）后追加模型复制，或修改 `scripts/build-release-macos.sh` 加入模型复制步骤。

脚本自动完成 10 个步骤：

| 步骤 | 说明 |
|------|------|
| 1. Preflight | 检查证书、dylib、plist 文件是否存在 |
| 2. Clean | 清理旧构建 |
| 3. Frontend | `npm install --prefer-offline` + `npm run build` |
| 4. Go binary | 编译 Go 二进制（CGO_ENABLED=1，`-ldflags="-s -w"` 优化体积） |
| 5. .app bundle | 组装目录结构（Info.plist + icon.icns + 二进制 + dylib） |
| 6. Fix rpaths | `install_name_tool` 修复动态库加载路径 |
| 7. Code sign | 签名（由内到外: dylib → 二进制 → .app） |
| 8. Create DMG | `hdiutil` 创建 UDZO 压缩 DMG |
| 9. Sign DMG | 签名 DMG 文件 |
| 10. Notarize | 提交 Apple 公证 + staple 票据 |

产出: `build/release/<arch>/Voicemore-v<VERSION>-<arch>.dmg`

---

## 产出目录结构

```
build/release/
├── arm64/
│   ├── Voicemore             # Go 二进制（中间产物）
│   ├── Voicemore.app/        # 完整 .app bundle
│   │   └── Contents/
│   │       ├── Info.plist
│   │       ├── MacOS/Voicemore
│   │       ├── Frameworks/
│   │       │   ├── libsherpa-onnx-c-api.dylib
│   │       │   └── libonnxruntime.1.23.2.dylib
│   │       └── Resources/
│   │           ├── icon.icns
│   │           └── models/sensevoice/      # 离线分发时包含
│   │               ├── model.int8.onnx     # ~228MB
│   │               └── tokens.txt          # ~308KB
│   └── Voicemore-v1.0.0-arm64.dmg
└── x86_64/
    └── ...（同上）
```

---

## 模型文件说明

| 文件 | 大小 | 用途 |
|------|------|------|
| `model.int8.onnx` | 228MB | SenseVoice 语音识别模型（INT8 量化） |
| `tokens.txt` | 308KB | 词表文件 |

开发环境下模型位于 `bin/models/sensevoice/`，首次运行时自动下载。

模型查找顺序（`engine.go` → `ModelDir()`）：
1. `DataDir()/models/sensevoice/` — 开发模式（`bin/` 旁）或 `~/Library/Application Support/Voicemore/`
2. `.app/Contents/Resources/models/sensevoice/` — bundle 内嵌模型（离线分发用）

---

## 关键配置文件

| 文件 | 作用 |
|------|------|
| `build/darwin/Info.plist` | 应用元信息（版本号、Bundle ID、LSUIElement 等） |
| `build/darwin/entitlements.plist` | 签名权限（麦克风、unsigned memory、禁用库验证） |
| `build/darwin/icon.icns` | 应用图标（由 `scripts/generate-macos-icns.sh` 从 `build/app_icon.png` 生成） |
| `build/darwin/tray_icon.png` | 菜单栏托盘图标（嵌入 Go 二进制） |
| `build/config.yml` | Wails v3 开发模式配置 |
| `build/darwin/Taskfile.yml` | macOS 构建任务定义 |
| `scripts/build-release-macos.sh` | 正式发布打包脚本（签名 + 公证） |
| `scripts/generate-macos-icns.sh` | PNG → ICNS 图标生成 |

---

## 版本号更新

发布新版本前，修改 `build/darwin/Info.plist` 中的两个字段：

```xml
<key>CFBundleShortVersionString</key>
<string>1.0.0</string>       <!-- 用户可见版本号，影响 DMG 文件名 -->
<key>CFBundleVersion</key>
<string>1.0.0</string>       <!-- 内部构建号 -->
```

脚本会自动从 Info.plist 读取版本号生成 DMG 文件名。

---

## 图标更新

替换应用图标时：

```bash
# 1. 替换源 PNG（建议 1024x1024 或至少 512x512）
cp new_icon.png build/app_icon.png

# 2. 重新生成 ICNS
bash scripts/generate-macos-icns.sh

# 3. 重新打包
task build
```

---

## 常见问题

**Q: `task build` 报错找不到 Taskfile？**
A: 确认 `build/Taskfile.yml`、`build/darwin/Taskfile.yml` 存在。这些文件在 `.gitignore` 中被忽略，克隆仓库后需手动创建。

**Q: Go 编译出现大量 ld warning？**
A: `was built for newer 'macOS' version (26.0) than being linked (11.0)` 是 Go 1.25 在 macOS 26 上的已知 warning，不影响编译结果和运行，可安全忽略。

**Q: DMG 打开后图标是通用图标？**
A: 确认 `build/darwin/icon.icns` 存在且已正确拷贝到 `.app/Contents/Resources/icon.icns`。

**Q: 签名证书找不到？**
A: 运行 `security find-identity -v -p codesigning` 检查可用证书。无证书时用上方的离线 DMG 打包流程（ad-hoc 签名）。

**Q: 打开 app 被 macOS 阻止？**
A: 未签名的 app: 右键点击 → 打开 → 确认。或执行 `xattr -cr /Applications/Voicemore.app`。正式发布需通过公证。

**Q: dylib 加载失败（dyld: Library not loaded）？**
A: 检查 rpath 是否正确设置：
```bash
otool -l Voicemore.app/Contents/MacOS/Voicemore | grep -A2 LC_RPATH
otool -D Voicemore.app/Contents/Frameworks/libsherpa-onnx-c-api.dylib
```

**Q: 模型加载失败？**
A: 检查模型文件是否在预期路径：
```bash
# bundle 内
ls -la Voicemore.app/Contents/Resources/models/sensevoice/

# 或 Application Support
ls -la ~/Library/Application\ Support/Voicemore/models/sensevoice/
```
