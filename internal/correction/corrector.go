package correction

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
	"voicemore/internal/config"
	"voicemore/internal/logger"
)

const systemPrompt = "你是一个ASR文本转写专家。你的任务是将ASR识别文本修正为正确的文本。\n\n修正规则：\n1. 同音字错误：如\"昊天\"→\"后天\"、\"瑞艾克特\"→\"React\"、\"灰机\"→\"飞机\"\n2. 删除填充词/语气词：删除\"那个…那个\"、\"嗯\"、\"啊\"等\n3. 保持语义不变：只修正错误，不改变原意\n\n注意：\n- 如果ASR识别正确，直接返回原文本\n- 如果无法确定，保持原文本"

const userPromptPrefix = "请修正以下ASR识别文本："

var thinkTagRe = regexp.MustCompile(`(?s)<think>.*?</think>\s*`)

type Corrector struct {
	cfg    *config.CorrectionConfig
	client *http.Client
}

func New(cfg *config.CorrectionConfig) *Corrector {
	timeout := time.Duration(cfg.TimeoutMs) * time.Millisecond
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	return &Corrector{
		cfg:    cfg,
		client: &http.Client{Timeout: timeout},
	}
}

func (c *Corrector) IsEnabled() bool {
	return c.cfg != nil && c.cfg.Enabled && c.cfg.Endpoint != "" && c.cfg.Model != ""
}

// Correct sends ASR text to the LLM API and returns corrected text.
// Returns the original text on any error.
func (c *Corrector) Correct(ctx context.Context, text string) string {
	if !c.IsEnabled() {
		return text
	}
	// Skip short text (< 5 runes)
	if len([]rune(text)) < 5 {
		return text
	}

	corrected, err := c.callAPI(ctx, text)
	if err != nil {
		logger.Error("LLM correction failed: %v", err)
		return text
	}
	if corrected == "" {
		logger.Info("LLM correction returned empty, using original")
		return text
	}

	logger.Info("LLM correction: %q -> %q", text, corrected)
	return corrected
}

func (c *Corrector) UpdateConfig(cfg *config.CorrectionConfig) {
	c.cfg = cfg
	timeout := time.Duration(cfg.TimeoutMs) * time.Millisecond
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	c.client.Timeout = timeout
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
	TopP        float64       `json:"top_p"`
	ExtraBody   *extraBody    `json:"extra_body,omitempty"`
}

type extraBody struct {
	EnableThinking bool `json:"enable_thinking"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func (c *Corrector) callAPI(ctx context.Context, text string) (string, error) {
	reqBody := chatRequest{
		Model: c.cfg.Model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPromptPrefix + text},
		},
		Temperature: 0.7,
		TopP:        0.8,
	}
	if c.cfg.EnableThinking {
		reqBody.ExtraBody = &extraBody{EnableThinking: true}
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	endpoint := c.cfg.Endpoint
	if len(endpoint) > 0 && endpoint[len(endpoint)-1] != '/' {
		endpoint += "/"
	}
	endpoint += "chat/completions"

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(jsonData))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	var chatResp chatResponse
	if err := json.Unmarshal(body, &chatResp); err != nil {
		return "", fmt.Errorf("parse response: %w", err)
	}
	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}
	content := chatResp.Choices[0].Message.Content
	// Strip <think>...</think> tags from response
	content = thinkTagRe.ReplaceAllString(content, "")
	content = strings.TrimSpace(content)
	return content, nil
}
