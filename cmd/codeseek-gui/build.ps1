# CodeSeek GUI Build Script
$ErrorActionPreference = "Stop"

# Find module root (where go.mod lives)
$modRoot = $PSScriptRoot
while (-not (Test-Path (Join-Path $modRoot "go.mod"))) {
    $parent = Split-Path $modRoot -Parent
    if ($parent -eq $modRoot) { throw "Cannot find go.mod" }
    $modRoot = $parent
}

# Step 1: Generate bindings
Push-Location $PSScriptRoot
wails3 generate bindings
if ($LASTEXITCODE -ne 0) { throw "Bindings generation failed" }

# Step 2: Fix @wailsio/runtime import for production
Get-ChildItem -Path "frontend\bindings" -Recurse -Filter "*.js" | ForEach-Object {
    $c = Get-Content $_.FullName -Raw
    if ($c -match '@wailsio/runtime') {
        Set-Content $_.FullName -Value ($c -replace '@wailsio/runtime', '/wails/runtime.js') -NoNewline
        Write-Host "Fixed: $($_.FullName)"
    }
}
Pop-Location

# Step 3: Build from module root
Push-Location $modRoot
$out = Join-Path $modRoot "codeseek-gui.exe"
go build -ldflags="-H windowsgui -s -w" -o $out ./cmd/codeseek-gui/
if ($LASTEXITCODE -eq 0) {
    Write-Host "Build OK: $out" -ForegroundColor Green
} else {
    throw "Build failed"
}
Pop-Location
