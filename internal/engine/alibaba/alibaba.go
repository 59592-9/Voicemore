package alibaba

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"voicemore/internal/engine"
	"voicemore/internal/logger"
)

type Engine struct {
	endpoint string
	apiKey   string
	model    string
	client   *http.Client
}

func New(endpoint, apiKey, model string) *Engine {
	if endpoint == "" {
		endpoint = "https://dashscope.aliyuncs.com"
	}
	if model == "" {
		model = "qwen3-asr-flash"
	}
	return &Engine{
		endpoint: endpoint,
		apiKey:   apiKey,
		model:    model,
		client:   &http.Client{Timeout: 30 * time.Second},
	}
}

func (e *Engine) Name() string         { return "alibaba" }
func (e *Engine) IsOnline() bool       { return true }
func (e *Engine) HardwareInfo() string { return "Alibaba Bailian ASR" }
func (e *Engine) Close()               {}

func (e *Engine) Recognize(samples []float32) (string, error) {
	wavData := engine.SamplesToWAV(samples)
	audioBase64 := base64.StdEncoding.EncodeToString(wavData)
	dataURI := "data:audio/wav;base64," + audioBase64

	reqBody := map[string]interface{}{
		"model": e.model,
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
		return "", fmt.Errorf("alibaba: marshal request: %w", err)
	}

	url := strings.TrimRight(e.endpoint, "/") + "/api/v1/services/aigc/multimodal-generation/generation"

	req, err := http.NewRequest("POST", url, bytes.NewReader(jsonData))
	if err != nil {
		return "", fmt.Errorf("alibaba: create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if e.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+e.apiKey)
	}

	resp, err := e.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("alibaba: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("alibaba: read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("alibaba: HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	return parseResponse(respBody)
}

func parseResponse(body []byte) (string, error) {
	var result struct {
		Output struct {
			Choices []struct {
				Message struct {
					Content json.RawMessage `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		} `json:"output"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		logger.Error("alibaba: parse response: %v, body: %s", err, string(body))
		return "", fmt.Errorf("alibaba: parse response: %w", err)
	}

	if len(result.Output.Choices) == 0 {
		return "", nil
	}

	raw := result.Output.Choices[0].Message.Content

	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text, nil
	}

	var items []struct {
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &items) == nil && len(items) > 0 {
		return items[0].Text, nil
	}

	return "", nil
}
