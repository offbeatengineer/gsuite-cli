package output

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

const (
	cacheDir = ".gsuite-cli"
)

// RefType represents the type of reference
type RefType string

const (
	RefTypeMessage      RefType = "m" // Gmail messages
	RefTypeFile         RefType = "f" // Drive files
	RefTypeDocument     RefType = "d" // Google Docs
	RefTypeSpreadsheet  RefType = "s" // Google Sheets
	RefTypePresentation RefType = "p" // Google Slides
	RefTypeEvent        RefType = "e" // Calendar events
	RefTypeCalendar     RefType = "c" // Calendars
)

// refData is the structure persisted to disk
type refData struct {
	Refs     map[string]string `json:"refs"`
	Counters map[RefType]int   `json:"counters"`
}

// RefStore manages reference ID mappings
type RefStore struct {
	mu       sync.RWMutex
	refs     map[string]string // short ref -> full ID
	counters map[RefType]int   // counter per type
	filePath string
	profile  string
}

// globalRefStore is the global reference store used across commands
var globalRefStore *RefStore
var initOnce sync.Once

// InitGlobalRefStore initializes the global ref store with a profile
func InitGlobalRefStore(profile string) {
	globalRefStore = NewRefStore(profile)
}

// GetGlobalRefStore returns the global reference store
func GetGlobalRefStore() *RefStore {
	if globalRefStore == nil {
		// Fallback to default profile if not initialized
		initOnce.Do(func() {
			globalRefStore = NewRefStore("default")
		})
	}
	return globalRefStore
}

// NewRefStore creates a new reference store for a specific profile
func NewRefStore(profile string) *RefStore {
	rs := &RefStore{
		refs:     make(map[string]string),
		counters: make(map[RefType]int),
		profile:  profile,
	}
	rs.filePath = rs.getFilePath()
	rs.load()
	return rs
}

// getFilePath returns the path to the refs cache file
func (rs *RefStore) getFilePath() string {
	cwd, err := os.Getwd()
	if err != nil {
		cwd = "."
	}
	filename := fmt.Sprintf("refs-%s.json", rs.profile)
	return filepath.Join(cwd, cacheDir, filename)
}

// load reads refs from disk
func (rs *RefStore) load() {
	data, err := os.ReadFile(rs.filePath)
	if err != nil {
		return // File doesn't exist or can't be read, start fresh
	}

	var stored refData
	if err := json.Unmarshal(data, &stored); err != nil {
		return // Invalid JSON, start fresh
	}

	if stored.Refs != nil {
		rs.refs = stored.Refs
	}
	if stored.Counters != nil {
		rs.counters = stored.Counters
	}
}

// save writes refs to disk
func (rs *RefStore) save() error {
	// Ensure directory exists
	dir := filepath.Dir(rs.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	stored := refData{
		Refs:     rs.refs,
		Counters: rs.counters,
	}

	data, err := json.MarshalIndent(stored, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(rs.filePath, data, 0644)
}

// Add adds a new reference and returns its short form
func (rs *RefStore) Add(refType RefType, fullID string) string {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	rs.counters[refType]++
	shortRef := fmt.Sprintf("%s%d", refType, rs.counters[refType])
	rs.refs[shortRef] = fullID

	rs.save() // Persist to disk

	return shortRef
}

// Resolve resolves a short reference to its full ID
// If the input is not a known short ref, it returns the input as-is (assuming it's a full ID)
func (rs *RefStore) Resolve(ref string) string {
	rs.mu.RLock()
	defer rs.mu.RUnlock()

	if fullID, ok := rs.refs[ref]; ok {
		return fullID
	}
	return ref
}

// GetAll returns all current mappings
func (rs *RefStore) GetAll() map[string]string {
	rs.mu.RLock()
	defer rs.mu.RUnlock()

	result := make(map[string]string, len(rs.refs))
	for k, v := range rs.refs {
		result[k] = v
	}
	return result
}

// Clear clears all references
func (rs *RefStore) Clear() {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	rs.refs = make(map[string]string)
	rs.counters = make(map[RefType]int)

	rs.save() // Persist to disk
}

// ResolveRef resolves a reference using the global store
func ResolveRef(ref string) string {
	return GetGlobalRefStore().Resolve(ref)
}

// AddRef adds a reference to the global store
func AddRef(refType RefType, fullID string) string {
	return GetGlobalRefStore().Add(refType, fullID)
}
