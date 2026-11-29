#requires -Version 7
<#
.SYNOPSIS
    Run one measurement phase against build/mvplayer.exe: launch, open N videos,
    scan the window, close, and keep the probe log + scan as a named pair.

.DESCRIPTION
    Wraps evidence/drive.ps1 (launch/click/esc/scan/close) so each phase produces
    trace-<Name>.log and scan-<Name>.csv. Click coordinates are physical screen
    pixels for this machine's 2560x1440 @150% display with the app window at
    (309,75); they are recorded in the investigation doc.

    Opening a file is verified against the probe log instead of trusted: the last
    painted frame must carry one more video image than before, otherwise the whole
    打开视频 → Desktop → file → 打开选中 sequence is retried. Synthetic clicks are
    occasionally swallowed (foreground lock), so a fixed click script is not
    reliable enough on its own.

    The probe build writes one line per painted frame to trace.log
    (see probe-fyne.ps1).

.PARAMETER Files
    How many videos to open (1..4).

.PARAMETER Seconds
    Scan length once every file is open.
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$Name,
    [Parameter(Mandatory = $true)][int]$Files,
    [int]$Seconds = 90
)

$ErrorActionPreference = 'Stop'
$here = Split-Path -Parent $MyInvocation.MyCommand.Path
$repo = $here
while ($repo -and -not (Test-Path (Join-Path $repo 'go.mod'))) {
    $parent = Split-Path -Parent $repo
    if ($parent -eq $repo) { break }
    $repo = $parent
}
if (-not $repo) { throw "go.mod not found above $here" }
$drive = Join-Path $here 'evidence/drive.ps1'
if (-not (Test-Path $drive)) { $drive = Join-Path $here 'drive.ps1' }
$evidence = Join-Path $repo '.dsh-tmp/single-pane-flicker/evidence'
New-Item -ItemType Directory -Force $evidence | Out-Null
$log = Join-Path $evidence 'trace.log'

function Drive { pwsh -NoProfile -File $drive @args | Out-Null }

# PaneCount reads the probe log and counts the video images in the newest frame.
function PaneCount {
    if (-not (Test-Path $log)) { return 0 }
    $lines = Get-Content $log -Tail 400
    $n = 0
    for ($i = $lines.Count - 1; $i -ge 0; $i--) {
        if ($lines[$i] -match '^(\S+) CLEAR') { break }
        if ($lines[$i] -match 'PAINTIMG .* size=([\d.]+),') {
            if ([double]$matches[1] -gt 200) { $n++ }
        }
    }
    return $n
}

$openVideo = @{ x = 381; y = 152 }
$desktopRow = @{ x = 796; y = 810 }
$openButton = @{ x = 1790; y = 1089 }
$fileRow = @{ x = 727; y = 665 } # mov_bbb.mp4

Drive -Action launch
for ($want = 1; $want -le $Files; $want++) {
    $attempt = 0
    while ((PaneCount) -lt $want) {
        $attempt++
        if ($attempt -gt 5) { throw "could not open file #$want (panes=$(PaneCount))" }
        Drive -Action click -X $openVideo.x -Y $openVideo.y
        Start-Sleep -Milliseconds 700
        Drive -Action click -X $desktopRow.x -Y $desktopRow.y
        Start-Sleep -Milliseconds 500
        Drive -Action click -X $fileRow.x -Y $fileRow.y
        Start-Sleep -Milliseconds 300
        Drive -Action click -X $openButton.x -Y $openButton.y
        Start-Sleep -Milliseconds 1200
        Drive -Action esc
        Start-Sleep -Milliseconds 300
    }
}
Start-Sleep -Seconds 1

$csv = Join-Path $evidence "scan-$Name.csv"
Drive -Action scan -Seconds $Seconds -Hz 22 -ReplayEvery 11.5 -CropTop 152 -CropBottom 84 -Out $csv

Drive -Action close
Start-Sleep -Milliseconds 600

if (-not (Test-Path $log)) { throw "probe log missing: $log" }
Copy-Item $log (Join-Path $evidence "trace-$Name.log") -Force
"phase $Name : panes=$(PaneCount) log=trace-$Name.log"
