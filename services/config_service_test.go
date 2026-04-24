package services

import (
	"testing"
	"voicemore/internal/config"
)

func TestCorrectionAPI(t *testing.T) {
	cfg := config.Default()
	svc := NewConfigService(cfg)
	result := svc.TestCorrection()
	t.Logf("Correction test result: %v", result)
	if success, ok := result["success"].(bool); !ok || !success {
		t.Errorf("correction test failed: %v", result["error"])
	}
}

func TestCustomASR(t *testing.T) {
	cfg := config.Default()
	svc := NewConfigService(cfg)
	result := svc.TestASRConnection("custom")
	t.Logf("Custom ASR test result: %v", result)
	if success, ok := result["success"].(bool); !ok || !success {
		t.Errorf("custom ASR test failed: %v", result["error"])
	}
}
