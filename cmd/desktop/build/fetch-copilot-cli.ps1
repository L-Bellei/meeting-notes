#Requires -Version 7
<#
.SYNOPSIS
    Downloads and verifies the pinned GitHub Copilot CLI for the Windows desktop build.
#>

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$Version = (Get-Content (Join-Path $PSScriptRoot "copilot-cli.version") -Raw).Trim()
$ExpectedArchiveHash = (Get-Content (Join-Path $PSScriptRoot "copilot-cli-archive.sha256") -Raw).Trim()
$ExpectedCliHash = (Get-Content (Join-Path $PSScriptRoot "copilot-cli.sha256") -Raw).Trim()
$ExpectedLicenseHash = (Get-Content (Join-Path $PSScriptRoot "copilot-cli-license.sha256") -Raw).Trim()
$ArchiveName = "copilot-win32-x64.zip"
$ArchiveUri = "https://github.com/github/copilot-cli/releases/download/v$Version/$ArchiveName"
$LicenseUri = "https://raw.githubusercontent.com/github/copilot-cli/v$Version/LICENSE.md"
$OutputDir = Join-Path $PSScriptRoot "copilot-cli"
$TempDir = Join-Path $env:TEMP ("meeting-notes-copilot-cli-" + [guid]::NewGuid().ToString("N"))

New-Item -ItemType Directory -Path $TempDir | Out-Null
try {
    $ArchivePath = Join-Path $TempDir $ArchiveName
    $LicensePath = Join-Path $TempDir "LICENSE.md"
    $ExtractDir = Join-Path $TempDir "extracted"

    Write-Host "Baixando GitHub Copilot CLI v$Version"
    Invoke-WebRequest -Uri $ArchiveUri -OutFile $ArchivePath
    $ActualArchiveHash = (Get-FileHash -LiteralPath $ArchivePath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($ActualArchiveHash -ne $ExpectedArchiveHash) {
        throw "SHA-256 inválido para $ArchiveName (esperado $ExpectedArchiveHash, recebido $ActualArchiveHash)."
    }

    Write-Host "Baixando a licença correspondente"
    Invoke-WebRequest -Uri $LicenseUri -OutFile $LicensePath
    $ActualLicenseHash = (Get-FileHash -LiteralPath $LicensePath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($ActualLicenseHash -ne $ExpectedLicenseHash) {
        throw "SHA-256 inválido para LICENSE.md (esperado $ExpectedLicenseHash, recebido $ActualLicenseHash)."
    }

    Expand-Archive -LiteralPath $ArchivePath -DestinationPath $ExtractDir
    $CliPath = Join-Path $ExtractDir "copilot.exe"
    $ExtractedFiles = @(Get-ChildItem -LiteralPath $ExtractDir -File -Recurse)
    if (-not (Test-Path -LiteralPath $CliPath -PathType Leaf) -or $ExtractedFiles.Count -ne 1) {
        throw "O arquivo ZIP não tem a estrutura esperada de um único copilot.exe."
    }
    $ActualCliHash = (Get-FileHash -LiteralPath $CliPath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($ActualCliHash -ne $ExpectedCliHash) {
        throw "SHA-256 inválido para copilot.exe (esperado $ExpectedCliHash, recebido $ActualCliHash)."
    }

    New-Item -ItemType Directory -Path $OutputDir -Force | Out-Null
    Copy-Item -LiteralPath $CliPath -Destination (Join-Path $OutputDir "copilot.exe") -Force
    Copy-Item -LiteralPath $LicensePath -Destination (Join-Path $OutputDir "LICENSE.md") -Force
    Write-Host "OK: $OutputDir (v$Version; SHA-256 $ActualArchiveHash)"
} finally {
    if (Test-Path -LiteralPath $TempDir) {
        Remove-Item -LiteralPath $TempDir -Recurse -Force
    }
}
