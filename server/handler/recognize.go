package handler

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"voicemore-server/audio"
	"voicemore-server/config"
	"voicemore-server/engine"
)

// Response is the standard API response envelope.
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// RecognizeData is the data payload for a successful recognition.
type RecognizeData struct {
	Text          string `json:"text"`
	Language      string `json:"language"`
	DurationMs    int    `json:"duration_ms"`
	ProcessTimeMs int64  `json:"process_time_ms"`
}

// RecognizeHandler handles POST /api/v1/recognize requests.
type RecognizeHandler struct {
	engine       *engine.Engine
	preprocessor *audio.Preprocessor
	cfg          *config.Config
}

// NewRecognizeHandler creates a new recognize handler.
func NewRecognizeHandler(eng *engine.Engine, cfg *config.Config) *RecognizeHandler {
	return &RecognizeHandler{
		engine:       eng,
		preprocessor: audio.NewPreprocessor(true, true),
		cfg:          cfg,
	}
}

// ServeHTTP handles the recognition request.
func (h *RecognizeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Only accept POST
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, Response{
			Code:    1001,
			Message: "method not allowed, use POST",
		})
		return
	}

	// Check engine readiness
	if !h.engine.IsReady() {
		writeJSON(w, http.StatusServiceUnavailable, Response{
			Code:    2002,
			Message: "engine not ready",
		})
		return
	}

	// Parse multipart form with size limit
	if err := r.ParseMultipartForm(h.cfg.MaxFileSize); err != nil {
		writeJSON(w, http.StatusBadRequest, Response{
			Code:    1002,
			Message: "audio file too large or invalid multipart form",
		})
		return
	}

	// Get audio file
	file, header, err := r.FormFile("audio")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, Response{
			Code:    1001,
			Message: "audio file is required",
		})
		return
	}
	defer file.Close()

	// Check file size
	if header.Size > h.cfg.MaxFileSize {
		writeJSON(w, http.StatusBadRequest, Response{
			Code:    1002,
			Message: "audio file too large",
		})
		return
	}

	// Get optional language hint
	language := r.FormValue("language")
	if language == "" {
		language = "auto"
	}

	// Decode WAV
	samples, wavInfo, err := audio.DecodeWAV(file)
	if err != nil {
		log.Printf("[recognize] WAV decode error: %v", err)
		errMsg := err.Error()
		code := 1003
		if strings.Contains(errMsg, "sample rate") || strings.Contains(errMsg, "bits per sample") {
			code = 1003
		}
		writeJSON(w, http.StatusBadRequest, Response{
			Code:    code,
			Message: "unsupported audio format: " + errMsg,
		})
		return
	}

	// Validate duration
	if wavInfo.DurationMs < h.cfg.MinDurationMs {
		writeJSON(w, http.StatusBadRequest, Response{
			Code:    1004,
			Message: "audio too short",
		})
		return
	}
	if wavInfo.DurationMs > h.cfg.MaxDurationSec*1000 {
		writeJSON(w, http.StatusBadRequest, Response{
			Code:    1005,
			Message: "audio too long",
		})
		return
	}

	log.Printf("[recognize] Audio: %dms, %d samples, file=%s",
		wavInfo.DurationMs, wavInfo.NumSamples, header.Filename)

	// Preprocess audio
	segments := h.preprocessor.Process(samples)
	if len(segments) == 0 {
		writeJSON(w, http.StatusOK, Response{
			Code:    0,
			Message: "ok",
			Data: RecognizeData{
				Text:          "",
				Language:      language,
				DurationMs:    wavInfo.DurationMs,
				ProcessTimeMs: 0,
			},
		})
		return
	}

	// Recognize each segment and concatenate results
	startTime := time.Now()
	var resultTexts []string

	for i, seg := range segments {
		text, err := h.engine.Recognize(seg)
		if err != nil {
			log.Printf("[recognize] Engine error on segment %d: %v", i, err)
			writeJSON(w, http.StatusInternalServerError, Response{
				Code:    2001,
				Message: "recognition failed",
			})
			return
		}
		text = strings.TrimSpace(text)
		if text != "" {
			resultTexts = append(resultTexts, text)
		}
	}

	processTime := time.Since(startTime).Milliseconds()
	finalText := strings.Join(resultTexts, "")

	log.Printf("[recognize] Result: \"%s\" (process=%dms, segments=%d)",
		finalText, processTime, len(segments))

	writeJSON(w, http.StatusOK, Response{
		Code:    0,
		Message: "ok",
		Data: RecognizeData{
			Text:          finalText,
			Language:      language,
			DurationMs:    wavInfo.DurationMs,
			ProcessTimeMs: processTime,
		},
	})
}

// writeJSON writes a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, resp Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(resp); err != nil {
		log.Printf("[handler] JSON encode error: %v", err)
		return
	}
	w.Write(buf.Bytes())
}
