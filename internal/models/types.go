package models

import "time"

// Chunk represents a segment of the input file
type Chunk struct {
	Index   int    // Chunk number (for ordering)
	Content string // Actual text content
	Offset  int64  // Byte offset in file (optional, for seeking)
	Size    int    // Number of lines/bytes
	Hash    string // Content hash (for caching)
}

// Result represents a processed chunk with its summary
type Result struct {
	ChunkIndex  int       // Original chunk index
	Summary     string    // LLM-generated summary
	FromCache   bool      // Whether retrieved from cache
	ProcessedAt time.Time // Timestamp
	Error       error     // Any processing error
}

// Config holds application configuration
type Config struct {
	// File processing
	ChunkSize   int
	OverlapSize int

	// Concurrency
	NumWorkers int

	// LLM settings
	OllamaEndpoint string
	OllamaModel    string
	MaxTokens      int
	Temperature    float64

	// Cache settings
	CacheEnabled bool
	CacheDir     string
	MaxMemCache  int

	// Output
	OutputFile string
	Verbose    bool
}

// Metrics tracks performance statistics
type Metrics struct {
	TotalChunks     int
	ProcessedChunks int
	CacheHits       int64
	CacheMisses     int64
	TotalBytes      int64
	StartTime       time.Time
	EndTime         time.Time
	Errors          int64
}

// CacheHitRate calculates the cache hit rate as a percentage
func (m *Metrics) CacheHitRate() float64 {
	total := m.CacheHits + m.CacheMisses
	if total == 0 {
		return 0
	}
	return float64(m.CacheHits) / float64(total) * 100
}

// Duration returns the total processing time
func (m *Metrics) Duration() time.Duration {
	return m.EndTime.Sub(m.StartTime)
}

// Throughput calculates processing throughput in MB/s
func (m *Metrics) Throughput() float64 {
	seconds := m.Duration().Seconds()
	if seconds == 0 {
		return 0
	}
	return float64(m.TotalBytes) / seconds / (1024 * 1024) // MB/s
}
