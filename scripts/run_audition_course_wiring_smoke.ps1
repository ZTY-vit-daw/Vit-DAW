[CmdletBinding()]
param(
    # 608 S4 课程材料试听真栈探针入口（play_ref/status_ref/stop_ref；课程 UI 已切 DAW runtime）。未经主管登记栈位/授权不运行（exit 3）。
    [string]$RepoRoot = "D:/Vit_DAW",
    [string]$AgentBaseUrl = "http://127.0.0.1:7878",
    [string]$Refs = "",
    [string]$Context = "teach",
    [Parameter(Mandatory = $false)][string]$PlanPath = "",
    [Parameter(Mandatory = $false)][string]$CardID = "",
    [Parameter(Mandatory = $false)][string]$AudioNode = "",
    [Parameter(Mandatory = $false)][string]$MIDINode = "",
    [string]$FXPlugin = "",
    [string]$RuntimeOwner = "",
    [string]$StackLeaseRef = "",
    [string]$RunRoot = "",
    [string]$KernelLog = "",
    [string]$AgentLog = "",
    [double]$RTLevelThresholdDb = -60.0,
    [int]$RTLevelWaitSeconds = 15,
    [switch]$SkipRecentsSnapshot,
    [switch]$StackAuthorized
)

# ============================================================================
# 608-LEGAME-AUDITION-COURSE-WIRING-1（S4）真栈探针包装 —— RUNBOOK + 授权执行器
#
# 状态：脚本就位，执行侧不启栈、不运行；由 lead 在真实运行栈上执行并耳听。
#
# 前置（lead 逐项确认并在 -RuntimeOwner/-StackLeaseRef 记录）：
#   1. 主管已在 coord/resources/PC-RUNTIME-STACK.md 登记本卡栈位（lease）并书面授权；
#   2. 真实栈（VitApp 内核 + Go agent + 已开始课程；Godot 前端可不开，kernel+agent
#      berth 即可）由主管按既有产品入口统一启停；本脚本**不启动/不重启任何栈进程**；
#   3. 内核启动时设置 VIT309_RTLEVEL=1（实时电平 tap，log-only；缺失则探针失败）；
#   4. 课程已开始到含材料试听的步骤（s14 讲解/题面 + rhythm 至少一条），材料目录
#      assets/catalog.yaml 与材料 wav manifest 可解析（ref→MIDI 优先，音频兜底）。
#
# 成功条件（全部满足 → exit 0）：
#   每个 --Refs 腿：play_ref 200——session.status=playing、source_kind∈{midi,audio}、
#     audition_node_mode=daw_track、track_id、MIDI 源 params_verified=10 / 音频源无乐器、
#     produces_audio_asset=false、有效窗口>0；status_ref 可查；stop_ref→stopped；
#   RTLEVEL 非静音（内核日志 VIT309_RTLEVEL 行；缺失=失败）；
#   agent 日志脚本启动后追加段零 start_render、零 audition.play_material；
#   本探针请求账零 legacy *_material 端点（课程 UI 已切 DAW runtime）；
#   S1 recents 快照还原（%APPDATA%/Vit-DAW/global_project_config.json 或
#      VIT_DAW_USER_CONFIG_DIR 同名文件），还原后 sha256 一致；失败=装置非零退出。
#
# 运行命令（授权后，单行即可；注释里不放反引号续行）：
#   pwsh -NoProfile -ExecutionPolicy Bypass -File ./scripts/run_audition_course_wiring_smoke.ps1 -RepoRoot <repo> -StackAuthorized -RuntimeOwner "<owner>" -StackLeaseRef "coord/resources/PC-RUNTIME-STACK.md#<行>" -Refs pitch-repeat-v2,rhythm-even -Context teach -KernelLog "<内核日志>" -AgentLog "<agent 日志>"
#
# 工件（每次新 RunRoot，不覆盖旧 run）：
#   coord/runs/608-LEGAME-AUDITION-COURSE-WIRING-1/stack-run_<stamp>/
#     summary.json（python 探针）+ requests/ responses/ + runner.json（本包装）
#     recents.before.json / recents.after_restore.json + sha256 对账
# ============================================================================

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

function Write-Step { param([string]$Message) Write-Host ""; Write-Host ("== " + $Message) -ForegroundColor Cyan }
function Write-Ok { param([string]$Message) Write-Host ("ok: " + $Message) -ForegroundColor Green }
function Fail { param([string]$Message) throw $Message }

if (-not $StackAuthorized) {
    Write-Host "608 S4 课程材料试听真栈探针：脚本就位，未授权不运行。" -ForegroundColor Yellow
    Write-Host "  须主管登记 coord/resources/PC-RUNTIME-STACK.md 栈位并书面授权后执行；" -ForegroundColor Yellow
    Write-Host "  内核启动须设 VIT309_RTLEVEL=1（log-only 实时电平 tap）。" -ForegroundColor Yellow
    Write-Host "  授权后追加 -StackAuthorized -RuntimeOwner '<owner>' -StackLeaseRef '<lease>' -Refs <ref1,ref2> -Context teach -KernelLog <log> -AgentLog <log>。" -ForegroundColor Yellow
    Write-Host "  本脚本不启动/重启任何栈进程（只走 agent HTTP + 读日志 + recents 快照还原）。" -ForegroundColor Yellow
    exit 3
}

$RepoRoot = (Resolve-Path -LiteralPath $RepoRoot).Path
if ([string]::IsNullOrWhiteSpace($RuntimeOwner)) { Fail "真栈执行必须在 -RuntimeOwner 记录主管登记的栈位 owner（防未登记占用）" }
if ([string]::IsNullOrWhiteSpace($StackLeaseRef)) { Fail "真栈执行必须给出 -StackLeaseRef（coord/resources/PC-RUNTIME-STACK.md 的登记行/租约引用）" }
if ([string]::IsNullOrWhiteSpace($Refs)) { Fail "需要 -Refs" }
if ([string]::IsNullOrWhiteSpace($RunRoot)) {
    $stamp = Get-Date -Format "yyyyMMdd_HHmmss"
    $RunRoot = Join-Path (Join-Path (Join-Path $RepoRoot "coord") "runs") ("608-LEGAME-AUDITION-COURSE-WIRING-1/stack-run_" + $stamp)
}
$RunRoot = [System.IO.Path]::GetFullPath($RunRoot)
New-Item -ItemType Directory -Path $RunRoot -Force | Out-Null

$summary = [ordered]@{
    schema_version  = "vit_audition_material_smoke_runner.v1"
    card            = "608-LEGAME-AUDITION-COURSE-WIRING-1"
    status          = "running"
    runtime_owner   = $RuntimeOwner
    stack_lease_ref = $StackLeaseRef
    created_at      = (Get-Date).ToString("o")
    run_root        = $RunRoot
    refs            = $Refs
    context         = $Context
    plan_path       = $PlanPath
    card_id         = $CardID
    audio_node      = $AudioNode
    midi_node       = $MIDINode
    fx_plugin       = $FXPlugin
    agent_base_url  = $AgentBaseUrl
    kernel_log      = $KernelLog
    agent_log       = $AgentLog
    probe           = $null
    recents         = $null
    error           = $null
}
$summaryPath = Join-Path $RunRoot "runner.json"

function Save-RunnerSummary { $summary | ConvertTo-Json -Depth 8 | Set-Content -Path $summaryPath -Encoding utf8 }

function Get-RecentsPath {
    if (-not [string]::IsNullOrWhiteSpace($env:VIT_DAW_USER_CONFIG_DIR)) {
        return (Join-Path $env:VIT_DAW_USER_CONFIG_DIR "global_project_config.json")
    }
    if (-not [string]::IsNullOrWhiteSpace($env:APPDATA)) {
        return (Join-Path (Join-Path $env:APPDATA "Vit-DAW") "global_project_config.json")
    }
    return ""
}

function Get-FileSha256OrMissing {
    param([string]$Path)
    if ([string]::IsNullOrWhiteSpace($Path) -or -not (Test-Path -LiteralPath $Path)) { return "MISSING" }
    return (Get-FileHash -LiteralPath $Path -Algorithm SHA256).Hash.ToLowerInvariant()
}

$recentsPath = Get-RecentsPath
$recentsSnapshot = $null
$recentsSha = "MISSING"
try {
    if (-not $SkipRecentsSnapshot -and -not [string]::IsNullOrWhiteSpace($recentsPath) -and (Test-Path -LiteralPath $recentsPath)) {
        Write-Step "recents 快照（内核 open/save 会写用户 recents）"
        $recentsSha = Get-FileSha256OrMissing $recentsPath
        $recentsSnapshot = Join-Path $RunRoot "recents.before.json"
        Copy-Item -LiteralPath $recentsPath -Destination $recentsSnapshot -Force
        Write-Ok "recents 快照: $recentsPath (sha256=$recentsSha)"
    } elseif (-not $SkipRecentsSnapshot) {
        Write-Host "recents 文件不存在（首次运行/隔离配置）：无需快照" -ForegroundColor Yellow
    }
} catch {
    $summary.status = "fail"; $summary.error = "recents 快照失败: $_"; Save-RunnerSummary
    Fail "recents 快照失败（环境中断分类）: $_"
}
$summary.recents = [ordered]@{ path = $recentsPath; before_sha256 = $recentsSha; snapshot = $recentsSnapshot; restore_ok = $null; after_sha256 = $null }

Write-Step "检查真实栈可达（不启栈）"
try {
    $null = Invoke-RestMethod -Method Get -Uri ($AgentBaseUrl.TrimEnd('/') + "/health") -TimeoutSec 10
    Write-Ok "agent /health 可达"
} catch {
    $summary.status = "fail"; $summary.error = "agent 栈不可达: $_"; Save-RunnerSummary
    Fail "agent 栈不可达（先由主管启动真实栈；本脚本不启动进程）: $_"
}

$pythonEntry = Join-Path (Join-Path $RepoRoot "scripts") "audition_course_wiring_smoke.py"
if (-not (Test-Path -LiteralPath $pythonEntry)) { Fail "探针 python 入口不存在: $pythonEntry" }
$python = Get-Command python -ErrorAction SilentlyContinue
if ($null -eq $python) { $python = Get-Command py -ErrorAction SilentlyContinue }
if ($null -eq $python) { Fail "找不到 python（python/py）；探针需要 Python 3" }

$probeArgs = @(
    $pythonEntry,
    "--agent-base-url", $AgentBaseUrl,
    "--repo-root", $RepoRoot,
    "--run-root", $RunRoot,
    "--context", $Context,
    "--rtlevel-threshold-db", ([string]$RTLevelThresholdDb),
    "--rtlevel-wait-seconds", ([string]$RTLevelWaitSeconds)
)
if (-not [string]::IsNullOrWhiteSpace($CardID)) { $probeArgs += @("--card-id", $CardID) }
if (-not [string]::IsNullOrWhiteSpace($AudioNode)) { $probeArgs += @("--audio-node", $AudioNode) }
if (-not [string]::IsNullOrWhiteSpace($MIDINode)) { $probeArgs += @("--midi-node", $MIDINode) }
if (-not [string]::IsNullOrWhiteSpace($FXPlugin)) { $probeArgs += @("--fx-plugin", $FXPlugin) }
if (-not [string]::IsNullOrWhiteSpace($KernelLog)) { $probeArgs += @("--kernel-log", $KernelLog) }
if (-not [string]::IsNullOrWhiteSpace($AgentLog)) { $probeArgs += @("--agent-log", $AgentLog) }

foreach ($ref in ($Refs -split "[,;]")) { $r = $ref.Trim(); if ($r) { $probeArgs += @("--ref", $r) } }
$probeExit = 1
try {
    Write-Step "执行课程材料试听探针（每个 ref 的 DAW runtime play/status/stop + RTLEVEL + 零 wav 面）"
    Push-Location $RepoRoot
    try {
        & $python.Source @probeArgs
        $probeExit = $LASTEXITCODE
    } finally {
        Pop-Location
    }
} catch {
$probeExit = 1
    $summary.error = "探针执行异常: $_"
}

$probeSummaryPath = Join-Path $RunRoot "summary.json"
if (Test-Path -LiteralPath $probeSummaryPath) {
    try { $summary.probe = Get-Content -LiteralPath $probeSummaryPath -Raw | ConvertFrom-Json } catch { $summary.probe = "unreadable" }
}

# ---- S1：recents 强制还原 + 哈希一致亲证（还原失败=装置非零退出）----
$recentsOk = $true
try {
    if (-not $SkipRecentsSnapshot) {
        if ($recentsSnapshot -and (Test-Path -LiteralPath $recentsSnapshot)) {
            Write-Step "recents 还原（teardown 纪律）"
            New-Item -ItemType Directory -Path (Split-Path -Parent $recentsPath) -Force | Out-Null
            Copy-Item -LiteralPath $recentsSnapshot -Destination $recentsPath -Force
            $afterSha = Get-FileSha256OrMissing $recentsPath
            Copy-Item -LiteralPath $recentsPath -Destination (Join-Path $RunRoot "recents.after_restore.json") -Force
            $summary.recents.after_sha256 = $afterSha
            $summary.recents.restore_ok = ($afterSha -eq $recentsSha)
            if (-not $summary.recents.restore_ok) { $recentsOk = $false }
        } elseif (-not [string]::IsNullOrWhiteSpace($recentsPath) -and (Test-Path -LiteralPath $recentsPath)) {
            Remove-Item -LiteralPath $recentsPath -Force
            $summary.recents.after_sha256 = Get-FileSha256OrMissing $recentsPath
            $summary.recents.restore_ok = ($summary.recents.after_sha256 -eq "MISSING")
            if (-not $summary.recents.restore_ok) { $recentsOk = $false }
        } else {
            $summary.recents.restore_ok = $true
        }
    } else {
        $summary.recents.restore_ok = $true
        $summary.recents.skipped = $true
    }
} catch {
    $recentsOk = $false
    $summary.recents.restore_ok = $false
    $summary.error = "recents 还原失败: $_"
}
Write-Ok ("recents 还原: " + $summary.recents.restore_ok)

if ($probeExit -eq 0 -and $recentsOk) {
    $summary.status = "pass"
    Save-RunnerSummary
    Write-Ok "PASS 608 S4 课程材料试听（工件: $RunRoot）"
    exit 0
}

$summary.status = "fail"
if (-not $recentsOk) { $summary.error = "recents 还原/哈希不一致（环境中断分类）" }
Save-RunnerSummary
Write-Host "FAIL 608 S4 课程材料试听（probe_exit=$probeExit recents_ok=$recentsOk；工件: $RunRoot）" -ForegroundColor Red
exit 1
