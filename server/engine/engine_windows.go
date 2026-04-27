//go:build windows

package engine

import (
	"fmt"
	"log"
	"strings"

	_ "github.com/k2-fsa/sherpa-onnx-go-windows"
	sherpa "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"
)

// New creates and initializes a new SenseVoice recognition engine on Windows.
// This file enables local development and testing on Windows.
func New(modelPath, tokensPath, provider string, numThreads int) (*Engine, error) {
	log.Printf("[engine] Loading model: %s", modelPath)
	log.Printf("[engine] Tokens: %s", tokensPath)
	log.Printf("[engine] Provider: %s, Threads: %d", provider, numThreads)

	// On Windows, try DirectML first, then CPU
	providers := []string{provider}
	if provider == "cpu" {
		providers = []string{"directml", "cpu"}
	}

	for _, p := range providers {
		config := sherpa.OfflineRecognizerConfig{}
		config.FeatConfig.SampleRate = 16000
		config.FeatConfig.FeatureDim = 80
		config.ModelConfig.SenseVoice.Model = modelPath
		config.ModelConfig.SenseVoice.UseInverseTextNormalization = 1
		config.ModelConfig.Tokens = tokensPath
		config.ModelConfig.NumThreads = numThreads
		config.ModelConfig.Provider = p
		config.DecodingMethod = "greedy_search"

		recognizer := sherpa.NewOfflineRecognizer(&config)
		if recognizer == nil {
			log.Printf("[engine] Failed to init with provider=%s, trying next", p)
			continue
		}

		info := fmt.Sprintf("SenseVoice · %s", strings.ToUpper(p))
		log.Printf("[engine] Initialized: %s", info)

		eng := &Engine{
			hw:    info,
			ready: true,
		}
		eng.doRecognize = func(samples []float32) (string, error) {
			stream := sherpa.NewOfflineStream(recognizer)
			defer sherpa.DeleteOfflineStream(stream)
			stream.AcceptWaveform(16000, samples)
			recognizer.Decode(stream)
			result := stream.GetResult()
			return result.Text, nil
		}
		eng.doClose = func() {
			sherpa.DeleteOfflineRecognizer(recognizer)
			log.Printf("[engine] Closed")
		}

		return eng, nil
	}

	return nil, fmt.Errorf("failed to initialize sherpa-onnx with any provider")
}
