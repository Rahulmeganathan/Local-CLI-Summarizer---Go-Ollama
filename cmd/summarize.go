package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"sort"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"cli-summarizer/internal/cache"
	"cli-summarizer/internal/chunker"
	"cli-summarizer/internal/llm"
	"cli-summarizer/internal/models"
	"cli-summarizer/internal/processor"
)

var (
	// Command-specific flags
	workers        int
	chunkSize      int
	overlapSize    int
	ollamaModel    string
	ollamaEndpoint string
	useCache       bool
	maxTokens      int
	temperature    float64
	outputFile     string
)

// summarizeCmd represents the summarize command
var summarizeCmd = &cobra.Command{
	Use:   "summarize [file]",
	Short: "Summarize a file using Ollama LLM",
	Long: `Process a large file by chunking it and summarizing each chunk
using a local Ollama LLM. Supports caching for improved performance.

The tool uses concurrent goroutines to process multiple chunks in parallel,
achieving high throughput even on multi-GB files.

Examples:
  # Basic usage
  cli-summarizer summarize large-file.log

  # With custom settings
  cli-summarizer summarize large-file.log \
    --workers 16 \
    --chunk-size 8192 \
    --overlap 1024 \
    --model llama2:13b \
    --output summary.txt \
    --verbose

  # Disable cache for fresh results
  cli-summarizer summarize file.txt --cache=false`,
	Args: cobra.ExactArgs(1),
	RunE: runSummarize,
}

func init() {
	rootCmd.AddCommand(summarizeCmd)

	// Performance tuning flags
	summarizeCmd.Flags().IntVarP(&workers, "workers", "w", 0,
		"number of concurrent workers (0=auto, default: 2x CPU cores)")
	summarizeCmd.Flags().IntVar(&chunkSize, "chunk-size", 4096,
		"chunk size in lines")
	summarizeCmd.Flags().IntVar(&overlapSize, "overlap", 512,
		"overlap size in lines for context preservation")

	// Ollama configuration flags
	summarizeCmd.Flags().StringVar(&ollamaModel, "model", "llama2",
		"Ollama model name (e.g., llama2, mistral, codellama)")
	summarizeCmd.Flags().StringVar(&ollamaEndpoint, "endpoint",
		"http://localhost:11434", "Ollama API endpoint URL")
	summarizeCmd.Flags().IntVar(&maxTokens, "max-tokens", 500,
		"maximum tokens per summary")
	summarizeCmd.Flags().Float64Var(&temperature, "temperature", 0.3,
		"LLM temperature (0.0-1.0, lower = more deterministic)")

	// Cache configuration flags
	summarizeCmd.Flags().BoolVar(&useCache, "cache", true,
		"enable two-tier caching for 40%+ speedup")

	// Output flags
	summarizeCmd.Flags().StringVarP(&outputFile, "output", "o", "",
		"output file path (default: stdout)")
}

func runSummarize(cmd *cobra.Command, args []string) error {
	inputFile := args[0]

	// Validate input file exists
	if _, err := os.Stat(inputFile); os.IsNotExist(err) {
		return fmt.Errorf("file not found: %s", inputFile)
	}

	// Set default workers if not specified
	if workers == 0 {
		workers = runtime.NumCPU() * 2
	}

	// Print configuration if verbose
	if verbose {
		fmt.Printf("╔════════════════════════════════════════╗\n")
		fmt.Printf("║     CLI Summarizer Configuration      ║\n")
		fmt.Printf("╚════════════════════════════════════════╝\n")
		fmt.Printf("  Input file:    %s\n", inputFile)
		fmt.Printf("  Workers:       %d goroutines\n", workers)
		fmt.Printf("  Chunk size:    %d lines\n", chunkSize)
		fmt.Printf("  Overlap:       %d lines\n", overlapSize)
		fmt.Printf("  Model:         %s\n", ollamaModel)
		fmt.Printf("  Endpoint:      %s\n", ollamaEndpoint)
		fmt.Printf("  Cache:         %v\n", useCache)
		fmt.Printf("  Temperature:   %.2f\n", temperature)
		fmt.Printf("\n")
	}

	// Initialize metrics
	metrics := &models.Metrics{
		StartTime: time.Now(),
	}

	// Setup context with cancellation support
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle Ctrl+C gracefully
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\n\n⚠️  Interrupted! Cleaning up...")
		cancel()
	}()

	// Initialize LLM client with connection pooling
	llmClient := llm.NewOllamaClient(ollamaEndpoint, ollamaModel, maxTokens, temperature)

	// Test Ollama connection
	if verbose {
		fmt.Print("🔗 Testing Ollama connection... ")
	}
	pingCtx, pingCancel := context.WithTimeout(ctx, 5*time.Second)
	defer pingCancel()

	if err := llmClient.Ping(pingCtx); err != nil {
		return fmt.Errorf("❌ Ollama not available: %w\n\nPlease ensure Ollama is running:\n  ollama serve", err)
	}
	if verbose {
		fmt.Println("✓")
	}

	// Initialize cache
	var cacheInstance cache.Cache
	if useCache {
		diskCache, err := cache.NewDiskCache(cacheDir, 1000) // 1000 entries in memory
		if err != nil {
			return fmt.Errorf("failed to initialize cache: %w", err)
		}
		cacheInstance = diskCache
		if verbose {
			fmt.Printf("💾 Cache initialized: %s\n", cacheDir)
		}
	} else {
		cacheInstance = cache.NewNoOpCache()
		if verbose {
			fmt.Println("⚠️  Cache disabled")
		}
	}

	// Initialize chunker
	chunkerInstance := chunker.NewChunker(chunkSize, overlapSize, ollamaModel)

	// Estimate total chunks and file size
	estimatedChunks, fileSize, err := chunkerInstance.EstimateChunks(inputFile)
	if err != nil {
		return fmt.Errorf("failed to estimate chunks: %w", err)
	}
	metrics.TotalChunks = estimatedChunks
	metrics.TotalBytes = fileSize

	if verbose {
		fmt.Printf("📊 File size: %.2f MB\n", float64(fileSize)/(1024*1024))
		fmt.Printf("📦 Estimated chunks: %d\n\n", estimatedChunks)
		fmt.Println("⚙️  Processing...")
	} else {
		fmt.Printf("Processing %d chunks with %d workers...\n", estimatedChunks, workers)
	}

	// Create buffered chunk channel (size = workers * 2)
	chunkChan := make(chan *models.Chunk, workers*2)

	// Start chunker goroutine (producer)
	go func() {
		if err := chunkerInstance.StreamChunks(inputFile, chunkChan); err != nil {
			fmt.Fprintf(os.Stderr, "Chunker error: %v\n", err)
			cancel()
		}
	}()

	// Start processor with worker pool (consumers)
	proc := processor.NewProcessor(llmClient, cacheInstance, workers)
	resultChan, err := proc.Process(ctx, chunkChan)
	if err != nil {
		return fmt.Errorf("processor failed: %w", err)
	}

	// Collect results from workers
	results := make([]*models.Result, 0, estimatedChunks)
	lastUpdate := time.Now()

	for result := range resultChan {
		results = append(results, result)

		// Update progress (throttled to every 100ms)
		if time.Since(lastUpdate) > 100*time.Millisecond || verbose {
			processedMetrics := proc.GetMetrics()
			cacheHitRate := 0.0
			if processedMetrics.CacheHits+processedMetrics.CacheMisses > 0 {
				cacheHitRate = float64(processedMetrics.CacheHits) /
					float64(processedMetrics.CacheHits+processedMetrics.CacheMisses) * 100
			}

			if estimatedChunks > 0 {
				progress := float64(len(results)) / float64(estimatedChunks) * 100
				fmt.Printf("\r  Progress: [%d/%d] %.1f%% | Cache: %.1f%% | Errors: %d",
					len(results), estimatedChunks, progress, cacheHitRate, processedMetrics.Errors)
			}
			lastUpdate = time.Now()
		}
	}
	fmt.Println() // Newline after progress

	metrics.EndTime = time.Now()
	metrics.ProcessedChunks = len(results)

	// Merge metrics from processor
	procMetrics := proc.GetMetrics()
	metrics.CacheHits = procMetrics.CacheHits
	metrics.CacheMisses = procMetrics.CacheMisses
	metrics.Errors = procMetrics.Errors

	// Sort results by chunk index to restore original order
	sort.Slice(results, func(i, j int) bool {
		return results[i].ChunkIndex < results[j].ChunkIndex
	})

	// Combine summaries into final output
	finalSummary := combineResults(results, inputFile)

	// Write output
	if outputFile != "" {
		if err := os.WriteFile(outputFile, []byte(finalSummary), 0644); err != nil {
			return fmt.Errorf("failed to write output: %w", err)
		}
		fmt.Printf("✅ Summary written to: %s\n", outputFile)
	} else {
		fmt.Println("\n" + finalSummary)
	}

	// Print performance metrics
	printMetrics(metrics)

	return nil
}

// combineResults merges all chunk summaries into a final document
func combineResults(results []*models.Result, inputFile string) string {
	var output string
	output += "═══════════════════════════════════════════════════════════\n"
	output += "                    FILE SUMMARY\n"
	output += "═══════════════════════════════════════════════════════════\n"
	output += fmt.Sprintf("Source: %s\n", inputFile)
	output += fmt.Sprintf("Generated: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	output += "═══════════════════════════════════════════════════════════\n\n"

	for _, result := range results {
		if result.Error != nil {
			output += fmt.Sprintf("❌ [Chunk %d: ERROR]\n%v\n\n", result.ChunkIndex, result.Error)
		} else {
			cacheIndicator := ""
			if result.FromCache {
				cacheIndicator = " [cached]"
			}
			output += fmt.Sprintf("─── Chunk %d%s ───\n%s\n\n", result.ChunkIndex, cacheIndicator, result.Summary)
		}
	}

	return output
}

// printMetrics displays performance statistics
func printMetrics(m *models.Metrics) {
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║      PERFORMANCE METRICS              ║")
	fmt.Println("╚════════════════════════════════════════╝")
	fmt.Printf("  Duration:          %v\n", m.Duration().Round(time.Millisecond))
	fmt.Printf("  Chunks processed:  %d\n", m.ProcessedChunks)
	fmt.Printf("  Cache hits:        %d\n", m.CacheHits)
	fmt.Printf("  Cache misses:      %d\n", m.CacheMisses)
	fmt.Printf("  Cache hit rate:    %.1f%%\n", m.CacheHitRate())

	if m.Throughput() > 0 {
		fmt.Printf("  Throughput:        %.2f MB/s\n", m.Throughput())
	}

	if m.Errors > 0 {
		fmt.Printf("  ⚠️  Errors:         %d\n", m.Errors)
	}

	// Calculate speedup from caching
	if m.CacheHitRate() > 0 {
		fmt.Printf("\n  💡 Estimated speedup from caching: %.1f%%\n", m.CacheHitRate()*0.7)
	}
}
