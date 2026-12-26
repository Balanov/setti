// Copyright (C) 2026 Balanov (https://github.com/Balanov)
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:generate go run ./tools/mkicon -src assets/setti-icon.png -ico setti.ico
//go:generate go run github.com/tc-hib/go-winres@v0.3.3 simply --arch amd64 --icon setti.ico --manifest none

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	className = "SettiWindow"
	mutexName = "SettiSingleInstance"

	winW, winH = 760, 560
	rowH       = 52 // высота строки списка при 96 dpi
	searchH    = 48 // высота области поиска
	statusH    = 30 // высота строки состояния
	padX       = 14
	scrollW    = 6

	editID = 1

	hintTimerID = 1
	hintTimerMS = 6000
	stateW      = 50 // ширина области состояния справа в строке списка

	textFlags = dtSingleLine | dtVCenter | dtEndEllipsis | dtNoPrefix
)

// theme — цвета интерфейса.
type theme struct {
	bg, text, dim, accent, sel, editBg, trackOff, knob uintptr
}

// app — состояние окна.
type app struct {
	hwnd, edit  uintptr
	cw, ch      int
	dpi         int
	index       *Index
	results     []Match
	states      []State
	sel         int
	scroll      int
	status      string
	journal     *Journal
	dryRun      bool
	hotkey      bool
	hint        string // подсказка про хоткей в строке состояния на первые секунды
	lang        Lang
	s           *uiStrings
	themeMode   themeMode
	dark        bool
	th          theme
	fontTitle   uintptr
	fontSub     uintptr
	fontStatus  uintptr
	fontEdit    uintptr
	brushBg     uintptr
	brushSel    uintptr
	brushEdit   uintptr
	brushAccent uintptr
	brushTrack  uintptr
	brushKnob   uintptr
	penNull     uintptr
	editOld     uintptr
	shotPath    string
}

// options — параметры запуска.
type options struct {
	hotkeySpec string
	noHotkey   bool
	journal    string
	dryRun     bool
	shot       string
	shotQuery  string
	lang       string
	theme      string
}

var (
	wndProcCB = syscall.NewCallback(wndProc)
	editCB    = syscall.NewCallback(editProc)
	current   *app // состояние окна; глобальная ссылка, чтобы сборщик мусора его не освободил
)

func main() {
	s := stringsFor(langFromArgs(os.Args[1:], systemLangID()))
	list := flag.Bool("list", false, s.FlagList)
	bench := flag.Bool("bench", false, s.FlagBench)
	asJSON := flag.Bool("json", false, s.FlagJSON)
	var o options
	flag.StringVar(&o.shot, "shot", "", s.FlagShot)
	flag.StringVar(&o.shotQuery, "shot-query", "", s.FlagShotQuery)
	flag.StringVar(&o.hotkeySpec, "hotkey", "Ctrl+Alt+Space", s.FlagHotkey)
	flag.BoolVar(&o.noHotkey, "no-hotkey", false, s.FlagNoHotkey)
	flag.StringVar(&o.journal, "journal", DefaultJournalPath(), s.FlagJournal)
	flag.BoolVar(&o.dryRun, "dry-run", false, s.FlagDryRun)
	flag.StringVar(&o.lang, "lang", "auto", s.FlagLang)
	flag.StringVar(&o.theme, "theme", "auto", s.FlagTheme)
	cli := &cliWriter{}
	flag.CommandLine.SetOutput(cli)
	flag.Parse()

	l, ok := resolveLang(o.lang, systemLangID())
	if !ok {
		fmt.Fprintln(os.Stderr, fmt.Sprintf(s.BadLang, o.lang))
		os.Exit(2)
	}
	tm, ok := parseTheme(o.theme)
	if !ok {
		fmt.Fprintln(os.Stderr, fmt.Sprintf(s.BadTheme, o.theme))
		os.Exit(2)
	}
	switch {
	case *list:
		printList(cli, l)
	case *asJSON:
		if err := printJSON(cli, l); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case *bench:
		printBench(cli)
	default:
		run(o, l, tm)
	}
}

// cliWriter пишет вывод --list и --bench в стандартный вывод, а если он недоступен — в консоль родителя.
type cliWriter struct{ con *os.File }

func (w *cliWriter) Write(p []byte) (int, error) {
	if n, err := os.Stdout.Write(p); err == nil {
		return n, nil
	}
	if w.con == nil {
		pAttachConsole.Call(^uintptr(0)) // ATTACH_PARENT_PROCESS
		w.con, _ = os.OpenFile("CONOUT$", os.O_WRONLY, 0)
	}
	if w.con == nil {
		return len(p), nil
	}
	return w.con.Write(p)
}

func printList(w *cliWriter, l Lang) {
	other := otherLang(l)
	for _, p := range pages {
		fmt.Fprintf(w, "page\t%s\t%s\t%s\t%s\n", p.URI, p.Name.pick(l), p.Name.pick(other), p.Category.pick(l))
	}
	states := RefreshStates()
	for i, c := range controls {
		fmt.Fprintf(w, "control\t%s\t%s\t%s\n", c.ID, c.Name.pick(l), states[i].Raw.pick(l))
	}
}

// catalogEntry — страница каталога в выводе --json.
type catalogEntry struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Path  string `json:"path"`
}

func catalogEntries(l Lang) []catalogEntry {
	out := make([]catalogEntry, 0, len(pages))
	for _, p := range pages {
		out = append(out, catalogEntry{ID: strings.TrimPrefix(p.URI, "ms-settings:"), Title: p.Name.pick(l), Path: p.URI})
	}
	return out
}

func printJSON(w io.Writer, l Lang) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(catalogEntries(l))
}

// searchTimes — среднее, минимальное и максимальное время поиска по запросам, в микросекундах.
func searchTimes(ix *Index, queries []string, reps int) (avg, lo, hi float64) {
	per := make([]float64, len(queries))
	var total time.Duration
	for qi, q := range queries {
		s := time.Now()
		for r := 0; r < reps; r++ {
			ix.Search(q)
		}
		d := time.Since(s)
		total += d
		per[qi] = float64(d.Nanoseconds()) / float64(reps) / 1000
	}
	lo, hi = per[0], per[0]
	for _, v := range per {
		if v < lo {
			lo = v
		}
		if v > hi {
			hi = v
		}
	}
	return float64(total.Nanoseconds()) / float64(len(queries)*reps) / 1000, lo, hi
}

func printBench(w *cliWriter) {
	// Таймер на некоторых машинах тикает крупно (сотни микросекунд), поэтому одиночные замеры бессмысленны:
	// время усредняется по пакетам повторов, а шаг таймера печатается рядом с результатом.
	gran := timerGranularity()
	const reps = 200
	t0 := time.Now()
	var ix *Index
	for r := 0; r < reps; r++ {
		ix = NewIndex(pages, controls, LangRU)
	}
	build := time.Since(t0) / reps
	t1 := time.Now()
	for r := 0; r < reps; r++ {
		RefreshStates()
	}
	read := time.Since(t1) / reps
	queries := []string{"тема", "bluetooth", "сеть", "экран", "буфер", "панель задач", "дисплй", "ms settings display"}
	const searchReps = 2000
	avg, lo, hi := searchTimes(ix, queries, searchReps)
	avgEN, loEN, hiEN := searchTimes(NewIndex(pages, controls, LangEN), queries, searchReps)
	us := func(d time.Duration) float64 { return float64(d.Nanoseconds()) / 1000 }
	fmt.Fprintf(w, "{\"items\":%d,\"pages\":%d,\"controls\":%d,\"timer_granularity_us\":%.1f,\"index_build_us\":%.1f,\"controls_read_us\":%.1f,\"search_avg_us\":%.1f,\"search_min_query_us\":%.1f,\"search_max_query_us\":%.1f,\"search_avg_us_en\":%.1f,\"search_min_query_us_en\":%.1f,\"search_max_query_us_en\":%.1f,\"queries\":%d,\"search_reps\":%d,\"index_reps\":%d}\n",
		ix.Len(), len(pages), len(controls), us(gran), us(build), us(read),
		avg, lo, hi, avgEN, loEN, hiEN, len(queries), searchReps, reps)
}

// timerGranularity — наименьшая ненулевая разница между двумя показаниями таймера на этой машине.
func timerGranularity() time.Duration {
	min := time.Duration(1 << 62)
	found := 0
	for i := 0; i < 5000000 && found < 20; i++ {
		a := time.Now()
		b := time.Now()
		if d := b.Sub(a); d > 0 {
			found++
			if d < min {
				min = d
			}
		}
	}
	if min == time.Duration(1<<62) {
		return 0
	}
	return min
}

// defaultResults — список без запроса: сначала контролы, затем страницы, на языке l. Используется и как стартовый
// список, и как ответ на пустой запрос: индекс строится лениво, при первом вводе, чтобы не платить за
// него при холодном старте.
func defaultResults(l Lang) []Match {
	other := otherLang(l)
	items := make([]Item, 0, len(pages)+len(controls))
	for i, c := range controls {
		items = append(items, Item{Kind: ItemControl, Index: i, Title: c.Name.pick(l), Subtitle: c.Name.pick(other), Category: c.Category.pick(l)})
	}
	for i, p := range pages {
		items = append(items, Item{Kind: ItemPage, Index: i, Title: p.Name.pick(l), Subtitle: p.Name.pick(other), Category: p.Category.pick(l)})
	}
	out := make([]Match, len(items))
	for i := range items {
		out[i] = Match{Item: &items[i]}
	}
	return out
}

func run(o options, l Lang, tm themeMode) {
	name := u16(mutexName)
	if _, _, err := pCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(&name[0]))); err == windows.ERROR_ALREADY_EXISTS {
		cls := u16(className)
		if hw, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(&cls[0])), 0); hw != 0 {
			pPostMessageW.Call(hw, wmShow, 0, 0)
		}
		return
	}
	pSetProcessDpiAwarenessContext.Call(gw(dpiAwarePerMonitorV2))

	current = &app{dpi: 96, dryRun: o.dryRun, shotPath: o.shot, lang: l, s: stringsFor(l), themeMode: tm}
	current.journal, _ = OpenJournal(o.journal)
	current.results = defaultResults(l)
	current.states = RefreshStates()

	hInst, _, _ := pGetModuleHandleW.Call(0)
	cls := u16(className)
	icon := loadAppIcon(hInst)
	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		Style:         0x0003 | 0x0008, // CS_HREDRAW | CS_VREDRAW | CS_DBLCLKS
		LpfnWndProc:   wndProcCB,
		HInstance:     hInst,
		HCursor:       loadCursor(),
		LpszClassName: &cls[0],
		HIcon:         icon,
		HIconSm:       icon,
	}
	if r, _, _ := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		fmt.Fprintln(os.Stderr, current.s.RegisterFail)
		os.Exit(1)
	}
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	title := u16(current.s.Title)
	hwnd, _, _ := pCreateWindowExW.Call(0,
		uintptr(unsafe.Pointer(&cls[0])),
		uintptr(unsafe.Pointer(&title[0])),
		wsOverlappedWindow,
		uintptr((int(sw)-winW)/2), uintptr((int(sh)-winH)/2), winW, winH,
		0, 0, hInst, 0)
	if hwnd == 0 {
		fmt.Fprintln(os.Stderr, current.s.CreateFail)
		os.Exit(1)
	}

	if !o.noHotkey {
		mods, vk, ok := parseHotkey(o.hotkeySpec)
		switch {
		case !ok:
			current.status = fmt.Sprintf(current.s.HotkeyParse, o.hotkeySpec)
		default:
			if r, _, _ := pRegisterHotKey.Call(hwnd, 1, mods|modNoRepeat, vk); r != 0 {
				current.hotkey = true
			} else {
				current.status = fmt.Sprintf(current.s.HotkeyBusy, o.hotkeySpec)
			}
		}
	}

	pShowWindow.Call(hwnd, swShow)
	pUpdateWindow.Call(hwnd)
	pSetFocus.Call(current.edit)
	if current.hotkey && o.shot == "" {
		current.hint = current.s.Hotkey + o.hotkeySpec
		pSetTimer.Call(hwnd, hintTimerID, hintTimerMS, 0)
	}
	if o.shot != "" {
		if o.shotQuery != "" {
			q := u16(o.shotQuery)
			pSendMessageW.Call(current.edit, wmSetText, 0, uintptr(unsafe.Pointer(&q[0])))
		}
		pPostMessageW.Call(hwnd, wmCapture, 0, 0)
	}

	var m msg
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	if current.hotkey {
		pUnregisterHotKey.Call(hwnd, 1)
	}
	current.freeGdi()
}

func loadCursor() uintptr {
	h, _, _ := pLoadCursorW.Call(0, 32512) // IDC_ARROW
	return h
}

// themeMode — тема окна из флага --theme.
type themeMode uint8

const (
	themeAuto themeMode = iota
	themeLight
	themeDark
)

func parseTheme(s string) (themeMode, bool) {
	switch strings.ToLower(s) {
	case "auto":
		return themeAuto, true
	case "light":
		return themeLight, true
	case "dark":
		return themeDark, true
	}
	return themeAuto, false
}

// loadAppIcon — иконка приложения из ресурсов исполняемого файла (ID 1); без ресурса — системная.
func loadAppIcon(hInst uintptr) uintptr {
	if h, _, _ := pLoadIconW.Call(hInst, 1); h != 0 {
		return h
	}
	h, _, _ := pLoadIconW.Call(0, 32512) // IDI_APPLICATION
	return h
}

func defProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wparam, lparam)
	return r
}

func wndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	app := current
	if app == nil {
		return defProc(hwnd, msg, wparam, lparam)
	}
	switch msg {
	case wmCreate:
		app.onCreate(hwnd)
		return 0
	case wmSize:
		app.onSize()
		return 0
	case wmDpiChanged:
		app.dpi = int(wparam)
		app.makeFonts()
		app.onSize()
		return 0
	case wmPaint:
		app.paint()
		return 0
	case wmEraseBkgnd:
		return 1
	case wmCtlColorEdit:
		pSetTextColor.Call(wparam, app.th.text)
		pSetBkColor.Call(wparam, app.th.editBg)
		return app.brushEdit
	case wmCommand:
		if lparam == app.edit && (wparam>>16)&0xFFFF == enChange {
			app.onQueryChanged()
		}
		return 0
	case wmLButtonDown:
		app.onClick(lparam, false)
		return 0
	case wmLButtonDblClk:
		app.onClick(lparam, true)
		return 0
	case wmMouseWheel:
		app.onWheel(wparam)
		return 0
	case wmHotKey:
		app.toggle()
		return 0
	case wmTimer:
		if wparam == hintTimerID {
			pKillTimer.Call(hwnd, hintTimerID)
			app.hint = ""
			app.invalidate()
		}
		return 0
	case wmShow:
		app.show()
		return 0
	case wmCapture:
		app.captureShot()
		return 0
	case wmClose:
		pPostQuitMessage.Call(0)
		return 0
	}
	return defProc(hwnd, msg, wparam, lparam)
}

func editProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	app := current
	if app == nil {
		return 0
	}
	if msg == wmPaint {
		r, _, _ := pCallWindowProcW.Call(app.editOld, hwnd, msg, wparam, lparam)
		app.drawCue(hwnd)
		return r
	}
	if msg == wmKeyDown {
		ctrl := keyDown(vkControl)
		switch wparam {
		case vkUp:
			app.moveTo(app.sel - 1)
			return 0
		case vkDown:
			app.moveTo(app.sel + 1)
			return 0
		case vkPrior:
			app.moveTo(app.sel - app.visibleRows())
			return 0
		case vkNext:
			app.moveTo(app.sel + app.visibleRows())
			return 0
		case vkHome:
			if ctrl {
				app.moveTo(0)
				return 0
			}
		case vkEnd:
			if ctrl {
				app.moveTo(len(app.results) - 1)
				return 0
			}
		case vkReturn:
			app.activate()
			return 0
		case vkEscape:
			app.escape()
			return 0
		case vkZ:
			if ctrl {
				app.undo()
				return 0
			}
		}
	}
	r, _, _ := pCallWindowProcW.Call(app.editOld, hwnd, msg, wparam, lparam)
	return r
}

// drawCue рисует подсказку в пустом поле поиска: системная подсказка в тёмной теме не видна.
func (app *app) drawCue(hwnd uintptr) {
	n, _, _ := pSendMessageW.Call(hwnd, wmGetTextLength, 0, 0)
	if n != 0 {
		return
	}
	hdc, _, _ := pGetDC.Call(hwnd)
	pSelectObject.Call(hdc, app.fontEdit)
	pSetBkMode.Call(hdc, transparentBkm)
	pSetTextColor.Call(hdc, app.th.dim)
	app.text(hdc, utf16.Encode([]rune(app.s.Cue)), app.px(8), 0, app.cw, app.px(32), textFlags)
	pReleaseDC.Call(hwnd, hdc)
}

func keyDown(vk uintptr) bool {
	r, _, _ := pGetKeyState.Call(vk)
	return int16(r) < 0
}

func (app *app) px(v int) int { return v * app.dpi / 96 }

func (app *app) onCreate(hwnd uintptr) {
	app.hwnd = hwnd
	if r, _, _ := pGetDpiForWindow.Call(hwnd); r != 0 {
		app.dpi = int(r)
	}
	app.makeFonts()
	app.initTheme()
	v := uint32(0)
	if app.dark {
		v = 1
	}
	pDwmSetWindowAttribute.Call(hwnd, 20, uintptr(unsafe.Pointer(&v)), 4) // DWMWA_USE_IMMERSIVE_DARK_MODE
	hInst, _, _ := pGetModuleHandleW.Call(0)
	editCls := u16("EDIT")
	app.edit, _, _ = pCreateWindowExW.Call(0,
		uintptr(unsafe.Pointer(&editCls[0])), 0,
		wsChild|wsVisible|wsTabStop|esAutoHScroll,
		0, 0, 100, 30, hwnd, editID, hInst, 0)
	themeName := "Explorer"
	if app.dark {
		themeName = "DarkMode_Explorer"
	}
	tn := u16(themeName)
	pSetWindowTheme.Call(app.edit, uintptr(unsafe.Pointer(&tn[0])), 0)
	pSendMessageW.Call(app.edit, wmSetFont, app.fontEdit, 1)
	app.editOld, _, _ = pSetWindowLongPtrW.Call(app.edit, gw(gwlpWndProc), editCB)
}

// systemDark сообщает, включена ли тёмная тема системы.
func systemDark() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue("SystemUsesLightTheme")
	return err == nil && v == 0
}

func solidBrush(c uintptr) uintptr {
	h, _, _ := pCreateSolidBrush.Call(c)
	return h
}

func (app *app) initTheme() {
	switch app.themeMode {
	case themeLight:
		app.dark = false
	case themeDark:
		app.dark = true
	default:
		app.dark = systemDark()
	}
	if app.dark {
		app.th = theme{bg: rgb(32, 32, 32), text: rgb(255, 255, 255), dim: rgb(160, 160, 160), accent: rgb(96, 205, 255), sel: rgb(58, 58, 58), editBg: rgb(45, 45, 45), trackOff: rgb(90, 90, 90), knob: rgb(255, 255, 255)}
	} else {
		app.th = theme{bg: rgb(243, 243, 243), text: rgb(26, 26, 26), dim: rgb(93, 93, 93), accent: rgb(0, 103, 192), sel: rgb(229, 229, 229), editBg: rgb(255, 255, 255), trackOff: rgb(190, 190, 190), knob: rgb(255, 255, 255)}
	}
	app.brushBg = solidBrush(app.th.bg)
	app.brushSel = solidBrush(app.th.sel)
	app.brushEdit = solidBrush(app.th.editBg)
	app.brushAccent = solidBrush(app.th.accent)
	app.brushTrack = solidBrush(app.th.trackOff)
	app.brushKnob = solidBrush(app.th.knob)
	app.penNull, _, _ = pCreatePen.Call(psNull, 0, 0)
}

func (app *app) makeFonts() {
	app.freeFonts()
	app.fontTitle = makeFontPx("Segoe UI", app.px(15), 600)
	app.fontSub = makeFontPx("Segoe UI", app.px(12), 400)
	app.fontStatus = makeFontPx("Segoe UI", app.px(12), 400)
	app.fontEdit = makeFontPx("Segoe UI", app.px(15), 400)
	if app.edit != 0 {
		pSendMessageW.Call(app.edit, wmSetFont, app.fontEdit, 1)
	}
}

func (app *app) freeFonts() {
	for _, h := range []uintptr{app.fontTitle, app.fontSub, app.fontStatus, app.fontEdit} {
		if h != 0 {
			pDeleteObject.Call(h)
		}
	}
	app.fontTitle, app.fontSub, app.fontStatus, app.fontEdit = 0, 0, 0, 0
}

func (app *app) freeGdi() {
	app.freeFonts()
	for _, h := range []uintptr{app.brushBg, app.brushSel, app.brushEdit, app.brushAccent, app.brushTrack, app.brushKnob, app.penNull} {
		if h != 0 {
			pDeleteObject.Call(h)
		}
	}
}

func (app *app) onSize() {
	var rc rect
	pGetClientRect.Call(app.hwnd, uintptr(unsafe.Pointer(&rc)))
	app.cw, app.ch = int(rc.Right-rc.Left), int(rc.Bottom-rc.Top)
	x := app.px(padX)
	pSetWindowPos.Call(app.edit, 0, uintptr(x), uintptr(app.px(10)), uintptr(app.cw-2*x), uintptr(app.px(32)), swpNoZOrder|swpNoActivate)
	app.clampScroll()
	app.invalidate()
}

func (app *app) invalidate() {
	if app.hwnd == 0 {
		return
	}
	pInvalidateRect.Call(app.hwnd, 0, 0)
}

func (app *app) visibleRows() int {
	n := (app.ch - app.px(searchH) - app.px(statusH)) / app.px(rowH)
	if n < 1 {
		return 1
	}
	return n
}

func (app *app) clampScroll() {
	limit := len(app.results) - app.visibleRows()
	if limit < 0 {
		limit = 0
	}
	if app.scroll > limit {
		app.scroll = limit
	}
	if app.scroll < 0 {
		app.scroll = 0
	}
}

func (app *app) moveTo(i int) {
	if len(app.results) == 0 {
		return
	}
	if i < 0 {
		i = 0
	}
	if i >= len(app.results) {
		i = len(app.results) - 1
	}
	app.sel = i
	if app.sel < app.scroll {
		app.scroll = app.sel
	}
	if app.sel >= app.scroll+app.visibleRows() {
		app.scroll = app.sel - app.visibleRows() + 1
	}
	app.clampScroll()
	app.invalidate()
}

func (app *app) onQueryChanged() {
	buf := make([]uint16, 512)
	n, _, _ := pSendMessageW.Call(app.edit, wmGetText, uintptr(len(buf)), uintptr(unsafe.Pointer(&buf[0])))
	if app.index == nil {
		app.index = NewIndex(pages, controls, app.lang)
	}
	app.results = app.index.Search(windows.UTF16ToString(buf[:n]))
	app.sel, app.scroll, app.status = 0, 0, ""
	app.invalidate()
}

func (app *app) onClick(lparam uintptr, double bool) {
	x := int(int16(lparam & 0xFFFF))
	y := int(int16(lparam >> 16))
	top, rh := app.px(searchH), app.px(rowH)
	if y < top || y >= app.ch-app.px(statusH) || x < 0 || x >= app.cw {
		return
	}
	i := app.scroll + (y-top)/rh
	if i < 0 || i >= len(app.results) {
		return
	}
	app.sel = i
	// Переключатель и подпись состояния справа срабатывают с одного клика, поэтому двойной клик по этой же
	// области не должен переключить обратно. Двойной клик слева — активация строки.
	inState := x >= app.cw-app.px(scrollW)-app.px(4)-app.px(stateW)
	if double {
		if !inState {
			app.activate()
		}
	} else if inState && app.results[i].Item.Kind == ItemControl {
		app.activate()
	}
	app.invalidate()
}

func (app *app) onWheel(wparam uintptr) {
	delta := int(int16(wparam >> 16))
	app.scroll -= delta / 120 * 3
	app.clampScroll()
	app.invalidate()
}

func (app *app) activate() {
	if app.sel < 0 || app.sel >= len(app.results) {
		return
	}
	m := app.results[app.sel]
	if m.Item.Kind == ItemPage {
		p := &pages[m.Item.Index]
		openURI(p.URI)
		app.status = app.s.Opened + p.Name.pick(app.lang)
		app.invalidate()
		return
	}
	c := &controls[m.Item.Index]
	next := (app.states[m.Item.Index].Index + 1) % len(c.Options)
	label := c.Options[next].Label.pick(app.lang)
	if app.dryRun {
		app.status = "dry-run: " + c.Name.pick(app.lang) + " → " + label
		app.invalidate()
		return
	}
	if _, err := ApplyControl(c, next, app.journal); err != nil {
		app.status = app.s.Error + err.Error()
	} else {
		app.states = RefreshStates()
		app.status = app.s.Changed + label + app.s.ChangedHint
	}
	app.invalidate()
}

func (app *app) undo() {
	if app.dryRun {
		app.status = app.s.DryRunUndo
		app.invalidate()
		return
	}
	e, ok, err := app.journal.UndoLast(UndoEntry)
	switch {
	case err != nil:
		app.status = app.s.UndoError + err.Error()
	case !ok:
		app.status = app.s.NothingToUndo
	default:
		app.status = app.s.Undone + e.ID
		if c := findControl(e.ID); c != nil {
			app.status = app.s.Undone + c.Name.pick(app.lang)
		}
	}
	app.states = RefreshStates()
	app.invalidate()
}

func (app *app) show() {
	pShowWindow.Call(app.hwnd, swShow)
	pSetForegroundWindow.Call(app.hwnd)
	pSetFocus.Call(app.edit)
	app.invalidate()
}

func (app *app) hide() {
	pShowWindow.Call(app.hwnd, swHide)
}

func (app *app) toggle() {
	if r, _, _ := pIsWindowVisible.Call(app.hwnd); r != 0 {
		app.hide()
	} else {
		app.show()
	}
}

func (app *app) escape() {
	if app.hotkey {
		app.hide()
		return
	}
	pPostQuitMessage.Call(0)
}

func (app *app) paint() {
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(app.hwnd, uintptr(unsafe.Pointer(&ps)))
	mem, _, _ := pCreateCompatibleDC.Call(hdc)
	bmp, _, _ := pCreateCompatibleBitmap.Call(hdc, uintptr(app.cw), uintptr(app.ch))
	old, _, _ := pSelectObject.Call(mem, bmp)
	app.draw(mem)
	pBitBlt.Call(hdc, 0, 0, uintptr(app.cw), uintptr(app.ch), mem, 0, 0, srcCopy)
	pSelectObject.Call(mem, old)
	pDeleteObject.Call(bmp)
	pDeleteDC.Call(mem)
	pEndPaint.Call(app.hwnd, uintptr(unsafe.Pointer(&ps)))
}

func (app *app) draw(hdc uintptr) {
	bg := rect{0, 0, int32(app.cw), int32(app.ch)}
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&bg)), app.brushBg)
	pSetBkMode.Call(hdc, transparentBkm)
	top, rh := app.px(searchH), app.px(rowH)
	listH := app.ch - top - app.px(statusH)
	y := top
	for i := app.scroll; i < len(app.results) && y+rh <= top+listH; i++ {
		app.drawRow(hdc, &app.results[i], i == app.sel, y)
		y += rh
	}
	app.drawScrollbar(hdc, top, listH)
	app.drawStatus(hdc)
}

func (app *app) drawRow(hdc uintptr, m *Match, selected bool, y int) {
	x := app.px(padX)
	rh := app.px(rowH)
	right := app.cw - app.px(scrollW) - app.px(4)
	if selected {
		r := rect{int32(x - app.px(6)), int32(y + app.px(2)), int32(right), int32(y + rh - app.px(2))}
		pFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), app.brushSel)
	}
	tw := right - x - app.px(130)
	ty := y + app.px(6)
	title := utf16.Encode([]rune(m.Item.Title))
	pSelectObject.Call(hdc, app.fontTitle)
	pSetTextColor.Call(hdc, app.th.text)
	// Индексы подсветки — в рунах; если в заголовке есть руны вне BMP, они не совпадут с UTF-16, тогда не подсвечиваем.
	if len(m.Hi) == 0 || len(title) != utf8.RuneCountInString(m.Item.Title) {
		app.text(hdc, title, x, ty, tw, app.px(20), textFlags)
	} else {
		// Подсвечиваем только совпавшие буквы: между ними рисуем обычный текст.
		cx, prev := x, 0
		for _, h := range m.Hi {
			i := int(h)
			if i < prev || i >= len(title) {
				continue
			}
			if i > prev {
				app.text(hdc, title[prev:i], cx, ty, tw, app.px(20), textFlags)
				cx += app.textWidth(hdc, title[prev:i])
			}
			pSetTextColor.Call(hdc, app.th.accent)
			app.text(hdc, title[i:i+1], cx, ty, tw, app.px(20), textFlags)
			cx += app.textWidth(hdc, title[i:i+1])
			pSetTextColor.Call(hdc, app.th.text)
			prev = i + 1
		}
		if prev < len(title) {
			app.text(hdc, title[prev:], cx, ty, tw, app.px(20), textFlags)
		}
	}
	pSelectObject.Call(hdc, app.fontSub)
	pSetTextColor.Call(hdc, app.th.dim)
	app.text(hdc, utf16.Encode([]rune(app.subtitle(m))), x, y+app.px(28), tw, app.px(16), textFlags)
	if m.Item.Kind == ItemControl {
		app.drawState(hdc, m, right, y, rh)
	}
}

func (app *app) subtitle(m *Match) string {
	if m.Item.Kind == ItemPage {
		return m.Item.Subtitle + " · " + m.Item.Category
	}
	return m.Item.Category + " · " + controls[m.Item.Index].Effect.pick(app.lang)
}

func (app *app) text(hdc uintptr, t []uint16, x, y, w, h int, flags uintptr) {
	if len(t) == 0 || w <= 0 {
		return
	}
	r := rect{int32(x), int32(y), int32(x + w), int32(y + h)}
	pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&t[0])), uintptr(len(t)), uintptr(unsafe.Pointer(&r)), flags)
}

func (app *app) textWidth(hdc uintptr, t []uint16) int {
	if len(t) == 0 {
		return 0
	}
	var sz size
	pGetTextExtentPoint32W.Call(hdc, uintptr(unsafe.Pointer(&t[0])), uintptr(len(t)), uintptr(unsafe.Pointer(&sz)))
	return int(sz.Cx)
}

func (app *app) drawState(hdc uintptr, m *Match, right, y, rh int) {
	c := &controls[m.Item.Index]
	st := app.states[m.Item.Index]
	label := app.s.Unset
	if st.Index >= 0 && st.Index < len(c.Options) {
		label = c.Options[st.Index].Label.pick(app.lang)
	}
	lw := app.px(96)
	pSelectObject.Call(hdc, app.fontSub)
	pSetTextColor.Call(hdc, app.th.text)
	app.text(hdc, utf16.Encode([]rune(label)), right-app.px(50)-lw, y+app.px(15), lw, app.px(20), textFlags|dtRight)
	if len(c.Options) == 2 {
		app.drawSwitch(hdc, right-app.px(44), y+(rh-app.px(20))/2, st.Index == 1)
	}
}

func (app *app) drawSwitch(hdc uintptr, x, y int, on bool) {
	tw, th := app.px(40), app.px(20)
	pSelectObject.Call(hdc, app.penNull)
	pSelectObject.Call(hdc, app.brushTrack)
	if on {
		pSelectObject.Call(hdc, app.brushAccent)
	}
	pRoundRect.Call(hdc, uintptr(x), uintptr(y), uintptr(x+tw), uintptr(y+th), uintptr(th), uintptr(th))
	k := app.px(12)
	gap := (th - k) / 2
	kx := x + gap
	if on {
		kx = x + tw - gap - k
	}
	pSelectObject.Call(hdc, app.brushKnob)
	pEllipse.Call(hdc, uintptr(kx), uintptr(y+gap), uintptr(kx+k), uintptr(y+gap+k))
}

func (app *app) drawScrollbar(hdc uintptr, top, listH int) {
	total, vis := len(app.results), app.visibleRows()
	if total <= vis {
		return
	}
	x := app.px(scrollW)
	th := listH * vis / total
	if th < app.px(24) {
		th = app.px(24)
	}
	ty := top + (listH-th)*app.scroll/(total-vis)
	r := rect{int32(app.cw - x), int32(ty), int32(app.cw), int32(ty + th)}
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), app.brushTrack)
}

func (app *app) drawStatus(hdc uintptr) {
	h := app.px(statusH)
	y := app.ch - h
	bar := rect{0, int32(y), int32(app.cw), int32(app.ch)}
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&bar)), app.brushEdit)
	pSelectObject.Call(hdc, app.fontStatus)
	pSetTextColor.Call(hdc, app.th.dim)
	app.text(hdc, utf16.Encode([]rune(app.detail())), app.px(padX), y, app.cw-app.px(270), h, textFlags)
	right := app.status
	if right == "" {
		right = app.hint
	}
	if right == "" {
		right = fmt.Sprintf(app.s.Count, len(app.results), len(pages)+len(controls))
	}
	pSetTextColor.Call(hdc, app.th.text)
	app.text(hdc, utf16.Encode([]rune(right)), app.cw-app.px(256), y, app.px(242), h, textFlags|dtRight)
}

func (app *app) detail() string {
	if app.sel < 0 || app.sel >= len(app.results) {
		return ""
	}
	m := app.results[app.sel]
	if m.Item.Kind == ItemPage {
		return fmt.Sprintf(app.s.EnterOpen, pages[m.Item.Index].URI)
	}
	c := &controls[m.Item.Index]
	v := ""
	if c.Value != "" {
		v = `\` + c.Value
	}
	return `HKCU\` + c.Key + v + " = " + app.states[m.Item.Index].Raw.pick(app.lang) + " · " + c.Effect.pick(app.lang)
}

func (app *app) captureShot() {
	pUpdateWindow.Call(app.hwnd)
	var wr rect
	pGetWindowRect.Call(app.hwnd, uintptr(unsafe.Pointer(&wr)))
	w, h := int(wr.Right-wr.Left), int(wr.Bottom-wr.Top)
	if w <= 0 || h <= 0 {
		w, h = app.cw, app.ch
	}
	hdc, _, _ := pGetDC.Call(app.hwnd)
	mem, _, _ := pCreateCompatibleDC.Call(hdc)
	bmp, _, _ := pCreateCompatibleBitmap.Call(hdc, uintptr(w), uintptr(h))
	old, _, _ := pSelectObject.Call(mem, bmp)
	pPrintWindow.Call(app.hwnd, mem, pwRenderFullContent)
	pSelectObject.Call(mem, old)
	bi := bitmapInfoHeader{
		BiSize:     uint32(unsafe.Sizeof(bitmapInfoHeader{})),
		BiWidth:    int32(w),
		BiHeight:   -int32(h),
		BiPlanes:   1,
		BiBitCount: 32,
	}
	buf := make([]byte, w*h*4)
	pGetDIBits.Call(mem, bmp, 0, uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bi)), 0)
	pDeleteObject.Call(bmp)
	pDeleteDC.Call(mem)
	pReleaseDC.Call(app.hwnd, hdc)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		img.Pix[i*4] = buf[i*4+2]
		img.Pix[i*4+1] = buf[i*4+1]
		img.Pix[i*4+2] = buf[i*4]
		img.Pix[i*4+3] = 255
	}
	if f, err := os.Create(app.shotPath); err == nil {
		_ = png.Encode(f, img)
		_ = f.Close()
	}
	pPostQuitMessage.Call(0)
}

// parseHotkey разбирает строку вида Ctrl+Alt+Space в модификаторы и код клавиши.
func parseHotkey(spec string) (uintptr, uintptr, bool) {
	var mods, vk uintptr
	for _, part := range strings.Split(spec, "+") {
		switch strings.ToLower(strings.TrimSpace(part)) {
		case "ctrl", "control":
			mods |= modControl
		case "alt":
			mods |= modAlt
		case "shift":
			mods |= modShift
		case "win":
			mods |= modWin
		case "space":
			vk = vkSpace
		default:
			p := strings.TrimSpace(part)
			if len(p) != 1 {
				return 0, 0, false
			}
			c := p[0]
			if c >= 'a' && c <= 'z' {
				c -= 32
			}
			if c < 'A' || c > 'Z' {
				return 0, 0, false
			}
			vk = uintptr(c)
		}
	}
	if vk == 0 {
		return 0, 0, false
	}
	return mods, vk, true
}
