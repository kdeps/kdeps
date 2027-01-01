# Tests of install.ps1, run by test_install_script.sh. Functions with the names
# of the web cmdlets answer from a table in place of GitHub.
param([string]$Script, [string]$Work)
$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"

$src = Join-Path $Work "src"
New-Item -ItemType Directory -Force -Path $src | Out-Null
Set-Content -Path (Join-Path $src "kdeps.exe") -Value "kdeps 3.2.0"
$zip = Join-Path $Work "kdeps.zip"
Compress-Archive -Path (Join-Path $src "kdeps.exe") -DestinationPath $zip -Force
$global:zip = $zip
$global:sum = (Get-FileHash -Algorithm SHA256 -Path $zip).Hash.ToLower()
$global:latest = "v3.2.0"

function global:Invoke-RestMethod {
    param($Uri, [switch]$UseBasicParsing)
    if ($Uri -like "*/latest") { return [pscustomobject]@{ tag_name = $global:latest } }
    return @(
        [pscustomobject]@{ tag_name = "v3.3.0"; assets = @() },
        [pscustomobject]@{ tag_name = "v3.2.0-nightly202701010948"; assets = @([pscustomobject]@{ name = "kdeps_3.2.0-nightly202701010948_checksums.txt" }) },
        [pscustomobject]@{ tag_name = "v3.2.0"; assets = @([pscustomobject]@{ name = "kdeps_3.2.0_checksums.txt" }) }
    )
}
function global:Invoke-WebRequest {
    param($Uri, $OutFile, [switch]$UseBasicParsing)
    if ($Uri -like "*/v3.2.0/*.zip" -or $Uri -like "*/v3.2.0-nightly202701010948/*.zip") { Copy-Item $global:zip $OutFile; return }
    if ($Uri -like "*/kdeps_3.2.0*_checksums.txt") {
        Set-Content -Path $OutFile -Value "$global:sum  kdeps_Windows_x86_64.zip"
        return
    }
    throw "404 $Uri"
}

$failed = 0
function Check($name, $ok) {
    if ($ok) { Write-Host "PASS $name" } else { Write-Host "FAIL $name"; $script:failed++ }
}

$oldPath = [Environment]::GetEnvironmentVariable("Path", "User")
try {
    $ErrorActionPreference = "Continue"
    $block = [scriptblock]::Create((Get-Content -Raw $Script))

    $out = & $block -BinDir (Join-Path $Work "a") 6>&1 | Out-String
    Check "installs the latest release" ((Test-Path (Join-Path $Work "a/kdeps.exe")) -and $out -like "*Installed kdeps 3.2.0*")
    Check "leaves the settings of the session" ($ErrorActionPreference -eq "Continue")

    $out = & $block -BinDir (Join-Path $Work "b") -Tag 3.2.0 6>&1 | Out-String
    Check "takes a version without its v" (Test-Path (Join-Path $Work "b/kdeps.exe"))

    $global:latest = "v3.3.0"
    $out = & $block -BinDir (Join-Path $Work "c") 6>&1 | Out-String
    Check "installs the release before one with no files yet" ((Test-Path (Join-Path $Work "c/kdeps.exe")) -and $out -like "*files of v3.3.0 are not there yet: installing v3.2.0*")

    $message = ""
    try { & $block -BinDir (Join-Path $Work "d") -Tag v3.3.0 6>&1 | Out-Null } catch { $message = "$_" }
    Check "a named release with no files is an error" (-not (Test-Path (Join-Path $Work "d")) -and $message -like "There is no kdeps to download*")

    $global:latest = "v3.2.0-nightly202701010948"
    $out = & $block -BinDir (Join-Path $Work "f") 6>&1 | Out-String
    Check "installs the stable release when a nightly build is the latest" ($out -like "*Installed kdeps 3.2.0 in*")

    $out = & $block -BinDir (Join-Path $Work "g") -Tag nightly 6>&1 | Out-String
    Check "the word nightly installs the newest nightly build" ($out -like "*Installed kdeps 3.2.0-nightly202701010948 in*")

    $global:sum = "00"
    $message = ""
    try { & $block -BinDir (Join-Path $Work "e") -Tag v3.2.0 6>&1 | Out-Null } catch { $message = "$_" }
    Check "refuses a download with a wrong checksum" (-not (Test-Path (Join-Path $Work "e")) -and $message -like "*Nothing was installed*")
} finally {
    if ($env:OS -eq "Windows_NT") { [Environment]::SetEnvironmentVariable("Path", $oldPath, "User") }
}
exit $failed
