package cmd

import (
	"github.com/spf13/cobra"
)

var (
	// Global flags accessible to all commands
	verbose  bool
	cacheDir string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "cli-summarizer",
	Short: "High-performance file summarization using Ollama LLM",
	Long: `CLI Summarizer is a GoLang-based tool that processes large log files
and transcripts using concurrent goroutines and local LLM inference via Ollama.

Features:
  • Concurrent processing with worker pools and goroutines
  • Intelligent two-tier caching (memory + disk) for 40%+ speedup
  • Streaming file chunking for multi-GB files
  • Minimal latency and high throughput
  • Context-aware chunking with configurable overlap
  • Graceful cancellation support (Ctrl+C)

Built with performance in mind using Go's native concurrency primitives.`,
	Version: "1.0.0",
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Persistent flags are global for all commands
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output with detailed progress")
	rootCmd.PersistentFlags().StringVar(&cacheDir, "cache-dir", ".cache", "directory for persistent cache storage")
}
