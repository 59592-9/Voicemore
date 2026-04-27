# Phase 2: Flutter 宿主 App 基础架构 — 技术方案

> 状态: 待确认 | 日期: 2026-04-24

## 1. 概述

Flutter 宿主 App 是用户安装到手机上的主应用。它的职责是：
1. **权限管理**：请求麦克风录音权限（Android + iOS）
2. **键盘服务引导**：引导用户前往系统设置开启自定义键盘
3. **设置界面**：服务端地址配置、语言偏好等
4. **关于页面**：版本信息、使用说明

键盘扩展本身（录音 UI、音频采集、HTTP 上传、文本上屏）在 Phase 3 & 4 中用原生代码实现。

## 2. 前置环境要求

### 2.1 Flutter SDK
```bash
# Windows 安装（推荐使用 Git clone 方式）
git clone https://github.com/flutter/flutter.git -b stable C:\flutter
# 将 C:\flutter\bin 添加到 PATH
flutter doctor
```

### 2.2 Android 开发环境
- **Android Studio** 或 **Android SDK CLI tools**
- **Android SDK 34+**（targetSdkVersion）
- **Kotlin 1.9+**

### 2.3 iOS 开发环境（macOS 上）
- **Xcode 15+**
- **CocoaPods**

## 3. 项目结构设计

```
mobile/
├── pubspec.yaml                          # Flutter 依赖
├── lib/
│   ├── main.dart                         # App 入口
│   ├── app.dart                          # MaterialApp 配置、路由
│   ├── config/
│   │   └── app_config.dart               # 服务端 URL、App 常量
│   ├── screens/
│   │   ├── home_screen.dart              # 主页：状态总览 + 快捷操作
│   │   ├── setup_screen.dart             # 首次引导：权限 + 键盘开启
│   │   └── settings_screen.dart          # 设置页：服务端地址、语言
│   ├── widgets/
│   │   ├── permission_card.dart          # 麦克风权限状态卡片
│   │   ├── keyboard_setup_card.dart      # 键盘开启引导卡片
│   │   └── server_status_card.dart       # 服务端连接状态卡片
│   └── services/
│       ├── permission_service.dart       # 权限请求封装
│       └── keyboard_service.dart         # 检查键盘是否已启用（MethodChannel）
└── android/
│   └── app/src/main/
│       ├── AndroidManifest.xml           # 声明 InputMethodService
│       └── kotlin/.../
│           └── VoicemoreIME.kt           # Phase 3 实现
└── ios/
    └── VoicemoreKeyboard/                # Phase 4 实现
        └── KeyboardViewController.swift
```

## 4. 核心功能设计

### 4.1 首次启动引导流程

```mermaid
graph TD
    A[启动 App] --> B{麦克风权限?}
    B -->|未授权| C[显示权限请求卡片]
    C --> D[点击授权 → 系统弹窗]
    D --> E{授权成功?}
    E -->|否| F[显示引导去设置页手动开启]
    E -->|是| G{键盘已启用?}
    B -->|已授权| G
    G -->|否| H[显示键盘开启引导]
    H --> I[点击 → 跳转系统键盘设置]
    I --> J[用户开启 Voicemore 键盘]
    J --> K[返回 App → 检测到已开启]
    G -->|是| L[进入主页 ✅]
    K --> L
```

### 4.2 Android 权限和键盘引导

**麦克风权限：**
- 使用 `permission_handler` 包请求 `Permission.microphone`
- Android 13+ 需要 `RECORD_AUDIO` 运行时权限

**键盘启用检测：**
- 通过 `MethodChannel` 调用原生代码
- Android 端读取 `Settings.Secure.ENABLED_INPUT_METHODS` 判断键盘是否已启用
- 跳转到 `Settings.ACTION_INPUT_METHOD_SETTINGS`

### 4.3 iOS 权限和键盘引导

**麦克风权限：**
- `Info.plist` 中添加 `NSMicrophoneUsageDescription`
- 使用 `permission_handler` 统一请求

**键盘启用检测：**
- iOS 无法直接检测第三方键盘是否已启用
- 引导用户：设置 → 通用 → 键盘 → 添加新键盘 → Voicemore
- 提醒用户开启 "Allow Full Access"（Phase 4 中 HTTP 请求需要）

### 4.4 服务端连接检测

```dart
// 通过 GET /api/v1/health 检查服务端状态
Future<bool> checkServerHealth(String baseUrl) async {
  try {
    final response = await http.get(
      Uri.parse('$baseUrl/api/v1/health'),
    ).timeout(Duration(seconds: 5));
    final body = jsonDecode(response.body);
    return body['code'] == 0 && body['data']['model_loaded'] == true;
  } catch (_) {
    return false;
  }
}
```

## 5. Flutter 依赖清单

```yaml
dependencies:
  flutter:
    sdk: flutter
  
  # UI
  cupertino_icons: ^1.0.8
  
  # 权限
  permission_handler: ^11.3.0
  
  # 网络
  http: ^1.2.0
  
  # 本地存储（保存配置）
  shared_preferences: ^2.3.0
  
  # 状态管理
  provider: ^6.1.0

dev_dependencies:
  flutter_test:
    sdk: flutter
  flutter_lints: ^4.0.0
```

## 6. 关键接口定义

### 6.1 Flutter ↔ Android 原生通信（MethodChannel）

```dart
// Channel 名称
const kMethodChannel = 'com.voicemore.app/keyboard';

// Flutter → Native 方法
'isKeyboardEnabled'     // 返回 bool：Voicemore 键盘是否已启用
'openKeyboardSettings'  // 跳转到系统输入法设置
'getServerUrl'          // 获取当前服务端 URL（键盘扩展也需要）
'setServerUrl'          // 保存服务端 URL
```

### 6.2 数据共享（App ↔ 键盘扩展）

**Android：** 使用 `SharedPreferences`，键盘扩展通过 `context.createDeviceProtectedStorageContext()` 读取
**iOS：** 使用 `App Groups` + `UserDefaults(suiteName:)` 共享

| Key | Type | 说明 |
|-----|------|------|
| `server_url` | String | 识别服务端地址，如 `http://192.168.1.100:8080` |
| `language` | String | 语言偏好：`auto`, `zh`, `en` 等 |

## 7. UI 设计概要

### 7.1 主页（HomeScreen）

```
┌─────────────────────────────┐
│        Voicemore             │
│     语音输入法               │
├─────────────────────────────┤
│ ┌─────────────────────────┐ │
│ │ 🎤 麦克风权限            │ │
│ │ ✅ 已授权                │ │
│ └─────────────────────────┘ │
│ ┌─────────────────────────┐ │
│ │ ⌨️ 键盘服务              │ │
│ │ ❌ 未启用 → [去开启]     │ │
│ └─────────────────────────┘ │
│ ┌─────────────────────────┐ │
│ │ 🌐 服务端连接            │ │
│ │ ✅ 已连接 (192.168.1.1) │ │
│ └─────────────────────────┘ │
│                             │
│      [进入设置]              │
└─────────────────────────────┘
```

### 7.2 设置页（SettingsScreen）

- 服务端地址输入框（带测试连接按钮）
- 识别语言选择
- 关于信息

## 8. 待确认事项

1. **App 名称和包名**：建议 Android 包名 `com.voicemore.app`，iOS Bundle ID `com.voicemore.app`，是否同意？
2. **Flutter 项目目录**：放在 `mobile/` 目录下，还是其他名称？
3. **UI 风格**：使用 Material 3 默认主题，主色调是否沿用桌面版的配色？
4. **最低系统版本**：Android minSdkVersion 24 (Android 7.0)、iOS 15.0，是否可接受？
