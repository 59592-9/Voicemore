package history

import (
	"os"
	"path/filepath"
	"testing"
)

func tempStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	s := &Store{
		path: filepath.Join(dir, "history.json"),
	}
	return s
}

func TestAddResult_StoresPipelineFields(t *testing.T) {
	s := tempStore(t)
	s.AddResult(RecognitionResult{
		FinalText:          "corrected text",
		ASREngine:          "alibaba",
		ASRModel:           "paraformer",
		ASRRawResult:       "raw text",
		CorrectionUsed:     true,
		CorrectionProvider: "alibaba",
		CorrectionModel:    "qwen-plus",
	})

	entries := s.GetAll()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	e := entries[0]
	if e.Text != "corrected text" {
		t.Errorf("Text = %q, want %q", e.Text, "corrected text")
	}
	if e.ASREngine != "alibaba" {
		t.Errorf("ASREngine = %q, want %q", e.ASREngine, "alibaba")
	}
	if e.ASRModel != "paraformer" {
		t.Errorf("ASRModel = %q, want %q", e.ASRModel, "paraformer")
	}
	if e.ASRRawResult != "raw text" {
		t.Errorf("ASRRawResult = %q, want %q", e.ASRRawResult, "raw text")
	}
	if !e.CorrectionUsed {
		t.Error("CorrectionUsed = false, want true")
	}
	if e.CorrectionProvider != "alibaba" {
		t.Errorf("CorrectionProvider = %q, want %q", e.CorrectionProvider, "alibaba")
	}
	if e.CorrectionModel != "qwen-plus" {
		t.Errorf("CorrectionModel = %q, want %q", e.CorrectionModel, "qwen-plus")
	}
}

func TestAddResult_NoCap(t *testing.T) {
	s := tempStore(t)
	for i := 0; i < 100; i++ {
		s.AddResult(RecognitionResult{
			FinalText: "entry",
			ASREngine: "local",
			ASRModel:  "sensevoice",
		})
	}
	entries := s.GetAll()
	if len(entries) != 100 {
		t.Errorf("expected 100 entries (no cap), got %d", len(entries))
	}
}

func TestBackwardCompatLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")

	oldData := []byte(`{
		"retentionDays": 30,
		"entries": [
			{"text": "old entry", "timestamp": 1713600000000}
		]
	}`)
	if err := os.WriteFile(path, oldData, 0644); err != nil {
		t.Fatal(err)
	}

	s := &Store{path: path}
	s.load()

	entries := s.GetAll()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Text != "old entry" {
		t.Errorf("Text = %q, want %q", entries[0].Text, "old entry")
	}
	if entries[0].ASREngine != "" {
		t.Errorf("ASREngine = %q, want empty", entries[0].ASREngine)
	}
}

func TestAdd_LegacyStillWorks(t *testing.T) {
	s := tempStore(t)
	s.Add("hello world test")
	entries := s.GetAll()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Text != "hello world test" {
		t.Errorf("Text = %q, want %q", entries[0].Text, "hello world test")
	}
}