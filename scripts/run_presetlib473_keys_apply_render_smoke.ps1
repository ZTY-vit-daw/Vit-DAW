<#
PRESET-LIB-KEYS-1 (473) real-stack driver (free lane device — the lead runs it
inside a registered PC-RUNTIME-STACK window). Zero-LLM legs over the REAL
stack; the assertion body lives in scripts/presetlib473_keys_apply_render.py
(this script is the lifecycle owner, a sibling of
run_stackleg_preset_tempo_smoke.ps1 / card 472 — pattern functions copied
verbatim there, copy over premature abstraction).

  Leg W (CODEX keyboard-class, kernel ZMQ): lesson-project fixture clone
  (459 build_sample_project method; drum craft untouched, melody segment =
  MELODY_NOTES v2 22 notes) -> open_project -> delete melody/theme Surge
  instances -> instantiate CODEX (dynamic inventory resolution, 459 lesson)
  -> apply the preset XML RealWorld vector through the parameter face via the
  mapping table (evidence-pinned discrete subset; withheld disclosed, 467
  pattern) -> readback |delta|<=1e-3 -> offline render -> NON-SILENT/SILENT.
  Leg S (Surge XT keyboard-class .fxp, 459/467 channel): fixture tracks
  already carry Surge instances -> live surface capture -> vitsrcpreset
  transcript + plan (--manifest optional, card 467) -> typed writes +
  readback verify -> same-segment render -> level verdict.
  Mode --probe-ranges: live normalized-0/1 value_text round-trip over the
  CODEX parameter face (real-world range oracle for the Phase 2 mapping
  extension; plugin-global, one pass).

Honest boundary: Leg W applies the mapped subset only (identity order
falsified, continuous params lack an offline range oracle) — it verifies the
apply+render CHANNEL, not preset timbre fidelity. See
coord/runs/PRESET-LIB-KEYS-1/mapping/ for the three-state analysis.

Stack protocol BEFORE invoking this script (PC-RUNTIME-STACK.md six-step):
clean-check -> register occupancy -> fetch re-read + <=60s re-check -> start
the stack (this script) -> test -> TEARDOWN ALL_ZERO proof + release (this
script's teardown is the safety net).

442 lease parameter surface (STACKLEASE-OWNER-PARAM-1, mirrors card 472):
in REAL stack mode an empty -LeaseOwner fails closed at the ledger gate with
a diagnostic listing the ledger's latest event. -LeaseCard names the card
registered on the latest ledger event (default 473).

Berth (recents) snapshot discipline (AGENTS 10, RECENTS-HYGIENE-1 b 案; REAL
mode only): BEFORE kernel start the user recents file is snapshotted ->
teardown FORCE-restores it and proves hash identity; restore failure =
environment interruption, the run exits non-zero, never silent.
VIT_DAW_USER_CONFIG_DIR (351 structural isolation) redirects recents writes
into the run dir when the kernel build supports it.

Probabilistic-run protocol (AGENTS 8, declared before execution):
  runs        : 1 full attempt (budget 2 attempts total). One rebuild
                re-attempt ONLY for a classified environment interruption
                (port busy / kernel or agent start failure), never a blind
                rerun of a functional failure.
  LLM budget  : ZERO — the driver drives the kernel ZMQ face and the
                vitsrcpreset CLI only; no chat goal is ever created.
  success     : exit 0 — driver exit 0 (both legs produced recorded
                observations) and recents restore proven.
  fail classes:
    environment_interrupt  ports busy, kernel/agent start failure, ZMQ
                           transport, vitsrcpreset missing, recents restore
                           failure (exit 2)
    device_defect          mount/apply/clip/render chain defect on a healthy
                           stack (matrix CONTINUES; driver exit 4, ps1 exit 1)
  stop-loss   : same-shape failure twice across runs at the same deterministic
                breakpoint -> stop, keep artifacts, escalate. No assertion
                weakening; no rerun-to-pass (STACKGATE 1.7).

Usage:
  # Device self-test (no stack, no side effects; exit 0 expected):
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\run_presetlib473_keys_apply_render_smoke.ps1 -DryRun
  # Lead real-stack window (both legs, kernel+agent from the worktree):
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\run_presetlib473_keys_apply_render_smoke.ps1 `
      -LeaseOwner "<owner registered on the latest PC-RUNTIME-STACK.md event>" `
      -KernelExe D:\Vit_DAW\VitApp\build\VitApp_artefacts\Release\VitApp.exe
  Optional: -Leg W|S|all (default all), -Limit 3 (candidates per leg),
  -Mode render|probe-ranges, -SkipBuild, -AdapterManifest <surge-xt.manifest.json>.

Exit codes: 0 finished; 1 functional/device failure; 2 environment; 3 usage.
#>

[CmdletBinding()]
param(
    [string]$RepoRoot = "",
    [string]$RunRoot = "",
    # leg surface: W (CODEX), S (Surge), or all
    [ValidateSet("W", "S", "all")]
    [string]$Leg = "all",
    # driver mode: render (both legs) or probe-ranges (mapping oracle pass)
    [ValidateSet("render", "probe-ranges")]
    [string]$Mode = "render",
    # candidates per leg (Phase 2 budget knob; lead's choice)
    [int]$Limit = 3,
    # device self-test: input validation + plan print, exit 0, ZERO side
    # effects (no dirs, no processes, no HTTP/ZMQ)
    [switch]$DryRun,
    # 442 lease surface: empty -LeaseOwner fails closed in REAL stack mode
    [string]$LeaseOwner = "",
    [string]$LeaseCard = "473",
    [string]$ForensicsOwner = "",
    [switch]$SkipBuild,
    [string]$AgentBin = "",
    [string]$KernelExe = "",
    # 467 manifest for the Surge plan leg (default: the committed
    # surge-xt.manifest.json; pass "none" to run the aliases-free plan leg)
    [string]$AdapterManifest = "repo",
    [int]$WaitSeconds = 30,
    [int]$KernelDwellSeconds = 5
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

# STACKLEASE-OWNER-PARAM-1 (442): tolerant pure gate core for the stack-lease
# ledger line in coord/resources/PC-RUNTIME-STACK.md (copied verbatim from
# run_stackleg_preset_tempo_smoke.ps1 / card 472; never weakens the gate:
# every rejection lists machine-checkable reasons plus the offending latest
# event line).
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
if ($DryRun -and $Limit -le 0) {
    $script:UsageError = "-Limit must be positive (candidates per leg)"
}
elseif (-not $DryRun -and $Mode -eq "probe-ranges" -and $Leg -ne "all" -and $Leg -ne "W") {
    $script:UsageError = "-Mode probe-ranges probes the CODEX face; -Leg must be W or all"
}
if ($script:UsageError -ne "") {
    Write-Bad ("usage: " + $script:UsageError)
    exit 3
}

$RepoRoot = Resolve-RepoRoot -Explicit $RepoRoot
$DriverPy = Join-Path $RepoRoot "scripts\presetlib473_keys_apply_render.py"
$AgentDir = Join-Path $RepoRoot "agent"
$VitsrcpresetCmd = Join-Path $AgentDir "cmd\vitsrcpreset"
$LessonProject = Join-Path $RepoRoot "coord\runs\SRC-PRESET-AGENT-1\timbre_demo_20261121\lesson_project.xml"
$CatalogDir = Join-Path $RepoRoot "coord\runs\PRESET-LIB-KEYS-1\catalog"
# Mapping table default: v2 (value_text domain-extended, 27 pinned entries)
# when present, else v1 (offline anchors only). Both carry the same entry
# contract (census_param_id/xml_position[/domain or num_steps]).
$V2MappingTable = Join-Path $RepoRoot "coord\runs\PRESET-LIB-KEYS-1\mapping\codex_param_mapping.v2.json"
$V1MappingTable = Join-Path $RepoRoot "coord\runs\PRESET-LIB-KEYS-1\mapping\codex_param_mapping.v1.json"
$MappingTable = if (Test-Path -LiteralPath $V2MappingTable -PathType Leaf) { $V2MappingTable } else { $V1MappingTable }
$CodexXml = "C:\Program Files (x86)\Waves\Plug-Ins V17\CODEX.bundle\Contents\Resources\Presets\1000.xml"
$SurgePatchesRoot = "C:\ProgramData\Surge XT\patches_factory"

# ----------------------------------------------------------------------------
# DryRun: input validation + plan print, ZERO side effects (card self-test
# gate: exit 0; no dirs created, no processes, no HTTP/ZMQ, no lease read)
if ($DryRun) {
    Write-Step "DryRun plan (stack NOT started; nothing below will execute)"
    Write-Host ("repo_root            = " + $RepoRoot)
    Write-Host ("driver_body          = " + $DriverPy + " exists=" + (Test-Path -LiteralPath $DriverPy -PathType Leaf))
    Write-Host ("vitsrcpreset_cmd     = " + $VitsrcpresetCmd + " exists=" + (Test-Path -LiteralPath $VitsrcpresetCmd))
    Write-Host ("lesson_project       = " + $LessonProject + " exists=" + (Test-Path -LiteralPath $LessonProject -PathType Leaf))
    Write-Host ("catalog_dir          = " + $CatalogDir)
    Write-Host ("  codex_shortlist    = " + (Test-Path -LiteralPath (Join-Path $CatalogDir "codex_keyboard_shortlist.json") -PathType Leaf))
    Write-Host ("  surge_shortlist    = " + (Test-Path -LiteralPath (Join-Path $CatalogDir "surge_keyboard_shortlist.json") -PathType Leaf))
    Write-Host ("mapping_table        = " + $MappingTable + " exists=" + (Test-Path -LiteralPath $MappingTable -PathType Leaf))
    Write-Host ("codex_xml (READ-ONLY)= " + $CodexXml + " exists=" + (Test-Path -LiteralPath $CodexXml -PathType Leaf))
    Write-Host ("surge_patches (RO)   = " + $SurgePatchesRoot + " exists=" + (Test-Path -LiteralPath $SurgePatchesRoot))
    $effectiveManifest = if ($AdapterManifest -eq "repo") { Join-Path $RepoRoot "agent\internal\instruments\adapters\surge-xt.manifest.json" } elseif ($AdapterManifest -eq "none") { "" } else { $AdapterManifest }
    Write-Host ("adapter_manifest     = " + $(if ([string]::IsNullOrWhiteSpace($effectiveManifest)) { "<none: aliases-free plan leg>" } else { $effectiveManifest }) + " exists=" + $(if ([string]::IsNullOrWhiteSpace($effectiveManifest)) { "n/a" } else { (Test-Path -LiteralPath $effectiveManifest -PathType Leaf) }))
    Write-Host ("leg                  = " + $Leg + " mode=" + $Mode + " limit_per_leg=" + $Limit)
    Write-Host ("skip_build           = " + $SkipBuild)
    if ([string]::IsNullOrWhiteSpace($KernelExe)) { $KernelExe = "D:\Vit_DAW\VitApp\build\VitApp_artefacts\Release\VitApp.exe" }
    Write-Host ("kernel_exe           = " + $KernelExe + " exists=" + (Test-Path -LiteralPath $KernelExe -PathType Leaf))
    Write-Host ("agent_bin            = " + $(if ([string]::IsNullOrWhiteSpace($AgentBin)) { "<RunRoot>\bin\VitAgent.presetlib473.exe (built unless -SkipBuild)" } else { $AgentBin }))
    Write-Host ("berth_form           = kernel+agent (466/468/452/472 precedent; no leg consumes the Godot face)")
    Write-Host ("lease_gate           = 442 fail-closed: -LeaseOwner must match the latest PC-RUNTIME-STACK.md event, -LeaseCard=" + $LeaseCard)
    Write-Host ("ports_plan           = 7878 (agent HTTP) / 5555 (kernel ZMQ REQ) / 5556 (kernel ZMQ SUB) free")
    Write-Host ("recents_plan         = snapshot before kernel start; teardown force-restore + sha256 proof; VIT_DAW_USER_CONFIG_DIR 351 isolation")
    Write-Host ("vendor_files_plan    = READ-ONLY (Waves bundle XML + Surge factory fxp never written; AGENTS 10)")
    Write-Host ("llm_budget           = 0 (kernel ZMQ + vitsrcpreset CLI only; no chat goal)")
    Write-Host ""
    Write-Host "leg plan:"
    Write-Host ("  W  CODEX keyboard-class: mapping-table apply (" + $(if (Test-Path -LiteralPath $MappingTable -PathType Leaf) { "table present" } else { "table MISSING" }) + ") -> render -> LISTENING/legw_<slug>.wav")
    Write-Host ("  S  Surge .fxp 459/467 channel: transcript+plan -> typed writes -> render -> LISTENING/legs_<slug>.wav")
    Write-Host ""
    Write-Host "driver invocation plan:"
    Write-Host ("  python " + $DriverPy + " --leg " + $Leg + " --mode " + $Mode + " --limit " + $Limit + " --kernel-zmq tcp://127.0.0.1:5555 --artifacts-dir <RunRoot>\driver --vitsrcpreset-exe <RunRoot>\bin\vitsrcpreset.exe")
    Write-Host ""
    Write-Ok "DryRun OK (parameter surface valid; exit 0)"
    exit 0
}

# ----------------------------------------------------------------------------
# REAL run
if ([string]::IsNullOrWhiteSpace($RunRoot)) {
    $RunRoot = Join-Path $RepoRoot ("coord\runs\PRESET-LIB-KEYS-1\run_" + (Get-Date -Format "yyyyMMdd_HHmmss"))
}
New-Item -ItemType Directory -Force -Path $RunRoot | Out-Null
$RunRoot = (Resolve-Path -LiteralPath $RunRoot).Path
$DriverArtifacts = Join-Path $RunRoot "driver"
New-Item -ItemType Directory -Force -Path $DriverArtifacts | Out-Null
$UserConfigIsolationDir = Join-Path $RunRoot "user_config"
New-Item -ItemType Directory -Force -Path $UserConfigIsolationDir | Out-Null
$AgentDrafts = Join-Path $RunRoot "agent_drafts"
New-Item -ItemType Directory -Force -Path $AgentDrafts | Out-Null
if ([string]::IsNullOrWhiteSpace($AgentBin)) { $AgentBin = Join-Path $RunRoot "bin\VitAgent.presetlib473.exe" }
$VitsrcpresetBin = Join-Path $RunRoot "bin\vitsrcpreset.exe"
$AgentLog = Join-Path $RunRoot "agent_last.log"
if ([string]::IsNullOrWhiteSpace($KernelExe)) { $KernelExe = "D:\Vit_DAW\VitApp\build\VitApp_artefacts\Release\VitApp.exe" }
$PrereqPath = Join-Path $RunRoot "prereq.txt"
$AgentBaseUrl = "http://127.0.0.1:7878"

$prereq = New-Object System.Collections.Generic.List[string]
function Add-Prereq { param([string]$Line) $script:prereq.Add($Line); Write-Host $Line }

# Berth (recents) snapshot — REAL mode only, BEFORE anything starts
# (RECENTS-HYGIENE-1 b 案).
$RecentsPath = $null
$RecentsBeforePath = $null
$RecentsBeforeHash = $null
$RecentsExisted = $false
$RecentsRestoreOk = $true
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

$kernelProcId = $null
$agentProcId = $null
$outcome = "env_failure"
$driverExit = $null
$detail = ""
# 真栈/模拟面标记（与 -Mode 驱动模式参数不同物）。原变量名 $mode 与参数 $Mode 在
# PowerShell 中大小写不敏感同变量——赋值 "real" 触发参数 ValidateSet 运行时校验
# 崩溃（lead 首跑发现，装置侧修复）。改名隔离。
$stackModeKind = "real"

try {
    Add-Prereq ("mode=" + $stackModeKind)
    Add-Prereq ("run_root=" + $RunRoot)
    Add-Prereq ("head=" + (& git -C $RepoRoot rev-parse HEAD))
    Add-Prereq ("git_status=" + ((& git -C $RepoRoot status --short) -join " ; "))
    Add-Prereq ("leg=" + $Leg)
    Add-Prereq ("driver_mode=" + $Mode)
    Add-Prereq ("limit_per_leg=" + $Limit)
    Add-Prereq ("recents_before_sha256=" + $RecentsBeforeHash)
    Add-Prereq ("forensics_owner=" + $(if ([string]::IsNullOrWhiteSpace($ForensicsOwner)) { "unset" } else { $ForensicsOwner }))

    Write-Step "442 lease gate (latest PC-RUNTIME-STACK.md event must grant occupancy to -LeaseOwner naming card $LeaseCard; empty owner fails closed)"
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

    Write-Step "Port precheck (stack ownership rule: abort before any start if occupied)"
    foreach ($port in 7878, 5555, 5556) {
        if (Get-TcpListener -Port $port) { throw ("port " + $port + " is already listening; aborting before any start (stack ownership rule)") }
        Add-Prereq ("port_free=" + $port)
    }

    if (-not (Test-Path -LiteralPath $DriverPy -PathType Leaf)) { throw ("driver body missing: " + $DriverPy) }
    if (-not (Test-Path -LiteralPath $LessonProject -PathType Leaf)) { throw ("lesson project fixture missing: " + $LessonProject) }
    if (-not (Test-Path -LiteralPath $MappingTable -PathType Leaf)) { throw ("CODEX mapping table missing: " + $MappingTable) }
    foreach ($shortlist in "codex_keyboard_shortlist.json", "surge_keyboard_shortlist.json") {
        if (-not (Test-Path -LiteralPath (Join-Path $CatalogDir $shortlist) -PathType Leaf)) {
            throw ("shortlist artifact missing: " + (Join-Path $CatalogDir $shortlist))
        }
    }

    if (-not $SkipBuild) {
        Write-Step "Build VitAgent + vitsrcpreset from the worktree (unchanged product code; binary hashes recorded per AGENTS 9)"
        New-Item -ItemType Directory -Force -Path (Split-Path -Parent $AgentBin) | Out-Null
        Push-Location $AgentDir
        try {
            & go build -o $AgentBin .\cmd\vitagent
            if ($LASTEXITCODE -ne 0) { throw ("go build VitAgent failed with exit code " + $LASTEXITCODE) }
            & go build -o $VitsrcpresetBin .\cmd\vitsrcpreset
            if ($LASTEXITCODE -ne 0) { throw ("go build vitsrcpreset failed with exit code " + $LASTEXITCODE) }
        }
        finally { Pop-Location }
    }
    else {
        if (-not (Test-Path -LiteralPath $AgentBin -PathType Leaf)) { throw "-SkipBuild given but the agent binary is missing" }
        if (-not (Test-Path -LiteralPath $VitsrcpresetBin -PathType Leaf)) { throw "-SkipBuild given but the vitsrcpreset binary is missing" }
    }
    $agentItem = Get-Item -LiteralPath $AgentBin
    $vscItem = Get-Item -LiteralPath $VitsrcpresetBin
    Add-Prereq ("agent_binary=" + $AgentBin + " size=" + $agentItem.Length + " mtime=" + $agentItem.LastWriteTime.ToString("o"))
    Add-Prereq ("vitsrcpreset_binary=" + $VitsrcpresetBin + " size=" + $vscItem.Length + " mtime=" + $vscItem.LastWriteTime.ToString("o"))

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

    if ($KernelDwellSeconds -gt 0) {
        Write-Step ("Kernel warm-up dwell " + $KernelDwellSeconds + "s")
        Start-Sleep -Seconds $KernelDwellSeconds
    }

    # ---- driver (zero-LLM assertion body; gate env is child-scoped) ----
    Write-Step ("Run the leg driver (Leg " + $Leg + " mode " + $Mode + "; zero LLM; VIT_PRESETLIB473_CONFIRM=1 child-scoped)")
    $driverArgs = @(
        $DriverPy,
        "--leg", $Leg,
        "--mode", $Mode,
        "--limit", [string]$Limit,
        "--artifacts-dir", $DriverArtifacts,
        "--vitsrcpreset-exe", $VitsrcpresetBin,
        "--lesson-project", $LessonProject,
        "--catalog-dir", $CatalogDir,
        "--mapping-table", $MappingTable,
        "--codex-xml", $CodexXml,
        "--surge-root", "C:\ProgramData\Surge XT"
    )
    $effectiveManifest = if ($AdapterManifest -eq "repo") { Join-Path $RepoRoot "agent\internal\instruments\adapters\surge-xt.manifest.json" } elseif ($AdapterManifest -eq "none") { "" } else { $AdapterManifest }
    if (-not [string]::IsNullOrWhiteSpace($effectiveManifest)) {
        if (-not (Test-Path -LiteralPath $effectiveManifest -PathType Leaf)) { throw ("adapter manifest missing: " + $effectiveManifest) }
        $driverArgs += @("--adapter-manifest", $effectiveManifest)
    }
    $priorConfirm = [Environment]::GetEnvironmentVariable("VIT_PRESETLIB473_CONFIRM", "Process")
    $env:VIT_PRESETLIB473_CONFIRM = "1"
    try {
        & python @driverArgs
        $driverExit = $LASTEXITCODE
    }
    finally {
        if ($null -eq $priorConfirm) { Remove-Item Env:VIT_PRESETLIB473_CONFIRM -ErrorAction SilentlyContinue } else { $env:VIT_PRESETLIB473_CONFIRM = $priorConfirm }
    }
    Add-Prereq ("driver_exit=" + $driverExit)

    # outcome mapping (AGENTS 8 classes; see header)
    switch ($driverExit) {
        0 { $outcome = "finished" }
        4 { $outcome = "device_defect" }
        2 { $outcome = "env_failure" }
        default { $outcome = "chain_failed" }
    }
}
catch {
    $detail = $_.Exception.Message
    Add-Prereq ("fatal=" + $detail)
    Write-Bad ("fatal: " + $detail)
    if ($outcome -eq "env_failure" -and $detail -notlike "*port*" -and $detail -notlike "*listen*" -and $detail -notlike "*ready*" -and $detail -notlike "*binary*" -and $detail -notlike "*lease*" -and $detail -notlike "*build*" -and $detail -notlike "*missing*") { $outcome = "chain_failed" }
}
finally {
    Write-Step "Teardown (agent, kernel — independent stops; ALL_ZERO proof)"
    if ($agentProcId) { Stop-Process -Id $agentProcId -Force -ErrorAction SilentlyContinue; Add-Prereq ("stopped_agent_pid=" + $agentProcId) }
    if ($kernelProcId) { Stop-Process -Id $kernelProcId -Force -ErrorAction SilentlyContinue; Add-Prereq ("stopped_kernel_pid=" + $kernelProcId) }
    Start-Sleep -Seconds 3
    foreach ($port in 7878, 5555, 5556) {
        if (Get-TcpListener -Port $port) { Add-Prereq ("port_still_busy=" + $port) } else { Add-Prereq ("port_released=" + $port) }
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
    if (-not $RecentsRestoreOk -and ($outcome -eq "finished" -or $outcome -eq "device_defect" -or $outcome -eq "chain_failed")) {
        # Never downgrade an already-classified failure; a finished run with a
        # failed restore is an environment interruption, not a PASS.
        $outcome = "env_failure"
        if ($detail -eq "") { $detail = "recents force-restore failed (berth snapshot discipline)" }
    }

    Add-Prereq ("finished=" + (Get-Date -Format "o"))
    $prereq | Out-File -FilePath $PrereqPath -Encoding utf8

    $report = [ordered]@{
        schema_version     = "run_presetlib473_keys_apply_render_smoke.v1"
        card               = "PRESET-LIB-KEYS-1"
        mode               = $stackModeKind
        run_root           = $RunRoot
        leg                = $Leg
        driver_mode        = $Mode
        limit_per_leg      = $Limit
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
Write-Host ("PRESETLIB473_KEYS_VERDICT " + $outcome + " leg=" + $Leg + " mode=" + $Mode + " driver_exit=" + $driverExit + " recents_restore_ok=" + $RecentsRestoreOk)
switch ($outcome) {
    "finished" { exit 0 }
    "env_failure" { exit 2 }
    default { exit 1 }
}
