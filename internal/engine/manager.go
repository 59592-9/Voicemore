package engine

import (
	"fmt"
	"voicemore/internal/logger"
)

// Manager selects the active ASR engine and handles fallback to local.
type Manager struct {
	local   Engine
	active  Engine
	engines map[string]Engine
}

func NewManager(localEngine Engine) *Manager {
	m := &Manager{
		local:   localEngine,
		active:  localEngine,
		engines: make(map[string]Engine),
	}
	if localEngine != nil {
		m.engines["local"] = localEngine
	}
	return m
}

func (m *Manager) Register(name string, eng Engine) {
	m.engines[name] = eng
}

func (m *Manager) SetActive(name string) error {
	eng, ok := m.engines[name]
	if !ok {
		return fmt.Errorf("unknown engine: %s", name)
	}
	m.active = eng
	logger.Info("Active ASR engine set to: %s", name)
	return nil
}

func (m *Manager) SetLocal(eng Engine) {
	m.local = eng
	m.engines["local"] = eng
	if m.active == nil {
		m.active = eng
	}
}

// Recognize runs ASR on the active engine, falling back to local on error.
// Returns the recognized text, the name of the engine that produced the result, and any error.
func (m *Manager) Recognize(samples []float32) (string, string, error) {
	if m.active == nil {
		return "", "", fmt.Errorf("no ASR engine available")
	}
	text, err := m.active.Recognize(samples)
	if err != nil {
		if m.active.IsOnline() && m.local != nil && m.active != m.local {
			logger.Error("Cloud ASR (%s) failed: %v, falling back to local", m.active.Name(), err)
			text, err = m.local.Recognize(samples)
			return text, m.local.Name(), err
		}
		return "", m.active.Name(), err
	}
	return text, m.active.Name(), nil
}

func (m *Manager) Name() string {
	if m.active == nil {
		return "none"
	}
	return m.active.Name()
}

func (m *Manager) IsOnline() bool {
	if m.active == nil {
		return false
	}
	return m.active.IsOnline()
}

func (m *Manager) HardwareInfo() string {
	if m.active == nil {
		return "No engine"
	}
	return m.active.HardwareInfo()
}

func (m *Manager) Close() {
	for _, eng := range m.engines {
		eng.Close()
	}
}

func (m *Manager) Active() Engine { return m.active }
func (m *Manager) Local() Engine  { return m.local }
