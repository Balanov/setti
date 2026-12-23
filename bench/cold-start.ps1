# Холодный старт: setti.exe против ms-settings:display, одним харнессом, n=20 на цель.
# Запуск: powershell -NoProfile -ExecutionPolicy Bypass -File bench\cold-start.ps1
# Нужны права на закрытие «Параметров»: харнесс убивает SystemSettings перед каждым запуском.
$ErrorActionPreference = 'Stop'
$setti = Join-Path $PSScriptRoot '..\setti.exe'
$n = 20

Add-Type -TypeDefinition @'
using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Runtime.InteropServices;
using System.Threading;

public static class WB {
    delegate bool EnumProc(IntPtr h, IntPtr l);
    [DllImport("user32.dll")] static extern bool EnumWindows(EnumProc cb, IntPtr l);
    [DllImport("user32.dll")] static extern bool IsWindowVisible(IntPtr h);
    [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId(IntPtr h, out uint pid);
    [DllImport("user32.dll")] static extern bool GetWindowRect(IntPtr h, out RECT r);
    [DllImport("winmm.dll")] public static extern uint timeBeginPeriod(uint ms);
    [DllImport("winmm.dll")] public static extern uint timeEndPeriod(uint ms);
    [StructLayout(LayoutKind.Sequential)] struct RECT { public int L, T, R, B; }

    static bool Big(IntPtr h) {
        if (!IsWindowVisible(h)) return false;
        RECT r; if (!GetWindowRect(h, out r)) return false;
        return (r.R - r.L) >= 200 && (r.B - r.T) >= 200;
    }
    static bool IsSettings(uint pid) {
        try {
            string n = Process.GetProcessById((int)pid).ProcessName;
            return n.Equals("SystemSettings", StringComparison.OrdinalIgnoreCase) || n.Equals("ApplicationFrameHost", StringComparison.OrdinalIgnoreCase);
        } catch { return false; }
    }

    public static HashSet<IntPtr> Before = new HashSet<IntPtr>();
    public static uint FoundPid;

    public static void Snapshot() {
        Before.Clear();
        EnumWindows(delegate(IntPtr h, IntPtr l) { if (Big(h)) Before.Add(h); return true; }, IntPtr.Zero);
    }

    // Ждёт новое видимое окно «Параметров» (SystemSettings или ApplicationFrameHost), которого не было в снимке.
    public static IntPtr WaitSettings(int timeoutMs) {
        var sw = Stopwatch.StartNew();
        while (sw.ElapsedMilliseconds < timeoutMs) {
            IntPtr found = IntPtr.Zero;
            EnumWindows(delegate(IntPtr h, IntPtr l) {
                if (Before.Contains(h) || !Big(h)) return true;
                uint pid; GetWindowThreadProcessId(h, out pid);
                if (!IsSettings(pid)) return true;
                FoundPid = pid; found = h; return false;
            }, IntPtr.Zero);
            if (found != IntPtr.Zero) return found;
            Thread.Sleep(1);
        }
        return IntPtr.Zero;
    }

    // Ждёт видимое окно процесса с заданным PID.
    public static IntPtr WaitPID(uint want, int timeoutMs) {
        var sw = Stopwatch.StartNew();
        while (sw.ElapsedMilliseconds < timeoutMs) {
            IntPtr found = IntPtr.Zero;
            EnumWindows(delegate(IntPtr h, IntPtr l) {
                if (!Big(h)) return true;
                uint pid; GetWindowThreadProcessId(h, out pid);
                if (pid != want) return true;
                FoundPid = pid; found = h; return false;
            }, IntPtr.Zero);
            if (found != IntPtr.Zero) return found;
            Thread.Sleep(1);
        }
        return IntPtr.Zero;
    }
}
'@

function Measure-Setti {
    Get-Process setti -ErrorAction SilentlyContinue | Stop-Process -Force
    Start-Sleep -Milliseconds 300
    $sw = [System.Diagnostics.Stopwatch]::StartNew()
    $p = Start-Process -FilePath $setti -PassThru
    $h = [WB]::WaitPID([uint32]$p.Id, 15000)
    $sw.Stop()
    $ms = $sw.Elapsed.TotalMilliseconds
    $procId = $p.Id
    $ws1 = (Get-Process -Id $procId).WorkingSet64
    Start-Sleep -Milliseconds 3000
    $ws2 = (Get-Process -Id $procId).WorkingSet64
    Stop-Process -Id $procId -Force -ErrorAction SilentlyContinue
    [pscustomobject]@{ Target = 'setti'; Ms = $ms; Found = ($h -ne [IntPtr]::Zero); WS1 = $ws1; WS2 = $ws2; WinPid = [WB]::FoundPid }
}

function Measure-Settings {
    Get-Process SystemSettings -ErrorAction SilentlyContinue | Stop-Process -Force
    Start-Sleep -Milliseconds 300
    [WB]::Snapshot()
    $sw = [System.Diagnostics.Stopwatch]::StartNew()
    Start-Process -FilePath 'ms-settings:display' | Out-Null
    $h = [WB]::WaitSettings(20000)
    $sw.Stop()
    $ms = $sw.Elapsed.TotalMilliseconds
    $sp = Get-Process SystemSettings -ErrorAction SilentlyContinue | Select-Object -First 1
    $ws1 = 0; $ws2 = 0
    if ($sp) { $ws1 = $sp.WorkingSet64 }
    Start-Sleep -Milliseconds 3000
    if ($sp) { $sp.Refresh(); $ws2 = $sp.WorkingSet64 }
    [pscustomobject]@{ Target = 'ms-settings:display'; Ms = $ms; Found = ($h -ne [IntPtr]::Zero); WS1 = $ws1; WS2 = $ws2; WinPid = [WB]::FoundPid }
}

$hadSettings = [bool](Get-Process SystemSettings -ErrorAction SilentlyContinue)
"settings_open_before=$hadSettings"

[WB]::timeBeginPeriod(1) | Out-Null
try {
    for ($i = 0; $i -lt 2; $i++) { Measure-Setti | Out-Null; Measure-Settings | Out-Null }
    $rs = @(); $rt = @()
    for ($i = 0; $i -lt $n; $i++) {
        if ($i % 2 -eq 0) { $rs += (Measure-Setti); $rt += (Measure-Settings) }
        else { $rt += (Measure-Settings); $rs += (Measure-Setti) }
    }
} finally {
    [WB]::timeEndPeriod(1) | Out-Null
    Get-Process SystemSettings, setti -ErrorAction SilentlyContinue | Stop-Process -Force
}

function Stats($rows) {
    $v = @($rows | Where-Object { $_.Found } | ForEach-Object { $_.Ms } | Sort-Object)
    if ($v.Count -eq 0) { return [pscustomobject]@{ n = 0 } }
    $mean = ($v | Measure-Object -Average).Average
    [pscustomobject]@{
        n      = $v.Count
        median = [math]::Round($v[[int][math]::Floor($v.Count / 2)], 1)
        min    = [math]::Round($v[0], 1)
        max    = [math]::Round($v[-1], 1)
        mean   = [math]::Round($mean, 1)
        ws1_mb = [math]::Round((($rows | ForEach-Object { $_.WS1 } | Measure-Object -Average).Average) / 1MB, 1)
        ws2_mb = [math]::Round((($rows | ForEach-Object { $_.WS2 } | Measure-Object -Average).Average) / 1MB, 1)
    }
}

$out = [pscustomobject]@{
    setti    = Stats $rs
    settings = Stats $rt
    setti_ms = @($rs | ForEach-Object { [math]::Round($_.Ms, 1) })
    settings_ms = @($rt | ForEach-Object { [math]::Round($_.Ms, 1) })
    found = [pscustomobject]@{ setti = @($rs | Where-Object { $_.Found }).Count; settings = @($rt | Where-Object { $_.Found }).Count }
    winpid_settings = @($rt | ForEach-Object { $_.WinPid })
}
$out | ConvertTo-Json -Depth 5 | Set-Content -Encoding UTF8 (Join-Path $PSScriptRoot 'cold-start.json')
$out | ConvertTo-Json -Depth 5
