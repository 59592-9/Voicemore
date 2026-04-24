package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"voicemore/internal/appdir"
	"voicemore/internal/hotkey"
	"voicemore/internal/logger"
)

// ASRBackendConfig holds configuration for a cloud ASR backend.
type ASRBackendConfig struct {
	Endpoint string `json:"endpoint"`
	APIKey   string `json:"apiKey"`
	Region   string `json:"region,omitempty"`
	AppKey   string `json:"appKey,omitempty"`
	Model    string `json:"model,omitempty"`
}

// CorrectionConfig holds configuration for the LLM correction layer.
type CorrectionConfig struct {
	Enabled         bool              `json:"enabled"`
	Provider        string            `json:"provider"`
	Endpoint        string            `json:"endpoint"`
	APIKey          string            `json:"apiKey"`
	Model           string            `json:"model"`
	TimeoutMs       int               `json:"timeoutMs"`
	EnableThinking  bool              `json:"enableThinking"`
	ProviderAPIKeys map[string]string `json:"providerApiKeys,omitempty"`
}

// Config holds the application configuration, compatible with the WPF version's config.json.
type Config struct {
	HotkeyVK                int    `json:"HotkeyVK"`
	AutoHide                bool   `json:"AutoHide"`
	SoundFeedback           bool   `json:"SoundFeedback"`
	DeviceName              string `json:"DeviceName,omitempty"`
	IndicatorX              int    `json:"IndicatorX,omitempty"`
	IndicatorY              int    `json:"IndicatorY,omitempty"`
	ModelDownloadUrl        string `json:"ModelDownloadUrl"`
	FallbackModelDownloadUrl string `json:"FallbackModelDownloadUrl"`
	FirstLaunchDone         bool   `json:"FirstLaunchDone,omitempty"`

	// Audio preprocessing
	EnableVAD       bool `json:"enableVAD"`
	EnableNormalize bool `json:"enableNormalize"`
	EnablePreBuffer bool `json:"enablePreBuffer"`

	// ASR engine
	ASREngine  string                      `json:"asrEngine"`
	ASRConfigs map[string]ASRBackendConfig `json:"asrConfigs,omitempty"`

	// LLM correction
	Correction CorrectionConfig `json:"correction"`
}

// Default returns a default configuration.
func Default() *Config {
	return &Config{
		HotkeyVK:                hotkey.DefaultPrimaryVK(),
		AutoHide:                true,
		SoundFeedback:           true,
		ModelDownloadUrl:        "https://hf-mirror.com/csukuangfj/sherpa-onnx-sense-voice-zh-en-ja-ko-yue-2024-07-17/resolve/main",
		FallbackModelDownloadUrl: "https://huggingface.co/csukuangfj/sherpa-onnx-sense-voice-zh-en-ja-ko-yue-2024-07-17/resolve/main",
		EnableVAD:       true,
		EnableNormalize: true,
		EnablePreBuffer: true,
		ASREngine: "custom",
		ASRConfigs: map[string]ASRBackendConfig{
			"custom": {
				Endpoint: "http://124.70.98.246:8108/yuque/v1/wave/asr",
				Model:    "paraformer",
			},
			"volcengine": {
				Endpoint: "https://openspeech.bytedance.com",
				Region:   "cn-beijing",
				Model:    "volc.bigasr.auc",
			},
			"alibaba": {
				Endpoint: "https://dashscope.aliyuncs.com",
				Region:   "cn-beijing",
				Model:    "qwen3-asr-flash",
			},
		},
		Correction: CorrectionConfig{
			Enabled:   true,
			Provider:  "alibaba",
			Endpoint:  "https://dashscope.aliyuncs.com/compatible-mode/v1",
			Model:     "qwen-plus",
			TimeoutMs: 3000,
		},
	}
}

func configPath() string {
	return filepath.Join(appdir.DataDir(), "config.json")
}

// Load reads the config from disk. Returns default config on error.
func Load() (*Config, error) {
	path := configPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			cfg := Default()
			Save(cfg)
			return cfg, nil
		}
		return nil, err
	}

	cfg := Default()
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Save writes the config to disk.
func Save(cfg *Config) {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		logger.Error("Failed to marshal config: %v", err)
		return
	}
	if err := os.WriteFile(configPath(), data, 0644); err != nil {
		logger.Error("Failed to save config: %v", err)
	}
}
