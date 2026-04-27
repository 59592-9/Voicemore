# Voicemore Mobile - Flutter 宿主 App

## 项目初始化

由于 Flutter 项目需要完整的 Android/iOS 脚手架文件（build.gradle、Xcode 工程等），
请按以下步骤操作：

### 1. 安装 Flutter SDK

```bash
# Windows - 使用 Git clone
git clone https://github.com/flutter/flutter.git -b stable C:\flutter

# 将 C:\flutter\bin 添加到系统 PATH
# 验证安装
flutter doctor
```

### 2. 生成完整项目

```bash
# 在仓库根目录下执行
# 先备份已有的 Dart 代码
move mobile\lib mobile\lib_backup
move mobile\pubspec.yaml mobile\pubspec_backup.yaml

# 用 Flutter 创建项目（会生成完整的 android/ 和 ios/ 脚手架）
flutter create --org com.voicemore --project-name voicemore --platforms android,ios mobile

# 恢复我们的代码（覆盖生成的默认文件）
rmdir /s /q mobile\lib
move mobile\lib_backup mobile\lib
del mobile\pubspec.yaml
move mobile\pubspec_backup.yaml mobile\pubspec.yaml

# 恢复 Android 原生 MethodChannel 代码
# MainActivity.kt 已经在 mobile\android\app\src\main\kotlin\com\voicemore\app\
# flutter create 会生成同路径的 MainActivity.kt，我们的文件会自动覆盖

# 安装依赖
cd mobile
flutter pub get
```

### 3. 配置 Android

编辑 `mobile/android/app/build.gradle`，确保：

```groovy
android {
    compileSdkVersion 34
    
    defaultConfig {
        applicationId "com.voicemore.app"
        minSdkVersion 24
        targetSdkVersion 34
    }
}
```

在 `mobile/android/app/src/main/AndroidManifest.xml` 中添加权限：

```xml
<uses-permission android:name="android.permission.RECORD_AUDIO" />
<uses-permission android:name="android.permission.INTERNET" />
```

### 4. 配置 iOS

编辑 `mobile/ios/Runner/Info.plist`，添加：

```xml
<key>NSMicrophoneUsageDescription</key>
<string>Voicemore 需要麦克风权限来录制语音进行识别</string>
```

### 5. 运行

```bash
cd mobile

# Android
flutter run -d android

# iOS (需要 macOS + Xcode)
flutter run -d ios
```

## 项目结构

```
mobile/
├── pubspec.yaml                    # Flutter 依赖配置
├── lib/
│   ├── main.dart                   # App 入口 + Provider 注入
│   ├── app.dart                    # MaterialApp 配置（Material 3 主题）
│   ├── config/
│   │   └── app_config.dart         # 服务端 URL、常量、语言列表
│   ├── screens/
│   │   ├── home_screen.dart        # 主页：权限/键盘/服务端状态卡片
│   │   └── settings_screen.dart    # 设置：服务端地址、语言选择、关于
│   ├── widgets/
│   │   ├── permission_card.dart    # 麦克风权限状态卡片
│   │   ├── keyboard_setup_card.dart # 键盘开启引导卡片
│   │   └── server_status_card.dart  # 服务端连接状态卡片
│   └── services/
│       ├── permission_service.dart  # 麦克风权限请求（permission_handler）
│       └── keyboard_service.dart    # 键盘启用检测（MethodChannel）
└── android/app/src/main/kotlin/com/voicemore/app/
    └── MainActivity.kt             # Android MethodChannel 处理
```

## 功能说明

- **麦克风权限请求**：使用 `permission_handler` 包，支持 Android/iOS 统一 API
- **键盘服务引导**：Android 通过 MethodChannel 读取 `ENABLED_INPUT_METHODS`；iOS 引导用户手动操作
- **服务端连接检测**：调用 `GET /api/v1/health` 检查后端状态
- **设置页**：服务端地址配置（带测试连接按钮）、识别语言选择
- **状态管理**：使用 `provider` 包

## 下一步

- **Phase 3**：在 `mobile/android/` 下添加 Kotlin InputMethodService（键盘录音 UI + HTTP 上传）
- **Phase 4**：在 `mobile/ios/` 下添加 Swift UIInputViewController（键盘扩展）
