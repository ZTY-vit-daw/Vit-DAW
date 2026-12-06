<#
LESSON-RENDER-MATERIALS-1 (513) real-stack lifecycle owner: listening render
of the 19 checked lesson materials. Zero-LLM; the assertion body lives in
scripts/lesson_render_materials.py (this script never asserts — it owns the
stack lifecycle). SIBLING of run_stackleg_preset_tempo_smoke.ps1 (472) /
run_presetlib473_keys_apply_render_smoke.ps1 (473); pattern functions are
copied, the 472/473 devices are NOT modified (copy over premature abstraction,
454 precedent).

Berth form: KERNEL ONLY (no agent, no Godot). Rationale: the whole pipeline
(new_project/save_as/set_time_signature_table/set_tempo/add_track/
import_midi_to_track/get_project_state/get_midi_clip_notes/instantiate_plugin/
set_plugin_param/start_render) is the kernel ZMQ face; the same kernel-only
boot form is the 384 legD start_kernel_bootA.ps1 precedent. No leg consumes
an agent HTTP or Godot face.

Card contract (device leg zero-stack; the render leg runs this script in a
registered PC-RUNTIME-STACK window):
  per material: new_project -> save_as (run projects/ dir) ->
  set_time_signature_table + set_tempo (material's own SMF reading,
  pre-audited against the 482/488 manifests + catalog) -> add_track ->
  import_midi_to_track -> music_context + import-fidelity + 弱起 audits ->
  Surge XT + 384 soft-keys state (neutral melody timbre) -> start_render ->
  LISTENING/<id>.wav + RMS verdict. Products in
  coord/runs/LESSON-RENDER-MATERIALS-1/: LISTENING/, LISTENING-SHEET.md
  (留白列「可用／要改／备注」), HASH-MANIFEST.json (MIDI+wav sha256).

Stack protocol BEFORE invoking (PC-RUNTIME-STACK.md six-step): clean-check ->
register occupancy (owner + card 513) -> push + re-read + <=60s re-check ->
run this script -> TEARDOWN ALL_ZERO proof + release.

442 lease gate (STACKLEASE-OWNER-PARAM-1; verbatim 472 copy): REAL mode
requires -LeaseOwner matching the latest local PC-RUNTIME-STACK.md event
naming card 513 (-LeaseCard default 513); empty owner fails closed with the
ledger's latest event in the diagnostic. -SelfCheckOnly runs the driver's
read-only material audit (no stack, no lease, no writes) and skips the gate.

Recents discipline (AGENTS §10, RECENTS-HYGIENE-1 裁定 b 案; verbatim 472):
BEFORE kernel start %APPDATA%\Vit-DAW\global_project_config.json is
snapshotted (recents.before.json + sha256 in the run stamp dir) -> teardown
FORCE-restores it and proves hash identity; restore failure = environment
interruption, run exits non-zero, never silent. 351 structural isolation
(VIT_DAW_USER_CONFIG_DIR into the run dir) is the primary guard, the
snapshot is the old-kernel兜底.

Probabilistic-run protocol (AGENTS §8, declared before execution):
  runs       : 1 full attempt (budget 2 attempts total). One rebuild
               re-attempt ONLY for a classified environment interruption
               (port busy / kernel start failure), never a blind rerun of a
               defect outcome.
  LLM budget : ZERO — kernel ZMQ only; no chat goal is ever created.
  success    : exit 0 — driver exit 0 (all 19 rendered NON-SILENT, audits
               green) and recents restore proven.
  fail classes:
    environment_interrupt  ports busy, kernel start failure, ZMQ transport,
                           project-lifecycle rejection, recents restore
                           failure (driver exit 2, ps1 exit 2)
    material_defect        SMF/meter/tempo/pickup/note-count inconsistent
                           with the reading for an item -> that item 待修 in
                           the sheet, SKIPPED, the rest still render (card
                           stop condition; driver exit 4, ps1 exit 1)
    render_pipeline_defect mount/param/import-fidelity/context/render/
                           silent-wav defect for an item with the stack
                           healthy -> item skipped, matrix continues; same
                           class twice at the same phase -> driver stop-loss
                           aborts remaining materials (两败止损; driver exit
                           4, ps1 exit 1)
  stop-loss  : same-shape failure twice across runs at the same
               deterministic breakpoint -> stop, keep artifacts, escalate.
               No assertion weakening; no rerun-to-pass.

Usage:
  # Device self-test (no stack, no side effects; exit 0 expected):
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\run_lesson_render_materials.ps1 -DryRun
  # Read-only material audit (no stack; exit 0 = material chain consistent):
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\run_lesson_render_materials.ps1 -SelfCheckOnly
  # Lead render leg (registered window; kernel from -KernelExe):
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\run_lesson_render_materials.ps1 `
      -LeaseOwner "<owner on the latest PC-RUNTIME-STACK.md event>" `
      [-KernelExe D:\Vit_DAW\VitApp\build\VitApp_artefacts\Release\VitApp.exe] `
      [-SkipBuild is implicit — no agent is built or started] `
      [-Materials "id1,id2"] (debug subset; default all 19)

Exit codes: 0 finished; 1 defect (material items pending fix and/or pipeline
defect / stop-loss — read lesson_render_report.json); 2 environment; 3 usage.
#>

[CmdletBinding()]
param(
    [string]$RepoRoot = "",
    [string]$RunRoot = "",
    # device self-test: parameter validation + plan print, exit 0, ZERO side
    # effects (no dirs, no processes, no ZMQ, no lease read)
    [switch]$DryRun,
    # read-only material audit via the driver (--self-check); no stack, no
    # lease gate, no writes anywhere
    [switch]$SelfCheckOnly,
    # 442 lease surface: empty -LeaseOwner fails closed in REAL stack mode
    [string]$LeaseOwner = "",
    [string]$LeaseCard = "513",
    [string]$ForensicsOwner = "",
    [string]$KernelExe = "",
    [int]$WaitSeconds = 60,
    [int]$KernelDwellSeconds = 5,
    # optional comma-separated material id subset (debug knob, passed through)
    [string]$Materials = ""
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

# STACKLEASE-OWNER-PARAM-1 (442): tolerant pure gate core for the stack-lease
# ledger line in coord/resources/PC-RUNTIME-STACK.md (copied verbatim from
# run_stackleg_preset_tempo_smoke.ps1; never weakens the gate: every rejection
# lists machine-checkable reasons plus the offending latest event line).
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
if ($DryRun -and $SelfCheckOnly) {
    $script:UsageError = "-DryRun and -SelfCheckOnly are mutually exclusive (DryRun prints the plan only; SelfCheckOnly runs the read-only material audit)"
}
if ($script:UsageError -ne "") {
    Write-Bad ("usage: " + $script:UsageError)
    exit 3
}

$RepoRoot = Resolve-RepoRoot -Explicit $RepoRoot
$DriverPy = Join-Path $RepoRoot "scripts\lesson_render_materials.py"
$CardDir = Join-Path $RepoRoot "coord\runs\LESSON-RENDER-MATERIALS-1"

# ----------------------------------------------------------------------------
# DryRun: parameter validation + plan print, ZERO side effects
if ($DryRun) {
    Write-Step "DryRun plan (stack NOT started; nothing below will execute)"
    Write-Host ("repo_root            = " + $RepoRoot)
    Write-Host ("driver_body          = " + $DriverPy + " exists=" + (Test-Path -LiteralPath $DriverPy -PathType Leaf))
    Write-Host ("card_dir             = " + $CardDir + " exists=" + (Test-Path -LiteralPath $CardDir -PathType Container))
    Write-Host ("materials            = " + $(if ([string]::IsNullOrWhiteSpace($Materials)) { "all 19 (482 five + 488 fourteen)" } else { $Materials }))
    Write-Host ("kernel_exe           = " + $(if ([string]::IsNullOrWhiteSpace($KernelExe)) { "D:\Vit_DAW\VitApp\build\VitApp_artefacts\Release\VitApp.exe (default)" } else { $KernelExe }))
    Write-Host ("berth_form           = kernel ONLY (no agent, no Godot; whole pipeline is the kernel ZMQ face; 384 legD boot precedent)")
    Write-Host ("lease_gate           = 442 fail-closed: -LeaseOwner must match the latest PC-RUNTIME-STACK.md event, -LeaseCard=" + $LeaseCard + " (SelfCheckOnly skips)")
    Write-Host ("ports_plan           = 5555 (kernel ZMQ REQ) / 5556 (kernel ZMQ SUB) free")
    Write-Host ("recents_plan         = snapshot before kernel start; teardown force-restore + sha256 proof; VIT_DAW_USER_CONFIG_DIR 351 isolation")
    Write-Host ("llm_budget           = 0 (kernel ZMQ only; no chat goal, no /agent/invoke)")
    Write-Host ""
    Write-Host "driver invocation plan:"
    Write-Host ("  python " + $DriverPy + " --kernel-zmq tcp://127.0.0.1:5555 --repo-root " + $RepoRoot + " --artifacts-dir <RunRoot>\run_<stamp> --card-dir " + $CardDir)
    Write-Host ""
    Write-Ok "DryRun OK (parameter surface valid; exit 0)"
    exit 0
}

# ----------------------------------------------------------------------------
# SelfCheckOnly: read-only material audit (no stack, no lease, no writes)
if ($SelfCheckOnly) {
    if (-not (Test-Path -LiteralPath $DriverPy -PathType Leaf)) {
        Write-Bad ("driver body missing: " + $DriverPy)
        exit 2
    }
    Write-Step "Material-chain audit (driver --self-check; SMF vs 482/488 manifests vs catalog; no kernel)"
    & python -I $DriverPy --repo-root $RepoRoot --self-check
    $code = $LASTEXITCODE
    if ($code -eq 0) { Write-Ok "self-check OK (19/19 materials consistent)" }
    else { Write-Bad ("self-check found defective materials (exit " + $code + "); see the table above") }
    exit $code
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
$leaseVerdict = $null
$outcome = "env_failure"
$driverExit = $null
$detail = ""
$RecentsRestoreOk = $false

try {
    Add-Prereq ("mode=real")
    Add-Prereq ("card=513 LESSON-RENDER-MATERIALS-1")
    Add-Prereq ("run_root=" + $RunRoot)
    Add-Prereq ("run_stamp_dir=" + $RunStampDir)
    Add-Prereq ("head=" + (& git -C $RepoRoot rev-parse HEAD))
    Add-Prereq ("git_status=" + ((& git -C $RepoRoot status --short) -join " ; "))
    Add-Prereq ("materials=" + $(if ([string]::IsNullOrWhiteSpace($Materials)) { "all19" } else { $Materials }))
    Add-Prereq ("recents_before_sha256=" + $RecentsBeforeHash)
    Add-Prereq ("forensics_owner=" + $(if ([string]::IsNullOrWhiteSpace($ForensicsOwner)) { "unset" } else { $ForensicsOwner }))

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
    foreach ($port in 5555, 5556) {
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

    if ($KernelDwellSeconds -gt 0) {
        Write-Step ("Kernel warm-up dwell " + $KernelDwellSeconds + "s")
        Start-Sleep -Seconds $KernelDwellSeconds
    }

    # ---- driver (zero-LLM assertion body; gate env is child-scoped) ----
    Write-Step "Run the render driver (19 materials; zero LLM; VIT_LESSON_RENDER_CONFIRM=1 child-scoped)"
    $driverArgs = @(
        "-I",
        $DriverPy,
        "--kernel-zmq", "tcp://127.0.0.1:5555",
        "--repo-root", $RepoRoot,
        "--artifacts-dir", $RunStampDir,
        "--card-dir", $CardDir
    )
    if (-not [string]::IsNullOrWhiteSpace($Materials)) { $driverArgs += @("--materials", $Materials) }
    $priorConfirm = [Environment]::GetEnvironmentVariable("VIT_LESSON_RENDER_CONFIRM", "Process")
    $env:VIT_LESSON_RENDER_CONFIRM = "1"
    try {
        & python @driverArgs
        $driverExit = $LASTEXITCODE
    }
    finally {
        if ($null -eq $priorConfirm) { Remove-Item Env:VIT_LESSON_RENDER_CONFIRM -ErrorAction SilentlyContinue } else { $env:VIT_LESSON_RENDER_CONFIRM = $priorConfirm }
    }
    Add-Prereq ("driver_exit=" + $driverExit)

    # outcome mapping (AGENTS §8 classes; see header)
    switch ($driverExit) {
        0 { $outcome = "finished" }
        4 { $outcome = "defect_present" }
        2 { $outcome = "env_failure" }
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
    Write-Step "Teardown (kernel stop + ALL_ZERO port proof + recents force-restore)"
    if ($kernelProcId) { Stop-Process -Id $kernelProcId -Force -ErrorAction SilentlyContinue; Add-Prereq ("stopped_kernel_pid=" + $kernelProcId) }
    Start-Sleep -Seconds 3
    foreach ($port in 5555, 5556) {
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
        schema_version     = "run_lesson_render_materials.v1"
        card               = "LESSON-RENDER-MATERIALS-1"
        run_root           = $RunRoot
        run_stamp_dir      = $RunStampDir
        materials          = $(if ([string]::IsNullOrWhiteSpace($Materials)) { "all19" } else { $Materials })
        lease_owner        = $LeaseOwner
        lease_card         = $LeaseCard
        forensics_owner    = $ForensicsOwner
        lease_latest_event = $(if ($null -ne $leaseVerdict) { $leaseVerdict.LatestLine } else { $null })
        outcome            = $outcome
        driver_exit        = $driverExit
        recents_restore_ok = $RecentsRestoreOk
        detail             = $detail
        prereq             = @($prereq)
    }
    $report | ConvertTo-Json -Depth 6 | Set-Content -LiteralPath (Join-Path $RunStampDir "stack_report.json") -Encoding UTF8
}

Write-Host ""
Write-Host ("LESSON_RENDER_MATERIALS_VERDICT " + $outcome + " driver_exit=" + $driverExit + " recents_restore_ok=" + $RecentsRestoreOk)
switch ($outcome) {
    "finished" { exit 0 }
    "env_failure" { exit 2 }
    default { exit 1 }
}
