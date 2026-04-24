package custom

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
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
	return &Engine{
		endpoint: endpoint,
		apiKey:   apiKey,
		model:    model,
		client:   &http.Client{Timeout: 30 * time.Second},
	}
}

func (e *Engine) Name() string         { return "custom" }
func (e *Engine) IsOnline() bool       { return true }
func (e *Engine) HardwareInfo() string { return "麟动语音 (" + e.endpoint + ")" }
func (e *Engine) Close()               {}

func (e *Engine) Recognize(samples []float32) (string, error) {
	wavData := engine.SamplesToWAV(samples)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "audio.wav")
	if err != nil {
		return "", fmt.Errorf("custom: create form file: %w", err)
	}
	if _, err := part.Write(wavData); err != nil {
		return "", fmt.Errorf("custom: write audio: %w", err)
	}
	writer.Close()

	req, err := http.NewRequest("POST", e.endpoint, &body)
	if err != nil {
		return "", fmt.Errorf("custom: create request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Accept", "application/json")
	if e.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+e.apiKey)
	}

	// Add model as query parameter if specified
	if e.model != "" {
		q := req.URL.Query()
		q.Set("model", e.model)
		req.URL.RawQuery = q.Encode()
	}

	resp, err := e.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("custom: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("custom: read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("custom: HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	// Try the wrapped format first: {"code": "200", "data": {"text": "..."}}
	var wrapped struct {
		Code string `json:"code"`
		Data struct {
			Text string `json:"text"`
		} `json:"data"`
	}
	if err := json.Unmarshal(respBody, &wrapped); err == nil && wrapped.Data.Text != "" {
		return wrapped.Data.Text, nil
	}

	// Fallback: plain {"text": "..."}
	var plain struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(respBody, &plain); err != nil {
		logger.Error("custom: parse response: %v, body: %s", err, string(respBody))
		return "", fmt.Errorf("custom: parse response: %w", err)
	}
	return plain.Text, nil
}
