<#
STACKLEG-PRESET-TEMPO-1 real-stack driver (card 472; free lane device — the
lead runs it inside a registered PC-RUNTIME-STACK window). Two zero-LLM legs
over the REAL stack; the assertion body lives in
scripts/stackleg_preset_tempo_smoke.py (this script is the lifecycle owner).

  Leg A (470 preset channel matrix, kernel ZMQ): for FabFilter Twin 3 / One +
  Waves four live synths (CODEX / Element / Flow Motion / OVox) —
  plugin_list_programs per instance (honest unit_info_status /
  wrapper_program_count / programs dump), keyboard-class program pick ->
  plugin_set_program, offline render -> SILENT/NON-SILENT. no list /
  no_interface = valid observation, never a failure (three honest states).

  Leg B (457 set_tempo application, agent HTTP): /agent/invoke set_tempo
  (args={bpm}, confirmed=true, source=ask_vit_webui_beatpad) -> echo readback
  within 0.01 BPM (beatPadApi semantics) -> independent readback via
  get_project_state music_context.tempo_bpm and/or /agent/ui/state bpm/tempo
  key family (PASS if either route confirms); authority/governance behavior
  recorded verbatim (RiskUndoable — free confirmation expected).

This script is a SIBLING of run_yue_transfer_smoke.ps1 (454 device pattern);
that script is NOT modified and NOT replaced — pattern functions are copied
here (copy over premature abstraction). Sibling choice over a dev_agent_smoke
parameter is deliberate: dev_agent_smoke.ps1 is the 10.9k-line full-journey
driver; the 454 precedent established the sibling + python-body shape for
single-question real-stack legs (AGENTS §5: "按同一模式新增脚本" — the same
ps1/py two-file mechanism is reused, not a new test framework).

Stack protocol BEFORE invoking this script (PC-RUNTIME-STACK.md six-step,
STACKGATE_DG1_DG3_V1.md §1.5): clean-check -> register occupancy -> fetch
re-read + <=60s re-check -> start the stack (this script) -> test -> TEARDOWN
ALL_ZERO proof + release (this script's teardown is the safety net).

442 lease parameter surface (STACKLEASE-OWNER-PARAM-1, mirrors
run_yue_transfer_smoke.ps1): in REAL stack mode an empty -LeaseOwner fails
closed at the ledger gate with a diagnostic listing the ledger's latest
event. -LeaseCard names the card registered on the latest ledger event
(default 472). The gate reads the LOCAL worktree ledger
(coord/resources/PC-RUNTIME-STACK.md; the six-step protocol's step 3
re-checked the pushed ledger <=60s before invocation). Mock mode starts NO
stack, touches no lease, and skips the gate (recorded skipped_mock).

Berth (recents) snapshot discipline (AGENTS §10, RECENTS-HYGIENE-1 裁定 b
案; REAL mode only): BEFORE kernel start the user recents file
(%APPDATA%\Vit-DAW\global_project_config.json) is snapshotted
(recents.before.json + sha256 in the run root) -> teardown FORCE-restores it
and proves hash identity; restore failure = environment interruption, the
run exits non-zero, never silent. VIT_DAW_USER_CONFIG_DIR (351 structural
isolation) redirects recents writes into the run dir when the kernel build
supports it — the snapshot stays the old-kernel兜底 either way.

Probabilistic-run protocol (AGENTS.md §8, declared before execution):
  runs        : 1 full attempt (budget 2 attempts total). One rebuild
                re-attempt ONLY for a classified environment interruption
                (port busy / kernel or agent start failure), never a blind
                rerun of a functional failure.
  LLM budget  : ZERO — legs drive the deterministic /agent/invoke tool face
                and kernel ZMQ only; no chat goal is ever created. The agent
                log is archived for the stayed-zero audit.
  success     : exit 0 — driver exit 0 (Leg A valid observations complete +
                Leg B pass/mock-echo-pass) and recents restore proven.
  fail classes:
    environment_interrupt  ports busy, kernel/agent/Godot/mock start failure,
                           ZMQ/HTTP transport, busy beyond retry budget,
                           recents restore failure (exit 2)
    device_defect          Leg A mount/visibility/clip/render chain defect on
                           a plugin with the stack healthy (matrix continues;
                           driver exit 4, ps1 exit 1)
    functional FAIL        the REAL open questions: Leg B set_tempo status not
                           ok / echo or readback outside 0.01 BPM while the
                           stack answered (driver exit 1, ps1 exit 1); Leg A
                           program-channel outcomes are OBSERVATIONS and are
                           never auto-classified as functional failures
  stop-loss   : same-shape failure twice across runs at the same deterministic
                breakpoint -> stop, keep artifacts, escalate. No assertion
                weakening; no rerun-to-pass (STACKGATE §1.7).

Usage:
  # Device self-test (no stack, no side effects; exit 0 expected):
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\run_stackleg_preset_tempo_smoke.ps1 -DryRun
  # Leg B mock dry-run (e2e mockAgentServer face; no product stack; exit 0):
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\run_stackleg_preset_tempo_smoke.ps1 -MockAgent -LeaseOwner lead
  # Lead real-stack window (both legs, kernel+agent from the worktree):
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\run_stackleg_preset_tempo_smoke.ps1 `
      -LeaseOwner "<owner registered on the latest PC-RUNTIME-STACK.md event>" `
      -KernelExe D:\Vit_DAW\VitApp\build\VitApp_artefacts\Release\VitApp.exe
  Optional: -Leg A|B|all (default all), -StartUI (adds the Godot frontend to
  the berth; default follows the 466/468/454 berth form kernel+agent — no leg
  consumes the Godot face), -SkipBuild, -TempoBpm 96.5.

Exit codes: 0 finished; 1 functional/device failure; 2 environment; 3 usage.
#>

[CmdletBinding()]
param(
    [string]$RepoRoot = "",
    [string]$RunRoot = "",
    # leg surface: A (470 preset channel matrix), B (457 set_tempo), or all
    [ValidateSet("A", "B", "all")]
    [string]$Leg = "all",
    # device self-test: parameter validation + plan print, exit 0, ZERO side
    # effects (no dirs, no processes, no HTTP/ZMQ)
    [switch]$DryRun,
    # Leg B mock dry-run: e2e mockAgentServer (471 face) on -MockPort; no
    # product stack, no lease, no recents
    [switch]$MockAgent,
    [int]$MockPort = 7899,
    # 442 lease surface: empty -LeaseOwner fails closed in REAL stack mode
    [string]$LeaseOwner = "",
    [string]$LeaseCard = "472",
    [string]$ForensicsOwner = "",
    [switch]$SkipBuild,
    [string]$AgentBin = "",
    [string]$KernelExe = "",
    [int]$WaitSeconds = 30,
    [int]$KernelDwellSeconds = 5,
    [double]$TempoBpm = 96.5,
    # optional Godot frontend start (true three-piece form); no leg consumes
    # it — default berth form is kernel+agent per the 466/468/454 precedent
    [switch]$StartUI,
    [string]$GodotExe = "",
    [string]$GodotProjectRoot = "D:\Godot\project\vit-daw-frontend",
    [int]$UiDwellSeconds = 8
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

function Resolve-GodotExecutable {
    param([string]$RequestedGodotExe)
    $candidates = @()
    if (-not [string]::IsNullOrWhiteSpace($RequestedGodotExe)) {
        $candidates += $RequestedGodotExe.Trim().Trim('"')
    }
    if (-not [string]::IsNullOrWhiteSpace($env:GODOT)) {
        $candidates += $env:GODOT.Trim().Trim('"')
    }
    $candidates += @(
        "D:\Godot\Godot_v4.6.1-stable_win64_console.exe",
        "D:\Godot\Godot_v4.6.1-stable_win64.exe",
        "${env:ProgramFiles}\Godot\Godot.exe",
        "${env:LocalAppData}\Programs\Godot\Godot.exe"
    )
    foreach ($candidate in $candidates) {
        if (-not [string]::IsNullOrWhiteSpace($candidate) -and (Test-Path -LiteralPath $candidate -PathType Leaf)) {
            return (Resolve-Path -LiteralPath $candidate).Path
        }
    }
    return ""
}

function Resolve-GodotProjectRoot {
    param([string]$RequestedProjectRoot)
    if ([string]::IsNullOrWhiteSpace($RequestedProjectRoot)) {
        return ""
    }
    $candidate = $RequestedProjectRoot.Trim().Trim('"')
    if (Test-Path -LiteralPath (Join-Path $candidate "project.godot") -PathType Leaf) {
        return (Resolve-Path -LiteralPath $candidate).Path
    }
    return ""
}

# STACKLEASE-OWNER-PARAM-1 (442): tolerant pure gate core for the stack-lease
# ledger line in coord/resources/PC-RUNTIME-STACK.md (copied verbatim from
# run_yue_transfer_smoke.ps1; never weakens the gate: every rejection lists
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

# ----------------------------------------------------------------------------
# usage validation (before ANY side effect; exit 3 on violation)
$script:UsageError = ""
if ($DryRun -and $MockAgent) {
    $script:UsageError = "-DryRun and -MockAgent are mutually exclusive (DryRun runs nothing; MockAgent runs Leg B against the e2e mock)"
}
elseif ($MockAgent -and $Leg -ne "B") {
    $script:UsageError = "-MockAgent supports -Leg B only (the e2e mock scripts only the set_tempo echo face; Leg A needs the real kernel)"
}
elseif (-not $DryRun -and $TempoBpm -le 0) {
    $script:UsageError = "-TempoBpm must be a positive number (kernel set_tempo contract: bpm > 0)"
}
if ($script:UsageError -ne "") {
    Write-Bad ("usage: " + $script:UsageError)
    exit 3
}

$RepoRoot = Resolve-RepoRoot -Explicit $RepoRoot
$DriverPy = Join-Path $RepoRoot "scripts\stackleg_preset_tempo_smoke.py"
$MockServerMjs = Join-Path $RepoRoot "agent\webui\e2e\mockAgentServer.mjs"
$AgentDir = Join-Path $RepoRoot "agent"

# ----------------------------------------------------------------------------
# DryRun: parameter validation + plan print, ZERO side effects (card self-test
# gate: exit 0; no dirs created, no processes, no HTTP/ZMQ, no lease read)
if ($DryRun) {
    Write-Step "DryRun plan (stack NOT started; nothing below will execute)"
    Write-Host ("repo_root            = " + $RepoRoot)
    Write-Host ("driver_body          = " + $DriverPy + " exists=" + (Test-Path -LiteralPath $DriverPy -PathType Leaf))
    Write-Host ("leg                  = " + $Leg)
    Write-Host ("tempo_bpm            = " + $TempoBpm + " (tolerance 0.01, beatPadApi semantics)")
    Write-Host ("mock_agent           = " + $MockAgent + " mock_port=" + $MockPort)
    Write-Host ("skip_build           = " + $SkipBuild)
    if ([string]::IsNullOrWhiteSpace($KernelExe)) { $KernelExe = "D:\Vit_DAW\VitApp\build\VitApp_artefacts\Release\VitApp.exe" }
    Write-Host ("kernel_exe           = " + $KernelExe + " exists=" + (Test-Path -LiteralPath $KernelExe -PathType Leaf))
    if ([string]::IsNullOrWhiteSpace($AgentBin)) { $AgentBin = "" }
    Write-Host ("agent_bin            = " + $(if ([string]::IsNullOrWhiteSpace($AgentBin)) { "<RunRoot>\bin\VitAgent.stackleg.exe (built unless -SkipBuild)" } else { $AgentBin }))
    Write-Host ("start_ui             = " + $StartUI + " (default berth form kernel+agent per 466/468/454; no leg consumes the Godot face)")
    Write-Host ("lease_gate           = " + $(if ($MockAgent) { "skipped_mock (no stack)" } else { "442 fail-closed: -LeaseOwner must match the latest PC-RUNTIME-STACK.md event, -LeaseCard=" + $LeaseCard }))
    Write-Host ("ports_plan           = " + $(if ($MockAgent) { "mock " + $MockPort + " free" } else { "7878 (agent HTTP) / 5555 (kernel ZMQ REQ) / 5556 (kernel ZMQ SUB) free" }))
    Write-Host ("recents_plan         = " + $(if ($MockAgent) { "skipped_mock (no kernel)" } else { "snapshot before kernel start; teardown force-restore + sha256 proof; VIT_DAW_USER_CONFIG_DIR 351 isolation" }))
    Write-Host ("llm_budget           = 0 (deterministic /agent/invoke + kernel ZMQ only; no chat goal)")
    Write-Host ""
    Write-Host "driver invocation plan:"
    if ($MockAgent) {
        Write-Host ("  node " + $MockServerMjs + "  (E2E_MOCK_PORT=" + $MockPort + ")")
        Write-Host ("  python " + $DriverPy + " --leg B --agent-base http://127.0.0.1:" + $MockPort + " --artifacts-dir <RunRoot>\driver --tempo-bpm " + $TempoBpm + " --mock")
    } else {
        if ($Leg -eq "B") {
            Write-Host ("  python " + $DriverPy + " --leg B --agent-base http://127.0.0.1:7878 --artifacts-dir <RunRoot>\driver --tempo-bpm " + $TempoBpm)
        } else {
            Write-Host ("  python " + $DriverPy + " --leg " + $Leg + " --kernel-zmq tcp://127.0.0.1:5555 --agent-base http://127.0.0.1:7878 --artifacts-dir <RunRoot>\driver --tempo-bpm " + $TempoBpm)
        }
    }
    Write-Host ""
    Write-Host "Leg A selector matrix (needles resolved dynamically against the live inventory; reference identifiers from the 466 r2 census):"
    Write-Host "  twin3       needle='twin 3'       ref=VST3-Twin 3-dbb58485-790dfca9"
    Write-Host "  one         needle='one'          ref=VST3-One-cfe5d24e-ec3eed50"
    Write-Host "  codex       needle='codex'        ref=VST3-CODEX Stereo-695648d-76899406"
    Write-Host "  element     needle='element'      ref=VST3-Element Stereo-695648d-2b9a3d49"
    Write-Host "  flow_motion needle='flow motion'  ref=VST3-Flow Motion Stereo-695648d-85502029"
    Write-Host "  ovox        needle='ovox'         ref=VST3-OVox Instrument Stereo-695648d-a1f7be54"
    Write-Host ""
    Write-Ok "DryRun OK (parameter surface valid; exit 0)"
    exit 0
}

# ----------------------------------------------------------------------------
# REAL / MOCK run
if ([string]::IsNullOrWhiteSpace($RunRoot)) {
    $RunRoot = Join-Path $RepoRoot ("coord\runs\STACKLEG-PRESET-TEMPO-1\run_" + (Get-Date -Format "yyyyMMdd_HHmmss"))
}
New-Item -ItemType Directory -Force -Path $RunRoot | Out-Null
$RunRoot = (Resolve-Path -LiteralPath $RunRoot).Path
$DriverArtifacts = Join-Path $RunRoot "driver"
New-Item -ItemType Directory -Force -Path $DriverArtifacts | Out-Null
$UserConfigIsolationDir = Join-Path $RunRoot "user_config"
New-Item -ItemType Directory -Force -Path $UserConfigIsolationDir | Out-Null
$AgentDrafts = Join-Path $RunRoot "agent_drafts"
New-Item -ItemType Directory -Force -Path $AgentDrafts | Out-Null
$LogsDir = Join-Path $RunRoot "logs"
New-Item -ItemType Directory -Force -Path $LogsDir | Out-Null
if ([string]::IsNullOrWhiteSpace($AgentBin)) { $AgentBin = Join-Path $RunRoot "bin\VitAgent.stackleg.exe" }
$AgentLog = Join-Path $RunRoot "agent_last.log"
if ([string]::IsNullOrWhiteSpace($KernelExe)) { $KernelExe = "D:\Vit_DAW\VitApp\build\VitApp_artefacts\Release\VitApp.exe" }
$PrereqPath = Join-Path $RunRoot "prereq.txt"
$AgentBaseUrl = "http://127.0.0.1:7878"
$MockBaseUrl = "http://127.0.0.1:" + $MockPort

$prereq = New-Object System.Collections.Generic.List[string]
function Add-Prereq { param([string]$Line) $script:prereq.Add($Line); Write-Host $Line }

# Berth (recents) snapshot — REAL mode only, BEFORE anything starts
# (RECENTS-HYGIENE-1 b 案). Mock mode starts no kernel: nothing to protect.
$RecentsPath = $null
$RecentsBeforePath = $null
$RecentsBeforeHash = $null
$RecentsExisted = $false
$RecentsRestoreOk = $true
if (-not $MockAgent) {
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
}

$kernelProcId = $null
$agentProcId = $null
$godotProcId = $null
$mockProcId = $null
$leaseVerdict = $null
$outcome = "env_failure"
$driverExit = $null
$detail = ""
$mode = if ($MockAgent) { "mock" } else { "real" }

try {
    Add-Prereq ("mode=" + $mode)
    Add-Prereq ("run_root=" + $RunRoot)
    Add-Prereq ("head=" + (& git -C $RepoRoot rev-parse HEAD))
    Add-Prereq ("git_status=" + ((& git -C $RepoRoot status --short) -join " ; "))
    Add-Prereq ("leg=" + $Leg)
    Add-Prereq ("tempo_bpm=" + $TempoBpm)
    if (-not $MockAgent) {
        Add-Prereq ("recents_before_sha256=" + $RecentsBeforeHash)
    }
    Add-Prereq ("forensics_owner=" + $(if ([string]::IsNullOrWhiteSpace($ForensicsOwner)) { "unset" } else { $ForensicsOwner }))

    Write-Step "442 lease gate (REAL mode: latest PC-RUNTIME-STACK.md event must grant occupancy to -LeaseOwner naming card $LeaseCard; empty owner fails closed)"
    if ($MockAgent) {
        Add-Prereq ("lease_gate=skipped_mock (no stack started, no occupancy consumed)")
    } else {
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
    }

    Write-Step "Port precheck (stack ownership rule: abort before any start if occupied)"
    if ($MockAgent) {
        if (Get-TcpListener -Port $MockPort) { throw ("mock port " + $MockPort + " is already listening; aborting before any start") }
        Add-Prereq ("port_free=" + $MockPort)
    } else {
        foreach ($port in 7878, 5555, 5556) {
            if (Get-TcpListener -Port $port) { throw ("port " + $port + " is already listening; aborting before any start (stack ownership rule)") }
            Add-Prereq ("port_free=" + $port)
        }
    }

    if (-not (Test-Path -LiteralPath $DriverPy -PathType Leaf)) { throw ("driver body missing: " + $DriverPy) }

    if ($MockAgent) {
        Write-Step "Start e2e mock agent server (471 face: /agent/invoke set_tempo echo; no product stack)"
        if (-not (Test-Path -LiteralPath $MockServerMjs -PathType Leaf)) { throw ("e2e mock server missing: " + $MockServerMjs) }
        $nodeExe = (Get-Command node -ErrorAction SilentlyContinue).Source
        if ([string]::IsNullOrWhiteSpace($nodeExe)) { throw "node not on PATH — cannot start the e2e mock agent server" }
        # Mock stdout is not captured (Start-Process -WindowStyle Hidden and
        # -RedirectStandardOutput are conflicting parameter sets); the Leg B
        # driver's http_trace in the run dir is the mock-face evidence trail.
        $priorMockPort = [Environment]::GetEnvironmentVariable("E2E_MOCK_PORT", "Process")
        $env:E2E_MOCK_PORT = [string]$MockPort
        try {
            $mockProc = Start-Process -FilePath $nodeExe -ArgumentList @($MockServerMjs) -WorkingDirectory (Split-Path -Parent $MockServerMjs) -WindowStyle Hidden -PassThru
        } finally {
            if ($null -eq $priorMockPort) { Remove-Item Env:E2E_MOCK_PORT -ErrorAction SilentlyContinue } else { $env:E2E_MOCK_PORT = $priorMockPort }
        }
        $mockProcId = $mockProc.Id
        Add-Prereq ("mock_pid=" + $mockProcId)
        if (-not (Wait-HttpReady -BaseUrl $MockBaseUrl -TimeoutSeconds $WaitSeconds)) { throw "mock agent HTTP did not become ready" }
        Write-Ok ("mock agent up, pid=" + $mockProcId + " base=" + $MockBaseUrl)
    } else {
        if (-not $SkipBuild) {
            Write-Step "Build VitAgent from the worktree (unchanged product code; binary hash recorded per AGENTS §9)"
            New-Item -ItemType Directory -Force -Path (Split-Path -Parent $AgentBin) | Out-Null
            Push-Location $AgentDir
            try {
                & go build -o $AgentBin .\cmd\vitagent
                if ($LASTEXITCODE -ne 0) { throw ("go build failed with exit code " + $LASTEXITCODE) }
            }
            finally { Pop-Location }
        }
        elseif (-not (Test-Path -LiteralPath $AgentBin -PathType Leaf)) { throw "-SkipBuild given but the agent binary is missing" }
        $agentItem = Get-Item -LiteralPath $AgentBin
        Add-Prereq ("agent_binary=" + $AgentBin + " size=" + $agentItem.Length + " mtime=" + $agentItem.LastWriteTime.ToString("o"))

        Write-Step "Start kernel (prebuilt unchanged binary; hash recorded per AGENTS 9; recents isolated via VIT_DAW_USER_CONFIG_DIR + before-snapshot兜底)"
        if (-not (Test-Path -LiteralPath $KernelExe -PathType Leaf)) { throw ("kernel binary missing: " + $KernelExe) }
        $kernelItem = Get-Item -LiteralPath $KernelExe
        Add-Prereq ("kernel_binary=" + $KernelExe + " size=" + $kernelItem.Length + " mtime=" + $kernelItem.LastWriteTime.ToString("o") + " sha256=" + (Get-FileHash -Algorithm SHA256 -LiteralPath $KernelExe).Hash)
        $priorDraftRoot = [Environment]::GetEnvironmentVariable("VIT_HISTORY_DRAFT_ROOT", "Process")
        $priorDevRoot = [Environment]::GetEnvironmentVariable("VIT_DAW_DEV_ROOT", "Process")
        $priorUserConfig = [Environment]::GetEnvironmentVariable("VIT_DAW_USER_CONFIG_DIR", "Process")
        $env:VIT_HISTORY_DRAFT_ROOT = $AgentDrafts
        $env:VIT_DAW_DEV_ROOT = $RepoRoot
        $env:VIT_DAW_USER_CONFIG_DIR = $UserConfigIsolationDir
        # The env block persists for the agent start below (both processes
        # inherit it at start time); restore happens in the nested finally.
        $kernelProc = Start-Process -FilePath $KernelExe -WorkingDirectory (Split-Path -Parent $KernelExe) -WindowStyle Hidden -PassThru
        $kernelProcId = $kernelProc.Id
        Add-Prereq ("kernel_pid=" + $kernelProcId)
        if (-not (Wait-PortListen -Port 5555 -TimeoutSeconds $WaitSeconds)) { throw "kernel ZMQ REQ port 5555 did not listen" }
        Write-Ok ("kernel up, pid=" + $kernelProcId)

        Write-Step "Start agent (isolated drafts + run-scoped user config; inherits the run env block)"
        try {
            $agentProc = Start-Process -FilePath $AgentBin -ArgumentList @("-http", "127.0.0.1:7878", "-last-log-path", $AgentLog, "-keep-last-log-lines", "9000") -WorkingDirectory $AgentDir -WindowStyle Hidden -PassThru
        }
        finally {
            if ($null -eq $priorDraftRoot) { Remove-Item Env:VIT_HISTORY_DRAFT_ROOT -ErrorAction SilentlyContinue } else { $env:VIT_HISTORY_DRAFT_ROOT = $priorDraftRoot }
            if ($null -eq $priorDevRoot) { Remove-Item Env:VIT_DAW_DEV_ROOT -ErrorAction SilentlyContinue } else { $env:VIT_DAW_DEV_ROOT = $priorDevRoot }
            if ($null -eq $priorUserConfig) { Remove-Item Env:VIT_DAW_USER_CONFIG_DIR -ErrorAction SilentlyContinue } else { $env:VIT_DAW_USER_CONFIG_DIR = $priorUserConfig }
        }
        $agentProcId = $agentProc.Id
        Add-Prereq ("agent_pid=" + $agentProcId)
        if (-not (Wait-HttpReady -BaseUrl $AgentBaseUrl -TimeoutSeconds $WaitSeconds)) { throw "agent HTTP did not become ready" }
        Write-Ok ("agent up, pid=" + $agentProcId)

        if ($StartUI) {
            Write-Step "Start Godot frontend (optional true three-piece form; no leg consumes the UI face)"
            $godotExeResolved = Resolve-GodotExecutable -RequestedGodotExe $GodotExe
            $godotProjectResolved = Resolve-GodotProjectRoot -RequestedProjectRoot $GodotProjectRoot
            if ([string]::IsNullOrWhiteSpace($godotExeResolved)) { throw "StartUI requested but no Godot executable found (pass -GodotExe)" }
            if ([string]::IsNullOrWhiteSpace($godotProjectResolved)) { throw ("StartUI requested but the Godot project root is missing: " + $GodotProjectRoot) }
            $godotLog = Join-Path $LogsDir "godot_stackleg.log"
            $godotArgs = @("--path", $godotProjectResolved, "--log-file", $godotLog)
            # Prevent the Godot start page from spawning a competing dev
            # runtime (dev_agent_smoke D1 discipline); child-only env.
            $priorSkipDevAutostart = [Environment]::GetEnvironmentVariable("VIT_SKIP_DEV_AUTOSTART", "Process")
            $env:VIT_SKIP_DEV_AUTOSTART = "1"
            try {
                $godotProc = Start-Process -FilePath $godotExeResolved -ArgumentList $godotArgs -WorkingDirectory $godotProjectResolved -PassThru
            }
            finally {
                if ($null -eq $priorSkipDevAutostart) { Remove-Item Env:VIT_SKIP_DEV_AUTOSTART -ErrorAction SilentlyContinue } else { $env:VIT_SKIP_DEV_AUTOSTART = $priorSkipDevAutostart }
            }
            $godotProcId = $godotProc.Id
            Add-Prereq ("godot_pid=" + $godotProcId + " exe=" + $godotExeResolved)
            Start-Sleep -Seconds $UiDwellSeconds
            Write-Ok ("godot started, pid=" + $godotProcId)
        }

        if ($KernelDwellSeconds -gt 0) {
            Write-Step ("Kernel warm-up dwell " + $KernelDwellSeconds + "s")
            Start-Sleep -Seconds $KernelDwellSeconds
        }
    }

    # ---- driver (zero-LLM assertion body; gate env is child-scoped) ----
    Write-Step ("Run the leg driver (Leg " + $Leg + "; zero LLM; VIT_STACKLEG_CONFIRM=1 child-scoped)")
    $driverArgs = @(
        $DriverPy,
        "--leg", $Leg,
        "--artifacts-dir", $DriverArtifacts,
        "--tempo-bpm", [string]$TempoBpm
    )
    if ($MockAgent) {
        $driverArgs += @("--agent-base", $MockBaseUrl, "--mock")
    } else {
        $driverArgs += @("--kernel-zmq", "tcp://127.0.0.1:5555")
        if ($Leg -ne "A") { $driverArgs += @("--agent-base", $AgentBaseUrl) }
    }
    $priorConfirm = [Environment]::GetEnvironmentVariable("VIT_STACKLEG_CONFIRM", "Process")
    $env:VIT_STACKLEG_CONFIRM = "1"
    try {
        & python @driverArgs
        $driverExit = $LASTEXITCODE
    }
    finally {
        if ($null -eq $priorConfirm) { Remove-Item Env:VIT_STACKLEG_CONFIRM -ErrorAction SilentlyContinue } else { $env:VIT_STACKLEG_CONFIRM = $priorConfirm }
    }
    Add-Prereq ("driver_exit=" + $driverExit)

    # outcome mapping (AGENTS §8 classes; see header)
    switch ($driverExit) {
        0 { $outcome = "finished" }
        1 { $outcome = "functional_fail" }
        4 { $outcome = "device_defect" }
        2 { $outcome = "env_failure" }
        default { $outcome = "chain_failed" }
    }
}
catch {
    $detail = $_.Exception.Message
    Add-Prereq ("fatal=" + $detail)
    Write-Bad ("fatal: " + $detail)
    if ($outcome -eq "env_failure" -and $detail -notlike "*port*" -and $detail -notlike "*listen*" -and $detail -notlike "*ready*" -and $detail -notlike "*binary*" -and $detail -notlike "*lease*" -and $detail -notlike "*node*" -and $detail -notlike "*build*") { $outcome = "chain_failed" }
}
finally {
    Write-Step "Teardown (driver children, agent, kernel, godot, mock — all independent stops)"
    if ($godotProcId) { Stop-Process -Id $godotProcId -Force -ErrorAction SilentlyContinue; Add-Prereq ("stopped_godot_pid=" + $godotProcId) }
    if ($agentProcId) { Stop-Process -Id $agentProcId -Force -ErrorAction SilentlyContinue; Add-Prereq ("stopped_agent_pid=" + $agentProcId) }
    if ($kernelProcId) { Stop-Process -Id $kernelProcId -Force -ErrorAction SilentlyContinue; Add-Prereq ("stopped_kernel_pid=" + $kernelProcId) }
    if ($mockProcId) { Stop-Process -Id $mockProcId -Force -ErrorAction SilentlyContinue; Add-Prereq ("stopped_mock_pid=" + $mockProcId) }
    Start-Sleep -Seconds 3
    foreach ($port in 7878, 5555, 5556, $MockPort) {
        if (Get-TcpListener -Port $port) { Add-Prereq ("port_still_busy=" + $port) } else { Add-Prereq ("port_released=" + $port) }
    }

    # Berth (recents) force-restore + hash-identity proof (REAL mode;
    # RECENTS-HYGIENE-1 b 案): restore failure = environment interruption, the
    # run must not end exit 0, and it is never silent.
    if (-not $MockAgent) {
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
                    # Created by this run (isolation env not honored by the
                    # kernel build) — restore the absent state.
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
        if (-not $RecentsRestoreOk -and ($outcome -eq "finished" -or $outcome -eq "functional_fail" -or $outcome -eq "device_defect" -or $outcome -eq "chain_failed")) {
            # Never downgrade an already-classified failure; a finished run
            # with a failed restore is an environment interruption, not a PASS.
            $outcome = "env_failure"
            if ($detail -eq "") { $detail = "recents force-restore failed (berth snapshot discipline)" }
        }
    } else {
        Add-Prereq ("recents_restore=skipped_mock (no kernel started)")
    }

    Add-Prereq ("finished=" + (Get-Date -Format "o"))
    $prereq | Out-File -FilePath $PrereqPath -Encoding utf8

    $report = [ordered]@{
        schema_version     = "run_stackleg_preset_tempo_smoke.v1"
        card               = "STACKLEG-PRESET-TEMPO-1"
        mode               = $mode
        run_root           = $RunRoot
        leg                = $Leg
        tempo_bpm          = $TempoBpm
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
    $report | ConvertTo-Json -Depth 6 | Set-Content -LiteralPath (Join-Path $RunRoot "stack_report.json") -Encoding UTF8
}

Write-Host ""
Write-Host ("STACKLEG_PRESET_TEMPO_VERDICT " + $outcome + " mode=" + $mode + " leg=" + $Leg + " driver_exit=" + $driverExit + " recents_restore_ok=" + $RecentsRestoreOk)
switch ($outcome) {
    "finished" { exit 0 }
    "env_failure" { exit 2 }
    default { exit 1 }
}
