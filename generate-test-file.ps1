# Generate test file with sample log entries
# Usage: .\generate-test-file.ps1 [lines] [output-file]

param(
    [int]$Lines = 1000,
    [string]$OutputFile = "test-small.txt"
)

Write-Host "Generating test file with $Lines lines..." -ForegroundColor Green

$content = @()
for ($i = 1; $i -le $Lines; $i++) {
    $timestamp = (Get-Date).AddSeconds(-($Lines - $i)).ToString("yyyy-MM-dd HH:mm:ss")
    $logLevel = @("INFO", "WARN", "ERROR", "DEBUG")[(Get-Random -Maximum 4)]
    $message = "Sample log entry with various information and data for testing the summarization capabilities"
    
    $line = "[$timestamp] [$logLevel] Line $i`: $message. Transaction ID: $(Get-Random -Maximum 99999). Status: Processing."
    $content += $line
    
    if ($i % 100 -eq 0) {
        Write-Progress -Activity "Generating file" -Status "$i/$Lines lines" -PercentComplete (($i/$Lines)*100)
    }
}

$content | Out-File -FilePath $OutputFile -Encoding UTF8

Write-Host "Generated $OutputFile with $Lines lines" -ForegroundColor Green
$fileSize = [math]::Round((Get-Item $OutputFile).Length / 1KB, 2)
Write-Host "  File size: $fileSize KB" -ForegroundColor Cyan

