package correction

import (
	"context"
	"testing"
	"voicemore/internal/config"
)

func TestCorrectWithAlibaba(t *testing.T) {
	cfg := &config.CorrectionConfig{
		Enabled:   true,
		Provider:  "alibaba",
		Endpoint:  "https://dashscope.aliyuncs.com/compatible-mode/v1",
		APIKey:    "sk-0b4f4fa2557d45bfba6a8ea22536aa15",
		Model:     "qwen-plus",
		TimeoutMs: 10000,
	}
	c := New(cfg)
	if !c.IsEnabled() {
		t.Fatal("corrector should be enabled")
	}

	result := c.Correct(context.Background(), "今天天气真好啊，我们出去万儿吧")
	t.Logf("Input:  今天天气真好啊，我们出去万儿吧")
	t.Logf("Output: %s", result)

	if result == "" {
		t.Error("correction returned empty string")
	}
}
