# Setti

A native Windows settings launcher: instant fuzzy search over all 220 Windows Settings pages, plus 25 native toggles, in a single 3.4 MB executable.

[Русский](README.ru.md) · [Benchmarks](#benchmarks) · [Download](#download)

![Setti: native toggles](https://github.com/Balanov/setti/releases/latest/download/screenshot.png)
![Setti: search results for "дисплей"](https://github.com/Balanov/setti/releases/latest/download/screenshot-search.png)

## Why

Opening a page in Windows Settings costs time twice: the app needs 483.7 ms to show a window (median of 20 launches), and then you click through categories to find the page. Setti shows its window in 47.3 ms (median of 20 launches, same harness) and finds the page while you type — by Russian or English name, keyword or URI, with typos and abbreviations.

Setti is not a debloater, not a "tweaker" and not an "optimizer". It does not disable telemetry, ads, background apps or services. Every toggle maps to a per-user setting that already exists in Windows Settings or Folder Options, every change is written to a journal, and the last change can be undone with Ctrl+Z.

## What it does

- **Search** over 220 `ms-settings:` pages and 25 toggles. Matches Russian and English names, keywords, categories and URIs; tolerates typos, transposed letters and abbreviations (`bt` → Bluetooth). Only the matched letters are highlighted.
- **25 native toggles** read and written directly in `HKCU`, without opening Settings: app and system theme, transparency, window animations, file name extensions, hidden files, full path in the title bar, taskbar alignment and search, clipboard history, game mode and more.
- **Journal and undo.** Every change is appended to `%LocalAppData%\Setti\journal.jsonl` with the previous value; Ctrl+Z reverts the last change.
- **Hotkey.** `Ctrl+Alt+Space` shows or hides the window (`--hotkey` changes it, `--no-hotkey` turns it off).
- **One executable.** No installer, no runtime, no background services, no network access.

## Benchmarks

Measured on 23 December 2026 on one machine: AMD Ryzen AI 7 445 (6 cores, 12 threads), 32 GB RAM, Windows 11 Pro build 26300, Go 1.27.5. Every number below is a measurement, with its method and number of runs.

### Cold start: time to a visible window

| Target | Median | Min | Max | Mean | n |
|---|---|---|---|---|---|
| `setti.exe` | **47.3 ms** | 42.3 ms | 58.4 ms | 48.3 ms | 20 |
| `ms-settings:display` (Windows Settings) | 483.7 ms | 463.5 ms | 562.2 ms | 495.0 ms | 20 |

Median to median: **10.2×**.

Method — one harness for both targets, [`bench/cold-start.ps1`](bench/cold-start.ps1). A stopwatch starts before `Start-Process` and stops when `EnumWindows` first reports a visible top-level window of at least 200×200 px belonging to the launched process. Polling every 1 ms with `timeBeginPeriod(1)`; 2 warm-up launches per target are discarded; then 20 launches per target in alternating order; 300 ms pause between launches; both processes are killed between launches. The OS file cache is warm: this is "process not running", not "cold disk".

Limits: the window is detected when it becomes visible, a few milliseconds before its content is fully painted. `ms-settings:display` is launched through the shell, the same way Windows launches it from Run. Its window is hosted by the shared `ApplicationFrameHost.exe`; the harness detects that new window.

### Search

| What | Result | Method |
|---|---|---|
| Search, average over 8 queries | 117 µs, 3434 B, 9 allocs per query | `go test -run XXX -bench BenchmarkSearch -benchmem -benchtime=2s`, median of 3 runs |
| Fastest of the 8 queries | 58.5 µs | `setti.exe --bench`, 2000 repeats per query |
| Slowest of the 8 queries | 191.7 µs | same |
| Index build, once, on the first keystroke | 0.42 ms | same, 200 repeats |

The 8 queries: `тема`, `bluetooth`, `сеть`, `экран`, `буфер`, `панель задач`, `дисплй` (a typo), `ms settings display`. The index covers all 245 items (220 pages and 25 toggles); one keystroke is one search.

### Memory and size

| | `setti.exe` | Windows Settings (`SystemSettings.exe`) |
|---|---|---|
| Working set when the window appears | 11.6 MB | 103.3 MB |
| Working set 3 s later | 13.5 MB | 146.1 MB |
| Executable | 3.4 MB (3,426,304 bytes) | part of Windows |

Working set is `WorkingSet64`, averaged over the same 20 launches. The Settings figures cover `SystemSettings.exe` only, not the shared host process that owns its window.

The byte count is a local build with the command in the Download section; the `setti.exe` attached to v0.1.0 is 3,433,984 bytes, built by the release workflow on `windows-latest` with the same Go 1.27.5 and flags.

## Download

Take `setti.exe` from the [latest release](releases/latest). It is portable: put it anywhere and run it. The binary is not code-signed, so SmartScreen will ask for a confirmation ("More info" → "Run anyway").

Build from source with Go 1.27 or newer:

```
go build -ldflags="-H=windowsgui -s -w" -o setti.exe .
```

## Usage

| Action | How |
|---|---|
| Search | type |
| Move | ↑ ↓, PgUp PgDn, Ctrl+Home, Ctrl+End, mouse wheel |
| Open a page | Enter or double-click |
| Change a toggle | click its switch or its value, double-click the row, or Enter |
| Undo the last change | Ctrl+Z |
| Hide the window | Esc (when the hotkey is registered) or the hotkey |
| Quit | Esc (without the hotkey) or close the window |

| Flag | Meaning |
|---|---|
| `--hotkey Ctrl+Alt+Space` | hotkey that shows and hides the window: `Ctrl`, `Alt`, `Shift`, `Win` plus a letter or `Space` |
| `--no-hotkey` | do not register a hotkey |
| `--dry-run` | toggles change nothing (a safe way to try it) |
| `--journal <path>` | journal file, default `%LocalAppData%\Setti\journal.jsonl` |
| `--list` | print the catalog and the current toggle states, then exit |
| `--bench` | print search and index timings as JSON, then exit |
| `--shot <png>` | save a screenshot of the window and exit; `--shot-query <q>` fills the search field first |

## What it does not do

- It writes only to `HKCU`. No services, no scheduled tasks, no network.
- It does not replace the taskbar flyouts (`Win+A`, `Win+N`) or Start, and their timings were not measured. The default hotkey is `Ctrl+Alt+Space`.
- The interface is in Russian; English page names are searchable.
- It was tested on Windows 11 build 26300 only.

## Catalog

**220 pages**: the `ms-settings:` URIs from Microsoft's [Launch the Windows Settings app](https://learn.microsoft.com/en-us/windows/apps/develop/launch/launch-settings-app), compared with the catalog on 23 December 2026 with no differences.

**25 toggles**, all under `HKCU`:

| Toggle | Registry value | Takes effect |
|---|---|---|
| Apps theme | `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize\AppsUseLightTheme` | immediately |
| System theme | `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize\SystemUsesLightTheme` | immediately |
| Transparency effects | `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize\EnableTransparency` | immediately |
| Window animations | `Control Panel\Desktop\WindowMetrics\MinAnimate` | immediately |
| File name extensions | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\HideFileExt` | immediately |
| Hidden files | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\Hidden` | immediately |
| Protected system files | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\ShowSuperHidden` | immediately |
| Full path in title bar | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\FullPath` | after Explorer restart |
| Status bar | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\ShowStatusBar` | after Explorer restart |
| Show all folders | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\NavPaneShowAllFolders` | after Explorer restart |
| Always show icons | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\IconsOnly` | after Explorer restart |
| Sharing wizard | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\SharingWizardOn` | after Explorer restart |
| Separate process for folders | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\SeparateProcess` | for new windows |
| Restore folder windows | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\PersistBrowsers` | after Explorer restart |
| Compact view | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\UseCompactMode` | after Explorer restart |
| Encrypted and compressed colors | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\ShowEncryptCompressedColor` | after Explorer restart |
| Hide empty drives | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\HideDrivesWithNoMedia` | after Explorer restart |
| Show info tips | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\ShowInfoTip` | after Explorer restart |
| Aero shake | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\DisallowShaking` | after Explorer restart |
| Open File Explorer to | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\LaunchTo` | after Explorer restart |
| Taskbar alignment | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\TaskbarAl` | after Explorer restart |
| Search on taskbar | `Software\Microsoft\Windows\CurrentVersion\Search\SearchboxTaskbarMode` | after Explorer restart |
| Classic context menu | `Software\Classes\CLSID\{86ca1aa0-34aa-4e8b-a509-50c905bae2a2}\InprocServer32` (the key itself) | after Explorer restart |
| Clipboard history | `Software\Microsoft\Clipboard\EnableClipboardHistory` | immediately |
| Game mode | `Software\Microsoft\GameBar\AllowAutoGameMode` | immediately |

## Verification and limits

- `go test ./...`: 23 tests pass and 2 are skipped on a development machine. The skipped ones write to the registry and run only with `SETTI_TEST_WRITE=1`, which is how CI runs them on a throwaway Windows runner: write, read back, undo, read back — for DWORD, string and key-exists controls, and once more through the window's own activate and undo methods.
- Exercised on a real desktop: reading all 25 toggles, search, rendering (the screenshots above), `--list` and `--bench`. Not exercised: clicking and typing in the window with synthetic input. To try the toggles without changing anything, run `setti.exe --dry-run`.
- "After Explorer restart" means the change stays invisible until you restart Explorer or sign out.
- When a registry value is missing, a toggle shows the value Windows itself uses in that case. When the registry holds a value Setti does not know, the toggle shows "не задано" (not set).

## Project layout

| File | What |
|---|---|
| `main.go` | window, message loop, painting, hotkey, command-line flags |
| `win32.go` | Win32 and GDI bindings |
| `catalog.go` | 220 pages and 25 toggles |
| `search.go` | fuzzy search index |
| `controls.go` | reading and writing `HKCU`, notifying the system |
| `journal.go` | JSONL journal and undo |
| `bench/cold-start.ps1` | the cold-start harness used for the table above |

## License

Setti is available under two licences:

- **AGPL-3.0-or-later** — free of charge, and the licence you get by default. Full text: [LICENSE](LICENSE).
- **Commercial licence** — paid, from the copyright holder, for organisations that cannot comply with the AGPL: for example, when Setti is embedded in a proprietary product or distributed without the corresponding source code.

Internal use inside a company, with no distribution, does not need the commercial licence.

Commercial licence enquiries: balanov_anton@bk.ru, Telegram `@balanov_anton`, +79528584412.

This section is a summary for convenience and is not legal advice; the [LICENSE](LICENSE) text governs.
