# Voicemore Recognition Server

云端 SenseVoice 语音识别 HTTP 服务，为 Voicemore 移动端输入法提供后端支持。

## 快速开始

### 前置条件

- **Go 1.25+**
- **GCC**（CGO 编译需要）
- **SenseVoice 模型文件**：
  - `models/sensevoice/model.int8.onnx`（~228MB）
  - `models/sensevoice/tokens.txt`（~308KB）

### 构建

```bash
cd server
go mod tidy
CGO_ENABLED=1 go build -o voicemore-server .
```

### 运行

```bash
# 确保模型文件在 ./models/sensevoice/ 目录下
./voicemore-server

# 自定义参数
./voicemore-server -port 9090 -model-dir /path/to/models/sensevoice -threads 8
```

### 命令行参数

| 参数 | 默认值 | 说明 |
|------|--------|------|
| `-port` | `8080` | HTTP 服务端口 |
| `-host` | `0.0.0.0` | 绑定地址 |
| `-model-dir` | `./models/sensevoice` | 模型文件目录 |
| `-threads` | `4` | 推理线程数 |
| `-provider` | `cpu` | 推理后端：`cpu` 或 `cuda` |

## API 接口

### 语音识别

```
POST /api/v1/recognize
Content-Type: multipart/form-data
```

**请求参数：**
- `audio`（必填）：WAV 音频文件，16kHz / 16-bit PCM / 单声道
- `language`（可选）：语言提示，默认 `auto`

**成功响应：**
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "text": "今天天气真不错",
    "language": "auto",
    "duration_ms": 3200,
    "process_time_ms": 450
  }
}
```

### 健康检查

```
GET /api/v1/health
```

**响应：**
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "status": "ready",
    "engine": "sensevoice",
    "hardware": "CPU",
    "model_loaded": true,
    "uptime_seconds": 3600
  }
}
```

## 测试

使用 curl 测试识别接口：

```bash
curl -X POST http://localhost:8080/api/v1/recognize \
  -F "audio=@test.wav" \
  -F "language=auto"
```

健康检查：

```bash
curl http://localhost:8080/api/v1/health
```

## 目录结构

```
server/
├── main.go                 # 入口：启动 HTTP 服务，加载模型
├── go.mod
├── config/
│   └── config.go           # 服务配置
├── engine/
│   └── engine.go           # sherpa-onnx 引擎封装
├── audio/
│   ├── decoder.go          # WAV 文件解码
│   └── preprocessor.go     # 音频预处理（DC偏移、归一化、VAD）
├── handler/
│   ├── recognize.go        # 识别接口 handler
│   └── health.go           # 健康检查 handler
├── middleware/
│   ├── cors.go             # CORS 中间件
│   ├── logger.go           # 请求日志中间件
│   └── ratelimit.go        # 限流中间件
└── models/
    └── sensevoice/
        ├── model.int8.onnx # 模型文件（部署时放置）
        └── tokens.txt      # 词表文件（部署时放置）
```

## 部署

### Linux amd64 服务器

```bash
# 编译
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o voicemore-server .

# 复制到服务器
scp voicemore-server user@server:/opt/voicemore/
scp -r models/ user@server:/opt/voicemore/

# 在服务器上运行
ssh user@server
cd /opt/voicemore
./voicemore-server -port 8080 -threads 4
```

### systemd 服务（可选）

```ini
[Unit]
Description=Voicemore Recognition Server
After=network.target

[Service]
Type=simple
User=voicemore
WorkingDirectory=/opt/voicemore
ExecStart=/opt/voicemore/voicemore-server -port 8080 -threads 4
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```
