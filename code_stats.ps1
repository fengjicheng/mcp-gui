$ErrorActionPreference = "Stop"

Write-Host "Code Statistics Report"
Write-Host "================================"

$excludeDirs = @("vendor", ".git", "node_modules", "examples", "test")
$excludeFiles = @("*.exe", "*.dll", "*.so", "*.dylib", "*.a", "*.lib", "*.o", "*.obj", "*.log", "*.md", "*.txt", "*.yaml", "*.yml", "*.json", "*.ps1", "*.sh", "*.bat")

$goFiles = Get-ChildItem -Path . -Filter "*.go" -Recurse | Where-Object {
    $dir = $_.DirectoryName
    $excludeDirs | Where-Object { $dir -like "*$_*" } | ForEach-Object { return $false }
    $excludeFiles | Where-Object { $_.Name -like $_ } | ForEach-Object { return $false }
    return $true
}

$totalLines = 0
$totalFiles = $goFiles.Count
$fileStats = @{}

foreach ($file in $goFiles) {
    $lines = (Get-Content $file.FullName).Count
    $totalLines += $lines
    
    $dir = $file.Directory.Name
    if (-not $fileStats.ContainsKey($dir)) {
        $fileStats[$dir] = @{
            Files = 0
            Lines = 0
        }
    }
    $fileStats[$dir].Files++
    $fileStats[$dir].Lines += $lines
}

Write-Host ""
Write-Host "Overall Statistics:"
Write-Host "--------"
Write-Host "Total Files: $totalFiles"
Write-Host "Total Lines: $totalLines"
$avg = [math]::Round($totalLines / $totalFiles, 2)
Write-Host "Avg Lines/File: $avg"

Write-Host ""
Write-Host "By Directory:"
Write-Host "--------"
$sortedDirs = $fileStats.GetEnumerator() | Sort-Object { $_.Value.Lines } -Descending

foreach ($dir in $sortedDirs) {
    $name = $dir.Key
    $files = $dir.Value.Files
    $lines = $dir.Value.Lines
    $percentage = [math]::Round(($lines / $totalLines) * 100, 2)
    
    Write-Host "$name : $files files, $lines lines ($percentage%)"
}

Write-Host ""
Write-Host "File Size Statistics:"
Write-Host "--------"
$totalSize = ($goFiles | Measure-Object -Property Length -Sum).Sum
$sizeInKB = [math]::Round($totalSize / 1KB, 2)
$sizeInMB = [math]::Round($totalSize / 1MB, 2)

Write-Host "Total Size: $sizeInMB MB ($sizeInKB KB)"
$avgSize = [math]::Round($totalSize / $totalFiles / 1KB, 2)
Write-Host "Avg File Size: $avgSize KB"

Write-Host ""
Write-Host "Largest File:"
Write-Host "--------"
$largestFile = $goFiles | Sort-Object { (Get-Content $_.FullName).Count } -Descending | Select-Object -First 1
$largestLines = (Get-Content $largestFile.FullName).Count
$largestSizeKB = [math]::Round($largestFile.Length / 1KB, 2)

Write-Host "File: $($largestFile.Name)"
Write-Host "Path: $($largestFile.FullName.Substring(2))"
Write-Host "Lines: $largestLines"
Write-Host "Size: $largestSizeKB KB"

Write-Host ""
Write-Host "================================"
Write-Host "Statistics Complete!"
