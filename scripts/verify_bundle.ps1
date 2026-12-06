#requires -Version 5.1
<#
.SYNOPSIS
    590 PC-BUNDLE-1: zero-stack verifier for an assembled Vit-DAW exhibition package.

.DESCRIPTION
    Verifies one bundle produced by scripts/assemble_exhibition_bundle.ps1 WITHOUT
    starting VitShell / VitApp kernel / VitAgent / Godot:
      1. MANIFEST.json exists, parses, schema/kind/counts are consistent.
      2. Every manifest entry exists, has the recorded byte size and SHA256.
      3. No unlisted files (pristine package; runtime state fails unless -AllowRuntimeState).
      4. Forbidden runtime state is absent (VitApp/Workspace state, recents, logs,
         .vit_history/.vit_agent/.vit_derived user state, run artifacts ...).
      5. Key runtime files are present (app) / frozen lesson payload is present (project).
         For the 611 single-installer app package (MANIFEST extra.single_installer=true) the
         merged lesson layout is EXPECTED: lesson-document.v0.yaml + bank + the three readings
         volumes + seed/wav manifests under {app}\coord\..., example-project\*.vit, and the
         bundled audio assets (resources/vst3/juicysfplugin.vst3, resources/soundfonts/
         GeneralUser-GS.sf2, resources/licenses/**), plus 使用说明.md and the merged-layout
         lesson-root default in Start-VitDAW.ps1.
      6. Launch contract: launch script and MANIFEST launch section agree and every
         declared path resolves inside the bundle; no dev-machine absolute paths
         (e.g. D:/Vit_DAW) leak into the launch scripts.
    Exit code 0 = PASS. Any missing/hash-mismatch/extra/state issue = FAIL with readable
    diagnostics (fail-closed). Real launch verification is the lead's task in a real stack.

.PARAMETER BundleDir
    Bundle directory to verify.

.PARAMETER Kind
    Auto | App | Project. Auto reads MANIFEST.json (default).

.PARAMETER AllowRuntimeState
    Do not fail on runtime state that appears after a real launch (Workspace, user-config,
    logs, frontend .vit_* stores). Use this only when re-checking a bundle that was already
    launched; the assembly-output gate must keep the default strict mode.

.EXAMPLE
    powershell -NoProfile -ExecutionPolicy Bypass -File scripts/verify_bundle.ps1 -BundleDir D:/Vit_DAW_handtest/_pkg/VitDAW-App-0.94-20261201-24bd26a80

.EXAMPLE
    powershell -NoProfile -ExecutionPolicy Bypass -File scripts/verify_bundle.ps1 -BundleDir D:/Vit_DAW_handtest/_pkg/VitDAW-Project-0.94-20261201
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true, Position = 0)]
    [string]$BundleDir,
    [ValidateSet("Auto", "App", "Project")]
    [string]$Kind = "Auto",
    [switch]$AllowRuntimeState
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$ScriptId = "590-PC-BUNDLE-1/verify"
$Utf8NoBom = New-Object System.Text.UTF8Encoding($false)
$Failures = New-Object System.Collections.ArrayList
$Warnings = New-Object System.Collections.ArrayList

function Add-Failure { param([string]$Message) [void]$Failures.Add($Message) }
function Add-Warning { param([string]$Message) [void]$Warnings.Add($Message) }

function Write-Fail {
    param([string]$Message)
    Add-Failure $Message
    Write-Host "[FAIL] $Message" -ForegroundColor Red
}
function Write-Warn {
    param([string]$Message)
    Add-Warning $Message
    Write-Host "[WARN] $Message" -ForegroundColor Yellow
}
function Write-Ok {
    param([string]$Message)
    Write-Host "[ OK ] $Message" -ForegroundColor Green
}

function Resolve-NativePath {
    param([string]$Path)
    return ([System.IO.Path]::GetFullPath($Path)).Replace('\', '/').TrimEnd('/')
}

function Get-RelativePath {
    param([string]$BaseDir, [string]$FullPath)
    return $FullPath.Substring($BaseDir.Length + 1).Replace('\', '/')
}

function Get-ManifestMap {
    param($Manifest)
    $map = @{}
    foreach ($entry in @($Manifest.files)) {
        $p = [string]$entry.path
        if ([string]::IsNullOrWhiteSpace($p)) {
            Write-Fail "MANIFEST.json contains an entry with an empty path"
            continue
        }
        if ($p.StartsWith("/") -or $p -match '^[A-Za-z]:' -or $p -match '(^|/)\.\.(/|$)') {
            Write-Fail "MANIFEST.json contains an illegal (absolute/escaping) path: $p"
            continue
        }
        if ($map.ContainsKey($p)) {
            Write-Fail "MANIFEST.json lists '$p' twice"
            continue
        }
        $map[$p] = $entry
    }
    return $map
}

# ---------------------------------------------------------------------------
# 0. bundle + manifest
# ---------------------------------------------------------------------------

Write-Host "[$ScriptId] verifying bundle: $BundleDir"
if (-not (Test-Path -LiteralPath $BundleDir -PathType Container)) {
    Write-Fail "bundle directory not found: $BundleDir"
    Write-Host "[$ScriptId] RESULT: FAIL ($($Failures.Count) issue(s))" -ForegroundColor Red
    exit 1
}
$BundleRoot = Resolve-NativePath $BundleDir
$manifestPath = Join-Path $BundleRoot "MANIFEST.json"
if (-not (Test-Path -LiteralPath $manifestPath -PathType Leaf)) {
    Write-Fail "MANIFEST.json missing at bundle root: $manifestPath"
    Write-Host "[$ScriptId] RESULT: FAIL ($($Failures.Count) issue(s))" -ForegroundColor Red
    exit 1
}
$manifestRaw = [System.IO.File]::ReadAllText($manifestPath)
try {
    $manifest = $manifestRaw | ConvertFrom-Json
}
catch {
    Write-Fail "MANIFEST.json is not valid JSON: $_"
    Write-Host "[$ScriptId] RESULT: FAIL ($($Failures.Count) issue(s))" -ForegroundColor Red
    exit 1
}

foreach ($requiredProp in @("schema", "kind", "package", "source", "launch", "counts", "files")) {
    if ($null -eq $manifest.PSObject.Properties[$requiredProp]) {
        Write-Fail "MANIFEST.json missing required property '$requiredProp'"
    }
}
if ($Failures.Count -gt 0) {
    Write-Host "[$ScriptId] RESULT: FAIL ($($Failures.Count) issue(s))" -ForegroundColor Red
    exit 1
}

if ($manifest.schema -ne "vit_daw_exhibition_bundle.v1") {
    Write-Fail "unsupported MANIFEST schema '$($manifest.schema)' (expected vit_daw_exhibition_bundle.v1)"
}
$manifestKind = [string]$manifest.kind
if ($Kind -ne "Auto" -and $Kind.ToLowerInvariant() -ne $manifestKind.ToLowerInvariant()) {
    Write-Fail "-Kind $Kind does not match MANIFEST kind '$manifestKind'"
}
$detectedKind = $manifestKind.ToLowerInvariant()
if (@("app", "project") -notcontains $detectedKind) {
    Write-Fail "MANIFEST kind must be app|project (got '$manifestKind')"
    Write-Host "[$ScriptId] RESULT: FAIL ($($Failures.Count) issue(s))" -ForegroundColor Red
    exit 1
}
# 611: single-installer app package = merged lesson layout + bundled audio resources
# (see scripts/assemble_exhibition_bundle.ps1 -SingleInstaller).
$singleInstaller = $false
$extraProp = $manifest.PSObject.Properties["extra"]
if ($null -ne $extraProp -and $null -ne $extraProp.Value) {
    $siProp = $extraProp.Value.PSObject.Properties["single_installer"]
    if ($null -ne $siProp -and "$($siProp.Value)" -eq "True") { $singleInstaller = $true }
}
$packageName = [string]$manifest.package.name
if ([string]::IsNullOrWhiteSpace($packageName)) { $packageName = Split-Path -Leaf $BundleRoot }
$freezeCommit = [string]$manifest.source.freeze_commit.sha
$builtAt = [string]$manifest.package.built_at_utc
Write-Host "[$ScriptId] bundle kind : $detectedKind"
Write-Host "[$ScriptId] package     : $packageName (version $($manifest.package.version))"
Write-Host "[$ScriptId] freeze commit: $freezeCommit  built_at_utc=$builtAt"

# ---------------------------------------------------------------------------
# 1. counts consistency
# ---------------------------------------------------------------------------

$fileList = @($manifest.files)
if ($null -ne $manifest.counts) {
    $declaredCount = [int]$manifest.counts.files
    $declaredBytes = [int64]$manifest.counts.total_bytes
    if ($declaredCount -ne $fileList.Count) {
        Write-Fail "MANIFEST counts.files=$declaredCount but files[] has $($fileList.Count) entries"
    }
    $sumBytes = [int64]0
    foreach ($entry in $fileList) { $sumBytes += [int64]$entry.bytes }
    if ($declaredBytes -ne $sumBytes) {
        Write-Fail "MANIFEST counts.total_bytes=$declaredBytes but files[] bytes sum=$sumBytes"
    }
}
if ($fileList.Count -eq 0) {
    Write-Fail "MANIFEST.json lists zero files"
}

# ---------------------------------------------------------------------------
# 2. per-file existence / size / sha256
# ---------------------------------------------------------------------------

$manifestMap = Get-ManifestMap $manifest
$checkedBytes = [int64]0
$hashFailures = 0
Write-Host "[$ScriptId] checking $($manifestMap.Count) manifest entries (size + sha256) ..."
foreach ($relPath in $manifestMap.Keys) {
    $entry = $manifestMap[$relPath]
    $fullPath = Join-Path $BundleRoot ($relPath.Replace('/', '\'))
    if (-not (Test-Path -LiteralPath $fullPath -PathType Leaf)) {
        Write-Fail "missing file: $relPath"
        $hashFailures++
        continue
    }
    $item = Get-Item -LiteralPath $fullPath -Force
    if ([int64]$item.Length -ne [int64]$entry.bytes) {
        Write-Fail "size mismatch: $relPath (manifest $($entry.bytes) bytes, actual $($item.Length) bytes)"
        $hashFailures++
        continue
    }
    $actualHash = (Get-FileHash -LiteralPath $fullPath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actualHash -ne ([string]$entry.sha256).ToLowerInvariant()) {
        Write-Fail "sha256 mismatch: $relPath (manifest $($entry.sha256), actual $actualHash)"
        $hashFailures++
        continue
    }
    $checkedBytes += $item.Length
}
if ($hashFailures -eq 0) {
    Write-Ok ("all manifest entries verified: {0} files / {1:N1} MB" -f $manifestMap.Count, ($checkedBytes / 1MB))
}

# ---------------------------------------------------------------------------
# 3. unlisted files (pristine package) + runtime-state patterns
# ---------------------------------------------------------------------------

$runtimeStatePrefixes = @(
    "VitApp/Workspace/",
    "user-config/",
    "logs/",
    "frontend/.vit_history/",
    "frontend/.vit_agent/",
    "frontend/.vit_derived/",
    "frontend/VitApp/Workspace/"
)
$stateWhitelist = @(
    "VitApp/Workspace/Logs/.keep",
    "frontend/VitApp/Workspace/Logs/.keep"
)
$allFiles = @(Get-ChildItem -LiteralPath $BundleRoot -Recurse -File -Force)
$extraFiles = New-Object System.Collections.ArrayList
$stateHits = New-Object System.Collections.ArrayList
foreach ($file in $allFiles) {
    $rel = Get-RelativePath -BaseDir $BundleRoot -FullPath $file.FullName
    if ($rel -eq "MANIFEST.json") { continue }
    if ($manifestMap.ContainsKey($rel)) { continue }
    if ($manifestMap.ContainsKey(($rel -replace '\\', '/'))) { continue }
    $isState = $false
    foreach ($prefix in $runtimeStatePrefixes) {
        if ($rel.Replace('\', '/').StartsWith($prefix, [System.StringComparison]::OrdinalIgnoreCase)) {
            if ($stateWhitelist -contains $rel.Replace('\', '/')) { $isState = $false }
            else { $isState = $true }
            break
        }
    }
    if ($isState) { [void]$stateHits.Add($rel) } else { [void]$extraFiles.Add($rel) }
}
foreach ($rel in $extraFiles) {
    Write-Fail "unlisted file in bundle (manifest is not authoritative): $rel"
}
if ($stateHits.Count -gt 0) {
    foreach ($rel in $stateHits) {
        if ($AllowRuntimeState) {
            Write-Warn "runtime state present (allowed by -AllowRuntimeState): $rel"
        }
        else {
            Write-Fail "runtime state leaked into the package: $rel (reset/reseed the bundle; or pass -AllowRuntimeState when re-checking a launched bundle)"
        }
    }
}
if ($extraFiles.Count -eq 0 -and $stateHits.Count -eq 0) {
    Write-Ok "no unlisted files and no runtime state in the package (pristine)"
}

# ---------------------------------------------------------------------------
# 4. forbidden state / dev-path checks beyond the allowlist
# ---------------------------------------------------------------------------

$forbiddenExact = @(
    "VitApp/Workspace/Settings/Settings.xml",
    "VitApp/Workspace/default_project.xml",
    "%APPDATA%/Vit-DAW/global_project_config.json"
)
foreach ($rel in $forbiddenExact) {
    if (Test-Path -LiteralPath (Join-Path $BundleRoot ($rel.Replace('/', '\')))) {
        Write-Fail "forbidden runtime state file present: $rel"
    }
}
if ($detectedKind -eq "app" -and -not $singleInstaller) {
    foreach ($lessonMarker in @("coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml")) {
        if (Test-Path -LiteralPath (Join-Path $BundleRoot ($lessonMarker.Replace('/', '\')))) {
            Write-Warn "app bundle unexpectedly contains lesson content: $lessonMarker (double-package rule: lesson content belongs to the project package)"
        }
    }
}
if ($detectedKind -eq "project" -and (Test-Path -LiteralPath (Join-Path $BundleRoot "VitShell"))) {
    Write-Warn "project bundle unexpectedly contains runtime payload (VitShell/); expected lesson-only package"
}
if ($detectedKind -eq "project") {
    $runsRoot = Join-Path $BundleRoot "coord/runs"
    if (Test-Path -LiteralPath $runsRoot) {
        foreach ($f in @(Get-ChildItem -LiteralPath $runsRoot -Recurse -File -Force)) {
            $rel = Get-RelativePath -BaseDir $BundleRoot -FullPath $f.FullName
            if ($rel -ne "coord/runs/LESSON-READINGS-1/readings.yaml") {
                Write-Fail "project package contains an extra run artifact: $rel"
            }
        }
    }
}

# ---------------------------------------------------------------------------
# 5. manifest launch section: every declared path must resolve inside the bundle
# ---------------------------------------------------------------------------

$launch = $manifest.launch
if ($null -eq $launch) {
    Write-Fail "MANIFEST.json has no launch section"
}
else {
    $launchPairs = New-Object System.Collections.ArrayList
    if ($detectedKind -eq "app") {
        # Only real file/dir entries of the launch contract are path-checked;
        # config scalars (status_port, agent_http_addr, lesson_env_contract) and
        # "user_config_dir" (created on first launch, intentionally absent from a
        # pristine package) are validated by other checks.
        $appPathKeys = @(
            "vit_shell_exe", "godot_exe", "godot_console_exe", "godot_project_dir",
            "agent_exe", "hub_exe", "kernel_exe", "webui_dist"
        )
        foreach ($key in $appPathKeys) {
            if ($null -eq $launch.PSObject.Properties[$key]) { continue }
            $value = [string]$launch.PSObject.Properties[$key].Value
            if ([string]::IsNullOrWhiteSpace($value)) { continue }
            [void]$launchPairs.Add([pscustomobject]@{ Name = "launch.$key"; Rel = $value })
        }
        if ($null -ne $launch.PSObject.Properties["user_config_dir"]) {
            $ucd = [string]$launch.PSObject.Properties["user_config_dir"].Value
            if ([string]::IsNullOrWhiteSpace($ucd) -or $ucd -match '^[A-Za-z]:' -or $ucd.StartsWith("/")) {
                Write-Fail "MANIFEST launch.user_config_dir is not a package-relative path: '$ucd'"
            }
            elseif (-not $AllowRuntimeState -and (Test-Path -LiteralPath (Join-Path $BundleRoot ($ucd.Replace('/', '\'))))) {
                Write-Fail "MANIFEST launch.user_config_dir exists in a pristine package: $ucd"
            }
            else { Write-Ok "user config dir is package-relative: $ucd (created on first launch)" }
        }
        if ($singleInstaller) {
            # 611: the merged lesson layout and the bundled-resource root are part of the
            # app package launch contract; every declared path must resolve in the bundle.
            $lessonProp = $launch.PSObject.Properties["lesson"]
            if ($null -eq $lessonProp -or $null -eq $lessonProp.Value) {
                Write-Fail "single-installer app MANIFEST has no launch.lesson section"
            }
            else {
                $lessonLaunch = $lessonProp.Value
                foreach ($key in @("document", "bank", "seed_manifest", "wav_manifest", "example_project")) {
                    $p = $lessonLaunch.PSObject.Properties[$key]
                    if ($null -ne $p) {
                        [void]$launchPairs.Add([pscustomobject]@{ Name = "lesson.$key"; Rel = [string]$p.Value })
                    }
                }
                $corpusProp = $lessonLaunch.PSObject.Properties["corpus"]
                if ($null -ne $corpusProp) {
                    foreach ($corpusRel in @($corpusProp.Value)) {
                        [void]$launchPairs.Add([pscustomobject]@{ Name = "lesson.corpus"; Rel = [string]$corpusRel })
                    }
                }
                $lessonRootVal = if ($null -ne $lessonLaunch.PSObject.Properties["lesson_root"]) { [string]$lessonLaunch.PSObject.Properties["lesson_root"].Value } else { "" }
                if ($lessonRootVal -ne ".") {
                    Write-Fail "single-installer app MANIFEST launch.lesson.lesson_root must be '.' (merged layout; got '$lessonRootVal')"
                }
            }
            $bresProp = $launch.PSObject.Properties["bundled_resources"]
            if ($null -eq $bresProp -or $null -eq $bresProp.Value) {
                Write-Fail "single-installer app MANIFEST has no launch.bundled_resources section"
            }
            else {
                $bresLaunch = $bresProp.Value
                foreach ($key in @("vst3", "soundfont", "licenses_root")) {
                    $p = $bresLaunch.PSObject.Properties[$key]
                    if ($null -ne $p) {
                        [void]$launchPairs.Add([pscustomobject]@{ Name = "bundled_resources.$key"; Rel = [string]$p.Value })
                    }
                }
            }
        }
    }
    else {
        $lesson = $launch.lesson
        if ($null -eq $lesson) { Write-Fail "project MANIFEST has no launch.lesson section" }
        else {
            [void]$launchPairs.Add([pscustomobject]@{ Name = "lesson.document"; Rel = [string]$lesson.document })
            [void]$launchPairs.Add([pscustomobject]@{ Name = "lesson.bank"; Rel = [string]$lesson.bank })
            [void]$launchPairs.Add([pscustomobject]@{ Name = "lesson.seed_manifest"; Rel = [string]$lesson.seed_manifest })
            [void]$launchPairs.Add([pscustomobject]@{ Name = "lesson.wav_manifest"; Rel = [string]$lesson.wav_manifest })
            foreach ($corpusRel in @($lesson.corpus)) {
                [void]$launchPairs.Add([pscustomobject]@{ Name = "lesson.corpus"; Rel = [string]$corpusRel })
            }
            if ($null -ne $launch.PSObject.Properties["example_project"]) {
                [void]$launchPairs.Add([pscustomobject]@{ Name = "example_project"; Rel = [string]$launch.example_project })
            }
        }
    }
    $launchMissing = 0
    foreach ($pair in $launchPairs) {
        $rel = $pair.Rel.Replace('/', '\')
        if ([string]::IsNullOrWhiteSpace($pair.Rel) -or $pair.Rel -eq ".") { continue }
        $fullPath = Join-Path $BundleRoot $rel
        if (-not (Test-Path -LiteralPath $fullPath)) {
            Write-Fail "MANIFEST launch.$($pair.Name) points to a missing bundle path: $($pair.Rel)"
            $launchMissing++
        }
    }
    if ($launchMissing -eq 0 -and $launchPairs.Count -gt 0) {
        Write-Ok "MANIFEST launch paths resolve inside the bundle ($($launchPairs.Count) entries)"
    }
    else {
        Write-Fail "MANIFEST launch path check failed ($launchMissing missing, $($launchPairs.Count) checked)"
    }
}

# ---------------------------------------------------------------------------
# 6. key files + launch script contract
# ---------------------------------------------------------------------------

$scriptTokens = @(
    "--dev-root",
    "--godot-exe",
    "--godot-project-dir",
    "VIT_DAW_DEV_ROOT",
    "VIT_DAW_USER_CONFIG_DIR",
    '$PSScriptRoot'
)

function Assert-KeyFiles {
    param([string[]]$KeyFiles, [string]$Label)
    $missing = 0
    foreach ($rel in $KeyFiles) {
        $full = Join-Path $BundleRoot ($rel.Replace('/', '\'))
        if (-not (Test-Path -LiteralPath $full)) {
            Write-Fail "$Label key file missing: $rel"
            $missing++
        }
    }
    if ($missing -eq 0) { Write-Ok "$Label key files present ($($KeyFiles.Count) checked)" }
}

if ($detectedKind -eq "app") {
    $godotExeRel = [string]$launch.godot_exe
    $appKeyFiles = @(
        "VitShell/VitShell.exe",
        "VitShell/WebView2Loader.dll",
        "frontend/project.godot",
        "frontend/app/startup/start_page.tscn",
        "frontend/extension/vit_extension.gdextension",
        "frontend/extension/bin/vit_extension.windows.template_release.x86_64.dll",
        "frontend/extension/bin/WebView2Loader.dll",
        "agent/bin/VitAgent.exe",
        "agent/bin/VspHub.exe",
        "agent/webui/dist/index.html",
        "VitApp/build/VitApp_artefacts/Release/VitApp.exe",
        "VitApp/CMakeLists.txt",
        "Start-VitDAW.ps1",
        "启动VitDAW.cmd",
        "Reset-VitDAW.ps1",
        "RUNBOOK.md"
    )
    if (-not [string]::IsNullOrWhiteSpace($godotExeRel)) { $appKeyFiles += $godotExeRel }
    Assert-KeyFiles -KeyFiles $appKeyFiles -Label "app"
    if ($singleInstaller) {
        # 611: merged lesson layout + the three readings volumes + bundled audio resource root.
        # Every path is package-relative; names come from MANIFEST launch.bundled_resources
        # when present (assembly writes them) with the frozen layout as fallback.
        $vst3Rel = "resources/vst3/juicysfplugin.vst3"
        $sfRel = "resources/soundfonts/GeneralUser-GS.sf2"
        $licRootRel = "resources/licenses"
        if ($null -ne $launch -and $null -ne $launch.PSObject.Properties["bundled_resources"]) {
            $bresLaunch = $launch.PSObject.Properties["bundled_resources"].Value
            if ($null -ne $bresLaunch) {
                $vst3Prop = $bresLaunch.PSObject.Properties["vst3"]
                if ($null -ne $vst3Prop -and -not [string]::IsNullOrWhiteSpace([string]$vst3Prop.Value)) { $vst3Rel = [string]$vst3Prop.Value }
                $sfProp = $bresLaunch.PSObject.Properties["soundfont"]
                if ($null -ne $sfProp -and -not [string]::IsNullOrWhiteSpace([string]$sfProp.Value)) { $sfRel = [string]$sfProp.Value }
                $licProp = $bresLaunch.PSObject.Properties["licenses_root"]
                if ($null -ne $licProp -and -not [string]::IsNullOrWhiteSpace([string]$licProp.Value)) { $licRootRel = [string]$licProp.Value }
            }
        }
        $siKeyFiles = @(
            "coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml",
            "coord/lesson-designs/music-creation-unit2/lessonbank/bank.yaml",
            "coord/lesson-designs/music-creation-unit2/lessonbank/unit2-core-materials.readings.yaml",
            "coord/lesson-designs/music-creation-unit2/lessonbank/unit2-lieshimuqian.readings.yaml",
            "coord/runs/LESSON-READINGS-1/readings.yaml",
            "coord/lesson-designs/music-creation-unit2/assets/seed-midi-manifest.json",
            "coord/lesson-designs/music-creation-unit2/assets/wav/material-wav-manifest.json",
            $vst3Rel,
            $sfRel,
            ($licRootRel + "/juicysfplugin/LICENSE.txt"),
            ($licRootRel + "/GeneralUser-GS/LICENSE.txt"),
            "resources/README.md",
            "使用说明.md"
        )
        Assert-KeyFiles -KeyFiles $siKeyFiles -Label "single-installer app (merged lesson + bundled resources)"
        foreach ($readingsRel in @(
                "coord/runs/LESSON-READINGS-1/readings.yaml",
                "coord/lesson-designs/music-creation-unit2/lessonbank/unit2-core-materials.readings.yaml",
                "coord/lesson-designs/music-creation-unit2/lessonbank/unit2-lieshimuqian.readings.yaml")) {
            $readingsFull = Join-Path $BundleRoot ($readingsRel.Replace('/', '\'))
            if ((Test-Path -LiteralPath $readingsFull -PathType Leaf) -and (Get-Item -LiteralPath $readingsFull).Length -eq 0) {
                Write-Fail "single-installer app has an empty readings volume: $readingsRel"
            }
        }
        $siVitCount = @(Get-ChildItem -LiteralPath (Join-Path $BundleRoot "example-project") -Filter "*.vit" -File -ErrorAction SilentlyContinue).Count
        if ($siVitCount -eq 0) { Write-Fail "single-installer app has no example .vit under example-project/" }
        else { Write-Ok "single-installer app example project present ($siVitCount .vit file(s))" }
        $depLicenseDir = Join-Path $BundleRoot ($licRootRel.Replace('/', '\') + "\juicysfplugin\licenses_of_dependencies")
        $depLicenseCount = @(Get-ChildItem -LiteralPath $depLicenseDir -File -ErrorAction SilentlyContinue).Count
        if ($depLicenseCount -eq 0) {
            Write-Fail "single-installer app is missing Juicy SF dependency license texts: $licRootRel/juicysfplugin/licenses_of_dependencies"
        }
        else { Write-Ok "single-installer app bundled license texts present ($depLicenseCount dependency license file(s))" }
    }
    if (-not (Test-Path -LiteralPath (Join-Path $BundleRoot "VitApp\Source") -PathType Container)) {
        Write-Fail "app key directory missing: VitApp/Source (required by kernel project-root detection; see RECON.md section 2)"
    }
    if (-not (Test-Path -LiteralPath (Join-Path $BundleRoot "installer"))) {
        Write-Fail "app installer directory missing: installer/ (generated Inno script + icon)"
    }
    foreach ($rel in @(Get-ChildItem -LiteralPath (Join-Path $BundleRoot "installer") -File -Filter "VitDAW_setup_*.iss" -ErrorAction SilentlyContinue)) {
        if ($null -eq $rel) { Write-Fail "installer/VitDAW_setup_*.iss missing in app bundle" }
    }

    $startScriptPath = Join-Path $BundleRoot "Start-VitDAW.ps1"
    if (-not (Test-Path -LiteralPath $startScriptPath -PathType Leaf)) {
        Write-Fail "launch script missing: Start-VitDAW.ps1"
    }
    else {
        $startText = [System.IO.File]::ReadAllText($startScriptPath)
        $missingTokens = @()
        foreach ($token in $scriptTokens) {
            if ($startText.IndexOf($token, [System.StringComparison]::Ordinal) -lt 0) { $missingTokens += $token }
        }
        if ($missingTokens.Count -gt 0) {
            Write-Fail "Start-VitDAW.ps1 missing expected launch tokens: $($missingTokens -join ', ')"
        }
        else {
            Write-Ok "Start-VitDAW.ps1 launch contract tokens present"
        }
        foreach ($offender in @("D:/Vit_DAW", "D:\Vit_DAW", "D:/Godot")) {
            if ($startText.IndexOf($offender, [System.StringComparison]::OrdinalIgnoreCase) -ge 0) {
                Write-Fail "Start-VitDAW.ps1 leaks a dev-machine absolute path '$offender' (self-contained contract violated)"
            }
        }
        foreach ($lessonEnv in @("VIT_LESSON_DOCUMENT_PATH", "VIT_LESSON_BANK_PATH", "VIT_LESSON_CORPUS_PATHS", "VIT_LESSON_SEED_MANIFEST", "VIT_LESSON_MATERIAL_WAV_MANIFEST")) {
            if ($startText.IndexOf($lessonEnv, [System.StringComparison]::Ordinal) -lt 0) {
                Write-Warn "Start-VitDAW.ps1 does not reference $lessonEnv (lesson project package hook may be missing)"
            }
        }
        if ($singleInstaller) {
            # 611: no-arg launch (desktop / start menu) must resolve the merged lesson layout.
            $mergedLayoutToken = 'coord\lesson-designs\music-creation-unit2'
            if ($startText.IndexOf($mergedLayoutToken, [System.StringComparison]::Ordinal) -lt 0) {
                Write-Fail "Start-VitDAW.ps1 lacks the merged-layout lesson-root candidate '$mergedLayoutToken' (no-arg launch would degrade to bank_not_ready)"
            }
            else { Write-Ok "Start-VitDAW.ps1 has the merged-layout lesson-root candidate (no-arg launch)" }
        }
    }
    $cmdPath = Join-Path $BundleRoot "启动VitDAW.cmd"
    if (Test-Path -LiteralPath $cmdPath -PathType Leaf) {
        $cmdText = [System.IO.File]::ReadAllText($cmdPath)
        if ($cmdText.IndexOf("Start-VitDAW.ps1", [System.StringComparison]::Ordinal) -lt 0) {
            Write-Fail "启动VitDAW.cmd does not delegate to Start-VitDAW.ps1"
        }
        else { Write-Ok "启动VitDAW.cmd delegates to Start-VitDAW.ps1" }
    }
    if (-not [string]::IsNullOrWhiteSpace($godotExeRel)) {
        $godotDirRel = Split-Path -Parent $godotExeRel
        $godotDirFull = Join-Path $BundleRoot ($godotDirRel.Replace('/', '\'))
        if (Test-Path -LiteralPath $godotDirFull -PathType Container) {
            $guiExes = @(Get-ChildItem -LiteralPath $godotDirFull -File -Filter "*_win64.exe" |
                    Where-Object { $_.Name -notmatch '_console\.exe$' })
            if ($guiExes.Count -eq 0) { Write-Fail "no Godot GUI editor exe under bundle/$godotDirRel" }
            else { Write-Ok "Godot editor exe present: $($guiExes[0].Name)" }
        }
    }
}

if ($detectedKind -eq "project") {
    $projectKeyFiles = @(
        "coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml",
        "coord/lesson-designs/music-creation-unit2/lessonbank/bank.yaml",
        "coord/lesson-designs/music-creation-unit2/lessonbank/unit2-core-materials.readings.yaml",
        "coord/lesson-designs/music-creation-unit2/lessonbank/unit2-lieshimuqian.readings.yaml",
        "coord/lesson-designs/music-creation-unit2/assets/seed-midi-manifest.json",
        "coord/lesson-designs/music-creation-unit2/assets/wav/material-wav-manifest.json",
        "coord/runs/LESSON-READINGS-1/readings.yaml",
        "RUNBOOK.md"
    )
    $exampleRel = ""
    if ($null -ne $launch -and $null -ne $launch.PSObject.Properties["example_project"]) {
        $exampleRel = [string]$launch.example_project
        if (-not [string]::IsNullOrWhiteSpace($exampleRel)) { $projectKeyFiles += $exampleRel }
    }
    Assert-KeyFiles -KeyFiles $projectKeyFiles -Label "project"
    $vitCount = @(Get-ChildItem -LiteralPath (Join-Path $BundleRoot "example-project") -Filter "*.vit" -File -ErrorAction SilentlyContinue).Count
    if ($vitCount -eq 0) { Write-Fail "project package has no example .vit under example-project/" }
    else { Write-Ok "example project present ($vitCount .vit file(s))" }
}

# ---------------------------------------------------------------------------
# 7. result
# ---------------------------------------------------------------------------

if ($Warnings.Count -gt 0) {
    Write-Host "[$ScriptId] warnings: $($Warnings.Count)" -ForegroundColor Yellow
}
if ($Failures.Count -gt 0) {
    Write-Host ""
    Write-Host "[$ScriptId] RESULT: FAIL ($($Failures.Count) issue(s))" -ForegroundColor Red
    exit 1
}
Write-Host ""
Write-Host ("[$ScriptId] RESULT: PASS -- {0} ({1}) files={2} size={3:N1} MB freeze={4}" -f `
        $packageName, $detectedKind, $manifestMap.Count, ($checkedBytes / 1MB), $freezeCommit) -ForegroundColor Green
exit 0
