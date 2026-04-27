package handler

import (
	"net/http"
	"time"

	"voicemore-server/engine"
)

// HealthData is the data payload for the health check response.
type HealthData struct {
	Status        string `json:"status"`
	Engine        string `json:"engine"`
	Hardware      string `json:"hardware"`
	ModelLoaded   bool   `json:"model_loaded"`
	UptimeSeconds int64  `json:"uptime_seconds"`
}

// HealthHandler handles GET /api/v1/health requests.
type HealthHandler struct {
	engine    *engine.Engine
	startTime time.Time
}

// NewHealthHandler creates a new health handler.
func NewHealthHandler(eng *engine.Engine) *HealthHandler {
	return &HealthHandler{
		engine:    eng,
		startTime: time.Now(),
	}
}

// ServeHTTP handles the health check request.
func (h *HealthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, Response{
			Code:    1001,
			Message: "method not allowed, use GET",
		})
		return
	}

	ready := h.engine.IsReady()
	status := "ready"
	if !ready {
		status = "loading"
	}

	uptime := int64(time.Since(h.startTime).Seconds())

	writeJSON(w, http.StatusOK, Response{
		Code:    0,
		Message: "ok",
		Data: HealthData{
			Status:        status,
			Engine:        "sensevoice",
			Hardware:      h.engine.HardwareInfo(),
			ModelLoaded:   ready,
			UptimeSeconds: uptime,
		},
	})
}
