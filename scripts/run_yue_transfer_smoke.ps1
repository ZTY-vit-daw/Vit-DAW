<#
YUE-SCORE-TRANSFER-LEGC-SMOKE-1 real-stack driver (card 454; leg C of 440
YUE-INSTRUMENTAL-SCORE-TRANSFER-1): ONE instrumental generation through the
two-stage score-transfer route (pass1 generation -> Go Vocal->Ins score
transfer -> pass2 fixed-abc re-render) on the real VitApp stack (kernel +
agent berth form, no UI), with the YuE2 engine brought up BY THE AGENT'S
OWN engine supervision face — the script deliberately does NOT prestart the
engine. Assertion body lives in scripts/yue_transfer_smoke.py (legs T0-T6 =
card W0-W6: provider registration / kernel fixture / one instrumental
gen.jobs.start non-blocking / two-stage receipt with double job id +
conservation table + final_version_source=pass2 + pass1 artifacts on disk /
transferred-score W4 / final WAV + 381-C8 duration window + LISTENING copy /
S6 disclosure grep).

This script is a SIBLING of run_yue_wire_smoke.ps1 (372装置): the wire smoke
is NOT modified and NOT replaced — its assertion body does not know the
two-stage faces. Pattern functions are copied here (copy over premature
abstraction; the card forbids touching the wire smoke files).

Stack protocol BEFORE invoking this script (PC-RUNTIME-STACK.md six-step,
STACKGATE_DG1_DG3_V1.md §1.5):
  1) clean-check 净空亲核 (no Vit/Godot processes, ports 5555/5556/7878 free)
  2) register occupancy 登记 + push to main
  3) fetch re-read + <=60s immediate re-check fetch 重读+即时复核
  4) start the stack (this script starts kernel + agent)
  5) test (this script's driver legs)
  6) TEARDOWN_ALL_ZERO proof + release 回填 (this script's teardown is the
     safety net; the ledger release entry is the operator's step)

Engine ownership note (mirrors run_yue_wire_smoke.ps1): the YuE2 engine is
an INDEPENDENT process, started by the agent's engine supervisor (zero
manual service) and stopped by this script's teardown as a safety net; it is
NOT registered in coord/resources/PC-RUNTIME-STACK.md (that record governs
the VitApp/Godot/agent three-piece stack), but its start must错峰 with the
three-piece stack lease (enforced below by the 442 ledger gate + port
precheck on 8087).

442 lease parameter surface (STACKLEASE-OWNER-PARAM-1, mirrors
vitshell_zproduct_smoke.ps1): the lease owner is a PARAMETER; an empty
-LeaseOwner fails closed at the ledger gate with a diagnostic listing the
ledger's latest event. -LeaseCard names the card registered on the latest
ledger event (default 454). -ForensicsOwner is recorded in the run artifacts
as the forensics owner of record for this run (who leads failure forensics);
it is metadata here — the 403-style forensics reservation gate is not part
of this leg. Difference from vitshell_zproduct_smoke (registered): the gate
reads the LOCAL worktree ledger (the six-step protocol's step 3 re-checked
the pushed ledger <=60s before invocation; no git fetch inside the run).

Berth (recents) snapshot discipline (AGENTS §10, RECENTS-HYGIENE-1 裁定 b
案): the kernel writes the user-level recents file
(%APPDATA%\Vit-DAW\global_project_config.json) on open/save success. This
leg starts a REAL kernel, so: BEFORE kernel start the file is snapshotted
(recents.before.json + sha256 in the run root) -> teardown FORCE-restores it
and proves hash identity; restore failure = environment interruption, the
run exits non-zero, never silent. Additionally VIT_DAW_USER_CONFIG_DIR (351
structural isolation) redirects recents writes into the run dir when the
kernel build supports it — the snapshot stays the old-kernel兜底 either way.

Probabilistic-run protocol (AGENTS.md §8 + card 454, declared before
execution):
  runs        : 1 full-chain attempt (budget 2 attempts total). Real
                generations are never retried in-run; one rebuild
                re-attempt only for a classified environment interruption
                (port busy / kernel or agent start failure), never a blind
                rerun of a functional failure.
  generation  : exactly 1 instrumental request (the two-stage route runs
                TWO engine jobs internally: pass1 + pass2 — double
                generation cost, disclosed through T6).
  LLM budget  : ZERO — every leg drives the deterministic /agent/invoke
                tool face; no chat goal is ever created. The agent log is
                archived for the stayed-zero audit.
  wall clock  : two engine renders (pass1 21-60s + pass2 21-60s) + engine
                cold start (~40-120s model load) + kernel dwell; the job
                budget below is the stop-loss ceiling.
  success     : exit 0 — all legs pass (see yue_transfer_smoke.py header).
  fail classes: legT0_registration, legT1_fixture, legT2_start,
                legT2_blocking, legT2_status, legT2_engine_bringup,
                legT3_two_stage_missing, legT3_two_stage_receipt,
                legT3_conservation, legT3_pass1_artifacts,
                legT4_transferred_score, legT5_wav, legT5_short_output,
                legT6_disclosure, timeout, env_failure (ports busy, engine
                unreachable after supervisor bring-up, kernel/agent start
                failure), vram_over_budget (>6451 MiB engine peak —
                environment interruption, escalate, do not rerun),
                PROBABILITY CLASS pass1_invalid_generated_abc (372 §8 同族):
                pass1's generated abc deviates from the native dialect so
                the Go transfer fails classified invalid generated abc —
                recorded as-is, never rerun.
  stop-loss   : same-shape failure twice across runs -> stop, keep
                artifacts, escalate. No assertion weakening (STACKGATE
                §1.7).

Usage (run from the implementation worktree; the agent binary is built from
the worktree so it contains the 440 two-stage wiring; the kernel is a
prebuilt unchanged binary — hash and mtime recorded per AGENTS §9):
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\run_yue_transfer_smoke.ps1 `
      -KernelExe D:\Vit_DAW\VitApp\build\VitApp_artefacts\Release\VitApp.exe `
      -LeaseOwner "<owner registered on the latest PC-RUNTIME-STACK.md event>" `
      -ForensicsOwner lead
#>

[CmdletBinding()]
param(
    [string]$RepoRoot = "",
    [string]$RunRoot = "",
    [switch]$SkipBuild,
    [string]$AgentBin = "",
    [string]$KernelExe = "",
    [string]$EngineRoot = "E:\AI\YuE2",
    [int]$WaitSeconds = 30,
    [int]$KernelDwellSeconds = 20,
    [int]$EngineReadyBudgetSeconds = 300,
    [int]$JobBudgetSeconds = 420,
    [double]$VramPeakLimitMiB = 6451,  # YUE2-PC-DEPLOY-1 measured ceiling
    # 442 lease surface: empty -LeaseOwner fails closed at the ledger gate.
    [string]$LeaseOwner = "",
    [string]$LeaseCard = "454",
    [string]$ForensicsOwner = "",
    [string]$PromptStyle = ""
)

$ErrorActionPreference = "Stop"

function Resolve-RepoRoot {
    param([string]$Explicit)
    if (-not [string]::IsNullOrWhiteSpace($Explicit)) { return (Resolve-Path -LiteralPath $Explicit).Path }
    return (Split-Path -Parent (Split-Path -Parent $MyInvocation.ScriptName))
}
function Write-Step { param([string]$Message) Write-Host ""; Write-Host ("== " + $Message) -ForegroundColor Cyan }
function Write-Ok { param([string]$Message) Write-Host ("ok: " + $Message) -ForegroundColor Green }
function Write-Bad { param([string]$Message) Write-Host ("fail: " + $Message) -ForegroundColor Red }

function Get-TcpListener { param([int]$Port) return Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue | Select-Object -First 1 }
function Wait-PortListen {
    param([int]$Port, [int]$TimeoutSeconds)
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    while ((Get-Date) -lt $deadline) {
        if (Get-TcpListener -Port $Port) { return $true }
        Start-Sleep -Milliseconds 500
    }
    return $false
}
function Wait-HttpReady {
    param([string]$BaseUrl, [int]$TimeoutSeconds)
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    while ((Get-Date) -lt $deadline) {
        try {
            $resp = Invoke-WebRequest -UseBasicParsing -Uri ($BaseUrl.TrimEnd("/") + "/health") -TimeoutSec 3
            if ($resp.StatusCode -eq 200) { return $true }
        } catch { }
        Start-Sleep -Milliseconds 1000
    }
    return $false
}
function Get-VramUsedMiB {
    try {
        $line = (& nvidia-smi --query-gpu=memory.used --format=csv,noheader,nounits | Select-Object -First 1)
        return [double]::Parse(([string]$line).Trim())
    } catch { return -1 }
}

# STACKLEASE-OWNER-PARAM-1 (442): tolerant pure gate core for the stack-lease
# ledger line in coord/resources/PC-RUNTIME-STACK.md (copied from
# vitshell_zproduct_smoke.ps1; never weakens the gate: every rejection lists
# machine-checkable reasons plus the offending latest event line).
function Get-StackLeaseVerdict {
    param(
        [string[]]$LeaseLines,
        [string]$ExpectedOwner,
        [string]$ExpectedCard,
        [string[]]$GrantStates = @('预留','占用','续预留')
    )
    $result = [ordered]@{ Pass=$false; Reasons=@(); LatestLine=''; State=''; Owner=''; OwnerExpected=$ExpectedOwner; CardHit=$false }
    $latest = $null
    foreach ($line in $LeaseLines) {
        if ($line -match '^\s*-\s+\S') { $latest = $line.Trim(); break }
    }
    if ([string]::IsNullOrEmpty($latest)) {
        $result.Reasons = @('no event line found: ledger contains no line starting with "- " (expected newest-first event list in coord/resources/PC-RUNTIME-STACK.md)')
        return $result
    }
    $result.LatestLine = $latest
    $normalized = $latest -replace '（','(' -replace '）',')'
    $stateHits = @()
    foreach ($state in @($GrantStates + @('释放'))) {
        $idx = $normalized.IndexOf($state, [System.StringComparison]::Ordinal)
        if ($idx -ge 0) { $stateHits += [pscustomobject]@{ Name=$state; Index=$idx } }
    }
    if (-not $stateHits -or $stateHits.Count -eq 0) {
        $result.Reasons += 'no occupancy state marker (预留/占用/续预留) in latest event line'
    } else {
        $first = $stateHits | Sort-Object -Property Index | Select-Object -First 1
        $result.State = $first.Name
        if ($GrantStates -notcontains $first.Name) {
            $result.Reasons += ('latest event is a release (释放), not an active lease: state=' + $first.Name)
        }
    }
    if ($normalized -match '无.*启动权') {
        $result.Reasons += 'latest event declares no startup rights (无启动权)'
    }
    if ([string]::IsNullOrWhiteSpace($ExpectedCard)) {
        $result.Reasons += 'no expected card passed (pass the card id registered on the latest ledger event)'
    } elseif ($normalized.Contains($ExpectedCard)) {
        $result.CardHit = $true
    } else {
        $result.Reasons += ('latest event does not name expected card: expected=[' + $ExpectedCard + ']')
    }
    $ownerCount = ([regex]::Matches($normalized, 'owner\s*=')).Count
    if ($ownerCount -eq 0) {
        $result.Reasons += 'no owner= field in latest event line'
    } elseif ($ownerCount -gt 1) {
        $result.Reasons += ('ambiguous owner field: ' + $ownerCount + ' owner= tokens in one event line')
    } else {
        $m = [regex]::Match($normalized, 'owner\s*=\s*`([^`]+)`')
        if (-not $m.Success) { $m = [regex]::Match($normalized, 'owner\s*=\s*"([^"]+)"') }
        if (-not $m.Success) { $m = [regex]::Match($normalized, "owner\s*=\s*'([^']+)'") }
        $bareCaptured = $false
        if (-not $m.Success) {
            $m = [regex]::Match($normalized, 'owner\s*=\s*([^；;，,。、()（）\r\n]+)')
            $bareCaptured = $m.Success
        }
        if ($m.Success) {
            $value = $m.Groups[1].Value.Trim()
            if ($bareCaptured) {
                $q = [regex]::Match($value, '`([^`]+)`')
                if ($q.Success) { $value = $q.Groups[1].Value.Trim() }
            }
            $result.Owner = $value
            if ([string]::IsNullOrWhiteSpace($ExpectedOwner)) {
                $result.Reasons += ('no expected owner passed: ledger latest event owner=[' + $result.Owner + '] (pass -LeaseOwner matching this value)')
            } elseif ($result.Owner -cne $ExpectedOwner.Trim()) {
                $result.Reasons += ('owner mismatch: ledger latest event owner=[' + $result.Owner + '], expected=[' + $ExpectedOwner.Trim() + ']')
            }
        } else {
            $result.Reasons += 'owner= field present but value not extractable (unterminated quote?)'
        }
    }
    $result.Pass = ($result.Reasons.Count -eq 0)
    return $result
}

$RepoRoot = Resolve-RepoRoot -Explicit $RepoRoot
if ([string]::IsNullOrWhiteSpace($RunRoot)) {
    $RunRoot = Join-Path $RepoRoot ("coord\runs\YUE-SCORE-TRANSFER-LEGC-SMOKE-1\run_" + (Get-Date -Format "yyyyMMdd_HHmmss"))
}
New-Item -ItemType Directory -Force -Path $RunRoot | Out-Null
$RunRoot = (Resolve-Path -LiteralPath $RunRoot).Path
$DownloadDir = Join-Path $RunRoot "downloads"
New-Item -ItemType Directory -Force -Path $DownloadDir | Out-Null
$JobsDir = Join-Path $RunRoot "genapi_jobs"
New-Item -ItemType Directory -Force -Path $JobsDir | Out-Null
$AgentDrafts = Join-Path $RunRoot "agent_drafts"
New-Item -ItemType Directory -Force -Path $AgentDrafts | Out-Null
$UserConfigIsolationDir = Join-Path $RunRoot "user_config"
New-Item -ItemType Directory -Force -Path $UserConfigIsolationDir | Out-Null
$EngineStdout = Join-Path $RunRoot "engine_supervisor_stdout.log"
$EngineStderr = Join-Path $RunRoot "engine_supervisor_stderr.log"
if ([string]::IsNullOrWhiteSpace($AgentBin)) { $AgentBin = Join-Path $RunRoot "bin\VitAgent.yuetransfer.exe" }
$AgentLog = Join-Path $RunRoot "agent_last.log"
$AgentDir = Join-Path $RepoRoot "agent"
$GenapiConfig = Join-Path $RunRoot "genapi_providers.json"
$PrereqPath = Join-Path $RunRoot "prereq.txt"
$VramLog = Join-Path $RunRoot "vram_samples.log"
$DriverReportPath = Join-Path $RunRoot "transfer_report.json"
if ([string]::IsNullOrWhiteSpace($KernelExe)) { $KernelExe = "D:\Vit_DAW\VitApp\build\VitApp_artefacts\Release\VitApp.exe" }

# Berth (recents) snapshot — taken BEFORE anything starts (RECENTS-HYGIENE-1
# b 案; see header). APPDATA unavailable = environment failure before start.
if ([string]::IsNullOrWhiteSpace($env:APPDATA)) { throw "APPDATA unavailable; cannot baseline the user recents file (berth snapshot discipline)" }
$RecentsPath = Join-Path $env:APPDATA "Vit-DAW\global_project_config.json"
$RecentsBeforePath = Join-Path $RunRoot "recents.before.json"
$RecentsExisted = Test-Path -LiteralPath $RecentsPath -PathType Leaf
if ($RecentsExisted) {
    $RecentsBeforeHash = (Get-FileHash -Algorithm SHA256 -LiteralPath $RecentsPath).Hash
    Copy-Item -LiteralPath $RecentsPath -Destination $RecentsBeforePath -Force
} else {
    $RecentsBeforeHash = "absent"
}
$RecentsRestoreOk = $true

$prereq = New-Object System.Collections.Generic.List[string]
function Add-Prereq { param([string]$Line) $script:prereq.Add($Line); Write-Host $Line }

$kernelProcId = $null
$agentProcId = $null
$leaseVerdict = $null
$vramJob = $null
$outcome = "env_failure"
$driverExit = $null
$detail = ""
$vramPeakMiB = -1

try {
    Add-Prereq ("run_root=" + $RunRoot)
    Add-Prereq ("head=" + (& git -C $RepoRoot rev-parse HEAD))
    Add-Prereq ("git_status=" + ((& git -C $RepoRoot status --short) -join " ; "))
    Add-Prereq ("recents_before_sha256=" + $RecentsBeforeHash)

    Write-Step "442 lease gate: latest PC-RUNTIME-STACK.md event must grant occupancy to -LeaseOwner naming card $LeaseCard (empty owner fails closed)"
    if ([string]::IsNullOrWhiteSpace($LeaseOwner)) {
        throw "442 lease gate fail-closed: -LeaseOwner is empty — pass the owner registered on the latest PC-RUNTIME-STACK.md event"
    }
    $resourcePath = Join-Path $RepoRoot "coord\resources\PC-RUNTIME-STACK.md"
    if (-not (Test-Path -LiteralPath $resourcePath -PathType Leaf)) { throw ("stack lease ledger missing: " + $resourcePath) }
    $resourceLines = @(Get-Content -LiteralPath $resourcePath -Encoding UTF8)
    $resourceLines | Out-File -LiteralPath (Join-Path $RunRoot "lease_ledger_snapshot.md") -Encoding utf8
    $leaseVerdict = Get-StackLeaseVerdict -LeaseLines $resourceLines -ExpectedOwner $LeaseOwner -ExpectedCard $LeaseCard
    if (-not $leaseVerdict.Pass) {
        throw ("stack lease rejected by the 442 ledger gate: " + (($leaseVerdict.Reasons) -join " | ") + " [latest event: " + $leaseVerdict.LatestLine + "]")
    }
    Add-Prereq ("lease_owner=" + $LeaseOwner)
    Add-Prereq ("lease_card=" + $LeaseCard)
    Add-Prereq ("lease_latest_event=" + $leaseVerdict.LatestLine)
    Add-Prereq ("forensics_owner=" + $(if ([string]::IsNullOrWhiteSpace($ForensicsOwner)) { "unset" } else { $ForensicsOwner }))

    Write-Step "Prereq: ports 7878/5555/5556 (VitApp stack) and 8087 (YuE2 engine) must be free — engine must be DOWN so the agent supervisor bring-up is real"
    foreach ($port in 7878, 5555, 5556, 8087) {
        if (Get-TcpListener -Port $port) { throw ("port " + $port + " is already listening; aborting before any start (stack ownership rule)") }
        Add-Prereq ("port_free=" + $port)
    }

    Write-Step "VRAM precheck (desktop baseline; engine needs ~3.4GB, task peak ceiling 6451MiB)"
    $vramBefore = Get-VramUsedMiB
    Add-Prereq ("vram_before_mib=" + $vramBefore)

    if (-not $SkipBuild) {
        Write-Step "Build VitAgent from the worktree (must contain the 440 two-stage wiring)"
        New-Item -ItemType Directory -Force -Path (Split-Path -Parent $AgentBin) | Out-Null
        Push-Location $AgentDir
        try {
            & go build -o $AgentBin .\cmd\vitagent
            if ($LASTEXITCODE -ne 0) { throw ("go build failed with exit code " + $LASTEXITCODE) }
        }
        finally { Pop-Location }
    }
    elseif (-not (Test-Path -LiteralPath $AgentBin -PathType Leaf)) { throw "-SkipBuild given but isolated agent binary missing" }
    $agentItem = Get-Item -LiteralPath $AgentBin
    Add-Prereq ("agent_binary=" + $AgentBin + " size=" + $agentItem.Length + " mtime=" + $agentItem.LastWriteTime.ToString("o"))

    Write-Step "Run-scoped genapi provider config: engine block (agent-supervised bring-up; the script does NOT prestart the engine)"
    $engineExe = Join-Path $EngineRoot "engine\yue-server.exe"
    if (-not (Test-Path -LiteralPath $engineExe -PathType Leaf)) { throw ("engine binary missing: " + $engineExe) }
    $dlWin = $DownloadDir -replace "\\", "\\"
    $cfg = @"
{
  "providers": [
    {
      "id": "yue-local",
      "dialect": "yue_local",
      "base_url": "http://127.0.0.1:8087",
      "api_key": "",
      "download_dir": "$dlWin",
      "extra_params": { "seed": 11 },
      "engine": {
        "command": "$($engineExe -replace '\\', '\\')",
        "args": [
          "--model", "$($EngineRoot -replace '\\', '\\')\\models\\YuE2-3B-Q8_0.gguf",
          "--vae", "$($EngineRoot -replace '\\', '\\')\\models\\YuE2-Vae-F32.gguf",
          "--transcriber", "$($EngineRoot -replace '\\', '\\')\\models\\SheetSage2-Q8_0.gguf",
          "--tokenizer", "$($EngineRoot -replace '\\', '\\')\\models\\yue2-mothersuperior-realaudio-tokenizer-v4-Q8_0.gguf",
          "--host", "127.0.0.1", "--port", "8087", "--max-seq", "24576"
        ],
        "working_dir": "$(($EngineRoot + '\engine') -replace '\\', '\\')",
        "stdout_log": "$($EngineStdout -replace '\\', '\\')",
        "stderr_log": "$($EngineStderr -replace '\\', '\\')",
        "ready_timeout_seconds": $EngineReadyBudgetSeconds,
        "poll_interval_seconds": 2
      }
    }
  ]
}
"@
    # BOM-less UTF8: Go json.Unmarshal rejects a leading BOM.
    [System.IO.File]::WriteAllText($GenapiConfig, $cfg, (New-Object System.Text.UTF8Encoding($false)))
    Add-Prereq ("genapi_config=" + $GenapiConfig)

    Write-Step "Start kernel (prebuilt unchanged binary; hash recorded per AGENTS 9; recents isolated via VIT_DAW_USER_CONFIG_DIR + before-snapshot兜底)"
    if (-not (Test-Path -LiteralPath $KernelExe -PathType Leaf)) { throw ("kernel binary missing: " + $KernelExe) }
    $kernelItem = Get-Item -LiteralPath $KernelExe
    Add-Prereq ("kernel_binary=" + $KernelExe + " size=" + $kernelItem.Length + " mtime=" + $kernelItem.LastWriteTime.ToString("o") + " sha256=" + (Get-FileHash -Algorithm SHA256 -LiteralPath $KernelExe).Hash)
    $priorDraftRoot = [Environment]::GetEnvironmentVariable("VIT_HISTORY_DRAFT_ROOT", "Process")
    $priorDevRoot = [Environment]::GetEnvironmentVariable("VIT_DAW_DEV_ROOT", "Process")
    $priorGenapi = [Environment]::GetEnvironmentVariable("VIT_GENAPI_CONFIG", "Process")
    $priorJobs = [Environment]::GetEnvironmentVariable("VIT_GENAPI_JOBS_DIR", "Process")
    $priorUserConfig = [Environment]::GetEnvironmentVariable("VIT_DAW_USER_CONFIG_DIR", "Process")
    $env:VIT_HISTORY_DRAFT_ROOT = $AgentDrafts
    $env:VIT_DAW_DEV_ROOT = $RepoRoot
    $env:VIT_GENAPI_CONFIG = $GenapiConfig
    $env:VIT_GENAPI_JOBS_DIR = $JobsDir
    $env:VIT_DAW_USER_CONFIG_DIR = $UserConfigIsolationDir
    # The env block persists for the agent start below (both processes
    # inherit it at start time); restore happens in the outer finally.
    $kernelProc = Start-Process -FilePath $KernelExe -WorkingDirectory (Split-Path -Parent $KernelExe) -WindowStyle Hidden -PassThru
    $kernelProcId = $kernelProc.Id
    Add-Prereq ("kernel_pid=" + $kernelProcId)
    if (-not (Wait-PortListen -Port 5555 -TimeoutSeconds $WaitSeconds)) { throw "kernel ZMQ REQ port 5555 did not listen" }
    Write-Ok ("kernel up, pid=" + $kernelProcId)

    Write-Step "Start agent (isolated drafts + run-scoped genapi config + run-scoped jobs archive; inherits the run env block)"
    try {
        $agentProc = Start-Process -FilePath $AgentBin -ArgumentList @("-http", "127.0.0.1:7878", "-last-log-path", $AgentLog, "-keep-last-log-lines", "9000") -WorkingDirectory $AgentDir -WindowStyle Hidden -PassThru
    }
    finally {
        if ($null -eq $priorDraftRoot) { Remove-Item Env:VIT_HISTORY_DRAFT_ROOT -ErrorAction SilentlyContinue } else { $env:VIT_HISTORY_DRAFT_ROOT = $priorDraftRoot }
        if ($null -eq $priorDevRoot) { Remove-Item Env:VIT_DAW_DEV_ROOT -ErrorAction SilentlyContinue } else { $env:VIT_DAW_DEV_ROOT = $priorDevRoot }
        if ($null -eq $priorGenapi) { Remove-Item Env:VIT_GENAPI_CONFIG -ErrorAction SilentlyContinue } else { $env:VIT_GENAPI_CONFIG = $priorGenapi }
        if ($null -eq $priorJobs) { Remove-Item Env:VIT_GENAPI_JOBS_DIR -ErrorAction SilentlyContinue } else { $env:VIT_GENAPI_JOBS_DIR = $priorJobs }
        if ($null -eq $priorUserConfig) { Remove-Item Env:VIT_DAW_USER_CONFIG_DIR -ErrorAction SilentlyContinue } else { $env:VIT_DAW_USER_CONFIG_DIR = $priorUserConfig }
    }
    $agentProcId = $agentProc.Id
    Add-Prereq ("agent_pid=" + $agentProcId)
    if (-not (Wait-HttpReady -BaseUrl "http://127.0.0.1:7878" -TimeoutSeconds $WaitSeconds)) { throw "agent HTTP did not become ready" }
    Write-Ok ("agent up, pid=" + $agentProcId)

    if ($KernelDwellSeconds -gt 0) {
        Write-Step ("Kernel warm-up dwell " + $KernelDwellSeconds + "s")
        Start-Sleep -Seconds $KernelDwellSeconds
    }

    Write-Step "Full project access (auto-apply; gen.jobs.start is RiskConfirm)"
    $auth = Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:7878/agent/authority" -ContentType "application/json" -Body (@{ authority_mode = "full_project_access" } | ConvertTo-Json -Compress) -TimeoutSec 30
    Add-Prereq ("authority_mode=" + $auth.authority_mode)
    if ($auth.authority_mode -ne "full_project_access") { throw ("authority switch refused: " + ($auth | ConvertTo-Json -Compress)) }

    Write-Step "VRAM sampler (2s interval) while the driver runs (engine comes up mid-run via the agent supervisor)"
    $vramJob = Start-Job -ScriptBlock {
        param([string]$LogPath)
        $deadline = (Get-Date).AddMinutes(30)
        while ((Get-Date) -lt $deadline) {
            try {
                $line = (& nvidia-smi --query-gpu=memory.used,utilization.gpu --format=csv,noheader,nounits | Select-Object -First 1)
                Add-Content -LiteralPath $LogPath -Value ((Get-Date -Format "o") + " " + $line)
            } catch { }
            Start-Sleep -Seconds 2
        }
    } -ArgumentList $VramLog

    Write-Step "Run the leg C driver (T0 registration / T1 fixture / T2 one instrumental two-stage generation + engine bring-up / T3 two-stage receipt / T4 transferred score / T5 WAV+duration window / T6 disclosure)"
    $driverArgs = @(
        "-I", (Join-Path $RepoRoot "scripts\yue_transfer_smoke.py"),
        "--agent-base", "http://127.0.0.1:7878",
        "--engine-base", "http://127.0.0.1:8087",
        "--kernel-zmq", "tcp://127.0.0.1:5555",
        "--run-root", $RunRoot,
        "--download-dir", $DownloadDir,
        "--jobs-dir", $JobsDir,
        "--job-budget", [string]$JobBudgetSeconds
    )
    if (-not [string]::IsNullOrWhiteSpace($PromptStyle)) {
        $driverArgs += @("--prompt-style", $PromptStyle)
    }
    & python @driverArgs
    $driverExit = $LASTEXITCODE
    Add-Prereq ("driver_exit=" + $driverExit)

    if ($null -ne $vramJob) { Stop-Job -Job $vramJob -ErrorAction SilentlyContinue; Remove-Job -Job $vramJob -Force -ErrorAction SilentlyContinue; $vramJob = $null }
    if (Test-Path -LiteralPath $VramLog) {
        $peak = 0
        foreach ($line in (Get-Content -LiteralPath $VramLog)) {
            if ($line -match "\d{4}-\d{2}-\d{2}T.*?,(\d+)") { $v = [int]$Matches[1]; if ($v -gt $peak) { $peak = $v } }
        }
        $vramPeakMiB = $peak
        Add-Prereq ("vram_peak_mib=" + $vramPeakMiB)
        if ($vramPeakMiB -gt $VramPeakLimitMiB) {
            $outcome = "vram_over_budget"
            throw ("engine VRAM peak " + $vramPeakMiB + "MiB exceeds the 6451MiB ceiling — environment interruption, escalate")
        }
    }
    if ($driverExit -eq 0) { $outcome = "finished" } else { $outcome = "driver_failed" }
}
catch {
    $detail = $_.Exception.Message
    Add-Prereq ("fatal=" + $detail)
    Write-Bad ("fatal: " + $detail)
    if ($outcome -eq "env_failure" -and $detail -notlike "*port*" -and $detail -notlike "*listen*" -and $detail -notlike "*ready*" -and $detail -notlike "*vram*" -and $detail -notlike "*binary*" -and $detail -notlike "*lease*") { $outcome = "chain_failed" }
}
finally {
    Write-Step "Teardown (agent, kernel, engine safety net — all independent stops)"
    if ($agentProcId) { Stop-Process -Id $agentProcId -Force -ErrorAction SilentlyContinue; Add-Prereq ("stopped_agent_pid=" + $agentProcId) }
    if ($kernelProcId) { Stop-Process -Id $kernelProcId -Force -ErrorAction SilentlyContinue; Add-Prereq ("stopped_kernel_pid=" + $kernelProcId) }
    if ($null -ne $vramJob) { Stop-Job -Job $vramJob -ErrorAction SilentlyContinue; Remove-Job -Job $vramJob -Force -ErrorAction SilentlyContinue }
    # Engine safety net: the agent supervisor owns its process, but a
    # force-killed agent leaves the engine orphaned — stop it so the stack
    # releases 8087 (recorded; not a product behavior).
    $engineProc = Get-Process -Name yue-server -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($engineProc) { Stop-Process -Id $engineProc.Id -Force -ErrorAction SilentlyContinue; Add-Prereq ("stopped_engine_pid=" + $engineProc.Id) }
    Start-Sleep -Seconds 3
    foreach ($port in 7878, 5555, 5556, 8087) {
        if (Get-TcpListener -Port $port) { Add-Prereq ("port_still_busy=" + $port) } else { Add-Prereq ("port_released=" + $port) }
    }
    $vramAfter = Get-VramUsedMiB
    Add-Prereq ("vram_after_mib=" + $vramAfter)

    # LISTENING/ user-ear copy (card W5): the final pass2 WAV lands beside the
    # user listening gate regardless of the verdict (forensics on failure).
    try {
        if (Test-Path -LiteralPath $DriverReportPath -PathType Leaf) {
            $driverReport = Get-Content -LiteralPath $DriverReportPath -Raw | ConvertFrom-Json
            $wavFinal = $driverReport.t5.wav_final
            if ($wavFinal -and (Test-Path -LiteralPath $wavFinal -PathType Leaf)) {
                $listeningDir = Join-Path $RunRoot "LISTENING"
                New-Item -ItemType Directory -Force -Path $listeningDir | Out-Null
                $listeningDest = Join-Path $listeningDir "final_pass2.wav"
                Copy-Item -LiteralPath $wavFinal -Destination $listeningDest -Force
                Add-Prereq ("listening_copy=" + $listeningDest + " sha256=" + (Get-FileHash -Algorithm SHA256 -LiteralPath $listeningDest).Hash)
            } else {
                Add-Prereq ("listening_copy=skipped_no_final_wav")
            }
        } else {
            Add-Prereq ("listening_copy=skipped_no_driver_report")
        }
    } catch {
        Add-Prereq ("listening_copy_error=" + $_.Exception.Message)
    }

    # Berth (recents) force-restore + hash-identity proof (RECENTS-HYGIENE-1
    # b 案): restore failure = environment interruption, the run must not end
    # exit 0, and it is never silent.
    try {
        if ($RecentsExisted) {
            if (-not (Test-Path -LiteralPath $RecentsBeforePath -PathType Leaf)) {
                $RecentsRestoreOk = $false
                Add-Prereq ("recents_restore=failed_before_snapshot_missing")
            } else {
                Copy-Item -LiteralPath $RecentsBeforePath -Destination $RecentsPath -Force
                $recentsAfterHash = (Get-FileHash -Algorithm SHA256 -LiteralPath $RecentsPath).Hash
                if ($recentsAfterHash -ne $RecentsBeforeHash) {
                    $RecentsRestoreOk = $false
                    Add-Prereq ("recents_restore=failed_hash_mismatch after=" + $recentsAfterHash)
                } else {
                    Add-Prereq ("recents_restore=ok_hash_proven")
                }
            }
        } else {
            if (Test-Path -LiteralPath $RecentsPath -PathType Leaf) {
                # Created by this run (isolation env not honored by the kernel
                # build) — restore the absent state.
                Remove-Item -LiteralPath $RecentsPath -Force -ErrorAction SilentlyContinue
                if (Test-Path -LiteralPath $RecentsPath -PathType Leaf) {
                    $RecentsRestoreOk = $false
                    Add-Prereq ("recents_restore=failed_absent_state_not_restorable")
                } else {
                    Add-Prereq ("recents_restore=ok_absent_state_restored")
                }
            } else {
                Add-Prereq ("recents_restore=ok_stayed_absent")
            }
        }
    } catch {
        $RecentsRestoreOk = $false
        Add-Prereq ("recents_restore=error " + $_.Exception.Message)
    }
    if (-not $RecentsRestoreOk -and ($outcome -eq "finished" -or $outcome -eq "driver_failed")) {
        # Never downgrade an already-classified failure; a PASS run with a
        # failed restore is an environment interruption, not a PASS.
        $outcome = "env_failure"
        if ($detail -eq "") { $detail = "recents force-restore failed (berth snapshot discipline)" }
    }

    Add-Prereq ("finished=" + (Get-Date -Format "o"))
    $prereq | Out-File -FilePath $PrereqPath -Encoding utf8

    $report = [ordered]@{
        schema_version    = "run_yue_transfer_smoke.v1"
        card              = "YUE-SCORE-TRANSFER-LEGC-SMOKE-1"
        run_root          = $RunRoot
        lease_owner       = $LeaseOwner
        lease_card        = $LeaseCard
        forensics_owner   = $ForensicsOwner
        lease_latest_event = $leaseVerdict.LatestLine
        outcome           = $outcome
        driver_exit       = $driverExit
        driver_failure_class = $null
        recents_restore_ok = $RecentsRestoreOk
        vram_peak_mib     = $vramPeakMiB
        detail            = $detail
        prereq            = @($prereq)
    }
    try {
        if (Test-Path -LiteralPath $DriverReportPath -PathType Leaf) {
            $dr = Get-Content -LiteralPath $DriverReportPath -Raw | ConvertFrom-Json
            $report.driver_failure_class = $dr.failure_class
        }
    } catch { }
    $report | ConvertTo-Json -Depth 6 | Set-Content -LiteralPath (Join-Path $RunRoot "stack_report.json") -Encoding UTF8
}

Write-Host ""
Write-Host ("YUE_TRANSFER_STACK_VERDICT " + $outcome + " driver_exit=" + $driverExit + " recents_restore_ok=" + $RecentsRestoreOk)
switch ($outcome) {
    "finished" { exit 0 }
    "vram_over_budget" { exit 2 }
    "env_failure" { exit 2 }
    default { exit 1 }
}
