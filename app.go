package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"voicemore/internal/audio"
	"voicemore/internal/config"
	"voicemore/internal/correction"
	"voicemore/internal/engine"
	"voicemore/internal/engine/alibaba"
	"voicemore/internal/engine/custom"
	"voicemore/internal/engine/volcengine"
	"voicemore/internal/history"
	"voicemore/internal/hotkey"
	"voicemore/internal/input"
	"voicemore/internal/logger"
	"voicemore/internal/overlay"
	"voicemore/internal/sound"
	"voicemore/internal/textproc"
	"voicemore/services"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	appVersion     = "1.0.0"
	appName        = "Voicemore"
	appDisplayName = "麟动科技"

	silenceThreshold       = 0.05            // RMS below this = silence (matches HasVoiceActivity)
	silenceTimeoutDuration = 3 * time.Second // auto-stop after this much silence in free-talk
	silenceGracePeriod     = 2 * time.Second // don't auto-stop within first 2s of free-talk
)

// App holds all application state and orchestration logic.
type App struct {
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	cfg      *config.Config
	recorder *audio.Recorder
	eng      engine.Engine
	engineMgr    *engine.Manager
	preprocessor *audio.Preprocessor
	corrector    *correction.Corrector
	hk       hotkey.Listener
	paster   input.Paster
	history  *history.Store

	wailsApp       *application.App
	settingsWindow *application.WebviewWindow
	indicator      overlay.Overlay

	// State
	mu                sync.Mutex
	isRecording       bool
	isFreetalking     bool
	hotkeyActive      bool
	hotkeyPressTime   time.Time
	isCombination     bool
	isRecordingHotkey bool
	hideGen           atomic.Uint64
	lastStopTime      time.Time
	silenceSince      time.Time // when continuous silence started (free-talk only)
	freeTalkStart     time.Time // when free-talk mode started
	lastChord         bool      // previous poll: primary hotkey + Space both down (hands-free chord)
}

func RunApp() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	app := &App{
		ctx:    ctx,
		cancel: cancel,
	}

	// Load config
	cfg, err := config.Load()
	if err != nil {
		logger.Error("Failed to load config: %v", err)
		cfg = config.Default()
	}
	app.cfg = cfg

	// Initialize audio preprocessor
	app.preprocessor = audio.NewPreprocessor(cfg.EnableNormalize, cfg.EnableVAD)

	// Initialize LLM corrector
	app.corrector = correction.New(&cfg.Correction)

	// Initialize audio recorder
	app.recorder = audio.NewRecorder()

	// Initialize platform-specific hotkey listener
	app.hk = hotkey.New()

	// Initialize platform-specific paster
	app.paster = input.NewPaster()

	// Initialize history store
	app.history = history.New()

	// Create services for Wails bindings
	appService := services.NewAppService(app.cfg, appVersion)
	configService := services.NewConfigService(app.cfg)
	engineService := services.NewEngineService()
	hotkeyService := services.NewHotkeyService(app.cfg)
	updaterService := services.NewUpdaterService(appVersion)
	audioService := services.NewAudioService(app.recorder, app.cfg)
	historyService := services.NewHistoryService(app.history)

	// Create Wails application
	macActivationPolicy := application.ActivationPolicyAccessory
	if !app.cfg.FirstLaunchDone {
		macActivationPolicy = application.ActivationPolicyRegular
	}
	wailsApp := application.New(application.Options{
		Name: appName,
		Icon: appIcon,
		Mac: application.MacOptions{
			ActivationPolicy: macActivationPolicy,
		},
		Services: []application.Service{
			application.NewService(appService),
			application.NewService(configService),
			application.NewService(engineService),
			application.NewService(hotkeyService),
			application.NewService(updaterService),
			application.NewService(audioService),
			application.NewService(historyService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		OnShutdown: func() {
			app.cleanup()
		},
	})

	app.wailsApp = wailsApp

	// Create settings window
	// First launch: show window; subsequent launches: start hidden (tray only)
	startHidden := cfg.FirstLaunchDone
	if !cfg.FirstLaunchDone {
		cfg.FirstLaunchDone = true
		config.Save(cfg)
	}

	app.settingsWindow = wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "settings",
		Title:            appDisplayName,
		Width:            820,
		Height:           580,
		URL:              "/",
		Hidden:           startHidden,
		BackgroundColour: application.NewRGB(242, 242, 247), // #F2F2F7 Apple grouped bg
		Windows: application.WindowsWindow{
			Theme: application.SystemDefault,
		},
	})

	// Intercept window close: hide to tray instead of closing
	app.settingsWindow.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		e.Cancel()
		app.settingsWindow.Hide()
		hideDockIcon()
	})

	// Create overlay indicator (native Win32 on Windows, native AppKit on macOS)
	app.indicator = overlay.New()
	app.indicator.OnDragged(func(x, y int) {
		app.cfg.IndicatorX = x
		app.cfg.IndicatorY = y
		config.Save(app.cfg)
	})

	// Create system tray
	tray := wailsApp.SystemTray.New()
	if runtime.GOOS == "darwin" {
		// macOS menu bar: template waveform (dock uses appIcon PNG separately)
		tray.SetTemplateIcon(trayIconMac)
	} else {
		// Windows: full-color icon + tooltip
		tray.SetIcon(trayIconWin)
		tray.SetTooltip("Voicemore")
	}

	showLabel, exitLabel := "Show Settings", "Exit"
	if isChinese() {
		showLabel, exitLabel = "显示设置", "退出"
	}

	trayMenu := wailsApp.Menu.New()
	trayMenu.Add(showLabel).OnClick(func(data *application.Context) {
		app.showSettings()
	})
	trayMenu.AddSeparator()
	trayMenu.Add(exitLabel).OnClick(func(data *application.Context) {
		app.cleanup()
		wailsApp.Quit()
	})
	tray.SetMenu(trayMenu)

	tray.OnClick(func() {
		app.toggleSettings()
	})

	// Start background goroutines
	app.wg.Add(1)
	go app.hotkeyLoop()

	// Initialize engine asynchronously
	go app.initEngine()

	// Volume callback → native overlay + silence auto-stop
	app.recorder.OnVolume(func(vol float64) {
		app.indicator.SetVolume(vol)
		app.checkSilenceTimeout(vol)
	})

	// Device change callback
	app.recorder.OnDeviceChange(func(name string) {
		wailsApp.Event.Emit("device:changed", map[string]string{"name": name})
	})

	// Store services references for orchestration callbacks
	appService.SetApp(app)
	hotkeyService.SetApp(app)
	engineService.SetApp(wailsApp)
	engineService.SetInitCallback(app.initEngine)
	configService.SetEngineChangedCallback(app.reloadEngines)

	logger.Info("Application initialized, starting Wails")
	return wailsApp.Run()
}

// hotkeyLoop polls the hotkey state at 30ms intervals.
func (a *App) hotkeyLoop() {
	defer a.wg.Done()

	ticker := time.NewTicker(30 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-a.ctx.Done():
			return
		case <-ticker.C:
			a.pollHotkey()
		}
	}
}

func (a *App) pollHotkey() {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.eng == nil || a.isRecordingHotkey {
		return
	}

	const spaceVK = 0x20

	// Escape cancels any active recording
	if a.cfg.HotkeyVK != 0x1B && (a.isRecording || a.isFreetalking) && a.hk.IsKeyDown(0x1B) {
		a.isFreetalking = false
		a.isRecording = false
		a.lastStopTime = time.Now()
		a.recorder.Stop()
		logger.Info("Recording cancelled (Escape)")
		a.indicator.SetStatus(overlay.StatusCancelled, "已取消")
		if a.cfg.SoundFeedback {
			sound.PlayCancel()
		}
		a.delayedHide(1000)
		a.lastChord = false
		return
	}

	primDown := a.hk.IsKeyDown(a.cfg.HotkeyVK)
	spaceDown := a.hk.IsKeyDown(spaceVK)
	chordNow := primDown && spaceDown

	// Hands-free: primary + Space on rising edge (not a short tap of primary alone).
	if chordNow && !a.lastChord && !a.isRecording && !a.isFreetalking &&
		time.Since(a.lastStopTime) > 500*time.Millisecond {
		a.lastChord = true
		a.hotkeyActive = primDown
		a.isCombination = false
		a.startFreetalkLocked()
		return
	}
	a.lastChord = chordNow

	isDown := primDown

	if isDown {
		if !a.hotkeyActive {
			a.hotkeyActive = true
			a.isCombination = false
			a.hotkeyPressTime = time.Now()

			if a.isFreetalking {
				a.stopFreetalkLocked()
				return
			}
		} else {
			if !a.isCombination && !a.isFreetalking && a.hk.IsAnyOtherKeyPressed(a.cfg.HotkeyVK) {
				a.isCombination = true
				if a.isRecording {
					a.stopRecordingLocked(true)
				}
			}

			// Push-to-talk: hold primary, no Space, no combo cancel
			if !a.isRecording && !a.isFreetalking && !a.isCombination && !spaceDown &&
				time.Since(a.hotkeyPressTime) > 300*time.Millisecond &&
				time.Since(a.lastStopTime) > 500*time.Millisecond {
				a.startRecordingLocked()
			}
		}
	} else if a.hotkeyActive {
		a.hotkeyActive = false

		if a.isRecording && !a.isFreetalking {
			a.stopRecordingLocked(a.isCombination)
		}
	}
}

func (a *App) startRecordingLocked() {
	if a.isRecording {
		return
	}
	a.isRecording = true
	a.hideGen.Add(1) // cancel any pending delayed hide

	logger.Info("Recording started")
	a.positionIndicator()
	a.indicator.SetStatus(overlay.StatusRecording, "0:00")
	a.indicator.Show()
	if a.cfg.SoundFeedback {
		sound.PlayStart()
	}

	if err := a.recorder.Start(); err != nil {
		logger.Error("Failed to start recording: %v", err)
		a.isRecording = false
		return
	}
	a.startRecordingTimer(overlay.StatusRecording)
}

func (a *App) stopRecordingLocked(cancel bool) {
	if !a.isRecording {
		return
	}
	a.isRecording = false
	a.lastStopTime = time.Now()

	if cancel {
		a.recorder.Stop()
		logger.Info("Recording cancelled (combination key)")
		a.indicator.SetStatus(overlay.StatusCancelled, "已取消")
		if a.cfg.SoundFeedback {
			sound.PlayCancel()
		}
		a.delayedHide(1000)
		return
	}

	hasVoice := a.recorder.HasVoiceActivity()
	samples := a.recorder.StopAndGetSamples()

	a.indicator.SetStatus(overlay.StatusProcessing, "识别中")
	go a.recognizeAndPaste(hasVoice, samples)
}

func (a *App) startFreetalkLocked() {
	if a.isRecording || a.isFreetalking {
		return
	}
	a.isFreetalking = true
	a.isRecording = true
	a.freeTalkStart = time.Now()
	a.silenceSince = time.Time{}
	a.hideGen.Add(1)

	logger.Info("Free talk started")
	a.positionIndicator()
	a.indicator.SetStatus(overlay.StatusFreetalking, "0:00")
	a.indicator.Show()
	if a.cfg.SoundFeedback {
		sound.PlayStart()
	}

	if err := a.recorder.Start(); err != nil {
		logger.Error("Failed to start free talk recording: %v", err)
		a.isFreetalking = false
		a.isRecording = false
		return
	}
	a.startRecordingTimer(overlay.StatusFreetalking)
}

// startRecordingTimer updates the indicator text with elapsed time every second.
// It exits automatically when a.isRecording becomes false.
func (a *App) startRecordingTimer(status overlay.Status) {
	start := time.Now()
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-a.ctx.Done():
				return
			case <-ticker.C:
				a.mu.Lock()
				recording := a.isRecording
				a.mu.Unlock()
				if !recording {
					return
				}
				d := time.Since(start)
				a.indicator.SetStatus(status, fmt.Sprintf("%d:%02d", int(d.Minutes()), int(d.Seconds())%60))
			}
		}
	}()
}

func (a *App) stopFreetalkLocked() {
	if !a.isFreetalking {
		return
	}
	a.isFreetalking = false
	a.isRecording = false
	a.lastStopTime = time.Now()

	hasVoice := a.recorder.HasVoiceActivity()
	samples := a.recorder.StopAndGetSamples()

	logger.Info("Free talk stopped")
	a.indicator.SetStatus(overlay.StatusProcessing, "识别中")
	go a.recognizeAndPaste(hasVoice, samples)
}

// checkSilenceTimeout monitors volume during free-talk mode and auto-stops
// recording if silence persists for silenceTimeoutDuration.
// Called from the audio volume callback (~every 50ms).
func (a *App) checkSilenceTimeout(vol float64) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.isFreetalking {
		a.silenceSince = time.Time{}
		return
	}

	// Grace period: don't auto-stop in the first 2 seconds
	if time.Since(a.freeTalkStart) < silenceGracePeriod {
		return
	}

	if vol > silenceThreshold {
		a.silenceSince = time.Time{} // voice detected, reset
		return
	}

	// Silence detected
	if a.silenceSince.IsZero() {
		a.silenceSince = time.Now()
		return
	}

	if time.Since(a.silenceSince) >= silenceTimeoutDuration {
		logger.Info("Silence timeout in free talk mode, auto-stopping")
		a.silenceSince = time.Time{}
		// Mark state immediately to prevent re-triggering from subsequent callbacks
		// and to block pollHotkey from starting a new recording before the device stops.
		a.isFreetalking = false
		a.isRecording = false
		a.lastStopTime = time.Now()
		// MUST stop device in a separate goroutine: we are inside the audio
		// data callback, and device.Stop() waits for in-flight callbacks to
		// finish — calling it here would deadlock.
		go a.silenceAutoStop()
	}
}

// silenceAutoStop performs the actual device stop and ASR after a silence timeout.
// Runs in its own goroutine to avoid deadlocking the audio callback thread.
func (a *App) silenceAutoStop() {
	hasVoice := a.recorder.HasVoiceActivity()
	samples := a.recorder.StopAndGetSamples()

	logger.Info("Free talk stopped (silence auto-stop)")
	a.indicator.SetStatus(overlay.StatusProcessing, "识别中")
	a.recognizeAndPaste(hasVoice, samples)
}

// recognizeAndPaste runs ASR on the recorded samples and pastes the result.
// Shared by both hold-to-talk and free-talk modes.
func (a *App) recognizeAndPaste(hasVoice bool, samples []float32) {
	// Snapshot config values under lock
	a.mu.Lock()
	soundFeedback := a.cfg.SoundFeedback
	hotkeyVK := a.cfg.HotkeyVK
	autoHide := a.cfg.AutoHide
	correctionEnabled := a.corrector != nil && a.corrector.IsEnabled()
	asrEngineCfg := a.cfg.ASREngine
	asrModel := "sensevoice"
	if asrEngineCfg != "" && asrEngineCfg != "local" {
		if cfg, ok := a.cfg.ASRConfigs[asrEngineCfg]; ok && cfg.Model != "" {
			asrModel = cfg.Model
		}
	}
	corrCfg := a.cfg.Correction
	a.mu.Unlock()

	if !hasVoice {
		logger.Info("No voice activity detected")
		a.indicator.SetStatus(overlay.StatusNoVoice, "无语音")
		a.delayedHideIf(autoHide, 1500)
		return
	}

	if len(samples) == 0 {
		a.indicator.SetStatus(overlay.StatusNoContent, "无内容")
		a.delayedHideIf(autoHide, 1500)
		return
	}

	// Audio preprocessing: DC offset, normalization, VAD segmentation
	segments := a.preprocessor.Process(samples)
	if len(segments) == 0 {
		a.indicator.SetStatus(overlay.StatusNoContent, "无内容")
		a.delayedHideIf(autoHide, 1500)
		return
	}

	// ASR: recognize each segment and concatenate
	var fullText string
	var actualEngine string
	for i, seg := range segments {
		var text string
		var err error

		if a.engineMgr != nil {
			var engName string
			text, engName, err = a.engineMgr.Recognize(seg)
			if actualEngine == "" && engName != "" {
				actualEngine = engName
			}
		} else if a.eng != nil {
			text, err = a.eng.Recognize(seg)
			if actualEngine == "" {
				actualEngine = a.eng.Name()
			}
		} else {
			a.indicator.SetStatus(overlay.StatusError, "错误")
			a.delayedHideIf(autoHide, 2000)
			return
		}

		if err != nil {
			logger.Error("Recognition failed for segment %d: %v", i, err)
			continue
		}
		if text != "" {
			if fullText != "" {
				fullText += " "
			}
			fullText += text
		}
	}

	// Text post-processing
	fullText = textproc.PostProcess(fullText)

	if fullText == "" {
		a.indicator.SetStatus(overlay.StatusNoContent, "无内容")
		a.delayedHideIf(autoHide, 1500)
		return
	}

	asrRawResult := fullText

	// LLM correction
	correctionUsed := false
	corrProvider := ""
	corrModel := ""
	if correctionEnabled {
		a.indicator.SetStatus(overlay.StatusCorrecting, "纠正中")
		corrected := a.corrector.Correct(a.ctx, fullText)
		if corrected != "" && corrected != fullText {
			correctionUsed = true
			corrProvider = corrCfg.Provider
			corrModel = corrCfg.Model
			fullText = corrected
		}
	}

	logger.Info("Recognized: %s", fullText)
	a.history.AddResult(history.RecognitionResult{
		FinalText:          fullText,
		ASREngine:          actualEngine,
		ASRModel:           asrModel,
		ASRRawResult:       asrRawResult,
		CorrectionUsed:     correctionUsed,
		CorrectionProvider: corrProvider,
		CorrectionModel:    corrModel,
	})

	a.waitForHotkeyRelease(hotkeyVK)

	if err := a.paster.Paste(fullText); err != nil {
		logger.Error("Paste failed, trying fallback: %v", err)
		if err := a.paster.TypeText(fullText); err != nil {
			logger.Error("Fallback type also failed: %v", err)
		}
	}

	a.indicator.SetStatus(overlay.StatusDone, "完成")
	if soundFeedback {
		sound.PlayDone()
	}
	a.delayedHideIf(autoHide, 2000)
}

// waitForHotkeyRelease polls until the hotkey is released (max 500ms),
// then waits an additional 50ms settling delay.
func (a *App) waitForHotkeyRelease(hotkeyVK int) {
	for i := 0; i < 50; i++ {
		if !a.hk.IsKeyDown(hotkeyVK) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
}

// delayedHide hides the indicator after a delay if AutoHide is enabled.
// Used from contexts where a.mu is held (reads a.cfg.AutoHide safely).
func (a *App) delayedHide(delayMs int) {
	if a.cfg.AutoHide {
		a.scheduleHide(delayMs)
	}
}

// delayedHideIf hides the indicator after a delay if autoHide is true.
// Used from goroutines with a pre-snapshotted config value.
func (a *App) delayedHideIf(autoHide bool, delayMs int) {
	if autoHide {
		a.scheduleHide(delayMs)
	}
}

func (a *App) scheduleHide(delayMs int) {
	gen := a.hideGen.Load()
	go func() {
		time.Sleep(time.Duration(delayMs) * time.Millisecond)
		if a.hideGen.Load() == gen {
			a.indicator.Hide()
		}
	}()
}

func (a *App) initEngine() {
	logger.Info("Initializing ASR engine...")
	a.wailsApp.Event.Emit("engine:status", map[string]interface{}{
		"status": "loading",
	})

	eng, err := engine.New()
	if err != nil {
		logger.Error("Engine initialization failed: %v", err)
		a.wailsApp.Event.Emit("engine:status", map[string]interface{}{
			"status": "need_model",
			"error":  err.Error(),
		})
		return
	}

	a.mu.Lock()
	a.eng = eng
	a.mu.Unlock()

	// Initialize engine manager with local engine
	a.engineMgr = engine.NewManager(eng)
	a.registerCloudEngines()
	if a.cfg.ASREngine != "local" {
		if err := a.engineMgr.SetActive(a.cfg.ASREngine); err != nil {
			logger.Error("Failed to set active engine to %s: %v", a.cfg.ASREngine, err)
		}
	}

	logger.Info("ASR engine ready: %s", eng.HardwareInfo())
	a.wailsApp.Event.Emit("engine:status", map[string]interface{}{
		"status":       "ready",
		"hardwareInfo": eng.HardwareInfo(),
	})

	// Show indicator briefly — snapshot config under lock
	a.mu.Lock()
	hotkeyVK := a.cfg.HotkeyVK
	autoHide := a.cfg.AutoHide
	indX := a.cfg.IndicatorX
	indY := a.cfg.IndicatorY
	a.mu.Unlock()

	keyName := hotkey.GetKeyName(hotkeyVK)
	a.positionIndicatorAt(indX, indY)
	a.indicator.SetStatus(overlay.StatusReady, "按住"+keyName+"说话")
	a.indicator.Show()
	a.delayedHideIf(autoHide, 2000)
}

func (a *App) registerCloudEngines() {
	if a.engineMgr == nil {
		return
	}
	for name, cfg := range a.cfg.ASRConfigs {
		if cfg.Endpoint == "" {
			continue
		}
		switch name {
		case "alibaba":
			a.engineMgr.Register("alibaba", alibaba.New(cfg.Endpoint, cfg.APIKey, cfg.Model))
		case "volcengine":
			a.engineMgr.Register("volcengine", volcengine.New(cfg.Endpoint, cfg.APIKey, cfg.Model))
		case "custom":
			a.engineMgr.Register("custom", custom.New(cfg.Endpoint, cfg.APIKey, cfg.Model))
		}
	}
}

// reloadEngines re-registers cloud engines and switches the active engine based on current config.
func (a *App) reloadEngines() {
	if a.engineMgr == nil {
		return
	}
	a.registerCloudEngines()
	target := a.cfg.ASREngine
	if target == "local" {
		a.engineMgr.SetActive("local")
		logger.Info("Active ASR engine set to: local")
	} else {
		if err := a.engineMgr.SetActive(target); err != nil {
			logger.Error("Failed to set active engine to %s: %v", target, err)
		} else {
			logger.Info("Active ASR engine set to: %s", target)
		}
	}
}

// positionIndicator places the indicator at the saved position, or bottom-center if not saved.
// Caller must hold a.mu (reads a.cfg).
func (a *App) positionIndicator() {
	a.positionIndicatorAt(a.cfg.IndicatorX, a.cfg.IndicatorY)
}

// positionIndicatorAt places the indicator at (x, y), or bottom-center if both are 0.
func (a *App) positionIndicatorAt(x, y int) {
	if x != 0 || y != 0 {
		a.indicator.SetPosition(x, y)
		return
	}
	// Try Screen.GetPrimary(); on macOS this may return nil during early startup.
	// The darwin overlay has its own autoPosition fallback in Show().
	screen := a.wailsApp.Screen.GetPrimary()
	if screen == nil {
		return
	}
	wa := screen.WorkArea
	cx := wa.X + (wa.Width-170)/2
	cy := wa.Y + wa.Height - 48 - 100
	a.indicator.SetPosition(cx, cy)
}

func (a *App) showSettings() {
	if a.settingsWindow != nil {
		showDockIcon()
		a.settingsWindow.Show()
		a.settingsWindow.Focus()
	}
}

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

func (a *App) cleanup() {
	logger.Info("Cleaning up...")
	a.cancel()
	if a.indicator != nil {
		a.indicator.Close()
	}
	if a.recorder != nil {
		a.recorder.Close()
	}
	if a.eng != nil {
		a.eng.Close()
	}
	if a.engineMgr != nil {
		a.engineMgr.Close()
	}
	a.wg.Wait()
	logger.Info("Cleanup complete")
}

// SetRecordingHotkey is called by the hotkey service when entering hotkey recording mode.
func (a *App) SetRecordingHotkey(recording bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.isRecordingHotkey = recording
	if !recording {
		a.hotkeyActive = false
		a.lastChord = false
		a.lastStopTime = time.Now()
	}
}

// UpdateHotkeyVK updates the hotkey virtual key code.
func (a *App) UpdateHotkeyVK(vk int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cfg.HotkeyVK = vk
	config.Save(a.cfg)
}

// GetEngine returns the current engine (may be nil).
func (a *App) GetEngine() engine.Engine {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.eng
}

// SetEngine sets the engine after model download.
func (a *App) SetEngine(eng engine.Engine) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.eng = eng
}
