#requires -Version 5.1
<#
.SYNOPSIS
    590 PC-BUNDLE-1: assemble the exhibition PC packages for Vit-DAW.

.DESCRIPTION
    Builds two packages out of a frozen commit plus the locally built runtime payload:
      * App package    : VitShell host + Godot editor runtime + Go agent + webui dist +
                         VitApp kernel + VspHub + launch/reset scripts + MANIFEST/RUNBOOK
                         (NO lesson content). The package root is the `--dev-root` handed
                         to VitShell, so it mirrors the trimmed dev-checkout layout the
                         agent/runtimehost resolves (see RECON.md section 2).
      * Project package: frozen lesson material copied from the commit via `git archive`
                         (`coord/lesson-designs/music-creation-unit2/**` +
                         `coord/runs/LESSON-READINGS-1/readings.yaml`), an example `.vit`
                         project, MANIFEST/RUNBOOK.

    Zero-stack: this script never starts VitShell / VitApp kernel / VitAgent / Godot.
    It only copies files, hashes them and writes a manifest. Real launch verification is
    performed by the lead in a registered runtime-stack window.

    Runtime binaries (kernel/agent/hub/VitShell/Godot/webui dist) are build products and
    are NOT committed to git; they are copied from the dev checkouts
    (-RuntimeSourceRoot / -FrontendRoot / -GodotDir) with their provenance (git HEADs)
    recorded in MANIFEST.json. Lesson content is extracted from the freeze commit itself
    with `git archive`, so a dirty working tree cannot leak into the project package.

    Single-installer mode (`-SingleInstaller`, card 611 EDU-INSTALLER-SINGLE-SETUP-1)
    folds the frozen lesson payload, the example project and the bundled audio assets
    (Juicy SF VST3 + GeneralUser GS soundfont + their license texts) into the app package
    under {app}\coord\lesson-designs\music-creation-unit2\..., {app}\example-project\...
    and {app}\resources\{vst3,soundfonts,licenses}\..., then generates ONE interactive
    Inno Setup installer (normal wizard: install-directory page + optional desktop-icon
    task, dependencies still embedded and installed only when missing, one UAC). The
    generated Start-VitDAW.ps1 already treats the merged layout as a lesson-root
    candidate, so desktop / start-menu / 启动VitDAW.cmd launches need no -LessonRoot
    (logs\launcher.log then shows lesson-root=<install dir> and corpus=3). The legacy
    two-package delivery (App + Project, one-click cmd in a zip) is available without
    the switch; the one-click cmd is no longer generated in either mode.

.PARAMETER Commit
    Freeze commit (sha / ref) used for lesson content and the version manifest. Default: HEAD.

.PARAMETER OutDir
    Output root directory (must be OUTSIDE the git working tree). Default:
    D:/Vit_DAW_handtest/_pkg

.PARAMETER Mode
    App | Project | All (default All).

.PARAMETER PackageVersion
    Version string used in package/installer names. Default: 0.94

.PARAMETER RuntimeSourceRoot
    Dev checkout that contains the built runtime payload (agent/bin, VitApp/build,
    agent/webui/dist). Default: $env:VIT_DAW_RUNTIME_SOURCE, else D:/Vit_DAW when it
    exists, else the repo root itself.

.PARAMETER FrontendRoot
    Godot frontend project root. Default: $env:VIT_DAW_FRONTEND_ROOT, else
    D:/Godot/project/vit-daw-frontend.

.PARAMETER GodotDir
    Directory containing the Godot editor executables. Default: $env:VIT_DAW_GODOT_DIR,
    else D:/Godot.

.PARAMETER ExampleProject
    `.vit` file used as the example project in the project package. Default: the frozen
    copy of coord/fixtures/legame/手测·小星星乐局.vit from the commit. Lead should pass a
    clean project produced in the handtest stack for the final exhibition package.

.PARAMETER ExampleSidecar
    Optional sidecar directory to copy next to the example project (`*.vit_project/` or
    `.vit_agent/` home). Copied as-is under example-project/.

.PARAMETER MinimalFrontend
    Drop addons/godot_cef and the .godot import cache from the app package. Package gets
    smaller but the first Godot start must re-import every asset (EXR import is slow).
    Default is the safe set (CEF + cache), see RECON.md section 4.

.PARAMETER BuildBundleZip
    Also pack the delivery into <OutDir>/Vit_DAW_Edu_<ver>_<date>_<short>.zip. In
    -SingleInstaller mode the zip contains only the Setup.exe (the single deliverable);
    the former `一键安装并启动.cmd` + `使用说明.md` zip payload was removed by card 611 —
    install-time notes now live inside the installer wizard (InfoBefore/InfoAfter) and in
    the installed `{app}\使用说明.md`.

.PARAMETER SingleInstaller
    Card 611: build the single interactive Edu installer package. The frozen lesson
    payload (`coord/lesson-designs/music-creation-unit2/**` + three readings volumes), the
    example project and the bundled audio assets are merged into the app package
    ({app}\coord\..., {app}\example-project\..., {app}\resources\...), so the one generated
    Setup.exe installs the whole course through the normal Inno wizard (install-directory
    page + optional desktop-icon task). The generated Start-VitDAW.ps1 resolves the merged
    layout with no arguments (desktop / start-menu / 启动VitDAW.cmd), so lesson features no
    longer degrade to bank_not_ready.

.PARAMETER BundledVst3Path
    Path to the bundled Juicy SF VST3 plugin (`juicysfplugin.vst3`, GPLv3). Only used with
    -SingleInstaller. Default: env VIT_DAW_JUICYSF_VST3, else the staged download path
    D:/Vit_DAW_handtest/_staging/juicysfplugin-3.1.0-win-x64/win_x64/VST3/juicysfplugin.vst3
    when present.

.PARAMETER BundledSoundFontPath
    Path to the bundled GeneralUser GS soundfont (`GeneralUser-GS.sf2`, GeneralUser GS
    License v2.0). Only used with -SingleInstaller. Default: env VIT_DAW_GENERALUSER_SF2,
    else the staged download path
    D:/Vit_DAW_handtest/_staging/GeneralUser_GS_v2.0.3/GeneralUser-GS/GeneralUser-GS.sf2
    when present.

.PARAMETER MakeInstaller
    Run Inno Setup 6 (ISCC.exe) on the generated .iss and emit the setup exe into -OutDir.
    Default: generate the .iss only (no compile).

.PARAMETER InnoCompiler
    Path to ISCC.exe. Auto-detected from Program Files when -MakeInstaller is used.

.PARAMETER VcRedistPath
    Optional vc_redist.x64.exe to bundle into the installer (VC++ 2015-2022 x64).

.PARAMETER RequireSourceCommit
    Fail when the runtime source checkout HEAD differs from the freeze commit.

.PARAMETER Force
    Overwrite an existing package directory (only directories under -OutDir whose leaf
    name starts with VitDAW-App-/VitDAW-Project- are ever removed).

.PARAMETER DryRun
    Print the full assembly plan (sources, file counts, sizes, layout, launch arguments)
    without writing anything. Exit 0 when every required source is present.

.EXAMPLE
    powershell -NoProfile -ExecutionPolicy Bypass -File scripts/assemble_exhibition_bundle.ps1 -DryRun

.EXAMPLE
    powershell -NoProfile -ExecutionPolicy Bypass -File scripts/assemble_exhibition_bundle.ps1 `
        -Commit 24bd26a80 -OutDir D:/Vit_DAW_handtest/_pkg -Mode All -MakeInstaller

.EXAMPLE
    # 611 Edu single interactive installer: one Setup.exe with the course + audio assets
    powershell -NoProfile -ExecutionPolicy Bypass -File scripts/assemble_exhibition_bundle.ps1 `
        -SingleInstaller -MakeInstaller -RuntimeSourceRoot D:/Vit_DAW
#>
[CmdletBinding()]
param(
    [string]$Commit = "HEAD",
    [string]$OutDir = "D:/Vit_DAW_handtest/_pkg",
    [ValidateSet("App", "Project", "All")]
    [string]$Mode = "All",
    [string]$PackageVersion = "0.94",
    [string]$RuntimeSourceRoot = "",
    [string]$FrontendRoot = "",
    [string]$GodotDir = "",
    [string]$ExampleProject = "",
    [string]$ExampleSidecar = "",
    [switch]$MinimalFrontend,
    [switch]$MakeInstaller,
    [switch]$BuildBundleZip,
    [switch]$SingleInstaller,
    [string]$BundledVst3Path = "",
    [string]$BundledSoundFontPath = "",
    [string]$InnoCompiler = "",
    [string]$VcRedistPath = "",
    [switch]$RequireSourceCommit,
    [switch]$Force,
    [switch]$DryRun
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

# Clean fail-closed UX for a non-interactive packaging script: every terminating
# error ends up as one readable [FAIL] line + exit code 2 (no stack trace noise).
trap {
    Write-Host "[590-PC-BUNDLE-1][FAIL] $($_.Exception.Message)" -ForegroundColor Red
    exit 2
}

# Native git output is UTF-8; pin the console/output encoding so `git log/show`
# text (Chinese commit subjects) is decoded deterministically instead of via the
# host OEM code page (Windows PowerShell 5.1 decodes native stdout with
# [Console]::OutputEncoding).
try { [Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false) } catch { }
$OutputEncoding = New-Object System.Text.UTF8Encoding($false)

$ScriptId = "590-PC-BUNDLE-1"
$ScriptVersion = "1.0.0"
$Utf8Bom = New-Object System.Text.UTF8Encoding($true)
$Utf8NoBom = New-Object System.Text.UTF8Encoding($false)
$Ascii = New-Object System.Text.ASCIIEncoding

$RepoRoot = Split-Path -Parent $PSScriptRoot
if (-not (Test-Path -LiteralPath (Join-Path $RepoRoot "AGENTS.md"))) {
    throw "[$ScriptId] cannot resolve repo root from script path: $PSScriptRoot"
}

# ---------------------------------------------------------------------------
# helpers
# ---------------------------------------------------------------------------

$script:Problems = New-Object System.Collections.ArrayList

function Add-Problem {
    param([string]$Message)
    [void]$script:Problems.Add($Message)
}

function Flush-Problems {
    param([string]$Context)
    if ($script:Problems.Count -eq 0) { return }
    Write-Host ""
    Write-Host "[$ScriptId][FAIL] $Context ($($script:Problems.Count) item(s)):" -ForegroundColor Red
    foreach ($p in $script:Problems) { Write-Host "  - $p" -ForegroundColor Red }
    throw "[$ScriptId] $Context failed; fix the items above and re-run (fail-closed)."
}

function Write-Info { param([string]$Message) Write-Host "[$ScriptId] $Message" }
function Write-Step { param([string]$Message) Write-Host "[$ScriptId] $Message" -ForegroundColor Cyan }

function Resolve-NativePath {
    param([Parameter(Mandatory = $true)][string]$Path)
    $full = [System.IO.Path]::GetFullPath($Path)
    return $full.Replace('\', '/').TrimEnd('/')
}

function Test-IsUnder {
    param([string]$Child, [string]$Parent)
    $c = $Child.Replace('\', '/').TrimEnd('/') + '/'
    $p = $Parent.Replace('\', '/').TrimEnd('/') + '/'
    return $c.StartsWith($p, [System.StringComparison]::OrdinalIgnoreCase)
}

function Invoke-Git {
    param([string[]]$GitArgs)
    $out = & git -C $RepoRoot @GitArgs 2>&1
    if ($LASTEXITCODE -ne 0) {
        throw "[$ScriptId] git $($GitArgs -join ' ') failed (exit $LASTEXITCODE): $out"
    }
    return ($out -join "`n")
}

function Resolve-FreezeCommit {
    param([string]$CommitRef)
    $sha = (Invoke-Git @("rev-parse", "--verify", "$CommitRef^{commit}")).Trim()
    if ($sha -notmatch '^[0-9a-f]{40}$') {
        throw "[$ScriptId] cannot resolve commit '$CommitRef' to a sha (got '$sha')"
    }
    $meta = (Invoke-Git @("show", "-s", "--format=%ci%n%s", $sha)).Trim()
    $lines = $meta -split "`n", 2
    return [pscustomobject]@{
        Sha      = $sha
        Short    = $sha.Substring(0, 9)
        Date     = $lines[0].Trim()
        Subject  = if ($lines.Count -gt 1) { $lines[1].Trim() } else { "" }
        Ref      = $CommitRef
    }
}

function Get-GitHeadInfo {
    param([string]$Root)
    if (-not (Test-Path -LiteralPath (Join-Path $Root ".git"))) {
        return [pscustomobject]@{ Available = $false; Head = ""; Branch = ""; DirtyCount = 0 }
    }
    $head = (& git -C $Root rev-parse HEAD 2>$null)
    if ($LASTEXITCODE -ne 0 -or [string]::IsNullOrWhiteSpace(($head -join ""))) {
        return [pscustomobject]@{ Available = $false; Head = ""; Branch = ""; DirtyCount = 0 }
    }
    $branch = (& git -C $Root rev-parse --abbrev-ref HEAD 2>$null) -join ""
    $status = @(& git -C $Root status --porcelain 2>$null)
    return [pscustomobject]@{
        Available  = $true
        Head       = ($head -join "").Trim()
        Branch     = $branch.Trim()
        DirtyCount = @($status | Where-Object { $_ -ne $null -and $_ -ne "" }).Count
    }
}

function Get-PathStats {
    param([string]$Path)
    if (-not (Test-Path -LiteralPath $Path)) {
        return [pscustomobject]@{ Exists = $false; Files = 0; Bytes = [int64]0 }
    }
    $item = Get-Item -LiteralPath $Path -Force
    if (-not $item.PSIsContainer) {
        return [pscustomobject]@{ Exists = $true; Files = 1; Bytes = [int64]$item.Length }
    }
    $files = @(Get-ChildItem -LiteralPath $Path -Recurse -File -Force -ErrorAction Stop |
            Where-Object { -not (Test-IsJunkFile $_.Name) })
    $bytes = [int64]0
    foreach ($f in $files) { $bytes += $f.Length }
    return [pscustomobject]@{ Exists = $true; Files = $files.Count; Bytes = $bytes }
}

function Test-IsJunkFile {
    param([string]$Name)
    # interrupted-build temp copies (~foo.dll~RF123.TMP) and stray tmp files must never ship
    if ($Name.StartsWith("~")) { return $true }
    if ($Name.EndsWith(".tmp", [System.StringComparison]::OrdinalIgnoreCase)) { return $true }
    if ($Name.EndsWith(".TMP", [System.StringComparison]::OrdinalIgnoreCase)) { return $true }
    return $false
}

function Get-GitTreeStats {
    param([string]$Sha, [string[]]$Paths)
    $gitArgs = @("ls-tree", "-r", "-l", $Sha, "--") + $Paths
    $lines = @((Invoke-Git $gitArgs) -split "`n" | Where-Object { $_ -ne "" })
    $bytes = [int64]0
    foreach ($line in $lines) {
        $m = [regex]::Match($line, '^\d+ blob [0-9a-f]+\s+(\d+)\t')
        if (-not $m.Success) {
            throw "[$ScriptId] unexpected git ls-tree line: $line"
        }
        $bytes += [int64]$m.Groups[1].Value
    }
    return [pscustomobject]@{ Exists = ($lines.Count -gt 0); Files = $lines.Count; Bytes = $bytes }
}

function Format-Size {
    param([int64]$Bytes)
    if ($Bytes -ge 1GB) { return ("{0:N2} GB" -f ($Bytes / 1GB)) }
    if ($Bytes -ge 1MB) { return ("{0:N1} MB" -f ($Bytes / 1MB)) }
    if ($Bytes -ge 1KB) { return ("{0:N1} KB" -f ($Bytes / 1KB)) }
    return "$Bytes B"
}

function New-Directory {
    param([string]$Path)
    if (-not (Test-Path -LiteralPath $Path)) {
        New-Item -ItemType Directory -Path $Path -Force | Out-Null
    }
}

function Copy-RuntimeFile {
    param([string]$Source, [string]$Dest, [string]$Label)
    New-Directory (Split-Path -Parent $Dest)
    Copy-Item -LiteralPath $Source -Destination $Dest -Force
    Write-Verbose "copy[$Label] $Source -> $Dest"
}

function Copy-RuntimeTree {
    param([string]$SourceDir, [string]$DestDir, [string]$Label)
    New-Directory $DestDir
    $rc = @($SourceDir, $DestDir, "/E", "/R:1", "/W:1", "/NFL", "/NDL", "/NJH", "/NJS", "/NP",
        "/XF", "~*", "*.tmp", "*.TMP")
    $out = & robocopy @rc 2>&1
    $code = $LASTEXITCODE
    if ($code -ge 8) {
        throw "[$ScriptId] robocopy [$Label] failed (exit $code): $($out -join ' | ')"
    }
    Write-Verbose "copy-tree[$Label] $SourceDir -> $DestDir"
}

function Write-TextFile {
    param([string]$Path, [string]$Content, [ValidateSet("utf8bom", "utf8", "ascii")][string]$Encoding = "utf8bom")
    New-Directory (Split-Path -Parent $Path)
    switch ($Encoding) {
        "utf8bom" { [System.IO.File]::WriteAllText($Path, $Content, $Utf8Bom) }
        "utf8"    { [System.IO.File]::WriteAllText($Path, $Content, $Utf8NoBom) }
        "ascii"   { [System.IO.File]::WriteAllText($Path, $Content, $Ascii) }
    }
}

function Extract-GitPaths {
    param([string]$Sha, [string[]]$Paths, [string]$DestDir)
    New-Directory $DestDir
    $tar = Join-Path $env:TEMP ("vitdaw-bundle-" + [guid]::NewGuid().ToString("N") + ".tar")
    try {
        $archiveArgs = @("-C", $RepoRoot, "archive", "--format=tar", "-o", $tar, $Sha, "--") + $Paths
        & git @archiveArgs 2>&1 | Out-Null
        if ($LASTEXITCODE -ne 0) {
            throw "[$ScriptId] git archive failed (exit $LASTEXITCODE) for paths: $($Paths -join ', ')"
        }
        if (-not (Test-Path -LiteralPath $tar)) {
            throw "[$ScriptId] git archive produced no tar: $tar"
        }
        $tarExe = Get-Command tar.exe -ErrorAction SilentlyContinue
        if ($null -eq $tarExe) {
            throw "[$ScriptId] tar.exe not found (required to extract git archive); use Windows 10 1803+"
        }
        # Windows bsdtar decodes tar member names with the system ANSI codepage by
        # default -> UTF-8 (Chinese) filenames in this repo would be extracted as
        # mojibake. Force UTF-8 header charset (bsdtar >= 3.8); fall back to a plain
        # extraction (all lesson payload names are ASCII) when unsupported.
        & $tarExe.Source --options hdrcharset=UTF-8 -xf $tar -C $DestDir 2>&1 | Out-Null
        if ($LASTEXITCODE -ne 0) {
            Write-Info "[warn] bsdtar --options hdrcharset=UTF-8 unsupported; retrying plain extraction (ASCII payload paths only)"
            & $tarExe.Source -xf $tar -C $DestDir 2>&1 | Out-Null
        }
        if ($LASTEXITCODE -ne 0) {
            throw "[$ScriptId] tar extraction failed (exit $LASTEXITCODE): $tar -> $DestDir"
        }
    }
    finally {
        if (Test-Path -LiteralPath $tar) { Remove-Item -LiteralPath $tar -Force -ErrorAction SilentlyContinue }
    }
}

function Resolve-FirstExisting {
    param([string[]]$Candidates)
    foreach ($c in $Candidates) {
        if (-not [string]::IsNullOrWhiteSpace($c) -and (Test-Path -LiteralPath $c)) { return $c }
    }
    return ""
}

# 611: the Juicy SF release keeps LICENSE.txt / README.txt / licenses_of_dependencies one
# level above the plugin directory (win_x64\, not win_x64\VST3\), so walk a few ancestors
# instead of hard-coding a single layout.
function Resolve-BundledLicenseDir {
    param([string]$StartDir)
    $dir = $StartDir
    for ($i = 0; $i -lt 4 -and -not [string]::IsNullOrWhiteSpace($dir); $i++) {
        if ((Test-Path -LiteralPath (Join-Path $dir "LICENSE.txt") -PathType Leaf) -and
            (Test-Path -LiteralPath (Join-Path $dir "licenses_of_dependencies") -PathType Container)) {
            return $dir
        }
        $parent = Split-Path -Parent $dir
        if ([string]::IsNullOrWhiteSpace($parent) -or $parent -eq $dir) { break }
        $dir = $parent
    }
    return ""
}

# 611: shared example-project payload writer. Used by the legacy project package and by
# the single-installer app package (merged layout, {app}\example-project\).
# Extraction is byte-verified against the frozen git blob, so the example project that
# ships inside Setup.exe is provably the frozen fixture.
function New-ExampleProjectPayload {
    param([string]$ExampleDir, [string]$PackageRoot)
    New-Directory $ExampleDir
    if ($exampleProjectSource.StartsWith("git:")) {
        $fixtureTmp = Join-Path $env:TEMP ("vitdaw-fixture-" + [guid]::NewGuid().ToString("N"))
        try {
            Extract-GitPaths -Sha $freeze.Sha -Paths @($exampleFixtureGitPath) -DestDir $fixtureTmp
            $fixtureSrc = Join-Path $fixtureTmp ($exampleFixtureGitPath.Replace('/', '\'))
            if (-not (Test-Path -LiteralPath $fixtureSrc)) {
                throw "[$ScriptId] example fixture extraction failed: $fixtureSrc"
            }
            $vit = Get-ChildItem -LiteralPath $fixtureSrc -Filter "*.vit" -File | Select-Object -First 1
            if ($null -eq $vit) { throw "[$ScriptId] no .vit found in fixture dir: $fixtureSrc" }
            if ($vit.Name -ne $exampleProjectName) {
                throw "[$ScriptId] example fixture extracted with unexpected filename '$($vit.Name)' (expected '$exampleProjectName'); check bsdtar UTF-8 filename handling"
            }
            $destVit = Join-Path $ExampleDir $vit.Name
            Copy-Item -LiteralPath $vit.FullName -Destination $destVit -Force
            # byte-exact extraction proof against the frozen blob
            $fixtureBlobPath = "$exampleFixtureGitPath/$exampleProjectName"
            $expectedBlob = (Invoke-Git @("rev-parse", "$($freeze.Sha):$fixtureBlobPath")).Trim()
            $actualBlob = (& git -C $RepoRoot hash-object --no-filters -- $destVit 2>&1) -join ""
            if ($actualBlob.Trim() -ne $expectedBlob) {
                throw "[$ScriptId] example project blob mismatch: commit=$expectedBlob extracted=$($actualBlob.Trim()) ($fixtureBlobPath)"
            }
            Write-Step "example project extracted + blob-verified: $($vit.Name) ($($expectedBlob.Substring(0, 12))...)"
            Write-TextFile -Path (Join-Path $ExampleDir "README.md") -Encoding "utf8bom" -Content @"
# 示例工程（冻结 fixture）

- ``$( $vit.Name )``：来自冻结 commit ``$($freeze.Sha)`` 的 ``$exampleFixtureGitPath``（手测乐局模板，VIT1 二进制工程）。
- 打开方式：把本文件复制到可写目录后，在产品里“打开工程”选择它；首次打开/保存后旁边会生成 ``.vit_agent/<uuid>/``、``.vit_history/<uuid>/``、``.vit_derived/<uuid>/`` 侧车（由产品生成，不在本包预置）。
- 最终展演如需产品内新建的干净工程，lead 可在手测窗生成后用 ``-ExampleProject`` 重新组装本包。
"@
        }
        finally {
            if (Test-Path -LiteralPath $fixtureTmp) { Remove-Item -LiteralPath $fixtureTmp -Recurse -Force -ErrorAction SilentlyContinue }
        }
    }
    else {
        Copy-Item -LiteralPath $exampleProjectSource -Destination (Join-Path $ExampleDir $exampleProjectName) -Force
        if (-not [string]::IsNullOrWhiteSpace($exampleSidecarSource)) {
            # 590 修正：侧车必须落在产品约定位置 <project dir>/.vit_agent/<uuid>/，
            # 否则 lesson binding 找不到（真栈验收实测 bound=false）。
            $exampleVitPath = Join-Path $ExampleDir $exampleProjectName
            $sidecarUuid = ""
            # PKG-EXAMPLE-DESIGN-1：VIT1 二进制工程没有 XML 属性，优先从侧车源目录名
            # （.vit_agent/<uuid>）取 uuid；旧 XML 工程保留正则回退。
            $sidecarLeaf = Split-Path -Leaf (Resolve-NativePath $exampleSidecarSource)
            if ($sidecarLeaf -match '^vitproj_[0-9a-f]+$') {
                $sidecarUuid = $sidecarLeaf
            } elseif (Test-Path -LiteralPath $exampleVitPath) {
                $vitText = Get-Content -LiteralPath $exampleVitPath -Raw
                $uuidMatch = [regex]::Match($vitText, 'vit_project_uuid="(vitproj_[0-9a-f]+)"')
                if ($uuidMatch.Success) { $sidecarUuid = $uuidMatch.Groups[1].Value }
            }
            if ([string]::IsNullOrWhiteSpace($sidecarUuid)) { throw "[$ScriptId] cannot resolve vit_project_uuid from $exampleVitPath (binary VIT1: pass -ExampleSidecar pointing at .vit_agent/<uuid>)" }
            Copy-RuntimeTree -SourceDir $exampleSidecarSource -DestDir (Join-Path $ExampleDir ".vit_agent\$sidecarUuid") -Label "example-sidecar"
            # 590/PKG-EXAMPLE-DESIGN-1：把示例工程绑定改写到包内冻结 YAML（原路径可能是
            # 开发树绝对路径，换机后不可读导致面板 gate 失败）。S5 后 binding 有两种：
            # source_kind=design → 包内 design.v2.yaml + 重算 design_sha256；
            # document/旧绑定 → 包内 lesson-document.v0.yaml（原 590 行为）。
            $bindingPath = Join-Path $ExampleDir ".vit_agent\$sidecarUuid\lesson\binding.json"
            if (Test-Path -LiteralPath $bindingPath) {
                $binding = Get-Content -LiteralPath $bindingPath -Raw | ConvertFrom-Json
                if ([string]$binding.source_kind -eq "design") {
                    $packageDesignPath = Join-Path $PackageRoot "coord\lesson-designs\music-creation-unit2\design.v2.yaml"
                    if (-not (Test-Path -LiteralPath $packageDesignPath)) {
                        throw "[$ScriptId] design-bound example requires package design source: $packageDesignPath"
                    }
                    # PKG-EXAMPLE-DESIGN-1：写包内相对路径（Start-VitDAW.ps1 以 app 根为
                    # WorkingDirectory；绝对构建路径换机后不可读）。
                    $binding.document_path = "coord/lesson-designs/music-creation-unit2/design.v2.yaml"
                    $binding.design_sha256 = (Get-FileHash -Algorithm SHA256 -LiteralPath $packageDesignPath).Hash.ToLowerInvariant()
                    $binding.document_sha256 = ""
                } else {
                    $packageDocPath = Join-Path $PackageRoot "coord\lesson-designs\music-creation-unit2\lesson-document.v0.yaml"
                    if (Test-Path -LiteralPath $packageDocPath) {
                        $binding.document_path = "coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml"
                        $binding.document_sha256 = (Get-FileHash -Algorithm SHA256 -LiteralPath $packageDocPath).Hash.ToLowerInvariant()
                    }
                }
                # 无 BOM 写回（Go encoding/json 不接受 BOM；PS5.1 的 -Encoding UTF8 会加 BOM）
                $bindingJson = ($binding | ConvertTo-Json -Depth 8) + "`n"
                [System.IO.File]::WriteAllText($bindingPath, $bindingJson, (New-Object System.Text.UTF8Encoding($false)))
            }
        }
        Write-TextFile -Path (Join-Path $ExampleDir "README.md") -Encoding "utf8bom" -Content @"
# 示例工程

- ``$exampleProjectName``：由 lead/操作者通过 -ExampleProject 指定的示例工程。
- 打开方式：复制到可写目录后在产品里“打开工程”。
"@
    }
}

function Assert-SafeTargetDir {
    param([string]$TargetDir, [string]$OutRoot, [string]$Prefix)
    $t = Resolve-NativePath $TargetDir
    $o = Resolve-NativePath $OutRoot
    if (-not (Test-IsUnder $t $o)) {
        throw "[$ScriptId] refusing to write outside -OutDir`: $t"
    }
    if ($t -eq $o) { throw "[$ScriptId] refusing to use -OutDir itself as a package directory: $t" }
    $leaf = Split-Path -Leaf $t
    if (-not $leaf.StartsWith($Prefix)) {
        throw "[$ScriptId] refusing to overwrite '$leaf' (expected leaf prefix '$Prefix'): $t"
    }
    if ((Resolve-NativePath $t).Length -lt 20) {
        throw "[$ScriptId] refusing to remove suspiciously short target path: $t"
    }
}

function Remove-TargetDir {
    param([string]$TargetDir, [string]$OutRoot, [string]$Prefix)
    Assert-SafeTargetDir -TargetDir $TargetDir -OutRoot $OutRoot -Prefix $Prefix
    if (Test-Path -LiteralPath $TargetDir) {
        Remove-Item -LiteralPath $TargetDir -Recurse -Force
    }
}

function Get-ManifestFiles {
    param([string]$PackageDir, [string]$ManifestPath)
    $files = @(Get-ChildItem -LiteralPath $PackageDir -Recurse -File -Force | Where-Object { $_.FullName -ne $ManifestPath })
    $entries = New-Object System.Collections.ArrayList
    $totalBytes = [int64]0
    foreach ($f in ($files | Sort-Object FullName)) {
        $rel = $f.FullName.Substring($PackageDir.Length + 1).Replace('\', '/')
        $sha = (Get-FileHash -LiteralPath $f.FullName -Algorithm SHA256).Hash.ToLowerInvariant()
        [void]$entries.Add([ordered]@{
            path   = $rel
            bytes  = [int64]$f.Length
            sha256 = $sha
        })
        $totalBytes += $f.Length
    }
    return [pscustomobject]@{ Entries = $entries; Count = $entries.Count; TotalBytes = $totalBytes }
}

function Write-Manifest {
    param(
        [string]$PackageDir,
        [string]$Kind,
        [System.Collections.IDictionary]$VersionInfo,
        [System.Collections.IDictionary]$SourceInfo,
        [System.Collections.IDictionary]$LaunchInfo,
        [System.Collections.IDictionary]$Extra,
        [string[]]$Exclusions,
        [string[]]$KnownBoundaries
    )
    $manifestPath = Join-Path $PackageDir "MANIFEST.json"
    $set = Get-ManifestFiles -PackageDir $PackageDir -ManifestPath $manifestPath
    $manifest = [ordered]@{
        schema        = "vit_daw_exhibition_bundle.v1"
        kind          = $Kind
        package       = [ordered]@{
            name          = Split-Path -Leaf $PackageDir
            version       = $VersionInfo["version"]
            built_at_utc  = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
            builder       = "$ScriptId/$ScriptVersion"
            script_path   = "scripts/assemble_exhibition_bundle.ps1"
        }
        source        = $SourceInfo
        launch        = $LaunchInfo
        counts        = [ordered]@{ files = $set.Count; total_bytes = $set.TotalBytes }
        exclusions    = $Exclusions
        known_boundaries = $KnownBoundaries
        extra         = $Extra
        files         = $set.Entries
    }
    $json = $manifest | ConvertTo-Json -Depth 12
    [System.IO.File]::WriteAllText($manifestPath, $json, $Utf8NoBom)
    return [pscustomobject]@{ Count = $set.Count; TotalBytes = $set.TotalBytes; ManifestPath = $manifestPath }
}

# ---------------------------------------------------------------------------
# resolve inputs
# ---------------------------------------------------------------------------

Write-Step "== 590 PC-BUNDLE-1 assemble (zero-stack) =="

$freeze = Resolve-FreezeCommit -CommitRef $Commit
$repoHead = Invoke-Git @("rev-parse", "HEAD")
$repoHead = $repoHead.Trim()
$repoStatus = @(& git -C $RepoRoot status --porcelain --untracked-files=no 2>$null)
$repoDirty = @($repoStatus | Where-Object { $_ -ne $null -and $_ -ne "" }).Count

if ([string]::IsNullOrWhiteSpace($OutDir)) { throw "[$ScriptId] -OutDir is empty" }
$OutRoot = Resolve-NativePath $OutDir
if (Test-IsUnder $OutRoot $RepoRoot) {
    throw "[$ScriptId] -OutDir must be outside the git working tree (got '$OutRoot' inside '$RepoRoot'); use e.g. D:/Vit_DAW_handtest/_pkg"
}

if ([string]::IsNullOrWhiteSpace($RuntimeSourceRoot)) {
    $candidates = @($env:VIT_DAW_RUNTIME_SOURCE, "D:/Vit_DAW", $RepoRoot)
    foreach ($c in $candidates) {
        if (-not [string]::IsNullOrWhiteSpace($c) -and (Test-Path -LiteralPath (Join-Path $c "agent/go.mod"))) {
            $RuntimeSourceRoot = $c
            break
        }
    }
}
if ([string]::IsNullOrWhiteSpace($RuntimeSourceRoot)) {
    throw "[$ScriptId] cannot resolve -RuntimeSourceRoot (set it to the dev checkout containing agent/bin and VitApp/build)"
}
$RuntimeSourceRoot = Resolve-NativePath $RuntimeSourceRoot

if ([string]::IsNullOrWhiteSpace($FrontendRoot)) {
    $FrontendRoot = if ($env:VIT_DAW_FRONTEND_ROOT) { $env:VIT_DAW_FRONTEND_ROOT } else { "D:/Godot/project/vit-daw-frontend" }
}
$FrontendRoot = Resolve-NativePath $FrontendRoot

if ([string]::IsNullOrWhiteSpace($GodotDir)) {
    $GodotDir = if ($env:VIT_DAW_GODOT_DIR) { $env:VIT_DAW_GODOT_DIR } else { "D:/Godot" }
}
$GodotDir = Resolve-NativePath $GodotDir

$today = (Get-Date).ToString("yyyyMMdd")
$appName = "VitDAW-Edu-App-$PackageVersion-$today-$($freeze.Short)"
$projectName = "VitDAW-Edu-Project-$PackageVersion-$today"
$appDir = Resolve-NativePath (Join-Path $OutRoot $appName)
$projectDir = Resolve-NativePath (Join-Path $OutRoot $projectName)

$wantApp = ($Mode -eq "App" -or $Mode -eq "All")
$wantProject = ($Mode -eq "Project" -or $Mode -eq "All")

# ---------------------------------------------------------------------------
# 611 single interactive installer mode
# ---------------------------------------------------------------------------
# -SingleInstaller folds the frozen lesson payload + example project + bundled audio
# assets into the app package and emits ONE Setup.exe. The project package is not
# emitted separately (the installer owns the install directory layout).
$singleInstaller = [bool]$SingleInstaller
if ($singleInstaller) {
    if ($Mode -eq "Project") {
        throw "[$ScriptId] -SingleInstaller cannot be combined with -Mode Project (single installer always builds the merged app package)"
    }
    $wantApp = $true
    $wantProject = $false
}

# ---------------------------------------------------------------------------
# resolve runtime payload (build products, not in git)
# ---------------------------------------------------------------------------

$vitShellExe = Resolve-FirstExisting @(
    (Join-Path $FrontendRoot "VitShell/build/Release/VitShell.exe")
)
$webView2Loader = Resolve-FirstExisting @(
    (Join-Path $FrontendRoot "VitShell/build/Release/WebView2Loader.dll")
)
$kernelExe = Resolve-FirstExisting @(
    (Join-Path $RuntimeSourceRoot "VitApp/build/VitApp_artefacts/Release/VitApp.exe"),
    (Join-Path $RuntimeSourceRoot "VitApp/build_release/VitApp_artefacts/Release/VitApp.exe")
)
$agentExe = Resolve-FirstExisting @(
    (Join-Path $RuntimeSourceRoot "agent/bin/VitAgent.exe"),
    (Join-Path $RuntimeSourceRoot "agent/VitAgent.exe")
)
$hubExe = Resolve-FirstExisting @(
    (Join-Path $RuntimeSourceRoot "agent/bin/VspHub.exe"),
    (Join-Path $RuntimeSourceRoot "agent/VspHub.exe")
)
$webuiDist = Resolve-FirstExisting @(
    (Join-Path $RuntimeSourceRoot "agent/webui/dist")
)

$godotGui = ""
$godotConsole = ""
if (Test-Path -LiteralPath $GodotDir) {
    $guiCandidates = @(Get-ChildItem -LiteralPath $GodotDir -File -Filter "Godot_v*_win64.exe" |
            Where-Object { $_.Name -notmatch '_console\.exe$' } |
            Sort-Object Name -Descending)
    if ($guiCandidates.Count -gt 0) {
        $godotGui = $guiCandidates[0].FullName
        $consolePath = Join-Path $GodotDir ($guiCandidates[0].BaseName + "_console.exe")
        if (Test-Path -LiteralPath $consolePath) { $godotConsole = $consolePath }
    }
}

# ---------------------------------------------------------------------------
# 611 bundled audio assets: Juicy SF VST3 + GeneralUser GS soundfont + licenses
# ---------------------------------------------------------------------------
# Shipped under the bundled-resource root the 613-C/613-D line resolves at runtime:
#   {app}\resources\vst3\juicysfplugin.vst3
#   {app}\resources\soundfonts\GeneralUser-GS.sf2
#   {app}\resources\licenses\{juicysfplugin,GeneralUser-GS}\...
# Sources are the user-downloaded releases; they are NOT in the repo (large binaries).
$BundledVst3Version = "3.1.0"
$BundledSoundFontVersion = "v2.0.3"
$bundledVst3 = ""
$bundledSoundFont = ""
$bundledVst3LicenseDir = ""
$bundledSoundFontDocDir = ""
$bundledVst3Rel = ""
$bundledSoundFontRel = ""
if ($singleInstaller) {
    if (-not [string]::IsNullOrWhiteSpace($BundledVst3Path)) {
        $bundledVst3 = Resolve-NativePath $BundledVst3Path
    }
    else {
        $bundledVst3 = Resolve-FirstExisting @(
            $env:VIT_DAW_JUICYSF_VST3,
            "D:/Vit_DAW_handtest/_staging/juicysfplugin-3.1.0-win-x64/win_x64/VST3/juicysfplugin.vst3"
        )
    }
    if (-not [string]::IsNullOrWhiteSpace($BundledSoundFontPath)) {
        $bundledSoundFont = Resolve-NativePath $BundledSoundFontPath
    }
    else {
        $bundledSoundFont = Resolve-FirstExisting @(
            $env:VIT_DAW_GENERALUSER_SF2,
            "D:/Vit_DAW_handtest/_staging/GeneralUser_GS_v2.0.3/GeneralUser-GS/GeneralUser-GS.sf2"
        )
    }
    if (-not [string]::IsNullOrWhiteSpace($bundledVst3)) {
        $bundledVst3Rel = "resources/vst3/" + (Split-Path -Leaf $bundledVst3)
        $bundledVst3LicenseDir = Resolve-BundledLicenseDir -StartDir (Split-Path -Parent $bundledVst3)
    }
    if (-not [string]::IsNullOrWhiteSpace($bundledSoundFont)) {
        $bundledSoundFontRel = "resources/soundfonts/" + (Split-Path -Leaf $bundledSoundFont)
        $sfReleaseDir = Split-Path -Parent $bundledSoundFont
        $bundledSoundFontDocDir = Join-Path $sfReleaseDir "documentation"
        if (-not (Test-Path -LiteralPath $bundledSoundFontDocDir -PathType Container)) {
            $bundledSoundFontDocDir = $sfReleaseDir
        }
    }
}

# Installer-embedded dependencies (VC++ redist / WebView2 bootstrapper / Surge XT VST3).
# Export/ is gitignored, so a fresh git worktree has no Export/installer/redist; fall back
# to the runtime source checkout (which is where the build/redist payload actually lives).
$redistRoot = ""
$surgeMachineVst3 = "C:/Program Files/Common Files/VST3/Surge Synth Team"
if ($wantApp) {
    $redistRoot = Resolve-FirstExisting @(
        (Join-Path $RepoRoot "Export/installer/redist"),
        (Join-Path $RuntimeSourceRoot "Export/installer/redist")
    )
}

$frontendRequiredFiles = @(
    "project.godot",
    "app/startup/start_page.tscn",
    "app/shell/LLM_Chat_Controller.gd",
    "docs/Vit-logo.ico",
    "textures/spectrum_data.exr",
    "themes/vit_popup_safe_theme.tres",
    "vit_dock/scenes/VitDockRoot.tscn",
    "extension/vit_extension.gdextension",
    "extension/bin/vit_extension.windows.template_release.x86_64.dll",
    "extension/bin/WebView2Loader.dll"
)
$frontendRequiredDirs = @("app", "assets", "docs", "textures", "themes", "vit_dock")
$frontendOptionalDirs = @("locales")
$frontendSafeOnlyDirs = @("addons", ".godot")
$frontendPayloadFiles = @("project.godot", "extension/vit_extension.gdextension")
$frontendPayloadDirs = $frontendRequiredDirs + $frontendOptionalDirs
if (-not $MinimalFrontend) { $frontendPayloadDirs += $frontendSafeOnlyDirs }

$frontendPayload = New-Object System.Collections.ArrayList
foreach ($f in $frontendPayloadFiles) {
    [void]$frontendPayload.Add([pscustomobject]@{ Rel = $f; Required = $true })
}
foreach ($d in $frontendPayloadDirs) {
    $required = ($frontendOptionalDirs -notcontains $d) -and ($frontendSafeOnlyDirs -notcontains $d -or -not $MinimalFrontend)
    [void]$frontendPayload.Add([pscustomobject]@{ Rel = $d; Required = [bool]$required })
}
# extension/bin: ship only the Windows DLLs the .gdextension actually loads. The
# directory also contains .exp/.lib import libraries, and interrupted scons builds
# leave hidden ~*.TMP copies (observed 62 files / 21.5MB) that must never ship.
$extensionBinDlls = @(
    [pscustomobject]@{ Name = "vit_extension.windows.template_release.x86_64.dll"; Required = $true },
    [pscustomobject]@{ Name = "vit_extension.windows.template_debug.x86_64.dll"; Required = $false },
    [pscustomobject]@{ Name = "WebView2Loader.dll"; Required = $true }
)
foreach ($dll in $extensionBinDlls) {
    [void]$frontendPayload.Add([pscustomobject]@{ Rel = ("extension/bin/" + $dll.Name); Required = [bool]$dll.Required })
}

$lessonGitPaths = @(
    "coord/lesson-designs/music-creation-unit2",
    "coord/runs/LESSON-READINGS-1/readings.yaml"
)
$exampleFixtureGitPath = "coord/fixtures/legame"
$iconGitPath = "Export/installer/Vit-logo.ico"

$exampleProjectSource = ""
$exampleProjectName = ""
$exampleSidecarSource = ""
if ($wantProject -or $singleInstaller) {
    if (-not [string]::IsNullOrWhiteSpace($ExampleProject)) {
        $exampleProjectSource = Resolve-NativePath $ExampleProject
        $exampleProjectName = Split-Path -Leaf $exampleProjectSource
    }
    else {
        $exampleProjectSource = "git:$exampleFixtureGitPath"
        $exampleProjectName = "手测·小星星乐局.vit"
    }
    if (-not [string]::IsNullOrWhiteSpace($ExampleSidecar)) {
        $exampleSidecarSource = Resolve-NativePath $ExampleSidecar
    }
}

# ---------------------------------------------------------------------------
# preflight: every required source must exist (fail-closed, readable diagnosis)
# ---------------------------------------------------------------------------

$script:Problems.Clear()

if ($wantApp) {
    if ([string]::IsNullOrEmpty($vitShellExe)) { Add-Problem "VitShell.exe missing under '$FrontendRoot/VitShell/build/Release' (build it: cmake --build <frontend>/VitShell/build --config Release)" }
    if ([string]::IsNullOrEmpty($webView2Loader)) { Add-Problem "VitShell/WebView2Loader.dll missing under '$FrontendRoot/VitShell/build/Release'" }
    if ([string]::IsNullOrEmpty($kernelExe)) { Add-Problem "VitApp kernel missing: expected '$RuntimeSourceRoot/VitApp/build/VitApp_artefacts/Release/VitApp.exe' (build kernel with CMake Release)" }
    if ([string]::IsNullOrEmpty($agentExe)) { Add-Problem "VitAgent.exe missing: expected '$RuntimeSourceRoot/agent/bin/VitAgent.exe' (scripts/build_agent.ps1)" }
    if ([string]::IsNullOrEmpty($hubExe)) { Add-Problem "VspHub.exe missing: expected '$RuntimeSourceRoot/agent/bin/VspHub.exe'" }
    if ([string]::IsNullOrEmpty($webuiDist)) { Add-Problem "agent/webui/dist missing: expected '$RuntimeSourceRoot/agent/webui/dist' (npm run build in agent/webui)" }
    elseif (-not (Test-Path -LiteralPath (Join-Path $webuiDist "index.html"))) { Add-Problem "webui dist has no index.html: $webuiDist" }
    elseif (-not (Test-Path -LiteralPath (Join-Path $webuiDist "assets"))) { Add-Problem "webui dist has no assets dir: $webuiDist" }
    if ([string]::IsNullOrEmpty($godotGui)) { Add-Problem "Godot editor GUI exe missing under '$GodotDir' (expect Godot_v4.x-stable_win64.exe)" }
    if ([string]::IsNullOrEmpty($godotConsole)) {
        Write-Info "[warn] Godot console wrapper not found next to '$godotGui'; launch uses the GUI exe path directly (supported by VitShell)."
    }
    foreach ($entry in $frontendPayload) {
        $p = Join-Path $FrontendRoot $entry.Rel
        if (-not (Test-Path -LiteralPath $p)) {
            if ($entry.Required) { Add-Problem "frontend payload missing: '$p' (required)" }
            else { Write-Info "[warn] optional frontend payload missing: $p" }
        }
    }
    foreach ($f in $frontendRequiredFiles) {
        $p = Join-Path $FrontendRoot $f
        if (-not (Test-Path -LiteralPath $p)) {
            Add-Problem "frontend runtime file missing: '$p' (required by Godot project/vit_shell hidden boot)"
        }
    }
    if (-not $MinimalFrontend -and -not (Test-Path -LiteralPath (Join-Path $FrontendRoot ".godot/extension_list.cfg"))) {
        Write-Info "[warn] .godot/extension_list.cfg missing; safe set expects the editor import cache to be present"
    }
    # 611/690: dependencies stay embedded in the installer (one UAC); fail closed when the
    # redist payload or the machine Surge XT VST3 bundle to embed is unavailable.
    if ([string]::IsNullOrWhiteSpace($redistRoot)) {
        Add-Problem "installer redist root missing: expected '<repo>/Export/installer/redist' or '<RuntimeSourceRoot>/Export/installer/redist' (vc_redist.x64.exe + MicrosoftEdgeWebview2Setup.exe); Export/ is gitignored so pass -RuntimeSourceRoot pointing at a checkout that has it"
    }
    else {
        foreach ($redistName in @("vc_redist.x64.exe", "MicrosoftEdgeWebview2Setup.exe")) {
            $redistPath = Join-Path $redistRoot $redistName
            if (-not (Test-Path -LiteralPath $redistPath -PathType Leaf)) {
                Add-Problem "installer redist payload missing: '$redistPath'"
            }
        }
    }
    if (-not (Test-Path -LiteralPath $surgeMachineVst3 -PathType Container)) {
        Add-Problem "Surge XT VST3 not found at '$surgeMachineVst3'; the installer embeds Surge XT 1.3.4 (install it on the packaging machine or stage it before assembling)"
    }
}

if ($wantProject -or $singleInstaller) {
    $treeStats = Get-GitTreeStats -Sha $freeze.Sha -Paths $lessonGitPaths
    if (-not $treeStats.Exists -or $treeStats.Files -eq 0) {
        Add-Problem "lesson payload is empty in commit $($freeze.Short) (paths: $($lessonGitPaths -join ', '))"
    }
    if ($exampleProjectSource.StartsWith("git:")) {
        $fixtureStats = Get-GitTreeStats -Sha $freeze.Sha -Paths @($exampleFixtureGitPath)
        if (-not $fixtureStats.Exists) {
            Add-Problem "example project fixture '$exampleFixtureGitPath' missing from commit $($freeze.Short)"
        }
    }
    elseif (-not (Test-Path -LiteralPath $exampleProjectSource)) {
        Add-Problem "example project not found: $exampleProjectSource"
    }
    elseif (-not $exampleProjectSource.EndsWith(".vit")) {
        Add-Problem "example project must be a .vit file: $exampleProjectSource"
    }
    if (-not [string]::IsNullOrWhiteSpace($exampleSidecarSource)) {
        if (-not (Test-Path -LiteralPath $exampleSidecarSource)) {
            Add-Problem "example sidecar not found: $exampleSidecarSource"
        }
        elseif (-not (Test-Path -LiteralPath (Join-Path $exampleSidecarSource "manifest.v2.json"))) {
            Write-Info "[warn] example sidecar has no manifest.v2.json: $exampleSidecarSource"
        }
    }
    if (-not [string]::IsNullOrWhiteSpace($VcRedistPath) -and -not (Test-Path -LiteralPath $VcRedistPath)) {
        Write-Info "[warn] -VcRedistPath not found: $VcRedistPath (installer will not bundle VC++ redist)"
        $VcRedistPath = ""
    }
}

if ($singleInstaller) {
    # 611 bundled audio assets must exist together with their license texts.
    if ([string]::IsNullOrWhiteSpace($bundledVst3) -or -not (Test-Path -LiteralPath $bundledVst3 -PathType Leaf)) {
        Add-Problem "bundled Juicy SF VST3 missing (pass -BundledVst3Path or set VIT_DAW_JUICYSF_VST3): '$bundledVst3'"
    }
    elseif (-not $bundledVst3.EndsWith(".vst3", [System.StringComparison]::OrdinalIgnoreCase)) {
        Add-Problem "bundled Juicy SF plugin must be a .vst3: $bundledVst3"
    }
    if ([string]::IsNullOrWhiteSpace($bundledSoundFont) -or -not (Test-Path -LiteralPath $bundledSoundFont -PathType Leaf)) {
        Add-Problem "bundled GeneralUser GS soundfont missing (pass -BundledSoundFontPath or set VIT_DAW_GENERALUSER_SF2): '$bundledSoundFont'"
    }
    elseif (-not $bundledSoundFont.EndsWith(".sf2", [System.StringComparison]::OrdinalIgnoreCase)) {
        Add-Problem "bundled soundfont must be a .sf2: $bundledSoundFont"
    }
    if (-not [string]::IsNullOrWhiteSpace($bundledVst3LicenseDir)) {
        foreach ($licRel in @("LICENSE.txt", "README.txt")) {
            $licPath = Join-Path $bundledVst3LicenseDir $licRel
            if (-not (Test-Path -LiteralPath $licPath -PathType Leaf)) {
                Add-Problem "Juicy SF license/notice missing: '$licPath' (expected next to the plugin in the release dir)"
            }
        }
        if (-not (Test-Path -LiteralPath (Join-Path $bundledVst3LicenseDir "licenses_of_dependencies") -PathType Container)) {
            Add-Problem "Juicy SF dependency license dir missing: '$bundledVst3LicenseDir\licenses_of_dependencies'"
        }
    }
    if (-not [string]::IsNullOrWhiteSpace($bundledSoundFontDocDir)) {
        $sfLicense = Join-Path $bundledSoundFontDocDir "LICENSE.txt"
        if (-not (Test-Path -LiteralPath $sfLicense -PathType Leaf)) {
            Add-Problem "GeneralUser GS license missing: '$sfLicense' (expected in the release documentation dir)"
        }
    }
}

if ($script:Problems.Count -gt 0) { Flush-Problems "preflight missing sources" }

$sourceCommitInfo = [ordered]@{
    freeze_commit = [ordered]@{ sha = $freeze.Sha; date = $freeze.Date; subject = $freeze.Subject; ref = $freeze.Ref }
    repo_head     = $repoHead
    repo_dirty_tracked = $repoDirty
}
$runtimeHead = Get-GitHeadInfo -Root $RuntimeSourceRoot
$frontendHead = Get-GitHeadInfo -Root $FrontendRoot
$sourceCommitInfo["runtime_source"] = [ordered]@{
    root_name   = Split-Path -Leaf $RuntimeSourceRoot
    git_head    = $runtimeHead.Head
    git_branch  = $runtimeHead.Branch
    git_dirty   = $runtimeHead.DirtyCount
}
$sourceCommitInfo["frontend_source"] = [ordered]@{
    root_name   = Split-Path -Leaf $FrontendRoot
    git_head    = $frontendHead.Head
    git_branch  = $frontendHead.Branch
    git_dirty   = $frontendHead.DirtyCount
}
$sourceCommitInfo["godot"] = [ordered]@{
    exe_name = if ($godotGui) { Split-Path -Leaf $godotGui } else { "" }
    version  = if ($godotGui) { if ((Split-Path -Leaf $godotGui) -match '^Godot_(v[0-9.]+)') { $Matches[1] } else { "" } } else { "" }
}
$sourceCommitInfo["script_version"] = $ScriptVersion

if ($RequireSourceCommit -and $wantApp) {
    if (-not $runtimeHead.Available -or $runtimeHead.Head -ne $freeze.Sha) {
        throw "[$ScriptId] -RequireSourceCommit: runtime source HEAD ('$($runtimeHead.Head)') != freeze commit ('$($freeze.Sha)')"
    }
}

# runtime-state exclusions shared by both packages (RECON.md section 5)
$stateExclusions = @(
    "VitApp/Workspace/Settings/**",
    "VitApp/Workspace/default_project.xml",
    "VitApp/Workspace/Logs/**",
    "VitApp/Workspace/Cache/**",
    "VitApp/Workspace/Artifacts/**",
    "VitApp/Workspace/Commands/**",
    "VitApp/Workspace/default_project_Media/**",
    "user-config/** (runtime, created on first launch)",
    "%APPDATA%/Vit-DAW/** (isolated via VIT_DAW_USER_CONFIG_DIR)",
    "frontend/.vit_history/**, frontend/.vit_agent/**, frontend/.vit_derived/**",
    "frontend user project dirs/*.vit, frontend CEF export residue (libcef.dll, bootstrap*.exe, *.pak, ...)",
    "agent/bin/*-5xx.exe, agent/bin/*.pre-*.exe, agent/logs",
    "coord/** except the frozen lesson payload for the project package",
    "runs/run artifacts (coord/runs/**)"
)
if ($singleInstaller) {
    $appBoundaries = @(
        "611 单一交互式安装器：课例工程包、示例工程与随包音源已并入安装目录；桌面/开始菜单/启动VitDAW.cmd 三个入口都无参启动 Start-VitDAW.ps1，自动命中合并布局课例根（logs\launcher.log 出现 lesson-root=<安装目录> 与 corpus=3），课例不再降级 bank_not_ready",
        "随包音源（613-C/613-D 的随包资源根）：Juicy SF $BundledVst3Version VST3（GPLv3，resources\vst3\juicysfplugin.vst3）+ GeneralUser GS $BundledSoundFontVersion（GeneralUser GS License v2.0，resources\soundfonts\GeneralUser-GS.sf2）；许可/说明文本在 resources\licenses\。课程默认乐器切换由 613-D 后续接线，本包只负责随包落位",
        "Surge XT VST3 与工厂预设内嵌安装器（缺了才装，安装到机器 VST3 目录）：仅供仍以 Surge 为乐器的轨与出厂预设（.fxp）路径。课程试听/返听走包内 Juicy SF + GeneralUser GS 实时渲染与包内预渲染 wav，不需要 Surge。成曲步（s19）依赖 YuE2 生成引擎，本包不随附；未配置或不可达时该步如实返回生成引擎不可用",
        "WebView2 Runtime 由系统提供（installer 检测缺失才装）；VC++ 2015-2022 x64 内嵌安装器（缺了才装）；整个安装只弹一次 UAC（管理员）",
        "Godot 以编辑器直启工程运行（409 hidden boot 要求编辑器 exe + project.godot override），编辑器 exe 与前端工程子集随包",
        "首次启动会创建 VitApp/Workspace、user-config、logs；重置用安装目录内 Reset-VitDAW.ps1",
        "运行时端口固定：agent 7878 / VspHub 8787 / kernel ZMQ 5555,5556 / VitShell status 7879；冲突时 agent 会退出"
    )
}
else {
    $appBoundaries = @(
        "app 包不含课例：lesson 功能需 project 包（Start-VitDAW.ps1 -LessonRoot <project包>），否则如实降级 bank_not_ready",
        "Surge XT VST3 与工厂预设不随包：仅供仍以 Surge 为乐器的轨与出厂预设（.fxp）路径；课程试听/返听走包内 Juicy SF + GeneralUser GS 与预渲染 wav，不需要 Surge。成曲步（s19）依赖 YuE2 生成引擎，不随包；未配置或不可达时该步如实返回生成引擎不可用",
        "VST3 插件为机器级安装（C:/Program Files/Common Files/VST3），不随包",
        "WebView2 Runtime 由系统提供；VC++ 2015-2022 x64 需系统安装（installer 可检测/可选 redist）",
        "Godot 以编辑器直启工程运行（409 hidden boot 要求编辑器 exe + project.godot override），不使用导出件",
        "首次启动会创建 VitApp/Workspace、user-config、logs；重置用 Reset-VitDAW.ps1",
        "运行时端口固定：agent 7878 / VspHub 8787 / kernel ZMQ 5555,5556 / VitShell status 7879；冲突时 agent 会退出"
    )
}
$projectBoundaries = @(
    "project 包只含冻结课例与示例工程；不含运行件（运行件在 app 包）",
    "示例工程默认取冻结 commit 的 coord/fixtures/legame 手测模板；最终展演工程建议 lead 手测窗生成后用 -ExampleProject 覆盖",
    "工程旁的 .vit_agent/.vit_history/.vit_derived 侧车由产品在首次打开/保存时生成；project 包如放只读介质，请先复制示例工程到可写目录",
    "Surge XT VST3 与预设不随包：成曲渲染需机器预装（见 app 包 RUNBOOK）"
)

# ---------------------------------------------------------------------------
# plan (dry run) / size accounting
# ---------------------------------------------------------------------------

function New-PlanItem {
    param([string]$Kind, [string]$Source, [string]$Dest, [string]$Note)
    $stats = [pscustomobject]@{ Files = 0; Bytes = [int64]0 }
    if ($Kind -eq "git-tree") {
        $stats = Get-GitTreeStats -Sha $freeze.Sha -Paths @($Source)
    }
    elseif ($Kind -eq "generated") {
        $stats = [pscustomobject]@{ Files = 1; Bytes = [int64]0 }
    }
    else {
        $stats = Get-PathStats -Path $Source
    }
    return [pscustomobject]@{
        Kind   = $Kind
        Source = $Source
        Dest   = $Dest
        Files  = $stats.Files
        Bytes  = $stats.Bytes
        Note   = $Note
    }
}

function Get-AppPlan {
    $plan = New-Object System.Collections.ArrayList
    [void]$plan.Add((New-PlanItem "file" $vitShellExe "VitShell/VitShell.exe" "VitShell 主窗宿主"))
    [void]$plan.Add((New-PlanItem "file" $webView2Loader "VitShell/WebView2Loader.dll" "VitShell WebView2 loader"))
    [void]$plan.Add((New-PlanItem "file" $godotGui ("tools/godot/" + (Split-Path -Leaf $godotGui)) "Godot 编辑器 GUI"))
    if ($godotConsole) {
        [void]$plan.Add((New-PlanItem "file" $godotConsole ("tools/godot/" + (Split-Path -Leaf $godotConsole)) "Godot 编辑器 console wrapper"))
    }
    [void]$plan.Add((New-PlanItem "file" $kernelExe "VitApp/build/VitApp_artefacts/Release/VitApp.exe" "headless 内核（runtimehost 候选路径）"))
    [void]$plan.Add((New-PlanItem "file" $agentExe "agent/bin/VitAgent.exe" "Go agent（VitShell 缺省 agent 路径）"))
    [void]$plan.Add((New-PlanItem "file" $hubExe "agent/bin/VspHub.exe" "VSP Hub"))
    [void]$plan.Add((New-PlanItem "tree" $webuiDist "agent/webui/dist" "React launcher webui dist"))
    foreach ($entry in $frontendPayload) {
        $src = Join-Path $FrontendRoot $entry.Rel
        if (-not (Test-Path -LiteralPath $src)) { continue }
        $kind = if ((Get-Item -LiteralPath $src -Force).PSIsContainer) { "tree" } else { "file" }
        [void]$plan.Add((New-PlanItem $kind $src ("frontend/" + $entry.Rel) "Godot 前端工程子集"))
    }
    $iconStats = Get-GitTreeStats -Sha $freeze.Sha -Paths @($iconGitPath)
    if ($iconStats.Exists) {
        [void]$plan.Add((New-PlanItem "git-tree" $iconGitPath "installer/Vit-logo.ico" "installer 图标（冻结 commit）"))
    }
    if (-not [string]::IsNullOrWhiteSpace($VcRedistPath)) {
        [void]$plan.Add((New-PlanItem "file" $VcRedistPath "installer/redist/vc_redist.x64.exe" "可选 VC++ redist"))
    }
    if ($singleInstaller) {
        # 611: the frozen lesson payload, example project and bundled audio assets are
        # merged into the app package (installed under {app}), not emitted as a second package.
        [void]$plan.Add((New-PlanItem "git-tree" "coord/lesson-designs/music-creation-unit2" "coord/lesson-designs/music-creation-unit2" "课例文档/素材/题库/试听 wav（冻结 commit，并进 {app}）"))
        [void]$plan.Add((New-PlanItem "git-tree" "coord/runs/LESSON-READINGS-1/readings.yaml" "coord/runs/LESSON-READINGS-1/readings.yaml" "生产读数卷一（冻结 commit）"))
        if ($exampleProjectSource.StartsWith("git:")) {
            [void]$plan.Add((New-PlanItem "git-tree" $exampleFixtureGitPath "example-project (抽取 .vit)" "示例工程（冻结 commit fixture）"))
        }
        else {
            [void]$plan.Add((New-PlanItem "file" $exampleProjectSource ("example-project/" + $exampleProjectName) "示例工程（-ExampleProject）"))
        }
        if (-not [string]::IsNullOrWhiteSpace($exampleSidecarSource)) {
            [void]$plan.Add((New-PlanItem "tree" $exampleSidecarSource "example-project/sidecar" "示例工程侧车（-ExampleSidecar）"))
        }
        if (-not [string]::IsNullOrWhiteSpace($bundledVst3)) {
            [void]$plan.Add((New-PlanItem "file" $bundledVst3 $bundledVst3Rel "随包音源：Juicy SF VST3（GPLv3）"))
        }
        if (-not [string]::IsNullOrWhiteSpace($bundledSoundFont)) {
            [void]$plan.Add((New-PlanItem "file" $bundledSoundFont $bundledSoundFontRel "随包音源：GeneralUser GS 音色库"))
        }
        if (-not [string]::IsNullOrWhiteSpace($bundledVst3LicenseDir)) {
            foreach ($licFile in @("LICENSE.txt", "README.txt")) {
                [void]$plan.Add((New-PlanItem "file" (Join-Path $bundledVst3LicenseDir $licFile) ("resources/licenses/juicysfplugin/" + $licFile) "Juicy SF 许可/说明文本"))
            }
            [void]$plan.Add((New-PlanItem "tree" (Join-Path $bundledVst3LicenseDir "licenses_of_dependencies") "resources/licenses/juicysfplugin/licenses_of_dependencies" "Juicy SF 第三方依赖许可文本"))
        }
        if (-not [string]::IsNullOrWhiteSpace($bundledSoundFontDocDir)) {
            foreach ($sfDocName in @("LICENSE.txt", "README.html")) {
                $sfDocPath = Join-Path $bundledSoundFontDocDir $sfDocName
                if (Test-Path -LiteralPath $sfDocPath -PathType Leaf) {
                    [void]$plan.Add((New-PlanItem "file" $sfDocPath ("resources/licenses/GeneralUser-GS/" + $sfDocName) "GeneralUser GS 许可/说明"))
                }
            }
        }
    }
    $generated = @(
        "VitApp/CMakeLists.txt (生成存根)",
        "VitApp/Source/.runtime-layout-placeholder.txt (生成占位)",
        "frontend/VitApp/Workspace/Logs/.keep (生成占位)",
        "Start-VitDAW.ps1 (生成)",
        "启动VitDAW.cmd (生成)",
        "Reset-VitDAW.ps1 (生成)",
        "RUNBOOK.md (生成)",
        "installer/VitDAW_setup_<ver>.iss (生成)"
    )
    if ($singleInstaller) {
        $generated += @(
            "使用说明.md (生成；安装后说明，随 {app} 安装)",
            "installer/info-before.txt (生成；Inno InfoBeforeFile 安装须知)",
            "installer/info-after.txt (生成；Inno InfoAfterFile 安装后说明)",
            "resources/README.md (生成；随包音源来源/版本/许可/哈希)"
        )
    }
    return [pscustomobject]@{ Items = $plan; Generated = $generated }
}

function Get-ProjectPlan {
    $plan = New-Object System.Collections.ArrayList
    [void]$plan.Add((New-PlanItem "git-tree" "coord/lesson-designs/music-creation-unit2" "coord/lesson-designs/music-creation-unit2" "课例文档/素材/题库/试听 wav（冻结 commit）"))
    [void]$plan.Add((New-PlanItem "git-tree" "coord/runs/LESSON-READINGS-1/readings.yaml" "coord/runs/LESSON-READINGS-1/readings.yaml" "生产读数（冻结 commit）"))
    if ($exampleProjectSource.StartsWith("git:")) {
        [void]$plan.Add((New-PlanItem "git-tree" $exampleFixtureGitPath "example-project (抽取 .vit)" "示例工程（冻结 commit fixture）"))
    }
    else {
        [void]$plan.Add((New-PlanItem "file" $exampleProjectSource ("example-project/" + $exampleProjectName) "示例工程（-ExampleProject）"))
    }
    if (-not [string]::IsNullOrWhiteSpace($exampleSidecarSource)) {
        [void]$plan.Add((New-PlanItem "tree" $exampleSidecarSource "example-project/sidecar" "示例工程侧车（-ExampleSidecar）"))
    }
    $generated = @(
        "RUNBOOK.md (生成)",
        "MANIFEST.json (生成)"
    )
    return [pscustomobject]@{ Items = $plan; Generated = $generated }
}

function Write-Plan {
    param($Plan, [string]$Name, [string]$Path)
    Write-Host ""
    Write-Host "--- $Name : $Path ---" -ForegroundColor Yellow
    $files = 0
    $bytes = [int64]0
    foreach ($item in $Plan.Items) {
        $files += $item.Files
        $bytes += $item.Bytes
        $destLabel = if ($item.Dest.Length -gt 58) { "..." + $item.Dest.Substring($item.Dest.Length - 55) } else { $item.Dest }
        Write-Host ("  [{0,-9}] {1,-58} {2,10}  {3,6} file(s)  {4}" -f $item.Kind, $destLabel, (Format-Size $item.Bytes), $item.Files, $item.Note)
    }
    $generated = @($Plan.Generated).Count
    Write-Host ("  [generated] {0} file(s): {1}" -f $generated, (@($Plan.Generated) -join "; "))
    Write-Host ("  subtotal: {0} / {1} file(s) (+{2} generated)" -f (Format-Size $bytes), $files, $generated) -ForegroundColor Green
}

if ($DryRun) {
    Write-Host ""
    Write-Host "[DRYRUN] freeze commit : $($freeze.Sha) ($($freeze.Date)) $($freeze.Subject)"
    Write-Host "[DRYRUN] repo head     : $repoHead (tracked dirty=$repoDirty)"
    Write-Host "[DRYRUN] out dir       : $OutRoot"
    Write-Host "[DRYRUN] mode          : $Mode   minimalFrontend=$MinimalFrontend   makeInstaller=$MakeInstaller"
    Write-Host "[DRYRUN] runtime source: $RuntimeSourceRoot (git $($runtimeHead.Head) dirty=$($runtimeHead.DirtyCount))"
    Write-Host "[DRYRUN] frontend     : $FrontendRoot (git $($frontendHead.Head) dirty=$($frontendHead.DirtyCount))"
    Write-Host "[DRYRUN] godot         : $(if ($godotGui) { Split-Path -Leaf $godotGui } else { '<missing>' }) (+console=$(if ($godotConsole) { Split-Path -Leaf $godotConsole } else { 'none' }))"
    $totalFiles = 0
    $totalBytes = [int64]0
    if ($wantApp) {
        $appPlan = Get-AppPlan
        Write-Plan -Plan $appPlan -Name "App package" -Path $appDir
        $appFiles = ($appPlan.Items | Measure-Object -Property Files -Sum).Sum
        $appBytes = ($appPlan.Items | Measure-Object -Property Bytes -Sum).Sum
        if ($null -eq $appFiles) { $appFiles = 0 }
        if ($null -eq $appBytes) { $appBytes = 0 }
        $totalFiles += [int64]$appFiles
        $totalBytes += [int64]$appBytes
    }
    if ($wantProject) {
        $projectPlan = Get-ProjectPlan
        Write-Plan -Plan $projectPlan -Name "Project package" -Path $projectDir
        $projectFiles = ($projectPlan.Items | Measure-Object -Property Files -Sum).Sum
        $projectBytes = ($projectPlan.Items | Measure-Object -Property Bytes -Sum).Sum
        if ($null -eq $projectFiles) { $projectFiles = 0 }
        if ($null -eq $projectBytes) { $projectBytes = 0 }
        $totalFiles += [int64]$projectFiles
        $totalBytes += [int64]$projectBytes
    }
    Write-Host ""
    Write-Host ("[DRYRUN] TOTAL payload: {0} / {1} file(s)" -f (Format-Size ([int64]$totalBytes)), $totalFiles) -ForegroundColor Green
    if ($singleInstaller) {
        Write-Host "[DRYRUN] 交付 = 单一交互式安装器 Vit_DAW_Edu_<ver>_Setup.exe（Inno 向导：安装目录页 + 任务页桌面图标可选）"
        Write-Host "[DRYRUN] 安装布局 = {app}\coord\lesson-designs\music-creation-unit2\（+ 三卷读数）+ {app}\example-project\ + {app}\resources\{vst3,soundfonts,licenses}\"
        Write-Host "[DRYRUN] 启动 = 桌面/开始菜单/启动VitDAW.cmd 无参调用 Start-VitDAW.ps1；合并布局自动命中课例根（launcher.log lesson-root= / corpus=3）"
        Write-Host "[DRYRUN] 依赖 = VC++ / WebView2 / Surge XT 内嵌安装器，缺了才装，一次 UAC；无 一键安装并启动.cmd"
    }
    else {
        Write-Host "[DRYRUN] app 包根 = --dev-root；启动链 = 启动VitDAW.cmd -> Start-VitDAW.ps1 -> VitShell.exe -> VitAgent.exe -> (VspHub + VitApp)"
        Write-Host "[DRYRUN] project 包挂接 = Start-VitDAW.ps1 -LessonRoot <project包>（5 个 VIT_LESSON_* env）或把 coord/ 合并进 app 包根"
    }
    Write-Host "[DRYRUN] 未写盘；去掉 -DryRun 执行真实组装。"
    exit 0
}

# ---------------------------------------------------------------------------
# real assembly
# ---------------------------------------------------------------------------

Write-Step "freeze commit: $($freeze.Sha) ($($freeze.Date))"
Write-Step "output root  : $OutRoot (mode=$Mode singleInstaller=$singleInstaller)"

$builtManifests = New-Object System.Collections.ArrayList

if ($wantApp) {
    if (Test-Path -LiteralPath $appDir) {
        if (-not $Force) { throw "[$ScriptId] target exists: $appDir (re-run with -Force to overwrite)" }
        Remove-TargetDir -TargetDir $appDir -OutRoot $OutRoot -Prefix "VitDAW-Edu-App-"
    }
    New-Directory $appDir
    Write-Step "assembling app package: $appDir"

    Copy-RuntimeFile -Source $vitShellExe -Dest (Join-Path $appDir "VitShell/VitShell.exe") -Label "VitShell"
    Copy-RuntimeFile -Source $webView2Loader -Dest (Join-Path $appDir "VitShell/WebView2Loader.dll") -Label "WebView2Loader"
    Copy-RuntimeFile -Source $godotGui -Dest (Join-Path $appDir ("tools/godot/" + (Split-Path -Leaf $godotGui))) -Label "Godot"
    if ($godotConsole) {
        Copy-RuntimeFile -Source $godotConsole -Dest (Join-Path $appDir ("tools/godot/" + (Split-Path -Leaf $godotConsole))) -Label "GodotConsole"
    }
    Copy-RuntimeFile -Source $kernelExe -Dest (Join-Path $appDir "VitApp/build/VitApp_artefacts/Release/VitApp.exe") -Label "Kernel"
    Copy-RuntimeFile -Source $agentExe -Dest (Join-Path $appDir "agent/bin/VitAgent.exe") -Label "Agent"
    Copy-RuntimeFile -Source $hubExe -Dest (Join-Path $appDir "agent/bin/VspHub.exe") -Label "Hub"
    Copy-RuntimeTree -SourceDir $webuiDist -DestDir (Join-Path $appDir "agent/webui/dist") -Label "WebUI"

    Write-Step "copying frontend payload (minimalFrontend=$MinimalFrontend) ..."
    foreach ($entry in $frontendPayload) {
        $src = Join-Path $FrontendRoot $entry.Rel
        if (-not (Test-Path -LiteralPath $src)) {
            if ($entry.Required) { throw "[$ScriptId] frontend payload vanished during assembly: $src" }
            continue
        }
        $dest = Join-Path $appDir ("frontend/" + $entry.Rel)
        $item = Get-Item -LiteralPath $src -Force
        if ($item.PSIsContainer) {
            Copy-RuntimeTree -SourceDir $src -DestDir $dest -Label ("frontend/" + $entry.Rel)
        }
        else {
            Copy-RuntimeFile -Source $src -Dest $dest -Label ("frontend/" + $entry.Rel)
        }
    }
    New-Directory (Join-Path $appDir "frontend/VitApp/Workspace/Logs")
    Write-TextFile -Path (Join-Path $appDir "frontend/VitApp/Workspace/Logs/.keep") -Encoding "utf8" -Content @"
# Vit-DAW runtime layout placeholder (590 PC-BUNDLE-1)
# The frontend resolves this directory through res://VitApp/Workspace/Logs (LLM_Chat_Controller.gd).
"@

    # kernel project-root layout markers: VitPaths.h looksLikeVitAppRoot() requires
    # <root>/CMakeLists.txt + <root>/Source/ next to the exe directory climb.
    Write-TextFile -Path (Join-Path $appDir "VitApp/CMakeLists.txt") -Encoding "utf8" -Content @"
# Vit-DAW runtime layout marker (generated by 590 PC-BUNDLE-1; NOT a build file).
#
# The headless kernel resolves its project root by walking up from the executable
# directory and checks for <root>/CMakeLists.txt + <root>/Source/ (see
# VitApp/Source/Core/VitPaths.h: looksLikeVitAppRoot). Keeping these two markers in
# the runtime package makes the kernel resolve <package>/VitApp as its root, so
# Workspace/logs/default_project.xml live under <package>/VitApp/Workspace exactly
# like a dev checkout. Shipping a placeholder file is preferable to shipping the
# real CMake build definition into a runtime package.
"@
    Write-TextFile -Path (Join-Path $appDir "VitApp/Source/.runtime-layout-placeholder.txt") -Encoding "utf8" -Content @"
Runtime layout placeholder (590 PC-BUNDLE-1).
Required by VitApp/Source/Core/VitPaths.h::looksLikeVitAppRoot() root detection only.
No source code is shipped in the exhibition runtime package.
"@

    # ---- 611: merged lesson payload + example project + bundled audio resources ----
    # In single-installer mode everything the course needs is installed under {app}; the
    # generated Start-VitDAW.ps1 already treats <app root>/coord/... as a merged-layout
    # lesson-root candidate, so desktop/start-menu launches need no -LessonRoot.
    if ($singleInstaller) {
        Write-Step "611: merging frozen lesson payload into the app package (single installer) ..."
        Extract-GitPaths -Sha $freeze.Sha -Paths $lessonGitPaths -DestDir $appDir
        Write-Step "lesson payload merged: coord/lesson-designs/music-creation-unit2/** + coord/runs/LESSON-READINGS-1/readings.yaml"

        $mergedExampleDir = Join-Path $appDir "example-project"
        New-ExampleProjectPayload -ExampleDir $mergedExampleDir -PackageRoot $appDir

        Write-Step "611: copying bundled audio assets (Juicy SF VST3 + GeneralUser GS + licenses) ..."
        New-Directory (Join-Path $appDir "resources")
        Copy-RuntimeFile -Source $bundledVst3 -Dest (Join-Path $appDir $bundledVst3Rel) -Label "BundledVST3"
        Copy-RuntimeFile -Source $bundledSoundFont -Dest (Join-Path $appDir $bundledSoundFontRel) -Label "BundledSoundFont"
        $vst3LicDest = Join-Path $appDir "resources/licenses/juicysfplugin"
        Copy-RuntimeFile -Source (Join-Path $bundledVst3LicenseDir "LICENSE.txt") -Dest (Join-Path $vst3LicDest "LICENSE.txt") -Label "JuicySfLicense"
        Copy-RuntimeFile -Source (Join-Path $bundledVst3LicenseDir "README.txt") -Dest (Join-Path $vst3LicDest "README.txt") -Label "JuicySfReadme"
        Copy-RuntimeTree -SourceDir (Join-Path $bundledVst3LicenseDir "licenses_of_dependencies") -DestDir (Join-Path $vst3LicDest "licenses_of_dependencies") -Label "JuicySfDeps"
        $sfLicDest = Join-Path $appDir "resources/licenses/GeneralUser-GS"
        foreach ($sfDocName in @("LICENSE.txt", "README.html")) {
            $sfDocSrc = Join-Path $bundledSoundFontDocDir $sfDocName
            if (Test-Path -LiteralPath $sfDocSrc -PathType Leaf) {
                Copy-RuntimeFile -Source $sfDocSrc -Dest (Join-Path $sfLicDest $sfDocName) -Label ("GeneralUser-" + $sfDocName)
            }
        }
        $bundledVst3Sha = (Get-FileHash -LiteralPath $bundledVst3 -Algorithm SHA256).Hash.ToLowerInvariant()
        $bundledSfSha = (Get-FileHash -LiteralPath $bundledSoundFont -Algorithm SHA256).Hash.ToLowerInvariant()
        $resourcesReadme = @"
# 随包音源（resources 资源根）

由 ``scripts/assemble_exhibition_bundle.ps1`` 生成（611 EDU-INSTALLER-SINGLE-SETUP-1），勿手改。
本目录是 613-C/613-D 的**随包资源根**：运行时按 ``<安装目录>\resources\`` 解析包内相对路径。

## 文件

| 相对路径 | 说明 | 来源/版本 | sha256 |
|---|---|---|---|
| ``$bundledVst3Rel`` | Juicy SF 采样器 VST3 插件（Windows x64） | juicysfplugin $BundledVst3Version，https://github.com/Birch-san/juicysfplugin | ``$bundledVst3Sha`` |
| ``$bundledSoundFontRel`` | GeneralUser GS 音色库（SoundFont） | GeneralUser GS $BundledSoundFontVersion，https://www.schristiancollins.com/soundfonts | ``$bundledSfSha`` |

## 许可

- Juicy SF 3.1.0：GPLv3。完整许可与第三方依赖许可见 ``licenses\juicysfplugin\LICENSE.txt``、``licenses\juicysfplugin\licenses_of_dependencies\``；源码地址见 ``licenses\juicysfplugin\README.txt``。
- GeneralUser GS $BundledSoundFontVersion：GeneralUser GS License v2.0（允许随软件项目分发/修改，见许可原文）。见 ``licenses\GeneralUser-GS\LICENSE.txt``。

## 边界

- 课程默认乐器即以上两个随包音源；运行时按包内相对路径从本资源根装载（接线见 613-C/613-D）。
- 随包插件不安装到机器 VST3 目录（``C:\Program Files\Common Files\VST3``），以包内相对路径引用。
"@
        Write-TextFile -Path (Join-Path $appDir "resources/README.md") -Encoding "utf8bom" -Content $resourcesReadme
        Write-Step ("611: bundled resources done (Juicy SF {0}, GeneralUser GS {1})" -f $bundledVst3Sha.Substring(0, 12), $bundledSfSha.Substring(0, 12))
    }

    # installer icon from the freeze commit (best effort; template falls back when absent)
    $iconDest = Join-Path $appDir "installer/Vit-logo.ico"
    try {
        $iconTmp = Join-Path $env:TEMP ("vitdaw-icon-" + [guid]::NewGuid().ToString("N"))
        Extract-GitPaths -Sha $freeze.Sha -Paths @($iconGitPath) -DestDir $iconTmp
        $iconSrc = Join-Path $iconTmp "Export/installer/Vit-logo.ico"
        if (Test-Path -LiteralPath $iconSrc) {
            New-Directory (Split-Path -Parent $iconDest)
            Copy-Item -LiteralPath $iconSrc -Destination $iconDest -Force
        }
        Remove-Item -LiteralPath $iconTmp -Recurse -Force -ErrorAction SilentlyContinue
    }
    catch {
        Write-Info "[warn] could not extract installer icon from $($freeze.Short): $_"
    }
    if (-not [string]::IsNullOrWhiteSpace($VcRedistPath)) {
        Copy-RuntimeFile -Source $VcRedistPath -Dest (Join-Path $appDir "installer/redist/vc_redist.x64.exe") -Label "VcRedist"
    }

    # ---- generated launch scripts ----
    $startScript = @'
#requires -Version 5.1
<#
    Vit-DAW 展演版启动脚本（由 scripts/assemble_exhibition_bundle.ps1 生成，勿手改）。
    包根 = VitShell 的 --dev-root：agent/bin、VitApp/build、agent/webui/dist 均按该根解析。
    运行时状态隔离在包内：VIT_DAW_USER_CONFIG_DIR=<包根>/user-config（不写 %APPDATA%）。
    611 单一安装器：课例工程包已并入包根（coord/lesson-designs/...），启动脚本无参即命中
    合并布局课例根（logs\launcher.log 出现 lesson-root=<包根> 与 corpus=3）。
#>
[CmdletBinding()]
param(
    [string]$LessonRoot = "",
    [string]$ProjectRoot = "",
    [switch]$KeepConsole
)
$ErrorActionPreference = "Stop"
$Root = $PSScriptRoot
$LogDir = Join-Path $Root "logs"
New-Item -ItemType Directory -Force -Path $LogDir | Out-Null
$LogFile = Join-Path $LogDir "launcher.log"
function Write-Log([string]$Message) {
    $line = "{0} {1}" -f (Get-Date -Format "o"), $Message
    Add-Content -LiteralPath $LogFile -Value $line -Encoding UTF8
}
function Fail([string]$Message) {
    Write-Log "FAIL: $Message"
    Write-Host "[Vit-DAW] 启动失败：$Message" -ForegroundColor Red
    Write-Host "[Vit-DAW] 详见日志：$LogFile"
    if ($KeepConsole) { Read-Host "按回车退出" | Out-Null }
    exit 2
}

$VitShell = Join-Path $Root "VitShell\VitShell.exe"
$Frontend = Join-Path $Root "frontend"
$AgentExe = Join-Path $Root "agent\bin\VitAgent.exe"
$KernelExe = Join-Path $Root "VitApp\build\VitApp_artefacts\Release\VitApp.exe"
$HubExe = Join-Path $Root "agent\bin\VspHub.exe"
$WebUi = Join-Path $Root "agent\webui\dist\index.html"

$godotDir = Join-Path $Root "tools\godot"
$godotCandidates = @(Get-ChildItem -LiteralPath $godotDir -File -Filter "Godot_v*_win64*.exe" -ErrorAction SilentlyContinue |
        Sort-Object Name -Descending)
if ($godotCandidates.Count -eq 0) { Fail "缺少 Godot 可执行文件：$godotDir\Godot_v*_win64*.exe" }
$GodotExe = $null
foreach ($candidate in $godotCandidates) {
    if ($candidate.Name -notmatch '_console\.exe$') { $GodotExe = $candidate.FullName; break }
}
if (-not $GodotExe) { $GodotExe = $godotCandidates[0].FullName }

foreach ($required in @($VitShell, $AgentExe, $KernelExe, $HubExe, $WebUi, (Join-Path $Frontend "project.godot"))) {
    if (-not (Test-Path -LiteralPath $required)) { Fail "缺少运行件：$required" }
}

$env:VIT_DAW_DEV_ROOT = ($Root -replace '\\', '/')
$env:VIT_DAW_ROOT = ($Root -replace '\\', '/')
$env:VIT_DAW_USER_CONFIG_DIR = Join-Path $Root "user-config"
New-Item -ItemType Directory -Force -Path $env:VIT_DAW_USER_CONFIG_DIR | Out-Null
Write-Log "dev-root=$Root godot=$GodotExe frontend=$Frontend"

# ---- lesson project package (optional) ----
$candidates = New-Object System.Collections.ArrayList
foreach ($c in @($LessonRoot, $ProjectRoot, $env:VITDAW_LESSON_ROOT)) {
    if (-not [string]::IsNullOrWhiteSpace($c)) { [void]$candidates.Add($c) }
}
# merged layout first: coord/ copied into THIS app package root (single-installer).
# PACKAGE-1.1 fix: must outrank sibling VitDAW-Edu-Project-* dirs, otherwise an
# older project package next to the install wins and the app ships the stale lesson.
$lessonBase = Join-Path $Root "coord\lesson-designs\music-creation-unit2"
if (Test-Path -LiteralPath (Join-Path $lessonBase "lesson-document.v0.yaml")) {
    [void]$candidates.Add($Root)
}
# sibling project package next to the app package (VitDAW-Edu-Project-*) — fallback only
$parent = Split-Path -Parent $Root
foreach ($dir in @(Get-ChildItem -LiteralPath $parent -Directory -Filter "VitDAW-Edu-Project-*" -ErrorAction SilentlyContinue | Sort-Object Name -Descending)) {
    [void]$candidates.Add($dir.FullName)
}

$lessonRootUsed = ""
foreach ($candidate in $candidates) {
    $doc = Join-Path $candidate "coord\lesson-designs\music-creation-unit2\lesson-document.v0.yaml"
    if (Test-Path -LiteralPath $doc) { $lessonRootUsed = $candidate; break }
}
if ($lessonRootUsed) {
    $unit = Join-Path $lessonRootUsed "coord\lesson-designs\music-creation-unit2"
    $bank = Join-Path $unit "lessonbank\bank.yaml"
    $corpus = @(
        (Join-Path $lessonRootUsed "coord\runs\LESSON-READINGS-1\readings.yaml"),
        (Join-Path $unit "lessonbank\unit2-core-materials.readings.yaml"),
        (Join-Path $unit "lessonbank\unit2-lieshimuqian.readings.yaml")
    )
    $seed = Join-Path $unit "assets\seed-midi-manifest.json"
    $wav = Join-Path $unit "assets\wav\material-wav-manifest.json"
    $env:VIT_LESSON_DOCUMENT_PATH = Join-Path $unit "lesson-document.v0.yaml"
    if (Test-Path -LiteralPath $bank) { $env:VIT_LESSON_BANK_PATH = $bank }
    $corpusPresent = @($corpus | Where-Object { Test-Path -LiteralPath $_ })
    if ($corpusPresent.Count -gt 0) { $env:VIT_LESSON_CORPUS_PATHS = ($corpusPresent -join [System.IO.Path]::PathSeparator) }
    if (Test-Path -LiteralPath $seed) { $env:VIT_LESSON_SEED_MANIFEST = $seed }
    if (Test-Path -LiteralPath $wav) { $env:VIT_LESSON_MATERIAL_WAV_MANIFEST = $wav }
    Write-Log "lesson-root=$lessonRootUsed bank=$bank corpus=$($corpusPresent.Count) seed=$seed wav=$wav"
    Write-Host "[Vit-DAW] 课例工程包：$lessonRootUsed"
}
else {
    Write-Log "lesson-root: not found (lesson features degrade honestly: bank_not_ready)"
    Write-Host "[Vit-DAW] 未找到课例工程包（-LessonRoot / VITDAW_LESSON_ROOT / 同级 VitDAW-Project-*）；课例将如实降级。" -ForegroundColor Yellow
}

$arguments = '--dev-root "{0}" --godot-exe "{1}" --godot-project-dir "{2}"' -f $Root, $GodotExe, $Frontend
Write-Log "starting: $VitShell $arguments"
Write-Host "[Vit-DAW] 启动 $VitShell"
try {
    Start-Process -FilePath $VitShell -ArgumentList $arguments -WorkingDirectory $Root | Out-Null
}
catch {
    Fail "拉起 VitShell 失败：$_"
}
Write-Log "vitShell launched"
'@
    Write-TextFile -Path (Join-Path $appDir "Start-VitDAW.ps1") -Encoding "utf8bom" -Content $startScript

    $cmdScript = @'
@echo off
rem Vit-DAW exhibition entry (generated by 590 PC-BUNDLE-1; see logs\launcher.log)
setlocal
start "" powershell.exe -NoProfile -ExecutionPolicy Bypass -WindowStyle Hidden -File "%~dp0Start-VitDAW.ps1" %*
endlocal
'@
    Write-TextFile -Path (Join-Path $appDir "启动VitDAW.cmd") -Encoding "ascii" -Content $cmdScript

    $resetScript = @'
#requires -Version 5.1
<#
    Vit-DAW 展演版复位脚本（590 PC-BUNDLE-1 生成）。
    删除本包内运行时状态（不碰包内运行件、不碰用户 %APPDATA%）：
      VitApp/Workspace、user-config、logs、
      frontend/.vit_history|.vit_agent|.vit_derived|VitApp/Workspace
    用法：powershell -ExecutionPolicy Bypass -File .\Reset-VitDAW.ps1 [-Yes]
#>
[CmdletBinding()]
param([switch]$Yes)
$ErrorActionPreference = "Stop"
$Root = $PSScriptRoot
$targets = @(
    (Join-Path $Root "VitApp\Workspace"),
    (Join-Path $Root "user-config"),
    (Join-Path $Root "logs"),
    (Join-Path $Root "frontend\.vit_history"),
    (Join-Path $Root "frontend\.vit_agent"),
    (Join-Path $Root "frontend\.vit_derived"),
    (Join-Path $Root "frontend\VitApp\Workspace")
)
Write-Host "[Vit-DAW] 将要删除的运行时状态："
foreach ($t in $targets) { if (Test-Path -LiteralPath $t) { Write-Host "  - $t" } }
if (-not $Yes) {
    $answer = Read-Host "确认删除？(y/N)"
    if ($answer -notmatch '^[yY]') { Write-Host "已取消。"; exit 0 }
}
foreach ($t in $targets) {
    if (Test-Path -LiteralPath $t) { Remove-Item -LiteralPath $t -Recurse -Force; Write-Host "已删除 $t" }
}
Write-Host "[Vit-DAW] 复位完成（下次启动会重新生成缺省 Workspace/user-config/logs）。"
'@
    Write-TextFile -Path (Join-Path $appDir "Reset-VitDAW.ps1") -Encoding "utf8bom" -Content $resetScript

    # ---- app RUNBOOK ----
    $launchGodotName = if ($godotGui) { Split-Path -Leaf $godotGui } else { "Godot_v4.x-stable_win64.exe" }
    if ($singleInstaller) {
        $appRunbook = @"
# Vit-DAW 教育版（单一交互式安装器）RUNBOOK

- 包名：$appName（安装器 ``Vit_DAW_Edu_${PackageVersion}_Setup.exe``）
- 冻结 commit：``$($freeze.Sha)``（$($freeze.Date)）
- 组装时间：$((Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")) UTC
- 交付形态：**单一 Setup.exe**（Inno Setup 正常向导：安装目录页可改路径、任务页可勾选桌面图标）；VC++ / WebView2 / Surge XT 依赖内嵌，缺了才装，全程一次 UAC（管理员）
- 安装布局：``{app}\coord\lesson-designs\music-creation-unit2\``（课例 + 三卷读数）、``{app}\example-project\``、``{app}\resources\{vst3,soundfonts,licenses}\``
- 启动入口：桌面图标 / 开始菜单「Vit DAW Edu」/ ``{app}\启动VitDAW.cmd``，均无参转调 ``Start-VitDAW.ps1``（合并布局自动命中课例根，无需 ``-LessonRoot``）
- 包根 = VitShell 的 ``--dev-root``：``VitShell\VitShell.exe --dev-root <安装目录> --godot-exe tools\godot\$launchGodotName --godot-project-dir frontend``

## 1. 机器前置（一次性）

1. **Windows 10 1809+ / 11 x64**。WebView2 Runtime 与 VC++ 2015-2022 x64 由安装器检测，缺失才安装（内嵌）。
2. **Surge XT**：安装器内嵌 Surge XT VST3（仅在机器缺少时安装到 ``C:\Program Files\Common Files\VST3\Surge Synth Team``）；仅供仍以 Surge 为乐器的轨与出厂预设（``.fxp``）路径。课程试听/返听走包内 Juicy SF + GeneralUser GS 实时渲染与包内预渲染 wav，不需要 Surge。
3. 端口空闲：7878（agent HTTP）、7879（VitShell status）、8787（VspHub）、5555/5556（内核 ZMQ）、4444/4445（Godot UDP）。冲突时 agent 会退出并在 ``VitApp\Workspace\Logs\agent_last.log`` 报错。

## 2. 启动

- 双击桌面图标 / 开始菜单「Vit DAW Edu」；无图标机器可双击安装目录内 ``启动VitDAW.cmd``。三种入口行为一致。
- 课程入口不需要额外参数：启动脚本把 ``<安装目录>\coord\lesson-designs\music-creation-unit2\`` 当作合并布局课例根（``logs\launcher.log`` 会出现 ``lesson-root=<安装目录>`` 与 ``corpus=3``）。
- 启动后：VitShell 主窗 → agent 就绪 → 启动台（React）→ 新建/打开乐局进入 Godot DAW。
- 运行时状态全部隔离在包内：``VitApp\Workspace\``（内核 Workspace/日志）、``user-config\``（recents，替代 ``%APPDATA%\Vit-DAW``）、``logs\``（启动日志）、``frontend\`` 下的 Godot 缓存。**不写用户 ``%APPDATA%``，不碰开发仓。**

## 3. 课例工程包（已并入安装目录）

- ``coord\lesson-designs\music-creation-unit2\``（课例文档/素材/题库/试听 wav）+ ``coord\runs\LESSON-READINGS-1\readings.yaml``（三卷读数之一；另两卷在 ``lessonbank\``）。
- ``example-project\`` 为冻结示例工程；打开前建议复制到可写目录（产品会在旁边写 ``.vit_agent/`` 等侧车）。
- 三个启动入口都不会丢失课例根；若收到 ``bank_not_ready``，把 ``logs\launcher.log`` 与 ``VitApp\Workspace\Logs\`` 一起反馈（``MANIFEST.json`` 只在组装产物里，不在安装目录）。

## 4. 随包音源（resources 资源根）

- ``resources\vst3\juicysfplugin.vst3``：Juicy SF $BundledVst3Version（GPLv3）。
- ``resources\soundfonts\GeneralUser-GS.sf2``：GeneralUser GS $BundledSoundFontVersion（GeneralUser GS License v2.0）。
- ``resources\licenses\``：Juicy SF GPLv3/依赖许可、GeneralUser GS 许可与说明原文。
- 见 ``resources\README.md``（来源/版本/sha256/许可）；课程默认乐器即这两个随包音源，运行时按包内相对路径从 ``resources\`` 装载。

## 5. 复位 / 卸载

- 复位演示状态：``powershell -ExecutionPolicy Bypass -File .\Reset-VitDAW.ps1``（删 Workspace/user-config/logs/前端用户态；不动运行件）。
- 卸载：Windows 设置 → 应用 → Vit DAW Edu → 卸载（Inno 自带 uninstaller）；卸载会删除安装目录（含运行时状态）。

## 6. 已知边界

- 安装目录可自选；桌面图标在任务页可勾选（缺省勾选）。安装/卸载需要管理员（一次 UAC）。
- Godot 以**编辑器直启工程**方式运行（409 hidden boot 的硬前提）；因此包内带 Godot 编辑器 exe + 前端工程子集，不是导出件；首次启动如需重建导入缓存会较慢（默认全安全集已带 ``.godot`` 缓存 + CEF 扩展）。
- agent 的 runtimehost 在 dev-root 之外还会**回退探测** canonical ``D:/Vit_DAW``（``runtimehost.go`` 的 defaultDevRoot 追加候选，按 mtime 新鲜度排序）。若目标机同时存在 ``D:\Vit_DAW`` 开发检出，可能优先拉起开发树内核；展演机应无该目录（本包自包含）。
- ``rg``/``rg.exe`` 之类外部工具、LLM API key 等不在包内：聊天/LLM 功能依赖机器环境与用户配置（``~/.vit/config.json`` 等），本卡不打包凭据。
- **成曲步（s19）依赖 YuE2 生成引擎，本包不随附**：未配置或不可达时该步如实返回「生成引擎不可用」，其余步骤不受影响。需要现场成曲时，在 ``%USERPROFILE%\.vit\genapi_providers.json`` 写入可达的引擎地址（或用环境变量 ``VIT_GENAPI_CONFIG`` 指定配置文件路径）。

## 7. 自检

- 零栈核对（对**组装产物目录**，不是安装目录；安装目录不带 MANIFEST.json）：``powershell -ExecutionPolicy Bypass -File <repo>\scripts\verify_bundle.ps1 -BundleDir <本包根>``（逐件 sha256 + 关键件 + 合并布局课例根/随包音源/启动参数一致性）。
- 清单：``MANIFEST.json``（commit、逐件 sha256、文件数、来源 HEAD、随包音源哈希、已知边界）。
"@
    }
    else {
    $appRunbook = @"
# Vit-DAW 展演版（app 安装包）RUNBOOK

- 包名：$appName
- 冻结 commit：``$($freeze.Sha)``（$($freeze.Date)）
- 组装时间：$((Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")) UTC
- 入口：``启动VitDAW.cmd``（双击；隐藏控制台转调 ``Start-VitDAW.ps1``，日志 ``logs\launcher.log``）
- 包根 = VitShell 的 ``--dev-root``：``VitShell\VitShell.exe --dev-root <本包根> --godot-exe tools\godot\$launchGodotName --godot-project-dir frontend``

## 1. 机器前置（一次性）

1. **Windows 10 1809+ / 11 x64**，确保 WebView2 Runtime 已安装（Win11/新版 Win10 通常自带；VitShell 缺失会弹系统错误框）。
2. **VC++ 2015-2022 x64 运行库**（``vcruntime140.dll``/``vcruntime140_1.dll``）；若 installer 构建时带了 redist 会提示安装。
3. **Surge XT（非必需）**：仅供仍以 Surge 为乐器的轨与出厂预设（``.fxp``）路径；课程试听/返听走包内 Juicy SF + GeneralUser GS 与预渲染 wav，不需要 Surge；纯新建工程也不需要。成曲步（s19）依赖 YuE2 生成引擎，不随包；未配置或不可达时该步如实返回生成引擎不可用。
4. 端口空闲：7878（agent HTTP）、7879（VitShell status）、8787（VspHub）、5555/5556（内核 ZMQ）、4444/4445（Godot UDP）。冲突时 agent 会退出并在 ``VitApp\Workspace\Logs\agent_last.log`` 报错。

## 2. 启动

- 推荐：双击 ``启动VitDAW.cmd``。默认从同级目录的 ``VitDAW-Project-*`` 自动发现课例工程包；也可显式：
  ``powershell -ExecutionPolicy Bypass -File .\Start-VitDAW.ps1 -LessonRoot "<project 包绝对路径>"``
- 启动后：VitShell 主窗 → agent 就绪 → 启动台（React）→ 新建/打开乐局进入 Godot DAW。
- 运行时状态全部隔离在包内：``VitApp\Workspace\``（内核 Workspace/日志）、``user-config\``（recents，替代 ``%APPDATA%\Vit-DAW``）、``logs\``（启动日志）、``frontend\`` 下的 Godot 缓存。**不写用户 ``%APPDATA%``，不碰开发仓。**

## 3. 课例工程包（project 包）

- A 方式（推荐）：app 包与 ``VitDAW-Project-*`` 保持同级，启动脚本自动挂接。
- B 方式：把 project 包的 ``coord\`` 目录复制进本包根，然后用 ``-LessonRoot <本包根>``（或合并后直接双击）。
- 未挂接课例时，启动台与聊天可用，但课例入口会如实显示 ``bank_not_ready``（不是崩溃）。

## 4. 复位 / 卸载

- 复位演示状态：``powershell -ExecutionPolicy Bypass -File .\Reset-VitDAW.ps1``（删 Workspace/user-config/logs/前端用户态；不动运行件）。
- 卸载：Windows 设置 → 应用 → Vit DAW → 卸载（Inno 自带 uninstaller）；卸载会删除安装目录（含运行时状态）。

## 5. 已知边界

- 本包不含课例内容（课例在 project 包）；不含 Surge XT 与任何第三方 VST3 插件；VST3 为机器级安装。
- Godot 以**编辑器直启工程**方式运行（409 hidden boot 的硬前提）；因此包内带 Godot 编辑器 exe + 前端工程子集，不是导出件；首次启动如需重建导入缓存会较慢（默认全安全集已带 ``.godot`` 缓存 + CEF 扩展）。
- agent 的 runtimehost 在 dev-root 之外还会**回退探测** canonical ``D:/Vit_DAW``（``runtimehost.go`` 的 defaultDevRoot 追加候选，按 mtime 新鲜度排序）。若目标机同时存在 ``D:\Vit_DAW`` 开发检出，可能优先拉起开发树内核；展演机应无该目录（本包自包含）。
- ``rg``/``rg.exe`` 之类外部工具、LLM API key 等不在包内：聊天/LLM 功能依赖机器环境与用户配置（``~/.vit/config.json`` 等），本卡不打包凭据。

## 6. 自检

- 零栈核对：``powershell -ExecutionPolicy Bypass -File <repo>\scripts\verify_bundle.ps1 -BundleDir <本包根>``（逐件 sha256 + 关键件 + 启动参数一致性）。
- 清单：``MANIFEST.json``（commit、逐件 sha256、文件数、来源 HEAD、已知边界）。
"@
    }
    Write-TextFile -Path (Join-Path $appDir "RUNBOOK.md") -Encoding "utf8bom" -Content $appRunbook

    # ---- 611 single-installer: installed 使用说明 + Inno info pages ----
    if ($singleInstaller) {
        $installedReadme = @"
# Vit-DAW Edu 使用说明（安装后）

- 版本：$PackageVersion（冻结 commit ``$($freeze.Sha)``）
- 安装目录：本文件所在目录（安装器可自选，缺省 ``%LOCALAPPDATA%\Programs\Vit DAW Edu``）
- 请从**桌面图标 / 开始菜单「Vit DAW Edu」/ 本目录的 启动VitDAW.cmd** 启动；三种入口等价，都会自动找到随包课例，不需要任何参数。

## 随包内容

- 课例工程包：``coord\lesson-designs\music-creation-unit2\``（课例文档/素材/题库/试听 wav/三卷读数）与 ``coord\runs\LESSON-READINGS-1\readings.yaml``。
- 示例工程：``example-project\``（打开前建议先复制到可写目录）。
- 随包音源（资源根 ``resources\``）：
  - ``resources\vst3\juicysfplugin.vst3``（Juicy SF $BundledVst3Version，GPLv3）
  - ``resources\soundfonts\GeneralUser-GS.sf2``（GeneralUser GS $BundledSoundFontVersion）
  - ``resources\licenses\``（Juicy SF GPLv3/依赖许可、GeneralUser GS 许可与说明原文）；详见 ``resources\README.md``。
- Godot 编辑器运行时随包，**不需要单独安装 Godot**；首次启动会多等十几秒做 Godot 导入。

## 依赖（安装时一次 UAC）

- VC++ 2015-2022 x64 运行库、Microsoft Edge WebView2 Runtime、Surge XT VST3：均内嵌在安装器里，已装则跳过；安装/卸载需要管理员权限。

## 启动自检

- 启动后查看 ``logs\launcher.log``：应出现 ``lesson-root=<安装目录>`` 与 ``corpus=3``。若出现 ``bank_not_ready``，把该日志与 ``VitApp\Workspace\Logs\`` 一起反馈。
- 卸载：Windows 设置 → 应用 → Vit DAW Edu → 卸载。

## API key（新机自行配置，安装包内不含任何 key）

在 ``%USERPROFILE%\.vit\config.json`` 写入：

``````json
{ "baseUrl": "https://api.deepseek.com/v1", "apiKey": "<你自己的 key>", "defaultModel": "deepseek-flash" }
``````

无 key 时：本地课程内容、判分、编辑器、试听 wav 正常；仅对话/讲解的 LLM 部分如实降级。
- 成曲步（s19）依赖 YuE2 生成引擎，安装包不含；未配置时该步如实不可用，其余功能正常。
"@
        Write-TextFile -Path (Join-Path $appDir "使用说明.md") -Encoding "utf8bom" -Content $installedReadme

        $installInfoBefore = @"
Vit DAW Edu 安装须知（$PackageVersion）

 1. 安装器会先安装缺失的系统依赖：VC++ 2015-2022 x64 / WebView2 Runtime / Surge XT VST3；
    已有则跳过。整个安装只需要一次管理员提权（UAC）。
 2. 下一步可选择安装目录；再下一步可勾选“创建桌面快捷方式”。
 3. 课例工程包与随包音源已包含在本安装器内，装完即用。
 4. 系统要求：Windows 10 1809+ / Windows 11，64 位。
 5. 装完后从桌面图标、开始菜单「Vit DAW Edu」或安装目录的 启动VitDAW.cmd 启动。
"@
        Write-TextFile -Path (Join-Path $appDir "installer/info-before.txt") -Encoding "utf8bom" -Content $installInfoBefore

        $installInfoAfter = @"
Vit DAW Edu 安装完成。

  • 启动：桌面图标「Vit DAW Edu」 / 开始菜单 / 安装目录的 启动VitDAW.cmd
  • 课例工程包、示例工程与随包音源已安装到本目录，三个入口都会自动加载课例，无需额外参数。
  • 启动日志：本目录 logs\launcher.log（可核对 lesson-root 与 corpus=3）。
  • 使用说明：本目录 使用说明.md
  • 卸载：Windows 设置 → 应用 → Vit DAW Edu → 卸载。
"@
        Write-TextFile -Path (Join-Path $appDir "installer/info-after.txt") -Encoding "utf8bom" -Content $installInfoAfter
    }

    # ---- Inno Setup script (generated; template modeled on Export/installer/Vit_DAW_setup_v0.92.iss) ----
    $issPath = Join-Path $appDir ("installer/VitDAW_setup_" + $PackageVersion + ".iss")
    $iss = @"
; Vit-DAW Edu installer (Inno Setup 6) - generated by 590 PC-BUNDLE-1.
; Template modeled on Export/installer/Vit_DAW_setup_v0.92.iss (frozen commit).
; Build: run scripts/assemble_exhibition_bundle.ps1 -MakeInstaller (or call ISCC.exe manually).
; Card 611 (EDU-INSTALLER-SINGLE-SETUP-1): the interactive installer is the only Edu
; delivery. In -SingleInstaller mode the lesson project package, the example project and
; the bundled audio assets (Juicy SF VST3 + GeneralUser GS + licenses) are installed under
; {app}; every shortcut launches Start-VitDAW.ps1 with NO -LessonRoot (the merged layout
; is a native candidate of the generated launcher), so the course never degrades to
; bank_not_ready. VC++ / WebView2 / Surge XT dependencies stay embedded and are installed
; only when missing; the whole setup needs exactly one UAC (PrivilegesRequired=admin).
#define MyAppName "Vit DAW Edu"
#define MyAppVersion "$PackageVersion"
#define MyAppPublisher "Vit-DAW"
#define ScriptDir ExtractFileDir(SourcePath)
#define ReleaseDir ScriptDir + "\.."
#if FileExists(ScriptDir + "\redist\vc_redist.x64.exe")
  #define HasVcRedist "1"
#else
  #define HasVcRedist "0"
#endif

[Setup]
AppId={{A7B8C9D0-E1F2-4A5B-9C8D-7E6F5A4B3C2D}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppVerName={#MyAppName} {#MyAppVersion}
AppPublisher={#MyAppPublisher}
AppComments=Vit-DAW Edu: bundled course package + audio assets; install dir and desktop icon are selectable.
DefaultDirName={localappdata}\Programs\{#MyAppName}
UsePreviousAppDir=no
DisableDirPage=no
DefaultGroupName={#MyAppName}
OutputDir=..\..\installer-out
OutputBaseFilename=Vit_DAW_Edu_{#MyAppVersion}_Setup
SetupIconFile={#ScriptDir}\Vit-logo.ico
UninstallDisplayIcon={app}\VitShell\VitShell.exe
Compression=lzma2/ultra64
SolidCompression=yes
PrivilegesRequired=admin
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
DisableProgramGroupPage=yes
WizardStyle=modern
ShowLanguageDialog=no
MinVersion=10.0.17763
$(if ($singleInstaller) { "InfoBeforeFile={#ScriptDir}\info-before.txt" } else { "" })
$(if ($singleInstaller) { "InfoAfterFile={#ScriptDir}\info-after.txt" } else { "" })

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"

[InstallDelete]
Type: filesandordirs; Name: "{app}\ui"
Type: filesandordirs; Name: "{app}\kernel"
Type: filesandordirs; Name: "{app}\hub"
Type: filesandordirs; Name: "{app}\bridge"
Type: filesandordirs; Name: "{app}\python_embed"
Type: files; Name: "{app}\Vit_DAW.exe"
Type: files; Name: "{app}\Vit_DAW_Launcher.exe"
Type: files; Name: "{app}\start_all.ps1"
Type: files; Name: "{app}\start_all.bat"

[Files]
Source: "{#ReleaseDir}\*"; DestDir: "{app}"; Excludes: "installer\*,logs\*,user-config\*"; Flags: ignoreversion recursesubdirs createallsubdirs
; Inno's wildcard [Files] Source skips names beginning with a dot, so the generated
; frontend/VitApp/Workspace/Logs/.keep placeholder needs an explicit entry (the directory
; itself would otherwise be created empty by createallsubdirs).
Source: "{#ReleaseDir}\frontend\VitApp\Workspace\Logs\.keep"; DestDir: "{app}\frontend\VitApp\Workspace\Logs"; Flags: ignoreversion
#if FileExists(ScriptDir + "\redist\vc_redist.x64.exe")
[Files]
Source: "{#ScriptDir}\redist\vc_redist.x64.exe"; DestDir: "{tmp}"; Flags: deleteafterinstall
#endif
#if DirExists(ScriptDir + "\redist\surge\Surge Synth Team")
[Files]
Source: "{#ScriptDir}\redist\surge\Surge Synth Team\*"; DestDir: "{commonpf64}\Common Files\VST3\Surge Synth Team"; Flags: ignoreversion recursesubdirs createallsubdirs; Check: not SurgeVst3Present
#endif
#if FileExists(ScriptDir + "\redist\MicrosoftEdgeWebview2Setup.exe")
[Files]
Source: "{#ScriptDir}\redist\MicrosoftEdgeWebview2Setup.exe"; DestDir: "{tmp}"; Flags: deleteafterinstall
#endif

[Icons]
Name: "{group}\{#MyAppName}"; Filename: "{sys}\WindowsPowerShell\v1.0\powershell.exe"; Parameters: "-NoProfile -ExecutionPolicy Bypass -WindowStyle Hidden -File ""{app}\Start-VitDAW.ps1"""; WorkingDir: "{app}"; Comment: "Start Vit DAW"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{sys}\WindowsPowerShell\v1.0\powershell.exe"; Parameters: "-NoProfile -ExecutionPolicy Bypass -WindowStyle Hidden -File ""{app}\Start-VitDAW.ps1"""; WorkingDir: "{app}"; Tasks: desktopicon

[Run]
#if FileExists(ScriptDir + "\redist\vc_redist.x64.exe")
Filename: "{tmp}\vc_redist.x64.exe"; Parameters: "/install /quiet /norestart"; StatusMsg: "Installing Microsoft Visual C++ 2015-2022 (x64)..."; Flags: waituntilterminated; Check: not IsVCRuntimePresent
#endif
#if FileExists(ScriptDir + "\redist\MicrosoftEdgeWebview2Setup.exe")
Filename: "{tmp}\MicrosoftEdgeWebview2Setup.exe"; Parameters: "/silent /install"; StatusMsg: "Installing Microsoft Edge WebView2 Runtime..."; Flags: waituntilterminated; Check: not IsWebView2Present
#endif
Filename: "{sys}\WindowsPowerShell\v1.0\powershell.exe"; Parameters: "-NoProfile -ExecutionPolicy Bypass -WindowStyle Hidden -File ""{app}\Start-VitDAW.ps1"""; Description: "Launch Vit DAW now"; WorkingDir: "{app}"; Flags: postinstall nowait skipifsilent

[Code]
// 611: embedded dependencies are only installed when missing (one UAC for everything).
function SurgeVst3Present: Boolean;
begin
  Result := DirExists(ExpandConstant('{commonpf64}\Common Files\VST3\Surge Synth Team'));
end;

function IsVCRuntimePresent: Boolean;
begin
  Result :=
    FileExists(ExpandConstant('{sys}\vcruntime140.dll')) and
    FileExists(ExpandConstant('{sys}\vcruntime140_1.dll'));
end;

function IsWebView2Present: Boolean;
begin
  Result :=
    RegKeyExists(HKLM64, 'SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}') or
    RegKeyExists(HKCU, 'SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}');
end;

function InitializeSetup: Boolean;
begin
  Result := True;
  if not IsWin64 then
  begin
    MsgBox('Vit DAW requires a 64-bit Windows system.', mbError, MB_OK);
    Result := False;
    exit;
  end;
  if ('{#HasVcRedist}' = '0') and (not IsVCRuntimePresent) then
  begin
    MsgBox('Microsoft Visual C++ 2015-2022 x64 runtime is required.'#13#10 +
      'This installer was built without bundled vc_redist.x64.exe.'#13#10 +
      'Please install the VC++ runtime manually.',
      mbError, MB_OK);
    Result := False;
    exit;
  end;
end;
"@
    Write-TextFile -Path $issPath -Encoding "utf8bom" -Content $iss

    $launchInfo = [ordered]@{
        entry_cmd          = "启动VitDAW.cmd"
        entry_ps1          = "Start-VitDAW.ps1"
        dev_root           = "."
        vit_shell_exe      = "VitShell/VitShell.exe"
        godot_exe          = "tools/godot/" + (Split-Path -Leaf $godotGui)
        godot_console_exe  = if ($godotConsole) { "tools/godot/" + (Split-Path -Leaf $godotConsole) } else { "" }
        godot_project_dir  = "frontend"
        agent_exe          = "agent/bin/VitAgent.exe"
        hub_exe            = "agent/bin/VspHub.exe"
        kernel_exe         = "VitApp/build/VitApp_artefacts/Release/VitApp.exe"
        webui_dist         = "agent/webui/dist"
        user_config_dir    = "user-config"
        status_port        = 7879
        agent_http_addr    = "127.0.0.1:7878"
        lesson_env_contract = @(
            "VIT_LESSON_DOCUMENT_PATH",
            "VIT_LESSON_BANK_PATH",
            "VIT_LESSON_CORPUS_PATHS",
            "VIT_LESSON_SEED_MANIFEST",
            "VIT_LESSON_MATERIAL_WAV_MANIFEST"
        )
    }
    if ($singleInstaller) {
        # 611: merged lesson layout + bundled audio resource root. The generated launcher
        # resolves lesson_root="." with no arguments; verify_bundle.ps1 checks every entry.
        $launchInfo["single_installer"] = $true
        $launchInfo["lesson"] = [ordered]@{
            lesson_root   = "."
            layout        = "merged"
            document      = "coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml"
            bank          = "coord/lesson-designs/music-creation-unit2/lessonbank/bank.yaml"
            corpus        = @(
                "coord/runs/LESSON-READINGS-1/readings.yaml",
                "coord/lesson-designs/music-creation-unit2/lessonbank/unit2-core-materials.readings.yaml",
                "coord/lesson-designs/music-creation-unit2/lessonbank/unit2-lieshimuqian.readings.yaml"
            )
            seed_manifest = "coord/lesson-designs/music-creation-unit2/assets/seed-midi-manifest.json"
            wav_manifest  = "coord/lesson-designs/music-creation-unit2/assets/wav/material-wav-manifest.json"
            example_project = "example-project/" + $exampleProjectName
        }
        $launchInfo["bundled_resources"] = [ordered]@{
            root          = "resources"
            vst3          = $bundledVst3Rel
            soundfont     = $bundledSoundFontRel
            licenses_root = "resources/licenses"
            vst3_version  = $BundledVst3Version
            soundfont_version = $BundledSoundFontVersion
        }
    }
    # 590 修正（2026-12-01 真栈验收）：包内运行件 mtime 置为组装时间。
    # agent 的 runtimehost 候选按 freshness 排序（包根优先，但 mtime 相同时
    # 开发树 D:/Vit_DAW 可能胜出）——实测从包内启动却从开发树拉起内核/hub。
    # 690：Inno 编译路径上限（MAX_PATH 260）——frontend 的 .godot/shader_cache 深层
    # 路径（<pkg>\installer\..\frontend\.godot\shader_cache\<hash64>\<hash40>.d3d12.cache）
    # 会把 ISCC 顶爆（实测 "系统找不到指定的路径"）。缓存可由 Godot 首启重建，不入包。
    $shaderCacheDir = Join-Path $appDir "frontend\.godot\shader_cache"
    if (Test-Path -LiteralPath $shaderCacheDir) { Remove-Item -LiteralPath $shaderCacheDir -Recurse -Force }

    foreach ($rel in @("agent\bin\VitAgent.exe", "agent\bin\VspHub.exe", "VitApp\build\VitApp_artefacts\Release\VitApp.exe")) {
        $runtimePath = Join-Path $appDir $rel
        if (Test-Path -LiteralPath $runtimePath) { (Get-Item -LiteralPath $runtimePath).LastWriteTime = Get-Date }
    }

    $extra = [ordered]@{
        minimal_frontend = [bool]$MinimalFrontend
        frontend_payload = @($frontendPayload | ForEach-Object { $_.Rel })
        installer_iss    = "installer/VitDAW_setup_$PackageVersion.iss"
        installer_compiled = $false
        vc_redist_bundled = (-not [string]::IsNullOrWhiteSpace($redistRoot))
        runtime_requirements = [ordered]@{
            webview2 = "Microsoft Edge WebView2 Runtime (system)"
            vcpp_x64 = "VC++ 2015-2022 x64 runtime (vcruntime140/140_1)"
            surge_xt = "Surge XT 1.3.4 VST3 + factory data - REQUIRED ONLY for final-version render (/lesson render); not for lesson audition wavs"
            godot = "bundled Godot editor runtime (hidden-boot direct project launch)"
        }
    }
    if ($singleInstaller) {
        # 611: single interactive installer - merged lesson layout + bundled audio assets.
        $extra["single_installer"] = $true
        $extra["lesson_merged"] = $true
        $extra["installer_delivery"] = "single interactive Setup.exe (Inno wizard: install-dir page + optional desktop-icon task); VC++/WebView2/Surge embedded and installed only when missing; one UAC"
        $extra["example_project"] = "example-project/" + $exampleProjectName
        $extra["installed_documents"] = [ordered]@{
            readme      = "使用说明.md"
            runbook     = "RUNBOOK.md"
            info_before = "installer/info-before.txt"
            info_after  = "installer/info-after.txt"
        }
        $extra["bundled_audio"] = [ordered]@{
            resource_root = "resources"
            juicysf = [ordered]@{
                path    = $bundledVst3Rel
                version = $BundledVst3Version
                source  = "https://github.com/Birch-san/juicysfplugin"
                license = "GPLv3"
                sha256  = $bundledVst3Sha
            }
            generaluser_gs = [ordered]@{
                path    = $bundledSoundFontRel
                version = $BundledSoundFontVersion
                source  = "https://www.schristiancollins.com/soundfonts"
                license = "GeneralUser GS License v2.0"
                sha256  = $bundledSfSha
            }
            licenses_root = "resources/licenses"
        }
    }

    # 690：安装器内嵌系统依赖（VC++ / WebView2 / Surge XT）——一次 UAC 装齐。
    $installerRedist = Join-Path $appDir "installer\redist"
    New-Directory $installerRedist
    foreach ($redistName in @("vc_redist.x64.exe", "MicrosoftEdgeWebview2Setup.exe")) {
        $redistSrc = Join-Path $redistRoot $redistName
        if (Test-Path -LiteralPath $redistSrc) { Copy-Item -LiteralPath $redistSrc -Destination (Join-Path $installerRedist $redistName) -Force }
        else { throw "[$ScriptId] redist vanished during assembly: $redistSrc" }
    }
    $surgeSrcBundle = $surgeMachineVst3
    if (Test-Path -LiteralPath $surgeSrcBundle) {
        # 611: Copy-Item -LiteralPath with a trailing "*" silently copies nothing for this
        # deep VST3 tree (and the SurgeXTData child is a junction to ProgramData), so stage
        # it with robocopy like the other payload trees; robocopy follows the junction and
        # materialises the factory data next to the plugin (same staging the 690 zip used).
        $surgeDst = Join-Path $installerRedist "surge\Surge Synth Team"
        Copy-RuntimeTree -SourceDir $surgeSrcBundle -DestDir $surgeDst -Label "SurgeXT"
        $surgeStaged = @(Get-ChildItem -LiteralPath $surgeDst -Recurse -File -Force -ErrorAction SilentlyContinue)
        if ($surgeStaged.Count -eq 0) { throw "[$ScriptId] Surge XT VST3 staging produced no files: $surgeDst" }
        Write-Step ("Surge XT staged for embedding: {0} files / {1}" -f $surgeStaged.Count, (Format-Size (($surgeStaged | Measure-Object -Property Length -Sum).Sum)))
    } else { throw "[$ScriptId] Surge XT VST3 vanished during assembly: $surgeSrcBundle" }

    # optional installer compile BEFORE the manifest is written so the setup exe
    # lives outside the package and never pollutes the pristine bundle.
    if ($MakeInstaller) {
        if ([string]::IsNullOrWhiteSpace($InnoCompiler)) {
            $candidates = @(
                (Join-Path ${env:ProgramFiles(x86)} "Inno Setup 6\ISCC.exe"),
                (Join-Path $env:ProgramFiles "Inno Setup 6\ISCC.exe")
            )
            $InnoCompiler = Resolve-FirstExisting $candidates
        }
        if ([string]::IsNullOrWhiteSpace($InnoCompiler)) {
            throw "[$ScriptId] -MakeInstaller: ISCC.exe not found. Install Inno Setup 6 or pass -InnoCompiler"
        }
        $installerOut = Join-Path $OutRoot "installer-out"
        New-Directory $installerOut
        Write-Step "compiling installer with Inno Setup: $InnoCompiler"
        & $InnoCompiler $issPath 2>&1 | ForEach-Object { Write-Host "  $_" }
        if ($LASTEXITCODE -ne 0) { throw "[$ScriptId] Inno Setup compile failed (exit $LASTEXITCODE)" }
        $setupExe = Join-Path $installerOut ("Vit_DAW_Edu_" + $PackageVersion + "_Setup.exe")
        if (-not (Test-Path -LiteralPath $setupExe)) {
            throw "[$ScriptId] Inno Setup reported success but setup exe not found: $setupExe"
        }
        $extra["installer_compiled"] = $true
        $extra["installer_setup_exe"] = $setupExe
        Write-Step "installer: $setupExe"
    }

    $manifestResult = Write-Manifest -PackageDir $appDir -Kind "app" -VersionInfo @{ version = $PackageVersion } `
        -SourceInfo $sourceCommitInfo -LaunchInfo $launchInfo -Extra $extra `
        -Exclusions $stateExclusions -KnownBoundaries $appBoundaries
    [void]$builtManifests.Add([pscustomobject]@{ Kind = "app"; Dir = $appDir; Count = $manifestResult.Count; Bytes = $manifestResult.TotalBytes })
    Write-Step ("app package done: {0} ({1} files / {2})" -f $appDir, $manifestResult.Count, (Format-Size $manifestResult.TotalBytes))
}

if ($wantProject) {
    if (Test-Path -LiteralPath $projectDir) {
        if (-not $Force) { throw "[$ScriptId] target exists: $projectDir (re-run with -Force to overwrite)" }
        Remove-TargetDir -TargetDir $projectDir -OutRoot $OutRoot -Prefix "VitDAW-Edu-Project-"
    }
    New-Directory $projectDir
    Write-Step "assembling project package: $projectDir"

    Extract-GitPaths -Sha $freeze.Sha -Paths $lessonGitPaths -DestDir $projectDir
    Write-Step "lesson payload extracted from commit $($freeze.Short)"

    $exampleDir = Join-Path $projectDir "example-project"
    New-ExampleProjectPayload -ExampleDir $exampleDir -PackageRoot $projectDir

    $projectRunbook = @"
# Vit-DAW 展演版（project 工程包）RUNBOOK

- 包名：$projectName
- 冻结 commit：``$($freeze.Sha)``（$($freeze.Date)）
- 组装时间：$((Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")) UTC
- 内容：``coord/lesson-designs/music-creation-unit2/**``（课例文档/素材/题库/试听 wav）+ ``coord/runs/LESSON-READINGS-1/readings.yaml`` + ``example-project/`` 示例工程。

## 1. 与 app 包挂接（二选一）

- A（推荐，不合并）：app 包与 project 包保持同级目录，``启动VitDAW.cmd`` 会自动发现同级 ``VitDAW-Project-*``；
  也可显式：``powershell -ExecutionPolicy Bypass -File <app包>\Start-VitDAW.ps1 -LessonRoot "<本包绝对路径>"``。
- B（合并）：把本包 ``coord\`` 目录复制进 app 包根（得到 ``<app包>\coord\...``），之后直接 ``启动VitDAW.cmd`` 即可；
  缺省课例相对路径按 agent cwd/exe 锚点向上回溯命中（agent/internal/chat/server.go:950-981）。

启动脚本会设置 5 个 env（agent 侧显式值原样优先，source: agent/internal/chat/server.go:723-739、lessonbank/payload.go:184-233）：

| env | 本包内文件 |
|---|---|
| ``VIT_LESSON_DOCUMENT_PATH`` | ``coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml`` |
| ``VIT_LESSON_BANK_PATH`` | ``coord/lesson-designs/music-creation-unit2/lessonbank/bank.yaml`` |
| ``VIT_LESSON_CORPUS_PATHS`` | ``coord/runs/LESSON-READINGS-1/readings.yaml`` + ``lessonbank/unit2-core-materials.readings.yaml`` + ``lessonbank/unit2-lieshimuqian.readings.yaml``（``;`` 分隔） |
| ``VIT_LESSON_SEED_MANIFEST`` | ``coord/lesson-designs/music-creation-unit2/assets/seed-midi-manifest.json`` |
| ``VIT_LESSON_MATERIAL_WAV_MANIFEST`` | ``coord/lesson-designs/music-creation-unit2/assets/wav/material-wav-manifest.json`` |

## 2. 示例工程

- ``example-project/`` 内为冻结示例工程（默认来自冻结 commit 的 ``coord/fixtures/legame/`` 手测乐局模板）。
- 打开前请把 ``.vit`` 复制到可写目录（本包若在只读介质上，产品无法在旁边写侧车）。
- 侧车 ``.vit_agent/<uuid>/``、``.vit_history/<uuid>/``、``.vit_derived/<uuid>/`` 由产品首次打开/保存时生成（projectstore.Resolve，agent/internal/projectstore/store.go:106-126），本包不伪造。

## 3. 已知边界

- 本包**不含运行件**（VitShell/Godot/agent/kernel/hub 在 app 包）；不含 Surge XT 与第三方 VST3；成曲步（s19）依赖 YuE2 生成引擎，不随包。
- 课例试听 wav 已随包（``assets/wav/`` 23 个 wav + ``material-wav-manifest.json``，冻结时生产件），现场试听不需要 Surge。
- 课例文档内部资产相对文档目录解析（lessondoc.ValidateDocument），因此保持 ``coord/lesson-designs/music-creation-unit2/`` 原始相对结构，勿把文档单独挪出。

## 4. 自检

- 零栈核对：``powershell -ExecutionPolicy Bypass -File <repo>\scripts\verify_bundle.ps1 -BundleDir <本包根>``
- 清单：``MANIFEST.json``（commit、逐件 sha256、文件数、已知边界）。
"@
    Write-TextFile -Path (Join-Path $projectDir "RUNBOOK.md") -Encoding "utf8bom" -Content $projectRunbook

    $projectLaunch = [ordered]@{
        lesson = [ordered]@{
            document      = "coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml"
            bank          = "coord/lesson-designs/music-creation-unit2/lessonbank/bank.yaml"
            corpus        = @(
                "coord/runs/LESSON-READINGS-1/readings.yaml",
                "coord/lesson-designs/music-creation-unit2/lessonbank/unit2-core-materials.readings.yaml",
                "coord/lesson-designs/music-creation-unit2/lessonbank/unit2-lieshimuqian.readings.yaml"
            )
            seed_manifest = "coord/lesson-designs/music-creation-unit2/assets/seed-midi-manifest.json"
            wav_manifest  = "coord/lesson-designs/music-creation-unit2/assets/wav/material-wav-manifest.json"
        }
        env = [ordered]@{
            VIT_LESSON_DOCUMENT_PATH        = "coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml"
            VIT_LESSON_BANK_PATH            = "coord/lesson-designs/music-creation-unit2/lessonbank/bank.yaml"
            VIT_LESSON_CORPUS_PATHS         = "coord/runs/LESSON-READINGS-1/readings.yaml;coord/lesson-designs/music-creation-unit2/lessonbank/unit2-core-materials.readings.yaml;coord/lesson-designs/music-creation-unit2/lessonbank/unit2-lieshimuqian.readings.yaml"
            VIT_LESSON_SEED_MANIFEST        = "coord/lesson-designs/music-creation-unit2/assets/seed-midi-manifest.json"
            VIT_LESSON_MATERIAL_WAV_MANIFEST = "coord/lesson-designs/music-creation-unit2/assets/wav/material-wav-manifest.json"
        }
        example_project = "example-project/" + $exampleProjectName
        app_package_contract = "app 包 Start-VitDAW.ps1 -LessonRoot <本项目包根>，或把本包 coord/ 合并进 app 包根"
    }
    $projectExtra = [ordered]@{
        example_project_source = if ($exampleProjectSource.StartsWith("git:")) { "$exampleProjectSource @ $($freeze.Short)" } else { "explicit -ExampleProject" }
        sidecar_included       = (-not [string]::IsNullOrWhiteSpace($exampleSidecarSource))
        lesson_git_paths       = $lessonGitPaths
    }
    $projectManifest = Write-Manifest -PackageDir $projectDir -Kind "project" -VersionInfo @{ version = $PackageVersion } `
        -SourceInfo $sourceCommitInfo -LaunchInfo $projectLaunch -Extra $projectExtra `
        -Exclusions $stateExclusions -KnownBoundaries $projectBoundaries
    [void]$builtManifests.Add([pscustomobject]@{ Kind = "project"; Dir = $projectDir; Count = $projectManifest.Count; Bytes = $projectManifest.TotalBytes })
    Write-Step ("project package done: {0} ({1} files / {2})" -f $projectDir, $projectManifest.Count, (Format-Size $projectManifest.TotalBytes))
}

# ---------------------------------------------------------------------------
# summary
# ---------------------------------------------------------------------------

Write-Host ""
Write-Host "== 590 PC-BUNDLE-1 assembly complete ==" -ForegroundColor Green
foreach ($m in $builtManifests) {
    Write-Host ("  {0,-8} {1}" -f $m.Kind, $m.Dir)
    Write-Host ("           {0} files / {1}" -f $m.Count, (Format-Size $m.Bytes))
}
Write-Host "  freeze commit : $($freeze.Sha)"
if ($singleInstaller) {
    Write-Host "  delivery      : single interactive Setup.exe - lesson project package + example project + bundled audio assets install under {app}" -ForegroundColor Green
    Write-Host "  entry         : desktop / start menu / 启动VitDAW.cmd -> Start-VitDAW.ps1 (no -LessonRoot; merged layout lesson-root)"
}
Write-Host "  verify (zero-stack): powershell -ExecutionPolicy Bypass -File scripts/verify_bundle.ps1 -BundleDir <each package>"
Write-Host "  launch verification: lead runs VitShell entry in a registered runtime-stack window (zero-stack here)."
# ---------------------------------------------------------------------------
# 690/611 EDU delivery zip
#   - default off; -BuildBundleZip emits <OutDir>/Vit_DAW_Edu_<ver>_<date>_<sha>.zip
#   - 611: the deliverable is ONE Setup.exe. In -SingleInstaller mode the zip therefore
#     contains only that Setup.exe; the former `一键安装并启动.cmd` and zip-level
#     `使用说明.md` are gone (install-time notes live in the installer wizard + {app}).
#   - legacy mode (no -SingleInstaller) still packs Setup.exe + the separate project package.
#   - dependencies (VC++ / WebView2 / Surge XT) are embedded in the installer, not in the zip.
# ---------------------------------------------------------------------------
if ($BuildBundleZip) {
    Write-Step "building EDU delivery zip"
    $todayTag = (Get-Date).ToString("yyyyMMdd")
    $zipName = "Vit_DAW_Edu_${PackageVersion}_${todayTag}_$($freeze.Short)"
    $zipRoot = Join-Path $OutRoot $zipName
    if (Test-Path -LiteralPath $zipRoot) { throw "[$ScriptId] zip staging exists: $zipRoot" }
    New-Directory $zipRoot

    $setupCandidate = Get-ChildItem -LiteralPath (Join-Path $OutRoot "installer-out") -Filter "Vit_DAW_Edu_*_Setup.exe" -File -ErrorAction SilentlyContinue | Sort-Object LastWriteTime -Descending | Select-Object -First 1
    if ($null -eq $setupCandidate) { throw "[$ScriptId] -BuildBundleZip needs -MakeInstaller (Vit_DAW_Edu_*_Setup.exe not found)" }
    Copy-Item -LiteralPath $setupCandidate.FullName -Destination (Join-Path $zipRoot $setupCandidate.Name)
    if (-not $singleInstaller -and (Test-Path -LiteralPath $projectDir)) {
        Copy-Item -LiteralPath $projectDir -Destination (Join-Path $zipRoot (Split-Path $projectDir -Leaf)) -Recurse
    }
    if ($singleInstaller) {
        Write-Step "611: single deliverable = $($setupCandidate.Name) (the transport zip carries only the Setup.exe)"
    }

    $zipPath = Join-Path $OutRoot ($zipName + ".zip")
    if (Test-Path -LiteralPath $zipPath) { Remove-Item -LiteralPath $zipPath -Force }
    Write-Step "compressing EDU delivery zip"
    Compress-Archive -Path (Join-Path $zipRoot "*") -DestinationPath $zipPath -CompressionLevel Optimal
    $zipSize = (Get-Item -LiteralPath $zipPath).Length
    Write-Host "  edu zip   : $zipPath ($([math]::Round($zipSize/1MB,1)) MB)"
}

exit 0
