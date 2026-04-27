# Voicemore 移动端重构 — 接续提示词

请阅读 `plans/progress.md`、`plans/phase1-go-recognition-server.md`、`plans/phase2-flutter-host-app.md` 了解项目背景和已完成的工作。

## 已完成的工作

### Phase 1: Go 云端 SenseVoice 识别服务 ✅
- `server/` 目录下已有完整的 Go HTTP 服务代码，已在 Windows 上编译通过
- API: `POST /api/v1/recognize`（语音识别）、`GET /api/v1/health`（健康检查）
- 复用了 sherpa-onnx + SenseVoice 模型，支持 Linux/Windows/macOS 三平台

### Phase 2: Flutter 宿主 App 基础架构 ✅（部分）
- `mobile/` 目录下 Flutter 项目已通过 `flutter create` 初始化
- `mobile/lib/` 下所有 Dart 代码已就绪（main.dart、app.dart、screens、services、widgets）
- `mobile/android/.../MainActivity.kt` 已有 MethodChannel 处理代码

## 当前需要立即完成的工作

### Phase 2 收尾（Android 配置修改）

**1. 修改 `mobile/android/app/build.gradle`：**
- 将 `namespace` 从 `"com.voicemore.voicemore"` 改为 `"com.voicemore.app"`
- 将 `applicationId` 从 `"com.voicemore.voicemore"` 改为 `"com.voicemore.app"`
- 将 `minSdk = flutter.minSdkVersion` 改为 `minSdk = 24`

**2. 修改 `mobile/android/app/src/main/AndroidManifest.xml`：**
- 添加权限声明（在 `<manifest>` 标签内，`<application>` 之前）：
  ```xml
  <uses-permission android:name="android.permission.RECORD_AUDIO" />
  <uses-permission android:name="android.permission.INTERNET" />
  ```
- 将 `android:label="voicemore"` 改为 `android:label="Voicemore"`

**3. 修改 `mobile/ios/Runner/Info.plist`：**
- 添加麦克风权限描述：
  ```xml
  <key>NSMicrophoneUsageDescription</key>
  <string>Voicemore 需要麦克风权限来录制语音进行识别</string>
  ```

**4. 执行 `flutter pub get`（在 mobile/ 目录下）确保依赖正确**

### Phase 3: Android 端原生输入法扩展 (Kotlin)
- 在 `mobile/android/` 下用 Kotlin 编写 `InputMethodService`
- 实现极简键盘 UI（录音按钮）
- 按住录音、松开停止并生成 WAV 临时文件
- 通过 HTTP POST 发送到 `POST /api/v1/recognize`
- 拿到结果后通过 `currentInputConnection.commitText()` 上屏
- 在 AndroidManifest.xml 中注册 InputMethodService
- 服务端地址通过 SharedPreferences 从宿主 App 读取

### Phase 4: iOS 端原生键盘扩展 (Swift)
- 创建 Custom Keyboard Extension（UIInputViewController）
- 处理 Allow Full Access 权限
- 实现同样的按住录音、HTTP 上传、文本上屏
- 通过 App Groups + UserDefaults 共享配置

## 协作规则
- 严格按阶段开发，先完成 Phase 2 收尾，再进入 Phase 3，最后 Phase 4
- 每个 Phase 先输出技术方案，确认后再写代码
- 不要一次性输出所有代码
