package history

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"
	"voicemore/internal/appdir"
	"voicemore/internal/logger"
)

// Entry represents a single recognition history item with pipeline metadata.
type Entry struct {
	Text      string `json:"text"`
	Timestamp int64  `json:"timestamp"`

	ASREngine          string `json:"asrEngine,omitempty"`
	ASRModel           string `json:"asrModel,omitempty"`
	ASRRawResult       string `json:"asrRawResult,omitempty"`
	CorrectionUsed     bool   `json:"correctionUsed,omitempty"`
	CorrectionProvider string `json:"correctionProvider,omitempty"`
	CorrectionModel    string `json:"correctionModel,omitempty"`
}

// RecognitionResult holds pipeline data for a single recognition.
type RecognitionResult struct {
	FinalText          string
	ASREngine          string
	ASRModel           string
	ASRRawResult       string
	CorrectionUsed     bool
	CorrectionProvider string
	CorrectionModel    string
}

// Store manages recognition history with JSON file persistence.
type Store struct {
	mu      sync.Mutex
	entries []Entry
	path    string
}

type fileData struct {
	Entries []Entry `json:"entries"`
}

// New creates a new history store, loading existing data from disk.
func New() *Store {
	s := &Store{
		path: historyPath(),
	}
	s.load()
	return s
}

// isTooShort returns true if text is noise (single word/character with optional punctuation).
func isTooShort(text string) bool {
	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsPunct(r) || unicode.IsSpace(r) || unicode.IsSymbol(r) {
			return -1
		}
		return r
	}, text)
	if len(cleaned) == 0 {
		return true
	}
	words := strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsPunct(r) || unicode.IsSymbol(r) {
			return ' '
		}
		return r
	}, text))
	return len(words) <= 1
}

// AddResult inserts a new entry with full pipeline metadata and persists to disk.
// The pipeline is responsible for quality filtering; no isTooShort check is applied here.
func (s *Store) AddResult(result RecognitionResult) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry := Entry{
		Text:               result.FinalText,
		Timestamp:          time.Now().UnixMilli(),
		ASREngine:          result.ASREngine,
		ASRModel:           result.ASRModel,
		ASRRawResult:       result.ASRRawResult,
		CorrectionUsed:     result.CorrectionUsed,
		CorrectionProvider: result.CorrectionProvider,
		CorrectionModel:    result.CorrectionModel,
	}

	s.entries = append([]Entry{entry}, s.entries...)
	s.save()
}

// Add inserts a new entry (legacy, no pipeline metadata) and persists to disk.
func (s *Store) Add(text string) {
	if isTooShort(text) {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	entry := Entry{
		Text:      text,
		Timestamp: time.Now().UnixMilli(),
	}
	s.entries = append([]Entry{entry}, s.entries...)
	s.save()
}

// GetAll returns all history entries (newest first).
func (s *Store) GetAll() []Entry {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]Entry, len(s.entries))
	copy(result, s.entries)
	return result
}

// Delete removes an entry by its timestamp.
func (s *Store) Delete(timestamp int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, e := range s.entries {
		if e.Timestamp == timestamp {
			s.entries = append(s.entries[:i], s.entries[i+1:]...)
			s.save()
			return
		}
	}
}

// ClearAll removes all entries.
func (s *Store) ClearAll() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.entries = nil
	s.save()
}

func (s *Store) load() {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return
	}

	var fd fileData
	if err := json.Unmarshal(data, &fd); err != nil {
		logger.Error("Failed to parse history: %v", err)
		return
	}

	s.entries = fd.Entries
}

func (s *Store) save() {
	fd := fileData{
		Entries: s.entries,
	}

	data, err := json.MarshalIndent(fd, "", "  ")
	if err != nil {
		logger.Error("Failed to marshal history: %v", err)
		return
	}

	if err := os.WriteFile(s.path, data, 0644); err != nil {
		logger.Error("Failed to save history: %v", err)
	}
}

func historyPath() string {
	return filepath.Join(appdir.DataDir(), "history.json")
}