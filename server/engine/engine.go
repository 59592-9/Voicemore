package engine

import (
	"errors"
	"sync"
)

// ErrNotReady is returned when the engine has not been initialized.
var ErrNotReady = errors.New("engine not ready")

// Engine wraps a platform-specific recognizer with thread-safe access.
type Engine struct {
	mu    sync.Mutex
	hw    string
	ready bool

	// Platform-specific callbacks, set by New() in platform files.
	doRecognize func(samples []float32) (string, error)
	doClose     func()
}

// IsReady reports whether the engine is loaded and ready.
func (e *Engine) IsReady() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.ready
}

// HardwareInfo returns a human-readable description of the hardware backend.
func (e *Engine) HardwareInfo() string {
	return e.hw
}

// Recognize performs speech recognition on float32 PCM samples (16kHz mono).
// This method is thread-safe; concurrent calls are serialized via mutex.
func (e *Engine) Recognize(samples []float32) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.ready {
		return "", ErrNotReady
	}

	return e.doRecognize(samples)
}

// Close releases engine resources.
func (e *Engine) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.ready && e.doClose != nil {
		e.doClose()
		e.ready = false
	}
}
