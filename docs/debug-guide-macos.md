# Voicemore macOS 调试指南

## 一、构建可调试版本

release 脚本用了 `-ldflags="-s -w"` 会 strip 调试符号。调试时需要构建带符号的版本：

```bash
cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2

# 1. 构建前端
cd frontend && npm install && npm run build && cd ..

# 2. 构建 Go 二进制（保留调试符号，注意没有 -s -w）
CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 \
  go build -buildvcs=false -gcflags="all=-N -l" \
  -o build/debug/Voicemore

# 3. 组装 .app bundle
mkdir -p build/debug/Voicemore.app/Contents/{MacOS,Frameworks,Resources}
cp build/darwin/Info.plist build/debug/Voicemore.app/Contents/Info.plist
cp build/darwin/icon.icns build/debug/Voicemore.app/Contents/Resources/icon.icns
cp build/debug/Voicemore build/debug/Voicemore.app/Contents/MacOS/Voicemore

# 4. 复制 dylib
SHERPA_LIB="$(go env GOMODCACHE)/github.com/k2-fsa/sherpa-onnx-go-macos@v1.12.24/lib/aarch64-apple-darwin"
cp "$SHERPA_LIB/libsherpa-onnx-c-api.dylib" build/debug/Voicemore.app/Contents/Frameworks/
cp "$SHERPA_LIB/libonnxruntime.1.23.2.dylib" build/debug/Voicemore.app/Contents/Frameworks/

# 5. 修复 rpath
install_name_tool -add_rpath @executable_path/../Frameworks \
  build/debug/Voicemore.app/Contents/MacOS/Voicemore 2>/dev/null || true
install_name_tool -id @rpath/libsherpa-onnx-c-api.dylib \
  build/debug/Voicemore.app/Contents/Frameworks/libsherpa-onnx-c-api.dylib
install_name_tool -id @rpath/libonnxruntime.1.23.2.dylib \
  build/debug/Voicemore.app/Contents/Frameworks/libonnxruntime.1.23.2.dylib

# 6. Ad-hoc 签名（本地调试不需要 Developer ID）
codesign --force --deep --sign - build/debug/Voicemore.app
```

如果要测试 DMG：

```bash
hdiutil create -volname Voicemore \
  -srcfolder build/debug/Voicemore.app \
  -ov -format UDZO \
  build/debug/Voicemore-debug.dmg
```

---

## 二、调试 Go 后端 / 崩溃问题

### 方法 1：终端运行看日志（最简单）

```bash
# 直接运行，stdout/stderr 全部输出到终端
build/debug/Voicemore.app/Contents/MacOS/Voicemore

# 如果是从 DMG 挂载的
hdiutil attach build/debug/Voicemore-debug.dmg
/Volumes/Voicemore/Voicemore.app/Contents/MacOS/Voicemore
```

所有 `fmt.Println`、`log.Println`、panic 堆栈都会显示在终端。

### 方法 2：用 dlv（Delve）调试器

```bash
# 安装 delve
go install github.com/go-delve/delve/cmd/dlv@latest

# 方式 A：直接调试二进制
dlv exec build/debug/Voicemore.app/Contents/MacOS/Voicemore

# 进入 dlv 交互界面后：
(dlv) break main.main          # 在 main 函数设断点
(dlv) break internal/xxx.go:42 # 在具体文件行号设断点
(dlv) continue                 # 运行到断点
(dlv) next                     # 单步执行（不进入函数）
(dlv) step                     # 单步执行（进入函数）
(dlv) print variableName       # 打印变量值
(dlv) goroutines               # 查看所有 goroutine
(dlv) stack                    # 查看调用栈
(dlv) quit                     # 退出

# 方式 B：附加到已运行的进程
build/debug/Voicemore.app/Contents/MacOS/Voicemore &  # 先启动
dlv attach $(pgrep Voicemore)                          # 附加
```

### 方法 3：VSCode 图形化调试

在项目根目录创建 `.vscode/launch.json`：

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Debug Voicemore",
      "type": "go",
      "request": "launch",
      "mode": "exec",
      "program": "${workspaceFolder}/build/debug/Voicemore.app/Contents/MacOS/Voicemore",
      "cwd": "${workspaceFolder}",
      "env": {
        "DYLD_LIBRARY_PATH": "${workspaceFolder}/build/debug/Voicemore.app/Contents/Frameworks"
      }
    },
    {
      "name": "Attach to Voicemore",
      "type": "go",
      "request": "attach",
      "mode": "local",
      "processId": 0
    }
  ]
}
```

操作步骤：

1. 先按上面步骤构建 debug 版本
2. VSCode 左侧点击「运行和调试」（虫子图标）
3. 选择 **Debug Voicemore**，按 **F5**
4. 在代码里点击行号左侧设断点（红色圆点）
5. 触发对应功能，程序会停在断点处，可以查看变量、调用栈

### 方法 4：查看崩溃报告

```bash
# 查看最近的崩溃报告
ls -lt ~/Library/Logs/DiagnosticReports/ | grep -i voicemore

# 查看崩溃日志内容
cat ~/Library/Logs/DiagnosticReports/Voicemore-*.ips
```

也可以打开 **Console.app**（聚焦搜索 Console）→ 左侧选「崩溃报告」→ 找 Voicemore。

---

## 三、调试前端 UI / 页面问题

### Safari WebInspector

#### 第一步：开启 Safari 开发菜单

1. 打开 **Safari**
2. 菜单栏 → **Safari** → **偏好设置（Settings）**
3. 点击 **高级（Advanced）** 标签
4. 勾选底部的 **「在菜单栏中显示"开发"菜单」**

#### 第二步：启动 Voicemore 并连接

1. 从终端启动 Voicemore：
   ```bash
   build/debug/Voicemore.app/Contents/MacOS/Voicemore
   ```
2. 回到 Safari，菜单栏 → **开发（Develop）**
3. 你会看到一个以你机器名命名的子菜单，展开后能看到 **Voicemore** 的 WebView
4. 点击它，WebInspector 窗口就会弹出

#### 第三步：在 WebInspector 中调试

- **元素（Elements）** 标签：检查 DOM 结构、修改 CSS 样式，实时预览效果
- **控制台（Console）** 标签：查看 `console.log`、JS 错误、手动执行 JS
- **源代码（Sources）** 标签：查看 Svelte 源码，设断点（需要 source map）
- **网络（Network）** 标签：查看所有网络请求、Wails bindings 调用
- **存储（Storage）** 标签：查看 localStorage、sessionStorage

#### 确保 Source Map 可用

在 `frontend/vite.config.ts` 中确保 debug 构建启用 source map：

```ts
build: {
  sourcemap: true
}
```

---

## 四、调试打包签名 / dylib 加载问题

### 检查动态库链接

```bash
APP="build/debug/Voicemore.app"

# 查看主二进制依赖了哪些 dylib
otool -L "$APP/Contents/MacOS/Voicemore"

# 查看 Frameworks 里的 dylib 依赖
otool -L "$APP/Contents/Frameworks/libsherpa-onnx-c-api.dylib"
otool -L "$APP/Contents/Frameworks/libonnxruntime.1.23.2.dylib"

# 查看 rpath 设置
otool -l "$APP/Contents/MacOS/Voicemore" | grep -A2 LC_RPATH
```

正确的输出应该类似：

```
@rpath/libsherpa-onnx-c-api.dylib
@rpath/libonnxruntime.1.23.2.dylib
```

且 rpath 包含 `@executable_path/../Frameworks`。

### 检查签名

```bash
# 验证签名完整性
codesign -vvv --deep --strict "$APP"

# 查看签名详情
codesign -dvv "$APP"

# 检查 entitlements
codesign -d --entitlements - "$APP"

# Gatekeeper 验证（需要 Developer ID 签名才能通过）
spctl -a -vvv "$APP"
```

### 常见问题排查

```bash
# 问题：dylib 加载失败
# 症状：终端运行时报 "dyld: Library not loaded"
# 解决：检查 rpath 和 dylib install name
otool -l "$APP/Contents/MacOS/Voicemore" | grep -A2 RPATH
otool -D "$APP/Contents/Frameworks/libsherpa-onnx-c-api.dylib"

# 问题：app 提示"已损坏"
# 原因：签名不正确或被修改
# 解决：重新签名
codesign --force --deep --sign - "$APP"

# 问题：macOS 拒绝打开（Gatekeeper）
# 临时绕过（仅调试用）：
xattr -cr "$APP"
```

### 用 DYLD 环境变量诊断加载问题

```bash
# 显示所有 dylib 加载过程（非常详细）
DYLD_PRINT_LIBRARIES=1 "$APP/Contents/MacOS/Voicemore"

# 只显示加载搜索路径
DYLD_PRINT_RPATHS=1 "$APP/Contents/MacOS/Voicemore"
```

---

## 五、推荐调试流程

| 步骤 | 工具 | 用途 |
|------|------|------|
| 1 | 终端直接运行二进制 | 快速看 Go 端日志和 panic |
| 2 | Safari WebInspector | 调试前端 UI、JS 错误、网络请求 |
| 3 | `otool` + `codesign` | 排查 dylib 加载和签名问题 |
| 4 | VSCode + dlv | 需要断点调试 Go 后端逻辑时 |
| 5 | Console.app / 崩溃报告 | app 直接闪退时查看崩溃堆栈 |
