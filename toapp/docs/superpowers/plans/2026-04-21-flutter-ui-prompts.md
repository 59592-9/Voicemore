# Voicemore Flutter 移动端 UI 设计提示词

> 适用模型：Midjourney / DALL-E 3 / Stable Diffusion / Figma AI
> 风格基准：Material You 3，深色/浅色双主题，iOS + Android 双平台

---

## 通用风格说明（所有页面共用）

```
Design a mobile app UI screen for "Voicemore" - a voice-to-text app.
Style: Material You 3 (Material Design 3), clean and modern.
Color scheme: Primary purple (#6750A4), surface white/dark.
Font: Google Sans / Noto Sans CJK.
Platform: iOS and Android dual design.
Screen size: 390x844pt (iPhone 15 Pro equivalent).
Include both light and dark mode variants.
UI elements: rounded corners (16dp), subtle shadows, smooth gradients.
Language: Chinese UI labels with English subtitles.
```

---

## 页面 1：主页 - 空闲状态（Home - Idle）

### 英文提示词（推荐用于 Midjourney/DALL-E）

```
Design a mobile app home screen for a voice-to-text app called "Voicemore".

Layout (top to bottom):
1. Top app bar: hamburger menu icon on left, "Voicemore" title center, settings gear icon on right
2. Engine selector: a pill-shaped dropdown button showing "阿里百炼 ▼" (Alibaba ASR engine name)
3. Waveform area (center): a flat horizontal line showing idle/silent state, subtle gray color
4. Large circular record button (120dp diameter): centered, purple gradient fill (#6750A4 to #9C27B0), white microphone icon inside, subtle glow effect
5. Hint text below button: "长按按钮开始录音" (Long press to start recording)
6. Bottom navigation bar: three tabs - Home (house icon, selected/highlighted), History (list icon), Settings (gear icon)

Style: Material You 3, clean white background, purple accent color, rounded corners everywhere.
Mood: Simple, professional, inviting.
Show light mode version.
```

### 中文提示词

```
设计一个语音转文字 App "Voicemore" 的主页界面（空闲状态）：

布局从上到下：
1. 顶部导航栏：左侧汉堡菜单图标，中间 "Voicemore" 标题，右侧设置齿轮图标
2. 引擎选择器：胶囊形下拉按钮，显示 "阿里百炼 ▼"
3. 波形区域（居中）：一条水平静态线，表示静音/空闲状态，浅灰色
4. 大圆形录音按钮（直径 120dp）：居中，紫色渐变填充，白色麦克风图标，轻微发光效果
5. 按钮下方提示文字："长按按钮开始录音"
6. 底部导航栏：主页（选中高亮）、历史记录、设置

风格：Material You 3，白色背景，紫色主色调，圆角设计，简洁专业。
```

---

## 页面 2：主页 - 录音中状态（Home - Recording）

### 英文提示词

```
Design the recording state of "Voicemore" voice-to-text app home screen.

Layout:
1. Top app bar: same as idle state
2. Recording indicator: small pulsing red dot with text "录音中..." (Recording...) on the left
3. Engine selector: same pill-shaped dropdown
4. Waveform animation area: dynamic audio waveform bars, multiple vertical bars of varying heights, animated/vibrating appearance, purple/violet color, showing active audio input
5. Large circular record button: now RED (#B00020), with a white square STOP icon inside (not microphone), pulsing animation ring around it
6. Hint text: "松开停止录音" (Release to stop recording)
7. Bottom navigation bar: same as idle

The waveform should look like: ▁▂▄▆█▇▅▃▂▁▂▄▇█▆▄▂▁ - bars of different heights showing audio activity.
Style: Material You 3, energetic red accent for recording state, purple waveform.
```

### 中文提示词

```
设计 "Voicemore" App 主页的录音中状态：

1. 顶部导航栏不变
2. 左上角显示红色脉冲圆点 + "录音中..." 文字
3. 引擎选择器不变
4. 波形动画区域：多个高度不一的竖条，模拟实时音频波形，紫色/蓝紫色，有动感
5. 大圆形按钮变为红色，图标变为白色方块（停止图标），周围有脉冲光环动画
6. 提示文字变为："松开停止录音"
7. 底部导航栏不变

整体氛围：活跃、动感，红色表示正在录音的紧迫感。
```

---

## 页面 3：主页 - 识别中状态（Home - Processing）

### 英文提示词

```
Design the processing/loading state of "Voicemore" voice-to-text app.

Layout:
1. Top app bar: same
2. Center area: three animated loading dots "· · ·" with text "正在识别中..." (Recognizing...) below
3. Engine selector: grayed out / disabled appearance
4. Large circular button: grayed out (#9E9E9E), showing three dots loading indicator inside
5. Hint text: "正在识别..." (Processing...)
6. Bottom navigation bar: same

Style: Muted colors indicating waiting state, subtle loading animation, Material You 3.
The overall feel should be "please wait" - calm and patient.
```

---

## 页面 4：主页 - 识别完成状态（Home - Done）

### 英文提示词

```
Design the completed recognition state of "Voicemore" voice-to-text app.

Layout:
1. Top app bar: same
2. Success indicator: green checkmark icon with text "✓ 识别完成" (Recognition complete)
3. Result card (prominent, takes up middle section):
   - White card with rounded corners (16dp), subtle shadow
   - Title: "识别结果" (Recognition Result)
   - Body text: "今天下午三点开会，记得提前准备好 PPT 材料。" (Chinese text example)
   - Two action buttons at bottom of card:
     * Primary: "📋 复制" (Copy) - filled purple button
     * Secondary: "分享" (Share) - outlined button
4. Large circular record button: back to normal purple/idle state with microphone icon
5. Hint text: "长按继续录音" (Long press to continue)
6. Bottom navigation bar: same

Style: Clean result display, the card should feel like a "success" moment - green accent for the checkmark, purple for action buttons.
```

---

## 页面 5：历史记录页（History Page）

### 英文提示词

```
Design the history/records page of "Voicemore" voice-to-text app.

Layout:
1. Top app bar: back arrow on left, "历史记录" (History) title center, search icon (magnifying glass) on right
2. List of history items (3-4 visible):
   Each item is a card with:
   - Main text: 2-3 lines of Chinese text (voice recognition results)
   - Subtitle: engine name + relative time (e.g., "阿里百炼 · 2分钟前")
   - Subtle divider between items
3. Swipe-to-delete hint: one item shown in mid-swipe state, revealing red delete button on the right
4. Bottom navigation bar: History tab selected/highlighted

Item examples:
- "今天下午三点开会，记得提前准备好 PPT 材料。" - 阿里百炼 · 2分钟前
- "帮我订一张明天去上海的高铁票，早上八点出发" - 阿里百炼 · 1小时前
- "这个方案我觉得可以再优化一下，主要是性能这块" - 火山引擎 · 昨天

Style: Clean list design, Material You 3 cards, subtle shadows, swipe gesture affordance.
```

---

## 页面 6：历史记录 - 搜索状态（History - Search）

### 英文提示词

```
Design the search state of the history page in "Voicemore" app.

Layout:
1. Top area: expanded search bar (full width), with search icon on left, text cursor blinking, "X" clear button on right
2. Search query shown: "开会" (meeting)
3. Results list: 2 items matching the search query
   - Matching keyword "开会" highlighted in purple/bold within the text
   - Same card style as history list
4. Keyboard visible at bottom (standard iOS/Android keyboard)

Style: Search-focused UI, highlighted keywords, Material You 3.
```

---

## 页面 7：设置主页（Settings Page）

### 英文提示词

```
Design the settings page of "Voicemore" voice-to-text app.

Layout:
1. Top app bar: back arrow, "设置" (Settings) title
2. Grouped settings list with section headers:

Section "语音识别" (Voice Recognition):
- Row: microphone icon + "ASR 引擎配置" (ASR Engine Config) + right chevron arrow
- Row: speaker icon + "音频预处理" (Audio Preprocessing) + toggle switch (ON state, purple)

Section "文本处理" (Text Processing):
- Row: sparkle icon + "LLM 纠正配置" (LLM Correction Config) + right chevron
- Row: "去除填充词" (Remove filler words) + toggle switch (ON)
- Row: "中英文空格" (CJK-Latin spacing) + toggle switch (ON)

Section "通用" (General):
- Row: globe icon + "语言" (Language) + "跟随系统" (Follow system) subtitle + right chevron
- Row: palette icon + "外观" (Appearance) + "跟随系统" subtitle + right chevron
- Row: info icon + "关于" (About) + right chevron

Style: iOS-style grouped settings with Material You 3 aesthetics, section headers in small caps, toggle switches in purple.
```

---

## 页面 8：ASR 引擎配置页（ASR Engine Settings）

### 英文提示词

```
Design the ASR engine configuration page of "Voicemore" app.

Layout:
1. Top app bar: back arrow, "ASR 引擎配置" (ASR Engine Config) title
2. Engine selection section:
   - Radio button group with 3 options:
     * ● 阿里百炼 (Alibaba, selected - filled purple radio)
     * ○ 火山引擎 (Volcengine)
     * ○ 自定义 API (Custom API)
3. Configuration form for selected engine (阿里百炼):
   - Label: "API Key"
   - Text field: shows "sk-••••••••••" (masked/password style), with eye icon to reveal
   - Label: "模型" (Model)
   - Dropdown: "Qwen3-ASR ▼"
   - Test button: outlined button "🔗 测试连接" (Test Connection)
4. Bottom: filled primary button "保存配置" (Save Config)

Style: Form-focused design, Material You 3 text fields with outlined style, purple accents.
```

---

## 页面 9：LLM 纠正配置页（LLM Settings）

### 英文提示词

```
Design the LLM correction configuration page of "Voicemore" app.

Layout:
1. Top app bar: back arrow, "LLM 纠正配置" (LLM Correction Config) title
2. Enable toggle section:
   - Row: "自动纠正识别结果" (Auto-correct recognition results) + toggle switch (ON, purple)
3. API configuration form:
   - Label: "API Base URL"
   - Text field: "https://api.openai.com/v1"
   - Label: "API Key"
   - Text field: "sk-••••••••••" (masked)
   - Label: "模型" (Model)
   - Dropdown: "gpt-4o-mini ▼"
4. System prompt section:
   - Label: "纠正提示词" (Correction Prompt)
   - Multi-line text area: "你是语音识别文本纠错助手，请直接输出纠正后的文本，不要添加任何解释。"
5. Bottom: filled primary button "保存配置" (Save Config)

Style: Form design with multi-line text area, Material You 3, purple accents.
```

---

## 页面 10：关于页面（About Page）

### 英文提示词

```
Design the "About" page of "Voicemore" voice-to-text app.

Layout:
1. Top app bar: back arrow, "关于" (About) title
2. App branding section (centered):
   - App icon: rounded square with purple gradient, white "V" letter or microphone icon
   - App name: "Voicemore" in large bold text
   - Version: "v1.0.0" in gray subtitle
   - Tagline: "语音转文字，随时随地" (Voice to text, anytime anywhere)
3. Divider line
4. Links list:
   - "📄 隐私政策" (Privacy Policy) + right chevron
   - "📋 用户协议" (Terms of Service) + right chevron
   - "⭐ 给我们评分" (Rate Us) + right chevron
   - "💬 意见反馈" (Feedback) + right chevron
5. Footer: "© 2026 Voicemore Team" in small gray text

Style: Clean, minimal, centered branding, Material You 3 list items.
```

---

## 页面 11：权限申请引导页（Permission Guide）

### 英文提示词

```
Design an in-app permission request guidance screen for "Voicemore" app.

This appears when microphone permission is denied and user needs to go to system settings.

Layout:
1. Large microphone icon (outlined, purple) centered in upper half
2. Title: "需要麦克风权限" (Microphone Permission Required) - bold, large
3. Description text: "请前往系统设置开启麦克风权限，才能使用语音录入功能" (Please go to system settings to enable microphone permission)
4. Two buttons:
   - Secondary: "取消" (Cancel) - outlined button
   - Primary: "去设置" (Go to Settings) - filled purple button
5. Background: semi-transparent overlay on blurred app background (modal dialog style)

Style: Modal dialog, centered content, clear call-to-action, Material You 3.
```

---

## 完整 App 流程图提示词（用于生成流程展示图）

### 英文提示词

```
Create a mobile app UI flow diagram for "Voicemore" voice-to-text app showing all screens connected with arrows.

Screens to include (arranged in a logical flow):
1. Home (Idle) → [long press] → Home (Recording) → [release] → Home (Processing) → [success] → Home (Done)
2. Home → [tap history tab] → History List → [tap search] → History Search
3. Home → [tap settings tab] → Settings → [tap ASR config] → ASR Settings
4. Settings → [tap LLM config] → LLM Settings
5. Settings → [tap about] → About Page
6. Home (first launch) → Permission Dialog → [denied] → Permission Guide

Show each screen as a small mobile phone mockup with the UI visible inside.
Connect screens with labeled arrows showing the user interaction.
Style: Clean flowchart with phone mockups, purple color scheme, white background.
```

---

## Figma 设计规范提示词

```
Create a Figma design system specification for "Voicemore" mobile app:

Color Tokens:
- Primary: #6750A4 (Purple)
- On Primary: #FFFFFF
- Primary Container: #EADDFF
- Secondary: #625B71
- Surface: #FFFBFE (Light) / #1C1B1F (Dark)
- Error: #B3261E

Typography:
- Display Large: Google Sans 57sp
- Headline Medium: Google Sans 28sp
- Body Large: Noto Sans CJK 16sp
- Label Medium: Google Sans 12sp

Components needed:
1. RecordButton - circular, 120dp, states: idle/recording/processing/done
2. WaveformView - horizontal bar chart, animated
3. ResultCard - rounded card with text + action buttons
4. HistoryItem - list tile with text + metadata + swipe actions
5. EngineSelector - pill-shaped dropdown
6. SettingsRow - icon + title + optional subtitle + optional toggle/chevron
7. BottomNavBar - 3 tabs: Home/History/Settings

Spacing: 8dp grid system
Border radius: 4dp (small), 8dp (medium), 16dp (large), 28dp (extra large / pill)
```

---

*使用说明：*
- 将上述提示词复制到对应 AI 绘图工具中
- Midjourney 建议在提示词末尾加 `--ar 9:19 --style raw --v 6`
- DALL-E 3 可直接使用中文或英文提示词
- Stable Diffusion 建议使用英文提示词，并添加 `mobile UI, app design, flat design, vector style`
- Figma AI 可使用规范提示词直接生成组件


---

## 悬浮按钮场景设计提示词（Floating Voice Button）

> 核心交互逻辑：悬浮按钮平时半隐藏在屏幕边缘，点击展开，长按触发录音，松开后识别结果显示在当前输入框上方的气泡中。

---

### 场景说明

用户在使用任意 App（如微信、备忘录、浏览器搜索框）时，Voicemore 的悬浮按钮始终浮在屏幕上方。用户长按悬浮按钮进行录音，松开后识别结果以气泡形式弹出，用户点击气泡即可将文字插入当前输入框。

---

### 页面 12：悬浮按钮 - 收起状态（Floating Button - Collapsed）

#### 英文提示词

```
Design a mobile screen showing a third-party app (like WeChat chat interface) with a floating voice button overlay from "Voicemore" app.

Background: A typical WeChat-like chat conversation screen with message bubbles, showing a text input bar at the bottom with keyboard.

Floating button (the key element):
- Position: right edge of screen, vertically centered (or lower-right area)
- Appearance: a small semi-transparent pill/tab shape, half-hidden behind the right edge of the screen
- Only the LEFT half of the button is visible, peeking out from the right edge
- The visible portion shows a small purple microphone icon
- The button has a subtle shadow and frosted glass effect
- Size when collapsed: about 48x48dp, half-visible (24dp showing)

The overall effect: user can see a small purple microphone tab peeking from the right edge, indicating the voice button is available but not intrusive.

Style: Material You 3, purple accent (#6750A4), frosted glass effect, the background app should look realistic but slightly blurred to emphasize the floating button.
Aspect ratio: 9:19 (mobile portrait)
```

#### 中文提示词

```
设计一个手机屏幕，展示第三方 App（如微信聊天界面）上叠加了 Voicemore 悬浮语音按钮的场景。

背景：典型的微信聊天界面，有消息气泡，底部有文字输入框和键盘。

悬浮按钮（核心元素）：
- 位置：屏幕右侧边缘，垂直居中偏下
- 外观：半透明胶囊形/标签形，半隐藏在屏幕右边缘后面
- 只有按钮的左半部分可见，从右边缘探出来
- 可见部分显示一个小的紫色麦克风图标
- 按钮有轻微阴影和磨砂玻璃效果
- 收起时尺寸约 48x48dp，只显示一半（24dp 可见）

整体效果：用户能看到右边缘探出的小紫色麦克风标签，表示语音按钮可用但不打扰。

风格：Material You 3，紫色主色调，磨砂玻璃效果，背景 App 略微模糊以突出悬浮按钮。
```

---

### 页面 13：悬浮按钮 - 展开状态（Floating Button - Expanded）

#### 英文提示词

```
Design a mobile screen showing the expanded state of Voicemore floating voice button.

Background: Same WeChat-like chat interface, slightly dimmed/blurred.

Floating button - EXPANDED state:
- The button has slid out from the right edge and is now fully visible
- Shape: a rounded rectangle pill, about 56x56dp
- Position: right side of screen, floating above the keyboard
- Appearance: solid purple (#6750A4) circular button with white microphone icon
- Around the button: a subtle ripple/pulse animation ring (lighter purple)
- Below the button: small label text "长按录音" (Long press to record)
- Optional: a small "X" or collapse arrow to hide the button again

The button should look inviting and clearly indicate "tap and hold to record".

Style: Material You 3, purple gradient button, white icon, subtle glow effect, floating above content.
```

#### 中文提示词

```
设计 Voicemore 悬浮语音按钮展开状态的手机屏幕。

背景：同样的微信聊天界面，略微变暗/模糊。

悬浮按钮 - 展开状态：
- 按钮从右边缘滑出，现在完全可见
- 形状：圆形，直径约 56dp
- 位置：屏幕右侧，悬浮在键盘上方
- 外观：实心紫色（#6750A4）圆形按钮，白色麦克风图标
- 按钮周围：轻微的脉冲动画光环（浅紫色）
- 按钮下方：小标签文字"长按录音"
- 可选：右上角小"×"按钮用于收起

按钮应该看起来友好，清晰表示"长按开始录音"。

风格：Material You 3，紫色渐变按钮，白色图标，轻微发光效果，悬浮在内容上方。
```

---

### 页面 14：悬浮按钮 - 长按录音中（Floating Button - Recording）

#### 英文提示词

```
Design a mobile screen showing the Voicemore floating button in active RECORDING state.

Background: WeChat chat interface, dimmed overlay (semi-transparent dark layer over the background).

Floating button - RECORDING state:
- The circular button is now RED (#B00020) or deep red
- Button size slightly larger (pulsing animation, 64dp)
- White SQUARE stop icon inside (not microphone)
- Multiple concentric ripple rings expanding outward from the button (red/pink colors)
- The rings animate outward to show audio is being captured

Recording feedback overlay (appears above the button):
- A horizontal waveform visualization: animated bars showing audio input
  Example: ▁▃▅▇█▆▄▂▁▃▆█▇▅▃▁
- Duration timer: "0:03" showing recording duration
- Text: "录音中，松开停止" (Recording, release to stop)
- Background: dark semi-transparent pill/card shape

The overall feel: urgent, active, clearly showing "recording in progress".

Style: Red accent for recording state, animated waveform, Material You 3.
```

#### 中文提示词

```
设计 Voicemore 悬浮按钮处于录音中状态的手机屏幕。

背景：微信聊天界面，有半透明深色遮罩层。

悬浮按钮 - 录音中状态：
- 圆形按钮变为红色（#B00020）
- 按钮尺寸略微放大（脉冲动画，64dp）
- 内部图标变为白色方块（停止图标）
- 多个同心涟漪圆环从按钮向外扩散（红色/粉色）
- 圆环动画向外扩展，表示正在捕获音频

录音反馈浮层（出现在按钮上方）：
- 水平波形可视化：动态柱状图显示音频输入
  示例：▁▃▅▇█▆▄▂▁▃▆█▇▅▃▁
- 计时器："0:03" 显示录音时长
- 文字："录音中，松开停止"
- 背景：深色半透明胶囊形卡片

整体感觉：紧迫、活跃，清晰表示"正在录音"。

风格：红色表示录音状态，动态波形，Material You 3。
```

---

### 页面 15：悬浮按钮 - 识别结果气泡（Result Bubble）

#### 英文提示词

```
Design a mobile screen showing the Voicemore floating button after successful voice recognition, displaying the result in a bubble above the input field.

Background: WeChat chat interface with text input bar visible at bottom, keyboard shown.

Result bubble (the key element):
- Position: floating above the text input bar, centered horizontally
- Shape: rounded rectangle card with a small downward-pointing triangle/arrow at the bottom (like a speech bubble pointing to the input field)
- Background: white card with subtle shadow (light mode) or dark card (dark mode)
- Content:
  * Recognized text: "今天下午三点开会，记得提前准备好 PPT 材料。"
  * Two action buttons in a row:
    - "✓ 插入" (Insert) - filled purple button, inserts text into input field
    - "📋 复制" (Copy) - outlined button
    - "✕" (Dismiss) - small X button on top-right of card
- The bubble has a subtle entrance animation (slide up from bottom)

Floating button state: back to normal purple/idle, smaller size, positioned to the right

The input field below shows the cursor blinking, ready to receive the text.

Style: Speech bubble design, Material You 3, clear action hierarchy with primary "Insert" button.
```

#### 中文提示词

```
设计 Voicemore 悬浮按钮语音识别成功后，在输入框上方显示结果气泡的手机屏幕。

背景：微信聊天界面，底部可见文字输入框，键盘显示中。

结果气泡（核心元素）：
- 位置：悬浮在文字输入框上方，水平居中
- 形状：圆角矩形卡片，底部有向下的小三角箭头（像对话气泡，指向输入框）
- 背景：白色卡片带轻微阴影（浅色模式）或深色卡片（深色模式）
- 内容：
  * 识别文字："今天下午三点开会，记得提前准备好 PPT 材料。"
  * 两个操作按钮：
    - "✓ 插入" - 实心紫色按钮，点击将文字插入输入框
    - "📋 复制" - 描边按钮
    - "✕" - 卡片右上角小关闭按钮
- 气泡有从底部滑入的动画效果

悬浮按钮状态：恢复正常紫色/空闲状态，尺寸缩小，位于右侧

下方输入框显示光标闪烁，准备接收文字。

风格：对话气泡设计，Material You 3，清晰的操作层级，主操作为"插入"按钮。
```

---

### 页面 16：悬浮按钮 - 文字插入后效果（After Insert）

#### 英文提示词

```
Design a mobile screen showing the result after user taps "Insert" button in Voicemore floating voice button.

Background: WeChat chat interface.

After insertion:
- The text input field now contains the recognized text: "今天下午三点开会，记得提前准备好 PPT 材料。"
- The result bubble has disappeared (dismissed with a fade-out animation)
- The floating button has returned to its collapsed/half-hidden state on the right edge
- A brief success toast notification appears at the top: "✓ 已插入" (Inserted successfully) - green, auto-dismisses after 2 seconds
- The text input field cursor is at the end of the inserted text

The overall feel: seamless, the voice input has been successfully inserted into the chat input field.

Style: Clean, success state, Material You 3, green toast notification.
```

#### 中文提示词

```
设计用户点击"插入"按钮后的手机屏幕效果。

背景：微信聊天界面。

插入后效果：
- 文字输入框现在包含识别的文字："今天下午三点开会，记得提前准备好 PPT 材料。"
- 结果气泡已消失（淡出动画）
- 悬浮按钮恢复到收起/半隐藏状态，回到右边缘
- 顶部短暂显示成功提示："✓ 已插入" - 绿色，2秒后自动消失
- 文字输入框光标在插入文字的末尾

整体感觉：无缝衔接，语音输入已成功插入聊天输入框。

风格：简洁，成功状态，Material You 3，绿色提示通知。
```

---

### 页面 17：悬浮按钮 - 完整交互流程图（Interaction Flow）

#### 英文提示词

```
Create a mobile app interaction flow diagram showing the complete Voicemore floating voice button user journey.

Show 5 phone mockups in a horizontal row, connected by arrows with labels:

Phone 1 - "收起状态" (Collapsed):
- Any app in background (WeChat)
- Small purple microphone tab peeking from right edge
- Arrow labeled "点击展开" (Tap to expand) →

Phone 2 - "展开状态" (Expanded):
- Same background app
- Full purple circular button visible on right side
- Arrow labeled "长按" (Long press) →

Phone 3 - "录音中" (Recording):
- Background dimmed
- Red pulsing button with waveform above
- Arrow labeled "松开" (Release) →

Phone 4 - "结果气泡" (Result bubble):
- Result card floating above input field
- Arrow labeled "点击插入" (Tap Insert) →

Phone 5 - "插入完成" (Inserted):
- Text appears in input field
- Button collapsed back to edge
- Green success toast

Style: Clean flow diagram with phone mockups, purple color scheme, labeled arrows, white background.
```

#### 中文提示词

```
创建一个展示 Voicemore 悬浮语音按钮完整用户交互流程的图表。

横向排列 5 个手机模型，用带标签的箭头连接：

手机 1 - "收起状态"：
- 背景显示微信等 App
- 右边缘探出小紫色麦克风标签
- 箭头标注"点击展开" →

手机 2 - "展开状态"：
- 同样的背景 App
- 右侧显示完整的紫色圆形按钮
- 箭头标注"长按" →

手机 3 - "录音中"：
- 背景变暗
- 红色脉冲按钮，上方显示波形
- 箭头标注"松开" →

手机 4 - "结果气泡"：
- 结果卡片悬浮在输入框上方
- 箭头标注"点击插入" →

手机 5 - "插入完成"：
- 文字出现在输入框中
- 按钮收回边缘
- 绿色成功提示

风格：简洁流程图，手机模型，紫色配色，带标签箭头，白色背景。
```

---

### 悬浮按钮动画规格（供开发参考）

```
Design specification for Voicemore floating voice button animations:

1. COLLAPSE → EXPAND animation:
   - Duration: 300ms
   - Easing: FastOutSlowIn (Material standard)
   - The button slides from right edge (x = screenWidth - 24dp) to final position (x = screenWidth - 72dp)
   - Scale: 0.5 → 1.0
   - Opacity: 0.6 → 1.0

2. IDLE → RECORDING animation:
   - Button color transition: purple → red (200ms)
   - Icon morph: microphone → square stop (150ms)
   - Ripple rings: 3 concentric rings, each expanding from 56dp to 120dp, staggered 400ms apart, opacity 0.6 → 0

3. RECORDING → RESULT BUBBLE animation:
   - Button: red → purple (200ms)
   - Result bubble: slides up from bottom (translateY: 40dp → 0), opacity 0 → 1 (250ms)
   - Waveform: fades out (150ms)

4. INSERT → COLLAPSE animation:
   - Result bubble: fades out + slides down (200ms)
   - Success toast: slides down from top (150ms), auto-dismiss after 2000ms
   - Button: slides back to edge (300ms)

Color specifications:
- Idle button: #6750A4 (purple)
- Recording button: #B00020 (red)
- Success toast: #146C2E (green)
- Result bubble background: #FFFBFE (light) / #1C1B1F (dark)
- Ripple rings: rgba(103, 80, 164, 0.3) → rgba(103, 80, 164, 0)
```

---

### 使用场景对比提示词（iOS vs Android）

#### Android 系统悬浮球（System-level Overlay）

```
Design a mobile screen showing Voicemore floating button as an Android SYSTEM-LEVEL overlay.

Key difference from in-app overlay:
- The floating button appears on TOP of the Android home screen / launcher
- It overlays the status bar area and navigation bar
- The button persists even when switching between apps
- Small "Voicemore" label below the button

Show the button floating over the Android home screen with app icons visible in the background.
The button should clearly appear as a system-level widget, not part of any specific app.

Include: Android status bar at top (time, battery, signal), Android navigation bar at bottom (back, home, recents buttons).

Style: Android Material You 3, system overlay appearance, purple button.
```

#### iOS 应用内悬浮球（In-App Only）

```
Design a mobile screen showing Voicemore floating button as an iOS IN-APP overlay.

Key difference: On iOS, the floating button can ONLY appear within the Voicemore app itself.
Show the Voicemore app open with a floating button that stays visible while the user types in a text field within the app.

The screen shows:
- Voicemore app interface with a text input area
- User has typed some text in the input field
- The floating voice button hovers in the lower-right corner of the APP (not system-wide)
- iOS status bar at top (time on left, battery/signal on right)
- iOS home indicator bar at bottom

Include a note/label: "iOS: 仅限应用内悬浮" (iOS: In-app only)

Style: iOS design language with Material You 3 purple accents.
```
