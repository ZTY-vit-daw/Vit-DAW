<#
LESSON-FINALVERSION-1 (527) real-stack lifecycle owner: S19 成曲两版（versions）
链路腿——kernel + agent 双进程 berth（无 Godot；D5 主管裁定=以断言面为准修正
卡面「kernel-only」措辞）。Zero-LLM; the assertion body lives in
scripts/lesson_finalversion_stackleg.py (this script never asserts — it owns
the stack lifecycle). SIBLING of run_lesson_render_materials.ps1 (513;
pattern functions copied verbatim, the 513 device is NOT modified).

Berth form (contract §10, D5): KERNEL + AGENT, no Godot. Rationale: the
assertion list requires the agent HTTP face (/agent/lesson/versions/* status
+ prepare + E8 preference + E13 state) which a kernel-only berth cannot
carry; Godot is excluded (513 最小进程精神：零 UI、零 LLM).

Per contract §10 the driver:
  fixture A: new_project -> save_as (run projects/ dir) -> 2/4 拍号表 + set_tempo
  -> 答题一/二/三/鼓 四轨（add+rename+mute 全静音）-> 答题三 import 16 拍
  fixture SMF -> readback -> save；session fixture 直植（s19 active+versions，
  装置夹具注入——报告如实声明）-> agent HTTP: versions/status(A13 空视图) ->
  prepare(双版渲染) -> status(ready+指纹稳定) -> prepare 幂等复用(reused=true
  + mute 账亲证) -> E8 偏好落记录（E13 state 回读）-> 失败注入腿（空源
  fixture B：versions_source_empty 如实披露 + 偏好维持呈现侧禁用语义的服务端
  边界亲证）-> teardown 轨数/mute 账亲证。

Stack protocol BEFORE invoking (PC-RUNTIME-STACK.md six-step): clean-check ->
register occupancy (owner + card 527) -> push + re-read + <=60s re-check ->
run this script -> TEARDOWN ALL_ZERO proof + release.

442 lease gate (STACKLEASE-OWNER-PARAM-1; verbatim 513 copy): REAL mode
requires -LeaseOwner matching the latest local PC-RUNTIME-STACK.md event
naming card 527 (-LeaseCard default 527); empty owner fails closed with the
ledger's latest event in the diagnostic.

Recents discipline (AGENTS §10, RECENTS-HYGIENE-1 裁定 b 案; verbatim 513):
BEFORE kernel start %APPDATA%\Vit-DAW\global_project_config.json is
snapshotted (recents.before.json + sha256 in the run stamp dir) -> teardown
FORCE-restores it and proves hash identity; restore failure = environment
interruption, run exits non-zero, never silent. 351 structural isolation
(VIT_DAW_USER_CONFIG_DIR into the run dir) is the primary guard, the
snapshot is the old-kernel兜底.

Agent binary: -AgentExe must contain the 527 changes (AGENTS §9 -SkipBuild
discipline: record mtime+sha256 in prereq). The agent is started with
VIT_AGENT_HTTP_ADDR bound to 127.0.0.1:<AgentPort> (default 7878) and VSP
hub registration disabled; kernel ZMQ endpoints stay 5555/5556 defaults.
VIT_LESSON_VERSION_B_PRESET may override the version B preset (default=
EP 1 factory fxp, D4 frozen candidate; missing file=agent honest
seam_not_configured——the driver surfaces it fail-honest, not a pass).

Probabilistic-run protocol (AGENTS §8, declared before execution):
  runs       : 1 full attempt (budget 2 attempts total). One rebuild
               re-attempt ONLY for a classified environment interruption
               (port busy / kernel or agent start failure), never a blind
               rerun of a defect outcome.
  LLM budget : ZERO — kernel ZMQ + agent HTTP only; no chat goal is created.
  success    : exit 0 — driver exit 0 (A1–A6 contract assertions green) and
               recents restore proven.
  fail classes:
    environment_interrupt  ports busy, kernel/agent start failure, ZMQ/HTTP
                           transport, recents restore failure (driver exit 2)
    render_pipeline_defect mount/param/import/mute/render defect on a healthy
                           stack (driver exit 4 -> ps1 exit 1)
    candidate_defect       version B SILENT / transcript channel broken ->
                           driver exit 4 (D4: 登记不换选——换选权在 D-5/用户)
  stop-loss  : same-shape failure twice across runs at the same
               deterministic breakpoint -> stop, keep artifacts, escalate.

Usage:
  # Device self-test (no stack, no side effects; exit 0 expected):
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\run_lesson_finalversion_stackleg.ps1 -DryRun
  # Lead leg (registered window; kernel+agent from registered binaries):
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\run_lesson_finalversion_stackleg.ps1 `
      -LeaseOwner "<owner on the latest PC-RUNTIME-STACK.md event>" `
      [-KernelExe D:\Vit_DAW\VitApp\build\VitApp_artefacts\Release\VitApp.exe] `
      [-AgentExe D:\Vit_DAW\agent\bin\VitAgent.exe] `
      [-SkipFailureLeg] (debug knob: skip the empty-source injection leg)

Exit codes: 0 finished; 1 defect (read lesson_finalversion_report.json); 2
environment; 3 usage.
#>

[CmdletBinding()]
param(
    [string]$RepoRoot = "",
    [string]$RunRoot = "",
    [switch]$DryRun,
    [string]$LeaseOwner = "",
    [string]$LeaseCard = "527",
    [string]$KernelExe = "",
    [string]$AgentExe = "",
    [int]$AgentPort = 7878,
    [int]$WaitSeconds = 60,
    [int]$KernelDwellSeconds = 5,
    [switch]$SkipFailureLeg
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

# STACKLEASE-OWNER-PARAM-1 (442): tolerant pure gate core (verbatim 513 copy;
# never weakens the gate: every rejection lists machine-checkable reasons plus
# the offending latest event line).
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

# ----------------------------------------------------------------------------
# usage validation (before ANY side effect; exit 3 on violation)
$script:UsageError = ""
if ([string]::IsNullOrWhiteSpace($AgentExe) -and -not $DryRun) {
    $script:UsageError = "-AgentExe is required in REAL mode (agent binary must contain the 527 changes; AGENTS §9 skip-build discipline)"
}
if ($script:UsageError -ne "") {
    Write-Bad ("usage: " + $script:UsageError)
    exit 3
}

$RepoRoot = Resolve-RepoRoot -Explicit $RepoRoot
$DriverPy = Join-Path $RepoRoot "scripts\lesson_finalversion_stackleg.py"
$CardDir = Join-Path $RepoRoot "coord\runs\LESSON-FINALVERSION-1"

# ----------------------------------------------------------------------------
# DryRun: parameter validation + plan print, ZERO side effects
if ($DryRun) {
    Write-Step "DryRun plan (stack NOT started; nothing below will execute)"
    Write-Host ("repo_root            = " + $RepoRoot)
    Write-Host ("driver_body          = " + $DriverPy + " exists=" + (Test-Path -LiteralPath $DriverPy -PathType Leaf))
    Write-Host ("card_dir             = " + $CardDir + " exists=" + (Test-Path -LiteralPath $CardDir -PathType Container))
    Write-Host ("berth_form           = kernel + agent, no Godot (D5 裁定：断言面需 agent HTTP)")
    Write-Host ("lease_gate           = 442 fail-closed: -LeaseOwner must match the latest PC-RUNTIME-STACK.md event, -LeaseCard=" + $LeaseCard)
    Write-Host ("ports_plan           = 5555 (kernel ZMQ REQ) / 5556 (kernel ZMQ SUB) / " + $AgentPort + " (agent HTTP) free")
    Write-Host ("recents_plan         = snapshot before kernel start; teardown force-restore + sha256 proof; VIT_DAW_USER_CONFIG_DIR 351 isolation")
    Write-Host ("version_b_preset     = " + $(if ($env:VIT_LESSON_VERSION_B_PRESET) { $env:VIT_LESSON_VERSION_B_PRESET } else { "C:/ProgramData/Surge XT/patches_factory/Keys/EP 1.fxp (D4 默认; env VIT_LESSON_VERSION_B_PRESET 可覆盖)" }))
    Write-Host ("failure_leg          = " + $(if ($SkipFailureLeg) { "skipped (-SkipFailureLeg)" } else { "empty-source fixture B injection leg" }))
    Write-Host ("llm_budget           = 0 (kernel ZMQ + agent HTTP only; no chat goal)")
    Write-Ok "DryRun OK (parameter surface valid; exit 0)"
    exit 0
}

# ----------------------------------------------------------------------------
# REAL run
if ([string]::IsNullOrWhiteSpace($RunRoot)) {
    $RunRoot = $CardDir
}
New-Item -ItemType Directory -Force -Path $RunRoot | Out-Null
$RunRoot = (Resolve-Path -LiteralPath $RunRoot).Path
$Stamp = Get-Date -Format "yyyyMMdd_HHmmss"
$RunStampDir = Join-Path $RunRoot ("run_" + $Stamp)
New-Item -ItemType Directory -Force -Path $RunStampDir | Out-Null
$UserConfigIsolationDir = Join-Path $RunStampDir "user_config"
New-Item -ItemType Directory -Force -Path $UserConfigIsolationDir | Out-Null
$AgentDrafts = Join-Path $RunStampDir "agent_drafts"
New-Item -ItemType Directory -Force -Path $AgentDrafts | Out-Null
if ([string]::IsNullOrWhiteSpace($KernelExe)) { $KernelExe = "D:\Vit_DAW\VitApp\build\VitApp_artefacts\Release\VitApp.exe" }
$PrereqPath = Join-Path $RunStampDir "prereq.txt"

$prereq = New-Object System.Collections.Generic.List[string]
function Add-Prereq { param([string]$Line) $script:prereq.Add($Line); Write-Host $Line }

# Recents snapshot — BEFORE anything starts (RECENTS-HYGIENE-1 b 案)
if ([string]::IsNullOrWhiteSpace($env:APPDATA)) { throw "APPDATA unavailable; cannot baseline the user recents file (berth snapshot discipline)" }
$RecentsPath = Join-Path $env:APPDATA "Vit-DAW\global_project_config.json"
$RecentsBeforePath = Join-Path $RunStampDir "recents.before.json"
$RecentsExisted = Test-Path -LiteralPath $RecentsPath -PathType Leaf
$RecentsBeforeHash = $null
if ($RecentsExisted) {
    $RecentsBeforeHash = (Get-FileHash -Algorithm SHA256 -LiteralPath $RecentsPath).Hash
    Copy-Item -LiteralPath $RecentsPath -Destination $RecentsBeforePath -Force
} else {
    $RecentsBeforeHash = "absent"
}

$kernelProcId = $null
$agentProcId = $null
$leaseVerdict = $null
$outcome = "env_failure"
$driverExit = $null
$detail = ""
$RecentsRestoreOk = $false

try {
    Add-Prereq ("mode=real")
    Add-Prereq ("card=527 LESSON-FINALVERSION-1")
    Add-Prereq ("run_root=" + $RunRoot)
    Add-Prereq ("run_stamp_dir=" + $RunStampDir)
    Add-Prereq ("head=" + (& git -C $RepoRoot rev-parse HEAD))
    Add-Prereq ("git_status=" + ((& git -C $RepoRoot status --short) -join " ; "))
    Add-Prereq ("failure_leg=" + $(if ($SkipFailureLeg) { "skipped" } else { "included" }))

    Write-Step "442 lease gate (latest PC-RUNTIME-STACK.md event must grant occupancy to -LeaseOwner naming card $LeaseCard; empty owner fails closed)"
    if ([string]::IsNullOrWhiteSpace($LeaseOwner)) {
        throw "442 lease gate fail-closed: -LeaseOwner is empty — pass the owner registered on the latest PC-RUNTIME-STACK.md event"
    }
    $resourcePath = Join-Path $RepoRoot "coord\resources\PC-RUNTIME-STACK.md"
    if (-not (Test-Path -LiteralPath $resourcePath -PathType Leaf)) { throw ("stack lease ledger missing: " + $resourcePath) }
    $resourceLines = @(Get-Content -LiteralPath $resourcePath -Encoding UTF8)
    $resourceLines | Out-File -LiteralPath (Join-Path $RunStampDir "lease_ledger_snapshot.md") -Encoding utf8
    $leaseVerdict = Get-StackLeaseVerdict -LeaseLines $resourceLines -ExpectedOwner $LeaseOwner -ExpectedCard $LeaseCard
    if (-not $leaseVerdict.Pass) {
        throw ("stack lease rejected by the 442 ledger gate: " + (($leaseVerdict.Reasons) -join " | ") + " [latest event: " + $leaseVerdict.LatestLine + "]")
    }
    Add-Prereq ("lease_owner=" + $LeaseOwner)
    Add-Prereq ("lease_card=" + $LeaseCard)
    Add-Prereq ("lease_latest_event=" + $leaseVerdict.LatestLine)

    Write-Step "Port precheck (stack ownership rule: abort before any start if occupied)"
    foreach ($port in 5555, 5556, $AgentPort) {
        if (Get-TcpListener -Port $port) { throw ("port " + $port + " is already listening; aborting before any start (stack ownership rule)") }
        Add-Prereq ("port_free=" + $port)
    }

    if (-not (Test-Path -LiteralPath $DriverPy -PathType Leaf)) { throw ("driver body missing: " + $DriverPy) }

    Write-Step "Start kernel (prebuilt unchanged binary; hash recorded per AGENTS §9; recents isolated via VIT_DAW_USER_CONFIG_DIR + before-snapshot兜底)"
    if (-not (Test-Path -LiteralPath $KernelExe -PathType Leaf)) { throw ("kernel binary missing: " + $KernelExe) }
    $kernelItem = Get-Item -LiteralPath $KernelExe
    Add-Prereq ("kernel_binary=" + $KernelExe + " size=" + $kernelItem.Length + " mtime=" + $kernelItem.LastWriteTime.ToString("o") + " sha256=" + (Get-FileHash -Algorithm SHA256 -LiteralPath $KernelExe).Hash)
    $priorDraftRoot = [Environment]::GetEnvironmentVariable("VIT_HISTORY_DRAFT_ROOT", "Process")
    $priorDevRoot = [Environment]::GetEnvironmentVariable("VIT_DAW_DEV_ROOT", "Process")
    $priorUserConfig = [Environment]::GetEnvironmentVariable("VIT_DAW_USER_CONFIG_DIR", "Process")
    $env:VIT_HISTORY_DRAFT_ROOT = $AgentDrafts
    $env:VIT_DAW_DEV_ROOT = $RepoRoot
    $env:VIT_DAW_USER_CONFIG_DIR = $UserConfigIsolationDir
    try {
        $kernelProc = Start-Process -FilePath $KernelExe -WorkingDirectory (Split-Path -Parent $KernelExe) -WindowStyle Hidden -PassThru
    }
    finally {
        if ($null -eq $priorDraftRoot) { Remove-Item Env:VIT_HISTORY_DRAFT_ROOT -ErrorAction SilentlyContinue } else { $env:VIT_HISTORY_DRAFT_ROOT = $priorDraftRoot }
        if ($null -eq $priorDevRoot) { Remove-Item Env:VIT_DAW_DEV_ROOT -ErrorAction SilentlyContinue } else { $env:VIT_DAW_DEV_ROOT = $priorDevRoot }
        if ($null -eq $priorUserConfig) { Remove-Item Env:VIT_DAW_USER_CONFIG_DIR -ErrorAction SilentlyContinue } else { $env:VIT_DAW_USER_CONFIG_DIR = $priorUserConfig }
    }
    $kernelProcId = $kernelProc.Id
    Add-Prereq ("kernel_pid=" + $kernelProcId)
    if (-not (Wait-PortListen -Port 5555 -TimeoutSeconds $WaitSeconds)) { throw "kernel ZMQ REQ port 5555 did not listen" }
    Write-Ok ("kernel up, pid=" + $kernelProcId)

    Write-Step ("Start agent (prebuilt binary containing 527; HTTP 127.0.0.1:" + $AgentPort + "; VSP hub registration disabled)")
    if (-not (Test-Path -LiteralPath $AgentExe -PathType Leaf)) { throw ("agent binary missing: " + $AgentExe) }
    $agentItem = Get-Item -LiteralPath $AgentExe
    Add-Prereq ("agent_binary=" + $AgentExe + " size=" + $agentItem.Length + " mtime=" + $agentItem.LastWriteTime.ToString("o") + " sha256=" + (Get-FileHash -Algorithm SHA256 -LiteralPath $AgentExe).Hash)
    # PS 5.1 Start-Process rejects an empty-string element in -ArgumentList
    # (ValidateNotNullOrEmpty fires on the array), so the empty -vsp-hub-url
    # value must ride a single joined command-line string with embedded ""
    # (Windows parsing hands Go's flag package an empty argument value —
    # run1_20261126_110206 device defect, lead hotfix).
    $agentArgs = ('-http 127.0.0.1:{0} -vsp-hub-url "" -file-reply-dir "{1}"' -f $AgentPort, (Join-Path $RunStampDir "file_replies"))
    $agentProc = Start-Process -FilePath $AgentExe -ArgumentList $agentArgs -WorkingDirectory (Split-Path -Parent $AgentExe) -WindowStyle Hidden -PassThru
    $agentProcId = $agentProc.Id
    Add-Prereq ("agent_pid=" + $agentProcId)
    if (-not (Wait-PortListen -Port $AgentPort -TimeoutSeconds $WaitSeconds)) { throw ("agent HTTP port " + $AgentPort + " did not listen") }
    Write-Ok ("agent up, pid=" + $agentProcId)

    if ($KernelDwellSeconds -gt 0) {
        Write-Step ("Kernel warm-up dwell " + $KernelDwellSeconds + "s")
        Start-Sleep -Seconds $KernelDwellSeconds
    }

    # ---- driver (zero-LLM assertion body; gate env is child-scoped) ----
    Write-Step "Run the versions stack-leg driver (zero LLM; VIT_LESSON_VERSION_B_PRESET child-scoped passthrough)"
    $driverArgs = @(
        "-I",
        $DriverPy,
        "--kernel-zmq", "tcp://127.0.0.1:5555",
        "--agent-http", ("http://127.0.0.1:" + $AgentPort),
        "--repo-root", $RepoRoot,
        "--artifacts-dir", $RunStampDir
    )
    if ($SkipFailureLeg) { $driverArgs += "--skip-failure-leg" }
    & python @driverArgs
    $driverExit = $LASTEXITCODE
    Add-Prereq ("driver_exit=" + $driverExit)

    # outcome mapping (AGENTS §8 classes; see header)
    switch ($driverExit) {
        0 { $outcome = "finished" }
        2 { $outcome = "env_failure" }
        4 { $outcome = "defect_present" }
        default { $outcome = "chain_failed" }
    }
}
catch {
    $detail = $_.Exception.Message
    Add-Prereq ("fatal=" + $detail)
    Write-Bad ("fatal: " + $detail)
    if ($outcome -eq "env_failure" -and $detail -notlike "*port*" -and $detail -notlike "*listen*" -and $detail -notlike "*lease*" -and $detail -notlike "*binary*") { $outcome = "chain_failed" }
}
finally {
    Write-Step "Teardown (agent stop + kernel stop + ALL_ZERO port proof + recents force-restore)"
    if ($agentProcId) { Stop-Process -Id $agentProcId -Force -ErrorAction SilentlyContinue; Add-Prereq ("stopped_agent_pid=" + $agentProcId) }
    if ($kernelProcId) { Stop-Process -Id $kernelProcId -Force -ErrorAction SilentlyContinue; Add-Prereq ("stopped_kernel_pid=" + $kernelProcId) }
    Start-Sleep -Seconds 3
    foreach ($port in 5555, 5556, $AgentPort) {
        if (Get-TcpListener -Port $port) { Add-Prereq ("port_still_busy=" + $port) } else { Add-Prereq ("port_released=" + $port) }
    }

    # Recents force-restore + hash-identity proof (RECENTS-HYGIENE-1 b 案):
    # restore failure = environment interruption, the run must not end exit 0.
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
                    $RecentsRestoreOk = $true
                    Add-Prereq ("recents_restore=ok_hash_proven")
                }
            }
        } else {
            if (Test-Path -LiteralPath $RecentsPath -PathType Leaf) {
                Remove-Item -LiteralPath $RecentsPath -Force -ErrorAction SilentlyContinue
                if (Test-Path -LiteralPath $RecentsPath -PathType Leaf) {
                    $RecentsRestoreOk = $false
                    Add-Prereq ("recents_restore=failed_absent_state_not_restorable")
                } else {
                    $RecentsRestoreOk = $true
                    Add-Prereq ("recents_restore=ok_absent_state_restored")
                }
            } else {
                $RecentsRestoreOk = $true
                Add-Prereq ("recents_restore=ok_stayed_absent")
            }
        }
    } catch {
        $RecentsRestoreOk = $false
        Add-Prereq ("recents_restore=error " + $_.Exception.Message)
    }
    if (-not $RecentsRestoreOk -and ($outcome -eq "finished" -or $outcome -eq "defect_present" -or $outcome -eq "chain_failed")) {
        $outcome = "env_failure"
        if ($detail -eq "") { $detail = "recents force-restore failed (berth snapshot discipline)" }
    }

    Add-Prereq ("finished=" + (Get-Date -Format "o"))
    $prereq | Out-File -FilePath $PrereqPath -Encoding utf8

    $report = [ordered]@{
        schema_version     = "run_lesson_finalversion_stackleg.v1"
        card               = "LESSON-FINALVERSION-1"
        run_root           = $RunRoot
        run_stamp_dir      = $RunStampDir
        berth              = "kernel+agent-no-godot"
        lease_owner        = $LeaseOwner
        lease_card         = $LeaseCard
        lease_latest_event = $(if ($null -ne $leaseVerdict) { $leaseVerdict.LatestLine } else { $null })
        agent_port         = $AgentPort
        outcome            = $outcome
        driver_exit        = $driverExit
        recents_restore_ok = $RecentsRestoreOk
        detail             = $detail
        prereq             = @($prereq)
    }
    $report | ConvertTo-Json -Depth 6 | Set-Content -LiteralPath (Join-Path $RunStampDir "stack_report.json") -Encoding UTF8
}

Write-Host ""
Write-Host ("LESSON_FINALVERSION_VERDICT " + $outcome + " driver_exit=" + $driverExit + " recents_restore_ok=" + $RecentsRestoreOk)
switch ($outcome) {
    "finished" { exit 0 }
    "env_failure" { exit 2 }
    default { exit 1 }
}
