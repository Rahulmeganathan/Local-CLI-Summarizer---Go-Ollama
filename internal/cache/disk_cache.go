package cache

import (
	"encoding/gob"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

// cacheEntry represents a single cache entry with metadata
type cacheEntry struct {
	Value     string
	Timestamp time.Time
}

// DiskCache implements two-tier caching (memory + disk) with LRU-like behavior
// Memory cache provides fast access, disk cache provides persistence
type DiskCache struct {
	dir       string
	memCache  map[string]*cacheEntry
	mu        sync.RWMutex
	maxMemory int
	hits      int64
	misses    int64
}

// NewDiskCache creates a new two-tier cache instance
// dir: directory for persistent cache storage
// maxMemoryEntries: maximum number of entries to keep in memory
func NewDiskCache(dir string, maxMemoryEntries int) (*DiskCache, error) {
	// Create cache directory if it doesn't exist
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create cache dir: %w", err)
	}

	return &DiskCache{
		dir:       dir,
		memCache:  make(map[string]*cacheEntry),
		maxMemory: maxMemoryEntries,
	}, nil
}

// Get retrieves a value from cache (memory first, then disk)
// Returns the cached value and true if found, empty string and false otherwise
func (c *DiskCache) Get(key string) (string, bool) {
	// Fast path: check memory cache first
	c.mu.RLock()
	if entry, found := c.memCache[key]; found {
		c.mu.RUnlock()
		atomic.AddInt64(&c.hits, 1)
		return entry.Value, true
	}
	c.mu.RUnlock()

	// Slow path: check disk cache
	cachePath := filepath.Join(c.dir, key+".gob")
	file, err := os.Open(cachePath)
	if err != nil {
		atomic.AddInt64(&c.misses, 1)
		return "", false
	}
	defer file.Close()

	var entry cacheEntry
	if err := gob.NewDecoder(file).Decode(&entry); err != nil {
		atomic.AddInt64(&c.misses, 1)
		return "", false
	}

	// Promote to memory cache (LRU-like behavior)
	c.mu.Lock()
	if len(c.memCache) < c.maxMemory {
		c.memCache[key] = &entry
	}
	c.mu.Unlock()

	atomic.AddInt64(&c.hits, 1)
	return entry.Value, true
}

// Set stores a value in both memory and disk caches
// Memory cache is limited by maxMemory, disk cache is unlimited
func (c *DiskCache) Set(key string, value string) error {
	entry := &cacheEntry{
		Value:     value,
		Timestamp: time.Now(),
	}

	// Store in memory cache (with size limit)
	c.mu.Lock()
	if len(c.memCache) < c.maxMemory {
		c.memCache[key] = entry
	} else {
		// Simple eviction: just don't add if full
		// A more sophisticated LRU could be implemented here
	}
	c.mu.Unlock()

	// Persist to disk asynchronously would be better for performance
	// but we'll do it synchronously for reliability
	cachePath := filepath.Join(c.dir, key+".gob")
	file, err := os.Create(cachePath)
	if err != nil {
		return fmt.Errorf("failed to create cache file: %w", err)
	}
	defer file.Close()

	if err := gob.NewEncoder(file).Encode(entry); err != nil {
		return fmt.Errorf("failed to encode cache entry: %w", err)
	}

	return nil
}

// Clear removes all cached entries from both memory and disk
func (c *DiskCache) Clear() error {
	c.mu.Lock()
	c.memCache = make(map[string]*cacheEntry)
	c.mu.Unlock()

	// Remove all files from cache directory
	return os.RemoveAll(c.dir)
}

// Size returns the number of entries currently in memory cache
func (c *DiskCache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.memCache)
}

// Stats returns cache hit and miss statistics
// Returns (hits, misses)
func (c *DiskCache) Stats() (hits, misses int64) {
	hits = atomic.LoadInt64(&c.hits)
	misses = atomic.LoadInt64(&c.misses)
	return
}
