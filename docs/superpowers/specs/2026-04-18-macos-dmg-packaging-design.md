# Voicemore v2 macOS DMG 打包设计

## 目标

将 voicemore_v2 打包成包含离线模型的 macOS DMG 安装包，使用 ad-hoc 签名，适合内部分享和测试。每次打包重新构建前后端。

## 架构

产出为标准 macOS .app bundle，打入 UDZO 压缩 DMG：

```
Voicemore.app/Contents/
├── Info.plist
├── MacOS/Voicemore              # Go 主程序 (~12MB)
├── Frameworks/                  # 动态库 (~38MB)
│   ├── libonnxruntime.1.23.2.dylib
│   └── libsherpa-onnx-c-api.dylib
└── Resources/
    ├── icon.icns
    └── models/sensevoice/       # 离线模型 (~229MB)
        ├── model.int8.onnx
        └── tokens.txt
```

DMG 还包含 `/Applications` 符号链接，方便用户拖拽安装。

## 约束

- 目标架构：arm64 (Apple Silicon)
- 签名方式：ad-hoc（`codesign --force --deep --sign -`），无需 Apple Developer ID
- 每次打包必须重新构建前端（npm install + npm run build）和后端（go build）

## 前置条件

- Go 1.25+、Node.js、wails3 CLI、task CLI
- Go 模块缓存中有 `sherpa-onnx-go-macos@v1.12.24`（`go mod download` 会自动拉取）
- 模型文件存在于 `bin/models/sensevoice/`（`model.int8.onnx` + `tokens.txt`）

## 需要解决的问题

### 1. `build/darwin/` 目录缺失

v2 项目的 `build/darwin/` 目录为空，缺少以下文件：

| 文件 | 来源 | 用途 |
|------|------|------|
| `Info.plist` | 从 v1 项目复制并按需更新 | 应用元信息（bundle ID、权限描述等） |
| `entitlements.plist` | 从 v1 项目复制 | 运行时权限（麦克风、未签名内存） |
| `icon.icns` | 从 v1 项目复制 | 应用图标 |

v1 路径：`/Users/myd930/WorkSpace/typeless_yjh/voicemore/build/darwin/`

### 2. 动态库依赖

从 Go 模块缓存复制 arm64 架构的 dylib：
- 源路径：`$(go env GOMODCACHE)/github.com/k2-fsa/sherpa-onnx-go-macos@v1.12.24/lib/aarch64-apple-darwin/`
- `libsherpa-onnx-c-api.dylib`
- `libonnxruntime.1.23.2.dylib`

### 3. rpath 修复

使用 `install_name_tool` 修复动态库加载路径：
- 主程序添加 rpath：`@executable_path/../Frameworks`
- 两个 dylib 的 install name 改为 `@rpath/` 前缀

## 完整打包流程

1. 复制 `build/darwin/` 配置文件（Info.plist、entitlements.plist、icon.icns）
2. 构建前端：`cd frontend && npm install && npm run build`
3. 编译 Go 后端：`CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 go build ...`
4. 组装 .app bundle：创建目录结构，复制二进制、动态库、模型、图标
5. 修复 rpath：`install_name_tool` 设置正确的动态库加载路径
6. Ad-hoc 签名：`codesign --force --deep --sign -`
7. 生成 DMG：`hdiutil create -volname Voicemore -srcfolder staging -ov -format UDZO`

## 产物

- `build/dmg-out/arm64/Voicemore-v1.0.0-arm64.dmg`（约 176MB）

## 安装步骤（接收方）

1. 双击 DMG → 拖入「应用程序」
2. 首次打开：右键 → 打开 → 仍要打开
3. 授予麦克风和辅助功能权限
4. 无需联网，直接可用
