# Voicemore macOS DMG 打包指南

> 最近一次验证: 2026-04-20, macOS 26.0, Go 1.25.0, arm64

## 前置条件

### 1. 开发环境

- macOS 11.0+
- Go 1.25+
- Node.js (npm)
- Xcode Command Line Tools：`xcode-select --install`

### 2. 签名与公证（发布版必须）

需要 Apple Developer ID 证书和公证凭据。

#### 安装 Developer ID 证书

1. 登录 [Apple Developer](https://developer.apple.com) → Certificates
2. 创建 **Developer ID Application** 类型证书
3. 下载 `.cer` 文件，双击导入钥匙串（Keychain）
4. 验证证书已安装：
   ```bash
   security find-identity -v -p codesigning
   # 应看到: "Developer ID Application: Ningbo Zhuozhi Innovation Network Technology Co., Ltd. (3HY4G7M2AL)"
   ```

#### 存储公证凭据（一次性操作）

```bash
xcrun notarytool store-credentials "voicemore" \
  --apple-id "your@apple.id" \
  --team-id "3HY4G7M2AL" \
  --password "app-specific-password"
```

> `app-specific-password` 在 [appleid.apple.com](https://appleid.apple.com) → 安全 → App 专用密码 中生成。

### 3. 依赖库

项目依赖 sherpa-onnx 的 macOS 动态库，首次构建时 Go modules 会自动下载：

```bash
go mod download
```

验证 dylib 路径存在：

```bash
ls "$(go env GOMODCACHE)/github.com/k2-fsa/sherpa-onnx-go-macos@v1.12.24/lib/"
# 应看到: aarch64-apple-darwin/  x86_64-apple-darwin/
```

### 4. 模型文件

离线分发需要 SenseVoice 模型文件：

| 文件 | 大小 | 位置 |
|------|------|------|
| `model.int8.onnx` | 228MB | `bin/models/sensevoice/` |
| `tokens.txt` | 308KB | `bin/models/sensevoice/` |

首次 `task run` 时会自动下载到 `bin/models/sensevoice/`。

---

## 打包流程

### 使用脚本一键打包（推荐，需证书）

```bash
cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2

# 构建当前架构（arm64 或 x86_64，自动检测）
./scripts/build-release-macos.sh

# 指定架构
./scripts/build-release-macos.sh arm64
./scripts/build-release-macos.sh x86_64

# 构建双架构
./scripts/build-release-macos.sh all
```

脚本会自动执行以下 10 个步骤：

| 步骤 | 说明 |
|------|------|
| 1. Preflight | 检查证书、dylib、plist 文件是否存在 |
| 2. Clean | 清理旧的构建产物 |
| 3. Frontend | `npm install` + `npm run build` |
| 4. Go binary | 编译 Go 二进制（带 `-ldflags="-s -w"` 优化体积） |
| 5. .app bundle | 组装 Voicemore.app 目录结构 |
| 6. Fix rpaths | 修复动态库加载路径 |
| 7. Code sign | 签名 dylib → 主二进制 → .app（由内而外） |
| 8. Create DMG | 用 `hdiutil` 创建 DMG 镜像 |
| 9. Sign DMG | 签名 DMG 文件 |
| 10. Notarize + Staple | 提交 Apple 公证并装订票据 |

> **注意**: 脚本目前不含模型打包。需要离线分发时，在 Step 5 后手动追加模型复制（见下方手动步骤）。

### 输出位置

```
build/release/
├── arm64/
│   ├── Voicemore.app/
│   └── Voicemore-v1.0.0-arm64.dmg
└── x86_64/
    ├── Voicemore.app/
    └── Voicemore-v1.0.0-x86_64.dmg
```

---

## 手动打包步骤详解

如果需要手动执行或理解每一步：

### Step 1：构建前端

```bash
cd frontend
npm install --prefer-offline
npm run build
cd ..
```

### Step 2：编译 Go 二进制

```bash
# arm64 (Apple Silicon)
CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 \
  go build -buildvcs=false -gcflags=all="-l" -ldflags="-s -w" \
  -o build/release/arm64/Voicemore

# x86_64 (Intel)
CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 \
  go build -buildvcs=false -gcflags=all="-l" -ldflags="-s -w" \
  -o build/release/x86_64/Voicemore
```

参数说明：
- `-gcflags=all="-l"`：禁用内联，便于 stack trace 可读
- `-ldflags="-s -w"`：strip 符号表和 DWARF 信息，减小体积（调试时去掉）

> **注意**: Go 1.25 在 macOS 26 上编译时会出现 ld warning（`was built for newer 'macOS' version`），这是已知问题，不影响编译结果和运行，可安全忽略。

### Step 3：组装 .app Bundle

```bash
ARCH=arm64  # 或 x86_64
BUILD_DIR="build/release/$ARCH"
APP="$BUILD_DIR/Voicemore.app"

mkdir -p "$APP/Contents/MacOS"
mkdir -p "$APP/Contents/Frameworks"
mkdir -p "$APP/Contents/Resources/models/sensevoice"

cp build/darwin/Info.plist       "$APP/Contents/Info.plist"
cp build/darwin/icon.icns        "$APP/Contents/Resources/icon.icns"
cp "$BUILD_DIR/Voicemore"        "$APP/Contents/MacOS/Voicemore"
```

.app 目录结构（含模型）：

```
Voicemore.app/
└── Contents/
    ├── Info.plist
    ├── MacOS/
    │   └── Voicemore                        # Go 可执行文件
    ├── Frameworks/
    │   ├── libsherpa-onnx-c-api.dylib       # sherpa-onnx 库
    │   └── libonnxruntime.1.23.2.dylib      # ONNX Runtime 库
    └── Resources/
        ├── icon.icns                         # 应用图标
        └── models/sensevoice/               # 离线分发时包含
            ├── model.int8.onnx              # ~228MB
            └── tokens.txt                   # ~308KB
```

### Step 4：复制动态库

```bash
GOMODCACHE=$(go env GOMODCACHE)

# arm64
SHERPA_LIB="$GOMODCACHE/github.com/k2-fsa/sherpa-onnx-go-macos@v1.12.24/lib/aarch64-apple-darwin"

# x86_64 则用:
# SHERPA_LIB="$GOMODCACHE/github.com/k2-fsa/sherpa-onnx-go-macos@v1.12.24/lib/x86_64-apple-darwin"

cp "$SHERPA_LIB/libsherpa-onnx-c-api.dylib"   "$APP/Contents/Frameworks/"
cp "$SHERPA_LIB/libonnxruntime.1.23.2.dylib"   "$APP/Contents/Frameworks/"
```

### Step 5：复制模型文件（离线分发）

```bash
cp bin/models/sensevoice/model.int8.onnx  "$APP/Contents/Resources/models/sensevoice/"
cp bin/models/sensevoice/tokens.txt       "$APP/Contents/Resources/models/sensevoice/"
```

> `engine.go` 的 `ModelDir()` 会自动查找 `.app/Contents/Resources/models/sensevoice/`，无需额外配置。

### Step 6：修复 rpath

macOS 通过 rpath 机制查找动态库。需要确保二进制能找到 Frameworks 目录下的 dylib：

```bash
# 给主二进制添加 rpath
install_name_tool -add_rpath @executable_path/../Frameworks \
  "$APP/Contents/MacOS/Voicemore" 2>/dev/null || true

# 设置 dylib 的 install name
install_name_tool -id @rpath/libsherpa-onnx-c-api.dylib \
  "$APP/Contents/Frameworks/libsherpa-onnx-c-api.dylib"

install_name_tool -id @rpath/libonnxruntime.1.23.2.dylib \
  "$APP/Contents/Frameworks/libonnxruntime.1.23.2.dylib"

# 修复 libsherpa 对 libonnxruntime 的依赖引用
install_name_tool -change \
  @rpath/libonnxruntime.1.23.2.dylib \
  @rpath/libonnxruntime.1.23.2.dylib \
  "$APP/Contents/Frameworks/libsherpa-onnx-c-api.dylib" 2>/dev/null || true
```

验证：

```bash
otool -L "$APP/Contents/MacOS/Voicemore"
otool -l "$APP/Contents/MacOS/Voicemore" | grep -A2 LC_RPATH
```

### Step 7：代码签名

**Ad-hoc 签名**（无证书，本地测试或内部分发）：

```bash
codesign --force --sign - "$APP/Contents/Frameworks/libonnxruntime.1.23.2.dylib"
codesign --force --sign - "$APP/Contents/Frameworks/libsherpa-onnx-c-api.dylib"
codesign --force --sign - "$APP/Contents/MacOS/Voicemore"
codesign --force --sign - "$APP"
```

**Developer ID 签名**（正式发布）：

签名必须**由内而外**（先签 dylib，再签二进制，最后签 .app）：

```bash
IDENTITY="Developer ID Application: Ningbo Zhuozhi Innovation Network Technology Co., Ltd. (3HY4G7M2AL)"
ENTITLEMENTS="build/darwin/entitlements.plist"

# 1. 签名 dylib
codesign --force --options runtime \
  --entitlements "$ENTITLEMENTS" --sign "$IDENTITY" \
  "$APP/Contents/Frameworks/libonnxruntime.1.23.2.dylib"

codesign --force --options runtime \
  --entitlements "$ENTITLEMENTS" --sign "$IDENTITY" \
  "$APP/Contents/Frameworks/libsherpa-onnx-c-api.dylib"

# 2. 签名主二进制
codesign --force --options runtime \
  --entitlements "$ENTITLEMENTS" --sign "$IDENTITY" \
  "$APP/Contents/MacOS/Voicemore"

# 3. 签名整个 .app
codesign --force --options runtime \
  --entitlements "$ENTITLEMENTS" --sign "$IDENTITY" \
  "$APP"

# 4. 验证
codesign -vvv --deep --strict "$APP"
```

Entitlements 说明（`build/darwin/entitlements.plist`）：

| 权限 | 用途 |
|------|------|
| `com.apple.security.cs.allow-unsigned-executable-memory` | Go runtime 需要 |
| `com.apple.security.cs.disable-library-validation` | 加载非 Apple 签名的 dylib |
| `com.apple.security.device.audio-input` | 麦克风权限（语音输入） |

### Step 8：创建 DMG

```bash
DMG_NAME="Voicemore-v1.0.0-arm64.dmg"
DMG_PATH="$BUILD_DIR/$DMG_NAME"
DMG_TEMP="$BUILD_DIR/dmg-staging"

# 创建临时目录，放入 .app 和 Applications 快捷方式
mkdir -p "$DMG_TEMP"
cp -R "$APP" "$DMG_TEMP/"
ln -s /Applications "$DMG_TEMP/Applications"

# 生成 DMG
hdiutil create -volname "Voicemore" \
  -srcfolder "$DMG_TEMP" \
  -ov -format UDZO \
  "$DMG_PATH"

rm -rf "$DMG_TEMP"

# 签名 DMG（Developer ID）
codesign --force --sign "$IDENTITY" "$DMG_PATH"
```

### Step 9：公证（Notarization）

Apple 公证是让用户不受 Gatekeeper 警告的必要步骤：

```bash
# 提交公证（通常需要 2-5 分钟）
xcrun notarytool submit "$DMG_PATH" \
  --keychain-profile "voicemore" \
  --wait

# 装订公证票据到 DMG
xcrun stapler staple "$DMG_PATH"

# 验证
xcrun stapler validate "$DMG_PATH"
```

---

## 验证打包结果

```bash
APP="build/release/arm64/Voicemore.app"
DMG="build/release/arm64/Voicemore-v1.0.0-arm64.dmg"

# 1. 签名验证
codesign -vvv --deep --strict "$APP"

# 2. Gatekeeper 验证（需 Developer ID 签名）
spctl -a -vvv "$APP"

# 3. 动态库链接检查
otool -L "$APP/Contents/MacOS/Voicemore"

# 4. 模型文件检查
ls -lh "$APP/Contents/Resources/models/sensevoice/"

# 5. 公证验证
xcrun stapler validate "$DMG"

# 6. 挂载 DMG 测试
hdiutil attach "$DMG"
open /Volumes/Voicemore/Voicemore.app
```

---

## 产出尺寸参考

| 产出 | 不含模型 | 含模型 |
|------|---------|--------|
| Voicemore.app (arm64) | ~50MB | ~280MB |
| DMG (arm64, UDZO 压缩) | ~18MB | ~177MB |
| DMG (x86_64, UDZO 压缩) | ~21MB | ~180MB |

---

## 常见问题

### Q: `security find-identity` 找不到证书

确保证书已导入钥匙串，且未过期：

```bash
security find-identity -v -p codesigning
```

### Q: 公证失败

查看详细日志：

```bash
xcrun notarytool log <submission-id> --keychain-profile "voicemore"
```

常见原因：
- dylib 没有单独签名（必须由内而外签名）
- 缺少 `--options runtime`（Hardened Runtime）
- entitlements 配置不正确

### Q: 用户打开 DMG 后提示「已损坏」

```bash
# 通常是公证没完成或没 staple
xcrun stapler staple "$DMG"

# 用户侧临时解决：
xattr -cr /Applications/Voicemore.app
```

### Q: dylib 加载失败（dyld: Library not loaded）

```bash
# 检查 rpath
otool -l "$APP/Contents/MacOS/Voicemore" | grep -A2 LC_RPATH

# 检查 dylib install name
otool -D "$APP/Contents/Frameworks/libsherpa-onnx-c-api.dylib"

# 运行时诊断
DYLD_PRINT_LIBRARIES=1 "$APP/Contents/MacOS/Voicemore"
```

### Q: 模型加载失败

```bash
# 检查 bundle 内模型
ls -la "$APP/Contents/Resources/models/sensevoice/"

# 检查 Application Support
ls -la ~/Library/Application\ Support/Voicemore/models/sensevoice/
```

模型查找顺序：`DataDir()/models/sensevoice/` → `.app/Contents/Resources/models/sensevoice/`

### Q: 如何更新版本号

修改 `build/darwin/Info.plist` 中的两个字段：

```xml
<key>CFBundleShortVersionString</key>
<string>1.0.0</string>       <!-- 用户可见版本号 -->
<key>CFBundleVersion</key>
<string>1.0.0</string>       <!-- 内部构建号 -->
```

脚本会自动从 Info.plist 读取版本号生成 DMG 文件名。
