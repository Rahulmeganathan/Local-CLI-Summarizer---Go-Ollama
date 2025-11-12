# CLI Summarizer - Quick Start Guide

Get up and running with the CLI Summarizer in 5 minutes!

## Prerequisites

1. **Ollama** must be installed and running
   ```bash
   # Download from: https://ollama.ai/
   
   # Start Ollama server
   ollama serve
   ```

2. **Pull a model** (in a separate terminal)
   ```bash
   ollama pull llama2
   ```

## Installation

### Windows
```powershell
# Build from source
go build -o cli-summarizer.exe

# Or use pre-built binary
# Download cli-summarizer.exe from releases
```

### Linux/Mac
```bash
# Build from source
go build -o cli-summarizer

# Make executable
chmod +x cli-summarizer
```

## First Run

### 1. Generate Test File
```powershell
# Windows
.\generate-test-file.ps1 -Lines 1000 -OutputFile test.txt
```

```bash
# Linux/Mac
for i in {1..1000}; do
    echo "Line $i: Sample log entry with data" >> test.txt
done
```

### 2. Run Basic Summarization
```bash
# Windows
.\cli-summarizer.exe summarize test.txt

# Linux/Mac
./cli-summarizer summarize test.txt
```

### 3. View Results
Results will be printed to stdout. Save to file:
```bash
.\cli-summarizer.exe summarize test.txt --output summary.txt
```

## Common Use Cases

### Large Log File Analysis
```bash
.\cli-summarizer.exe summarize large-log.txt \
  --workers 16 \
  --chunk-size 8192 \
  --verbose
```

### Transcript Summarization
```bash
.\cli-summarizer.exe summarize transcript.txt \
  --model llama2:13b \
  --max-tokens 750 \
  --temperature 0.5 \
  --output summary.txt
```

### High-Performance Mode
```bash
.\cli-summarizer.exe summarize huge-file.log \
  --workers 32 \
  --chunk-size 10000 \
  --cache \
  --verbose
```

## Understanding Output

### Progress Indicator
```
Progress: [15/20] 75.0% | Cache: 40.0% | Errors: 0
```
- **15/20**: Processed 15 out of 20 chunks
- **75.0%**: Overall progress percentage
- **Cache: 40.0%**: Cache hit rate (40% from cache)
- **Errors: 0**: No errors encountered

### Performance Metrics
```
╔════════════════════════════════════════╗
║      PERFORMANCE METRICS              ║
╚════════════════════════════════════════╝
  Duration:          12.5s
  Chunks processed:  20
  Cache hits:        8
  Cache misses:      12
  Cache hit rate:    40.0%
  Throughput:        15.2 MB/s

  💡 Estimated speedup from caching: 28.0%
```

## Tips for Best Performance

1. **Enable Caching** (default: enabled)
   - Second run will be 40-60% faster
   - Cache stored in `.cache/` directory

2. **Tune Workers**
   - Default: 2× CPU cores (good for most cases)
   - Increase for I/O-bound workloads: `--workers 32`
   - Decrease if memory-limited: `--workers 4`

3. **Adjust Chunk Size**
   - Smaller chunks: More parallel processing, less context
   - Larger chunks: Better context, less parallelism
   - Sweet spot: 4096-8192 lines

4. **Use Overlap**
   - Maintains context between chunks
   - Recommended: 10-15% of chunk size
   - Example: `--chunk-size 8192 --overlap 1024`

## Troubleshooting

### "Ollama not available"
```bash
# Solution: Start Ollama
ollama serve
```

### Slow Processing
```bash
# Check if Ollama is responsive
ollama run llama2 "test"

# Try faster model
--model mistral:7b
```

### Out of Memory
```bash
# Reduce workers and chunk size
--workers 4 --chunk-size 2048
```

### Cache Not Working
```bash
# Clear cache and retry
rm -rf .cache/
```

## Next Steps

- Read [README.md](README.md) for comprehensive documentation
- Check [VALIDATION.md](VALIDATION.md) for performance metrics
- Explore advanced flags: `.\cli-summarizer.exe summarize --help`

## Need Help?

1. Check `--help` for any command
2. Enable `--verbose` for detailed output
3. Review error messages carefully
4. Check Ollama logs if LLM issues

Happy Summarizing! 🚀

