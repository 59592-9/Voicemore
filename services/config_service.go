package services

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"regexp"
	"strings"
	"time"
	"voicemore/internal/config"
	"voicemore/internal/engine"
	"voicemore/internal/startup"
)

var thinkTagRe = regexp.MustCompile(`(?s)<think>.*?</think>\s*`)

// ConfigService provides configuration read/write methods to the frontend.
type ConfigService struct {
	cfg             *config.Config
	onEngineChanged func()
}

func NewConfigService(cfg *config.Config) *ConfigService {
	return &ConfigService{cfg: cfg}
}

// SetEngineChangedCallback sets a callback invoked when ASR engine or config changes.
func (s *ConfigService) SetEngineChangedCallback(cb func()) {
	s.onEngineChanged = cb
}

// GetConfig returns the current configuration.
func (s *ConfigService) GetConfig() *config.Config {
	return s.cfg
}

// SetAutoHide sets the auto-hide indicator preference.
func (s *ConfigService) SetAutoHide(enabled bool) {
	s.cfg.AutoHide = enabled
	config.Save(s.cfg)
}

// GetAutoHide returns the auto-hide preference.
func (s *ConfigService) GetAutoHide() bool {
	return s.cfg.AutoHide
}

// SetSoundFeedback sets the sound feedback preference.
func (s *ConfigService) SetSoundFeedback(enabled bool) {
	s.cfg.SoundFeedback = enabled
	config.Save(s.cfg)
}

// GetSoundFeedback returns the sound feedback preference.
func (s *ConfigService) GetSoundFeedback() bool {
	return s.cfg.SoundFeedback
}

// IsStartupEnabled returns whether the app is set to start at login.
func (s *ConfigService) IsStartupEnabled() bool {
	return startup.IsEnabled()
}

// SetStartupEnabled enables or disables start at login.
func (s *ConfigService) SetStartupEnabled(enabled bool) error {
	return startup.SetEnabled(enabled)
}

// --- Audio Preprocessing ---

func (s *ConfigService) GetEnableVAD() bool { return s.cfg.EnableVAD }
func (s *ConfigService) SetEnableVAD(enabled bool) {
	s.cfg.EnableVAD = enabled
	config.Save(s.cfg)
}

func (s *ConfigService) GetEnableNormalize() bool { return s.cfg.EnableNormalize }
func (s *ConfigService) SetEnableNormalize(enabled bool) {
	s.cfg.EnableNormalize = enabled
	config.Save(s.cfg)
}

func (s *ConfigService) GetEnablePreBuffer() bool { return s.cfg.EnablePreBuffer }
func (s *ConfigService) SetEnablePreBuffer(enabled bool) {
	s.cfg.EnablePreBuffer = enabled
	config.Save(s.cfg)
}

// --- ASR Engine ---

func (s *ConfigService) GetASREngine() string { return s.cfg.ASREngine }
func (s *ConfigService) SetASREngine(eng string) {
	s.cfg.ASREngine = eng
	config.Save(s.cfg)
	if s.onEngineChanged != nil {
		go s.onEngineChanged()
	}
}

func (s *ConfigService) GetASRConfig(name string) *config.ASRBackendConfig {
	if s.cfg.ASRConfigs == nil {
		return nil
	}
	cfg, ok := s.cfg.ASRConfigs[name]
	if !ok {
		return nil
	}
	return &cfg
}

func (s *ConfigService) SetASRConfig(name string, cfg config.ASRBackendConfig) {
	if s.cfg.ASRConfigs == nil {
		s.cfg.ASRConfigs = make(map[string]config.ASRBackendConfig)
	}
	s.cfg.ASRConfigs[name] = cfg
	config.Save(s.cfg)
	if s.onEngineChanged != nil {
		go s.onEngineChanged()
	}
}

// --- LLM Correction ---

func (s *ConfigService) GetCorrection() config.CorrectionConfig {
	return s.cfg.Correction
}

func (s *ConfigService) SetCorrection(cfg config.CorrectionConfig) {
	s.cfg.Correction = cfg
	config.Save(s.cfg)
}

// TestCorrection sends a test message to the LLM correction API.
func (s *ConfigService) TestCorrection() map[string]interface{} {
	cfg := s.cfg.Correction
	if cfg.Endpoint == "" || cfg.Model == "" {
		return map[string]interface{}{"success": false, "error": "endpoint or model not configured"}
	}

	reqBody := map[string]interface{}{
		"model": cfg.Model,
		"messages": []map[string]string{
			{"role": "system", "content": "你是一个ASR文本转写专家。你的任务是将ASR识别文本修正为正确的文本。\n\n修正规则：\n1. 同音字错误：如\"昊天\"→\"后天\"、\"瑞艾克特\"→\"React\"、\"灰机\"→\"飞机\"\n2. 删除填充词/语气词：删除\"那个…那个\"、\"嗯\"、\"啊\"等\n3. 保持语义不变：只修正错误，不改变原意\n\n注意：\n- 如果ASR识别正确，直接返回原文本\n- 如果无法确定，保持原文本"},
			{"role": "user", "content": "请修正以下ASR识别文本：你好"},
		},
		"temperature": 0.7,
		"top_p":       0.8,
	}
	if cfg.EnableThinking {
		reqBody["extra_body"] = map[string]interface{}{
			"enable_thinking": true,
		}
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return map[string]interface{}{"success": false, "error": err.Error()}
	}

	endpoint := cfg.Endpoint
	if len(endpoint) > 0 && endpoint[len(endpoint)-1] != '/' {
		endpoint += "/"
	}
	endpoint += "chat/completions"

	req, err := http.NewRequest("POST", endpoint, bytes.NewReader(jsonData))
	if err != nil {
		return map[string]interface{}{"success": false, "error": err.Error()}
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return map[string]interface{}{"success": false, "error": fmt.Sprintf("request failed: %v", err)}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return map[string]interface{}{"success": false, "error": fmt.Sprintf("read response: %v", err)}
	}
	if resp.StatusCode != http.StatusOK {
		return map[string]interface{}{"success": false, "error": fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(respBody))}
	}

	var chatResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return map[string]interface{}{"success": false, "error": fmt.Sprintf("parse: %v", err)}
	}
	if len(chatResp.Choices) > 0 {
		content := chatResp.Choices[0].Message.Content
		content = thinkTagRe.ReplaceAllString(content, "")
		content = strings.TrimSpace(content)
		return map[string]interface{}{"success": true, "text": content}
	}
	return map[string]interface{}{"success": true, "text": ""}
}

// TestASRConnection sends a short silent WAV to the configured ASR endpoint and returns the result.
func (s *ConfigService) TestASRConnection(engineName string) map[string]interface{} {
	cfg := s.GetASRConfig(engineName)
	if cfg == nil || cfg.Endpoint == "" {
		return map[string]interface{}{"success": false, "error": "no endpoint configured"}
	}

	// Generate a short 1-second silent WAV for testing
	sampleRate := 16000
	numSamples := sampleRate // 1 second
	samples := make([]float32, numSamples)
	// Add a tiny sine wave so it's not pure silence
	for i := range samples {
		samples[i] = 0.01 * float32(math.Sin(2*math.Pi*440*float64(i)/float64(sampleRate)))
	}
	wavData := engine.SamplesToWAV(samples)

	if engineName == "alibaba" {
		return s.testAlibabaASR(cfg, wavData)
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "test.wav")
	if err != nil {
		return map[string]interface{}{"success": false, "error": err.Error()}
	}
	part.Write(wavData)
	writer.Close()

	endpoint := cfg.Endpoint
	req, err := http.NewRequest("POST", endpoint, &body)
	if err != nil {
		return map[string]interface{}{"success": false, "error": err.Error()}
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Accept", "application/json")
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}
	if cfg.Model != "" {
		q := req.URL.Query()
		q.Set("model", cfg.Model)
		req.URL.RawQuery = q.Encode()
	}

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return map[string]interface{}{"success": false, "error": fmt.Sprintf("request failed: %v", err)}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return map[string]interface{}{"success": false, "error": fmt.Sprintf("read response: %v", err)}
	}
	if resp.StatusCode != http.StatusOK {
		return map[string]interface{}{"success": false, "error": fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(respBody))}
	}

	// Try wrapped format: {"code": "200", "data": {"text": "..."}}
	var wrapped struct {
		Code string `json:"code"`
		Data struct {
			Text string `json:"text"`
		} `json:"data"`
	}
	if err := json.Unmarshal(respBody, &wrapped); err == nil && wrapped.Code != "" {
		return map[string]interface{}{"success": true, "text": wrapped.Data.Text}
	}

	// Fallback: {"text": "..."}
	var plain struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(respBody, &plain); err == nil {
		return map[string]interface{}{"success": true, "text": plain.Text}
	}

	return map[string]interface{}{"success": true, "text": string(respBody)}
}

func (s *ConfigService) testAlibabaASR(cfg *config.ASRBackendConfig, wavData []byte) map[string]interface{} {
	audioBase64 := base64.StdEncoding.EncodeToString(wavData)
	dataURI := "data:audio/wav;base64," + audioBase64

	model := cfg.Model
	if model == "" {
		model = "qwen3-asr-flash"
	}

	reqBody := map[string]interface{}{
		"model": model,
		"input": map[string]interface{}{
			"messages": []map[string]interface{}{
				{
					"role": "user",
					"content": []map[string]string{
						{"audio": dataURI},
					},
				},
			},
		},
		"parameters": map[string]interface{}{
			"result_format": "message",
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return map[string]interface{}{"success": false, "error": err.Error()}
	}

	endpoint := strings.TrimRight(cfg.Endpoint, "/") + "/api/v1/services/aigc/multimodal-generation/generation"
	req, err := http.NewRequest("POST", endpoint, bytes.NewReader(jsonData))
	if err != nil {
		return map[string]interface{}{"success": false, "error": err.Error()}
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return map[string]interface{}{"success": false, "error": fmt.Sprintf("request failed: %v", err)}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return map[string]interface{}{"success": false, "error": fmt.Sprintf("read response: %v", err)}
	}
	if resp.StatusCode != http.StatusOK {
		return map[string]interface{}{"success": false, "error": fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(respBody))}
	}

	var result struct {
		Output struct {
			Choices []struct {
				Message struct {
					Content json.RawMessage `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		} `json:"output"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return map[string]interface{}{"success": false, "error": fmt.Sprintf("parse: %v", err)}
	}
	if len(result.Output.Choices) == 0 {
		return map[string]interface{}{"success": true, "text": ""}
	}

	raw := result.Output.Choices[0].Message.Content
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return map[string]interface{}{"success": true, "text": text}
	}
	var items []struct {
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &items) == nil && len(items) > 0 {
		return map[string]interface{}{"success": true, "text": items[0].Text}
	}

	return map[string]interface{}{"success": true, "text": ""}
}
