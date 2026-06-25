param(
    [string]$ProjectRoot = (Resolve-Path "$PSScriptRoot\..").Path,
    [string]$GoExe = ""
)

$ErrorActionPreference = "Stop"

if ([string]::IsNullOrWhiteSpace($GoExe)) {
    $candidates = @(
        "D:\GoWorks\tools\go1.25.8\go\bin\go.exe",
        "C:\Program Files\Go\bin\go.exe",
        "go"
    )
    foreach ($candidate in $candidates) {
        try {
            $cmd = Get-Command $candidate -ErrorAction Stop
            $GoExe = $cmd.Source
            break
        } catch {
        }
    }
}

if ([string]::IsNullOrWhiteSpace($GoExe)) {
    throw "go executable not found"
}

$binDir = Join-Path $ProjectRoot "bin"
$distDir = Join-Path $ProjectRoot "dist"
$binary = Join-Path $binDir "wb.exe"
$zipPath = Join-Path $distDir "wordbook-cli-windows-amd64.zip"
$stagingDir = Join-Path $distDir "wordbook-cli-windows-amd64"

New-Item -ItemType Directory -Force -Path $binDir | Out-Null
New-Item -ItemType Directory -Force -Path $distDir | Out-Null

Push-Location $ProjectRoot
try {
    & $GoExe test ./...
    if ($LASTEXITCODE -ne 0) { throw "go test failed" }

    & $GoExe build -ldflags "-s -w" -o $binary ./cmd/wb
    if ($LASTEXITCODE -ne 0) { throw "go build failed" }

    if (Test-Path $zipPath) {
        Remove-Item -LiteralPath $zipPath -Force
    }

    if (Test-Path $stagingDir) {
        Remove-Item -LiteralPath $stagingDir -Recurse -Force
    }
    New-Item -ItemType Directory -Force -Path $stagingDir | Out-Null
    New-Item -ItemType Directory -Force -Path (Join-Path $stagingDir "bin") | Out-Null
    New-Item -ItemType Directory -Force -Path (Join-Path $stagingDir "docs") | Out-Null
    New-Item -ItemType Directory -Force -Path (Join-Path $stagingDir "wordbooks") | Out-Null

    Copy-Item -LiteralPath "bin\wb.exe" -Destination (Join-Path $stagingDir "bin\wb.exe")
    Copy-Item -LiteralPath "README.md" -Destination $stagingDir
    Copy-Item -LiteralPath "docs\USAGE.md" -Destination (Join-Path $stagingDir "docs\USAGE.md")
    Copy-Item -LiteralPath "WORDBOOK_CLI_DESIGN.md" -Destination $stagingDir
    Copy-Item -LiteralPath "wordbook.json" -Destination $stagingDir
    Copy-Item -LiteralPath "wordbooks.index.json" -Destination $stagingDir
    Copy-Item -LiteralPath "LICENSE" -Destination $stagingDir
    Get-ChildItem -Path "wordbooks" -Filter "*.json" -File | ForEach-Object {
        Copy-Item -LiteralPath $_.FullName -Destination (Join-Path $stagingDir "wordbooks\$($_.Name)")
    }

    $stateFiles = @{
        "progress.json" = "[]`n"
        "daily-plans.json" = "[]`n"
        "mistakes.json" = "[]`n"
    }
    $utf8NoBom = New-Object System.Text.UTF8Encoding $false
    foreach ($entry in $stateFiles.GetEnumerator()) {
        [System.IO.File]::WriteAllText((Join-Path $stagingDir $entry.Key), $entry.Value, $utf8NoBom)
    }

    Compress-Archive -Path (Join-Path $stagingDir "*") -DestinationPath $zipPath -Force

    Write-Output "go: $GoExe"
    Write-Output "binary: $binary"
    Write-Output "package: $zipPath"
} finally {
    Pop-Location
}
