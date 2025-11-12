package processor

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"

	"cli-summarizer/internal/cache"
	"cli-summarizer/internal/llm"
	"cli-summarizer/internal/models"
)

// Processor manages the worker pool for concurrent chunk processing
// Uses goroutines and channels for high-performance parallel processing
type Processor struct {
	llmClient  *llm.OllamaClient
	cache      cache.Cache
	numWorkers int
	metrics    *models.Metrics
}

// NewProcessor creates a new processor with specified worker count
// If workers <= 0, defaults to runtime.NumCPU() * 2 (optimal for I/O-bound tasks)
func NewProcessor(client *llm.OllamaClient, cache cache.Cache, workers int) *Processor {
	if workers <= 0 {
		workers = runtime.NumCPU() * 2
	}

	return &Processor{
		llmClient:  client,
		cache:      cache,
		numWorkers: workers,
		metrics: &models.Metrics{
			CacheHits:   0,
			CacheMisses: 0,
			Errors:      0,
		},
	}
}

// Process starts the worker pool and processes chunks from input channel
// Returns a channel that emits results as they are processed
// Results may arrive out of order - caller should sort by ChunkIndex if needed
func (p *Processor) Process(
	ctx context.Context,
	chunkChan <-chan *models.Chunk,
) (<-chan *models.Result, error) {
	// Create buffered result channel (size = workers for optimal throughput)
	resultChan := make(chan *models.Result, p.numWorkers)

	var wg sync.WaitGroup

	// Start worker goroutines
	for i := 0; i < p.numWorkers; i++ {
		wg.Add(1)
		go p.worker(ctx, i, chunkChan, resultChan, &wg)
	}

	// Goroutine to close result channel when all workers done
	// This allows range loops on resultChan to exit cleanly
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	return resultChan, nil
}

// worker processes chunks from the queue
// Each worker runs in its own goroutine
// Workers automatically exit when chunk channel is closed
func (p *Processor) worker(
	ctx context.Context,
	workerID int,
	chunkChan <-chan *models.Chunk,
	resultChan chan<- *models.Result,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			// Context cancelled (e.g., user pressed Ctrl+C)
			return

		case chunk, ok := <-chunkChan:
			if !ok {
				// Channel closed, no more chunks to process
				return
			}

			// Process the chunk
			result := p.processChunk(ctx, workerID, chunk)

			// Send result (non-blocking with context check)
			select {
			case resultChan <- result:
			case <-ctx.Done():
				return
			}
		}
	}
}

// processChunk handles a single chunk with cache-first strategy
// Returns result with summary or error
func (p *Processor) processChunk(ctx context.Context, workerID int, chunk *models.Chunk) *models.Result {
	result := &models.Result{
		ChunkIndex: chunk.Index,
	}

	// Step 1: Check cache (fast path)
	cacheKey := chunk.Hash
	if cached, found := p.cache.Get(cacheKey); found {
		result.Summary = cached
		result.FromCache = true
		atomic.AddInt64(&p.metrics.CacheHits, 1)
		return result
	}

	// Cache miss
	atomic.AddInt64(&p.metrics.CacheMisses, 1)

	// Step 2: Call LLM (slow path)
	summary, err := p.llmClient.Summarize(ctx, chunk.Content)
	if err != nil {
		result.Error = fmt.Errorf("worker %d failed on chunk %d: %w", workerID, chunk.Index, err)
		atomic.AddInt64(&p.metrics.Errors, 1)
		return result
	}

	result.Summary = summary
	result.FromCache = false

	// Step 3: Cache the result for future use
	if err := p.cache.Set(cacheKey, summary); err != nil {
		// Log warning but don't fail the request
		// Caching is an optimization, not critical
		fmt.Printf("Warning: failed to cache chunk %d: %v\n", chunk.Index, err)
	}

	return result
}

// GetMetrics returns current processing metrics
// Thread-safe through atomic operations
func (p *Processor) GetMetrics() *models.Metrics {
	return &models.Metrics{
		ProcessedChunks: p.metrics.ProcessedChunks,
		CacheHits:       atomic.LoadInt64(&p.metrics.CacheHits),
		CacheMisses:     atomic.LoadInt64(&p.metrics.CacheMisses),
		Errors:          atomic.LoadInt64(&p.metrics.Errors),
	}
}
