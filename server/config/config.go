package config

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

// Config holds all server configuration.
type Config struct {
	// HTTP server
	Port int
	Host string

	// Model paths
	ModelDir   string
	ModelPath  string
	TokensPath string

	// Audio constraints
	MaxFileSize    int64 // bytes
	MaxDurationSec int   // seconds
	MinDurationMs  int   // milliseconds

	// Engine
	NumThreads int
	Provider   string // "cpu" or "cuda"
}

// DefaultConfig returns the default configuration.
func DefaultConfig() *Config {
	return &Config{
		Port:           8080,
		Host:           "0.0.0.0",
		ModelDir:       "./models/sensevoice",
		MaxFileSize:    10 * 1024 * 1024, // 10MB
		MaxDurationSec: 60,
		MinDurationMs:  200,
		NumThreads:     4,
		Provider:       "cpu",
	}
}

// ParseFlags parses command-line flags into the config.
func (c *Config) ParseFlags() {
	flag.IntVar(&c.Port, "port", c.Port, "HTTP server port")
	flag.StringVar(&c.Host, "host", c.Host, "HTTP server bind address")
	flag.StringVar(&c.ModelDir, "model-dir", c.ModelDir, "Path to SenseVoice model directory")
	flag.IntVar(&c.NumThreads, "threads", c.NumThreads, "Number of inference threads")
	flag.StringVar(&c.Provider, "provider", c.Provider, "Inference provider: cpu or cuda")
	flag.Parse()

	// Resolve model file paths
	c.ModelPath = filepath.Join(c.ModelDir, "model.int8.onnx")
	if _, err := os.Stat(c.ModelPath); err != nil {
		// Fallback to non-quantized model
		c.ModelPath = filepath.Join(c.ModelDir, "model.onnx")
	}
	c.TokensPath = filepath.Join(c.ModelDir, "tokens.txt")
}

// Validate checks that required files exist.
func (c *Config) Validate() error {
	if _, err := os.Stat(c.ModelPath); err != nil {
		return fmt.Errorf("model file not found: %s", c.ModelPath)
	}
	if _, err := os.Stat(c.TokensPath); err != nil {
		return fmt.Errorf("tokens file not found: %s", c.TokensPath)
	}
	return nil
}

// ListenAddr returns the formatted listen address.
func (c *Config) ListenAddr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}
