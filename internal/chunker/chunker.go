package chunker

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"cli-summarizer/internal/models"
	"cli-summarizer/pkg/utils"
)

// Chunker handles file chunking with streaming to avoid loading entire file
// Uses efficient buffering and overlap for context preservation
type Chunker struct {
	ChunkSize   int    // Number of lines per chunk
	OverlapSize int    // Number of lines to overlap between chunks
	Model       string // Model name for hash generation
}

// NewChunker creates a new chunker instance with specified parameters
func NewChunker(chunkSize, overlapSize int, model string) *Chunker {
	return &Chunker{
		ChunkSize:   chunkSize,
		OverlapSize: overlapSize,
		Model:       model,
	}
}

// StreamChunks reads file and sends chunks to channel
// This function is designed to run in its own goroutine
// It closes the channel when done to signal completion
func (c *Chunker) StreamChunks(filePath string, chunkChan chan<- *models.Chunk) error {
	defer close(chunkChan) // Signal completion to consumers

	// Open file for reading
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Get file info for metrics (optional)
	fileInfo, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to stat file: %w", err)
	}
	_ = fileInfo.Size() // Available for progress tracking

	// Create scanner with large buffer for performance
	// This is critical for handling large files efficiently
	scanner := bufio.NewScanner(file)
	buf := make([]byte, 0, 64*1024) // Initial buffer: 64KB
	scanner.Buffer(buf, 1024*1024)  // Max buffer: 1MB per line

	var (
		lines      []string
		chunkIndex int
		overlap    []string
		bytesRead  int64
	)

	// Stream file line by line
	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
		bytesRead += int64(len(line)) + 1 // +1 for newline

		// Check if chunk is ready
		if len(lines) >= c.ChunkSize {
			// Create chunk
			content := c.joinLines(lines)
			chunk := &models.Chunk{
				Index:   chunkIndex,
				Content: content,
				Offset:  bytesRead - int64(len(content)),
				Size:    len(lines),
				Hash:    utils.GenerateHash(content, c.Model),
			}

			// Send to channel (blocks if channel buffer is full)
			chunkChan <- chunk
			chunkIndex++

			// Keep overlap for next chunk to maintain context
			if c.OverlapSize > 0 && len(lines) > c.OverlapSize {
				overlap = make([]string, c.OverlapSize)
				copy(overlap, lines[len(lines)-c.OverlapSize:])
				lines = overlap
			} else {
				lines = nil
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading file: %w", err)
	}

	// Send remaining lines as final chunk
	if len(lines) > 0 {
		content := c.joinLines(lines)
		chunk := &models.Chunk{
			Index:   chunkIndex,
			Content: content,
			Offset:  bytesRead - int64(len(content)),
			Size:    len(lines),
			Hash:    utils.GenerateHash(content, c.Model),
		}
		chunkChan <- chunk
	}

	return nil
}

// joinLines efficiently concatenates lines with newlines
// Uses strings.Builder for optimal performance
func (c *Chunker) joinLines(lines []string) string {
	if len(lines) == 0 {
		return ""
	}

	// Pre-calculate total length for efficient allocation
	totalLen := 0
	for _, line := range lines {
		totalLen += len(line) + 1 // +1 for newline
	}

	// Use strings.Builder for efficient concatenation
	var builder strings.Builder
	builder.Grow(totalLen)

	for i, line := range lines {
		builder.WriteString(line)
		if i < len(lines)-1 {
			builder.WriteByte('\n')
		}
	}

	return builder.String()
}

// EstimateChunks estimates the total number of chunks for a file
// Useful for progress tracking and buffer sizing
func (c *Chunker) EstimateChunks(filePath string) (int, int64, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, 0, err
	}
	defer file.Close()

	// Get file size
	fileInfo, err := file.Stat()
	if err != nil {
		return 0, 0, err
	}
	fileSize := fileInfo.Size()

	// Count lines
	lineCount := 0
	scanner := bufio.NewScanner(file)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		lineCount++
	}

	if err := scanner.Err(); err != nil {
		return 0, 0, err
	}

	// Calculate chunks with overlap
	effectiveChunkSize := c.ChunkSize - c.OverlapSize
	if effectiveChunkSize <= 0 {
		effectiveChunkSize = c.ChunkSize
	}

	chunks := (lineCount + effectiveChunkSize - 1) / effectiveChunkSize
	if chunks == 0 && lineCount > 0 {
		chunks = 1
	}

	return chunks, fileSize, nil
}
