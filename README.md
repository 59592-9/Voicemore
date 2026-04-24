# Voicemore

macOS 本地语音转文字工具，完全离线运行（默认 **fn** 按住说话、**fn + 空格** 免提、**Esc** 取消；热键可在设置中修改）。

## 快捷键（macOS 默认）

- **按住 fn**：按住期间录音，松开后识别并粘贴到当前光标处。
- **fn + 空格**：进入免提模式（持续聆听）；再次 **按一下 fn** 结束并粘贴。
- **Esc**：取消当前一次识别。

可在设置中修改主快捷键（非 fn 键时，仍使用 **主键 + 空格** 进入免提）。

## 权限

- 麦克风
- 辅助功能（用于全局热键）

## 构建

需安装 Go、Node.js、Wails v3 CLI。开发：

```bash
task dev
```

生产构建见 `scripts/build-release-macos.sh`（签名与公证变量请按自己的 Apple 开发者账号填写）。发布前在 `frontend` 目录执行 `npm run build` 生成 `frontend/dist`，否则 `go build` 会因 `embed` 失败。

## 打包分发 macOS DMG（含离线模型）

以下步骤将应用 + 模型 + 动态库一起打进 DMG，对方打开后**无需联网**即可使用。

### 前置条件

- Go、Node.js、Wails v3 CLI（`wails3`）、`task`
- 本机 Go module 缓存中已有 `sherpa-onnx-go-macos@v1.12.24`（首次 `go mod download` 会自动拉取）
- 模型文件已存在于 `bin/models/sensevoice/`（`model.int8.onnx` + `tokens.txt`）

### 方式一：一键脚本（推荐，含签名与公证）

适用于拥有 Apple Developer ID 证书的场景。

```bash
cd voicemore
./scripts/build-release-macos.sh          # 当前架构
./scripts/build-release-macos.sh arm64    # 仅 Apple Silicon
./scripts/build-release-macos.sh x86_64   # 仅 Intel
./scripts/build-release-macos.sh all      # 两个架构各打一个
```

产物位于 `build/release/<arch>/Voicemore-v<版本>-<arch>.dmg`。

> 首次使用需配置签名凭据，详见脚本顶部注释。

### 方式二：手动打包（无需开发者证书）

适用于内部分享 / 快速测试。

```bash
cd voicemore

# 1. 构建前端
cd frontend && npm install && npm run build && cd ..

# 2. 编译 Go（Apple Silicon arm64；Intel 改 GOARCH=amd64）
CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 \
  go build -buildvcs=false -gcflags=all="-l" -ldflags="-s -w" \
  -o build/dmg-out/arm64/Voicemore

# 3. 组装 .app bundle
APP=build/dmg-out/arm64/Voicemore.app
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Frameworks" "$APP/Contents/Resources/models/sensevoice"

cp build/darwin/Info.plist              "$APP/Contents/Info.plist"
cp build/dmg-out/arm64/Voicemore       "$APP/Contents/MacOS/Voicemore"
cp build/darwin/icon.icns              "$APP/Contents/Resources/icon.icns" 2>/dev/null || true

# 4. 拷贝动态库
SHERPA_LIB="$(go env GOMODCACHE)/github.com/k2-fsa/sherpa-onnx-go-macos@v1.12.24/lib/aarch64-apple-darwin"
cp "$SHERPA_LIB/libsherpa-onnx-c-api.dylib" "$APP/Contents/Frameworks/"
cp "$SHERPA_LIB/libonnxruntime.1.23.2.dylib" "$APP/Contents/Frameworks/"

# 5. 内置模型（离线使用）
cp bin/models/sensevoice/model.int8.onnx "$APP/Contents/Resources/models/sensevoice/"
cp bin/models/sensevoice/tokens.txt      "$APP/Contents/Resources/models/sensevoice/"

# 6. 修复 rpath
install_name_tool -add_rpath @executable_path/../Frameworks "$APP/Contents/MacOS/Voicemore" 2>/dev/null || true
install_name_tool -id @rpath/libsherpa-onnx-c-api.dylib "$APP/Contents/Frameworks/libsherpa-onnx-c-api.dylib"
install_name_tool -id @rpath/libonnxruntime.1.23.2.dylib "$APP/Contents/Frameworks/libonnxruntime.1.23.2.dylib"

# 7. Ad-hoc 签名
codesign --force --deep --sign - "$APP"

# 8. 生成 DMG
mkdir -p build/dmg-out/arm64/staging
cp -R "$APP" build/dmg-out/arm64/staging/
ln -sf /Applications build/dmg-out/arm64/staging/Applications
hdiutil create -volname Voicemore -srcfolder build/dmg-out/arm64/staging \
  -ov -format UDZO build/dmg-out/arm64/Voicemore-v1.0.0-arm64.dmg
rm -rf build/dmg-out/arm64/staging
```

产物：`build/dmg-out/arm64/Voicemore-v1.0.0-arm64.dmg`（约 176MB）。

### App bundle 结构

```
Voicemore.app/Contents/
├── Info.plist
├── MacOS/Voicemore          # 主程序（~12MB）
├── Frameworks/              # onnxruntime + sherpa 动态库（~38MB）
│   ├── libonnxruntime.1.23.2.dylib
│   └── libsherpa-onnx-c-api.dylib
└── Resources/               # 图标 + 离线模型（~229MB）
    ├── icon.icns
    └── models/sensevoice/
        ├── model.int8.onnx
        └── tokens.txt
```

### 对方安装步骤

1. 双击 DMG → 将 app 拖入「应用程序」文件夹
2. 首次打开（无开发者签名时）：**右键 → 打开 → 仍要打开**，或在「系统设置 → 隐私与安全性」中点击「仍要打开」
3. 授予 **麦克风** 和 **辅助功能** 权限
4. 完成，无需联网，直接可用

> **注意：** 当前打包仅支持 Apple Silicon（arm64）。若对方使用 Intel Mac，需将上述步骤中 `GOARCH` 改为 `amd64`，`aarch64-apple-darwin` 改为 `x86_64-apple-darwin`。

## 手动验证清单

1. 按住主热键约 0.3s 后应开始录音，松开后识别并粘贴。
2. 主热键与空格同时按下（上升沿）应进入免提；再按一下主热键结束；长时间静音约 3s 可自动结束。
3. `Esc` 应取消识别且不粘贴。
4. 未授予辅助功能时全局热键应不可用。
5. 按住主热键时再按其它键应取消本次录音。
