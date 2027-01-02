#Requires -Version 5.1
<#
.SYNOPSIS
  Install kdeps on Windows.
.DESCRIPTION
  Downloads the newest stable (or a pinned) kdeps release zip from GitHub, extracts
  kdeps.exe into an install directory, and adds that directory to the user's
  PATH. Does the same as install.sh -b DIR VERSION.
.PARAMETER BinDir
  Directory to install kdeps.exe into. Defaults to "$env:USERPROFILE\.local\bin".
.PARAMETER Tag
  Release to install, such as v3.40.0 or 3.40.0, or the word nightly for the
  newest nightly build. Defaults to the newest stable release.
.EXAMPLE
  irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1 | iex
.EXAMPLE
  & ([scriptblock]::Create((irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1))) -Tag v3.40.0 -BinDir C:\tools\bin
#>
[CmdletBinding()]
param(
    [string]$BinDir = "$env:USERPROFILE\.local\bin",
    [string]$Tag = ""
)

# Everything runs in one script block: with `irm ... | iex` the script runs in
# the user's own session, where a setting would stay and `exit` would close
# the window.
& {
    param([string]$BinDir, [string]$Tag)

    $ErrorActionPreference = "Stop"
    # The progress bar of Windows PowerShell 5.1 makes a download many times slower.
    $ProgressPreference = "SilentlyContinue"

    function Write-Info($msg) { Write-Host $msg -ForegroundColor Cyan }
    function Write-Success($msg) { Write-Host $msg -ForegroundColor Green }

    $releases = "https://github.com/kdeps/kdeps/releases"
    $api = "https://api.github.com/repos/kdeps/kdeps/releases"
    $asset = "kdeps_Windows_x86_64.zip"

    if (-not [Environment]::Is64BitOperatingSystem) {
        throw "kdeps needs a 64-bit Windows."
    }
    if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64" -or $env:PROCESSOR_ARCHITEW6432 -eq "ARM64") {
        Write-Info "There is no kdeps for Windows on ARM yet: this is the x86_64 one, which Windows 11 runs in emulation."
    }

    # Save-Release downloads the zip of a release into a folder and checks it.
    # False: the release has no files (yet). A wrong checksum is an error.
    function Save-Release([string]$Tag, [string]$Dir, [bool]$Pinned) {
        $sums = "kdeps_$($Tag -replace '^v', '')_checksums.txt"
        try {
            Invoke-WebRequest -Uri "$releases/download/$Tag/$asset" -OutFile (Join-Path $Dir $asset) -UseBasicParsing
        } catch {
            Write-Info "No download of kdeps ${Tag}: $($_.Exception.Message)"
            return $false
        }
        try {
            Invoke-WebRequest -Uri "$releases/download/$Tag/$sums" -OutFile (Join-Path $Dir $sums) -UseBasicParsing
        } catch {
            # The checksums come last: a release without them is not complete.
            if (-not $Pinned) { return $false }
            Write-Info "kdeps $Tag has no checksums file; the download is not checked."
            return $true
        }
        $want = ""
        foreach ($line in Get-Content (Join-Path $Dir $sums)) {
            $fields = $line.Trim() -split '\s+'
            if ($fields.Count -eq 2 -and $fields[1] -eq $asset) { $want = $fields[0] }
        }
        $got = (Get-FileHash -Algorithm SHA256 -Path (Join-Path $Dir $asset)).Hash
        if ($want -ne $got) {
            throw "The download is damaged or changed (sha256 $got, want $want). Nothing was installed. Run the command again."
        }
        return $true
    }

    # Get-CompleteRelease names the newest release of a channel that has its
    # files, other than $Skip. Empty: there is none.
    function Get-CompleteRelease([bool]$Nightly, [string]$Skip) {
        foreach ($rel in (Invoke-RestMethod -Uri "${api}?per_page=20" -UseBasicParsing)) {
            if ($rel.tag_name -ne $Skip -and ($rel.tag_name -like "*-nightly*") -eq $Nightly -and
                ($rel.assets | Where-Object { $_.name -like "*_checksums.txt" })) {
                return $rel.tag_name
            }
        }
        return ""
    }

    $nightly = $Tag -eq "nightly"
    $pinned = -not ([string]::IsNullOrEmpty($Tag) -or $Tag -eq "latest" -or $nightly)
    if ($nightly) {
        Write-Info "Checking GitHub for the newest nightly build of kdeps..."
        $Tag = Get-CompleteRelease $true ""
        if (-not $Tag) {
            throw "GitHub did not answer with a nightly build. Try again, or name one from $releases"
        }
    } elseif (-not $pinned) {
        Write-Info "Checking GitHub for the latest kdeps release..."
        # The page of the release, not the API: the API answers only some
        # questions an hour from one network address.
        $Tag = (Invoke-RestMethod -Uri "$releases/latest" -Headers @{ Accept = "application/json" } -UseBasicParsing).tag_name
        if ([string]::IsNullOrEmpty($Tag)) {
            throw "GitHub did not answer with the latest release. Try again, or name a version from $releases"
        }
        # A nightly build can be the latest on GitHub. Its name starts with the
        # stable release before it: vX.Y.Z-nightly<time> comes after vX.Y.Z.
        $Tag = $Tag -replace '-nightly.*$', ''
    } elseif ($Tag -match '^\d') {
        $Tag = "v$Tag"
    }

    $tmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ([System.IO.Path]::GetRandomFileName())
    New-Item -ItemType Directory -Path $tmpDir -Force | Out-Null
    try {
        Write-Info "Downloading kdeps $Tag..."
        $saved = Save-Release $Tag $tmpDir $pinned
        if (-not $saved -and -not $pinned) {
            # A new release is the latest for some minutes before its files are there.
            $newest = $Tag
            $Tag = Get-CompleteRelease $nightly $newest
            if ($Tag) {
                Write-Info "The files of $newest are not there yet: installing $Tag. To get $newest later, run: kdeps upgrade --self"
                $saved = Save-Release $Tag $tmpDir $false
            }
        }
        if (-not $saved) {
            throw "There is no kdeps to download for that release. See the releases: $releases"
        }

        Expand-Archive -Path (Join-Path $tmpDir $asset) -DestinationPath $tmpDir -Force
        $exeSrc = Get-ChildItem -Path $tmpDir -Filter "kdeps.exe" -Recurse | Select-Object -First 1
        if (-not $exeSrc) {
            throw "kdeps.exe is not in the downloaded archive."
        }
        if (-not (Test-Path $BinDir)) {
            New-Item -ItemType Directory -Path $BinDir -Force | Out-Null
        }
        # PATH needs the full path.
        $BinDir = (Resolve-Path $BinDir).Path
        Copy-Item -Path $exeSrc.FullName -Destination (Join-Path $BinDir "kdeps.exe") -Force
    } finally {
        Remove-Item -Path $tmpDir -Recurse -Force -ErrorAction SilentlyContinue
    }
    Write-Success "Installed kdeps $($Tag -replace '^v', '') in $BinDir"

    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if (($userPath -split ";") -notcontains $BinDir) {
        $newUserPath = if ($userPath) { "$userPath;$BinDir" } else { $BinDir }
        [Environment]::SetEnvironmentVariable("Path", $newUserPath, "User")
        Write-Info "Added $BinDir to your user PATH."
    }
    if (($env:Path -split ";") -notcontains $BinDir) {
        $env:Path = "$env:Path;$BinDir"
    }
    $found = Get-Command kdeps -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($found -and $found.Source -and $found.Source -ne (Join-Path $BinDir "kdeps.exe")) {
        Write-Host "Another kdeps comes first in your PATH: $($found.Source). Remove it, or put $BinDir before it." -ForegroundColor Yellow
    }
    Write-Host "Start: kdeps new my-agent"
} -BinDir $BinDir -Tag $Tag
