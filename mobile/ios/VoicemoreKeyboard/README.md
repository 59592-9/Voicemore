# Phase 4: iOS 键盘扩展 — Xcode 集成步骤

## 已准备的文件

```
mobile/ios/VoicemoreKeyboard/
├── KeyboardViewController.swift    ← 键盘扩展主体（Swift）
├── Info.plist                      ← Extension 配置（RequestsOpenAccess=true）
└── VoicemoreKeyboard.entitlements  ← App Groups 权限声明
```

## Xcode 中的操作步骤

### 1. 添加 Keyboard Extension Target

1. 用 Xcode 打开 `mobile/ios/Runner.xcworkspace`
2. 菜单：**File → New → Target**
3. 选择 **Custom Keyboard Extension**，点 Next
4. 填写：
   - Product Name: `VoicemoreKeyboard`
   - Bundle Identifier: `com.voicemore.app.keyboard`
   - Language: **Swift**
5. 点 Finish（提示 Activate scheme 时选 Cancel，保持 Runner scheme）

### 2. 替换自动生成的文件

Xcode 会自动生成 `KeyboardViewController.swift` 和 `Info.plist`，将其内容替换为本仓库 `mobile/ios/VoicemoreKeyboard/` 下的对应文件内容。

### 3. 配置 App Groups Capability

**主 App（Runner target）：**
1. 选中 Runner target → Signing & Capabilities
2. 点 `+` → 搜索 **App Groups** → 添加
3. 点 `+` 添加 group：`group.com.voicemore.app`

**键盘扩展（VoicemoreKeyboard target）：**
1. 重复上述操作，添加相同的 App Groups
2. 将 `VoicemoreKeyboard.entitlements` 设置为该 target 的 entitlements 文件
   （target → Build Settings → Code Signing Entitlements）

### 4. 同步宿主 App 写入服务地址

在 Flutter 的 `SettingsScreen` 保存服务地址时，同时写入 App Groups UserDefaults：

在 `mobile/ios/Runner/AppDelegate.swift` 中添加方法通道处理，
或在 Flutter 侧通过 `MethodChannel` 调用原生代码将 `server_url` 写入：

```swift
UserDefaults(suiteName: "group.com.voicemore.app")?.set(url, forKey: "server_url")
```

### 5. 构建与测试

```bash
# 在 mobile/ 目录下
flutter build ios --debug
```

在真机（iPhone）上：
1. 设置 → 通用 → 键盘 → 键盘 → 添加新键盘 → Voicemore 键盘
2. 允许完全访问（Full Access）
3. 在任意文本框切换到 Voicemore 键盘，按住麦克风按钮测试

## 注意事项

- iOS 键盘扩展**必须**开启 Allow Full Access 才能使用网络（HTTP 请求）
- 测试时需要真机，模拟器不支持麦克风
- 确保手机与识别服务器在同一局域网，或服务器有公网地址
- HTTP（非 HTTPS）需要在主 App 的 `Info.plist` 中配置 `NSAppTransportSecurity`
