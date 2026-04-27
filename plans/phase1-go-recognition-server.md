# Phase 1: Go 云端 SenseVoice 识别服务 — 接口设计规范

> 状态: 待确认 | 日期: 2026-04-24

## 1. 架构理解概述

### 1.1 从桌面端到移动端的核心变化

```mermaid
graph LR
    subgraph Windows桌面端-旧架构
        A[本地麦克风] --> B[Go App]
        B --> C[本地 sherpa-onnx + SenseVoice]
        C --> D[文本上屏]
    end
```

```mermaid
graph LR
    subgraph 移动端-新架构
        E[手机麦克风] --> F[原生键盘扩展]
        F -->|HTTP POST 音频文件| G[Go 云端服务]
        G --> H[sherpa-onnx + SenseVoice]
        H -->|JSON 文本结果| F
        F --> I[文本上屏]
    end
```

**关键差异：**
- 桌面端：模型内嵌在 App 中，纯本地离线推理，输入为实时 float32 PCM 流
- 移动端：模型部署在云端服务器，移动端录音生成音频文件后通过 HTTP 上传，服务端做非流式整句识别

### 1.2 云端服务复用策略

Go 云端服务将直接复用现有代码中的核心组件：
- [`Engine`](internal/engine/engine.go:12) 接口及其 `Recognize(samples []float32) (string, error)` 方法
- [`sherpa.OfflineRecognizer`](internal/engine/engine_windows.go:13) 的初始化和推理逻辑
- [`Preprocessor`](internal/audio/preprocessor.go:8) 的 DC 偏移去除、峰值归一化、VAD 分段
- [`SamplesToWAV`](internal/engine/format.go:25) / PCM 转换工具函数

---

## 2. HTTP API 接口定义

### 2.1 语音识别接口

```
POST /api/v1/recognize
Content-Type: multipart/form-data
```

#### 请求参数

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `audio` | file | ✅ | 音频文件，支持 WAV 格式。要求：16kHz 采样率，16-bit PCM，单声道 |
| `language` | string | ❌ | 语言提示，可选值: `auto`, `zh`, `en`, `ja`, `ko`, `yue`。默认 `auto` |

#### 成功响应 `200 OK`

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "text": "今天天气真不错",
    "language": "zh",
    "duration_ms": 3200,
    "process_time_ms": 450
  }
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| `code` | int | 状态码，0 表示成功 |
| `message` | string | 状态描述 |
| `data.text` | string | 识别出的文本结果 |
| `data.language` | string | 检测到的语言代码 |
| `data.duration_ms` | int | 音频时长（毫秒） |
| `data.process_time_ms` | int | 服务端推理耗时（毫秒） |

#### 错误响应

```json
{
  "code": 1001,
  "message": "audio file is required",
  "data": null
}
```

**错误码定义：**

| code | message | 说明 |
|------|---------|------|
| 0 | ok | 成功 |
| 1001 | audio file is required | 未上传音频文件 |
| 1002 | audio file too large | 音频文件超过大小限制 |
| 1003 | unsupported audio format | 不支持的音频格式 |
| 1004 | audio too short | 音频时长过短，低于 200ms |
| 1005 | audio too long | 音频时长超过限制，超过 60s |
| 2001 | recognition failed | 识别引擎内部错误 |
| 2002 | engine not ready | 引擎尚未加载完成 |
| 5001 | internal server error | 服务器内部错误 |

### 2.2 健康检查接口

```
GET /api/v1/health
```

#### 成功响应 `200 OK`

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

---

## 3. 服务端技术方案

### 3.1 项目结构

新的云端服务将作为独立项目创建在 `server/` 目录下：

```
server/
├── main.go                    # 入口：启动 HTTP 服务，加载模型
├── go.mod                     # 独立的 Go module
├── go.sum
├── config/
│   └── config.go              # 服务配置：端口、模型路径、限制参数
├── handler/
│   └── recognize.go           # HTTP handler：解析 multipart，调用引擎
│   └── health.go              # 健康检查 handler
├── engine/
│   └── engine.go              # 封装 sherpa-onnx 初始化和推理（从现有代码提取）
├── audio/
│   └── decoder.go             # WAV 文件解码为 float32 samples
│   └── preprocessor.go        # 复用现有预处理逻辑
├── middleware/
│   └── cors.go                # CORS 中间件
│   └── logger.go              # 请求日志中间件
│   └── ratelimit.go           # 简单限流中间件
└── models/
    └── sensevoice/
        ├── model.int8.onnx    # SenseVoice 模型文件（部署时放置）
        └── tokens.txt         # 词表文件（部署时放置）
```

### 3.2 核心流程

```mermaid
sequenceDiagram
    participant Client as 移动端键盘
    participant Server as Go HTTP Server
    participant Engine as sherpa-onnx Engine

    Client->>Server: POST /api/v1/recognize<br/>multipart/form-data + WAV file
    Server->>Server: 1. 解析 multipart，提取音频文件
    Server->>Server: 2. 校验文件大小和格式
    Server->>Server: 3. WAV 解码为 float32 samples
    Server->>Server: 4. 预处理：DC偏移去除 + 归一化 + VAD
    Server->>Engine: 5. Recognize samples
    Engine-->>Server: 6. 返回识别文本
    Server-->>Client: 7. JSON 响应
```

### 3.3 关键设计决策

| 决策项 | 方案 | 理由 |
|--------|------|------|
| HTTP 框架 | 标准库 `net/http` | 零依赖，性能足够，sherpa-onnx 推理本身是瓶颈 |
| 音频格式 | 仅支持 WAV（16kHz/16bit/mono） | 移动端原生录音可直接输出此格式，避免服务端转码复杂度 |
| 文件大小限制 | 10MB | 60 秒 16kHz 16bit mono WAV 约 1.92MB，10MB 留足余量 |
| 并发模型 | 单引擎实例 + sync.Mutex | sherpa-onnx OfflineRecognizer 非线程安全，用互斥锁串行化推理 |
| 部署平台 | Linux amd64 服务器 | 使用 `sherpa-onnx-go-linux` 包，CPU 推理 |

### 3.4 音频约束

移动端录音必须遵循以下参数，服务端将严格校验：

| 参数 | 值 | 说明 |
|------|-----|------|
| 采样率 | 16000 Hz | SenseVoice 模型要求 |
| 位深 | 16-bit signed PCM | 标准 WAV 格式 |
| 声道 | 1（单声道） | 降低传输体积 |
| 最短时长 | 200ms | 过短无法识别 |
| 最长时长 | 60s | 防止滥用，SenseVoice 对长音频效果也会下降 |
| 最大文件 | 10MB | HTTP body 限制 |

### 3.5 依赖清单

```
github.com/k2-fsa/sherpa-onnx-go v1.12.24       # sherpa-onnx Go 绑定
github.com/k2-fsa/sherpa-onnx-go-linux v1.12.24  # Linux 平台 .so 库
```

无其他第三方依赖，HTTP 路由、JSON 序列化、日志均使用 Go 标准库。

---

## 4. 移动端对接要点

### 4.1 Android 端（Kotlin）录音参数

```kotlin
// AudioRecord 配置
val sampleRate = 16000
val channelConfig = AudioFormat.CHANNEL_IN_MONO
val audioFormat = AudioFormat.ENCODING_PCM_16BIT
```

录音结束后，将 PCM 数据加上 WAV 头写入临时文件，通过 `multipart/form-data` 上传。

### 4.2 iOS 端（Swift）录音参数

```swift
// AVAudioEngine 配置
let format = AVAudioFormat(
    commonFormat: .pcmFormatInt16,
    sampleRate: 16000,
    channels: 1,
    interleaved: true
)
```

同样生成 WAV 文件后上传。

### 4.3 网络超时建议

| 场景 | 超时时间 | 说明 |
|------|---------|------|
| 连接超时 | 5s | 无法连接服务器时快速失败 |
| 上传超时 | 15s | 弱网环境下上传 2MB 音频 |
| 响应超时 | 10s | SenseVoice 推理通常 < 2s |

---

## 5. 待确认事项

请确认以下几点，我将据此开始编写代码：

1. **接口路径和响应格式**是否满足需求？是否需要增加鉴权字段（如 API Key）？
2. **音频格式**仅支持 WAV 是否可接受？还是需要同时支持 AAC/OGG 等压缩格式以减少传输体积？
3. **部署平台**是 Linux amd64 服务器吗？是否需要同时支持 macOS 开发环境？
4. **并发需求**：初期是否单用户/少量用户使用？单引擎串行推理是否可接受？
5. **项目位置**：新的 `server/` 目录放在当前仓库根目录下，还是创建独立仓库？
