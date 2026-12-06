[CmdletBinding()]
param(
    # 613-B KERNEL-PLUGIN-STATE-1 smoke runner (kernel-only berth).
    # Builds VitApp (unless -SkipBuild), starts the kernel ONLY (no agent, no
    # Godot/VitShell), runs scripts/plugin_state_smoke.py against the kernel ZMQ
    # REQ face, then always tears down with the berth hygiene: 442 lease gate
    # (latest PC-RUNTIME-STACK.md event must grant occupancy to -LeaseOwner
    # naming -LeaseCard), port precheck, recents + workspace snapshot /
    # force-restore / sha256 proof. Same pattern as ref.run_kernel_probe.ps1 /
    # scripts/run_lesson_e2_stackwindow.ps1.
    [string]$RepoRoot = "",
    [string]$RunRoot = "",
    [Parameter(Mandatory = $false)][string]$PluginPath = "",
    [Parameter(Mandatory = $false)][string]$SoundFontPath = "",
    [Parameter(Mandatory = $false)][string]$LeaseOwner = "",
    [Parameter(Mandatory = $false)][string]$LeaseCard = "",
    [string]$KernelExe = "",
    [string]$DriverPy = "",
    [string]$Url = "tcp://127.0.0.1:5555",
    [int]$KernelStartTimeoutSeconds = 90,
    [int]$BuildJobs = 4,
    [switch]$SkipBuild,
    [switch]$DryRun
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

function Resolve-RepoRoot {
    param([string]$Explicit)
    if (-not [string]::IsNullOrWhiteSpace($Explicit)) { return (Resolve-Path -LiteralPath $Explicit).Path }
    # script lives at <repo>\scripts\run_plugin_state_smoke.ps1 -> repo root is one level up
    return (Split-Path -Parent $PSScriptRoot)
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

# STACKLEASE-OWNER-PARAM-1 (442) gate core (verbatim copy from ref.run_kernel_probe.ps1
# / run_lesson_e2_stackwindow.ps1).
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

# usage validation (before ANY side effect; exit 3 on violation)
$script:UsageError = ""
if ([string]::IsNullOrWhiteSpace($PluginPath)) { $script:UsageError = "-PluginPath is required (path to the instrument .vst3)" }
elseif (-not (Test-Path -LiteralPath $PluginPath)) { $script:UsageError = "-PluginPath not found: $PluginPath" }
if ([string]::IsNullOrWhiteSpace($SoundFontPath)) { $script:UsageError = "-SoundFontPath is required (path to the .sf2)" }
elseif (-not (Test-Path -LiteralPath $SoundFontPath)) { $script:UsageError = "-SoundFontPath not found: $SoundFontPath" }
if ([string]::IsNullOrWhiteSpace($LeaseOwner)) { $script:UsageError = "-LeaseOwner is required (442 fail-closed lease gate)" }
if ([string]::IsNullOrWhiteSpace($LeaseCard)) { $script:UsageError = "-LeaseCard is required (442 fail-closed lease gate)" }
if ($script:UsageError -ne "") {
    Write-Bad ("usage: " + $script:UsageError)
    Write-Bad "usage: .\run_plugin_state_smoke.ps1 -PluginPath <juicysfplugin.vst3> -SoundFontPath <GeneralUser-GS.sf2> -LeaseOwner <ledger owner> -LeaseCard 613-B-KERNEL-PLUGIN-STATE-1 [-SkipBuild] [-DryRun]"
    exit 3
}

$RepoRoot = Resolve-RepoRoot -Explicit $RepoRoot
if ([string]::IsNullOrWhiteSpace($DriverPy)) { $DriverPy = Join-Path $RepoRoot "scripts\plugin_state_smoke.py" }
if ([string]::IsNullOrWhiteSpace($KernelExe)) { $KernelExe = Join-Path $RepoRoot "VitApp\build\VitApp_artefacts\Release\VitApp.exe" }
if ([string]::IsNullOrWhiteSpace($RunRoot)) { $RunRoot = Join-Path $RepoRoot "coord\runs\613-B-KERNEL-PLUGIN-STATE-1\runs" }

if ($DryRun) {
    Write-Step "DryRun plan (stack NOT started; nothing below will execute)"
    Write-Host ("repo_root            = " + $RepoRoot)
    Write-Host ("driver               = " + $DriverPy + " exists=" + (Test-Path -LiteralPath $DriverPy -PathType Leaf))
    Write-Host ("kernel               = " + $KernelExe + " exists=" + (Test-Path -LiteralPath $KernelExe -PathType Leaf))
    Write-Host ("plugin               = " + $PluginPath)
    Write-Host ("soundfont            = " + $SoundFontPath)
    Write-Host ("run_root             = " + $RunRoot)
    Write-Host "berth_form           = kernel only (no agent, no Godot, no VitShell); kernel ZMQ REQ 5555"
    Write-Host ("lease_gate           = 442 fail-closed: -LeaseOwner must match the latest PC-RUNTIME-STACK.md event, -LeaseCard=" + $LeaseCard)
    Write-Host ("build                = cmake --build <repo>\VitApp\build --config Release --target VitApp" + $(if ($SkipBuild) { " SKIPPED (-SkipBuild)" } else { "" }))
    Write-Host "hygiene              = recents + Workspace Settings/default_project snapshot before start; teardown force-restore + sha256 proof"
    Write-Ok "DryRun OK (parameter surface valid; exit 0)"
    exit 0
}

New-Item -ItemType Directory -Force -Path $RunRoot | Out-Null
$RunRoot = (Resolve-Path -LiteralPath $RunRoot).Path
$Stamp = Get-Date -Format "yyyyMMdd_HHmmss"
$RunStampDir = Join-Path $RunRoot ("run_" + $Stamp)
New-Item -ItemType Directory -Force -Path $RunStampDir | Out-Null
$DriverRunDir = Join-Path $RunStampDir "driver"
New-Item -ItemType Directory -Force -Path $DriverRunDir | Out-Null
$UserConfigIsolationDir = Join-Path $RunStampDir "user_config"
New-Item -ItemType Directory -Force -Path $UserConfigIsolationDir | Out-Null
$PrereqPath = Join-Path $RunStampDir "prereq.txt"
$prereq = New-Object System.Collections.Generic.List[string]
function Add-Prereq { param([string]$Line) $script:prereq.Add($Line); Write-Host $Line }

# Recents snapshot (RECENTS-HYGIENE-1) BEFORE anything starts.
if ([string]::IsNullOrWhiteSpace($env:APPDATA)) { throw "APPDATA unavailable; cannot baseline the user recents file" }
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

# Workspace config snapshot (AGENTS section 10).
$WorkspaceWatch = @(
    (Join-Path $RepoRoot "VitApp\Workspace\Settings\Settings.xml"),
    (Join-Path $RepoRoot "VitApp\Workspace\default_project.xml")
)
$WorkspaceSnapshots = @{}
foreach ($path in $WorkspaceWatch) {
    if (Test-Path -LiteralPath $path -PathType Leaf) {
        $snap = Join-Path $RunStampDir ("workspace_before_" + (Split-Path $path -Leaf))
        Copy-Item -LiteralPath $path -Destination $snap -Force
        $WorkspaceSnapshots[$path] = [pscustomobject]@{ Snapshot = $snap; Hash = (Get-FileHash -Algorithm SHA256 -LiteralPath $path).Hash }
    } else {
        $WorkspaceSnapshots[$path] = $null
    }
}
$WorkspaceRestoreOk = $true

$kernelProcId = $null
$leaseVerdict = $null
$outcome = "env_failure"   # pass | assertion_failed | env_failure
$driverExit = $null
$detail = ""
$RecentsRestoreOk = $false
$priorDraftRoot = $null; $priorDevRoot = $null; $priorUserConfig = $null

try {
    Add-Prereq ("mode=real")
    Add-Prereq ("card=613-B-KERNEL-PLUGIN-STATE-1")
    Add-Prereq ("run_root=" + $RunRoot)
    Add-Prereq ("run_stamp_dir=" + $RunStampDir)
    Add-Prereq ("head=" + (& git -C $RepoRoot rev-parse HEAD))
    Add-Prereq ("git_status=" + ((& git -C $RepoRoot status --short) -join " ; "))
    Add-Prereq ("plugin=" + $PluginPath + " sha256=" + (Get-FileHash -Algorithm SHA256 -LiteralPath $PluginPath).Hash)
    Add-Prereq ("soundfont=" + $SoundFontPath + " sha256=" + (Get-FileHash -Algorithm SHA256 -LiteralPath $SoundFontPath).Hash)

    Write-Step "442 lease gate"
    $resourcePath = Join-Path $RepoRoot "coord\resources\PC-RUNTIME-STACK.md"
    if (-not (Test-Path -LiteralPath $resourcePath -PathType Leaf)) { throw ("stack lease ledger missing: " + $resourcePath) }
    $resourceLines = @(Get-Content -LiteralPath $resourcePath -Encoding UTF8)
    $leaseVerdict = Get-StackLeaseVerdict -LeaseLines $resourceLines -ExpectedOwner $LeaseOwner -ExpectedCard $LeaseCard
    if (-not $leaseVerdict.Pass) {
        throw ("stack lease rejected by the 442 ledger gate: " + (($leaseVerdict.Reasons) -join " | ") + " [latest event: " + $leaseVerdict.LatestLine + "]")
    }
    Add-Prereq ("lease_owner=" + $LeaseOwner)
    Add-Prereq ("lease_card=" + $LeaseCard)
    Add-Prereq ("lease_latest_event=" + $leaseVerdict.LatestLine)

    Write-Step "Port + process precheck (abort before any start if occupied)"
    foreach ($port in 5555, 5556, 7878) {
        if (Get-TcpListener -Port $port) { throw ("port " + $port + " is already listening; aborting before any start (stack ownership rule)") }
        Add-Prereq ("port_free=" + $port)
    }
    $stray = @(Get-Process -Name VitApp, VitAgent -ErrorAction SilentlyContinue)
    if ($stray.Count -gt 0) { throw ("stray stack process already running: " + (($stray | ForEach-Object { $_.ProcessName + ":" + $_.Id }) -join ", ")) }
    Add-Prereq "stack_processes=0"

    Write-Step "Build kernel (exit 0 gate)"
    if ($SkipBuild) {
        if (-not (Test-Path -LiteralPath $KernelExe -PathType Leaf)) { throw ("kernel binary missing: " + $KernelExe) }
        $kernelItem = Get-Item -LiteralPath $KernelExe
        Add-Prereq ("skip_build=1 kernel_binary=" + $KernelExe + " size=" + $kernelItem.Length + " mtime=" + $kernelItem.LastWriteTime.ToString("o") + " sha256=" + (Get-FileHash -Algorithm SHA256 -LiteralPath $KernelExe).Hash + " (AGENTS section 9: verify it contains the 613-B changes)")
    } else {
        & cmake --build (Join-Path $RepoRoot "VitApp\build") --config Release --target VitApp --parallel $BuildJobs
        if ($LASTEXITCODE -ne 0) { throw ("kernel build failed, exit " + $LASTEXITCODE) }
        Add-Prereq ("build_exit=0 kernel_binary=" + $KernelExe + " size=" + (Get-Item -LiteralPath $KernelExe).Length + " mtime=" + (Get-Item -LiteralPath $KernelExe).LastWriteTime.ToString("o") + " sha256=" + (Get-FileHash -Algorithm SHA256 -LiteralPath $KernelExe).Hash)
    }

    Write-Step "Start kernel (prebuilt binary; hash recorded per AGENTS section 9)"
    if (-not (Test-Path -LiteralPath $KernelExe -PathType Leaf)) { throw ("kernel binary missing: " + $KernelExe) }
    $priorDraftRoot = [Environment]::GetEnvironmentVariable("VIT_HISTORY_DRAFT_ROOT", "Process")
    $priorDevRoot = [Environment]::GetEnvironmentVariable("VIT_DAW_DEV_ROOT", "Process")
    $priorUserConfig = [Environment]::GetEnvironmentVariable("VIT_DAW_USER_CONFIG_DIR", "Process")
    $env:VIT_HISTORY_DRAFT_ROOT = Join-Path $RunStampDir "agent_drafts"
    $env:VIT_DAW_DEV_ROOT = $RepoRoot
    $env:VIT_DAW_USER_CONFIG_DIR = $UserConfigIsolationDir
    $kernelProc = Start-Process -FilePath $KernelExe -WorkingDirectory (Split-Path -Parent $KernelExe) -WindowStyle Hidden -PassThru
    $kernelProcId = $kernelProc.Id
    Add-Prereq ("kernel_pid=" + $kernelProcId)
    if (-not (Wait-PortListen -Port 5555 -TimeoutSeconds $KernelStartTimeoutSeconds)) { throw "kernel did not open ZMQ port 5555 before timeout" }
    Add-Prereq "kernel_port=5555_listening"

    Write-Step "Run driver"
    $env:PYTHONIOENCODING = "utf-8"
    & python $DriverPy --url $Url --run-dir $DriverRunDir --plugin $PluginPath --sf2 $SoundFontPath
    $driverExit = $LASTEXITCODE
    Add-Prereq ("driver_exit=" + $driverExit)
    switch ($driverExit) {
        0 { $outcome = "pass" }
        1 { $outcome = "assertion_failed" }
        default { $outcome = "env_failure" }
    }
}
catch {
    $detail = $_.Exception.Message
    Add-Prereq ("fatal=" + $detail)
    Write-Bad ("fatal: " + $detail)
    $outcome = "env_failure"
}
finally {
    Write-Step "Teardown (kernel stop + port proof + recents/workspace force-restore)"
    if ($kernelProcId) { Stop-Process -Id $kernelProcId -Force -ErrorAction SilentlyContinue; Add-Prereq ("stopped_kernel_pid=" + $kernelProcId) }
    if ($null -eq $priorDraftRoot) { Remove-Item Env:VIT_HISTORY_DRAFT_ROOT -ErrorAction SilentlyContinue } else { $env:VIT_HISTORY_DRAFT_ROOT = $priorDraftRoot }
    if ($null -eq $priorDevRoot) { Remove-Item Env:VIT_DAW_DEV_ROOT -ErrorAction SilentlyContinue } else { $env:VIT_DAW_DEV_ROOT = $priorDevRoot }
    if ($null -eq $priorUserConfig) { Remove-Item Env:VIT_DAW_USER_CONFIG_DIR -ErrorAction SilentlyContinue } else { $env:VIT_DAW_USER_CONFIG_DIR = $priorUserConfig }
    Start-Sleep -Seconds 3
    foreach ($port in 5555, 5556) {
        if (Get-TcpListener -Port $port) { Add-Prereq ("port_still_busy=" + $port) } else { Add-Prereq ("port_released=" + $port) }
    }
    $left = @(Get-Process -Name VitApp -ErrorAction SilentlyContinue)
    Add-Prereq ("kernel_processes_after=" + $left.Count)

    try {
        foreach ($path in $WorkspaceWatch) {
            $entry = $WorkspaceSnapshots[$path]
            if ($null -eq $entry) {
                if (Test-Path -LiteralPath $path -PathType Leaf) { $WorkspaceRestoreOk = $false; Add-Prereq ("workspace_restore=failed_absent_before_present_after " + (Split-Path $path -Leaf)) }
                else { Add-Prereq ("workspace_restore=ok_stayed_absent " + (Split-Path $path -Leaf)) }
                continue
            }
            Copy-Item -LiteralPath $entry.Snapshot -Destination $path -Force
            $workspaceNowHash = (Get-FileHash -Algorithm SHA256 -LiteralPath $path).Hash
            if ($workspaceNowHash -ne $entry.Hash) { $WorkspaceRestoreOk = $false; Add-Prereq ("workspace_restore=failed_hash_mismatch " + (Split-Path $path -Leaf) + " after=" + $workspaceNowHash) }
            else { Add-Prereq ("workspace_restore=ok_hash_proven " + (Split-Path $path -Leaf)) }
        }
    } catch {
        $WorkspaceRestoreOk = $false
        Add-Prereq ("workspace_restore=error " + $_.Exception.Message)
    }
    try {
        if ($RecentsExisted) {
            if (-not (Test-Path -LiteralPath $RecentsBeforePath -PathType Leaf)) {
                $RecentsRestoreOk = $false
                Add-Prereq "recents_restore=failed_before_snapshot_missing"
            } else {
                Copy-Item -LiteralPath $RecentsBeforePath -Destination $RecentsPath -Force
                $recentsAfterHash = (Get-FileHash -Algorithm SHA256 -LiteralPath $RecentsPath).Hash
                if ($recentsAfterHash -ne $RecentsBeforeHash) { $RecentsRestoreOk = $false; Add-Prereq ("recents_restore=failed_hash_mismatch after=" + $recentsAfterHash) }
                else { $RecentsRestoreOk = $true; Add-Prereq "recents_restore=ok_hash_proven" }
            }
        } else {
            if (Test-Path -LiteralPath $RecentsPath -PathType Leaf) {
                Remove-Item -LiteralPath $RecentsPath -Force -ErrorAction SilentlyContinue
                if (Test-Path -LiteralPath $RecentsPath -PathType Leaf) { $RecentsRestoreOk = $false; Add-Prereq "recents_restore=failed_absent_state_not_restorable" }
                else { $RecentsRestoreOk = $true; Add-Prereq "recents_restore=ok_absent_state_restored" }
            } else {
                $RecentsRestoreOk = $true
                Add-Prereq "recents_restore=ok_stayed_absent"
            }
        }
    } catch {
        $RecentsRestoreOk = $false
        Add-Prereq ("recents_restore=error " + $_.Exception.Message)
    }
    if (-not $RecentsRestoreOk -or -not $WorkspaceRestoreOk) {
        $outcome = "env_failure"
        if ($detail -eq "") { $detail = "recents/workspace force-restore failed (berth snapshot discipline)" }
    }

    Add-Prereq ("finished=" + (Get-Date -Format "o"))
    $prereq | Out-File -FilePath $PrereqPath -Encoding utf8
    $report = [ordered]@{
        schema_version       = "run_plugin_state_smoke.v1"
        card                 = "613-B-KERNEL-PLUGIN-STATE-1"
        berth                = "kernel-only"
        run_root             = $RunRoot
        run_stamp_dir        = $RunStampDir
        driver_run_dir       = $DriverRunDir
        plugin               = $PluginPath
        soundfont            = $SoundFontPath
        lease_owner          = $LeaseOwner
        lease_card           = $LeaseCard
        lease_latest_event   = $(if ($null -ne $leaseVerdict) { $leaseVerdict.LatestLine } else { $null })
        skip_build           = [bool]$SkipBuild
        outcome              = $outcome
        driver_exit          = $driverExit
        recents_restore_ok   = $RecentsRestoreOk
        workspace_restore_ok = $WorkspaceRestoreOk
        detail               = $detail
        prereq               = @($prereq)
    }
    $report | ConvertTo-Json -Depth 6 | Set-Content -LiteralPath (Join-Path $RunStampDir "stack_report.json") -Encoding UTF8
}

$exitCode = 2
switch ($outcome) {
    "pass" { $exitCode = 0 }
    "assertion_failed" { $exitCode = 1 }
    "env_failure" { $exitCode = 2 }
}
Write-Host ""
Write-Host ("PLUGIN_STATE_SMOKE_VERDICT " + $outcome + " exit=" + $exitCode + " recents_restore_ok=" + $RecentsRestoreOk + " workspace_restore_ok=" + $WorkspaceRestoreOk)
exit $exitCode
