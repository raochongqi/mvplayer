#requires -Version 7
<#
.SYNOPSIS
    Rebuild the Fyne 2.8.2 probe used to measure the single-pane flicker.

.DESCRIPTION
    Copies the module cache copy of fyne.io/fyne/v2@v2.8.2 to third_party/fyne and
    patches the GL painter + glfw canvas so every painted frame logs to
    $env:MVPLAYER_TRACE (absolute path):

        CLEAR                     start of a repaint
        PAINTIMG / SKIPIMG        a canvas.Image reached (or was skipped by) the painter
        DRAW                      the image quad was drawn (size/inner/alpha/insets/tex)
        PIX mean=… alpha0=a/n     statistics of the RGBA buffer uploaded as a texture
        IMGTEX ok/nil             texture creation for a canvas.Image
        FREETEX                   texture release
        FB min=…                  darkest of four 64x64 read-backs of the back buffer,
                                  taken right before SwapBuffers (about to be shown)
        FRONT min=…               same for the front buffer, right after SwapBuffers
                                  (what the desktop is showing)

    The four sample points sit at 30%/70% x and 25%/60% y of the canvas: in every
    layout (1, 2, 3 or 4 panes) they land inside video pixels rather than on a
    pane HUD or a gap, so a single blanked pane shows up as a low minimum.

    third_party/fyne is gitignored: it must never be committed. After measuring,
    revert go.mod and delete the copy before committing:

        git checkout -- go.mod
        Remove-Item -Recurse -Force third_party/fyne

.PARAMETER Repo
    Repository (worktree) root. Defaults to the nearest directory above this
    script that contains go.mod.
#>
[CmdletBinding()]
param(
    [string]$Repo = ''
)

function Find-Repo([string]$Start) {
    $dir = $Start
    while ($dir -and -not (Test-Path (Join-Path $dir 'go.mod'))) {
        $parent = Split-Path -Parent $dir
        if ($parent -eq $dir) { break }
        $dir = $parent
    }
    if (-not $dir) { throw "go.mod not found above $Start" }
    return $dir
}

if (-not $Repo) { $Repo = Find-Repo $PSScriptRoot }

$ErrorActionPreference = 'Stop'
$dst = Join-Path $Repo 'third_party/fyne'
$cache = Join-Path $env:USERPROFILE 'go\pkg\mod\fyne.io\fyne\v2@v2.8.2'

if (-not (Test-Path $cache)) { throw "fyne module copy not found: $cache" }
if (Test-Path $dst) { Remove-Item -Recurse -Force $dst }
Copy-Item -Recurse -Force $cache $dst
Get-ChildItem $dst -Recurse -File | ForEach-Object { $_.IsReadOnly = $false }

$script:utf8 = New-Object System.Text.UTF8Encoding($false)

# Replace-Regex reads a file, applies a regex, and fails loudly when the pattern
# (or the intended replacement) is not there — a silent no-op patch would make
# every measurement meaningless.
function Replace-Regex([string]$Rel, [string]$Pattern, [string]$Replacement) {
    $path = Join-Path $dst $Rel
    $src = [System.IO.File]::ReadAllText($path)
    $out = [regex]::Replace($src, $Pattern, $Replacement)
    if ($out -eq $src) { throw "pattern not found in ${Rel}: $Pattern" }
    [System.IO.File]::WriteAllText($path, $out, $script:utf8)
}

function Add-Line([string]$Rel, [string]$Anchor, [string]$Line) {
    $path = Join-Path $dst $Rel
    $src = [System.IO.File]::ReadAllText($path)
    if ($src.Contains($Line.Trim())) { return }
    if (-not $src.Contains($Anchor)) { throw "anchor not found in ${Rel}: $Anchor" }
    [System.IO.File]::WriteAllText($path, $src.Replace($Anchor, $Anchor + $Line), $script:utf8)
}

# Add-GlImport inserts the internal gl import right after an existing import of
# the same block, independent of whether the file indents with tabs or spaces.
function Add-GlImport([string]$Rel, [string]$AnchorImport) {
    $pat = '(?m)^(\s*)"' + [regex]::Escape($AnchorImport) + '"$'
    $rep = '${1}"' + $AnchorImport + '"' + "`n" + '${1}"fyne.io/fyne/v2/internal/painter/gl"'
    Replace-Regex $Rel $pat $rep
}

# ---------------------------------------------------------------- trace plumbing
$traceGo = @'
package gl

import (
	"log"
	"os"
	"sync"

	"github.com/go-gl/gl/v2.1/gl"
)

// tracef appends one diagnostic line when MVPLAYER_TRACE names a file. Local
// probe only; not part of upstream Fyne.
var (
	traceOnce sync.Once
	traceLog  *log.Logger
)

func tracef(format string, args ...any) {
	if os.Getenv("MVPLAYER_TRACE") == "" {
		return
	}
	traceOnce.Do(func() {
		f, err := os.OpenFile(os.Getenv("MVPLAYER_TRACE"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return
		}
		traceLog = log.New(f, "", log.Lmicroseconds)
	})
	if traceLog != nil {
		traceLog.Printf(format, args...)
	}
}

// TraceLine lets other packages (the glfw canvas) write to the same file.
func TraceLine(format string, args ...any) { tracef(format, args...) }

func meanOf(px []uint8) float64 {
	var sum int64
	for i := 0; i < len(px); i += 4 {
		sum += int64(px[i]) + int64(px[i+1]) + int64(px[i+2])
	}
	return float64(sum) / float64(len(px)/4*3)
}

// TraceSample reads one block back from the back buffer.
func (p *painter) TraceSample(x, y, w, h int) float64 {
	if os.Getenv("MVPLAYER_TRACE") == "" {
		return -1
	}
	px := make([]uint8, w*h*4)
	p.ctx.ReadPixels(x, y, w, h, colorFormatRGBA, unsignedByte, px)
	return meanOf(px)
}

// TraceSampleFront reads the same block from the front buffer, i.e. from the
// frame that was just swapped in.
func (p *painter) TraceSampleFront(x, y, w, h int) float64 {
	if os.Getenv("MVPLAYER_TRACE") == "" {
		return -1
	}
	gl.ReadBuffer(gl.FRONT)
	defer gl.ReadBuffer(gl.BACK)
	px := make([]uint8, w*h*4)
	p.ctx.ReadPixels(x, y, w, h, colorFormatRGBA, unsignedByte, px)
	return meanOf(px)
}
'@
[System.IO.File]::WriteAllText((Join-Path $dst 'internal/painter/gl/trace_diag.go'), $traceGo, $script:utf8)

# painter.go: frame marker + image paint marker
Replace-Regex 'internal/painter/gl/painter.go' `
    '(?m)^func \(p \*painter\) Clear\(\) \{\n' `
    "func (p *painter) Clear() {`n`ttracef(`"CLEAR`")`n"

Replace-Regex 'internal/painter/gl/painter.go' `
    '(?m)^func \(p \*painter\) Paint\(obj fyne\.CanvasObject, pos fyne\.Position, frame fyne\.Size, clip \*internal\.ClipItem\) \{\n\tif !obj\.Visible\(\) \{\n\t\treturn\n\t\}' `
    @'
func (p *painter) Paint(obj fyne.CanvasObject, pos fyne.Position, frame fyne.Size, clip *internal.ClipItem) {
	_, isImg := obj.(*canvas.Image)
	if isImg {
		tracef("PAINTIMG vis=%v pos=%.1f,%.1f size=%.1f,%.1f", obj.Visible(), pos.X, pos.Y, obj.Size().Width, obj.Size().Height)
	}
	if !obj.Visible() {
		if isImg {
			tracef("SKIPIMG invisible")
		}
		return
	}
'@.TrimEnd()

# texture.go: free/create/upload markers
Replace-Regex 'internal/painter/gl/texture.go' `
    '(?m)^func \(p \*painter\) freeTexture\(obj fyne\.CanvasObject\) \{\n\ttexture, ok := cache\.GetTexture\(obj\)\n\tif !ok \{\n\t\treturn\n\t\}\n\n\tif cache\.IsValid\(texture\) \{' `
    @'
func (p *painter) freeTexture(obj fyne.CanvasObject) {
	texture, ok := cache.GetTexture(obj)
	if !ok {
		if _, isImg := obj.(*canvas.Image); isImg {
			tracef("FREETEX noentry")
		}
		return
	}

	if _, isImg := obj.(*canvas.Image); isImg {
		tracef("FREETEX tex=%v valid=%v", texture, cache.IsValid(texture))
	}
	if cache.IsValid(texture) {
'@.TrimEnd()

Replace-Regex 'internal/painter/gl/texture.go' `
    '(?m)^\tif !cache\.IsValid\(texture\) \{\n\t\treturn noTexture, errors\.New\("no texture available"\)\n\t\}' `
    @'
	if !cache.IsValid(texture) {
		if _, isImg := object.(*canvas.Image); isImg {
			tracef("GETTEX fail invalid=%v", texture)
		}
		return noTexture, errors.New("no texture available")
	}
'@.TrimEnd()

Replace-Regex 'internal/painter/gl/texture.go' `
    '(?m)^\t\ttexture := p\.newTexture\(textureFilter\)\n\t\tp\.ctx\.TexImage2D\(' `
    @'
		if i.Rect.Dx() > 512 {
			var sum, alpha0 int64
			for q := 0; q < len(i.Pix); q += 4 {
				sum += int64(i.Pix[q]) + int64(i.Pix[q+1]) + int64(i.Pix[q+2])
				if i.Pix[q+3] == 0 {
					alpha0++
				}
			}
			cnt := int64(len(i.Pix) / 4)
			tracef("PIX mean=%.2f alpha0=%d/%d", float64(sum)/float64(cnt*3), alpha0, cnt)
		}

		texture := p.newTexture(textureFilter)
		p.ctx.TexImage2D(
'@.TrimEnd()

Replace-Regex 'internal/painter/gl/texture.go' `
    '(?m)^\ttex := paint\.PaintImage\(img, p\.canvas, int\(width\), int\(height\)\)\n\tif tex == nil \{\n\t\treturn noTexture\n\t\}\n\n\treturn p\.imgToTexture\(tex, img\.ScaleMode\)\n\}' `
    @'
	tex := paint.PaintImage(img, p.canvas, int(width), int(height))
	if tex == nil {
		tracef("IMGTEX nil texW=%v texH=%v size=%v", width, height, img.Size())
		return noTexture
	}

	out := p.imgToTexture(tex, img.ScaleMode)
	pixLen := -1
	if rgba, ok := tex.(*image.RGBA); ok {
		pixLen = len(rgba.Pix)
	}
	b := tex.Bounds()
	tracef("IMGTEX ok texW=%v texH=%v size=%v bounds=%dx%d pixLen=%d gltex=%d", width, height, img.Size(), b.Dx(), b.Dy(), pixLen, out)
	return out
}
'@.TrimEnd()

# draw.go: the actual quad draw
Replace-Regex 'internal/painter/gl/draw.go' `
    '(?m)^\tp\.SetUniform1f\(p\.program, "alpha", alpha\)\n' `
    @'
	p.SetUniform1f(p.program, "alpha", alpha)

	if _, isImg := o.(*canvas.Image); isImg {
		tracef("DRAW size=%.1fx%.1f inner=%.1fx%.1f alpha=%.2f insets=%.3f,%.3f,%.3f,%.3f tex=%d", size.Width, size.Height, inner.Width, inner.Height, alpha, insets[0], insets[1], insets[2], insets[3], texture)
	}
'@.TrimEnd()

# ------------------------------------------------ per-frame buffer read-backs
$samples = @'
	min := 1000.0
	for _, pt := range []fyne.Position{
		fyne.NewPos(SIZE.Width*0.30, SIZE.Height*0.25),
		fyne.NewPos(SIZE.Width*0.70, SIZE.Height*0.25),
		fyne.NewPos(SIZE.Width*0.30, SIZE.Height*0.60),
		fyne.NewPos(SIZE.Width*0.70, SIZE.Height*0.60),
	} {
		sx, sy := CANVAS.PixelCoordinateForPosition(pt)
		if m := PROBE(sx, sy, 64, 64); m >= 0 && m < min {
			min = m
		}
	}
	if min < 1000 {
		gl.TraceLine("LABEL min=%.2f", min)
	}
'@

Replace-Regex 'internal/driver/glfw/canvas.go' `
    '(?m)^\tc\.WalkTrees\(paint, afterPaint\)\n\}' `
    ("	c.WalkTrees(paint, afterPaint)`n`n" +
     "	if sp, ok := c.Painter().(interface{ TraceSample(int, int, int, int) float64 }); ok {`n" +
     ($samples.TrimEnd() -replace 'SIZE', 'size' -replace 'CANVAS', 'c' -replace 'PROBE', 'sp.TraceSample' -replace 'LABEL', 'FB') +
     "`n	}`n}")
Add-GlImport 'internal/driver/glfw/canvas.go' 'fyne.io/fyne/v2/internal/driver/common'

Replace-Regex 'internal/driver/glfw/loop.go' `
    '(?s)\tif view != nil && visible \{\n\t\tw\.frame\.requestFrame\(\)\n\t\tview\.SwapBuffers\(\)\n\t\}' `
    ("	if view != nil && visible {`n		w.frame.requestFrame()`n		view.SwapBuffers()`n" +
     "		if sp, ok := canvas.Painter().(interface{ TraceSampleFront(int, int, int, int) float64 }); ok {`n" +
     ($samples.TrimEnd() -replace 'SIZE', 'canvas.Size()' -replace 'CANVAS', 'canvas' -replace 'PROBE', 'sp.TraceSampleFront' -replace 'LABEL', 'FRONT') +
     "`n		}`n	}")
Add-GlImport 'internal/driver/glfw/loop.go' 'fyne.io/fyne/v2/internal/painter'

# go.mod replace so the build picks the patched copy up
$goMod = Join-Path $Repo 'go.mod'
$m = [System.IO.File]::ReadAllText($goMod)
if (-not $m.Contains('replace fyne.io/fyne/v2')) {
    $m = $m.TrimEnd() + "`n`nreplace fyne.io/fyne/v2 => ./third_party/fyne`n"
    [System.IO.File]::WriteAllText($goMod, $m, $script:utf8)
}

Write-Host "probe ready: $dst (go.mod replace added)"
