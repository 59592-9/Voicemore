package volcengine

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"voicemore/internal/engine"
	"voicemore/internal/logger"

	"github.com/google/uuid"
)

type Engine struct {
	endpoint   string
	apiKey     string
	resourceID string
	client     *http.Client
}

func New(endpoint, apiKey, resourceID string) *Engine {
	if endpoint == "" {
		endpoint = "https://openspeech.bytedance.com"
	}
	if resourceID == "" {
		resourceID = "volc.bigasr.auc"
	}
	return &Engine{
		endpoint:   endpoint,
		apiKey:     apiKey,
		resourceID: resourceID,
		client:     &http.Client{Timeout: 30 * time.Second},
	}
}

func (e *Engine) Name() string         { return "volcengine" }
func (e *Engine) IsOnline() bool       { return true }
func (e *Engine) HardwareInfo() string { return "Volcengine ASR" }
func (e *Engine) Close()               {}

func (e *Engine) Recognize(samples []float32) (string, error) {
	wavData := engine.SamplesToWAV(samples)
	audioBase64 := base64.StdEncoding.EncodeToString(wavData)

	requestID := uuid.New().String()

	text, err := e.submitAndQuery(audioBase64, requestID)
	if err != nil {
		return "", fmt.Errorf("volcengine: %w", err)
	}
	return text, nil
}

type submitRequest struct {
	User    submitUser    `json:"user"`
	Audio   submitAudio   `json:"audio"`
	Request submitParams  `json:"request"`
}

type submitUser struct {
	UID string `json:"uid"`
}

type submitAudio struct {
	Format   string `json:"format"`
	Data     string `json:"data"`
	Codec    string `json:"codec"`
	Rate     int    `json:"rate"`
	Bits     int    `json:"bits"`
	Channel  int    `json:"channel"`
	Language string `json:"language"`
}

type submitParams struct {
	ModelName      string `json:"model_name"`
	EnableITN      bool   `json:"enable_itn"`
	EnablePunc     bool   `json:"enable_punc"`
	ShowUtterances bool   `json:"show_utterances"`
}

type queryResponse struct {
	Result struct {
		Text string `json:"text"`
	} `json:"result"`
	Header struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"header"`
}

func (e *Engine) submitAndQuery(audioBase64, requestID string) (string, error) {
	reqBody := submitRequest{
		User: submitUser{UID: "voicemore"},
		Audio: submitAudio{
			Format:   "wav",
			Data:     audioBase64,
			Codec:    "raw",
			Rate:     16000,
			Bits:     16,
			Channel:  1,
			Language: "zh-CN",
		},
		Request: submitParams{
			ModelName:      "bigmodel",
			EnableITN:      true,
			EnablePunc:     true,
			ShowUtterances: true,
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal submit request: %w", err)
	}

	submitURL := e.endpoint + "/api/v3/auc/bigmodel/submit"
	req, err := http.NewRequest("POST", submitURL, bytes.NewReader(jsonData))
	if err != nil {
		return "", fmt.Errorf("create submit request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Api-Key", e.apiKey)
	req.Header.Set("X-Api-Resource-Id", e.resourceID)
	req.Header.Set("X-Api-Request-Id", requestID)
	req.Header.Set("X-Api-Sequence", "-1")

	resp, err := e.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("submit request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read submit response: %w", err)
	}

	statusCode := resp.Header.Get("X-Api-Status-Code")
	logID := resp.Header.Get("X-Tt-Logid")

	if statusCode != "20000000" && statusCode != "20000001" && statusCode != "20000002" {
		return "", fmt.Errorf("submit failed (status=%s): %s", statusCode, string(body))
	}

	logger.Info("volcengine: submitted task %s, status=%s", requestID, statusCode)

	// If already complete, parse result directly
	if statusCode == "20000000" {
		return e.parseResult(body)
	}

	// Poll for result
	return e.pollResult(requestID, logID)
}

func (e *Engine) pollResult(requestID, logID string) (string, error) {
	queryURL := e.endpoint + "/api/v3/auc/bigmodel/query"

	for i := 0; i < 30; i++ {
		time.Sleep(500 * time.Millisecond)

		req, err := http.NewRequest("POST", queryURL, bytes.NewReader([]byte("{}")))
		if err != nil {
			return "", fmt.Errorf("create query request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Api-Key", e.apiKey)
		req.Header.Set("X-Api-Resource-Id", e.resourceID)
		req.Header.Set("X-Api-Request-Id", requestID)
		if logID != "" {
			req.Header.Set("X-Tt-Logid", logID)
		}

		resp, err := e.client.Do(req)
		if err != nil {
			logger.Error("volcengine: query failed: %v", err)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			continue
		}

		statusCode := resp.Header.Get("X-Api-Status-Code")

		switch statusCode {
		case "20000000": // Success
			return e.parseResult(body)
		case "20000001", "20000002": // Processing / Queued
			continue
		case "20000003": // Silent audio
			return "", nil
		default:
			return "", fmt.Errorf("query failed (status=%s): %s", statusCode, string(body))
		}
	}

	return "", fmt.Errorf("recognition timed out after 15s")
}

func (e *Engine) parseResult(body []byte) (string, error) {
	var resp queryResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		logger.Error("volcengine: parse response: %v, body: %s", err, string(body))
		return "", fmt.Errorf("parse response: %w", err)
	}
	return resp.Result.Text, nil
}
