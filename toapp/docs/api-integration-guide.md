# VoiceMore 云端模型 API 调用文档

> 本文档面向 App 开发者，介绍 VoiceMore 项目中三种云端/自定义 ASR 引擎以及 LLM 文本纠错层的完整调用方式，可直接作为开发参考。

---

## 目录

1. [音频数据格式约定](#1-音频数据格式约定)
2. [阿里云百炼 ASR（alibaba）](#2-阿里云百炼-asralibaba)
3. [火山引擎 ASR（volcengine）](#3-火山引擎-asrvolcengine)
4. [自定义 HTTP ASR（custom）](#4-自定义-http-asrcustom)
5. [LLM 文本纠错层（correction）](#5-llm-文本纠错层correction)
6. [引擎管理与降级策略](#6-引擎管理与降级策略)
7. [配置结构参考](#7-配置结构参考)

---

## 1. 音频数据格式约定

所有云端引擎在发送请求前，都会将原始 `float32` PCM 采样数据转换为标准 WAV 文件字节流。

**WAV 规格：**

| 参数 | 值 |
|------|-----|
| 采样率 | 16000 Hz |
| 声道数 | 1（单声道） |
| 位深度 | 16-bit 有符号整数（小端序） |
| 编码格式 | PCM（无压缩） |

**转换流程（参见 [`engine.SamplesToWAV()`](../internal/engine/format.go)）：**

```
float32 samples → int16 PCM（clamp 到 [-1.0, 1.0]）→ 写入 WAV 文件头 → []byte
```

---

## 2. 阿里云百炼 ASR（alibaba）

**源码：** [`internal/engine/alibaba/alibaba.go`](../internal/engine/alibaba/alibaba.go)

### 2.1 接口信息

| 项目 | 值 |
|------|-----|
| 默认 Endpoint | `https://dashscope.aliyuncs.com` |
| 请求路径 | `/api/v1/services/aigc/multimodal-generation/generation` |
| 请求方法 | `POST` |
| 默认模型 | `qwen3-asr-flash` |
| 认证方式 | `Authorization: Bearer <API_KEY>` |
| 超时时间 | 30 秒 |

### 2.2 请求格式

音频数据以 **Base64 编码的 Data URI** 形式嵌入 JSON 请求体：

```json
{
  "model": "qwen3-asr-flash",
  "input": {
    "messages": [
      {
        "role": "user",
        "content": [
          {
            "audio": "data:audio/wav;base64,<BASE64_WAV_DATA>"
          }
        ]
      }
    ]
  },
  "parameters": {
    "result_format": "message"
  }
}
```

**请求头：**

```
Content-Type: application/json
Authorization: Bearer <YOUR_API_KEY>
```

### 2.3 响应格式

```json
{
  "output": {
    "choices": [
      {
        "message": {
          "content": "识别出的文本内容"
        }
      }
    ]
  }
}
```

> `content` 字段可能是字符串，也可能是 `[{"text": "..."}]` 数组，需要兼容两种格式（参见 [`parseResponse()`](../internal/engine/alibaba/alibaba.go:98)）。

### 2.4 调用示例（伪代码）

```python
import base64, requests

wav_bytes = convert_to_wav(audio_samples)  # 16kHz, 16-bit, mono
audio_b64 = base64.b64encode(wav_bytes).decode()
data_uri = f"data:audio/wav;base64,{audio_b64}"

payload = {
    "model": "qwen3-asr-flash",
    "input": {
        "messages": [{"role": "user", "content": [{"audio": data_uri}]}]
    },
    "parameters": {"result_format": "message"}
}

resp = requests.post(
    "https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation",
    json=payload,
    headers={"Authorization": f"Bearer {API_KEY}"}
)
text = resp.json()["output"]["choices"][0]["message"]["content"]
```

---

## 3. 火山引擎 ASR（volcengine）

**源码：** [`internal/engine/volcengine/volcengine.go`](../internal/engine/volcengine/volcengine.go)

### 3.1 接口信息

| 项目 | 值 |
|------|-----|
| 默认 Endpoint | `https://openspeech.bytedance.com` |
| 提交路径 | `/api/v3/auc/bigmodel/submit` |
| 查询路径 | `/api/v3/auc/bigmodel/query` |
| 请求方法 | `POST` |
| 默认 Resource ID | `volc.bigasr.auc` |
| 认证方式 | `X-Api-Key: <API_KEY>` 请求头 |
| 超时时间 | 30 秒（单次请求），轮询最多 15 秒 |

### 3.2 调用流程

火山引擎采用**异步提交 + 轮询查询**模式：

```
1. POST /submit  →  提交音频任务，获取 requestID
2. 检查响应头 X-Api-Status-Code：
   - 20000000 → 已完成，直接解析结果
   - 20000001 / 20000002 → 处理中，进入轮询
3. 每 500ms 轮询一次 POST /query，最多 30 次（15 秒）
4. 轮询状态码：
   - 20000000 → 成功，解析结果
   - 20000001 / 20000002 → 继续等待
   - 20000003 → 静音音频，返回空字符串
   - 其他 → 报错
```

### 3.3 提交请求格式

```json
{
  "user": {
    "uid": "your-app-user-id"
  },
  "audio": {
    "format": "wav",
    "data": "<BASE64_WAV_DATA>",
    "codec": "raw",
    "rate": 16000,
    "bits": 16,
    "channel": 1,
    "language": "zh-CN"
  },
  "request": {
    "model_name": "bigmodel",
    "enable_itn": true,
    "enable_punc": true,
    "show_utterances": true
  }
}
```

**提交请求头：**

```
Content-Type: application/json
X-Api-Key: <YOUR_API_KEY>
X-Api-Resource-Id: volc.bigasr.auc
X-Api-Request-Id: <UUID>        ← 每次请求生成唯一 UUID
X-Api-Sequence: -1
```

### 3.4 查询请求格式

```json
{}
```

**查询请求头：**

```
Content-Type: application/json
X-Api-Key: <YOUR_API_KEY>
X-Api-Resource-Id: volc.bigasr.auc
X-Api-Request-Id: <同提交时的 UUID>
X-Tt-Logid: <提交响应头中的 X-Tt-Logid>   ← 可选，用于日志追踪
```

### 3.5 响应格式

```json
{
  "result": {
    "text": "识别出的文本内容"
  },
  "header": {
    "code": 0,
    "message": "success"
  }
}
```

### 3.6 调用示例（伪代码）

```python
import base64, uuid, time, requests

wav_bytes = convert_to_wav(audio_samples)
audio_b64 = base64.b64encode(wav_bytes).decode()
request_id = str(uuid.uuid4())

headers = {
    "Content-Type": "application/json",
    "X-Api-Key": API_KEY,
    "X-Api-Resource-Id": "volc.bigasr.auc",
    "X-Api-Request-Id": request_id,
    "X-Api-Sequence": "-1",
}

payload = {
    "user": {"uid": "my-app"},
    "audio": {"format": "wav", "data": audio_b64, "codec": "raw",
              "rate": 16000, "bits": 16, "channel": 1, "language": "zh-CN"},
    "request": {"model_name": "bigmodel", "enable_itn": True,
                 "enable_punc": True, "show_utterances": True}
}

resp = requests.post("https://openspeech.bytedance.com/api/v3/auc/bigmodel/submit",
                     json=payload, headers=headers)
status = resp.headers.get("X-Api-Status-Code")
log_id = resp.headers.get("X-Tt-Logid", "")

if status == "20000000":
    text = resp.json()["result"]["text"]
else:
    # 轮询
    query_headers = {**headers, "X-Tt-Logid": log_id}
    del query_headers["X-Api-Sequence"]
    for _ in range(30):
        time.sleep(0.5)
        r = requests.post("https://openspeech.bytedance.com/api/v3/auc/bigmodel/query",
                          json={}, headers=query_headers)
        s = r.headers.get("X-Api-Status-Code")
        if s == "20000000":
            text = r.json()["result"]["text"]
            break
        elif s == "20000003":
            text = ""
            break
```

---

## 4. 自定义 HTTP ASR（custom）

**源码：** [`internal/engine/custom/custom.go`](../internal/engine/custom/custom.go)

### 4.1 接口信息

| 项目 | 值 |
|------|-----|
| Endpoint | 用户自定义（默认 `http://124.70.98.246:8108/yuque/v1/wave/asr`） |
| 请求方法 | `POST` |
| 请求格式 | `multipart/form-data` |
| 认证方式 | `Authorization: Bearer <API_KEY>`（可选） |
| 模型指定 | URL 查询参数 `?model=<MODEL_NAME>` |
| 超时时间 | 30 秒 |

### 4.2 请求格式

使用 `multipart/form-data` 上传 WAV 文件：

```
POST <endpoint>?model=paraformer
Content-Type: multipart/form-data; boundary=...
Authorization: Bearer <API_KEY>   (可选)

--boundary
Content-Disposition: form-data; name="file"; filename="audio.wav"
Content-Type: application/octet-stream

<WAV 二进制数据>
--boundary--
```

### 4.3 响应格式（支持两种）

**格式一（包装格式）：**
```json
{
  "code": "200",
  "data": {
    "text": "识别出的文本内容"
  }
}
```

**格式二（简单格式）：**
```json
{
  "text": "识别出的文本内容"
}
```

> 代码优先尝试包装格式，若 `data.text` 为空则回退到简单格式（参见 [`custom.Recognize()`](../internal/engine/custom/custom.go:36)）。

### 4.4 调用示例（伪代码）

```python
import requests

wav_bytes = convert_to_wav(audio_samples)

files = {"file": ("audio.wav", wav_bytes, "audio/wav")}
params = {"model": "paraformer"}
headers = {"Authorization": f"Bearer {API_KEY}"}  # 可选

resp = requests.post(ENDPOINT, files=files, params=params, headers=headers)
data = resp.json()

# 兼容两种响应格式
if "data" in data and data["data"].get("text"):
    text = data["data"]["text"]
else:
    text = data.get("text", "")
```

---

## 5. LLM 文本纠错层（correction）

**源码：** [`internal/correction/corrector.go`](../internal/correction/corrector.go)

ASR 识别完成后，可选地将文本发送给 LLM 进行书面化纠错（去除语气词、修正口语重复等）。

### 5.1 接口信息

| 项目 | 值 |
|------|-----|
| 协议 | OpenAI Chat Completions 兼容接口 |
| 默认 Endpoint | `https://dashscope.aliyuncs.com/compatible-mode/v1` |
| 请求路径 | `<endpoint>/chat/completions` |
| 请求方法 | `POST` |
| 默认模型 | `qwen-plus` |
| 认证方式 | `Authorization: Bearer <API_KEY>` |
| 默认超时 | 3000 ms |

### 5.2 System Prompt

```
将ASR识别文本书面化：删除语气词（呃嗯啊等）和填充词，修正口语重复，输出规范书面文字，保持原意和语序不变。原文已是书面体则直接返回。
```

### 5.3 请求格式

```json
{
  "model": "qwen-plus",
  "messages": [
    {
      "role": "system",
      "content": "将ASR识别文本书面化：..."
    },
    {
      "role": "user",
      "content": "呃，我想说的是，就是，这个问题很重要"
    }
  ],
  "temperature": 0.7,
  "top_p": 0.8,
  "extra_body": {
    "enable_thinking": false
  }
}
```

> `extra_body.enable_thinking` 仅在启用思维链模式时传入（默认不传）。

**请求头：**

```
Content-Type: application/json
Authorization: Bearer <YOUR_API_KEY>
```

### 5.4 响应格式（OpenAI 标准格式）

```json
{
  "choices": [
    {
      "message": {
        "content": "这个问题很重要"
      }
    }
  ]
}
```

> 若模型返回 `<think>...</think>` 标签（思维链内容），会被自动剥离（参见 [`thinkTagRe`](../internal/correction/corrector.go:19)）。

### 5.5 触发条件

- `correction.enabled = true`
- `endpoint` 和 `model` 均不为空
- 识别文本长度 **≥ 5 个字符**（短文本直接跳过）

### 5.6 调用示例（伪代码）

```python
import requests, re

SYSTEM_PROMPT = "将ASR识别文本书面化：删除语气词（呃嗯啊等）和填充词，修正口语重复，输出规范书面文字，保持原意和语序不变。原文已是书面体则直接返回。"

def correct_text(asr_text: str) -> str:
    if len(asr_text) < 5:
        return asr_text

    payload = {
        "model": "qwen-plus",
        "messages": [
            {"role": "system", "content": SYSTEM_PROMPT},
            {"role": "user", "content": asr_text}
        ],
        "temperature": 0.7,
        "top_p": 0.8
    }

    resp = requests.post(
        "https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions",
        json=payload,
        headers={"Authorization": f"Bearer {API_KEY}"},
        timeout=3
    )
    content = resp.json()["choices"][0]["message"]["content"]
    # 剥离思维链标签
    content = re.sub(r'(?s)<think>.*?</think>\s*', '', content).strip()
    return content or asr_text
```

---

## 6. 引擎管理与降级策略

**源码：** [`internal/engine/manager.go`](../internal/engine/manager.go)

### 6.1 引擎注册与切换

```
Manager
├── local   → 本地 SenseVoice 引擎（离线）
├── active  → 当前激活引擎（默认为 local）
└── engines → 已注册引擎 map
    ├── "local"       → 本地引擎
    ├── "alibaba"     → 阿里云引擎
    ├── "volcengine"  → 火山引擎
    └── "custom"      → 自定义引擎
```

### 6.2 自动降级逻辑

当云端引擎（`IsOnline() == true`）识别失败时，**自动降级到本地引擎**：

```
cloud_engine.Recognize() → 失败
    ↓
local_engine.Recognize() → 返回结果（标注来源为 local）
```

> 仅当本地引擎存在且当前激活引擎不是本地引擎时触发降级。

---

## 7. 配置结构参考

**源码：** [`internal/config/config.go`](../internal/config/config.go)

```json
{
  "asrEngine": "alibaba",
  "asrConfigs": {
    "custom": {
      "endpoint": "http://your-server/asr",
      "apiKey": "",
      "model": "paraformer"
    },
    "volcengine": {
      "endpoint": "https://openspeech.bytedance.com",
      "apiKey": "YOUR_VOLCENGINE_API_KEY",
      "model": "volc.bigasr.auc"
    },
    "alibaba": {
      "endpoint": "https://dashscope.aliyuncs.com",
      "apiKey": "YOUR_ALIBABA_API_KEY",
      "model": "qwen3-asr-flash"
    }
  },
  "correction": {
    "enabled": true,
    "provider": "alibaba",
    "endpoint": "https://dashscope.aliyuncs.com/compatible-mode/v1",
    "apiKey": "YOUR_ALIBABA_API_KEY",
    "model": "qwen-plus",
    "timeoutMs": 3000,
    "enableThinking": false
  }
}
```

---

## 快速对比

| 引擎 | 协议 | 音频传输方式 | 认证头 | 异步轮询 |
|------|------|------------|--------|---------|
| 阿里云百炼 | REST JSON | Base64 Data URI | `Authorization: Bearer` | 否（同步） |
| 火山引擎 | REST JSON | Base64 字符串 | `X-Api-Key` | **是**（submit + query） |
| 自定义 HTTP | REST multipart | 文件上传 | `Authorization: Bearer`（可选） | 否（同步） |
| LLM 纠错 | OpenAI 兼容 | 文本 | `Authorization: Bearer` | 否（同步） |
