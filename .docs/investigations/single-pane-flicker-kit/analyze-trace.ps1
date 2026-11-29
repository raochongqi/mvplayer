#requires -Version 7
<#
.SYNOPSIS
    Summarise a probe trace (see probe-fyne.ps1) into the numbers the task
    document quotes.

.DESCRIPTION
    Reads trace-<phase>.log and prints, for the frames that carry video:

      frames              painted frames after the first video image appeared
      last-frame-panes    video images in the last frame (= open panes)
      uploads             video texture uploads (PIX lines)
      all-transparent     uploads where every pixel had alpha 0
      partial             uploads with some (not all) pixels transparent
      blank-frames        frames whose FB minimum was as dark as the pane
                          background while a video was playing
      anomaly-blank       alpha-anomalous uploads whose own frame was blank
                          (the causal pair: transparent texture -> blank picture)
      front-reads-zero    frames where the FRONT read-back returned 0; the front
                          buffer is not reliably readable on this driver, which is
                          why the document quotes FB (the back buffer that is
                          about to be swapped in) instead

    "Video image" = canvas.Image at least 200 logical pixels wide. The pane
    background is #1E2023 (luma 31.7), so an FB minimum below 60 means at least one
    sampled pane showed its background instead of the picture.
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$Trace
)

$ErrorActionPreference = 'Stop'

$frames = New-Object System.Collections.Generic.List[object]
$cur = $null
foreach ($line in Get-Content $Trace) {
    if ($line -match '^(\S+) CLEAR') {
        if ($null -ne $cur) { $frames.Add($cur) }
        $cur = [pscustomobject]@{ videos = 0; front = $null; fb = $null; a0 = $null; n = $null }
        continue
    }
    if ($null -eq $cur) { continue }
    if ($line -match 'PAINTIMG .* size=([\d.]+),([\d.]+)') {
        if ([double]$matches[1] -gt 200) { $cur.videos++ }
    }
    elseif ($line -match '\bFB min=([\d.]+)') { $cur.fb = [double]$matches[1] }
    elseif ($line -match '\bFRONT min=([\d.]+)') { $cur.front = [double]$matches[1] }
    elseif ($line -match 'PIX mean=[\d.]+ alpha0=(\d+)/(\d+)') {
        if ([int64]$matches[2] -gt 100000) { $cur.a0 = [int64]$matches[1]; $cur.n = [int64]$matches[2] }
    }
}
if ($null -ne $cur) { $frames.Add($cur) }

$first = $frames.FindIndex({ param($f) $f.videos -gt 0 })
if ($first -lt 0) { throw "no video image in $Trace" }
$play = $frames.GetRange($first, $frames.Count - $first)

$uploads = @($play | Where-Object { $null -ne $_.n })
$allT = @($uploads | Where-Object { $_.a0 -eq $_.n })
$part = @($uploads | Where-Object { $_.a0 -gt 0 -and $_.a0 -lt $_.n })
$anom = @($uploads | Where-Object { $_.a0 -gt 0 })
$blank = @($play | Where-Object { $null -ne $_.fb -and $_.fb -lt 60 })
$anomBlank = @($anom | Where-Object { $null -ne $_.fb -and $_.fb -lt 60 })
$frontZero = @($play | Where-Object { $null -ne $_.front -and $_.front -eq 0 })

$paneHist = @{}
foreach ($f in $play) { $paneHist[$f.videos] = 1 + ($paneHist[$f.videos] | ForEach-Object { $_ }) }

# Steady window: from one second after the last pane-count change to the end.
# Opening files and layout switches leave a pane blank until its first frame
# arrives, which would otherwise be counted as a flicker.
$target = $play[$play.Count - 1].videos
$steadyFrom = 0
for ($i = 0; $i -lt $play.Count; $i++) { if ($play[$i].videos -ne $target) { $steadyFrom = $i } }
$steadyFrom += 30
$steady = $play.GetRange([math]::Min($steadyFrom, $play.Count - 1), $play.Count - [math]::Min($steadyFrom, $play.Count - 1))
$steadyAnom = @($steady | Where-Object { $null -ne $_.a0 -and $_.a0 -gt 0 })
$steadyBlank = @($steady | Where-Object { $null -ne $_.fb -and $_.fb -lt 60 })
$steadyUploads = @($steady | Where-Object { $null -ne $_.n })

"{0}" -f (Split-Path -Leaf $Trace)
"  frames={0}  last-frame-panes={1}  pane-counts-seen={2}" -f $play.Count, $play[$play.Count - 1].videos, (($paneHist.Keys | Sort-Object) -join '/')
"  uploads={0}  all-transparent={1}  partial={2}  opaque={3}" -f $uploads.Count, $allT.Count, $part.Count, ($uploads.Count - $allT.Count - $part.Count)
"  alpha-anomalies={0}  anomaly-blank={1}  blank-frames={2}" -f $anom.Count, $anomBlank.Count, $blank.Count
"  steady: frames={0}  uploads={1}  alpha-anomalies={2}  blank-frames={3}  fb-min={4}" -f `
    $steady.Count, $steadyUploads.Count, $steadyAnom.Count, $steadyBlank.Count,
    (($steady | Where-Object { $null -ne $_.fb } | Measure-Object fb -Minimum).Minimum)
"  fb-min={0}  fb-p05={1}  front-reads-zero={2}" -f `
    (($play | Where-Object { $null -ne $_.fb } | Measure-Object fb -Minimum).Minimum),
    ((@($play | Where-Object { $null -ne $_.fb } | Sort-Object fb))[[int](0.05 * $play.Count)].fb),
    $frontZero.Count
