# Voicemore v2 Windows 交叉编译打包指南

> 最近一次验证: 2026-04-20, 从 macOS 26.0 (arm64) 交叉编译 Windows amd64

## 前置条件

### 1. 开发环境（macOS 上）

- **Go 1.25+**
- **Node.js / npm** — 用于构建前端（Vite + Svelte 5）
- **MinGW-w64** — Windows 交叉编译器
  ```bash
  brew install mingw-w64
  ```
  验证：
  ```bash
  x86_64-w64-mingw32-gcc --version
  # 应看到 GCC 版本信息
  ```
- **Python 3 + Pillow**（可选，用于生成 icon.ico）
  ```bash
  pip3 install Pillow
  ```

### 2. 依赖库

Go modules 自动下载 Windows 版 sherpa-onnx DLL：

```bash
go mod download
```

验证 DLL 路径存在：

```bash
ls "$(go env GOMODCACHE)/github.com/k2-fsa/sherpa-onnx-go-windows@v1.12.24/lib/"
# 应看到: i686-pc-windows-gnu/  x86_64-pc-windows-gnu/
```

### 3. 模型文件

离线分发需要 SenseVoice 模型文件，开发环境下位于 `bin/models/sensevoice/`：

| 文件 | 大小 |
|------|------|
| `model.int8.onnx` | 228MB |
| `tokens.txt` | 308KB |

### 4. Windows 图标

`icons_windows.go` 通过 `//go:embed build/windows/icon.ico` 嵌入图标，编译前需确保存在。

如不存在，从 PNG 生成：

```bash
python3 -c "
from PIL import Image
img = Image.open('build/app_icon.png')
img.save('build/windows/icon.ico', format='ICO', sizes=[(16,16),(32,32),(48,48),(64,64),(128,128),(256,256)])
"
```

---

## 一键打包（含模型，可分发）

```bash
cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2

# 1. 构建前端
cd frontend && npm install --prefer-offline && npm run build && cd ..

# 2. 确保 icon.ico 存在
ls build/windows/icon.ico || python3 -c "
from PIL import Image
img = Image.open('build/app_icon.png')
img.save('build/windows/icon.ico', format='ICO', sizes=[(16,16),(32,32),(48,48),(64,64),(128,128),(256,256)])
"

# 3. 交叉编译 Windows 二进制
CC=x86_64-w64-mingw32-gcc \
CGO_ENABLED=1 GOOS=windows GOARCH=amd64 \
go build -buildvcs=false -gcflags=all="-l" -ldflags="-s -w -H windowsgui" \
-o build/release/windows-amd64/Voicemore.exe

# 4. 复制 DLL
SHERPA_WIN="$(go env GOMODCACHE)/github.com/k2-fsa/sherpa-onnx-go-windows@v1.12.24/lib/x86_64-pc-windows-gnu"
cp "$SHERPA_WIN/onnxruntime.dll"        build/release/windows-amd64/
cp "$SHERPA_WIN/sherpa-onnx-c-api.dll"  build/release/windows-amd64/

# 5. 复制模型文件
mkdir -p build/release/windows-amd64/models/sensevoice
cp bin/models/sensevoice/model.int8.onnx  build/release/windows-amd64/models/sensevoice/
cp bin/models/sensevoice/tokens.txt       build/release/windows-amd64/models/sensevoice/

# 6. 打包 zip
VERSION=$(defaults read "$PWD/build/darwin/Info.plist" CFBundleShortVersionString 2>/dev/null || echo "1.0.0")
cd build/release
rm -f "Voicemore-v${VERSION}-windows-amd64.zip"
zip -r "Voicemore-v${VERSION}-windows-amd64.zip" windows-amd64/
ls -lh "Voicemore-v${VERSION}-windows-amd64.zip"
```

产出: `build/release/Voicemore-v1.0.0-windows-amd64.zip`（约 165MB）

---

## 步骤详解

### Step 1：构建前端

前端代码编译后通过 `//go:embed frontend/dist` 嵌入 Go 二进制，macOS 和 Windows 共用同一份：

```bash
cd frontend
npm install --prefer-offline
npm run build
cd ..
```

### Step 2：生成 Windows 图标

`icons_windows.go` 使用 `//go:embed` 嵌入 `build/windows/icon.ico`，编译时必须存在：

```bash
python3 -c "
from PIL import Image
img = Image.open('build/app_icon.png')
img.save('build/windows/icon.ico', format='ICO', sizes=[(16,16),(32,32),(48,48),(64,64),(128,128),(256,256)])
"
```

### Step 3：交叉编译

```bash
CC=x86_64-w64-mingw32-gcc \
CGO_ENABLED=1 GOOS=windows GOARCH=amd64 \
go build -buildvcs=false -gcflags=all="-l" -ldflags="-s -w -H windowsgui" \
-o build/release/windows-amd64/Voicemore.exe
```

关键参数：
| 参数 | 说明 |
|------|------|
| `CC=x86_64-w64-mingw32-gcc` | 指定 MinGW 交叉编译器（CGO 需要） |
| `CGO_ENABLED=1` | sherpa-onnx 依赖 CGO |
| `GOOS=windows GOARCH=amd64` | 目标平台 |
| `-H windowsgui` | 生成 GUI 应用（无控制台窗口） |
| `-s -w` | 去除符号表和调试信息，减小体积 |

### Step 4：复制 DLL

Windows 版需要两个 DLL 与 exe 同目录：

```bash
SHERPA_WIN="$(go env GOMODCACHE)/github.com/k2-fsa/sherpa-onnx-go-windows@v1.12.24/lib/x86_64-pc-windows-gnu"

cp "$SHERPA_WIN/onnxruntime.dll"        build/release/windows-amd64/
cp "$SHERPA_WIN/sherpa-onnx-c-api.dll"  build/release/windows-amd64/
```

| DLL | 大小 | 用途 |
|-----|------|------|
| `onnxruntime.dll` | 15MB | ONNX Runtime 推理引擎 |
| `sherpa-onnx-c-api.dll` | 4MB | sherpa-onnx C API 封装 |

### Step 5：复制模型文件

Windows 上 `appdir.DataDir()` 返回 exe 所在目录，模型需放在 `exe 同级/models/sensevoice/`：

```bash
mkdir -p build/release/windows-amd64/models/sensevoice
cp bin/models/sensevoice/model.int8.onnx  build/release/windows-amd64/models/sensevoice/
cp bin/models/sensevoice/tokens.txt       build/release/windows-amd64/models/sensevoice/
```

### Step 6：打包 zip

```bash
VERSION=$(defaults read "$PWD/build/darwin/Info.plist" CFBundleShortVersionString 2>/dev/null || echo "1.0.0")
cd build/release
zip -r "Voicemore-v${VERSION}-windows-amd64.zip" windows-amd64/
```

---

## 产出目录结构

```
build/release/
└── windows-amd64/
    ├── Voicemore.exe              # Go 二进制（含嵌入前端 + 图标）  ~14MB
    ├── onnxruntime.dll            # ONNX Runtime                   ~15MB
    ├── sherpa-onnx-c-api.dll      # sherpa-onnx C API              ~4MB
    └── models/
        └── sensevoice/
            ├── model.int8.onnx    # SenseVoice 模型                ~228MB
            └── tokens.txt         # 词表                           ~308KB
```

zip 压缩后约 **165MB**。

---

## 同事使用说明

1. 解压 `Voicemore-v1.0.0-windows-amd64.zip`
2. 保持目录结构不变（DLL 和 models 必须与 exe 同级）
3. 双击 `Voicemore.exe` 运行
4. 首次运行 Windows 可能弹出 SmartScreen 警告 → 点击「更多信息」→「仍要运行」

> **注意**: 不要将 exe 单独移出目录，DLL 和模型必须保持在同级目录下。

---

## Windows 平台特性

voicemore_v2 的 Windows 支持通过 `_windows.go` 后缀文件实现：

| 文件 | 功能 |
|------|------|
| `internal/engine/engine_windows.go` | DirectML (GPU) / CPU 推理引擎 |
| `internal/hotkey/hotkey_windows.go` | 全局热键捕获 |
| `internal/input/paste_windows.go` | 文本粘贴（模拟键盘输入） |
| `internal/overlay/overlay_windows.go` | 浮动指示器 |
| `internal/sound/sound_windows.go` | 提示音播放 |
| `internal/startup/startup_windows.go` | 开机自启动 |
| `internal/singleinstance/singleinstance_windows.go` | 单实例锁 |
| `icons_windows.go` | 嵌入 Windows 图标 |
| `locale_windows.go` | 系统语言检测 |

---

## 产出尺寸参考

| 产出 | 不含模型 | 含模型 |
|------|---------|--------|
| windows-amd64/ 目录 | ~33MB | ~261MB |
| zip 压缩后 | ~12MB | ~165MB |

---

## 常见问题

**Q: 编译报错 `x86_64-w64-mingw32-gcc: command not found`？**
A: 安装 MinGW：`brew install mingw-w64`，然后确认 PATH 包含 `/opt/homebrew/bin/`。

**Q: 编译报错找不到 `build/windows/icon.ico`？**
A: `icons_windows.go` 使用 `//go:embed` 嵌入图标，需先生成：
```bash
python3 -c "
from PIL import Image
img = Image.open('build/app_icon.png')
img.save('build/windows/icon.ico', format='ICO', sizes=[(16,16),(32,32),(48,48),(64,64),(128,128),(256,256)])
"
```

**Q: exe 运行时报错找不到 DLL？**
A: 确保 `onnxruntime.dll` 和 `sherpa-onnx-c-api.dll` 与 `Voicemore.exe` 在同一目录下。

**Q: exe 运行时弹出控制台窗口？**
A: 编译时检查是否包含 `-H windowsgui` 参数。

**Q: Windows SmartScreen 拦截？**
A: 未签名的 exe 会触发 SmartScreen。点击「更多信息」→「仍要运行」。正式发布需要购买 Windows 代码签名证书（EV 证书或标准证书）。

**Q: 32 位 Windows 怎么办？**
A: 将交叉编译参数替换为：
```bash
CC=i686-w64-mingw32-gcc GOARCH=386
```
DLL 路径替换为 `i686-pc-windows-gnu/`。

**Q: 想在 Windows 机器上原生编译？**
A: 安装 Go + MinGW (UCRT 或 MSYS2)，然后直接运行：
```bash
CGO_ENABLED=1 go build -buildvcs=false -gcflags=all="-l" -ldflags="-s -w -H windowsgui" -o Voicemore.exe
```
