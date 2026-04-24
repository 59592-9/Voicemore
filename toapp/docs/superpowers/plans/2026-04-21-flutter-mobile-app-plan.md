# Voicemore Flutter 移动端技术方案

> 文档版本：v1.0
> 创建日期：2026-04-21
> 作者：Voicemore 工程团队
> 状态：草稿

---

## 1. 项目概述

### 1.1 目标平台

- **iOS**：iOS 16.0+（覆盖约 95% 的活跃 iPhone 用户）
- **Android**：Android 8.0（API 26）+（覆盖约 90% 的活跃 Android 用户）
- 使用 Flutter 3.x 实现一套代码双平台发布

### 1.2 核心功能列表

| 功能 | 桌面版 | 移动端 | 说明 |
|------|--------|--------|------|
| 按键触发录音 | ✅ 全局热键 | ✅ 长按按钮/悬浮球 | 移动端无全局热键，改为应用内长按 |
| 本地 ASR（SenseVoice） | ✅ sherpa-onnx | ⚠️ 可选（Phase 3） | 模型体积大，MVP 阶段优先云端 |
| 云端 ASR（阿里百炼） | ✅ | ✅ | 完整保留 |
| 云端 ASR（火山引擎） | ✅ | ✅ | 完整保留 |
| 自定义 API | ✅ | ✅ | 完整保留 |
| 文本后处理 | ✅ | ✅ | 去填充词、中英空格 |
| LLM 纠正 | ✅ | ✅ | OpenAI 兼容 API |
| 自动粘贴到光标 | ✅ | ❌→✅ 复制到剪贴板 | iOS/Android 无法直接注入文字到任意 App |
| 历史记录 | ✅ JSON 文件 | ✅ 本地数据库 | 改用 Isar 数据库 |
| 浮动指示器 | ✅ 系统级悬浮窗 | ✅ 应用内动画 | Android 可做系统悬浮球（Phase 3） |
| 多语言（中/英） | ✅ | ✅ | flutter_localizations |
| 开机自启 | ✅ | ❌ | 移动端不适用 |
| 系统托盘 | ✅ | ❌ | 移动端不适用 |
| 分享功能 | ❌ | ✅ 新增 | share_plus |

### 1.3 MVP 范围定义（Phase 1）

MVP 聚焦最核心的语音转文字流程，确保 4 周内可交付可用版本。

**包含功能：**
- 麦克风权限申请与录音（16kHz PCM）
- 云端 ASR 接入（至少支持阿里百炼 Qwen3-ASR）
- 实时录音波形动画
- 识别结果展示
- 一键复制到剪贴板
- 基础设置页（API Key 配置）
- 中英文界面

**不包含（后续迭代）：**
- 历史记录持久化
- LLM 纠正
- 悬浮球
- 本地 ASR
- 火山引擎 / 自定义 API

---


## 2. 技术架构

### 2.1 整体架构图

```mermaid
graph TB
    subgraph Presentation["表现层 (Presentation)"]
        UI[Flutter UI Widgets]
        VM[ViewModel / Notifier]
    end
    subgraph Domain["领域层 (Domain)"]
        UC[Use Cases]
        ENT[Entities]
        REPO_I[Repository Interfaces]
    end
    subgraph Data["数据层 (Data)"]
        REPO[Repository Implementations]
        subgraph DataSources["数据源"]
            MIC[麦克风 / record]
            ASR_CLOUD[云端 ASR APIs]
            ASR_LOCAL[本地 ASR / whisper.cpp]
            LLM[LLM API]
            DB[Isar 本地数据库]
            PREFS[SharedPreferences]
        end
    end
    UI --> VM
    VM --> UC
    UC --> REPO_I
    REPO_I -.实现.-> REPO
    REPO --> MIC
    REPO --> ASR_CLOUD
    REPO --> ASR_LOCAL
    REPO --> LLM
    REPO --> DB
    REPO --> PREFS
```

### 2.2 状态管理方案

**推荐：Riverpod 2.x（flutter_riverpod）**

选择理由：
- **编译时安全**：Provider 在编译期检查，避免运行时 `ProviderNotFoundException`
- **无 BuildContext 依赖**：可在非 Widget 层访问状态，适合 Use Case 层
- **代码生成支持**：`@riverpod` 注解 + `riverpod_generator` 减少样板代码
- **异步状态一流支持**：`AsyncValue<T>` 优雅处理 loading/error/data 三态
- **测试友好**：`ProviderContainer` 轻松 mock 依赖

核心 Provider 设计：

```dart
// 录音状态 Provider
@riverpod
class RecordingNotifier extends _$RecordingNotifier {
  @override
  RecordingState build() => RecordingState.idle;

  Future<void> startRecording() async { /* ... */ }
  Future<String?> stopAndRecognize() async { /* ... */ }
}

// ASR 引擎管理 Provider
@riverpod
AsrEngineManager asrEngineManager(AsrEngineManagerRef ref) {
  final config = ref.watch(appConfigProvider);
  return AsrEngineManager(config.asrConfig);
}

// 历史记录列表 Provider
@riverpod
Future<List<HistoryEntry>> historyList(HistoryListRef ref) async {
  final repo = ref.watch(historyRepositoryProvider);
  return repo.getAll();
}
```

### 2.3 分层架构设计

```
Presentation Layer（表现层）
├── pages/          # 页面级 Widget
├── widgets/        # 可复用 Widget 组件
└── providers/      # Riverpod Notifier / Provider（ViewModel）

Domain Layer（领域层）
├── entities/       # 纯 Dart 数据模型（无框架依赖）
├── repositories/   # 抽象 Repository 接口
└── usecases/       # 业务用例（单一职责）

Data Layer（数据层）
├── repositories/   # Repository 具体实现
├── datasources/    # 本地 / 远程数据源
└── models/         # 数据传输对象（DTO），含序列化逻辑
```

### 2.4 目录结构设计

```
lib/
├── main.dart                          # 入口，ProviderScope 包裹
├── app.dart                           # MaterialApp 配置、路由、主题
├── core/
│   ├── constants/
│   │   ├── app_constants.dart
│   │   └── api_endpoints.dart
│   ├── errors/
│   │   ├── exceptions.dart
│   │   └── failures.dart
│   └── utils/
│       ├── text_processor.dart        # 文本后处理工具
│       ├── audio_utils.dart
│       └── logger.dart
├── domain/
│   ├── entities/
│   │   ├── history_entry.dart
│   │   ├── asr_result.dart
│   │   └── app_config.dart
│   ├── repositories/
│   │   ├── asr_repository.dart
│   │   ├── history_repository.dart
│   │   └── config_repository.dart
│   └── usecases/
│       ├── record_and_recognize.dart
│       ├── get_history.dart
│       ├── delete_history.dart
│       └── correct_text_with_llm.dart
├── data/
│   ├── models/
│   │   ├── history_entry_model.dart
│   │   └── app_config_model.dart
│   ├── datasources/
│   │   ├── local/
│   │   │   ├── isar_history_datasource.dart
│   │   │   └── shared_prefs_config_datasource.dart
│   │   └── remote/
│   │       ├── alibaba_asr_datasource.dart
│   │       ├── volcengine_asr_datasource.dart
│   │       ├── custom_asr_datasource.dart
│   │       └── llm_datasource.dart
│   └── repositories/
│       ├── asr_repository_impl.dart
│       ├── history_repository_impl.dart
│       └── config_repository_impl.dart
├── presentation/
│   ├── providers/
│   │   ├── recording_provider.dart
│   │   ├── asr_engine_provider.dart
│   │   ├── history_provider.dart
│   │   └── config_provider.dart
│   ├── pages/
│   │   ├── home/
│   │   │   ├── home_page.dart
│   │   │   └── home_page_widgets.dart
│   │   ├── history/
│   │   │   ├── history_page.dart
│   │   │   └── history_item_tile.dart
│   │   └── settings/
│   │       ├── settings_page.dart
│   │       ├── asr_settings_page.dart
│   │       ├── llm_settings_page.dart
│   │       └── about_page.dart
│   └── widgets/
│       ├── recording_button.dart
│       ├── waveform_animation.dart
│       ├── recording_indicator.dart
│       └── result_card.dart
└── l10n/
    ├── app_en.arb
    └── app_zh.arb
```

---

## 3. 核心功能模块设计

### 3.1 录音模块

#### 功能描述

负责麦克风权限申请、音频采集（16kHz PCM）、实时音量监控，支持长按按钮和悬浮球两种触发方式。

#### 麦克风权限申请（permission_handler）

```dart
// lib/core/utils/permission_utils.dart
import 'package:permission_handler/permission_handler.dart';

class PermissionUtils {
  static Future<bool> requestMicrophonePermission() async {
    final status = await Permission.microphone.request();
    if (status.isPermanentlyDenied) {
      await openAppSettings();
      return false;
    }
    return status.isGranted;
  }
}
```

iOS 需在 `ios/Runner/Info.plist` 添加：
```xml
<key>NSMicrophoneUsageDescription</key>
<string>Voicemore 需要麦克风权限来录制您的语音并转换为文字</string>
```

Android 需在 `android/app/src/main/AndroidManifest.xml` 添加：
```xml
<uses-permission android:name="android.permission.RECORD_AUDIO" />
<uses-permission android:name="android.permission.FOREGROUND_SERVICE" />
<uses-permission android:name="android.permission.FOREGROUND_SERVICE_MICROPHONE" />
```

#### 16kHz PCM 录音（record 插件）

```dart
// lib/data/datasources/local/audio_recorder_datasource.dart
import 'package:record/record.dart';

class AudioRecorderDatasource {
  final AudioRecorder _recorder = AudioRecorder();

  Stream<double> get amplitudeStream => _recorder
      .onAmplitudeChanged(const Duration(milliseconds: 50))
      .map((amp) => amp.current);

  Future<void> startRecording(String outputPath) async {
    const config = RecordConfig(
      encoder: AudioEncoder.pcm16bits,
      sampleRate: 16000,
      numChannels: 1,
      bitRate: 256000,
    );
    await _recorder.start(config, path: outputPath);
  }

  Future<String?> stopRecording() async => await _recorder.stop();
  Future<void> dispose() async => await _recorder.dispose();
}
```

#### 实时音量可视化（波形动画）

```dart
// lib/presentation/widgets/waveform_animation.dart
class WaveformPainter extends CustomPainter {
  final double amplitude; // 0.0 ~ 1.0
  final Color color;

  const WaveformPainter({required this.amplitude, required this.color});

  @override
  void paint(Canvas canvas, Size size) {
    final paint = Paint()
      ..color = color
      ..strokeWidth = 3
      ..strokeCap = StrokeCap.round;
    const barCount = 20;
    final barWidth = size.width / (barCount * 2);
    for (int i = 0; i < barCount; i++) {
      final x = i * barWidth * 2 + barWidth;
      final heightFactor = amplitude * (1 - (i - barCount / 2).abs() / barCount);
      final barHeight = size.height * 0.1 + size.height * 0.8 * heightFactor;
      canvas.drawLine(
        Offset(x, size.height / 2 - barHeight / 2),
        Offset(x, size.height / 2 + barHeight / 2),
        paint,
      );
    }
  }

  @override
  bool shouldRepaint(WaveformPainter old) => old.amplitude != amplitude;
}
```

#### 触发方式

**长按按钮（MVP 方案）：**
```dart
GestureDetector(
  onLongPressStart: (_) => ref.read(recordingProvider.notifier).start(),
  onLongPressEnd: (_) => ref.read(recordingProvider.notifier).stopAndRecognize(),
  child: const RecordingButton(),
)
```

**悬浮球（Phase 3，Android 专属）：**
- 使用 `flutter_overlay_window` 实现系统级悬浮球
- iOS 不支持系统级悬浮窗，仅支持应用内 `Overlay` Widget
- Android 需申请 `SYSTEM_ALERT_WINDOW` 权限

---

### 3.2 ASR 引擎模块

#### 功能描述

管理多个云端 ASR 引擎，支持运行时切换，提供统一接口，失败时自动回退到下一个可用引擎。

#### 统一引擎接口

```dart
// lib/domain/repositories/asr_repository.dart
abstract class AsrRepository {
  String get engineName;
  bool get isConfigured;
  Future<AsrResult> recognize(String audioFilePath, {String language = 'auto'});
}

// lib/domain/entities/asr_result.dart
class AsrResult {
  final String text;
  final double? confidence;
  final Duration? audioDuration;
  final String engineUsed;
  const AsrResult({
    required this.text,
    this.confidence,
    this.audioDuration,
    required this.engineUsed,
  });
}
```

#### 阿里百炼 Qwen3-ASR 接入

```dart
// lib/data/datasources/remote/alibaba_asr_datasource.dart
class AlibabaAsrDatasource {
  final String apiKey;
  final String model;
  AlibabaAsrDatasource({required this.apiKey, this.model = 'qwen3-asr'});

  Future<String> recognize(String audioFilePath) async {
    final audioBytes = await File(audioFilePath).readAsBytes();
    final base64Audio = base64Encode(audioBytes);
    final response = await http.post(
      Uri.parse('https://dashscope.aliyuncs.com/api/v1/services/audio/asr/transcription'),
      headers: {'Authorization': 'Bearer \$apiKey', 'Content-Type': 'application/json'},
      body: jsonEncode({
        'model': model,
        'input': {'audio': base64Audio, 'format': 'wav'},
        'parameters': {'language_hints': ['zh', 'en']},
      }),
    );
    if (response.statusCode != 200) {
      throw AsrException('阿里百炼 ASR 请求失败: \${response.statusCode}');
    }
    final data = jsonDecode(utf8.decode(response.bodyBytes));
    return data['output']['text'] as String;
  }
}
```

#### 火山引擎 ASR 接入

```dart
// lib/data/datasources/remote/volcengine_asr_datasource.dart
class VolcengineAsrDatasource {
  final String appId;
  final String token;
  final String cluster;
  VolcengineAsrDatasource({
    required this.appId,
    required this.token,
    this.cluster = 'volcengine_input_common',
  });

  Future<String> recognize(String audioFilePath) async {
    final audioBytes = await File(audioFilePath).readAsBytes();
    final base64Audio = base64Encode(audioBytes);
    final response = await http.post(
      Uri.parse('https://openspeech.bytedance.com/api/v1/asr'),
      headers: {'Authorization': 'Bearer; \$token', 'Content-Type': 'application/json'},
      body: jsonEncode({
        'app': {'appid': appId, 'cluster': cluster},
        'audio': {'format': 'wav', 'rate': 16000, 'bits': 16, 'channel': 1,
                  'encoding': 'base64', 'data': base64Audio},
        'request': {'reqid': DateTime.now().millisecondsSinceEpoch.toString()},
      }),
    );
    if (response.statusCode != 200) {
      throw AsrException('火山引擎 ASR 请求失败: \${response.statusCode}');
    }
    final data = jsonDecode(utf8.decode(response.bodyBytes));
    return data['result'][0]['text'] as String;
  }
}
```

#### 引擎管理器（多引擎切换 + 失败回退）

```dart
// lib/data/repositories/asr_repository_impl.dart
class AsrEngineManager implements AsrRepository {
  final List<AsrRepository> _engines;
  int _currentIndex = 0;

  @override String get engineName => 'AsrEngineManager';
  @override bool get isConfigured => _engines.isNotEmpty;

  AsrEngineManager(AsrConfig config) : _engines = _buildEngines(config);

  static List<AsrRepository> _buildEngines(AsrConfig config) => [
    if (config.alibaba.isConfigured) AlibabaAsrRepository(config.alibaba),
    if (config.volcengine.isConfigured) VolcengineAsrRepository(config.volcengine),
    if (config.custom.isConfigured) CustomAsrRepository(config.custom),
  ];

  @override
  Future<AsrResult> recognize(String audioPath, {String language = 'auto'}) async {
    if (_engines.isEmpty) throw AsrException('未配置任何 ASR 引擎');
    for (int i = 0; i < _engines.length; i++) {
      final idx = (_currentIndex + i) % _engines.length;
      try {
        final result = await _engines[idx].recognize(audioPath, language: language);
        _currentIndex = idx;
        return result;
      } catch (e) {
        if (i == _engines.length - 1) rethrow;
      }
    }
    throw AsrException('所有 ASR 引擎均失败');
  }
}
```

#### 本地 ASR 可选方案

| 方案 | 插件 | 优点 | 缺点 | 推荐阶段 |
|------|------|------|------|----------|
| 系统 SpeechRecognizer | `speech_to_text` | 零体积，免费 | 精度低，iOS 需联网 | Phase 2 |
| whisper.cpp | `flutter_whisper` | 高精度，完全离线 | 模型 ~150MB+，首次下载慢 | Phase 3 |
| sherpa-onnx 移植 | 自行封装 FFI | 与桌面版一致 | 需自行编译 .so/.dylib | Phase 3+ |

---

### 3.3 文本处理模块

#### 文本后处理

```dart
// lib/core/utils/text_processor.dart
class TextProcessor {
  static String removeAsrTags(String text) =>
      text.replaceAll(RegExp(r'<\|[^|]+\|>'), '').trim();

  static String removeFillWords(String text, {String language = 'zh'}) {
    if (language == 'zh') {
      const fillWords = ['嗯', '啊', '那个', '就是说', '然后呢', '对对对'];
      var result = text;
      for (final word in fillWords) {
        result = result.replaceAll(RegExp('\$word[，。,.]?'), '');
      }
      return result.trim();
    }
    return text;
  }

  static String addSpaceBetweenCjkAndLatin(String text) {
    var result = text.replaceAllMapped(
      RegExp(r'([一-鿿])([A-Za-z0-9])'),
      (m) => '\${m[1]} \${m[2]}',
    );
    result = result.replaceAllMapped(
      RegExp(r'([A-Za-z0-9])([一-鿿])'),
      (m) => '\${m[1]} \${m[2]}',
    );
    return result;
  }

  static String process(String text, {
    bool removeTagsEnabled = true,
    bool removeFillWordsEnabled = true,
    bool addSpacesEnabled = true,
    String language = 'zh',
  }) {
    var result = text;
    if (removeTagsEnabled) result = removeAsrTags(result);
    if (removeFillWordsEnabled) result = removeFillWords(result, language: language);
    if (addSpacesEnabled) result = addSpaceBetweenCjkAndLatin(result);
    return result;
  }
}
```

#### LLM 纠正（OpenAI 兼容 API）

```dart
// lib/data/datasources/remote/llm_datasource.dart
class LlmDatasource {
  final String apiKey;
  final String baseUrl;
  final String model;

  LlmDatasource({
    required this.apiKey,
    this.baseUrl = 'https://api.openai.com/v1',
    this.model = 'gpt-4o-mini',
  });

  Future<String> correctText(String text) async {
    const systemPrompt = '你是语音识别文本纠错助手，直接输出纠正后的文本，不要添加解释。';
    final response = await http.post(
      Uri.parse('\$baseUrl/chat/completions'),
      headers: {'Authorization': 'Bearer \$apiKey', 'Content-Type': 'application/json'},
      body: jsonEncode({
        'model': model,
        'messages': [
          {'role': 'system', 'content': systemPrompt},
          {'role': 'user', 'content': text},
        ],
        'temperature': 0.1,
        'max_tokens': 1000,
      }),
    );
    if (response.statusCode != 200) {
      throw LlmException('LLM 纠正请求失败: \${response.statusCode}');
    }
    final data = jsonDecode(utf8.decode(response.bodyBytes));
    return data['choices'][0]['message']['content'] as String;
  }
}
```

---

### 3.4 输出模块

#### 复制到剪贴板（flutter/services Clipboard）

```dart
import 'package:flutter/services.dart';

Future<void> copyToClipboard(BuildContext context, String text) async {
  await Clipboard.setData(ClipboardData(text: text));
  if (context.mounted) {
    ScaffoldMessenger.of(context).showSnackBar(
      const SnackBar(
        content: Text('已复制到剪贴板'),
        duration: Duration(seconds: 2),
        behavior: SnackBarBehavior.floating,
      ),
    );
  }
}
```

#### 系统分享（share_plus）

```dart
import 'package:share_plus/share_plus.dart';

Future<void> shareText(String text) async {
  await Share.share(text, subject: 'Voicemore 语音识别结果');
}
```

#### 直接输入文字（平台差异说明）

| 平台 | 方案 | 可行性 | 说明 |
|------|------|--------|------|
| Android | 自定义输入法（IME） | 可行 | InputMethodService + commitText() 注入文字 |
| Android | 无障碍服务 | 可行 | AccessibilityService，需用户手动开启 |
| iOS | 自定义键盘扩展 | 受限 | App Extension 沙盒限制，无法访问网络 |
| iOS | 无障碍 API | 不可行 | iOS 不开放文字注入级别的无障碍 API |

**结论**：MVP 阶段统一使用复制到剪贴板，Android Phase 3 可考虑输入法方案。

---

### 3.5 历史记录模块

#### 本地存储方案对比

| 方案 | 性能 | 类型安全 | 查询能力 | 包大小 | 推荐度 |
|------|------|----------|----------|--------|--------|
| **Isar** | 极高 | 代码生成 | 强大 | ~2MB | 首选 |
| sqflite | 中等 | 手写 SQL | SQL | ~1MB | 备选 |
| Hive | 高 | 代码生成 | 弱 | ~0.5MB | 备选 |
| ObjectBox | 极高 | 代码生成 | 强大 | ~3MB | 备选 |

**选型：Isar** — 纯 Dart 实现性能最优，支持全文搜索，响应式查询天然适配 Riverpod。

#### 数据模型

```dart
// lib/data/models/history_entry_model.dart
import 'package:isar/isar.dart';
part 'history_entry_model.g.dart';

@collection
class HistoryEntryModel {
  Id id = Isar.autoIncrement;

  @Index(type: IndexType.fullText)
  late String text;

  late String engineUsed;
  late DateTime createdAt;
  late int durationMs;
  bool isFavorite = false;
}
```

#### 历史列表 UI（可滑动删除、长按复制）

```dart
class HistoryPage extends ConsumerWidget {
  const HistoryPage({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final historyAsync = ref.watch(historyListProvider);
    return Scaffold(
      appBar: AppBar(title: const Text('历史记录')),
      body: historyAsync.when(
        data: (entries) => ListView.builder(
          itemCount: entries.length,
          itemBuilder: (context, index) {
            final entry = entries[index];
            return Dismissible(
              key: Key(entry.id.toString()),
              direction: DismissDirection.endToStart,
              background: Container(
                color: Colors.red,
                alignment: Alignment.centerRight,
                padding: const EdgeInsets.only(right: 16),
                child: const Icon(Icons.delete, color: Colors.white),
              ),
              onDismissed: (_) =>
                  ref.read(historyListProvider.notifier).delete(entry.id),
              child: HistoryItemTile(entry: entry),
            );
          },
        ),
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (e, _) => Center(child: Text('加载失败: \$e')),
      ),
    );
  }
}
```

---

### 3.6 设置模块

#### 引擎配置（API Key、Endpoint、Model）

```dart
// lib/presentation/pages/settings/asr_settings_page.dart
class AsrSettingsPage extends ConsumerStatefulWidget {
  const AsrSettingsPage({super.key});

  @override
  ConsumerState<AsrSettingsPage> createState() => _AsrSettingsPageState();
}

class _AsrSettingsPageState extends ConsumerState<AsrSettingsPage> {
  final _apiKeyController = TextEditingController();

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('ASR 引擎配置')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          const Text('阿里百炼', style: TextStyle(fontWeight: FontWeight.bold)),
          const SizedBox(height: 8),
          TextField(
            controller: _apiKeyController,
            decoration: const InputDecoration(
              labelText: 'API Key',
              hintText: 'sk-...',
              border: OutlineInputBorder(),
            ),
            obscureText: true,
          ),
          const SizedBox(height: 8),
          DropdownButtonFormField<String>(
            decoration: const InputDecoration(labelText: '模型', border: OutlineInputBorder()),
            items: const [
              DropdownMenuItem(value: 'qwen3-asr', child: Text('Qwen3-ASR')),
              DropdownMenuItem(value: 'paraformer-v2', child: Text('Paraformer-v2')),
            ],
            onChanged: (v) {},
          ),
        ],
      ),
    );
  }
}
```

#### 语言设置（flutter_localizations）

```dart
// lib/app.dart
MaterialApp.router(
  localizationsDelegates: const [
    AppLocalizations.delegate,
    GlobalMaterialLocalizations.delegate,
    GlobalWidgetsLocalizations.delegate,
    GlobalCupertinoLocalizations.delegate,
  ],
  supportedLocales: const [Locale('zh', 'CN'), Locale('en', 'US')],
)
```

---

### 3.7 UI/UX 设计

#### 主界面设计（大圆形录音按钮 + 波形动画）

```dart
// lib/presentation/pages/home/home_page.dart
class HomePage extends ConsumerWidget {
  const HomePage({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final recordingState = ref.watch(recordingProvider);
    return Scaffold(
      backgroundColor: Theme.of(context).colorScheme.surface,
      body: SafeArea(
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            RecordingIndicator(state: recordingState),
            const SizedBox(height: 32),
            if (recordingState == RecordingState.recording)
              const WaveformAnimation()
            else
              const SizedBox(height: 80),
            const SizedBox(height: 48),
            GestureDetector(
              onLongPressStart: (_) => ref.read(recordingProvider.notifier).start(),
              onLongPressEnd: (_) => ref.read(recordingProvider.notifier).stopAndRecognize(),
              child: RecordingButton(state: recordingState),
            ),
            const SizedBox(height: 16),
            Text(_getHintText(recordingState)),
            if (recordingState == RecordingState.done) const ResultCard(),
          ],
        ),
      ),
    );
  }

  String _getHintText(RecordingState state) => switch (state) {
        RecordingState.idle => '长按录音按钮开始录音',
        RecordingState.recording => '松开停止录音',
        RecordingState.processing => '正在识别...',
        RecordingState.done => '识别完成',
        RecordingState.error => '识别失败，请重试',
      };
}
```

#### 录音状态指示器（idle / recording / processing / done）

```dart
class RecordingIndicator extends StatelessWidget {
  final RecordingState state;
  const RecordingIndicator({super.key, required this.state});

  @override
  Widget build(BuildContext context) {
    return AnimatedSwitcher(
      duration: const Duration(milliseconds: 300),
      child: switch (state) {
        RecordingState.idle => const SizedBox.shrink(),
        RecordingState.recording => const _PulsingDot(color: Colors.red),
        RecordingState.processing => const CircularProgressIndicator(),
        RecordingState.done => const Icon(Icons.check_circle, color: Colors.green, size: 32),
        RecordingState.error => const Icon(Icons.error, color: Colors.red, size: 32),
      },
    );
  }
}
```

#### 深色/浅色主题（ThemeData + ColorScheme）

```dart
// lib/app.dart
ThemeData _buildTheme(Brightness brightness) {
  final colorScheme = ColorScheme.fromSeed(
    seedColor: const Color(0xFF6750A4),
    brightness: brightness,
  );
  return ThemeData(
    colorScheme: colorScheme,
    useMaterial3: true,
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        minimumSize: const Size(200, 56),
        shape: const StadiumBorder(),
      ),
    ),
  );
}

MaterialApp.router(
  theme: _buildTheme(Brightness.light),
  darkTheme: _buildTheme(Brightness.dark),
  themeMode: ThemeMode.system,
)
```

---

## 4. 关键技术决策

### 4.1 为什么选择云端 ASR 而非本地模型

| 维度 | 云端 ASR | 本地模型（whisper.cpp） |
|------|----------|------------------------|
| 安装包大小 | 无影响 | +150MB~300MB |
| 识别精度 | 高（持续更新） | 中等（固定版本） |
| 延迟 | 500ms~2s（网络依赖） | 1s~5s（设备性能依赖） |
| 成本 | 按量计费 | 免费 |
| 跨平台一致性 | 完全一致 | 需分别编译 iOS/Android |
| 离线可用 | 否 | 是 |

**结论**：MVP 阶段优先云端 ASR。原因：

1. **包体积**：移动端用户对 App 大小敏感，150MB+ 模型文件严重影响下载转化率
2. **精度**：云端 Qwen3-ASR 等模型持续迭代，精度显著优于本地 whisper-tiny/base
3. **跨平台一致性**：云端 API 无需为 iOS/Android 分别处理 native 编译问题
4. **开发速度**：云端接入 1-2 天，本地模型集成需要 1-2 周

### 4.2 触发方式选择

| 触发方式 | iOS | Android | 用户体验 | 实现难度 |
|----------|-----|---------|----------|----------|
| 长按应用内按钮 | 支持 | 支持 | 良好 | 低 |
| 系统悬浮球 | 不支持 | 支持 | 优秀 | 高 |
| 音量键触发 | 不支持 | 受限 | 优秀 | 极高 |
| 快捷指令（Siri Shortcut） | 支持 | 不支持 | 良好 | 中 |

**各平台限制说明：**
- **iOS**：不允许应用监听全局按键事件，不支持系统级悬浮窗；可通过 Siri Shortcut 触发
- **Android**：支持 `SYSTEM_ALERT_WINDOW` 悬浮窗，但需用户手动授权；音量键监听需要无障碍服务

**结论**：MVP 使用长按按钮，Phase 3 为 Android 添加悬浮球。

### 4.3 状态管理选型理由

| 方案 | 学习曲线 | 编译时安全 | 代码量 | 社区活跃度 |
|------|----------|------------|--------|------------|
| **Riverpod 2.x** | 中 | 高 | 少（代码生成） | 极高 |
| BLoC | 高 | 高 | 多 | 高 |
| Provider | 低 | 低 | 中 | 中 |
| GetX | 低 | 低 | 少 | 中 |

**选择 Riverpod 的核心理由：**
- 录音状态机（idle→recording→processing→done）天然适合 `StateNotifier`
- 多个 Provider 之间的依赖关系（config→engine→recording）用 `ref.watch` 优雅表达
- `AsyncValue` 完美处理 ASR 请求的三态（加载中/成功/失败）

### 4.4 本地存储选型理由

**选择 Isar 的核心理由：**
- **全文搜索**：内置 `IndexType.fullText`，无需额外集成搜索库
- **响应式**：`watchLazy()` 返回 `Stream`，配合 Riverpod `StreamProvider` 实现实时更新
- **性能**：基准测试中比 sqflite 快 5-10 倍（纯 Dart 实现，无 JNI 开销）
- **类型安全**：代码生成消除手写 SQL 的错误风险

---

## 5. Flutter 插件清单

| 插件名 | 最新稳定版 | 用途 |
|--------|-----------|------|
| `flutter_riverpod` | 2.6.1 | 状态管理框架 |
| `riverpod_annotation` | 2.6.1 | Riverpod 代码生成注解 |
| `riverpod_generator` | 2.6.1 | Riverpod 代码生成器（dev） |
| `record` | 5.1.2 | 跨平台录音（16kHz PCM） |
| `permission_handler` | 11.3.1 | 运行时权限申请 |
| `http` | 1.2.2 | HTTP 请求（ASR/LLM API） |
| `isar` | 3.1.0+1 | 高性能本地数据库 |
| `isar_flutter_libs` | 3.1.0+1 | Isar 原生库 |
| `isar_generator` | 3.1.0+1 | Isar 代码生成器（dev） |
| `shared_preferences` | 2.3.2 | 轻量级 KV 存储（配置项） |
| `share_plus` | 10.0.2 | 系统分享 |
| `path_provider` | 2.1.4 | 获取应用目录路径 |
| `go_router` | 14.2.7 | 声明式路由 |
| `flutter_localizations` | SDK 内置 | 国际化支持 |
| `intl` | 0.19.0 | 日期/数字格式化 |
| `build_runner` | 2.4.12 | 代码生成运行器（dev） |
| `freezed` | 2.5.7 | 不可变数据类代码生成（dev） |
| `freezed_annotation` | 2.4.4 | Freezed 注解 |
| `json_serializable` | 6.8.0 | JSON 序列化代码生成（dev） |
| `speech_to_text` | 7.0.0 | 系统 SpeechRecognizer（Phase 2） |
| `flutter_overlay_window` | 0.3.0 | Android 系统悬浮球（Phase 3） |
| `flutter_whisper` | 0.1.0 | whisper.cpp 本地 ASR（Phase 3） |

---

## 6. 项目目录结构

```
voicemore_mobile/
├── android/
│   └── app/src/main/
│       └── AndroidManifest.xml        # 权限声明
├── ios/
│   └── Runner/
│       └── Info.plist                 # 麦克风权限描述
├── lib/
│   ├── main.dart                      # 入口：runApp + ProviderScope
│   ├── app.dart                       # MaterialApp.router + 主题 + 路由
│   ├── core/
│   │   ├── constants/
│   │   │   ├── app_constants.dart
│   │   │   └── api_endpoints.dart
│   │   ├── errors/
│   │   │   ├── exceptions.dart        # AsrException、LlmException 等
│   │   │   └── failures.dart
│   │   └── utils/
│   │       ├── text_processor.dart    # 文本后处理
│   │       ├── audio_utils.dart
│   │       └── logger.dart
│   ├── domain/
│   │   ├── entities/
│   │   │   ├── history_entry.dart
│   │   │   ├── asr_result.dart
│   │   │   └── app_config.dart
│   │   ├── repositories/
│   │   │   ├── asr_repository.dart
│   │   │   ├── history_repository.dart
│   │   │   └── config_repository.dart
│   │   └── usecases/
│   │       ├── record_and_recognize.dart
│   │       ├── get_history.dart
│   │       ├── delete_history.dart
│   │       ├── search_history.dart
│   │       └── correct_text_with_llm.dart
│   ├── data/
│   │   ├── models/
│   │   │   ├── history_entry_model.dart   # Isar @collection
│   │   │   └── app_config_model.dart
│   │   ├── datasources/
│   │   │   ├── local/
│   │   │   │   ├── audio_recorder_datasource.dart
│   │   │   │   ├── isar_history_datasource.dart
│   │   │   │   └── shared_prefs_config_datasource.dart
│   │   │   └── remote/
│   │   │       ├── alibaba_asr_datasource.dart
│   │   │       ├── volcengine_asr_datasource.dart
│   │   │       ├── custom_asr_datasource.dart
│   │   │       └── llm_datasource.dart
│   │   └── repositories/
│   │       ├── asr_repository_impl.dart
│   │       ├── history_repository_impl.dart
│   │       └── config_repository_impl.dart
│   ├── presentation/
│   │   ├── providers/
│   │   │   ├── recording_provider.dart    # 录音状态机 Notifier
│   │   │   ├── asr_engine_provider.dart
│   │   │   ├── history_provider.dart
│   │   │   ├── config_provider.dart
│   │   │   └── amplitude_provider.dart    # 音量流 StreamProvider
│   │   ├── pages/
│   │   │   ├── home/
│   │   │   │   ├── home_page.dart
│   │   │   │   └── home_page_widgets.dart
│   │   │   ├── history/
│   │   │   │   ├── history_page.dart
│   │   │   │   ├── history_item_tile.dart
│   │   │   │   └── history_search_delegate.dart
│   │   │   └── settings/
│   │   │       ├── settings_page.dart
│   │   │       ├── asr_settings_page.dart
│   │   │       ├── llm_settings_page.dart
│   │   │       └── about_page.dart
│   │   └── widgets/
│   │       ├── recording_button.dart      # 大圆形录音按钮
│   │       ├── waveform_animation.dart    # CustomPainter 波形动画
│   │       ├── recording_indicator.dart   # 状态指示器
│   │       └── result_card.dart           # 识别结果卡片
│   └── l10n/
│       ├── app_en.arb
│       └── app_zh.arb
├── test/
│   ├── core/utils/text_processor_test.dart
│   ├── domain/usecases/record_and_recognize_test.dart
│   └── presentation/providers/recording_provider_test.dart
├── pubspec.yaml
├── analysis_options.yaml
└── README.md
```

---

## 7. 开发计划

### Phase 1 MVP（核心录音 + 云端 ASR + 复制输出）

**预估工时：4 周（2 名工程师）**

| 任务 | 工时 | 备注 |
|------|------|------|
| Flutter 项目初始化 + 架构搭建 | 2 天 | 分层架构、路由、主题 |
| 录音模块（权限 + record 插件） | 2 天 | iOS/Android 双端测试 |
| 阿里百炼 ASR 接入 | 2 天 | 含错误处理 |
| 主界面 UI（录音按钮 + 波形动画） | 3 天 | 动画效果打磨 |
| 识别结果展示 + 复制功能 | 1 天 | SnackBar 反馈 |
| 基础设置页（API Key 配置） | 2 天 | SharedPreferences 持久化 |
| 国际化（中/英） | 1 天 | ARB 文件配置 |
| iOS/Android 测试 + Bug 修复 | 3 天 | 真机测试 |
| **合计** | **16 天** | |

### Phase 2（历史记录 + 设置页面 + LLM 纠正）

**预估工时：3 周（2 名工程师）**

| 任务 | 工时 | 备注 |
|------|------|------|
| Isar 数据库集成 + 历史记录 Repository | 2 天 | 含代码生成配置 |
| 历史记录列表 UI（滑动删除、搜索） | 3 天 | 全文搜索 |
| 火山引擎 ASR 接入 | 1 天 | WebSocket 流式 |
| 自定义 API 接入 | 1 天 | OpenAI 兼容格式 |
| LLM 纠正功能 | 2 天 | 含开关配置 |
| 完整设置页面 | 2 天 | 分组 ListView |
| 深色/浅色主题 | 1 天 | Material You |
| 测试 + Bug 修复 | 3 天 | 回归测试 |
| **合计** | **15 天** | |

### Phase 3（本地 ASR + 悬浮球 + 高级功能）

**预估工时：4 周（2 名工程师）**

| 任务 | 工时 | 备注 |
|------|------|------|
| speech_to_text 离线降级集成 | 2 天 | 网络不可用时的备选 |
| Android 悬浮球（flutter_overlay_window） | 4 天 | 权限申请流程 |
| iOS Siri Shortcut 集成 | 3 天 | App Extension |
| whisper.cpp 本地模型集成（可选） | 5 天 | 模型下载管理 |
| Android 输入法方案（可选） | 5 天 | InputMethodService |
| 性能优化 + 内存优化 | 2 天 | 录音内存管理 |
| App Store / Google Play 上架准备 | 3 天 | 隐私政策、截图 |
| **合计** | **24 天** | |

### 里程碑时间线

```mermaid
gantt
    title Voicemore Flutter 移动端开发计划
    dateFormat  YYYY-MM-DD
    section Phase 1 MVP
    项目初始化与架构      :p1a, 2026-05-01, 2d
    录音模块              :p1b, after p1a, 2d
    阿里百炼 ASR 接入     :p1c, after p1a, 2d
    主界面 UI             :p1d, after p1b, 3d
    识别结果与复制        :p1e, after p1d, 1d
    基础设置页            :p1f, after p1c, 2d
    国际化                :p1g, after p1e, 1d
    Phase 1 测试          :p1h, after p1g, 3d
    section Phase 2
    Isar 数据库           :p2a, after p1h, 2d
    历史记录 UI           :p2b, after p2a, 3d
    多引擎 ASR            :p2c, after p1h, 2d
    LLM 纠正              :p2d, after p2c, 2d
    完整设置页            :p2e, after p2b, 2d
    Phase 2 测试          :p2f, after p2e, 3d
    section Phase 3
    离线降级 ASR          :p3a, after p2f, 2d
    Android 悬浮球        :p3b, after p3a, 4d
    iOS Siri Shortcut     :p3c, after p3a, 3d
    上架准备              :p3d, after p3b, 3d
```

---

## 8. 风险与挑战

### 8.1 iOS/Android 平台差异（权限、后台运行）

**权限差异：**
- iOS 权限申请必须提供明确的使用说明（NSMicrophoneUsageDescription），审核严格
- Android 13+ 需要在运行时申请 `READ_MEDIA_AUDIO` 等细粒度权限

**后台运行：**
- iOS：应用进入后台后麦克风访问立即中断（除非开启 `audio` background mode，但 App Store 审核会质疑必要性）
- Android：需要 `FOREGROUND_SERVICE` + `FOREGROUND_SERVICE_MICROPHONE` 才能在通知栏显示时保持录音

**应对策略：** MVP 阶段不支持后台录音，确保应用在前台时功能完整。

### 8.2 麦克风后台权限（iOS 严格限制）

iOS 对后台麦克风有严格限制：
- 需要在 `Info.plist` 声明 `UIBackgroundModes: audio`
- App Store 审核团队会要求解释后台音频的必要性
- 用户可能会对后台录音产生隐私顾虑

**应对策略：**
- MVP 阶段：仅支持前台录音，用户需保持 App 在前台
- Phase 3：评估是否需要后台模式，若需要则准备完整的隐私说明文档

### 8.3 直接输入文字的技术限制

**iOS：**
- `UITextInput` 协议只在当前 App 内有效
- 自定义键盘扩展（Custom Keyboard Extension）在沙盒中运行，无法访问网络（`RequestsOpenAccess` 会触发隐私警告）
- 无法通过无障碍 API 向其他 App 注入文字

**Android：**
- `InputMethodService.commitText()` 可向当前焦点输入框注入文字
- 需要用户在系统设置中手动启用自定义输入法
- 切换输入法的操作体验较差，影响用户转化

**应对策略：** 统一使用剪贴板方案，在 UI 上明确提示"已复制，请手动粘贴"。

### 8.4 本地模型体积问题（whisper.cpp 模型 ~150MB+）

| 模型 | 大小 | 精度（WER） | 推荐场景 |
|------|------|-------------|----------|
| whisper-tiny | ~75MB | 低 | 离线降级 |
| whisper-base | ~142MB | 中 | 基础离线 |
| whisper-small | ~466MB | 高 | 不推荐移动端 |
| whisper-medium | ~1.5GB | 极高 | 不推荐移动端 |

**应对策略：**
- 首次使用时按需下载（On-Demand Resource / 用户授权下载）
- 优先使用云端 ASR，本地模型仅作为离线降级方案
- 考虑使用 `speech_to_text`（系统 SpeechRecognizer）代替，无需额外体积

### 8.5 网络依赖与离线降级策略

```dart
// lib/domain/usecases/record_and_recognize.dart
class RecordAndRecognizeUseCase {
  final AsrRepository cloudAsr;
  final AsrRepository? localAsr; // 可选的本地 ASR

  Future<AsrResult> execute(String audioPath) async {
    // 1. 检查网络连接
    final hasNetwork = await _checkNetworkConnectivity();
    
    if (hasNetwork) {
      try {
        // 2. 优先使用云端 ASR
        return await cloudAsr.recognize(audioPath);
      } catch (e) {
        // 3. 云端失败，尝试本地降级
        if (localAsr != null && localAsr.isConfigured) {
          return await localAsr.recognize(audioPath);
        }
        rethrow;
      }
    } else {
      // 4. 无网络，使用本地 ASR（若已配置）
      if (localAsr != null && localAsr.isConfigured) {
        return await localAsr.recognize(audioPath);
      }
      throw NetworkException('无网络连接且未配置本地 ASR');
    }
  }
}
```

**降级策略优先级：**
1. 云端 ASR（主要方案，需网络）
2. 系统 SpeechRecognizer（`speech_to_text`，iOS 仍需网络）
3. whisper.cpp 本地模型（完全离线，Phase 3 可选）
4. 提示用户"当前无法识别，请检查网络"

---

