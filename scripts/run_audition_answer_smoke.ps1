[CmdletBinding()]
param(
    # 606 S3a 真栈探针入口（R1 返听答题轨 MIDI）。未经主管登记栈位/授权不运行（exit 3）。
    [string]$RepoRoot = "D:/Vit_DAW",
    [string]$AgentBaseUrl = "http://127.0.0.1:7878",
    [Parameter(Mandatory = $false)][string]$ProjectPath = "",
    [Parameter(Mandatory = $false)][string]$ProjectUUID = "",
    [Parameter(Mandatory = $false)][string]$StepID = "",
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
# 606-LEGAME-AUDITION-RETURN-RUNTIME-1（S3a）真栈探针包装 —— RUNBOOK + 授权执行器
#
# 状态：脚本就位，执行侧不启栈、不运行；由 lead 在真实运行栈上执行并耳听。
#
# 前置（lead 逐项确认并在 -RuntimeOwner/-StackLeaseRef 记录）：
#   1. 主管已在 coord/resources/PC-RUNTIME-STACK.md 登记本卡栈位（lease）并书面授权；
#   2. 真实栈（VitApp 内核 + Go agent；Godot 前端可不开，kernel+agent berth 即可）
#      由主管按既有产品入口统一启停；本脚本**不启动/不重启任何栈进程**；
#   3. 内核启动时设置 VIT309_RTLEVEL=1（实时电平 tap，log-only；缺失则 R1-3 失败，
#      本脚本不把“没有日志”当通过）；
#   4. 工程已由真实栈打开，-ProjectPath/-ProjectUUID/-StepID 指向当前实践步
#      （有答题轨/判定窗口的 practice 步；先由学生/探针写入答题片段）。
#
# 成功条件（全部满足 → exit 0）：
#   R1-1 /agent/lesson/answer_clip found=true（按步定位答题轨/片段/窗口，不猜）；
#   R1-2 /agent/legame/audition/answer 200：plugin_id、soft-keys params_verified=10、
#        拍→秒窗口合法、is_playing=true、produces_audio_asset=false；
#   R1-3 内核日志 VIT309_RTLEVEL 非静音行（threshold 默认 -60dB，可调）；
#   R1-4 apply_midi_note_patch 改一音→get_midi_clip_notes 重读有变化→再播 is_playing；
#   R1-5 agent 日志脚本启动后追加段零 start_render、零 audition.play_material；
#   S1 recents 快照还原（%APPDATA%/Vit-DAW/global_project_config.json 或
#      VIT_DAW_USER_CONFIG_DIR 同名文件），还原后 sha256 一致；失败=装置非零退出
#      （环境中断分类，不得静默）。
#
# 运行命令（授权后，单行即可；注释里不放反引号续行，避免被 PowerShell 当续行注释）：
#   pwsh -NoProfile -ExecutionPolicy Bypass -File ./scripts/run_audition_answer_smoke.ps1 -RepoRoot D:/Vit_DAW -StackAuthorized -RuntimeOwner "<主管登记 owner>" -StackLeaseRef "coord/resources/PC-RUNTIME-STACK.md#<行>" -ProjectPath "<当前工程.vit>" -ProjectUUID "<uuid>" -StepID "s13_form_free_curve" -KernelLog "<内核日志>" -AgentLog "<agent 日志>"
#
# 工件（每次新 RunRoot，不覆盖旧 run）：
#   coord/runs/606-LEGAME-AUDITION-RETURN-RUNTIME-1/stack-run_<stamp>/
#     summary.json（python 探针）+ requests/ responses/ + runner.json（本包装）
#     recents.before.json / recents.after_restore.json + sha256 对账
# ============================================================================

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

function Write-Step { param([string]$Message) Write-Host ""; Write-Host ("== " + $Message) -ForegroundColor Cyan }
function Write-Ok { param([string]$Message) Write-Host ("ok: " + $Message) -ForegroundColor Green }
function Fail { param([string]$Message) throw $Message }

if (-not $StackAuthorized) {
    Write-Host "606 S3a 返听真栈探针：脚本就位，未授权不运行。" -ForegroundColor Yellow
    Write-Host "  须主管登记 coord/resources/PC-RUNTIME-STACK.md 栈位并书面授权后执行；" -ForegroundColor Yellow
    Write-Host "  内核启动须设 VIT309_RTLEVEL=1（log-only 实时电平 tap）。" -ForegroundColor Yellow
    Write-Host "  授权后追加 -StackAuthorized -RuntimeOwner '<owner>' -StackLeaseRef '<lease>'" -ForegroundColor Yellow
    Write-Host "    -ProjectPath <工程.vit> -ProjectUUID <uuid> -StepID <practice step> -KernelLog <log> -AgentLog <log>。" -ForegroundColor Yellow
    Write-Host "  本脚本不启动/重启任何栈进程（只走 agent HTTP + 读日志 + recents 快照还原）。" -ForegroundColor Yellow
    exit 3
}

$RepoRoot = (Resolve-Path -LiteralPath $RepoRoot).Path
if ([string]::IsNullOrWhiteSpace($RuntimeOwner)) { Fail "真栈执行必须在 -RuntimeOwner 记录主管登记的栈位 owner（防未登记占用）" }
if ([string]::IsNullOrWhiteSpace($StackLeaseRef)) { Fail "真栈执行必须给出 -StackLeaseRef（coord/resources/PC-RUNTIME-STACK.md 的登记行/租约引用）" }
if ([string]::IsNullOrWhiteSpace($ProjectPath) -or [string]::IsNullOrWhiteSpace($ProjectUUID) -or [string]::IsNullOrWhiteSpace($StepID)) {
    Fail "需要 -ProjectPath/-ProjectUUID/-StepID（当前已打开工程与当前实践步）"
}
$ProjectPath = (Resolve-Path -LiteralPath $ProjectPath).Path
if ([string]::IsNullOrWhiteSpace($RunRoot)) {
    $stamp = Get-Date -Format "yyyyMMdd_HHmmss"
    $RunRoot = Join-Path (Join-Path (Join-Path $RepoRoot "coord") "runs") ("606-LEGAME-AUDITION-RETURN-RUNTIME-1/stack-run_" + $stamp)
}
$RunRoot = [System.IO.Path]::GetFullPath($RunRoot)
New-Item -ItemType Directory -Path $RunRoot -Force | Out-Null

$summary = [ordered]@{
    schema_version     = "vit_audition_answer_smoke_runner.v1"
    card               = "606-LEGAME-AUDITION-RETURN-RUNTIME-1"
    status             = "running"
    runtime_owner      = $RuntimeOwner
    stack_lease_ref    = $StackLeaseRef
    created_at         = (Get-Date).ToString("o")
    run_root           = $RunRoot
    project_path       = $ProjectPath
    project_uuid       = $ProjectUUID
    step_id            = $StepID
    agent_base_url     = $AgentBaseUrl
    kernel_log         = $KernelLog
    agent_log          = $AgentLog
    probe              = $null
    recents            = $null
    error              = $null
}
$summaryPath = Join-Path $RunRoot "runner.json"

function Save-RunnerSummary {
    $summary | ConvertTo-Json -Depth 8 | Set-Content -Path $summaryPath -Encoding utf8
}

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
    $health = Invoke-RestMethod -Method Get -Uri ($AgentBaseUrl.TrimEnd('/') + "/health") -TimeoutSec 10
    Write-Ok "agent /agent/health 可达"
} catch {
    $summary.status = "fail"; $summary.error = "agent 栈不可达: $_"; Save-RunnerSummary
    Fail "agent 栈不可达（先由主管启动真实栈；本脚本不启动进程）: $_"
}

$pythonEntry = Join-Path (Join-Path $RepoRoot "scripts") "audition_answer_smoke.py"
if (-not (Test-Path -LiteralPath $pythonEntry)) { Fail "探针 python 入口不存在: $pythonEntry" }
$python = Get-Command python -ErrorAction SilentlyContinue
if ($null -eq $python) { $python = Get-Command py -ErrorAction SilentlyContinue }
if ($null -eq $python) { Fail "找不到 python（python/py）；探针需要 Python 3" }

$probeArgs = @(
    $pythonEntry,
    "--agent-base-url", $AgentBaseUrl,
    "--repo-root", $RepoRoot,
    "--project-path", $ProjectPath,
    "--project-uuid", $ProjectUUID,
    "--step-id", $StepID,
    "--run-root", $RunRoot,
    "--rtlevel-threshold-db", ([string]$RTLevelThresholdDb),
    "--rtlevel-wait-seconds", ([string]$RTLevelWaitSeconds)
)
if (-not [string]::IsNullOrWhiteSpace($KernelLog)) { $probeArgs += @("--kernel-log", $KernelLog) }
if (-not [string]::IsNullOrWhiteSpace($AgentLog)) { $probeArgs += @("--agent-log", $AgentLog) }

$probeExit = 1
try {
    Write-Step "执行 R1 探针（answer_clip→instrument+10参→loop/play→RTLEVEL→改音重读→再播→零 wav 面）"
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
            $afterCopy = Join-Path $RunRoot "recents.after_restore.json"
            Copy-Item -LiteralPath $recentsPath -Destination $afterCopy -Force
            $summary.recents.after_sha256 = $afterSha
            $summary.recents.restore_ok = ($afterSha -eq $recentsSha)
            if (-not $summary.recents.restore_ok) { $recentsOk = $false }
        } elseif (-not [string]::IsNullOrWhiteSpace($recentsPath) -and (Test-Path -LiteralPath $recentsPath)) {
            # 快照时文件不存在 → 还原语义=删除本装置期间新建的 recents。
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
    Write-Ok "PASS 606 S3a 返听 R1（工件: $RunRoot）"
    exit 0
}

$summary.status = "fail"
if (-not $recentsOk) { $summary.error = "recents 还原/哈希不一致（环境中断分类）" }
Save-RunnerSummary
Write-Host "FAIL 606 S3a 返听 R1（probe_exit=$probeExit recents_ok=$recentsOk；工件: $RunRoot）" -ForegroundColor Red
exit 1
