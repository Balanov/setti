//go:build windows

// Copyright (C) 2026 Balanov (https://github.com/Balanov)
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

// newTestApp — окно без окна: состояние как после запуска, запись в реестр выключена.
func newTestApp(t *testing.T) *app {
	t.Helper()
	j, err := OpenJournal(t.TempDir() + `\journal.jsonl`)
	if err != nil {
		t.Fatal(err)
	}
	return &app{dpi: 96, cw: 744, ch: 521, lang: LangRU, s: stringsFor(LangRU), results: defaultResults(LangRU), states: RefreshStates(), journal: j, dryRun: true}
}

func packXY(x, y int) uintptr { return uintptr(uint16(x)) | uintptr(uint16(y))<<16 }

func wheel(delta int) uintptr { return uintptr(uint16(delta)) << 16 }

func TestDefaultResults(t *testing.T) {
	r := defaultResults(LangRU)
	if len(r) != len(pages)+len(controls) {
		t.Fatalf("получено %d элементов, ожидалось %d", len(r), len(pages)+len(controls))
	}
	for i := range controls {
		if r[i].Item.Kind != ItemControl || r[i].Item.Index != i {
			t.Fatalf("элемент %d: ожидался контрол %d", i, i)
		}
	}
	for i := range pages {
		m := r[len(controls)+i]
		if m.Item.Kind != ItemPage || m.Item.Index != i {
			t.Fatalf("элемент %d: ожидалась страница %d", len(controls)+i, i)
		}
	}
	if r[0].Hi != nil {
		t.Error("в стартовом списке не должно быть подсветки")
	}
}

func TestVisibleRows(t *testing.T) {
	a := newTestApp(t)
	if got := a.visibleRows(); got != 8 {
		t.Errorf("видимых строк: %d, ожидалось 8", got)
	}
	a.ch = 0
	if got := a.visibleRows(); got != 1 {
		t.Errorf("при нулевой высоте: %d, ожидалось 1", got)
	}
}

func TestMoveToAndWheel(t *testing.T) {
	a := newTestApp(t)
	last := len(a.results) - 1
	bottom := last - a.visibleRows() + 1
	a.moveTo(last)
	if a.sel != last || a.scroll != bottom {
		t.Fatalf("после перехода к концу: sel=%d scroll=%d", a.sel, a.scroll)
	}
	a.moveTo(0)
	if a.sel != 0 || a.scroll != 0 {
		t.Fatalf("после перехода к началу: sel=%d scroll=%d", a.sel, a.scroll)
	}
	a.moveTo(-5)
	if a.sel != 0 {
		t.Errorf("переход ниже нуля: sel=%d", a.sel)
	}
	a.moveTo(last + 100)
	if a.sel != last {
		t.Errorf("переход за конец: sel=%d", a.sel)
	}
	a.onWheel(wheel(-120))
	if a.scroll != bottom {
		t.Errorf("колесо вниз у конца: scroll=%d", a.scroll)
	}
	a.onWheel(wheel(120))
	a.onWheel(wheel(120))
	a.onWheel(wheel(120))
	if a.scroll != bottom-9 {
		t.Errorf("три прокрутки вверх: scroll=%d", a.scroll)
	}
}

func TestClickSelectAndToggle(t *testing.T) {
	a := newTestApp(t)
	rowY := a.px(searchH) + 2*a.px(rowH) + 5
	a.onClick(packXY(100, rowY), false)
	if a.sel != 2 {
		t.Fatalf("клик по третьей строке: sel=%d", a.sel)
	}
	if a.status != "" {
		t.Errorf("одиночный клик слева не должен менять состояние: %q", a.status)
	}
	x := a.cw - a.px(scrollW) - a.px(4) - a.px(20)
	a.onClick(packXY(x, rowY), false)
	if !strings.HasPrefix(a.status, "dry-run: ") {
		t.Fatalf("клик по переключателю: status=%q", a.status)
	}
	first := a.status
	a.onClick(packXY(x, rowY), true)
	if a.status != first {
		t.Errorf("двойной клик по переключателю переключил обратно: %q", a.status)
	}
	a.status = ""
	a.onClick(packXY(100, rowY), true)
	if !strings.HasPrefix(a.status, "dry-run: ") {
		t.Errorf("двойной клик слева: status=%q", a.status)
	}
	a.sel, a.status = 0, ""
	a.onClick(packXY(100, a.px(5)), false)
	a.onClick(packXY(100, a.ch-a.px(5)), false)
	a.onClick(packXY(a.cw+10, rowY), false)
	if a.sel != 0 || a.status != "" {
		t.Errorf("клик вне списка изменил состояние: sel=%d status=%q", a.sel, a.status)
	}
}

func TestActivateAndUndoDryRun(t *testing.T) {
	a := newTestApp(t)
	a.sel = 0
	a.activate()
	c := &controls[0]
	next := c.Options[(a.states[0].Index+1)%len(c.Options)].Label.pick(LangRU)
	if want := "dry-run: " + c.Name.RU + " → " + next; a.status != want {
		t.Errorf("activate: status=%q, ожидалось %q", a.status, want)
	}
	a.undo()
	if a.status != uiRU.DryRunUndo {
		t.Errorf("undo: status=%q", a.status)
	}
}

func TestDetail(t *testing.T) {
	a := newTestApp(t)
	a.sel = 0
	if d := a.detail(); !strings.HasPrefix(d, `HKCU\`) {
		t.Errorf("detail контрола: %q", d)
	}
	a.sel = len(controls)
	if d := a.detail(); !strings.Contains(d, pages[0].URI) {
		t.Errorf("detail страницы: %q", d)
	}
}

func TestParseHotkey(t *testing.T) {
	cases := []struct {
		spec string
		mods uintptr
		vk   uintptr
		ok   bool
	}{
		{"Ctrl+Alt+Space", modControl | modAlt, vkSpace, true},
		{"ctrl+shift+a", modControl | modShift, 'A', true},
		{"Win+Q", modWin, 'Q', true},
		{"Alt", 0, 0, false},
		{"Ctrl+1", 0, 0, false},
		{"", 0, 0, false},
	}
	for _, c := range cases {
		mods, vk, ok := parseHotkey(c.spec)
		if ok != c.ok || (ok && (mods != c.mods || vk != c.vk)) {
			t.Errorf("%q: mods=%d vk=%d ok=%v", c.spec, mods, vk, ok)
		}
	}
}

// TestWindowApplyAndUndo прогоняет тот же путь, что и окно: activate → запись в реестр, undo → возврат.
func TestWindowApplyAndUndo(t *testing.T) {
	if os.Getenv("SETTI_TEST_WRITE") != "1" {
		t.Skip("запись в реестр только при SETTI_TEST_WRITE=1")
	}
	idx := -1
	for i := range controls {
		if len(controls[i].Options) == 2 && controls[i].Kind == KindDword {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Skip("нет подходящего контрола")
	}
	c := &controls[idx]
	before, err := ReadControl(c)
	if err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t)
	a.dryRun = false
	a.sel = idx
	a.activate()
	if !strings.HasPrefix(a.status, uiRU.Changed) {
		t.Fatalf("activate: status=%q", a.status)
	}
	after, err := ReadControl(c)
	if err != nil {
		t.Fatal(err)
	}
	if want := (before.Index + 1) % 2; after.Index != want {
		t.Fatalf("после activate: индекс %d, ожидался %d", after.Index, want)
	}
	a.undo()
	if !strings.HasPrefix(a.status, uiRU.Undone) {
		t.Fatalf("undo: status=%q", a.status)
	}
	restored, err := ReadControl(c)
	if err != nil {
		t.Fatal(err)
	}
	if restored != before {
		t.Fatalf("состояние не восстановлено: было %+v, стало %+v", before, restored)
	}
	a.undo()
	if a.status != uiRU.NothingToUndo {
		t.Errorf("повторная отмена: status=%q", a.status)
	}
}

func TestParseTheme(t *testing.T) {
	cases := []struct {
		in   string
		want themeMode
		ok   bool
	}{
		{"auto", themeAuto, true},
		{"light", themeLight, true},
		{"dark", themeDark, true},
		{"Dark", themeDark, true},
		{"blue", themeAuto, false},
		{"", themeAuto, false},
	}
	for _, c := range cases {
		got, ok := parseTheme(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("parseTheme(%q) = %v, %v; ожидалось %v, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestThemeModeForcesDark(t *testing.T) {
	a := newTestApp(t)
	a.themeMode = themeLight
	a.initTheme()
	if a.dark {
		t.Error("light: тема должна быть светлой")
	}
	a.themeMode = themeDark
	a.initTheme()
	if !a.dark {
		t.Error("dark: тема должна быть тёмной")
	}
}

func TestEnglishStatus(t *testing.T) {
	a := newTestApp(t)
	a.lang, a.s = LangEN, stringsFor(LangEN)
	a.results = defaultResults(LangEN)
	a.sel = len(controls) // первая страница
	if d := a.detail(); d != fmt.Sprintf(uiEN.EnterOpen, pages[0].URI) {
		t.Errorf("detail страницы=%q", d)
	}
	a.sel = 0
	a.activate()
	if !strings.HasPrefix(a.status, "dry-run: "+controls[0].Name.EN+" → ") {
		t.Errorf("dry-run: status=%q", a.status)
	}
	if d := a.detail(); !strings.HasPrefix(d, `HKCU\`) || !strings.Contains(d, controls[0].Effect.EN) {
		t.Errorf("detail контрола=%q", d)
	}
}

func TestLoadAppIcon(t *testing.T) {
	hInst, _, _ := pGetModuleHandleW.Call(0)
	if loadAppIcon(hInst) == 0 {
		t.Error("иконка окна не загрузилась")
	}
}

func TestAppIconResource(t *testing.T) {
	hInst, _, _ := pGetModuleHandleW.Call(0)
	if h, _, _ := pLoadIconW.Call(hInst, 1); h == 0 {
		t.Error("ресурс иконки (ID 1) не найден в исполняемом файле")
	}
}

func TestPrintJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := printJSON(&buf, LangEN); err != nil {
		t.Fatal(err)
	}
	var got []catalogEntry
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != len(pages) {
		t.Fatalf("got %d entries, want %d", len(got), len(pages))
	}
	for i, e := range got {
		if e.ID == "" || e.Title == "" || e.Path != pages[i].URI {
			t.Fatalf("entry %d incomplete or wrong: %+v", i, e)
		}
	}
}
