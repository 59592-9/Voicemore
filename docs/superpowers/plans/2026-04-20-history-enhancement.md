# History Enhancement Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Enhance the history log to keep all entries (no cap/pruning), add time-based filtering and sorting, and store full pipeline metadata (ASR engine/model, correction provider/model, raw vs final result).

**Architecture:** Expand the `Entry` struct with pipeline fields. Remove the 50-entry cap and retention-based pruning. Modify `recognizeAndPaste()` to capture pipeline metadata from the engine manager and corrector. Update the Svelte frontend to replace the retention dropdown with time-range filtering, add a sort toggle, and show expandable pipeline details per entry. Backward-compatible with existing history.json files (old entries load fine with empty pipeline fields).

**Tech Stack:** Go 1.25 (backend), Svelte 5 + TypeScript (frontend), Wails v3 (IPC), JSON file storage

---

### Task 1: Enhance Entry Model and History Store

**Files:**
- Modify: `internal/history/history.go`
- Create: `internal/history/history_test.go`

- [ ] **Step 1: Write failing tests for the new Entry model and AddResult**

```go
// internal/history/history_test.go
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

	// Write old-format file (with retentionDays, without pipeline fields)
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
	// Pipeline fields should be zero-valued (empty strings, false)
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
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2 && go test ./internal/history/ -v -run "TestAddResult|TestBackwardCompat|TestAdd_Legacy"`
Expected: Compilation error — `RecognitionResult` type and `AddResult` method not defined.

- [ ] **Step 3: Implement the enhanced Entry model and Store**

Replace the full `internal/history/history.go` with:

```go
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
func (s *Store) AddResult(result RecognitionResult) {
	if isTooShort(result.FinalText) {
		return
	}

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
```

Key changes:
- Added pipeline fields to `Entry` (with `omitempty` for backward compat)
- Added `RecognitionResult` struct and `AddResult` method
- Removed `maxEntries` cap (no 50-entry limit)
- Removed `retentionDays` field and all prune logic
- Removed `GetRetentionDays` / `SetRetentionDays` methods
- `fileData` no longer has `RetentionDays` — old JSON files with this field still parse fine (Go ignores unknown fields)

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2 && go test ./internal/history/ -v -run "TestAddResult|TestBackwardCompat|TestAdd_Legacy"`
Expected: All 4 tests PASS.

- [ ] **Step 5: Commit**

```bash
cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2
git add internal/history/history.go internal/history/history_test.go
git commit -m "feat(history): add pipeline metadata to Entry, remove entry cap and retention pruning"
```

---

### Task 2: Update Engine Manager Recognize Signature

**Files:**
- Modify: `internal/engine/manager.go`

- [ ] **Step 1: Update Manager.Recognize to return engine name**

In `internal/engine/manager.go`, replace the `Recognize` method:

```go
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
```

- [ ] **Step 2: Verify compilation**

Run: `cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2 && go build ./internal/engine/`
Expected: Compile error in `app.go` (caller expects 2 return values, now gets 3). This is expected — will be fixed in Task 3.

- [ ] **Step 3: Commit**

```bash
cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2
git add internal/engine/manager.go
git commit -m "feat(engine): return engine name from Manager.Recognize for pipeline logging"
```

---

### Task 3: Capture Pipeline Metadata in recognizeAndPaste

**Files:**
- Modify: `app.go` (lines 510-605, `recognizeAndPaste` method)

- [ ] **Step 1: Update recognizeAndPaste to capture and pass pipeline metadata**

Replace the `recognizeAndPaste` method in `app.go` (starting at line ~510) with:

```go
// recognizeAndPaste runs ASR on the recorded samples and pastes the result.
// Shared by both hold-to-talk and free-talk modes.
func (a *App) recognizeAndPaste(hasVoice bool, samples []float32) {
	// Snapshot config values under lock
	a.mu.Lock()
	soundFeedback := a.cfg.SoundFeedback
	hotkeyVK := a.cfg.HotkeyVK
	autoHide := a.cfg.AutoHide
	correctionEnabled := a.corrector != nil && a.corrector.IsEnabled()
	asrEngineCfg := a.cfg.ASREngine
	asrModel := "sensevoice"
	if asrEngineCfg != "" && asrEngineCfg != "local" {
		if cfg, ok := a.cfg.ASRConfigs[asrEngineCfg]; ok && cfg.Model != "" {
			asrModel = cfg.Model
		}
	}
	corrCfg := a.cfg.Correction
	a.mu.Unlock()

	if !hasVoice {
		logger.Info("No voice activity detected")
		a.indicator.SetStatus(overlay.StatusNoVoice, "无语音")
		a.delayedHideIf(autoHide, 1500)
		return
	}

	if len(samples) == 0 {
		a.indicator.SetStatus(overlay.StatusNoContent, "无内容")
		a.delayedHideIf(autoHide, 1500)
		return
	}

	// Audio preprocessing: DC offset, normalization, VAD segmentation
	segments := a.preprocessor.Process(samples)
	if len(segments) == 0 {
		a.indicator.SetStatus(overlay.StatusNoContent, "无内容")
		a.delayedHideIf(autoHide, 1500)
		return
	}

	// ASR: recognize each segment and concatenate
	var fullText string
	var actualEngine string
	for i, seg := range segments {
		var text string
		var err error

		if a.engineMgr != nil {
			var engName string
			text, engName, err = a.engineMgr.Recognize(seg)
			if actualEngine == "" && engName != "" {
				actualEngine = engName
			}
		} else if a.eng != nil {
			text, err = a.eng.Recognize(seg)
			if actualEngine == "" {
				actualEngine = a.eng.Name()
			}
		} else {
			a.indicator.SetStatus(overlay.StatusError, "错误")
			a.delayedHideIf(autoHide, 2000)
			return
		}

		if err != nil {
			logger.Error("Recognition failed for segment %d: %v", i, err)
			continue
		}
		if text != "" {
			if fullText != "" {
				fullText += " "
			}
			fullText += text
		}
	}

	// Text post-processing
	fullText = textproc.PostProcess(fullText)

	if fullText == "" {
		a.indicator.SetStatus(overlay.StatusNoContent, "无内容")
		a.delayedHideIf(autoHide, 1500)
		return
	}

	asrRawResult := fullText

	// LLM correction
	correctionUsed := false
	corrProvider := ""
	corrModel := ""
	if correctionEnabled {
		a.indicator.SetStatus(overlay.StatusCorrecting, "纠正中")
		corrected := a.corrector.Correct(a.ctx, fullText)
		if corrected != "" && corrected != fullText {
			correctionUsed = true
			corrProvider = corrCfg.Provider
			corrModel = corrCfg.Model
			fullText = corrected
		}
	}

	logger.Info("Recognized: %s", fullText)
	a.history.AddResult(history.RecognitionResult{
		FinalText:          fullText,
		ASREngine:          actualEngine,
		ASRModel:           asrModel,
		ASRRawResult:       asrRawResult,
		CorrectionUsed:     correctionUsed,
		CorrectionProvider: corrProvider,
		CorrectionModel:    corrModel,
	})

	a.waitForHotkeyRelease(hotkeyVK)

	if err := a.paster.Paste(fullText); err != nil {
		logger.Error("Paste failed, trying fallback: %v", err)
		if err := a.paster.TypeText(fullText); err != nil {
			logger.Error("Fallback type also failed: %v", err)
		}
	}

	a.indicator.SetStatus(overlay.StatusDone, "完成")
	if soundFeedback {
		sound.PlayDone()
	}
	a.delayedHideIf(autoHide, 2000)
}
```

Key changes vs original:
- Snapshot `asrEngineCfg`, `asrModel`, `corrCfg` under lock
- Capture `actualEngine` from `engineMgr.Recognize` (3rd return value) or `eng.Name()`
- Save `asrRawResult` before correction
- Track `correctionUsed`, `corrProvider`, `corrModel`
- Call `a.history.AddResult(...)` instead of `a.history.Add(fullText)`

- [ ] **Step 2: Verify full compilation**

Run: `cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2 && go build .`
Expected: Compiles successfully.

- [ ] **Step 3: Commit**

```bash
cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2
git add app.go
git commit -m "feat(pipeline): capture ASR engine/model and correction metadata in history"
```

---

### Task 4: Update HistoryService

**Files:**
- Modify: `services/history_service.go`

- [ ] **Step 1: Remove retention methods from HistoryService**

Replace `services/history_service.go` with:

```go
package services

import (
	"voicemore/internal/history"
)

// HistoryService provides recognition history to the frontend.
type HistoryService struct {
	store *history.Store
}

func NewHistoryService(store *history.Store) *HistoryService {
	return &HistoryService{store: store}
}

// GetAll returns all history entries (newest first).
func (s *HistoryService) GetAll() []history.Entry {
	return s.store.GetAll()
}

// Delete removes a single entry by timestamp.
func (s *HistoryService) Delete(timestamp int64) {
	s.store.Delete(timestamp)
}

// ClearAll removes all history entries.
func (s *HistoryService) ClearAll() {
	s.store.ClearAll()
}
```

Removed: `Add`, `GetRetentionDays`, `SetRetentionDays` (Add is called from Go backend directly; retention is removed).

- [ ] **Step 2: Verify compilation**

Run: `cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2 && go build .`
Expected: Compiles successfully.

- [ ] **Step 3: Commit**

```bash
cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2
git add services/history_service.go
git commit -m "refactor(history-service): remove retention methods, keep CRUD only"
```

---

### Task 5: Update Frontend - HistoryPage with Filtering, Sorting, Pipeline Details

**Files:**
- Modify: `frontend/src/components/settings/HistoryPage.svelte`

- [ ] **Step 1: Rewrite HistoryPage.svelte**

Replace the entire `frontend/src/components/settings/HistoryPage.svelte` with:

```svelte
<script lang="ts">
  import { Call } from '@wailsio/runtime'
  import { t } from '../../lib/i18n'

  interface HistoryEntry {
    text: string
    timestamp: number
    asrEngine?: string
    asrModel?: string
    asrRawResult?: string
    correctionUsed?: boolean
    correctionProvider?: string
    correctionModel?: string
  }

  let entries = $state<HistoryEntry[]>([])
  let copiedTs = $state<number | null>(null)
  let showConfirm = $state(false)
  let expandedTs = $state<number | null>(null)

  // Filter & sort state
  type TimeRange = 'all' | 'today' | '7days' | '30days'
  let timeRange = $state<TimeRange>('all')
  let sortAsc = $state(false) // false = newest first (default)
  let showTimeFilter = $state(false)

  const timeRangeKeys: Record<TimeRange, string> = {
    all: 'history.filterAll',
    today: 'history.filterToday',
    '7days': 'history.filter7days',
    '30days': 'history.filter30days',
  }
  const timeRangeValues: TimeRange[] = ['all', 'today', '7days', '30days']

  // Engine display names
  const engineNames: Record<string, string> = {
    sensevoice: 'SenseVoice',
    local: 'SenseVoice',
    alibaba: '阿里百炼',
    volcengine: '字节火山',
    custom: '麟动语音',
  }

  const correctionNames: Record<string, string> = {
    vllm: '麟动纠正',
    alibaba: '阿里百炼',
    volcengine: '字节火山',
  }

  function getEngineName(key: string): string {
    return engineNames[key] || key
  }

  function getCorrectionName(key: string): string {
    return correctionNames[key] || key
  }

  // Computed filtered & sorted entries
  let filteredEntries = $derived.by(() => {
    let result = entries

    // Time filter
    if (timeRange !== 'all') {
      const now = Date.now()
      let cutoff: number
      if (timeRange === 'today') {
        const d = new Date()
        d.setHours(0, 0, 0, 0)
        cutoff = d.getTime()
      } else if (timeRange === '7days') {
        cutoff = now - 7 * 24 * 60 * 60 * 1000
      } else {
        cutoff = now - 30 * 24 * 60 * 60 * 1000
      }
      result = result.filter(e => e.timestamp >= cutoff)
    }

    // Sort
    if (sortAsc) {
      result = [...result].sort((a, b) => a.timestamp - b.timestamp)
    }
    // Default order from backend is newest first, so no sorting needed for desc

    return result
  })

  async function loadHistory() {
    try {
      const list: any = await Call.ByName('voicemore/services.HistoryService.GetAll')
      entries = list || []
    } catch {
      entries = []
    }
  }

  function setTimeRange(range_: TimeRange) {
    timeRange = range_
    showTimeFilter = false
  }

  function toggleSort() {
    sortAsc = !sortAsc
  }

  function toggleExpand(ts: number) {
    expandedTs = expandedTs === ts ? null : ts
  }

  async function copyText(entry: HistoryEntry) {
    try {
      await navigator.clipboard.writeText(entry.text)
      copiedTs = entry.timestamp
      setTimeout(() => { if (copiedTs === entry.timestamp) copiedTs = null }, 1500)
    } catch {}
  }

  async function deleteEntry(timestamp: number) {
    try {
      await Call.ByName('voicemore/services.HistoryService.Delete', timestamp)
      entries = entries.filter(e => e.timestamp !== timestamp)
    } catch {}
  }

  async function clearAll() {
    showConfirm = false
    try {
      await Call.ByName('voicemore/services.HistoryService.ClearAll')
      entries = []
    } catch {}
  }

  function formatTime(ts: number): string {
    const date = new Date(ts)
    const now = new Date()
    const hours = date.getHours().toString().padStart(2, '0')
    const mins = date.getMinutes().toString().padStart(2, '0')
    const time = `${hours}:${mins}`

    const isToday = date.toDateString() === now.toDateString()
    if (isToday) return time

    const yesterday = new Date(now)
    yesterday.setDate(yesterday.getDate() - 1)
    if (date.toDateString() === yesterday.toDateString()) {
      return `${$t('history.yesterday')} ${time}`
    }

    const month = (date.getMonth() + 1).toString()
    const day = date.getDate().toString()
    return `${month}/${day} ${time}`
  }

  function closeDropdowns(e: MouseEvent) {
    const target = e.target as HTMLElement
    if (!target.closest('.time-filter-selector')) {
      showTimeFilter = false
    }
  }

  loadHistory()
</script>

<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="page" onclick={closeDropdowns}>
  <!-- Toolbar: time filter + sort + clear all -->
  <div class="toolbar">
    <div class="toolbar-left">
      <span class="toolbar-label">{$t('history.timeRange')}</span>
      <div class="time-filter-selector">
        <button class="filter-btn" onclick={() => showTimeFilter = !showTimeFilter}>
          <span>{$t(timeRangeKeys[timeRange])}</span>
          <svg class="chevron" class:open={showTimeFilter} width="10" height="6" viewBox="0 0 10 6" fill="none">
            <path d="M1 1L5 5L9 1" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>
          </svg>
        </button>
        {#if showTimeFilter}
          <div class="filter-dropdown">
            {#each timeRangeValues as val}
              <button
                class="filter-option"
                class:selected={timeRange === val}
                onclick={() => setTimeRange(val)}
              >
                {$t(timeRangeKeys[val])}
                {#if timeRange === val}
                  <svg width="12" height="9" viewBox="0 0 12 9" fill="none">
                    <path d="M1 4L4.5 7.5L11 1" stroke="var(--color-blue)" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>
                  </svg>
                {/if}
              </button>
            {/each}
          </div>
        {/if}
      </div>

      <button class="sort-btn" onclick={toggleSort} title={$t(sortAsc ? 'history.sortOldest' : 'history.sortNewest')}>
        <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
          <path d="M4 2v10M4 12L1.5 9.5M4 12l2.5-2.5" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round" opacity={sortAsc ? 1 : 0.35}/>
          <path d="M10 12V2M10 2L7.5 4.5M10 2l2.5 2.5" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round" opacity={sortAsc ? 0.35 : 1}/>
        </svg>
        <span class="sort-label">{$t(sortAsc ? 'history.sortOldest' : 'history.sortNewest')}</span>
      </button>
    </div>

    {#if entries.length > 0}
      <div class="toolbar-right">
        {#if showConfirm}
          <span class="confirm-text">{$t('history.clearConfirm')}</span>
          <button class="clear-btn confirm" onclick={clearAll}>{$t('history.clearAll')}</button>
          <button class="cancel-btn" onclick={() => showConfirm = false}>&times;</button>
        {:else}
          <button class="clear-btn" onclick={() => showConfirm = true}>{$t('history.clearAll')}</button>
        {/if}
      </div>
    {/if}
  </div>

  <!-- History list -->
  <div class="section list-section">
    {#if filteredEntries.length === 0}
      <div class="empty">
        <p class="empty-title">{$t('history.empty')}</p>
        <p class="empty-desc">{$t('history.emptyDesc')}</p>
      </div>
    {:else}
      {#each filteredEntries as entry, i}
        {#if i > 0}
          <div class="divider"></div>
        {/if}
        <div class="history-item">
          <div class="history-row">
            <div class="history-content">
              <span class="history-time">{formatTime(entry.timestamp)}</span>
              <span class="history-text">{entry.text}</span>
            </div>
            <div class="history-actions">
              {#if entry.asrEngine}
                <button class="action-btn expand-btn" class:expanded={expandedTs === entry.timestamp} onclick={() => toggleExpand(entry.timestamp)}>
                  <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
                    <path d="M4 6L7 9L10 6" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round"/>
                  </svg>
                </button>
              {/if}
              <button class="action-btn copy-btn" onclick={() => copyText(entry)}>
                {#if copiedTs === entry.timestamp}
                  <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
                    <path d="M2 7L5.5 10.5L12 4" stroke="var(--color-green)" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>
                  </svg>
                {:else}
                  <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
                    <rect x="5" y="5" width="7.5" height="7.5" rx="1.5" stroke="currentColor" stroke-width="1.2"/>
                    <path d="M9 5V3C9 2.17 8.33 1.5 7.5 1.5H3C2.17 1.5 1.5 2.17 1.5 3V7.5C1.5 8.33 2.17 9 3 9H5" stroke="currentColor" stroke-width="1.2"/>
                  </svg>
                {/if}
              </button>
              <button class="action-btn delete-btn" onclick={() => deleteEntry(entry.timestamp)}>
                <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
                  <path d="M3 3.5L11 11.5M11 3.5L3 11.5" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/>
                </svg>
              </button>
            </div>
          </div>

          <!-- Pipeline details (expandable) -->
          {#if expandedTs === entry.timestamp && entry.asrEngine}
            <div class="pipeline-details">
              <div class="pipeline-row">
                <span class="pipeline-label">{$t('history.pipelineASR')}</span>
                <span class="pipeline-value">{getEngineName(entry.asrEngine)}{entry.asrModel ? ` / ${entry.asrModel}` : ''}</span>
              </div>
              {#if entry.asrRawResult && entry.correctionUsed}
                <div class="pipeline-row">
                  <span class="pipeline-label">{$t('history.pipelineASRResult')}</span>
                  <span class="pipeline-value pipeline-text">{entry.asrRawResult}</span>
                </div>
              {/if}
              {#if entry.correctionUsed}
                <div class="pipeline-row">
                  <span class="pipeline-label">{$t('history.pipelineCorrection')}</span>
                  <span class="pipeline-value">{getCorrectionName(entry.correctionProvider || '')}{entry.correctionModel ? ` / ${entry.correctionModel}` : ''}</span>
                </div>
              {/if}
            </div>
          {/if}
        </div>
      {/each}
    {/if}
  </div>
</div>

<style>
  .page {
    display: flex;
    flex-direction: column;
    height: calc(100vh - 40px);
  }

  /* Toolbar */
  .toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: var(--spacing-md);
    padding: 0 2px;
  }

  .toolbar-left {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .toolbar-label {
    font-size: var(--font-size-sm);
    color: var(--color-secondary-label);
  }

  .toolbar-right {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  /* Time filter dropdown */
  .time-filter-selector {
    position: relative;
  }

  .filter-btn {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 3px 0;
    background: transparent;
    border: none;
    font-size: var(--font-size-sm);
    font-weight: 500;
    color: var(--color-blue);
    cursor: pointer;
    transition: opacity var(--transition-fast);
  }

  .filter-btn:hover { opacity: 0.65; }

  .chevron {
    color: var(--color-tertiary-label);
    transition: transform 0.2s ease;
    flex-shrink: 0;
  }

  .chevron.open {
    transform: rotate(180deg);
  }

  .filter-dropdown {
    position: absolute;
    left: 0;
    top: calc(100% + 4px);
    min-width: 120px;
    background: var(--color-bg-grouped-secondary);
    border: 1px solid var(--color-separator);
    border-radius: var(--radius-sm);
    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.12);
    z-index: 100;
    overflow: hidden;
  }

  .filter-option {
    display: flex;
    align-items: center;
    justify-content: space-between;
    width: 100%;
    padding: 7px 12px;
    background: transparent;
    border: none;
    font-size: var(--font-size-sm);
    color: var(--color-label);
    cursor: pointer;
    text-align: left;
    transition: background 0.15s ease;
  }

  .filter-option:hover {
    background: var(--color-bg-secondary);
  }

  .filter-option.selected {
    color: var(--color-blue);
    font-weight: 500;
  }

  .filter-option + .filter-option {
    border-top: 1px solid var(--color-separator);
  }

  /* Sort button */
  .sort-btn {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 3px 6px;
    background: transparent;
    border: none;
    font-size: var(--font-size-xs);
    color: var(--color-secondary-label);
    cursor: pointer;
    border-radius: var(--radius-sm);
    transition: all 0.15s ease;
  }

  .sort-btn:hover {
    background: var(--color-bg-secondary);
    color: var(--color-label);
  }

  .sort-label {
    white-space: nowrap;
  }

  /* Clear all */
  .clear-btn {
    padding: 3px 0;
    background: transparent;
    border: none;
    font-size: var(--font-size-sm);
    color: var(--color-tertiary-label);
    cursor: pointer;
    transition: color 0.15s ease;
  }

  .clear-btn:hover {
    color: var(--color-red);
  }

  .clear-btn.confirm {
    color: var(--color-red);
    font-weight: 500;
  }

  .confirm-text {
    font-size: var(--font-size-xs);
    color: var(--color-secondary-label);
  }

  .cancel-btn {
    padding: 0 4px;
    background: transparent;
    border: none;
    font-size: var(--font-size-base);
    color: var(--color-tertiary-label);
    cursor: pointer;
    line-height: 1;
  }

  .cancel-btn:hover { color: var(--color-label); }

  /* List */
  .section {
    background: var(--color-bg-grouped-secondary);
    border-radius: var(--radius-md);
    padding: var(--spacing-lg);
  }

  .list-section {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
  }

  .empty {
    text-align: center;
    padding: 40px 0;
  }

  .empty-title {
    font-size: var(--font-size-base);
    color: var(--color-secondary-label);
    font-weight: 500;
  }

  .empty-desc {
    font-size: var(--font-size-xs);
    color: var(--color-tertiary-label);
    margin-top: 6px;
  }

  .history-item {
    padding: 0;
  }

  .history-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 8px 0;
    gap: 12px;
  }

  .history-content {
    display: flex;
    align-items: baseline;
    gap: 10px;
    min-width: 0;
    flex: 1;
  }

  .history-time {
    font-size: var(--font-size-xs);
    color: var(--color-tertiary-label);
    white-space: nowrap;
    flex-shrink: 0;
    min-width: 40px;
  }

  .history-text {
    font-size: var(--font-size-sm);
    color: var(--color-label);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .history-actions {
    display: flex;
    gap: 4px;
    flex-shrink: 0;
    opacity: 0;
    transition: opacity 0.15s ease;
  }

  .history-row:hover .history-actions {
    opacity: 1;
  }

  .action-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    border: none;
    background: transparent;
    border-radius: var(--radius-sm);
    color: var(--color-tertiary-label);
    cursor: pointer;
    transition: all 0.15s ease;
  }

  .action-btn:hover {
    background: var(--color-bg-secondary);
  }

  .expand-btn {
    transition: transform 0.2s ease, all 0.15s ease;
  }

  .expand-btn.expanded {
    transform: rotate(180deg);
  }

  .expand-btn:hover {
    color: var(--color-blue);
  }

  .copy-btn:hover {
    color: var(--color-blue);
  }

  .delete-btn:hover {
    color: var(--color-red);
  }

  /* Pipeline details */
  .pipeline-details {
    padding: 6px 0 8px 50px;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .pipeline-row {
    display: flex;
    align-items: baseline;
    gap: 8px;
    font-size: var(--font-size-xs);
  }

  .pipeline-label {
    color: var(--color-tertiary-label);
    white-space: nowrap;
    min-width: 56px;
  }

  .pipeline-value {
    color: var(--color-secondary-label);
  }

  .pipeline-text {
    font-style: italic;
    word-break: break-all;
  }

  .divider {
    height: 1px;
    background: var(--color-separator);
  }
</style>
```

Key UI changes:
- Replaced retention dropdown with **time range filter** (All / Today / 7 Days / 30 Days)
- Added **sort toggle** button (newest/oldest first)
- Added **expand button** per entry to reveal pipeline details
- Pipeline details section shows: ASR engine/model, raw ASR result, correction provider/model
- Uses `$derived.by()` for reactive client-side filtering and sorting
- Removed all retention-related logic (`SetRetentionDays`, `GetRetentionDays` calls)

- [ ] **Step 2: Manually verify the UI**

Run: `cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2 && task build && task run`
Check:
1. History page loads with all entries (no 50-entry cap)
2. Time range filter dropdown works (All, Today, 7 Days, 30 Days)
3. Sort toggle switches between newest/oldest
4. New entries (after speaking) show the expand arrow
5. Expanding shows pipeline details (ASR engine, model, correction info)
6. Old entries without pipeline data have no expand button
7. Copy and delete still work
8. Clear all still works

- [ ] **Step 3: Commit**

```bash
cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2
git add frontend/src/components/settings/HistoryPage.svelte
git commit -m "feat(history-ui): replace retention with time filter, add sort toggle, show pipeline details"
```

---

### Task 6: Update i18n Strings

**Files:**
- Modify: `frontend/src/lib/i18n/zh.json`
- Modify: `frontend/src/lib/i18n/en.json`

- [ ] **Step 1: Update Chinese i18n strings**

In `frontend/src/lib/i18n/zh.json`, replace the `"history"` section with:

```json
"history": {
  "title": "识别历史",
  "timeRange": "时间范围",
  "filterAll": "全部",
  "filterToday": "今天",
  "filter7days": "近 7 天",
  "filter30days": "近 30 天",
  "sortNewest": "最新优先",
  "sortOldest": "最早优先",
  "empty": "暂无历史记录",
  "emptyDesc": "识别结果会自动保存在这里",
  "copied": "已复制",
  "clearAll": "清除所有",
  "clearConfirm": "确定要清除所有历史记录吗？",
  "today": "今天",
  "yesterday": "昨天",
  "pipelineASR": "语音引擎",
  "pipelineASRResult": "原始结果",
  "pipelineCorrection": "文本纠正"
}
```

- [ ] **Step 2: Update English i18n strings**

In `frontend/src/lib/i18n/en.json`, replace the `"history"` section with:

```json
"history": {
  "title": "Recognition History",
  "timeRange": "Time Range",
  "filterAll": "All",
  "filterToday": "Today",
  "filter7days": "Last 7 Days",
  "filter30days": "Last 30 Days",
  "sortNewest": "Newest First",
  "sortOldest": "Oldest First",
  "empty": "No history yet",
  "emptyDesc": "Recognition results will appear here",
  "copied": "Copied",
  "clearAll": "Clear All",
  "clearConfirm": "Are you sure you want to clear all history?",
  "today": "Today",
  "yesterday": "Yesterday",
  "pipelineASR": "ASR Engine",
  "pipelineASRResult": "Raw Result",
  "pipelineCorrection": "Correction"
}
```

- [ ] **Step 3: Verify frontend builds**

Run: `cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2/frontend && npm run build`
Expected: Build succeeds with no errors.

- [ ] **Step 4: Commit**

```bash
cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2
git add frontend/src/lib/i18n/zh.json frontend/src/lib/i18n/en.json
git commit -m "feat(i18n): add history filter, sort, and pipeline detail strings (zh + en)"
```

---

### Task 7: Build and Package DMG

**Files:**
- No file changes. Execute the build commands from `docs/build-macos.md`.

- [ ] **Step 1: Build frontend**

```bash
cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2/frontend && npm install --prefer-offline && npm run build
```

Expected: Frontend builds successfully.

- [ ] **Step 2: Compile Go binary (arm64)**

```bash
cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2
CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 \
  go build -buildvcs=false -gcflags=all="-l" -ldflags="-s -w" \
  -o build/release/arm64/Voicemore
```

Expected: Compiles successfully (ld warnings are expected and safe to ignore).

- [ ] **Step 3: Assemble .app bundle with models**

```bash
cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2
APP=build/release/arm64/Voicemore.app
rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Frameworks" "$APP/Contents/Resources/models/sensevoice"
cp build/darwin/Info.plist          "$APP/Contents/Info.plist"
cp build/release/arm64/Voicemore   "$APP/Contents/MacOS/Voicemore"
cp build/darwin/icon.icns           "$APP/Contents/Resources/icon.icns" 2>/dev/null || echo "WARN: icon.icns not found"

SHERPA_LIB="$(go env GOMODCACHE)/github.com/k2-fsa/sherpa-onnx-go-macos@v1.12.24/lib/aarch64-apple-darwin"
cp "$SHERPA_LIB/libsherpa-onnx-c-api.dylib"  "$APP/Contents/Frameworks/"
cp "$SHERPA_LIB/libonnxruntime.1.23.2.dylib"  "$APP/Contents/Frameworks/"

cp bin/models/sensevoice/model.int8.onnx  "$APP/Contents/Resources/models/sensevoice/"
cp bin/models/sensevoice/tokens.txt       "$APP/Contents/Resources/models/sensevoice/"
```

- [ ] **Step 4: Fix rpaths and sign**

```bash
cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2
APP=build/release/arm64/Voicemore.app
install_name_tool -add_rpath @executable_path/../Frameworks "$APP/Contents/MacOS/Voicemore" 2>/dev/null || true
install_name_tool -id @rpath/libsherpa-onnx-c-api.dylib "$APP/Contents/Frameworks/libsherpa-onnx-c-api.dylib"
install_name_tool -id @rpath/libonnxruntime.1.23.2.dylib "$APP/Contents/Frameworks/libonnxruntime.1.23.2.dylib"

codesign --force --sign - "$APP/Contents/Frameworks/libonnxruntime.1.23.2.dylib"
codesign --force --sign - "$APP/Contents/Frameworks/libsherpa-onnx-c-api.dylib"
codesign --force --sign - "$APP/Contents/MacOS/Voicemore"
codesign --force --sign - "$APP"
```

- [ ] **Step 5: Create DMG**

```bash
cd /Users/myd930/WorkSpace/typeless_yjh/voicemore_v2
APP=build/release/arm64/Voicemore.app
VERSION=$(defaults read "$PWD/build/darwin/Info.plist" CFBundleShortVersionString 2>/dev/null || echo "1.0.0")
DMG_DIR=build/release/arm64
DMG_TEMP="$DMG_DIR/dmg-staging"
rm -rf "$DMG_TEMP"
mkdir -p "$DMG_TEMP"
cp -R "$APP" "$DMG_TEMP/"
ln -s /Applications "$DMG_TEMP/Applications"
hdiutil create -volname "Voicemore" -srcfolder "$DMG_TEMP" -ov -format UDZO "$DMG_DIR/Voicemore-v${VERSION}-arm64.dmg"
rm -rf "$DMG_TEMP"
```

Expected: DMG created at `build/release/arm64/Voicemore-v1.0.0-arm64.dmg`

- [ ] **Step 6: Verify the built app launches**

```bash
open build/release/arm64/Voicemore.app
```

Check: App launches, history page shows enhanced UI with time filter and sort.

- [ ] **Step 7: Commit build artifacts note (optional)**

No build artifacts to commit (they're in build/release/ which is typically gitignored).