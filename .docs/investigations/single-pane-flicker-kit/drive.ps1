#requires -Version 7
<#
.SYNOPSIS
    Drive build/mvplayer.exe on the real machine: launch, click, screenshot and
    scan the window for dark frames.

.DESCRIPTION
    Every action starts from a clean process. Window geometry, the isolated
    APPDATA and the probe log (%MVPLAYER_TRACE%) live under -WorkDir, which
    defaults to <repo>/.dsh-tmp/single-pane-flicker/evidence; -Action launch
    writes state.json there and points MVPLAYER_TRACE at <WorkDir>/trace.log.

    All coordinates are PHYSICAL screen pixels: the script declares itself
    per-monitor-DPI-aware first, otherwise 150% scaling would virtualise both
    GetWindowRect and the click position.

    The window is raised with SetWindowPos(HWND_TOPMOST) before every capture:
    SetForegroundWindow alone is denied by the Windows foreground lock when the
    calling process does not own the focus, and a covered window captures the
    covering content instead of the app.
#>
[CmdletBinding()]
param(
    [ValidateSet('launch', 'info', 'top', 'untop', 'shot', 'click', 'space', 'esc', 'scan', 'close')]
    [string]$Action = 'info',
    [string]$Out = '',
    [int]$X = 0,
    [int]$Y = 0,
    [int]$Seconds = 20,
    [int]$Hz = 10,
    [int]$CropTop = 0,
    [int]$CropBottom = 0,
    # Where state.json / appdata live. Defaults to <repo>/.dsh-tmp/single-pane-flicker/evidence
    # so the committed copy never writes into .docs.
    [string]$WorkDir = '',
    # scan: press Space (global play/pause) at t=0 and every N seconds, so a
    # 10 s clip keeps replaying inside one scan.
    [double]$ReplayEvery = 0,
    # scan: directory for PNG copies of frames that drop ≥40% in mean luma.
    [string]$SpikeDir = '',
    # scan: capture path - bitblt (desktop composition) or printwindow (app surface).
    [ValidateSet('bitblt', 'printwindow')]
    [string]$Capture = 'bitblt'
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
if (-not $WorkDir) { $WorkDir = Join-Path $repo '.dsh-tmp/single-pane-flicker/evidence' }
New-Item -ItemType Directory -Force $WorkDir | Out-Null
$stateFile = Join-Path $WorkDir 'state.json'
$exe = Join-Path $repo 'build/mvplayer.exe'
$appdata = Join-Path $WorkDir 'appdata'

Add-Type -AssemblyName System.Drawing
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;

public static class Win {
    [DllImport("user32.dll")] public static extern bool SetProcessDpiAwarenessContext(IntPtr v);
    [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
    [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
    [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out RECT r);
    [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
    [DllImport("user32.dll")] public static extern void mouse_event(uint f, uint dx, uint dy, uint d, IntPtr e);
    [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int cmd);
    [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr h, uint msg, IntPtr w, IntPtr l);
    [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr h, IntPtr after, int x, int y, int cx, int cy, uint flags);
    [DllImport("user32.dll")] public static extern void keybd_event(byte vk, byte scan, uint flags, IntPtr extra);

    [DllImport("user32.dll")] static extern IntPtr GetDC(IntPtr h);
    [DllImport("user32.dll")] static extern int ReleaseDC(IntPtr h, IntPtr dc);
    [DllImport("gdi32.dll")] static extern IntPtr CreateCompatibleDC(IntPtr dc);
    [DllImport("gdi32.dll")] static extern IntPtr CreateCompatibleBitmap(IntPtr dc, int w, int h);
    [DllImport("gdi32.dll")] static extern IntPtr SelectObject(IntPtr dc, IntPtr obj);
    [DllImport("gdi32.dll")] static extern bool DeleteObject(IntPtr obj);
    [DllImport("gdi32.dll")] static extern bool DeleteDC(IntPtr dc);
    [DllImport("gdi32.dll")] static extern bool BitBlt(IntPtr dst, int x, int y, int w, int h, IntPtr src, int sx, int sy, uint rop);
    [DllImport("gdi32.dll")] static extern int GetDIBits(IntPtr dc, IntPtr bmp, uint start, uint lines, byte[] bits, ref BITMAPINFO bi, uint usage);
    [DllImport("user32.dll")] static extern bool PrintWindow(IntPtr hwnd, IntPtr hdc, uint flags);

    [StructLayout(LayoutKind.Sequential)] public struct RECT { public int Left, Top, Right, Bottom; }
    [StructLayout(LayoutKind.Sequential)] public struct BITMAPINFOHEADER {
        public uint biSize; public int biWidth, biHeight; public ushort biPlanes, biBitCount;
        public uint biCompression, biSizeImage; public int biXPelsPerMeter, biYPelsPerMeter;
        public uint biClrUsed, biClrImportant;
    }
    [StructLayout(LayoutKind.Sequential)] public struct BITMAPINFO {
        public BITMAPINFOHEADER bmiHeader; public uint bmiColors0, bmiColors1, bmiColors2;
    }

    public const uint LEFTDOWN = 0x02, LEFTUP = 0x04;
    public const uint SWP_NOSIZE = 0x0001, SWP_NOMOVE = 0x0002, SWP_SHOWWINDOW = 0x0040;

    public static void Mouse(uint down) { mouse_event(down, 0, 0, 0, IntPtr.Zero); }

    // Space toggles global play/pause (and replays a clip held at EOF).
    public static void Space() {
        keybd_event(0x20, 0, 0, IntPtr.Zero);
        keybd_event(0x20, 0, 2, IntPtr.Zero);
    }

    // Escape closes the app's overlay panel.
    public static void Esc() {
        keybd_event(0x1B, 0, 0, IntPtr.Zero);
        keybd_event(0x1B, 0, 2, IntPtr.Zero);
    }

    public static void Top(IntPtr h) {
        SetWindowPos(h, (IntPtr)(-1), 0, 0, 0, 0, SWP_NOSIZE | SWP_NOMOVE | SWP_SHOWWINDOW);
        SetForegroundWindow(h);
    }

    public static void Untop(IntPtr h) {
        SetWindowPos(h, (IntPtr)(-2), 0, 0, 0, 0, SWP_NOSIZE | SWP_NOMOVE);
    }

    public static bool IsForeground(IntPtr h) { return GetForegroundWindow() == h; }

    // CaptureStats returns {mean luma, dark-pixel fraction} for the screen rect.
    // The pixels are kept so SaveLast can write exactly the analysed frame.
    static byte[] lastBits; static int lastW, lastH;

    // PrintStats is the same measurement taken through PrintWindow: the app
    // renders its own surface into our DC, so it does not depend on how the
    // desktop happened to be composed at that instant.
    public static double[] PrintStats(IntPtr hwnd, int w, int h) {
        IntPtr screen = GetDC(IntPtr.Zero);
        IntPtr mem = CreateCompatibleDC(screen);
        IntPtr bmp = CreateCompatibleBitmap(screen, w, h);
        IntPtr old = SelectObject(mem, bmp);
        lastBits = null; lastW = w; lastH = h;
        try {
            if (!PrintWindow(hwnd, mem, 2)) return new double[2];
            var bi = new BITMAPINFO();
            bi.bmiHeader.biSize = (uint)Marshal.SizeOf(typeof(BITMAPINFOHEADER));
            bi.bmiHeader.biWidth = w;
            bi.bmiHeader.biHeight = -h;
            bi.bmiHeader.biPlanes = 1;
            bi.bmiHeader.biBitCount = 32;
            bi.bmiHeader.biCompression = 0;
            byte[] bits = new byte[w * h * 4];
            if (GetDIBits(mem, bmp, 0, (uint)h, bits, ref bi, 0) == 0) return new double[2];
            return Stats(bits);
        } finally {
            SelectObject(mem, old);
            DeleteObject(bmp);
            DeleteDC(mem);
            ReleaseDC(IntPtr.Zero, screen);
        }
    }

    static double[] Stats(byte[] bits) {
        double sum = 0; long n = 0, dark = 0;
        for (int i = 0; i < bits.Length; i += 4) {
            int luma = (bits[i + 1] * 587 + bits[i + 2] * 114 + bits[i] * 299) / 1000;
            sum += luma; n++;
            if (luma < 24) dark++;
        }
        var res = new double[2];
        res[0] = sum / n;
        res[1] = (double)dark / n;
        lastBits = bits;
        return res;
    }

    public static double[] CaptureStats(int x, int y, int w, int h) {
        IntPtr screen = GetDC(IntPtr.Zero);
        IntPtr mem = CreateCompatibleDC(screen);
        IntPtr bmp = CreateCompatibleBitmap(screen, w, h);
        IntPtr old = SelectObject(mem, bmp);
        double[] res = new double[2];
        lastBits = null; lastW = w; lastH = h;
        try {
            if (!BitBlt(mem, 0, 0, w, h, screen, x, y, 0x00CC0020)) return res;
            var bi = new BITMAPINFO();
            bi.bmiHeader.biSize = (uint)Marshal.SizeOf(typeof(BITMAPINFOHEADER));
            bi.bmiHeader.biWidth = w;
            bi.bmiHeader.biHeight = -h; // top-down
            bi.bmiHeader.biPlanes = 1;
            bi.bmiHeader.biBitCount = 32;
            bi.bmiHeader.biCompression = 0; // BI_RGB
            byte[] bits = new byte[w * h * 4];
            if (GetDIBits(mem, bmp, 0, (uint)h, bits, ref bi, 0) == 0) return res;
            double sum = 0; long n = 0, dark = 0;
            for (int i = 0; i < bits.Length; i += 4) {
                int luma = (bits[i + 1] * 587 + bits[i + 2] * 114 + bits[i] * 299) / 1000;
                sum += luma; n++;
                if (luma < 24) dark++;
            }
            res[0] = sum / n;
            res[1] = (double)dark / n;
            lastBits = bits;
            return res;
        } finally {
            SelectObject(mem, old);
            DeleteObject(bmp);
            DeleteDC(mem);
            ReleaseDC(IntPtr.Zero, screen);
        }
    }

    // SaveLast writes the frame analysed by the last CaptureStats as a 32-bit
    // BMP (bottom-up, the format every BMP reader accepts).
    public static bool SaveLast(string path) {
        if (lastBits == null) return false;
        int w = lastW, h = lastH;
        int imageSize = w * h * 4;
        using (var fs = new System.IO.FileStream(path, System.IO.FileMode.Create)) {
            using (var bw = new System.IO.BinaryWriter(fs)) {
                bw.Write((ushort)0x4D42); bw.Write(54 + imageSize);
                bw.Write((ushort)0); bw.Write((ushort)0); bw.Write(54);
                bw.Write(40); bw.Write(w); bw.Write(h);
                bw.Write((ushort)1); bw.Write((ushort)32);
                bw.Write(0); bw.Write(imageSize);
                bw.Write(2835); bw.Write(2835); bw.Write(0); bw.Write(0);
                for (int row = h - 1; row >= 0; row--) {
                    bw.Write(lastBits, row * w * 4, w * 4);
                }
            }
        }
        return true;
    }
}
'@
[Win]::SetProcessDpiAwarenessContext([IntPtr]-4) | Out-Null

function Get-State {
    if (-not (Test-Path $stateFile)) { throw "no state at $stateFile (run -Action launch first)" }
    Get-Content $stateFile -Raw | ConvertFrom-Json
}

switch ($Action) {
    'launch' {
        New-Item -ItemType Directory -Force $appdata | Out-Null
        $env:APPDATA = $appdata
        $env:LOCALAPPDATA = $appdata
        $trace = Join-Path $WorkDir 'trace.log'
        if (Test-Path $trace) { Remove-Item $trace -Force }
        $env:MVPLAYER_TRACE = $trace
        $p = Start-Process -FilePath $exe -PassThru
        $deadline = (Get-Date).AddSeconds(20)
        while ((Get-Date) -lt $deadline) {
            Start-Sleep -Milliseconds 200
            $p.Refresh()
            if ($p.MainWindowHandle -ne 0) { break }
        }
        if ($p.MainWindowHandle -eq 0) { throw "window never appeared" }
        Start-Sleep -Milliseconds 900
        [Win]::ShowWindow($p.MainWindowHandle, 5) | Out-Null
        [Win]::Top($p.MainWindowHandle)
        Start-Sleep -Milliseconds 400
        $r = New-Object Win+RECT
        [Win]::GetWindowRect($p.MainWindowHandle, [ref]$r) | Out-Null
        @{
            pid     = $p.Id
            hwnd    = [int64]$p.MainWindowHandle
            left    = $r.Left
            top     = $r.Top
            right   = $r.Right
            bottom  = $r.Bottom
            exe     = $exe
            appdata = $appdata
        } | ConvertTo-Json | Set-Content $stateFile
        "launched pid=$($p.Id) hwnd=$($p.MainWindowHandle) rect=($($r.Left),$($r.Top))-($($r.Right),$($r.Bottom)) size=$($r.Right-$r.Left)x$($r.Bottom-$r.Top) fg=$([Win]::IsForeground($p.MainWindowHandle))"
    }
    'info' {
        $s = Get-State
        "pid=$($s.pid) rect=($($s.left),$($s.top))-($($s.right),$($s.bottom)) size=$($s.right-$s.left)x$($s.bottom-$s.top) fg=$([Win]::IsForeground([IntPtr]$s.hwnd))"
        Get-Process -Id $s.pid -ErrorAction SilentlyContinue | Select-Object Id, MainWindowTitle, Responding | Format-List
    }
    'top' {
        $s = Get-State
        [Win]::Top([IntPtr]$s.hwnd)
        Start-Sleep -Milliseconds 400
        "topmost fg=$([Win]::IsForeground([IntPtr]$s.hwnd))"
    }
    'untop' {
        $s = Get-State
        [Win]::Untop([IntPtr]$s.hwnd)
        'dropped topmost'
    }
    'shot' {
        $s = Get-State
        if (-not $Out) { throw "-Out is required" }
        [Win]::Top([IntPtr]$s.hwnd)
        Start-Sleep -Milliseconds 400
        $w = $s.right - $s.left
        $h = $s.bottom - $s.top - $CropTop - $CropBottom
        $bmp = New-Object System.Drawing.Bitmap($w, $h, [System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
        $g = [System.Drawing.Graphics]::FromImage($bmp)
        $g.CopyFromScreen($s.left, $s.top + $CropTop, 0, 0, (New-Object System.Drawing.Size($w, $h)))
        $g.Dispose()
        $bmp.Save($Out, [System.Drawing.Imaging.ImageFormat]::Png)
        $bmp.Dispose()
        "saved $Out ($w x $h)"
    }
    'click' {
        $s = Get-State
        [Win]::Top([IntPtr]$s.hwnd)
        Start-Sleep -Milliseconds 250
        [Win]::SetCursorPos($X, $Y) | Out-Null
        Start-Sleep -Milliseconds 80
        [Win]::Mouse([Win]::LEFTDOWN)
        Start-Sleep -Milliseconds 70
        [Win]::Mouse([Win]::LEFTUP)
        Start-Sleep -Milliseconds 350
        "clicked $X,$Y"
    }
    'space' {
        $s = Get-State
        [Win]::Top([IntPtr]$s.hwnd)
        Start-Sleep -Milliseconds 250
        [Win]::Space()
        Start-Sleep -Milliseconds 250
        "space sent fg=$([Win]::IsForeground([IntPtr]$s.hwnd))"
    }
    'esc' {
        $s = Get-State
        [Win]::Top([IntPtr]$s.hwnd)
        Start-Sleep -Milliseconds 200
        [Win]::Esc()
        Start-Sleep -Milliseconds 250
        "esc sent"
    }
    'scan' {
        $s = Get-State
        [Win]::Top([IntPtr]$s.hwnd)
        Start-Sleep -Milliseconds 400
        $left = $s.left
        $top = $s.top + $CropTop
        $w = $s.right - $s.left
        $h = $s.bottom - $s.top - $CropTop - $CropBottom
        $interval = 1000 / $Hz
        $rows = New-Object System.Collections.Generic.List[string]
        $rows.Add('t_ms,mean,dark_frac,wall')
        $sw = [System.Diagnostics.Stopwatch]::StartNew()
        $next = 0.0
        $i = 0
        $nextReplay = 0.0
        $prevMean = 0.0
        while ($sw.Elapsed.TotalSeconds -lt $Seconds) {
            $now = $sw.Elapsed.TotalMilliseconds
            if ($ReplayEvery -gt 0 -and $sw.Elapsed.TotalSeconds -ge $nextReplay) {
                [Win]::Space()
                $nextReplay += $ReplayEvery
                Start-Sleep -Milliseconds 120
                continue
            }
            if ($now -lt $next) { Start-Sleep -Milliseconds ([math]::Max(1, [int]($next - $now))); continue }
            $next += $interval
            if ($Capture -eq 'printwindow') { $st = [Win]::PrintStats([IntPtr]$s.hwnd, $w, $h) } else { $st = [Win]::CaptureStats($left, $top, $w, $h) }
            $rows.Add(('{0},{1:F2},{2:F4},{3}' -f [int]$now, $st[0], $st[1], (Get-Date -Format 'HH:mm:ss.fff')))
            if ($SpikeDir -and $prevMean -gt 0 -and $st[0] -lt $prevMean * 0.6) {
                New-Item -ItemType Directory -Force $SpikeDir | Out-Null
                $name = Join-Path $SpikeDir ('spike-{0}.png' -f [int]$now)
                $bmpPath = [System.IO.Path]::ChangeExtension($name, '.bmp')
                if ([Win]::SaveLast($bmpPath)) {
                    $img = [System.Drawing.Image]::FromFile($bmpPath)
                    $img.Save($name, [System.Drawing.Imaging.ImageFormat]::Png)
                    $img.Dispose()
                    Remove-Item $bmpPath -Force
                }
                Write-Host "spike at ${now}ms mean=$([math]::Round($st[0],1)) prev=$([math]::Round($prevMean,1)) -> $name"
            }
            $prevMean = $st[0]
            $i++
        }
        $rows -join "`n" | Set-Content $Out
        "scanned $i frames in $([int]$sw.Elapsed.TotalSeconds)s -> $Out"
    }
    'close' {
        $s = Get-State
        [Win]::PostMessage([IntPtr]$s.hwnd, 0x0010, [IntPtr]::Zero, [IntPtr]::Zero) | Out-Null
        Start-Sleep -Milliseconds 800
        $p = Get-Process -Id $s.pid -ErrorAction SilentlyContinue
        if ($p) { "still running pid=$($p.Id)" } else { "closed pid=$($s.pid)" }
    }
}

