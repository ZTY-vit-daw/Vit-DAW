<#
TIMBRE-EAR-GATE-DEVICE-1 (477) real-stack driver (free lane device — the lead
runs it inside a registered PC-RUNTIME-STACK window). Zero-LLM modes over the
REAL stack; the assertion body lives in scripts/timbre_ear_gate_device.py
(this script is the lifecycle owner, a sibling of
run_presetlib473_keys_apply_render_smoke.ps1 / card 473 — pattern functions
and discipline blocks copied VERBATIM there, copy over premature abstraction).

  Mode library (batch preset render, kernel ZMQ): lesson-project fixture
  clone (459 build_fixture via the imported 473 device; drum craft untouched,
  melody segment = MELODY_NOTES v2 22 notes) -> open_project -> live surface
  capture -> vitsrcpreset transcript + plan (459/467 channel; --manifest
  optional) -> typed writes + readback verify -> offline render -> one WAV per
  preset under <artifacts>/ear_gate/library/<slug>.wav -> NON-SILENT/SILENT.
  Mode sweep (single-parameter scan): fixed base .fxp -> per value: fresh
  open -> plan writes -> ONE extra typed write (the sweep value,
  |delta|<=1e-3 readback) -> render -> <artifacts>/ear_gate/sweeps/<param>/
  <value>/render.wav. Sweep param resolution: manifest alias token | raw
  numeric id | control_types token (runtime surface-name match) — see
  coord/runs/TIMBRE-EAR-GATE-DEVICE-1/RECON.md #5.

Stimulus: -Stimulus melody = verbatim 473 reuse (direct build_fixture call,
zero behavior change). -Stimulus sustain = single E4 note (MIDI 64, 4 beats
= 3 s @80bpm, velocity 90), implemented per the 2026-11-23 supervisor
ruling (RECON #9) as a module-attribute override: the device swaps
p473.MELODY_NOTES to its SUSTAIN_NOTES constant around the build_fixture
call and restores it in finally — the 473 files are NEVER modified.
Zero-stack proof: python scripts\timbre_ear_gate_device.py
--self-check-stimulus (asserts melody 22 NOTEs item-by-item identical to
the 473 constant, sustain 1 NOTE p=64 l=4.0 v=90, module constant
restored).

Manifest product: <artifacts>/ear_gate/manifest.json, schema
timbre_ear_gate_manifest.v0 (items[] with id/kind/preset/param/value/stimulus/
wav/render_verdict/class; matrix continues on per-item command_defect, final
exit 4; environment aborts, exit 2).

Stack protocol BEFORE invoking this script (PC-RUNTIME-STACK.md six-step):
clean-check -> register occupancy -> fetch re-read + <=60s re-check -> start
the stack (this script) -> test -> TEARDOWN ALL_ZERO proof + release (this
script's teardown is the safety net).

442 lease parameter surface (STACKLEASE-OWNER-PARAM-1, mirrors card 473):
in REAL stack mode an empty -LeaseOwner fails closed at the ledger gate with
a diagnostic listing the ledger's latest event. -LeaseCard names the card
registered on the latest ledger event (default 477).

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
  success     : exit 0 — driver exit 0 (matrix produced recorded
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
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\run_timbre_ear_gate_smoke.ps1 -DryRun -Mode library -Limit 2
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\run_timbre_ear_gate_smoke.ps1 -DryRun -Mode sweep -BasePreset <fxp> -Param a_env1_attack -Values 0,0.5,1
  # Lead real-stack window (kernel+agent from the worktree):
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\run_timbre_ear_gate_smoke.ps1 `
      -Mode library -Limit 3 `
      -LeaseOwner "<owner registered on the latest PC-RUNTIME-STACK.md event>" `
      -KernelExe D:\Vit_DAW\VitApp\build\VitApp_artefacts\Release\VitApp.exe

Exit codes: 0 finished; 1 functional/device failure; 2 environment; 3 usage.
#>

[CmdletBinding()]
param(
    [string]$RepoRoot = "",
    [string]$RunRoot = "",
    # matrix mode: library (batch preset render) or sweep (single-param scan)
    [ValidateSet("library", "sweep")]
    [string]$Mode = "library",
    # stimulus: melody = verbatim 473 reuse; sustain = single E4 note via
    # module-attribute override (supervisor ruling 2026-11-23, see header)
    [ValidateSet("melody", "sustain")]
    [string]$Stimulus = "melody",
    # library candidates budget
    [int]$Limit = 3,
    # library catalog: "repo" (default 473 surge shortlist) or explicit json path
    [string]$Catalog = "repo",
    # sweep surface
    [string]$BasePreset = "",
    [string]$Param = "",
    [string]$Values = "",
    # device self-test: input validation + plan print, exit 0, ZERO side
    # effects (no dirs, no processes, no HTTP/ZMQ, no lease read)
    [switch]$DryRun,
    # 442 lease surface: empty -LeaseOwner fails closed in REAL stack mode
    [string]$LeaseOwner = "",
    [string]$LeaseCard = "477",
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
# run_presetlib473_keys_apply_render_smoke.ps1 / card 473, itself copied from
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

# Ear-gate sweep param static resolution (read-only manifest probe for the
# DryRun plan print + usage validation; the python device repeats it
# authoritatively at run time). Priority mirrors RECON #5: alias token ->
# raw numeric id -> control_types declared token.
function Resolve-EarGateParam {
    param([string]$Token, [string]$ManifestPath)
    $result = [ordered]@{ Source="unresolved"; ParamId=$null; ControlType=""; Detail="" }
    if ([string]::IsNullOrWhiteSpace($Token)) { return $result }
    if ($Token -match '^\d+$') {
        $result.Source = "raw_param_id"; $result.ParamId = $Token
        $result.Detail = "raw numeric param id passthrough"
        return $result
    }
    if (-not (Test-Path -LiteralPath $ManifestPath -PathType Leaf)) {
        $result.Detail = "manifest missing; static resolution skipped (existence flagged in the plan)"
        return $result
    }
    $m = Get-Content -LiteralPath $ManifestPath -Raw -Encoding UTF8 | ConvertFrom-Json
    $sm = $m.surface_map
    foreach ($p in $sm.aliases.PSObject.Properties) {
        if ($p.Name -ceq $Token) {
            $result.Source = "alias"; $result.ParamId = [string]$p.Value
            $result.Detail = ("manifest alias -> param id " + $p.Value + " (467 manifest-driven channel)")
            return $result
        }
    }
    foreach ($ct in @($sm.control_types)) {
        $pat = [string]$ct.pattern
        if ($pat -ne "" -and ($Token -match $pat)) {
            $result.Source = "control_types"; $result.ControlType = [string]$ct.ct
            $result.Detail = ("declared by control_types pattern [" + $pat + "] ct=" + $ct.ct + "; runtime surface-name match, honest command_defect if unexposed")
            return $result
        }
    }
    $result.Detail = "token not in manifest aliases nor control_types"
    return $result
}

# ----------------------------------------------------------------------------
# paths (no side effects; only string resolution + existence probes)
$RepoRoot = Resolve-RepoRoot -Explicit $RepoRoot
$DriverPy = Join-Path $RepoRoot "scripts\timbre_ear_gate_device.py"
$AgentDir = Join-Path $RepoRoot "agent"
$VitsrcpresetCmd = Join-Path $AgentDir "cmd\vitsrcpreset"
$LessonProject = Join-Path $RepoRoot "coord\runs\SRC-PRESET-AGENT-1\timbre_demo_20261121\lesson_project.xml"
$CatalogPath = if ($Catalog -eq "repo") { Join-Path $RepoRoot "coord\runs\PRESET-LIB-KEYS-1\catalog\surge_keyboard_shortlist.json" } else { $Catalog }
$AdapterManifestPath = if ($AdapterManifest -eq "repo") { Join-Path $RepoRoot "agent\internal\instruments\adapters\surge-xt.manifest.json" } elseif ($AdapterManifest -eq "none") { "" } else { $AdapterManifest }
$SurgePatchesRoot = "C:\ProgramData\Surge XT\patches_factory"
if ([string]::IsNullOrWhiteSpace($KernelExe)) { $KernelExe = "D:\Vit_DAW\VitApp\build\VitApp_artefacts\Release\VitApp.exe" }

# ----------------------------------------------------------------------------
# usage validation (before ANY side effect; exit 3 on violation)
$script:UsageError = ""
if ($Mode -eq "library" -and $Limit -le 0) {
    $script:UsageError = "-Limit must be positive (library candidates budget)"
}
elseif ($Mode -eq "sweep") {
    if ([string]::IsNullOrWhiteSpace($BasePreset)) {
        $script:UsageError = "-Mode sweep requires -BasePreset (base .fxp path)"
    }
    elseif ([string]::IsNullOrWhiteSpace($Param)) {
        $script:UsageError = "-Mode sweep requires -Param (alias token | raw numeric id | control_types token)"
    }
    elseif ([string]::IsNullOrWhiteSpace($Values)) {
        $script:UsageError = "-Mode sweep requires -Values (comma-separated normalized 0..1)"
    }
    else {
        $parsed = 0
        foreach ($t in ($Values -split ",")) {
            $t = $t.Trim()
            if ($t -eq "") { continue }
            $v = 0.0
            if (-not [double]::TryParse($t, [System.Globalization.NumberStyles]::Float, [System.Globalization.CultureInfo]::InvariantCulture, [ref]$v)) {
                $script:UsageError = ("-Values token '" + $t + "' is not a number")
                break
            }
            if ($v -lt 0.0 -or $v -gt 1.0) {
                $script:UsageError = ("-Values token '" + $t + "' outside normalized range [0,1]")
                break
            }
            $parsed++
        }
        if ($script:UsageError -eq "" -and $parsed -eq 0) {
            $script:UsageError = "-Values yielded zero usable tokens"
        }
    }
}
if ($script:UsageError -ne "") {
    Write-Bad ("usage: " + $script:UsageError)
    exit 3
}

# ----------------------------------------------------------------------------
# DryRun: input validation + plan print, ZERO side effects (card self-test
# gate: exit 0; no dirs created, no processes, no HTTP/ZMQ, no lease read,
# no python invocation)
if ($DryRun) {
    Write-Step "DryRun plan (stack NOT started; nothing below will execute)"
    Write-Host ("repo_root            = " + $RepoRoot)
    Write-Host ("device_body          = " + $DriverPy + " exists=" + (Test-Path -LiteralPath $DriverPy -PathType Leaf))
    Write-Host ("vitsrcpreset_cmd     = " + $VitsrcpresetCmd + " exists=" + (Test-Path -LiteralPath $VitsrcpresetCmd))
    Write-Host ("lesson_project       = " + $LessonProject + " exists=" + (Test-Path -LiteralPath $LessonProject -PathType Leaf))
    Write-Host ("catalog              = " + $CatalogPath + " exists=" + (Test-Path -LiteralPath $CatalogPath -PathType Leaf))
    Write-Host ("adapter_manifest     = " + $(if ([string]::IsNullOrWhiteSpace($AdapterManifestPath)) { "<none: aliases-free plan leg>" } else { $AdapterManifestPath }) + " exists=" + $(if ([string]::IsNullOrWhiteSpace($AdapterManifestPath)) { "n/a" } else { (Test-Path -LiteralPath $AdapterManifestPath -PathType Leaf) }))
    Write-Host ("surge_patches (RO)   = " + $SurgePatchesRoot + " exists=" + (Test-Path -LiteralPath $SurgePatchesRoot))
    Write-Host ("mode                 = " + $Mode + " stimulus=" + $Stimulus + " limit=" + $Limit)
    if ($Stimulus -eq "sustain") {
        Write-Host ("stimulus_plan        = sustain: single E4 note (MIDI 64, 4 beats = 3 s @80bpm, velocity 90); p473.MELODY_NOTES module-attribute override around build_fixture, restored in finally; 473 files untouched (ruling RECON #9)")
    } else {
        Write-Host ("stimulus_plan        = melody: verbatim 473 MELODY_NOTES v2 22-note segment (direct build_fixture call)")
    }
    Write-Host ("render_scope         = solo_target (fixture XML post-processed to keep only the stimulus-clip track; drum track + every other track removed BEFORE open_project; RECON #10)")
    Write-Host ("master_plugins_plan  = start_render use_master_plugins=false (bus FX off); non-built-in fx on the target track deleted at runtime (manifest removed_fx); pre-render one-sounding-track assertion stops with command_defect and no render on failure")
    Write-Host ("skip_build           = " + $SkipBuild)
    Write-Host ("kernel_exe           = " + $KernelExe + " exists=" + (Test-Path -LiteralPath $KernelExe -PathType Leaf))
    Write-Host ("agent_bin            = " + $(if ([string]::IsNullOrWhiteSpace($AgentBin)) { "<RunRoot>\bin\VitAgent.timbreeargate.exe (built unless -SkipBuild)" } else { $AgentBin }))
    Write-Host ("berth_form           = kernel+agent (466/468/452/472/473 precedent; no leg consumes the Godot face)")
    Write-Host ("lease_gate           = 442 fail-closed: -LeaseOwner must match the latest PC-RUNTIME-STACK.md event, -LeaseCard=" + $LeaseCard)
    Write-Host ("ports_plan           = 7878 (agent HTTP) / 5555 (kernel ZMQ REQ) / 5556 (kernel ZMQ SUB) free")
    Write-Host ("recents_plan         = snapshot before kernel start; teardown force-restore + sha256 proof; VIT_DAW_USER_CONFIG_DIR 351 isolation")
    Write-Host ("vendor_files_plan    = READ-ONLY (Surge factory fxp never written; AGENTS 10)")
    Write-Host ("llm_budget           = 0 (kernel ZMQ + vitsrcpreset CLI only; no chat goal)")
    Write-Host ""
    if ($Mode -eq "library") {
        Write-Host "library plan:"
        Write-Host ("  catalog presets (header_ok) -> per preset: fixture (473 build_fixture reuse, melody refill) -> open_project -> live surface -> vitsrcpreset transcript+plan -> typed writes + readback -> render")
        Write-Host ("  products: <RunRoot>\driver\ear_gate\library\<preset_slug>.wav + ear_gate\manifest.json (timbre_ear_gate_manifest.v0)")
    }
    else {
        $paramResolution = Resolve-EarGateParam -Token $Param -ManifestPath $AdapterManifestPath
        Write-Host "sweep plan:"
        Write-Host ("  base_preset          = " + $BasePreset + " exists=" + (Test-Path -LiteralPath $BasePreset -PathType Leaf))
        Write-Host ("  param                = " + $Param + " source=" + $paramResolution.Source + " param_id=" + $(if ($null -eq $paramResolution.ParamId) { "<runtime>" } else { $paramResolution.ParamId }))
        Write-Host ("  param_detail         = " + $paramResolution.Detail)
        Write-Host ("  values               = " + $Values)
        Write-Host ("  per value: fresh open_project (base preset plan writes) -> ONE extra typed write (sweep value, |delta|<=1e-3 readback) -> render")
        Write-Host ("  products: <RunRoot>\driver\ear_gate\sweeps\<param>\<value>\render.wav + ear_gate\manifest.json (timbre_ear_gate_manifest.v0)")
        $manifestExists = (-not [string]::IsNullOrWhiteSpace($AdapterManifestPath)) -and (Test-Path -LiteralPath $AdapterManifestPath -PathType Leaf)
        if ($manifestExists -and $paramResolution.Source -eq "unresolved") {
            Write-Bad "usage: -Param is not resolvable against the existing adapter manifest (alias token, raw numeric id, or control_types token expected)"
            exit 3
        }
    }
    Write-Host ""
    Write-Host "driver invocation plan:"
    Write-Host ("  python " + $DriverPy + " --mode " + $Mode + " --stimulus " + $Stimulus + " --kernel-zmq tcp://127.0.0.1:5555 --artifacts-dir <RunRoot>\driver" + $(if ($Mode -eq "library") { " --catalog " + $CatalogPath + " --limit " + $Limit } else { " --base-preset " + $BasePreset + " --param " + $Param + " --values " + $Values }) + " --vitsrcpreset-exe <RunRoot>\bin\vitsrcpreset.exe")
    Write-Host ""
    Write-Ok "DryRun OK (parameter surface valid; exit 0; stack NOT started)"
    exit 0
}

# ----------------------------------------------------------------------------
# REAL run
if ([string]::IsNullOrWhiteSpace($RunRoot)) {
    $RunRoot = Join-Path $RepoRoot ("coord\runs\TIMBRE-EAR-GATE-DEVICE-1\run_" + (Get-Date -Format "yyyyMMdd_HHmmss"))
}
New-Item -ItemType Directory -Force -Path $RunRoot | Out-Null
$RunRoot = (Resolve-Path -LiteralPath $RunRoot).Path
$DriverArtifacts = Join-Path $RunRoot "driver"
New-Item -ItemType Directory -Force -Path $DriverArtifacts | Out-Null
$UserConfigIsolationDir = Join-Path $RunRoot "user_config"
New-Item -ItemType Directory -Force -Path $UserConfigIsolationDir | Out-Null
$AgentDrafts = Join-Path $RunRoot "agent_drafts"
New-Item -ItemType Directory -Force -Path $AgentDrafts | Out-Null
if ([string]::IsNullOrWhiteSpace($AgentBin)) { $AgentBin = Join-Path $RunRoot "bin\VitAgent.timbreeargate.exe" }
$VitsrcpresetBin = Join-Path $RunRoot "bin\vitsrcpreset.exe"
$AgentLog = Join-Path $RunRoot "agent_last.log"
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
# 崩溃（473 首跑发现，装置侧修复）。改名隔离。
$stackModeKind = "real"

try {
    Add-Prereq ("mode=" + $stackModeKind)
    Add-Prereq ("run_root=" + $RunRoot)
    Add-Prereq ("head=" + (& git -C $RepoRoot rev-parse HEAD))
    Add-Prereq ("git_status=" + ((& git -C $RepoRoot status --short) -join " ; "))
    Add-Prereq ("matrix_mode=" + $Mode)
    Add-Prereq ("stimulus=" + $Stimulus)
    Add-Prereq ("limit=" + $Limit)
    Add-Prereq ("catalog=" + $CatalogPath)
    if ($Mode -eq "sweep") {
        Add-Prereq ("base_preset=" + $BasePreset)
        Add-Prereq ("param=" + $Param)
        Add-Prereq ("values=" + $Values)
    }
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
    if ($Mode -eq "library") {
        if (-not (Test-Path -LiteralPath $CatalogPath -PathType Leaf)) { throw ("catalog missing: " + $CatalogPath) }
    }
    else {
        if (-not (Test-Path -LiteralPath $BasePreset -PathType Leaf)) { throw ("base preset missing: " + $BasePreset) }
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
    Write-Step ("Run the ear-gate driver (Mode " + $Mode + " stimulus " + $Stimulus + "; zero LLM; VIT_TIMBRE_EAR_GATE_CONFIRM=1 child-scoped)")
    $driverArgs = @(
        $DriverPy,
        "--mode", $Mode,
        "--stimulus", $Stimulus,
        "--kernel-zmq", "tcp://127.0.0.1:5555",
        "--artifacts-dir", $DriverArtifacts,
        "--vitsrcpreset-exe", $VitsrcpresetBin,
        "--lesson-project", $LessonProject,
        "--surge-root", "C:\ProgramData\Surge XT"
    )
    if ($Mode -eq "library") {
        $driverArgs += @("--catalog", $CatalogPath, "--limit", [string]$Limit)
    }
    else {
        $driverArgs += @("--base-preset", $BasePreset, "--param", $Param, "--values", $Values)
    }
    $effectiveManifest = if ($AdapterManifest -eq "repo") { Join-Path $RepoRoot "agent\internal\instruments\adapters\surge-xt.manifest.json" } elseif ($AdapterManifest -eq "none") { "" } else { $AdapterManifest }
    if (-not [string]::IsNullOrWhiteSpace($effectiveManifest)) {
        if (-not (Test-Path -LiteralPath $effectiveManifest -PathType Leaf)) { throw ("adapter manifest missing: " + $effectiveManifest) }
        $driverArgs += @("--adapter-manifest", $effectiveManifest)
    }
    $priorConfirm = [Environment]::GetEnvironmentVariable("VIT_TIMBRE_EAR_GATE_CONFIRM", "Process")
    $env:VIT_TIMBRE_EAR_GATE_CONFIRM = "1"
    try {
        & python @driverArgs
        $driverExit = $LASTEXITCODE
    }
    finally {
        if ($null -eq $priorConfirm) { Remove-Item Env:VIT_TIMBRE_EAR_GATE_CONFIRM -ErrorAction SilentlyContinue } else { $env:VIT_TIMBRE_EAR_GATE_CONFIRM = $priorConfirm }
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
        schema_version     = "run_timbre_ear_gate_smoke.v1"
        card               = "TIMBRE-EAR-GATE-DEVICE-1"
        mode               = $stackModeKind
        run_root           = $RunRoot
        matrix_mode        = $Mode
        stimulus           = $Stimulus
        limit              = $Limit
        catalog            = $CatalogPath
        base_preset        = $BasePreset
        param              = $Param
        values             = $Values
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
Write-Host ("TIMBREEARGATE_VERDICT " + $outcome + " mode=" + $Mode + " stimulus=" + $Stimulus + " driver_exit=" + $driverExit + " recents_restore_ok=" + $RecentsRestoreOk)
switch ($outcome) {
    "finished" { exit 0 }
    "env_failure" { exit 2 }
    default { exit 1 }
}
