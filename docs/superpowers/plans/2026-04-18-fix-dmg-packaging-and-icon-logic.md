# Fix DMG Packaging & Icon Display Logic Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Restore voicemore_v2's DMG packaging infrastructure and dock icon display logic to match voicemore's proven approach — a tray-only app that dynamically shows/hides the dock icon when the settings window opens/closes.

**Architecture:** voicemore is a Wails v3 tray-only app (`LSUIElement=true`) that uses Go CGO calls to toggle dock icon visibility. voicemore_v2 diverged: `LSUIElement=false`, missing `hideDockIcon()` calls, and missing Taskfile build infrastructure. We restore all three to match voicemore.

**Tech Stack:** Wails v3, Go (CGO/Objective-C), macOS Info.plist, go-task (Taskfile.yml), shell scripts (hdiutil)

---

## Analysis of Differences

| Aspect | voicemore (correct) | voicemore_v2 (broken) |
|--------|--------------------|-----------------------|
| `LSUIElement` in Info.plist | `true` (tray-only) | `false` (always in dock) |
| `hideDockIcon()` on window close | Yes (line 164) | Missing |
| `hideDockIcon()` on toggle hide | Yes (line 671) | Missing |
| `build/Taskfile.yml` | Present | Missing |
| `build/config.yml` | Present | Missing |
| `build/darwin/Taskfile.yml` | Present | Missing |
| `build/windows/Taskfile.yml` | Present | Missing |
| `build/windows/wails.exe.manifest` | Present | Missing |

## File Structure

Files to create or modify:

| Action | File | Responsibility |
|--------|------|---------------|
| Modify | `build/darwin/Info.plist` | Fix `LSUIElement` to `true` |
| Modify | `app.go` | Add missing `hideDockIcon()` calls |
| Create | `build/Taskfile.yml` | Common build tasks (go mod tidy, frontend build/dev) |
| Create | `build/config.yml` | Wails v3 dev mode configuration |
| Create | `build/darwin/Taskfile.yml` | macOS build: .app bundle assembly, ICNS generation, run |
| Create | `build/windows/Taskfile.yml` | Windows build tasks |
| Create | `build/windows/wails.exe.manifest` | Windows application manifest |
| Remove | `build/dmg-out/` | Stale build artifacts from old process |

---

### Task 1: Fix Info.plist — Restore LSUIElement to true

**Files:**
- Modify: `build/darwin/Info.plist:27-28`

- [ ] **Step 1: Change LSUIElement from false to true**

In `build/darwin/Info.plist`, change:

```xml
    <key>LSUIElement</key>
    <false/>
```

to:

```xml
    <key>LSUIElement</key>
    <true/>
```

This makes the app a tray-only app by default (no dock icon), matching voicemore's behavior. The dock icon will be dynamically shown/hidden via `showDockIcon()`/`hideDockIcon()` when the settings window opens/closes.

- [ ] **Step 2: Commit**

```bash
git add build/darwin/Info.plist
git commit -m "fix: restore LSUIElement=true for tray-only app behavior"
```

---

### Task 2: Restore hideDockIcon() Calls in app.go

**Files:**
- Modify: `app.go:170-171` (window close hook)
- Modify: `app.go:762-763` (toggleSettings hide branch)

- [ ] **Step 1: Add hideDockIcon() to window close hook**

In `app.go`, find the window close hook (around line 168):

```go
	app.settingsWindow.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		e.Cancel()
		app.settingsWindow.Hide()
	})
```

Change it to:

```go
	app.settingsWindow.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		e.Cancel()
		app.settingsWindow.Hide()
		hideDockIcon()
	})
```

- [ ] **Step 2: Add hideDockIcon() to toggleSettings hide branch**

In `app.go`, find the `toggleSettings` method (around line 760):

```go
func (a *App) toggleSettings() {
	if a.settingsWindow != nil {
		if a.settingsWindow.IsVisible() {
			a.settingsWindow.Hide()
		} else {
			showDockIcon()
			a.settingsWindow.Show()
			a.settingsWindow.Focus()
		}
	}
}
```

Change it to:

```go
func (a *App) toggleSettings() {
	if a.settingsWindow != nil {
		if a.settingsWindow.IsVisible() {
			a.settingsWindow.Hide()
			hideDockIcon()
		} else {
			showDockIcon()
			a.settingsWindow.Show()
			a.settingsWindow.Focus()
		}
	}
}
```

- [ ] **Step 3: Verify the code compiles**

Run: `cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2 && go build -buildvcs=false -gcflags=all="-l" -o /dev/null`
Expected: Build succeeds with no errors.

- [ ] **Step 4: Commit**

```bash
git add app.go
git commit -m "fix: restore hideDockIcon() calls when settings window closes"
```

---

### Task 3: Create build/Taskfile.yml (Common Build Tasks)

**Files:**
- Create: `build/Taskfile.yml`

- [ ] **Step 1: Create the common Taskfile**

Create `build/Taskfile.yml` with the following content:

```yaml
version: '3'

tasks:
  go:mod:tidy:
    summary: Runs `go mod tidy`
    internal: true
    cmds:
      - go mod tidy

  install:frontend:deps:
    summary: Install frontend dependencies
    dir: frontend
    sources:
      - package.json
      - package-lock.json
    generates:
      - node_modules/*
    preconditions:
      - sh: npm version
        msg: "Looks like npm isn't installed."
    cmds:
      - npm install

  build:frontend:
    label: build:frontend (PRODUCTION={{.PRODUCTION}})
    summary: Build the frontend project
    dir: frontend
    sources:
      - "**/*"
    generates:
      - dist/**/*
    deps:
      - task: install:frontend:deps
    cmds:
      - npm run {{.BUILD_COMMAND}} -q
    env:
      PRODUCTION: '{{.PRODUCTION | default "false"}}'
    vars:
      BUILD_COMMAND: '{{if eq .PRODUCTION "true"}}build{{else}}build{{end}}'

  dev:frontend:
    summary: Runs the frontend in development mode
    dir: frontend
    deps:
      - task: install:frontend:deps
    cmds:
      - npm run dev -- --port {{.VITE_PORT}} --strictPort
```

- [ ] **Step 2: Commit**

```bash
git add build/Taskfile.yml
git commit -m "feat: add common build Taskfile for frontend and Go tasks"
```

---

### Task 4: Create build/config.yml (Wails v3 Dev Config)

**Files:**
- Create: `build/config.yml`

- [ ] **Step 1: Create the Wails dev mode config**

Create `build/config.yml` with the following content:

```yaml
version: '3'

info:
  companyName: "Voicemore"
  productName: "Voicemore"
  productIdentifier: "com.voicemore.app"
  description: "Offline voice to text tool"
  copyright: "(c) 2025-2026 Voicemore"
  comments: "Press and hold hotkey to record, release to transcribe"
  version: "1.0.0"

dev_mode:
  root_path: .
  log_level: warn
  debounce: 1000
  ignore:
    dir:
      - .git
      - node_modules
      - frontend
      - bin
      - models
    file:
      - .DS_Store
      - .gitignore
      - .gitkeep
    watched_extension:
      - "*.go"
    git_ignore: true
  executes:
    - cmd: wails3 task common:install:frontend:deps
      type: once
    - cmd: wails3 task common:dev:frontend
      type: background
    - cmd: go mod tidy
      type: blocking
    - cmd: wails3 task run
      type: primary
```

- [ ] **Step 2: Commit**

```bash
git add build/config.yml
git commit -m "feat: add Wails v3 dev mode configuration"
```

---

### Task 5: Create build/darwin/Taskfile.yml (macOS Build)

**Files:**
- Create: `build/darwin/Taskfile.yml`

This is the most critical missing file. It ensures `task build` creates a proper `.app` bundle with correct icon, and `task run` launches from the `.app` bundle so the dock icon renders correctly.

- [ ] **Step 1: Create the darwin Taskfile**

Create `build/darwin/Taskfile.yml` with the following content:

```yaml
version: '3'

includes:
  common: ../Taskfile.yml

tasks:
  build:
    summary: Builds the application for macOS and refreshes Voicemore.app (Dock icon)
    deps:
      - task: common:go:mod:tidy
      - task: common:build:frontend
        vars:
          PRODUCTION:
            ref: .PRODUCTION
    cmds:
      - go build -buildvcs=false -gcflags=all="-l" -o {{.BIN_DIR}}/{{.APP_NAME}}
      - bash scripts/generate-macos-icns.sh
      - mkdir -p "{{.BIN_DIR}}/Voicemore.app/Contents/MacOS"
      - mkdir -p "{{.BIN_DIR}}/Voicemore.app/Contents/Resources"
      - cp "build/darwin/Info.plist" "{{.BIN_DIR}}/Voicemore.app/Contents/Info.plist"
      - cp "build/darwin/icon.icns" "{{.BIN_DIR}}/Voicemore.app/Contents/Resources/icon.icns"
      - cp "{{.BIN_DIR}}/{{.APP_NAME}}" "{{.BIN_DIR}}/Voicemore.app/Contents/MacOS/{{.APP_NAME}}"
    env:
      GOOS: darwin
      CGO_ENABLED: 1
      GOARCH: '{{.ARCH | default ARCH}}'
      PRODUCTION: '{{.PRODUCTION | default "false"}}'
    vars:
      PRODUCTION: '{{.PRODUCTION | default "false"}}'

  run:
    summary: Runs the app from the .app bundle (correct Dock icon)
    deps:
      - task: build
    cmds:
      - '{{.BIN_DIR}}/Voicemore.app/Contents/MacOS/{{.APP_NAME}}'
```

- [ ] **Step 2: Commit**

```bash
git add build/darwin/Taskfile.yml
git commit -m "feat: add macOS darwin Taskfile for .app bundle build and run"
```

---

### Task 6: Create build/windows/Taskfile.yml and Manifest

**Files:**
- Create: `build/windows/Taskfile.yml`
- Create: `build/windows/wails.exe.manifest`

- [ ] **Step 1: Create the windows directory**

```bash
mkdir -p build/windows
```

- [ ] **Step 2: Create the windows Taskfile**

Create `build/windows/Taskfile.yml` with the following content:

```yaml
version: '3'

includes:
  common: ../Taskfile.yml

tasks:
  build:
    summary: Builds the application for Windows
    deps:
      - task: common:go:mod:tidy
      - task: common:build:frontend
        vars:
          PRODUCTION:
            ref: .PRODUCTION
    cmds:
      - go build -buildvcs=false -gcflags=all="-l" -o {{.BIN_DIR}}/{{.APP_NAME}}.exe
    env:
      GOOS: windows
      CGO_ENABLED: 1
      GOARCH: '{{.ARCH | default ARCH}}'
      PRODUCTION: '{{.PRODUCTION | default "false"}}'
    vars:
      PRODUCTION: '{{.PRODUCTION | default "false"}}'

  run:
    cmds:
      - '{{.BIN_DIR}}/{{.APP_NAME}}.exe'
```

- [ ] **Step 3: Create the Windows manifest**

Create `build/windows/wails.exe.manifest` matching voicemore's manifest (with version updated to 1.0.0):

```xml
<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <assemblyIdentity
    type="win32"
    name="Voicemore"
    version="1.0.0.0"
    processorArchitecture="*"/>
  <dependency>
    <dependentAssembly>
      <assemblyIdentity
        type="win32"
        name="Microsoft.Windows.Common-Controls"
        version="6.0.0.0"
        processorArchitecture="*"
        publicKeyToken="6595b64144ccf1df"
        language="*"/>
    </dependentAssembly>
  </dependency>
  <application xmlns="urn:schemas-microsoft-com:asm.v3">
    <windowsSettings>
      <dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">PerMonitorV2</dpiAwareness>
      <dpiAware xmlns="http://schemas.microsoft.com/SMI/2005/WindowsSettings">true/pm</dpiAware>
    </windowsSettings>
  </application>
</assembly>
```

- [ ] **Step 4: Commit**

```bash
git add build/windows/Taskfile.yml build/windows/wails.exe.manifest
git commit -m "feat: add Windows build Taskfile and application manifest"
```

---

### Task 7: Clean Up Stale dmg-out Directory

**Files:**
- Remove: `build/dmg-out/`

- [ ] **Step 1: Verify dmg-out is stale and not referenced**

```bash
grep -r "dmg-out" /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2/ --include="*.sh" --include="*.yml" --include="*.go" --include="*.json"
```

Expected: No matches (the build script uses `build/release/` not `build/dmg-out/`).

- [ ] **Step 2: Remove the stale directory**

```bash
rm -rf build/dmg-out
```

- [ ] **Step 3: Verify .gitignore covers build output**

Check if `build/dmg-out/` or `build/release/` are in `.gitignore`. If not, add them.

```bash
grep -E "dmg-out|build/release" .gitignore
```

- [ ] **Step 4: Commit**

```bash
git add -A build/dmg-out
git commit -m "chore: remove stale dmg-out build artifacts"
```

---

### Task 8: Verify Full Build Pipeline

- [ ] **Step 1: Verify task build works**

```bash
cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2
task build
```

Expected: Binary compiles, .app bundle is created at `bin/Voicemore.app/` with correct icon.

- [ ] **Step 2: Verify the .app bundle structure**

```bash
ls -la bin/Voicemore.app/Contents/
ls -la bin/Voicemore.app/Contents/Resources/icon.icns
ls -la bin/Voicemore.app/Contents/MacOS/Voicemore
cat bin/Voicemore.app/Contents/Info.plist | grep -A1 LSUIElement
```

Expected:
- `Info.plist` exists with `LSUIElement=true`
- `icon.icns` exists in Resources
- `Voicemore` binary exists in MacOS

- [ ] **Step 3: Verify task run launches correctly**

```bash
task run
```

Expected: App launches as tray-only (no dock icon visible). Clicking the tray icon and selecting "Show Settings" should show the dock icon. Closing the settings window should hide the dock icon.

- [ ] **Step 4: Verify release build script works**

```bash
./scripts/build-release-macos.sh arm64
```

Expected: Creates `build/release/arm64/Voicemore-v1.0.0-arm64.dmg` with signed .app bundle containing correct icon.
