#Requires -Version 7
<#
.SYNOPSIS
    Gera o instalador Windows do Meeting Notes.

.PARAMETER Version
    Versão do release (ex: 1.0.0). Padrão: lê do wails.json.

.PARAMETER SkipTests
    Pula os testes Go antes de compilar.

.PARAMETER NoNSIS
    Gera um ZIP portátil completo, sem instalador NSIS.

.PARAMETER PreflightOnly
    Verifica dependências e assets sem executar testes ou compilar.

.EXAMPLE
    .\build.ps1
    .\build.ps1 -Version 1.2.0
    .\build.ps1 -Version 1.2.0 -SkipTests
#>
param(
    [string]$Version = "",
    [switch]$SkipTests,
    [switch]$NoNSIS,
    [switch]$PreflightOnly
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$ProjectRoot = $PSScriptRoot
$WailsDir    = Join-Path $ProjectRoot "cmd\desktop"
$WailsJson   = Join-Path $WailsDir "wails.json"
$DistDir     = Join-Path $ProjectRoot "dist"
$AudioServiceSrc  = Join-Path $ProjectRoot "audio-service\build\dist\audio-service"
$AudioServiceDest = Join-Path $WailsDir    "build\bin\audio-service"
$AudioServiceExe  = Join-Path $AudioServiceSrc "audio-service.exe"
$WhisperCli       = Join-Path $ProjectRoot "audio-service\vendor\whispercpp\whisper-cli.exe"
$BundledCli       = Join-Path $AudioServiceSrc "_internal\whispercpp\whisper-cli.exe"
$BundledCliDest   = Join-Path $AudioServiceDest "_internal\whispercpp\whisper-cli.exe"
$CopilotCliSrc    = Join-Path $WailsDir "build\copilot-cli"
$CopilotCliDest   = Join-Path $WailsDir "build\bin\copilot-cli"
$CopilotCliExe    = Join-Path $CopilotCliSrc "copilot.exe"
$CopilotCliLicense = Join-Path $CopilotCliSrc "LICENSE.md"
$CopilotFetchScript = Join-Path $WailsDir "build\fetch-copilot-cli.ps1"

# ── helpers ──────────────────────────────────────────────────────────────────

function Write-Step([string]$msg) {
    Write-Host "`n▶  $msg" -ForegroundColor Cyan
}

function Write-Ok([string]$msg) {
    Write-Host "✓  $msg" -ForegroundColor Green
}

function Write-Fail([string]$msg) {
    Write-Host "✗  $msg" -ForegroundColor Red
}

# ── pre-flight checks ─────────────────────────────────────────────────────────

Write-Step "Verificando dependências"

$requiredCommands = @(
    @{ Name = "wails"; Hint = "Instale o Wails CLI v2 e confirme que ele está no PATH." },
    @{ Name = "go"; Hint = "Instale Go 1.22 ou posterior e confirme que está no PATH." },
    @{ Name = "node"; Hint = "Instale Node.js 20 ou posterior e confirme que está no PATH." },
    @{ Name = "npm"; Hint = "Instale npm e confirme que está no PATH." }
)

foreach ($tool in $requiredCommands) {
    if (-not (Get-Command $tool.Name -ErrorAction SilentlyContinue)) {
        Write-Fail "$($tool.Name) não encontrado. $($tool.Hint)"
        exit 1
    }
}

if (-not $NoNSIS) {
    $makensis = Get-Command makensis -ErrorAction SilentlyContinue
    $makensisPath = if ($makensis) { $makensis.Source } else { $null }
    if (-not $makensis) {
        $programFilesRoots = @(
            [Environment]::GetEnvironmentVariable("ProgramFiles(x86)"),
            $env:ProgramFiles
        ) | Where-Object { $_ }
        $nsisCandidates = @(
            $programFilesRoots |
                ForEach-Object { Join-Path $_ "NSIS\makensis.exe" } |
                Where-Object { Test-Path $_ -PathType Leaf }
        )

        if ($nsisCandidates) {
            $makensisPath = $nsisCandidates[0]
            $nsisDirectory = Split-Path $makensisPath -Parent
            $env:PATH = "$nsisDirectory;$env:PATH"
        }
    }

    if (-not $makensisPath) {
        Write-Fail "NSIS não encontrado no PATH nem no diretório padrão de instalação."
        Write-Host "  Instale NSIS ou use .\build.ps1 -NoNSIS para gerar um ZIP portátil completo." -ForegroundColor Yellow
        exit 1
    }
    Write-Ok "NSIS encontrado: $makensisPath"
}

Write-Ok "Wails $(wails version 2>&1 | Select-String 'v\d' | ForEach-Object { $_.Matches[0].Value })"

if (-not (Test-Path $WailsJson -PathType Leaf)) {
    Write-Fail "Configuração Wails não encontrada em: $WailsJson"
    exit 1
}

if (-not (Test-Path $WhisperCli -PathType Leaf)) {
    Write-Fail "whisper-cli.exe (Vulkan) não encontrado em: $WhisperCli"
    Write-Host "  Obtenha a versão pinada com: .\audio-service\build\fetch-whispercpp.ps1" -ForegroundColor Yellow
    exit 1
}

if (-not (Test-Path $AudioServiceExe -PathType Leaf)) {
    Write-Fail "Executável do audio-service não encontrado em: $AudioServiceExe"
    Write-Host "  Gere o bundle com o Python do venv:" -ForegroundColor Yellow
    Write-Host "    cd audio-service" -ForegroundColor Yellow
    Write-Host "    .venv\Scripts\python.exe -m PyInstaller build\pyinstaller\audio-service.spec --distpath build\dist --workpath build\work --noconfirm" -ForegroundColor Yellow
    exit 1
}

if (-not (Test-Path $BundledCli -PathType Leaf)) {
    Write-Fail "O bundle do audio-service não contém _internal\whispercpp\whisper-cli.exe."
    Write-Host "  O bundle está desatualizado; regenere-o com o Python do venv (comando acima)." -ForegroundColor Yellow
    exit 1
}

$CopilotVersion = (Get-Content (Join-Path $WailsDir "build\copilot-cli.version") -Raw).Trim()
$CopilotExpectedHash = (Get-Content (Join-Path $WailsDir "build\copilot-cli.sha256") -Raw).Trim()
$CopilotLicenseExpectedHash = (Get-Content (Join-Path $WailsDir "build\copilot-cli-license.sha256") -Raw).Trim()
if (-not (Test-Path $CopilotCliExe -PathType Leaf) -or -not (Test-Path $CopilotCliLicense -PathType Leaf)) {
    if ($PreflightOnly) {
        Write-Fail "GitHub Copilot CLI v$CopilotVersion ou a licença não encontrados em: $CopilotCliSrc"
        Write-Host "  Obtenha e verifique o bundle com: .\cmd\desktop\build\fetch-copilot-cli.ps1" -ForegroundColor Yellow
        exit 1
    }

    Write-Step "Obtendo GitHub Copilot CLI v$CopilotVersion"
    & $CopilotFetchScript
    if (-not (Test-Path $CopilotCliExe -PathType Leaf) -or -not (Test-Path $CopilotCliLicense -PathType Leaf)) {
        Write-Fail "O bundle do GitHub Copilot CLI não foi preparado corretamente."
        exit 1
    }
}
$CopilotActualHash = (Get-FileHash -LiteralPath $CopilotCliExe -Algorithm SHA256).Hash.ToLowerInvariant()
if ($CopilotActualHash -ne $CopilotExpectedHash) {
    Write-Fail "SHA-256 inválido para o GitHub Copilot CLI v$CopilotVersion."
    Write-Host "  Esperado: $CopilotExpectedHash" -ForegroundColor Yellow
    Write-Host "  Recebido: $CopilotActualHash" -ForegroundColor Yellow
    exit 1
}
$CopilotLicenseActualHash = (Get-FileHash -LiteralPath $CopilotCliLicense -Algorithm SHA256).Hash.ToLowerInvariant()
if ($CopilotLicenseActualHash -ne $CopilotLicenseExpectedHash) {
    Write-Fail "A licença empacotada do GitHub Copilot CLI v$CopilotVersion não corresponde ao arquivo pinado."
    exit 1
}
Write-Ok "GitHub Copilot CLI v$CopilotVersion verificado por SHA-256"

if ($PreflightOnly) {
    Write-Ok "Preflight concluído; testes e build não foram executados."
    exit 0
}

# ── version ───────────────────────────────────────────────────────────────────

$config = Get-Content $WailsJson -Raw | ConvertFrom-Json

if ($Version -eq "") {
    $Version = $config.info.productVersion
    Write-Host "  Usando versão do wails.json: $Version" -ForegroundColor DarkGray
} else {
    # Persist new version into wails.json
    $config.info.productVersion = $Version
    $config | ConvertTo-Json -Depth 10 | Set-Content $WailsJson -Encoding UTF8
    Write-Ok "Versão atualizada para $Version no wails.json"
}

# ── tests ─────────────────────────────────────────────────────────────────────

if (-not $SkipTests) {
    Write-Step "Executando testes Go"
    Push-Location $ProjectRoot
    go test ./internal/... 2>&1 | ForEach-Object { Write-Host "  $_" }
    if ($LASTEXITCODE -ne 0) {
        Write-Fail "Testes falharam — corrija antes de gerar o instalador."
        exit 1
    }
    Write-Ok "Todos os testes passaram"
    Pop-Location
}

# ── build ─────────────────────────────────────────────────────────────────────

Write-Step "Compilando aplicação (versão $Version)"

Push-Location $WailsDir

# Step 1: clean build (binary only, no NSIS yet)
wails build -clean
$buildExit = $LASTEXITCODE
Pop-Location

if ($buildExit -ne 0) {
    Write-Fail "wails build falhou (código $buildExit)"
    exit 1
}

# Step 2: copy audio-service bundle (must happen after -clean)
Write-Step "Copiando bundle do audio-service"
Copy-Item $AudioServiceSrc $AudioServiceDest -Recurse -Force
Write-Ok "audio-service copiado para build\bin"

# Step 3: copy the unmodified Copilot CLI and its version-matched license
Write-Step "Copiando GitHub Copilot CLI v$CopilotVersion"
New-Item -ItemType Directory -Path $CopilotCliDest -Force | Out-Null
Copy-Item -LiteralPath $CopilotCliExe -Destination $CopilotCliDest -Force
Copy-Item -LiteralPath $CopilotCliLicense -Destination $CopilotCliDest -Force
Write-Ok "GitHub Copilot CLI e licença copiados para build\bin"

# Step 4: smoke test — whisper.cpp deve carregar suas DLLs empacotadas
Write-Step "Smoke test do whisper.cpp empacotado"
& $BundledCliDest --help *> $null
$whisperCliExit = $LASTEXITCODE
if ($whisperCliExit -ne 0) {
    Write-Fail "whisper-cli.exe não iniciou (código $whisperCliExit). O artefato não será coletado."
    exit 1
}
Write-Ok "whisper-cli.exe smoke test: OK"

# Step 5: smoke test — o exe empacotado precisa subir e responder /health
Write-Step "Smoke test do audio-service empacotado"

$SmokePort = 8877
$SmokeExe  = Join-Path $AudioServiceDest "audio-service.exe"
$SmokeTimeoutSec = 120

if (Get-NetTCPConnection -LocalPort $SmokePort -ErrorAction SilentlyContinue) {
    Write-Fail "Porta $SmokePort já está em uso — o smoke test não pode rodar."
    Write-Host "  Libere a porta e rode o build novamente:" -ForegroundColor Yellow
    Write-Host "    Get-NetTCPConnection -LocalPort $SmokePort | Select-Object OwningProcess" -ForegroundColor Yellow
    exit 1
}

$smokeProc     = $null
$smokeOk       = $false
$smokeExited   = $false
$smokeExitCode = 0
$smokeWatch    = [System.Diagnostics.Stopwatch]::StartNew()

try {
    $smokeProc = Start-Process -FilePath $SmokeExe `
                               -ArgumentList "--port", "$SmokePort" `
                               -WindowStyle Hidden -PassThru

    while ($smokeWatch.Elapsed.TotalSeconds -lt $SmokeTimeoutSec) {
        if ($smokeProc.HasExited) {
            $smokeExited   = $true
            $smokeExitCode = $smokeProc.ExitCode
            break
        }

        try {
            $resp = Invoke-WebRequest -Uri "http://127.0.0.1:$SmokePort/health" -UseBasicParsing -TimeoutSec 2
            if ($resp.StatusCode -eq 200) {
                $smokeOk = $true
                break
            }
        } catch {
            # serviço ainda subindo — tenta de novo
        }

        Start-Sleep -Seconds 1
    }
} finally {
    $smokeWatch.Stop()
    if ($smokeProc -and -not $smokeProc.HasExited) {
        Stop-Process -Id $smokeProc.Id -Force -ErrorAction SilentlyContinue
    }
}

$smokeSecs = [math]::Round($smokeWatch.Elapsed.TotalSeconds)

if (-not $smokeOk) {
    if ($smokeExited) {
        Write-Fail "audio-service smoke test: FALHOU (processo encerrou sozinho com código $smokeExitCode após ${smokeSecs}s)"
    } else {
        Write-Fail "audio-service smoke test: FALHOU (sem HTTP 200 em /health após ${smokeSecs}s, orçamento de ${SmokeTimeoutSec}s)"
    }
    Write-Host "  O audio-service empacotado não iniciou; o artefato não será coletado." -ForegroundColor Yellow
    Write-Host "  Regenere o bundle com o Python do venv:" -ForegroundColor Yellow
    Write-Host "    cd audio-service" -ForegroundColor Yellow
    Write-Host "    .venv\Scripts\python.exe -m PyInstaller build\pyinstaller\audio-service.spec --distpath build\dist --workpath build\work --noconfirm" -ForegroundColor Yellow
    Write-Host "  Depois valide manualmente: audio-service\build\dist\audio-service\audio-service.exe --port $SmokePort" -ForegroundColor Yellow
    exit 1
}

Write-Ok "audio-service smoke test: OK ($smokeSecs s)"

if (-not $NoNSIS) {
    # Step 6: regenerate wails_tools.nsh and run NSIS (no -clean, bundled services survive)
    Push-Location $WailsDir
    wails build -nsis
    $nsisExit = $LASTEXITCODE
    Pop-Location

    if ($nsisExit -ne 0) {
        Write-Fail "NSIS falhou (código $nsisExit)"
        exit 1
    }
}

Write-Ok "Compilação concluída"

# ── collect artifacts ─────────────────────────────────────────────────────────

Write-Step "Coletando artefatos"

$BinDir = Join-Path $WailsDir "build\bin"

if ($NoNSIS) {
    $src = Get-ChildItem $BinDir -Filter "*.exe" | Where-Object { $_.Name -notlike "*installer*" } | Select-Object -First 1
    if (-not $src) { Write-Fail "Executável não encontrado em $BinDir"; exit 1 }
    $destName = "meeting-notes-$Version-windows-amd64-portable.zip"
} else {
    $src = Get-ChildItem $BinDir -Filter "*installer*.exe" | Select-Object -First 1
    if (-not $src) { Write-Fail "Instalador não encontrado em $BinDir"; exit 1 }
    $destName = "meeting-notes-$Version-windows-amd64-installer.exe"
}

if ($src.Length -le 0) {
    Write-Fail "O artefato de origem está vazio: $($src.FullName)"
    exit 1
}

$dest = Join-Path $DistDir $destName
$null = New-Item -ItemType Directory -Path $DistDir -Force
$stagedDest = Join-Path $DistDir "$([System.IO.Path]::GetFileNameWithoutExtension($destName))-$([guid]::NewGuid().ToString('N'))$([System.IO.Path]::GetExtension($destName))"

try {
    if ($NoNSIS) {
        Compress-Archive -Path @($src.FullName, $AudioServiceDest, $CopilotCliDest) -DestinationPath $stagedDest -CompressionLevel Optimal
        Add-Type -AssemblyName System.IO.Compression.FileSystem
        $archive = [System.IO.Compression.ZipFile]::OpenRead($stagedDest)
        try {
            $entries = @($archive.Entries | ForEach-Object { $_.FullName.Replace("\", "/") })
            $requiredEntries = @(
                $src.Name,
                "audio-service/audio-service.exe",
                "copilot-cli/copilot.exe",
                "copilot-cli/LICENSE.md"
            )
            foreach ($entry in $requiredEntries) {
                if ($entry -notin $entries) {
                    Write-Fail "O ZIP portátil não contém o arquivo esperado: $entry"
                    exit 1
                }
            }
        } finally {
            $archive.Dispose()
        }
    } else {
        Copy-Item $src.FullName $stagedDest
    }

    if ((Get-Item $stagedDest).Length -le 0) {
        Write-Fail "O artefato coletado está vazio: $stagedDest"
        exit 1
    }

    Move-Item $stagedDest $dest -Force
} finally {
    if (Test-Path $stagedDest) {
        Remove-Item -LiteralPath $stagedDest -Force
    }
}

if ((Get-Item $dest).Length -le 0) {
    Write-Fail "O artefato coletado está vazio: $dest"
    exit 1
}

# ── summary ───────────────────────────────────────────────────────────────────

$sizeMB = [math]::Round((Get-Item $dest).Length / 1MB, 1)

Write-Host ""
Write-Host "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━" -ForegroundColor DarkGray
Write-Ok "Artefato gerado com sucesso"
Write-Host "  Arquivo : $dest" -ForegroundColor White
Write-Host "  Tamanho : $sizeMB MB" -ForegroundColor White
Write-Host "  Versão  : $Version" -ForegroundColor White
Write-Host "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━" -ForegroundColor DarkGray
Write-Host ""
