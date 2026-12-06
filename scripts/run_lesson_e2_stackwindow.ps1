<#
LESSON-E2-STACKWINDOW-1 (532) real-stack journey lifecycle owner: the whole
simulated lesson walked on the REAL stack (kernel + agent berth, no Godot —
same berth form as the 527 device). Zero-LLM; the assertion body lives in
scripts/lesson_e2_stackwindow.py (this script never asserts — it owns the
stack lifecycle). SIBLING of run_lesson_finalversion_stackleg.ps1 (527;
pattern functions copied verbatim, the 527 device is NOT modified).

Berth form (532 card): KERNEL + AGENT. The journey needs the production agent
HTTP faces (/agent/lesson/*, /agent/invoke) and the kernel ZMQ face (project
creation, note writing, track/clip ledger). Godot/UI is excluded: the webui
DOM/A4 window-close legs are a separate leg (deferred in the driver report).

Journey (driver body, zero LLM):
  create   new_project -> save_as (run projects/ dir) -> kernel identity
           (project_uuid + project_path from the same get_project_state reply)
  A0       lesson/state exists=false (A13 empty view, no file created)
  A1       lesson/start -> four lesson tracks added+muted on the real kernel
  A5       set_click two-state read-back: /agent/invoke receipt + agent
           music_context (529 passthrough) == kernel music_context (528);
           set_tempo same three-way equality
  S7       the click-enabled knowledge step View.click_enabled=true AND kernel
           click on after entering it (609-A: the gate step is whichever step
           the engine marks click_enabled)
  journey  609-A state/document driven: opening -> first knowledge wrong chain
           (hint -> highlight -> equivalent correct) -> remaining knowledge ->
           listen-only -> the four practice1 two-steps -> practice2 ornament ->
           practice3 三十里铺 (paper-case artifacts) -> versions
           (prepare+status+preference) -> closing (close+summary). Step ids
           come from /agent/lesson/state steps[] + the lesson document; the
           device carries no hardcoded roster.
  A3       material audition (lesson's own teach wav, 510 bridge) leaves the
           kernel track/clip projection byte-identical
  A6       teardown ledger: no render tracks left; lesson tracks present

LLM leg (535 LESSON-LLM-LOOP-REALSTACK, -LlmLeg): the zero-LLM journey is
REPLACED by the real-LLM teaching-loop leg (scripts/lesson_e2_stackwindow.py
--llm-leg). The scripted student talks to POST /agent/chat; each turn records
reply/typed_events/tool-call items (/agent/events) and engine steps/events
(/agent/lesson/state); consent must produce lesson.enter_quiz + teach->main +
question_presented within one turn; one wrong + one correct answer are simulated
through /agent/lesson/submit_answer and the agent feedback is checked against
the engine receipt. Failure classes: llm_behavior / tool_error / panel_sync /
environment. DOM/CDP panel phase + console errors stay DEFERRED (report lists
them; never recorded as pass). LLM budget: 3 runs x 5 scripted student turns
(the card allows <=9 runs; -LlmRuns overrides, cap 9).

Stack protocol BEFORE invoking (PC-RUNTIME-STACK.md six-step): clean-check ->
register occupancy (owner + card 532/535) -> push + re-read + <=60s re-check ->
run this script -> TEARDOWN ALL_ZERO proof + release.

442 lease gate (verbatim 527 copy): REAL mode requires -LeaseOwner matching the
latest local PC-RUNTIME-STACK.md event naming the card (-LeaseCard default 532;
pass -LeaseCard 535 for the LLM leg); empty owner fails closed with the ledger's
latest event in the diagnostic.

Recents discipline (AGENTS §10, RECENTS-HYGIENE-1 裁定 b 案; verbatim 527):
BEFORE kernel start %APPDATA%\Vit-DAW\global_project_config.json is snapshotted
(recents.before.json + sha256 in the run stamp dir) -> teardown FORCE-restores
it and proves hash identity; restore failure = environment interruption, run
exits non-zero, never silent. 351 structural isolation
(VIT_DAW_USER_CONFIG_DIR into the run dir) is the primary guard, the snapshot
is the old-kernel兜底.

Agent binary: -AgentExe must contain the 532/535-era changes (AGENTS §9
-SkipBuild discipline: record mtime+sha256 in prereq). The agent is started with
VIT_AGENT_HTTP_ADDR bound to 127.0.0.1:<AgentPort> (default 7878) and VSP hub
registration disabled; kernel ZMQ endpoints stay 5555/5556 defaults. Lesson
content (bank/corpus/seed manifest) resolves from the repo via the agent's own
default path anchors (executable dir walk-up; no env needed). The LLM leg needs
the agent's real-LLM credentials/network; missing credentials = environment
interruption (card §停止条件).

Probabilistic-run protocol (AGENTS §8, declared before execution):
  runs       : 1 full attempt (budget 2 attempts total). One rebuild
               re-attempt ONLY for a classified environment interruption
               (port busy / kernel or agent start failure), never a blind
               rerun of a defect outcome.
  LLM budget : ZERO for the default journey (kernel ZMQ + agent HTTP only; no
               chat goal). -LlmLeg: 3 runs x 5 scripted student turns = 15
               model turns (card cap 9 runs; same-failure-shape-twice stop-loss
               implemented in the leg and recorded in lesson_e2_llm_report.json).
  success    : exit 0 — default journey: driver exit 0 (A0/A1/A2/A3/A5/A6 +
               journey green) and recents restore proven; -LlmLeg: all runs
               green (3/3 PASS) and recents restore proven.
  fail classes:
    environment_interrupt  ports busy, kernel/agent start failure, ZMQ/HTTP
                           transport, LLM timeout/network, recents restore
                           failure (driver exit 2)
    lesson_defect          preset/grade/practice/versions/save/audition defect
                           on a healthy stack (driver exit 4 -> ps1 exit 1);
                           -LlmLeg additionally llm_behavior / tool_error /
                           panel_sync
  stop-loss  : same-shape failure twice across runs at the same
               deterministic breakpoint -> stop, keep artifacts, escalate.

# 620 LESSON-DEVICE-AUDITION-PROBE-1 (-AuditionRefs): OPTIONAL course-audition
# leg on the SAME zero-LLM berth. Default empty = leg OFF and every existing
# 21-step behavior/assertion/log line is unchanged. When set, the ps1:
#   - starts the kernel with VIT309_RTLEVEL=1 (log-only realtime level tap;
#     restored after start like the other kernel env), resolves the kernel log
#     from the kernel binary tree (<VitApp root>/Workspace/Logs, newest
#     VitHeadlessServer*.log; -KernelLog overrides) and the driver passes the
#     per-run evidence through;
#   - after the journey reached its -StopAfter stop point (or completed) the
#     driver runs the production course-audition endpoints per ref:
#     play_ref (200 / playing / daw_track / track / no wav asset / window>0 /
#     613-D soundfont_loaded + program_name_sample not `Preset N` + piano 0/2 vs
#     `rhythm-*` bank 128 / preset 16 Power drum family match) -> status_ref -> stop_ref (stopped),
#     with RTLEVEL non-silence from the kernel log and the 608 zero-wav-face
#    口径 (zero *_material request, zero start_render). Per-ref evidence lands
#     in <run_stamp_dir>/audition-refs/<ref>.json (+ summary.json); any failed
#     condition = device non-zero exit.
#   Usage (612 weak-beat refs / 613-D timbre refs):
#     ... -StopAfter <step_id> -AuditionRefs "pitch-large-leap-v2,contour-smooth-v2,contour-wave-v2"
#     ... -StopAfter <step_id> -AuditionRefs "pitch-repeat-v2,rhythm-even"
#   -AuditionRefs only applies to the default zero-LLM journey (usage error
#   with -LlmLeg/-PersonaLeg); the agent binary must contain 613-D (soundfont
#   diagnostics) and the kernel must contain the 528/RTLEVEL changes.

Usage:
  # Device self-test (no stack, no side effects; exit 0 expected):
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\run_lesson_e2_stackwindow.ps1 -DryRun
  # Lead leg (registered window; kernel+agent from registered binaries):
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\run_lesson_e2_stackwindow.ps1 `
      -LeaseOwner "<owner on the latest PC-RUNTIME-STACK.md event>" `
      [-KernelExe D:\Vit_DAW\VitApp\build\VitApp_artefacts\Release\VitApp.exe] `
      [-AgentExe D:\Vit_DAW\agent\bin\VitAgent.exe] `
      [-StopAfter <step_id>] (debug knob: stop the journey after a step) `
      [-AuditionRefs "ref1,ref2"] [-KernelLog <kernel log>]
  # 620 course-audition probe leg (additive; see the block above):
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\run_lesson_e2_stackwindow.ps1 `
      -LeaseOwner "<owner>" -AgentExe <agent with 613-D> `
      -StopAfter s14 -AuditionRefs "pitch-repeat-v2,rhythm-even"
  # 535 real-LLM teaching-loop leg (same berth; LLM credentials required):
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\run_lesson_e2_stackwindow.ps1 `
      -LeaseOwner "<owner>" -LeaseCard 535 -LlmLeg `
      [-LlmRuns 3] [-LlmTargetSteps "<ids>"] (empty = driver default: the
      course document's first three knowledge steps) [-LlmTurnTimeout 480]

Exit codes: 0 finished; 1 defect (read lesson_e2_report.json /
lesson_e2_llm_report.json); 2 environment; 3 usage.
#>
[CmdletBinding()]
param(
    [string]$RepoRoot = "",
    [string]$RunRoot = "",
    [switch]$DryRun,
    [string]$LeaseOwner = "",
    [string]$LeaseCard = "532",
    [string]$KernelExe = "",
    [string]$AgentExe = "",
    [int]$AgentPort = 7878,
    [int]$WaitSeconds = 60,
    [int]$KernelDwellSeconds = 5,
    [string]$StopAfter = "",
    [switch]$StopBeforeClose,
    # ---- 552 zero-LLM journey document binding ----------------------------
    [string]$Document = "",
    # ---- 620 optional course-audition probe leg ---------------------------
    [string]$AuditionRefs = "",
    [string]$KernelLog = "",
    [double]$RTLevelThresholdDb = -60.0,
    [double]$RTLevelWaitSeconds = 15.0,
    # ---- 535 real-LLM teaching-loop leg ----------------------------------
    [switch]$LlmLeg,
    [int]$LlmRuns = 3,
    [string]$LlmTargetSteps = "",
    [double]$LlmTurnTimeout = 480,
    [int]$LlmPollTimeout = 10,
    [string]$LlmDocument = "",
    # ---- 537 persona leg (LEGAME-PERSONA-1 真栈腿装置) --------------------
    [switch]$PersonaLeg,
    [switch]$PersonaOpener,
    [switch]$PersonaLLMQuestion,
    [double]$PersonaTurnTimeout = 480,
    [string]$PersonaDocument = ""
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

# 620 optional course-audition leg helpers (pure; ZERO side effects).
# Refs are comma/semicolon separated, trimmed and lower-cased (catalog keys are
# lower-case; the driver's parse_audition_refs applies the same rule). Empty =
# the leg is off.
function Normalize-AuditionRefs {
    param([string]$Raw)
    $refs = @()
    foreach ($part in ($Raw -split '[,;]')) {
        $ref = $part.Trim().ToLowerInvariant()
        if ($ref -ne "" -and ($refs -notcontains $ref)) { $refs += $ref }
    }
    return $refs
}

# The kernel writes its logger under <VitApp project root>/Workspace/Logs
# (VitPaths.h getWorkspaceDirectory climbs from the working directory; the
# device starts the kernel with the kernel binary's parent as cwd). Resolve the
# root from the binary path exactly like the production path resolution.
function Get-VitAppRootForExe {
    param([string]$ExePath)
    if ([string]::IsNullOrWhiteSpace($ExePath)) { return "" }
    $dir = Split-Path -Parent $ExePath
    while (-not [string]::IsNullOrEmpty($dir)) {
        $cmake = Join-Path $dir "CMakeLists.txt"
        $src = Join-Path $dir "Source"
        if ((Test-Path -LiteralPath $cmake -PathType Leaf) -and (Test-Path -LiteralPath $src -PathType Container)) {
            return $dir
        }
        $parent = Split-Path -Parent $dir
        if ([string]::IsNullOrEmpty($parent) -or $parent -eq $dir) { break }
        $dir = $parent
    }
    return ""
}

function Resolve-AuditionKernelLog {
    param([string]$Explicit, [string]$KernelExe, [string]$RepoRoot, [int]$TimeoutSeconds = 30)
    if (-not [string]::IsNullOrWhiteSpace($Explicit)) {
        if (Test-Path -LiteralPath $Explicit -PathType Leaf) {
            return (Resolve-Path -LiteralPath $Explicit).Path
        }
        throw ("audition kernel log not found: " + $Explicit + " (kernel must run with VIT309_RTLEVEL=1)")
    }
    $logDirs = @()
    $vitRoot = Get-VitAppRootForExe -ExePath $KernelExe
    if ($vitRoot -ne "") { $logDirs += (Join-Path (Join-Path $vitRoot "Workspace") "Logs") }
    $logDirs += (Join-Path (Join-Path $RepoRoot "VitApp") "Workspace\Logs")
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    while ((Get-Date) -lt $deadline) {
        foreach ($dir in $logDirs) {
            if (-not (Test-Path -LiteralPath $dir -PathType Container)) { continue }
            $candidate = Get-ChildItem -LiteralPath $dir -Filter "VitHeadlessServer*.log" -File -ErrorAction SilentlyContinue |
                Sort-Object -Property LastWriteTime -Descending | Select-Object -First 1
            if ($null -ne $candidate) { return $candidate.FullName }
        }
        Start-Sleep -Milliseconds 500
    }
    throw ("audition leg kernel log (VIT309_RTLEVEL tap) not found; searched: " + ($logDirs -join " ; ") +
        " (pass -KernelLog; the kernel must run with VIT309_RTLEVEL=1)")
}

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
$AuditionRefList = @(Normalize-AuditionRefs -Raw $AuditionRefs)
if ([string]::IsNullOrWhiteSpace($AgentExe) -and -not $DryRun) {
    $script:UsageError = "-AgentExe is required in REAL mode (agent binary must contain the 532/535-era changes; AGENTS §9 skip-build discipline)"
}
if ($LlmLeg -and ($LlmRuns -lt 1 -or $LlmRuns -gt 9)) {
    $script:UsageError = "-LlmRuns must be 1..9 (535 card §跑前口径: cumulative budget <=9 runs)"
}
# 609-A: empty -LlmTargetSteps = driver default (the course document's first
# three knowledge steps, resolved state/document side); explicit values are
# validated by the driver against the resolved roster (fail-fast, same shape).
if ($PersonaLeg -and $LlmLeg) {
    $script:UsageError = "-PersonaLeg and -LlmLeg are mutually exclusive (one driver mode per run)"
}
# 620: the optional course-audition leg only rides the default zero-LLM
# journey (the LLM/persona legs replace it); -KernelLog is its evidence path.
if ($AuditionRefList.Count -gt 0 -and ($LlmLeg -or $PersonaLeg)) {
    $script:UsageError = "-AuditionRefs only applies to the default zero-LLM journey (not -LlmLeg/-PersonaLeg)"
}
if ($AuditionRefList.Count -eq 0 -and -not [string]::IsNullOrWhiteSpace($KernelLog)) {
    $script:UsageError = "-KernelLog only applies with a non-empty -AuditionRefs (620 audition leg evidence)"
}
if ($script:UsageError -ne "") {
    Write-Bad ("usage: " + $script:UsageError)
    exit 3
}

$RepoRoot = Resolve-RepoRoot -Explicit $RepoRoot
$DriverPy = Join-Path $RepoRoot "scripts\lesson_e2_stackwindow.py"
$CardDir = Join-Path $RepoRoot "coord\runs\LESSON-E2-STACKWINDOW-1"
# 552: the zero-LLM journey binds the lesson document after create so -StopAfter
# hand-test packages carry binding.json (LESSON-EDIT-BASELINE-1 incident). Empty
# -Document falls back to the same default document the LLM/persona legs use.
$ZeroLlmDocument = $Document
if ([string]::IsNullOrWhiteSpace($ZeroLlmDocument)) {
    $ZeroLlmDocument = "coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml"
}
$ZeroLlmDocumentPath = Join-Path $RepoRoot $ZeroLlmDocument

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
    Write-Host ("stop_after           = " + $(if ($StopAfter) { $StopAfter } else { "none (full journey)" }))
    if ($LlmLeg) {
        $llmLlmDocument = $(if ($LlmDocument) { $LlmDocument } else { "coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml (缺省)" })
        Write-Host ("mode                 = --llm-leg (535 real-LLM teaching loop; zero-LLM journey NOT run)")
        Write-Host ("llm_runs             = " + $LlmRuns + "  target_steps=" + $(if ([string]::IsNullOrWhiteSpace($LlmTargetSteps)) { "(driver default: course document's first three knowledge steps)" } else { $LlmTargetSteps }))
        Write-Host ("llm_turn_timeout     = " + $LlmTurnTimeout + "s  poll_timeout=" + $LlmPollTimeout + "s")
        Write-Host ("llm_document         = " + $llmLlmDocument)
        Write-Host ("llm_project_creation = POST /agent/lesson/document/create (新建乐局新路径; kernel new_project+save_as seam)")
        Write-Host ("llm_budget           = " + ($LlmRuns * 5) + " scripted student turns (" + $LlmRuns + " runs x 5 turns: 2 free + consent + 2 feedback)")
        Write-Host ("llm_failure_classes  = llm_behavior / tool_error / panel_sync / environment (same shape twice -> stop-loss)")
        Write-Host ("llm_render           = VIT_AGENT_PROMPT_RENDER_PATH=<run>/agent_prompt_render.jsonl (披露解析记录面，不判)")
        Write-Host ("llm_deferred         = panel DOM/CDP phase + console errors (待真栈窗口补；本腿不冒充覆盖)")
    }
    elseif ($PersonaLeg) {
        $personaDocumentPlan = $(if ($PersonaDocument) { $PersonaDocument } else { "coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml (缺省)" })
        Write-Host ("mode                 = --persona-leg (537 persona journeys; zero-LLM journey NOT run)")
        Write-Host ("persona_journeys     = speak_all / two_questions / clarify / control_direct (each creates its own lesson project)")
        Write-Host ("persona_turn_timeout = " + $PersonaTurnTimeout + "s")
        Write-Host ("persona_document     = " + $personaDocumentPlan)
        Write-Host ("persona_opener       = " + $(if ($PersonaOpener) { "on (VIT_LESSON_LLM_OPENER=1 + DEBUG; enter_step receipt.opener 取证)" } else { "off (如实记录，不判)" }))
        Write-Host ("persona_llm_question = " + $(if ($PersonaLLMQuestion) { "on (VIT_LESSON_PERSONA_LLM=1；问句可现场组织，只记问题数)" } else { "off (预设问句；如实记录)" }))
        Write-Host ("persona_render       = VIT_AGENT_PROMPT_RENDER_PATH=<run>/agent_prompt_render.jsonl (披露解析记录面，不判)")
        Write-Host ("persona_hard_asserts = 画像落盘内容 / 问题条数(<=3) / 进度只启动一次 / 工程隔离；措辞不判")
        Write-Host ("persona_deferred     = webui DOM 呈现 + console 错误 + 模型措辞质量（无 VitShell/浏览器；不冒充覆盖）")
    }
    else {
        Write-Host ("llm_budget           = 0 (kernel ZMQ + agent HTTP only; no chat goal)")
        Write-Host ("llm_leg              = off (use -LlmLeg for the 535 real-LLM teaching-loop leg)")
        Write-Host ("document_binding     = POST /agent/lesson/document/load after create (552; A0b_document_bound) doc=" + $ZeroLlmDocument + " exists=" + (Test-Path -LiteralPath $ZeroLlmDocumentPath -PathType Leaf))
        # 620: printed ONLY when -AuditionRefs is non-empty, so the default
        # (no-ref) DryRun output is item-for-item identical to the pre-620 device.
        if ($AuditionRefList.Count -gt 0) {
            Write-Host ("audition_refs        = " + ($AuditionRefList -join ",") + " (620 课程试听腿: play_ref/status_ref/stop_ref + 613-D 音色诊断 + 内核 RTLEVEL)")
            Write-Host ("audition_kernel_log  = " + $(if (-not [string]::IsNullOrWhiteSpace($KernelLog)) { $KernelLog } else { "auto: <kernel VitApp root>\Workspace\Logs newest VitHeadlessServer*.log" }))
            Write-Host ("audition_rtlevel     = kernel started with VIT309_RTLEVEL=1; threshold " + $RTLevelThresholdDb + " dB; wait " + $RTLevelWaitSeconds + " s")
            Write-Host ("audition_evidence    = <run_stamp_dir>/audition-refs/<ref>.json + summary.json; any failed condition -> device exit non-zero")
        }
    }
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

# Workspace config snapshot (AGENTS §10): the kernel rewrites its Workspace
# Settings.xml / default_project.xml on start/save (RECENTS-HYGIENE-1 sibling
# leak face; the 527 leg left default_project.xml rewritten at 2026-11-26
# 11:18). Both are tracked files, so snapshot + force-restore + hash proof
# keeps a run from leaving new drift behind.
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
$agentProcId = $null
$leaseVerdict = $null
$outcome = "env_failure"
$driverExit = $null
$detail = ""
$RecentsRestoreOk = $false
$ResolvedAuditionKernelLog = ""

try {
    Add-Prereq ("mode=real")
    Add-Prereq ("card=" + $(if ($LlmLeg) { "535 LESSON-LLM-LOOP-REALSTACK (llm leg)" } elseif ($PersonaLeg) { "537 LEGAME-PERSONA-1 (persona leg)" } else { "532 LESSON-E2-STACKWINDOW-1" }))
    Add-Prereq ("run_root=" + $RunRoot)
    Add-Prereq ("run_stamp_dir=" + $RunStampDir)
    Add-Prereq ("head=" + (& git -C $RepoRoot rev-parse HEAD))
    Add-Prereq ("git_status=" + ((& git -C $RepoRoot status --short) -join " ; "))
    Add-Prereq ("stop_after=" + $(if ($StopAfter) { $StopAfter } else { "none" }))
    if ($AuditionRefList.Count -gt 0) {
        # 620 ADDITIVE leg: these prereq lines appear only when refs were passed,
        # so a default (no-ref) run's prereq.txt is item-for-item unchanged.
        Add-Prereq ("audition_leg=on card=620-LESSON-DEVICE-AUDITION-PROBE-1")
        Add-Prereq ("audition_refs=" + ($AuditionRefList -join ","))
        Add-Prereq ("audition_kernel_log=" + $(if (-not [string]::IsNullOrWhiteSpace($KernelLog)) { $KernelLog } else { "auto(newest VitHeadlessServer*.log under <kernel VitApp root>\Workspace\Logs)" }))
        Add-Prereq ("audition_rtlevel=VIT309_RTLEVEL=1 kernel tap; threshold " + $RTLevelThresholdDb + " dB; wait " + $RTLevelWaitSeconds + " s")
        Add-Prereq ("audition_asserts=200/playing/daw_track/track_id/produces_audio_asset=false/window>0/613-D soundfont+family/RTLEVEL non-silent/status_ref/stop_ref=stopped/zero *_material/zero start_render")
    }
    if ($LlmLeg) {
        Add-Prereq ("llm_leg=on runs=" + $LlmRuns + " target_steps=" + $LlmTargetSteps)
        Add-Prereq ("llm_turn_timeout_s=" + $LlmTurnTimeout + " poll_timeout_s=" + $LlmPollTimeout)
        Add-Prereq ("llm_document=" + $(if ($LlmDocument) { $LlmDocument } else { "default(coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml)" }))
        Add-Prereq ("llm_budget_scripted_turns=" + ($LlmRuns * 5))
        Add-Prereq ("llm_render=" + "VIT_AGENT_PROMPT_RENDER_PATH=<run>/agent_prompt_render.jsonl (disclosure recorded, not judged)")
        Add-Prereq ("llm_deferred=" + "DOM/CDP panel phase + console errors (real window TODO)")
    }
    if (-not $LlmLeg -and -not $PersonaLeg) {
        Add-Prereq ("document_binding=" + $ZeroLlmDocument + " (POST /agent/lesson/document/load after create; 552 A0b_document_bound)")
    }
    if ($PersonaLeg) {
        Add-Prereq ("persona_leg=on journeys=speak_all/two_questions/clarify/control_direct (each creates its own project)")
        Add-Prereq ("persona_turn_timeout_s=" + $PersonaTurnTimeout)
        Add-Prereq ("persona_document=" + $(if ($PersonaDocument) { $PersonaDocument } else { "default(coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml)" }))
        Add-Prereq ("persona_opener_switch=" + $(if ($PersonaOpener) { "on" } else { "off" }))
        Add-Prereq ("persona_llm_switch=" + $(if ($PersonaLLMQuestion) { "on" } else { "off" }))
        Add-Prereq ("persona_render=" + "VIT_AGENT_PROMPT_RENDER_PATH=<run>/agent_prompt_render.jsonl (disclosure recorded, not judged)")
        Add-Prereq ("persona_hard_asserts=" + "persona store / question caps(<=3) / start-once / project isolation; wording recorded only")
        Add-Prereq ("persona_deferred=" + "webui DOM face + console errors + model wording (no VitShell/browser in this leg)")
    }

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
    # 620: only the optional audition leg turns on the VIT309 realtime level tap
    # (log-only, no behavior change); a default run leaves the env untouched.
    $priorRtLevel = [Environment]::GetEnvironmentVariable("VIT309_RTLEVEL", "Process")
    $env:VIT_HISTORY_DRAFT_ROOT = $AgentDrafts
    $env:VIT_DAW_DEV_ROOT = $RepoRoot
    $env:VIT_DAW_USER_CONFIG_DIR = $UserConfigIsolationDir
    if ($AuditionRefList.Count -gt 0) {
        $env:VIT309_RTLEVEL = "1"
        Add-Prereq ("kernel_env_rtlevel=VIT309_RTLEVEL=1 (620 audition leg log-only tap)")
    }
    try {
        $kernelProc = Start-Process -FilePath $KernelExe -WorkingDirectory (Split-Path -Parent $KernelExe) -WindowStyle Hidden -PassThru
    }
    finally {
        if ($null -eq $priorDraftRoot) { Remove-Item Env:VIT_HISTORY_DRAFT_ROOT -ErrorAction SilentlyContinue } else { $env:VIT_HISTORY_DRAFT_ROOT = $priorDraftRoot }
        if ($null -eq $priorDevRoot) { Remove-Item Env:VIT_DAW_DEV_ROOT -ErrorAction SilentlyContinue } else { $env:VIT_DAW_DEV_ROOT = $priorDevRoot }
        if ($null -eq $priorUserConfig) { Remove-Item Env:VIT_DAW_USER_CONFIG_DIR -ErrorAction SilentlyContinue } else { $env:VIT_DAW_USER_CONFIG_DIR = $priorUserConfig }
        if ($null -eq $priorRtLevel) { Remove-Item Env:VIT309_RTLEVEL -ErrorAction SilentlyContinue } else { $env:VIT309_RTLEVEL = $priorRtLevel }
    }
    $kernelProcId = $kernelProc.Id
    Add-Prereq ("kernel_pid=" + $kernelProcId)
    if (-not (Wait-PortListen -Port 5555 -TimeoutSeconds $WaitSeconds)) { throw "kernel ZMQ REQ port 5555 did not listen" }
    Write-Ok ("kernel up, pid=" + $kernelProcId)

    if ($AuditionRefList.Count -gt 0) {
        Write-Step "Resolve kernel RTLEVEL log for the 620 audition leg (VIT309_RTLEVEL=1 tap; env restored after kernel start)"
        $ResolvedAuditionKernelLog = Resolve-AuditionKernelLog -Explicit $KernelLog -KernelExe $KernelExe -RepoRoot $RepoRoot
        Add-Prereq ("audition_kernel_log_resolved=" + $ResolvedAuditionKernelLog)
        Write-Ok ("audition kernel log: " + $ResolvedAuditionKernelLog)
    }

    Write-Step ("Start agent (prebuilt binary containing the 532-era changes; HTTP 127.0.0.1:" + $AgentPort + "; VSP hub registration disabled)")
    if (-not (Test-Path -LiteralPath $AgentExe -PathType Leaf)) { throw ("agent binary missing: " + $AgentExe) }
    $agentItem = Get-Item -LiteralPath $AgentExe
    Add-Prereq ("agent_binary=" + $AgentExe + " size=" + $agentItem.Length + " mtime=" + $agentItem.LastWriteTime.ToString("o") + " sha256=" + (Get-FileHash -Algorithm SHA256 -LiteralPath $AgentExe).Hash)
    # 537 persona leg + 535 LLM leg (552): prompt-render capture rides the AGENT
    # process env (set before start; restored in the finally block below — same
    # save/restore pattern as the kernel env block). Persona switches stay
    # persona-only.
    $priorRenderPath = [Environment]::GetEnvironmentVariable("VIT_AGENT_PROMPT_RENDER_PATH", "Process")
    $priorOpener = [Environment]::GetEnvironmentVariable("VIT_LESSON_LLM_OPENER", "Process")
    $priorOpenerDebug = [Environment]::GetEnvironmentVariable("VIT_LESSON_LLM_OPENER_DEBUG", "Process")
    $priorPersonaLlm = [Environment]::GetEnvironmentVariable("VIT_LESSON_PERSONA_LLM", "Process")
    $PersonaRenderFile = Join-Path $RunStampDir "agent_prompt_render.jsonl"
    if ($PersonaLeg -or $LlmLeg) {
        $env:VIT_AGENT_PROMPT_RENDER_PATH = $PersonaRenderFile
        if ($PersonaOpener) {
            $env:VIT_LESSON_LLM_OPENER = "1"
            $env:VIT_LESSON_LLM_OPENER_DEBUG = "1"
        }
        if ($PersonaLLMQuestion) { $env:VIT_LESSON_PERSONA_LLM = "1" }
        Add-Prereq ("agent_env_render_path=" + $PersonaRenderFile)
    }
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

    # ---- driver (zero-LLM assertion body, or the 535 real-LLM leg) ----
    if ($LlmLeg) {
        Write-Step "Run the 535 real-LLM teaching-loop leg (agent chat face; DOM leg deferred)"
        # Chinese replies land in artifacts as UTF-8; keep the console readable
        # for the window owner (the LLM leg prints model/teacher replies).
        $env:PYTHONIOENCODING = "utf-8"
        try { [Console]::OutputEncoding = [System.Text.Encoding]::UTF8 } catch { }
    }
    elseif ($PersonaLeg) {
        Write-Step "Run the 537 persona leg (4 scripted journeys over the agent persona faces; DOM deferred)"
        $env:PYTHONIOENCODING = "utf-8"
        try { [Console]::OutputEncoding = [System.Text.Encoding]::UTF8 } catch { }
    }
    else {
        Write-Step "Run the lesson E-2 journey driver (zero LLM; kernel ZMQ + agent HTTP)"
        if ($AuditionRefList.Count -gt 0) {
            # Readable Chinese RTLEVEL/assertion details in the window console;
            # only touched when the 620 leg is enabled.
            $env:PYTHONIOENCODING = "utf-8"
            try { [Console]::OutputEncoding = [System.Text.Encoding]::UTF8 } catch { }
        }
    }
    $driverArgs = @(
        "-I",
        $DriverPy,
        "--agent-http", ("http://127.0.0.1:" + $AgentPort),
        "--repo-root", $RepoRoot,
        "--artifacts-dir", $RunStampDir
    )
    if ($LlmLeg) {
        $driverArgs += @(
            "--llm-leg",
            "--llm-runs", $LlmRuns,
            "--llm-target-steps", $LlmTargetSteps,
            "--llm-turn-timeout", $LlmTurnTimeout,
            "--llm-poll-timeout", $LlmPollTimeout
        )
        if ($LlmDocument) { $driverArgs += @("--llm-document", $LlmDocument) }
    }
    elseif ($PersonaLeg) {
        $driverArgs += @(
            "--persona-leg",
            "--persona-turn-timeout", $PersonaTurnTimeout,
            "--persona-opener-switch", $(if ($PersonaOpener) { "on" } else { "off" }),
            "--persona-llm-switch", $(if ($PersonaLLMQuestion) { "on" } else { "off" }),
            "--persona-render-path", $PersonaRenderFile
        )
        if ($PersonaDocument) { $driverArgs += @("--persona-document", $PersonaDocument) }
    }
    else {
        $driverArgs += @("--kernel-zmq", "tcp://127.0.0.1:5555")
        # 552: bind the lesson document after create (hand-test packages need
        # binding.json; the py keeps the no-bind behavior when --document is
        # absent, but this runner always passes one).
        $driverArgs += @("--document", $ZeroLlmDocument)
        if ($StopAfter) { $driverArgs += @("--stop-after", $StopAfter) }
        if ($StopBeforeClose) { $driverArgs += "--stop-before-close" }
        if ($AuditionRefList.Count -gt 0) {
            # 620 optional course-audition leg (additive; only when refs are set).
            $driverArgs += @(
                "--audition-refs", ($AuditionRefList -join ","),
                "--audition-kernel-log", $ResolvedAuditionKernelLog,
                "--audition-rtlevel-threshold-db", $RTLevelThresholdDb.ToString([System.Globalization.CultureInfo]::InvariantCulture),
                "--audition-rtlevel-wait-seconds", $RTLevelWaitSeconds.ToString([System.Globalization.CultureInfo]::InvariantCulture)
            )
        }
    }
    & python @driverArgs
    $driverExit = $LASTEXITCODE
    Add-Prereq ("driver_exit=" + $driverExit)
    if ($LlmLeg) {
        $llmReportPath = Join-Path $RunStampDir "lesson_e2_llm_report.json"
        if (Test-Path -LiteralPath $llmReportPath -PathType Leaf) {
            try {
                $llmReport = [System.IO.File]::ReadAllText($llmReportPath, [System.Text.Encoding]::UTF8) | ConvertFrom-Json
                Add-Prereq ("llm_report_outcome=" + $llmReport.outcome)
                Add-Prereq ("llm_report_failure_class=" + $(if ($null -ne $llmReport.failure_class) { $llmReport.failure_class } else { "" }))
                Add-Prereq ("llm_report_failure_stage=" + $(if ($null -ne $llmReport.failure_stage) { $llmReport.failure_stage } else { "" }))
                if ($null -ne $llmReport.verdict) {
                    Add-Prereq ("llm_runs=" + $llmReport.verdict.runs_passed + "/" + $llmReport.verdict.runs_attempted + " card_rule=" + $llmReport.verdict.card_rule)
                }
                if ($null -ne $llmReport.stopped_early) {
                    Add-Prereq ("llm_stopped_early=" + ($llmReport.stopped_early | ConvertTo-Json -Depth 4 -Compress))
                }
            } catch {
                Add-Prereq ("llm_report_parse_error=" + $_.Exception.Message)
            }
        } else {
            Add-Prereq ("llm_report_missing=" + $llmReportPath)
        }
    }
    if ($AuditionRefList.Count -gt 0 -and -not $LlmLeg -and -not $PersonaLeg) {
        # 620: audit-friendly readback of the driver's audition evidence
        # (audition-refs/<ref>.json + summary.json stay the raw evidence).
        $auditionReportPath = Join-Path $RunStampDir "lesson_e2_report.json"
        if (Test-Path -LiteralPath $auditionReportPath -PathType Leaf) {
            try {
                $auditionReport = [System.IO.File]::ReadAllText($auditionReportPath, [System.Text.Encoding]::UTF8) | ConvertFrom-Json
                $auditionSection = $auditionReport.audition_refs
                if ($null -eq $auditionSection) {
                    Add-Prereq ("audition_report_section=absent")
                } else {
                    $auditionRows = @($auditionSection.refs)
                    $auditionOk = @($auditionRows | Where-Object { $_.judgment.ok -eq $true }).Count
                    $auditionRtlOk = @($auditionRows | Where-Object { $_.rtlevel.verified -eq $true }).Count
                    Add-Prereq ("audition_refs_ok=" + $auditionOk + "/" + $auditionRows.Count)
                    Add-Prereq ("audition_rtlevel_ok=" + $auditionRtlOk + "/" + $auditionRows.Count)
                    Add-Prereq ("audition_refs=" + ((@($auditionRows | ForEach-Object { $_.ref })) -join ","))
                    if ($null -ne $auditionSection.zero_wav_face) {
                        Add-Prereq ("audition_zero_wav_face=" + $auditionSection.zero_wav_face.ok)
                        Add-Prereq ("audition_kernel_start_render=" + $auditionSection.zero_wav_face.kernel_start_render)
                        Add-Prereq ("audition_legacy_material_requests=" + (@($auditionSection.zero_wav_face.legacy_material_http_paths).Count))
                    }
                    Add-Prereq ("audition_evidence_dir=" + (Join-Path $RunStampDir "audition-refs"))
                }
            } catch {
                Add-Prereq ("audition_report_parse_error=" + $_.Exception.Message)
            }
        } else {
            Add-Prereq ("audition_report_missing=" + $auditionReportPath)
        }
    }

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
    # New 620 precondition (kernel RTLEVEL log missing / tap unavailable) is an
    # environment interruption, not a chain defect: keep the env_failure class.
    if ($outcome -eq "env_failure" -and $detail -notlike "*port*" -and $detail -notlike "*listen*" -and $detail -notlike "*lease*" -and $detail -notlike "*binary*" -and $detail -notlike "*kernel log*" -and $detail -notlike "*RTLEVEL*") { $outcome = "chain_failed" }
}
finally {
    Write-Step "Teardown (agent stop + kernel stop + ALL_ZERO port proof + recents force-restore)"
    if ($agentProcId) { Stop-Process -Id $agentProcId -Force -ErrorAction SilentlyContinue; Add-Prereq ("stopped_agent_pid=" + $agentProcId) }
    if ($kernelProcId) { Stop-Process -Id $kernelProcId -Force -ErrorAction SilentlyContinue; Add-Prereq ("stopped_kernel_pid=" + $kernelProcId) }
    # 552: restore the pre-run prompt-render env (same save/restore pattern as
    # the kernel env block; the agent process inherited it at start).
    if ($null -eq $priorRenderPath) {
        Remove-Item Env:VIT_AGENT_PROMPT_RENDER_PATH -ErrorAction SilentlyContinue
        Add-Prereq ("render_env_restore=ok_removed")
    } else {
        $env:VIT_AGENT_PROMPT_RENDER_PATH = $priorRenderPath
        Add-Prereq ("render_env_restore=ok_previous_value")
    }
    Start-Sleep -Seconds 3
    foreach ($port in 5555, 5556, $AgentPort) {
        if (Get-TcpListener -Port $port) { Add-Prereq ("port_still_busy=" + $port) } else { Add-Prereq ("port_released=" + $port) }
    }

    # Workspace config force-restore + hash proof (snapshot block above;
    # AGENTS §10: tracked workspace files must not drift across a run).
    try {
        foreach ($path in $WorkspaceWatch) {
            $entry = $WorkspaceSnapshots[$path]
            if ($null -eq $entry) {
                if (Test-Path -LiteralPath $path -PathType Leaf) {
                    $WorkspaceRestoreOk = $false
                    Add-Prereq ("workspace_restore=failed_absent_before_present_after " + (Split-Path $path -Leaf))
                } else {
                    Add-Prereq ("workspace_restore=ok_stayed_absent " + (Split-Path $path -Leaf))
                }
                continue
            }
            Copy-Item -LiteralPath $entry.Snapshot -Destination $path -Force
            $workspaceNowHash = (Get-FileHash -Algorithm SHA256 -LiteralPath $path).Hash
            if ($workspaceNowHash -ne $entry.Hash) {
                $WorkspaceRestoreOk = $false
                Add-Prereq ("workspace_restore=failed_hash_mismatch " + (Split-Path $path -Leaf) + " after=" + $workspaceNowHash)
            } else {
                Add-Prereq ("workspace_restore=ok_hash_proven " + (Split-Path $path -Leaf))
            }
        }
    } catch {
        $WorkspaceRestoreOk = $false
        Add-Prereq ("workspace_restore=error " + $_.Exception.Message)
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
    if ((-not $RecentsRestoreOk -or -not $WorkspaceRestoreOk) -and ($outcome -eq "finished" -or $outcome -eq "defect_present" -or $outcome -eq "chain_failed")) {
        $outcome = "env_failure"
        if ($detail -eq "") { $detail = "recents/workspace force-restore failed (berth snapshot discipline)" }
    }

    Add-Prereq ("finished=" + (Get-Date -Format "o"))
    $prereq | Out-File -FilePath $PrereqPath -Encoding utf8

    $report = [ordered]@{
        schema_version     = "run_lesson_e2_stackwindow.v1"
        card               = $(if ($LlmLeg) { "LESSON-LLM-LOOP-REALSTACK" } elseif ($PersonaLeg) { "LEGAME-PERSONA-1" } else { "LESSON-E2-STACKWINDOW-1" })
        mode               = $(if ($LlmLeg) { "llm_leg" } elseif ($PersonaLeg) { "persona_leg" } else { "zero_llm_journey" })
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
        workspace_restore_ok = $WorkspaceRestoreOk
        llm_leg            = [bool]$LlmLeg
        llm_runs           = $(if ($LlmLeg) { $LlmRuns } else { $null })
        llm_target_steps   = $(if ($LlmLeg) { $LlmTargetSteps } else { $null })
        llm_report_path    = $(if ($LlmLeg) { Join-Path $RunStampDir "lesson_e2_llm_report.json" } else { $null })
        llm_deferred       = $(if ($LlmLeg) { "panel DOM/CDP phase + console errors (real window TODO; never recorded as pass)" } else { $null })
        persona_leg        = [bool]$PersonaLeg
        persona_report_path = $(if ($PersonaLeg) { Join-Path $RunStampDir "lesson_e2_persona_report.json" } else { $null })
        persona_opener_switch = $(if ($PersonaLeg) { $(if ($PersonaOpener) { "on" } else { "off" }) } else { $null })
        persona_llm_switch = $(if ($PersonaLeg) { $(if ($PersonaLLMQuestion) { "on" } else { "off" }) } else { $null })
        persona_render_path = $(if ($PersonaLeg) { $PersonaRenderFile } else { $null })
        persona_deferred   = $(if ($PersonaLeg) { "webui DOM face + console errors + model wording (no VitShell/browser; never recorded as pass)" } else { $null })
        detail             = $detail
        prereq             = @($prereq)
    }
    if ($AuditionRefList.Count -gt 0 -and -not $LlmLeg -and -not $PersonaLeg) {
        # 620: additive keys only when the optional leg is enabled (a default
        # run's stack_report.json keys/values are unchanged).
        $report["audition_refs"] = ($AuditionRefList -join ",")
        $report["audition_kernel_log"] = $ResolvedAuditionKernelLog
        $report["audition_rtlevel_threshold_db"] = $RTLevelThresholdDb
        $report["audition_rtlevel_wait_seconds"] = $RTLevelWaitSeconds
        $report["audition_evidence_dir"] = (Join-Path $RunStampDir "audition-refs")
    }
    $report | ConvertTo-Json -Depth 6 | Set-Content -LiteralPath (Join-Path $RunStampDir "stack_report.json") -Encoding UTF8
}

Write-Host ""
Write-Host ("LESSON_E2_STACKWINDOW_VERDICT " + $outcome + " mode=" + $(if ($LlmLeg) { "llm_leg" } elseif ($PersonaLeg) { "persona_leg" } else { "zero_llm_journey" }) + " driver_exit=" + $driverExit + " recents_restore_ok=" + $RecentsRestoreOk)
switch ($outcome) {
    "finished" { exit 0 }
    "env_failure" { exit 2 }
    default { exit 1 }
}
