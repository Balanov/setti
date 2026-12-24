# Setti polish (v0.2.0) — план реализации

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Выпустить `v0.2.0`: встроенная иконка вместо системной заглушки, английский интерфейс (`--lang ru|en|auto`), флаг `--theme` для снимков, снимки EN/RU × светлая/тёмная, переоформленные README на двух языках с перемеренными числами.

**Architecture:** Плоский `package main`, как сейчас. Все строки, которые видит пользователь, становятся двуязычными: `Text{RU, EN}` в каталоге и состояниях, таблица `uiStrings` для окна и флагов. Язык определяется один раз при запуске и передаётся параметром в `NewIndex`, `defaultResults`, `printList`; глобального состояния нет. Иконка: `tools/mkicon` собирает `setti.ico` и уменьшенную копию PNG, `go-winres` упаковывает `.ico` в `rsrc_windows_amd64.syso`, окно берёт иконку из ресурса `ID 1`.

**Tech Stack:** Go 1.27.5, `golang.org/x/sys v0.50.0`, Win32 (user32, gdi32, kernel32, shell32, uxtheme, dwmapi). Инструменты иконки: собственный `tools/mkicon` (только стандартная библиотека) и `go run github.com/tc-hib/go-winres@v0.3.3` (запускается как инструмент, в `go.mod` не попадает). Сборка: `go build -ldflags="-H=windowsgui -s -w" -o setti.exe .`.

## Global Constraints

- Спецификация: `docs/superpowers/specs/2026-12-23-setti-polish-design.md`; план её не расширяет.
- Вне области: манифест приложения, изменения поиска, переключателей, журнала, хоткея и состава каталога. `winres.json` не создаётся, версия в ресурсы не пишется.
- На машине пользователя — только чтение. Тесты записи в реестр выполняются только при `SETTI_TEST_WRITE=1` (CI); локально пропускаются. Тесты не открывают «Параметры» и не запускают посторонних процессов.
- Никакого синтетического ввода (клавиши, мышь) на рабочем столе пользователя.
- Сгенерированную иконку нельзя смотреть глазами и править кодом (правило `image-generation`): только механическая упаковка и механические проверки (размеры, число записей, доля непрозрачных пикселей).
- В README только измеренные числа с методом и числом прогонов; после изменений бинарника числа перемеряются харнессом `bench/cold-start.ps1`, `setti.exe --bench` и `go test -bench`.
- Каждый файл Go начинается с двух строк: `// Copyright (C) 2026 Balanov (https://github.com/Balanov)` и `// SPDX-License-Identifier: AGPL-3.0-or-later`.
- Файлы в `.github/workflows/` не меняются. Публикация — только на `github.com/Balanov/setti`, перед загрузкой показать пользователю точное содержимое и дождаться подтверждения.
- Удаление файлов — только верхнеуровневой командой `rm`; `Remove-Item` не использовать.
- Комментарии в коде — на русском, как в существующих файлах.

---

### Task 1: i18n-ядро — язык, двуязычные строки, таблица интерфейса

**Files:**
- Create: `i18n.go`
- Create: `i18n_test.go`
- Modify: `win32.go` (добавить `pGetUserDefaultUILanguage` и `systemLangID`)

**Interfaces:**
- Consumes: ничего.
- Produces: `type Lang uint8` (`LangRU`, `LangEN`), `func (l Lang) String() string`, `func otherLang(l Lang) Lang`; `type Text struct{ RU, EN string }`, `func (t Text) pick(l Lang) string`, `func (t Text) both() string`, `func plain(s string) Text`; `type uiStrings struct{...}`, `var uiRU, uiEN uiStrings`, `func stringsFor(l Lang) *uiStrings`; `func langOf(sysLangID uint16) Lang`, `func resolveLang(flagValue string, sysLangID uint16) (Lang, bool)`, `func langFromArgs(args []string, sysLangID uint16) Lang`; `func systemLangID() uint16`.

- [ ] **Step 1: Написать падающие тесты**

```go
// FILE i18n_test.go
// Copyright (C) 2026 Balanov (https://github.com/Balanov)
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestResolveLang(t *testing.T) {
	cases := []struct {
		flag string
		sys  uint16
		want Lang
		ok   bool
	}{
		{"auto", 0x0409, LangEN, true}, // en-US
		{"auto", 0x0809, LangEN, true}, // en-GB
		{"auto", 0x0419, LangRU, true}, // ru-RU
		{"auto", 0x0407, LangRU, true}, // de-DE: не английский — русский
		{"ru", 0x0409, LangRU, true},
		{"en", 0x0419, LangEN, true},
		{"EN", 0x0419, LangEN, true},
		{"de", 0x0409, LangRU, false},
		{"", 0x0409, LangRU, false},
	}
	for _, c := range cases {
		got, ok := resolveLang(c.flag, c.sys)
		if got != c.want || ok != c.ok {
			t.Errorf("resolveLang(%q, %#x) = %v, %v; ожидалось %v, %v", c.flag, c.sys, got, ok, c.want, c.ok)
		}
	}
}

func TestLangFromArgs(t *testing.T) {
	const en, ru = 0x0409, 0x0419
	cases := []struct {
		args []string
		sys  uint16
		want Lang
	}{
		{nil, en, LangEN},
		{nil, ru, LangRU},
		{[]string{"--lang=en"}, ru, LangEN},
		{[]string{"-lang=ru"}, en, LangRU},
		{[]string{"--lang", "en"}, ru, LangEN},
		{[]string{"-lang", "ru"}, en, LangRU},
		{[]string{"--no-hotkey", "--lang", "en"}, ru, LangEN},
		{[]string{"--lang=de"}, en, LangEN}, // неизвестное значение: язык системы, ошибку выдаст flag.Parse
		{[]string{"--lang"}, en, LangEN},
	}
	for _, c := range cases {
		if got := langFromArgs(c.args, c.sys); got != c.want {
			t.Errorf("langFromArgs(%q, %#x) = %v; ожидалось %v", c.args, c.sys, got, c.want)
		}
	}
}

func TestText(t *testing.T) {
	x := Text{RU: "Выкл", EN: "Off"}
	if x.pick(LangRU) != "Выкл" || x.pick(LangEN) != "Off" {
		t.Errorf("pick: %q %q", x.pick(LangRU), x.pick(LangEN))
	}
	if x.both() != "Выкл Off" {
		t.Errorf("both: %q", x.both())
	}
	if plain("42") != (Text{RU: "42", EN: "42"}) {
		t.Errorf("plain: %+v", plain("42"))
	}
	if otherLang(LangRU) != LangEN || otherLang(LangEN) != LangRU {
		t.Error("otherLang")
	}
	if LangRU.String() != "ru" || LangEN.String() != "en" {
		t.Error("Lang.String")
	}
}

func TestStringsComplete(t *testing.T) {
	for name, s := range map[string]uiStrings{"ru": uiRU, "en": uiEN} {
		v := reflect.ValueOf(s)
		for i := 0; i < v.NumField(); i++ {
			if v.Field(i).String() == "" {
				t.Errorf("%s: пустая строка %s", name, v.Type().Field(i).Name)
			}
		}
	}
}

func TestStringsVerbs(t *testing.T) {
	a, b := reflect.ValueOf(uiRU), reflect.ValueOf(uiEN)
	for i := 0; i < a.NumField(); i++ {
		va, vb := a.Field(i).String(), b.Field(i).String()
		if strings.Count(va, "%") != strings.Count(vb, "%") {
			t.Errorf("%s: разное число подстановок: %q / %q", a.Type().Field(i).Name, va, vb)
		}
	}
}

func TestStringsFor(t *testing.T) {
	if stringsFor(LangRU) != &uiRU || stringsFor(LangEN) != &uiEN {
		t.Error("stringsFor")
	}
}
```

- [ ] **Step 2: Запустить тесты и убедиться, что они падают**

Run: `go test ./... -run 'TestResolveLang|TestLangFromArgs|TestText|TestStrings' -v`
Expected: FAIL — `undefined: resolveLang` (и остальные).

- [ ] **Step 3: Реализовать `i18n.go`**

```go
// FILE i18n.go
// Copyright (C) 2026 Balanov (https://github.com/Balanov)
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import "strings"

// Lang — язык интерфейса.
type Lang uint8

const (
	LangRU Lang = iota
	LangEN
)

func (l Lang) String() string {
	if l == LangEN {
		return "en"
	}
	return "ru"
}

// otherLang — второй язык: он показывается подписью и тоже ищется.
func otherLang(l Lang) Lang {
	if l == LangEN {
		return LangRU
	}
	return LangEN
}

// Text — строка на двух языках.
type Text struct{ RU, EN string }

// pick возвращает строку на языке l.
func (t Text) pick(l Lang) string {
	if l == LangEN {
		return t.EN
	}
	return t.RU
}

// both склеивает обе строки через пробел: поле поиска, которое ищется на любом языке.
func (t Text) both() string { return t.RU + " " + t.EN }

// plain — строка, одинаковая на обоих языках: числа и значения реестра.
func plain(s string) Text { return Text{RU: s, EN: s} }

// uiStrings — строки интерфейса на одном языке. Строки с %s и %d форматируются через fmt.Sprintf.
type uiStrings struct {
	Title         string
	Cue           string
	Opened        string
	Changed       string
	ChangedHint   string
	Undone        string
	NothingToUndo string
	UndoError     string
	Error         string
	Hotkey        string
	HotkeyBusy    string
	HotkeyParse   string
	Count         string
	EnterOpen     string
	Unset         string
	DryRunUndo    string
	NoValue       string
	KeyExists     string
	ReadError     string
	RegisterFail  string
	CreateFail    string
	BadLang       string
	BadTheme      string
	FlagList      string
	FlagBench     string
	FlagShot      string
	FlagShotQuery string
	FlagHotkey    string
	FlagNoHotkey  string
	FlagJournal   string
	FlagDryRun    string
	FlagLang      string
	FlagTheme     string
}

var uiRU = uiStrings{
	Title:         "Setti — настройки Windows",
	Cue:           "Поиск настроек…",
	Opened:        "Открыто: ",
	Changed:       "Изменено: ",
	ChangedHint:   " · Ctrl+Z — отменить",
	Undone:        "Отменено: ",
	NothingToUndo: "Отменять нечего",
	UndoError:     "Ошибка отмены: ",
	Error:         "Ошибка: ",
	Hotkey:        "Хоткей: ",
	HotkeyBusy:    "Хоткей %s занят другим приложением",
	HotkeyParse:   "Не удалось разобрать хоткей %s",
	Count:         "%d из %d",
	EnterOpen:     "Enter — открыть %s",
	Unset:         "не задано",
	DryRunUndo:    "dry-run: отмена не выполняется",
	NoValue:       "нет значения",
	KeyExists:     "ключ существует",
	ReadError:     "ошибка: ",
	RegisterFail:  "setti: не удалось зарегистрировать класс окна",
	CreateFail:    "setti: не удалось создать окно",
	BadLang:       "setti: неизвестный язык %q (нужен ru, en или auto)",
	BadTheme:      "setti: неизвестная тема %q (нужна auto, light или dark)",
	FlagList:      "напечатать каталог и выйти",
	FlagBench:     "напечатать замеры и выйти",
	FlagShot:      "сохранить снимок окна в PNG и выйти",
	FlagShotQuery: "запрос для снимка",
	FlagHotkey:    "хоткей вызова, например Ctrl+Alt+Space",
	FlagNoHotkey:  "не регистрировать хоткей",
	FlagJournal:   "путь журнала",
	FlagDryRun:    "не писать в реестр и журнал",
	FlagLang:      "язык интерфейса: ru, en или auto",
	FlagTheme:     "тема окна: auto, light или dark",
}

var uiEN = uiStrings{
	Title:         "Setti — Windows settings",
	Cue:           "Search settings…",
	Opened:        "Opened: ",
	Changed:       "Changed: ",
	ChangedHint:   " · Ctrl+Z to undo",
	Undone:        "Undone: ",
	NothingToUndo: "Nothing to undo",
	UndoError:     "Undo failed: ",
	Error:         "Error: ",
	Hotkey:        "Hotkey: ",
	HotkeyBusy:    "Hotkey %s is already used by another application",
	HotkeyParse:   "Cannot parse hotkey %s",
	Count:         "%d of %d",
	EnterOpen:     "Enter — open %s",
	Unset:         "not set",
	DryRunUndo:    "dry-run: undo is not performed",
	NoValue:       "no value",
	KeyExists:     "key exists",
	ReadError:     "error: ",
	RegisterFail:  "setti: cannot register the window class",
	CreateFail:    "setti: cannot create the window",
	BadLang:       "setti: unknown language %q (expected ru, en or auto)",
	BadTheme:      "setti: unknown theme %q (expected auto, light or dark)",
	FlagList:      "print the catalogue and exit",
	FlagBench:     "print benchmarks and exit",
	FlagShot:      "save a PNG capture of the window and exit",
	FlagShotQuery: "query for the capture",
	FlagHotkey:    "show hotkey, for example Ctrl+Alt+Space",
	FlagNoHotkey:  "do not register the hotkey",
	FlagJournal:   "journal path",
	FlagDryRun:    "do not write to the registry or the journal",
	FlagLang:      "interface language: ru, en or auto",
	FlagTheme:     "window theme: auto, light or dark",
}

func stringsFor(l Lang) *uiStrings {
	if l == LangEN {
		return &uiEN
	}
	return &uiRU
}

// langOf — язык интерфейса по LANGID системы: английская Windows — английский, любая другая — русский.
func langOf(sysLangID uint16) Lang {
	if sysLangID&0x3FF == 0x09 { // LANG_ENGLISH
		return LangEN
	}
	return LangRU
}

// resolveLang — язык интерфейса по флагу --lang и языку системы. Второй результат false — неизвестное значение флага.
func resolveLang(flagValue string, sysLangID uint16) (Lang, bool) {
	switch strings.ToLower(flagValue) {
	case "ru":
		return LangRU, true
	case "en":
		return LangEN, true
	case "auto":
		return langOf(sysLangID), true
	}
	return LangRU, false
}

// langFromArgs — язык по аргументам командной строки до разбора флагов: справка и ошибки flag печатаются
// на выбранном языке. Неизвестное значение --lang игнорируется: о нём сообщит flag.Parse.
func langFromArgs(args []string, sysLangID uint16) Lang {
	for i, a := range args {
		var v string
		switch {
		case strings.HasPrefix(a, "--lang="):
			v = a[len("--lang="):]
		case strings.HasPrefix(a, "-lang="):
			v = a[len("-lang="):]
		case a == "--lang" || a == "-lang":
			if i+1 < len(args) {
				v = args[i+1]
			}
		default:
			continue
		}
		if l, ok := resolveLang(v, sysLangID); ok {
			return l
		}
	}
	return langOf(sysLangID)
}
```

- [ ] **Step 4: Добавить `systemLangID` в `win32.go`**

В блок `var (` с `kernel32` добавить строку:

```go
	pGetUserDefaultUILanguage = kernel32.NewProc("GetUserDefaultUILanguage")
```

В конец файла добавить:

```go
// systemLangID — LANGID языка интерфейса пользователя.
func systemLangID() uint16 {
	r, _, _ := pGetUserDefaultUILanguage.Call()
	return uint16(r)
}
```

- [ ] **Step 5: Запустить тесты**

Run: `go test ./... -run 'TestResolveLang|TestLangFromArgs|TestText|TestStrings' -v`
Expected: PASS (6 тестов).

- [ ] **Step 6: Коммит**

```powershell
git add i18n.go i18n_test.go win32.go
git commit -m "feat: language core, bilingual strings and interface tables"
```

---

### Task 2: Данные на двух языках — каталог, индекс, состояния

Пакет плоский, поэтому смена типов каталога ломает сборку `main.go` и `main_test.go`. В этой задаче меняются данные и все места вызова (механически, с русским языком), чтобы тесты оставались зелёными; локализация окна и флаги — в Task 3.

**Files:**
- Modify: `catalog.go`, `catalog_test.go`
- Modify: `search.go`, `search_test.go`
- Modify: `controls.go`, `controls_test.go`
- Modify: `main.go`, `main_test.go` (только места вызова)

**Interfaces:**
- Consumes: `Text`, `Lang`, `pick`, `both`, `plain`, `otherLang`, `uiRU`, `uiEN` из Task 1.
- Produces: `type Page struct{ URI string; Name Text; Keywords string; Category Text }`; `type Option struct{ Label Text; Num uint64; Str string }`; `type Control struct{ ID string; Name Text; Category Text; Keywords, Key, Value string; Kind Kind; Options []Option; Default int; Notify Notify; Effect Text }`; `func categoryOf(uri string) Text`; `type Index struct{ items []Item; lang Lang }`; `func NewIndex(pages []Page, controls []Control, l Lang) *Index`; `func defaultResults(l Lang) []Match`; `type State struct{ Index int; Present bool; Raw Text }` (сигнатуры `ReadControl` и `RefreshStates` прежние).

- [ ] **Step 1: Обновить тесты (падающие)**

`catalog_test.go` — четыре замены и два новых теста:

```go
// TestPages: было
//		if p.RU == "" || p.EN == "" || p.Category == "" {
//			t.Errorf("пустое поле у %q: %+v", p.URI, p)
//		}
// стало
		if p.Name.RU == "" || p.Name.EN == "" || p.Category.RU == "" || p.Category.EN == "" {
			t.Errorf("пустое поле у %q: %+v", p.URI, p)
		}
```

```go
// TestPages: было
//				if p.RU != ru {
//					t.Errorf("%s: RU %q, ожидалось %q", uri, p.RU, ru)
//				}
// стало
				if p.Name.RU != ru {
					t.Errorf("%s: RU %q, ожидалось %q", uri, p.Name.RU, ru)
				}
```

```go
// TestControls: было
//		if c.RU == "" || c.EN == "" || c.Effect == "" || c.Key == "" {
//			t.Errorf("пустое поле у %q", c.ID)
//		}
// стало
		if c.Name.RU == "" || c.Name.EN == "" || c.Effect.RU == "" || c.Effect.EN == "" ||
			c.Category.RU == "" || c.Category.EN == "" || c.Key == "" {
			t.Errorf("пустое поле у %q", c.ID)
		}
```

```go
// TestControls: было
//			if o.Label == "" {
//				t.Errorf("у %q пустая подпись варианта", c.ID)
//			}
// стало
			if o.Label.RU == "" || o.Label.EN == "" {
				t.Errorf("у %q пустая подпись варианта", c.ID)
			}
```

В `TestCategoryOf` заменить условие: `if got := categoryOf(uri); got != want {` → `if got := categoryOf(uri).RU; got != want {`. Добавить в конец файла:

```go
func TestCategoryEnglish(t *testing.T) {
	for uri, want := range map[string]string{
		"ms-settings:network-wifi":     "Network & Internet",
		"ms-settings:privacy-location": "Privacy & security",
		"ms-settings:display":          "System",
		"ms-settings:windowsupdate":    "Update & Security",
		"ms-settings:signinoptions":    "Accounts",
		"ms-settings:appsfeatures":     "Apps",
		"ms-settings:nomatch":          "Other",
	} {
		if got := categoryOf(uri).EN; got != want {
			t.Errorf("%s: EN %q, ожидалось %q", uri, got, want)
		}
	}
}

func TestControlsEnglish(t *testing.T) {
	want := map[string]string{
		"theme.apps":      "Apps theme",
		"explorer.ext":    "File name extensions",
		"taskbar.search":  "Search on taskbar",
		"system.gamemode": "Game mode",
	}
	for _, c := range controls {
		if w, ok := want[c.ID]; ok && c.Name.EN != w {
			t.Errorf("%s: EN %q, ожидалось %q", c.ID, c.Name.EN, w)
		}
	}
}
```

`search_test.go` — во всех вызовах `NewIndex(pages, controls)` добавить `LangRU` (запросы и ожидаемые заголовки в этих тестах русские). Заменить бенчмарк и добавить тесты:

```go
func BenchmarkSearch(b *testing.B) {
	queries := []string{"тема", "bluetooth", "сеть", "экран", "буфер", "панель задач", "дисплй", "ms settings display"}
	for _, l := range []Lang{LangRU, LangEN} {
		b.Run(l.String(), func(b *testing.B) {
			ix := NewIndex(pages, controls, l)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				ix.Search(queries[i%len(queries)])
			}
		})
	}
}

func TestIndexEnglish(t *testing.T) {
	ix := NewIndex(pages, controls, LangEN)
	// В каталоге две страницы с английским названием «Display» (основная и «Специальные возможности»),
	// поэтому проверяется наличие и заголовок, а не первое место.
	m := ix.Search("display")
	found := false
	for _, x := range m {
		if x.Item.Kind != ItemPage || pages[x.Item.Index].URI != "ms-settings:display" {
			continue
		}
		found = true
		if x.Item.Title != "Display" {
			t.Errorf("заголовок в английском индексе: %q", x.Item.Title)
		}
		if len(x.Hi) != len([]rune("display")) {
			t.Errorf("нет подсветки: %+v", x)
		}
	}
	if !found {
		t.Error("страница display не найдена в английском индексе")
	}
	// Русский запрос находит то же самое в английском интерфейсе.
	if !hasURI(ix.Search("дисплей"), "ms-settings:display") {
		t.Error("русский запрос не нашёл display в английском индексе")
	}
	if !hasControl(ix.Search("тёмная тема"), "theme.apps") {
		t.Error("русский запрос не нашёл контрол темы в английском индексе")
	}
}

func TestSearchCategoryBothLanguages(t *testing.T) {
	for _, l := range []Lang{LangRU, LangEN} {
		ix := NewIndex(pages, controls, l)
		if !hasURI(ix.Search("система"), "ms-settings:display") {
			t.Errorf("%v: категория «Система» не найдена", l)
		}
		if !hasURI(ix.Search("system"), "ms-settings:display") {
			t.Errorf("%v: категория «System» не найдена", l)
		}
	}
}

func TestDefaultResultsEnglish(t *testing.T) {
	r := defaultResults(LangEN)
	if len(r) != len(pages)+len(controls) {
		t.Fatalf("получено %d элементов, ожидалось %d", len(r), len(pages)+len(controls))
	}
	if r[0].Item.Title != controls[0].Name.EN {
		t.Errorf("заголовок контрола: %q", r[0].Item.Title)
	}
	if r[0].Item.Subtitle != controls[0].Name.RU {
		t.Errorf("подпись контрола: %q", r[0].Item.Subtitle)
	}
	if r[0].Item.Category != controls[0].Category.EN {
		t.Errorf("категория контрола: %q", r[0].Item.Category)
	}
	p := r[len(controls)]
	if p.Item.Title != pages[0].Name.EN || p.Item.Subtitle != pages[0].Name.RU || p.Item.Category != pages[0].Category.EN {
		t.Errorf("страница: %+v", p.Item)
	}
}
```

`controls_test.go`:

```go
// TestReadControls: было
//		if st.Raw == "" {
//			t.Errorf("%s: пустой Raw", c.ID)
//		}
// стало
		if st.Raw.RU == "" || st.Raw.EN == "" {
			t.Errorf("%s: пустой Raw: %+v", c.ID, st.Raw)
		}
```

```go
// TestWriteUndoRoundTrip: было
//		return &Control{ID: id, Key: base + `\` + id, Value: val, Kind: kind, Options: opts, Default: 0, Effect: "тест"}
//	}
//	dw := mk("dw", "V", KindDword, []Option{{Label: "0", Num: 0}, {Label: "1", Num: 1}})
//	st := mk("st", "V", KindString, []Option{{Label: "off", Str: "0"}, {Label: "on", Str: "1"}})
//	ky := mk("ky", "", KindKeyExists, []Option{{Label: "нет"}, {Label: "есть"}})
// стало
		return &Control{ID: id, Key: base + `\` + id, Value: val, Kind: kind, Options: opts, Default: 0, Effect: plain("test")}
	}
	dw := mk("dw", "V", KindDword, []Option{{Label: plain("0"), Num: 0}, {Label: plain("1"), Num: 1}})
	st := mk("st", "V", KindString, []Option{{Label: plain("off"), Str: "0"}, {Label: plain("on"), Str: "1"}})
	ky := mk("ky", "", KindKeyExists, []Option{{Label: plain("no")}, {Label: plain("yes")}})
```

`main_test.go` — три замены:

```go
// newTestApp: было
//	return &app{dpi: 96, cw: 744, ch: 521, results: defaultResults(), states: RefreshStates(), journal: j, dryRun: true}
// стало
	return &app{dpi: 96, cw: 744, ch: 521, results: defaultResults(LangRU), states: RefreshStates(), journal: j, dryRun: true}
```

```go
// TestDefaultResults: было
//	r := defaultResults()
// стало
	r := defaultResults(LangRU)
```

```go
// TestActivateAndUndoDryRun: было
//	next := c.Options[(a.states[0].Index+1)%len(c.Options)].Label
//	if want := "dry-run: " + c.RU + " → " + next; a.status != want {
// стало
	next := c.Options[(a.states[0].Index+1)%len(c.Options)].Label.RU
	if want := "dry-run: " + c.Name.RU + " → " + next; a.status != want {
```

- [ ] **Step 2: Запустить тесты и убедиться, что они падают**

Run: `go vet ./...`
Expected: ошибки компиляции — `p.Name undefined`, `categoryOf(uri).RU undefined`, `st.Raw.RU undefined`, `too many arguments in call to NewIndex`.

- [ ] **Step 3: Перевести типы каталога на `Text`**

```go
// Page — встроенная страница «Параметров».
type Page struct {
	URI      string
	Name     Text
	Keywords string
	Category Text
}

// Option — вариант значения контрола.
type Option struct {
	Label Text
	Num   uint64
	Str   string
}

// Control — нативный переключатель настройки (только HKCU).
type Control struct {
	ID       string
	Name     Text
	Category Text
	Keywords string
	Key      string // путь относительно HKCU
	Value    string // имя значения; пусто — значение по умолчанию
	Kind     Kind
	Options  []Option
	Default  int // индекс варианта, когда значение отсутствует; -1 — неизвестно
	Notify   Notify
	Effect   Text // когда изменение вступает в силу
}
```

В `loadPages` разбор строки TSV становится таким:

```go
		p := Page{URI: f[0], Name: Text{RU: f[2], EN: f[1]}}
```

- [ ] **Step 4: Категории страниц на двух языках**

Перед `categoryRules` объявить категории и заменить в каждом правиле строковое имя на переменную по таблице. `categoryOf` возвращает `Text`; «Прочее» становится `catOther`. Порядок правил не меняется.

| Русское имя | Переменная | Английское имя |
|---|---|---|
| Система | `catSystem` | System |
| Игры | `catGaming` | Gaming |
| Смешанная реальность | `catMixedReality` | Mixed reality |
| Сеть и Интернет | `catNetwork` | Network & Internet |
| Конфиденциальность | `catPrivacy` | Privacy & security |
| Персонализация | `catPersonalization` | Personalization |
| Специальные возможности | `catAccessibility` | Accessibility |
| Устройства | `catDevices` | Devices |
| Приложения | `catApps` | Apps |
| Поиск | `catSearch` | Search |
| Обновление и безопасность | `catUpdate` | Update & Security |
| Время и язык | `catTime` | Time & language |
| Учётные записи | `catAccounts` | Accounts |
| О системе | `catAbout` | About |
| Дополнительно | `catExtras` | Extras |
| Прочее | `catOther` | Other |

```go
var (
	catSystem          = Text{"Система", "System"}
	catGaming          = Text{"Игры", "Gaming"}
	catMixedReality    = Text{"Смешанная реальность", "Mixed reality"}
	catNetwork         = Text{"Сеть и Интернет", "Network & Internet"}
	catPrivacy         = Text{"Конфиденциальность", "Privacy & security"}
	catPersonalization = Text{"Персонализация", "Personalization"}
	catAccessibility   = Text{"Специальные возможности", "Accessibility"}
	catDevices         = Text{"Устройства", "Devices"}
	catApps            = Text{"Приложения", "Apps"}
	catSearch          = Text{"Поиск", "Search"}
	catUpdate          = Text{"Обновление и безопасность", "Update & Security"}
	catTime            = Text{"Время и язык", "Time & language"}
	catAccounts        = Text{"Учётные записи", "Accounts"}
	catAbout           = Text{"О системе", "About"}
	catExtras          = Text{"Дополнительно", "Extras"}
	catOther           = Text{"Прочее", "Other"}
)

// categoryOf возвращает категорию страницы по префиксу URI; выигрывает первое совпадение.
func categoryOf(uri string) Text {
	s := strings.TrimPrefix(uri, "ms-settings:")
	for _, r := range categoryRules {
		if strings.HasPrefix(s, r.prefix) {
			return r.name
		}
	}
	return catOther
}

var categoryRules = []struct {
	prefix string
	name   Text
}{
	{"apps-volume", catSystem},
	{"quietmomentsgame", catGaming},
	{"privacy-holographic", catMixedReality},
	{"network", catNetwork},
	// … остальные правила в прежнем порядке, имя заменено по таблице …
	{"extras", catExtras},
}
```

- [ ] **Step 5: Контролы на двух языках**

```go
func loadControls() []Control {
	const adv = `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced`
	const pers = `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`
	restart := Text{"после перезапуска Проводника", "after Explorer restart"}
	now := Text{"сразу", "immediately"}
	newWindows := Text{"для новых окон", "for new windows"}
	onoff := []Option{{Label: Text{"Выкл", "Off"}, Num: 0}, {Label: Text{"Вкл", "On"}, Num: 1}}
	catAppearance := Text{"Оформление", "Appearance"}
	catExplorer := Text{"Проводник", "File Explorer"}
	catTaskbar := Text{"Панель задач", "Taskbar"}
	catSystemCtl := Text{"Система", "System"}
	return []Control{
		{ID: "theme.apps", Name: Text{"Тема приложений", "Apps theme"}, Category: catAppearance,
			Keywords: "тёмная тема темная ночная dark theme оформление",
			Key:      pers, Value: "AppsUseLightTheme", Kind: KindDword, Default: 1, Notify: NotifyTheme, Effect: now,
			Options: []Option{{Label: Text{"Тёмная", "Dark"}, Num: 0}, {Label: Text{"Светлая", "Light"}, Num: 1}}},
		{ID: "theme.system", Name: Text{"Тема системы", "System theme"}, Category: catAppearance,
			Keywords: "тёмная тема темная ночная dark theme панель задач пуск",
			Key:      pers, Value: "SystemUsesLightTheme", Kind: KindDword, Default: 1, Notify: NotifyTheme, Effect: now,
			Options: []Option{{Label: Text{"Тёмная", "Dark"}, Num: 0}, {Label: Text{"Светлая", "Light"}, Num: 1}}},
		// … остальные 23 контрола в прежнем порядке …
	}
}
```

Подписи вариантов (каждую `Label: "…"` заменить на `Label: Text{"…", "…"}`):

| Русская подпись | Английская подпись |
|---|---|
| Выкл | Off |
| Вкл | On |
| Тёмная | Dark |
| Светлая | Light |
| Показаны | Shown |
| Скрыты | Hidden |
| Разрешить | Allowed |
| Запретить | Disallowed |
| Главная | Home |
| Этот компьютер | This PC |
| Слева | Left |
| По центру | Center |
| Скрыт | Hidden |
| Значок | Icon |
| Поле | Box |
| Значок с подписью | Icon with label |
| Новое меню | New menu |
| Классическое меню | Classic menu |

Эффекты: `Effect: "сразу"` → `Effect: now`; `Effect: restart` (переменная-строка) → `Effect: restart` (переменная `Text`); `Effect: "для новых окон"` → `Effect: newWindows`. Поля `RU: "…"`, `EN: "…"` у контролов сливаются в `Name: Text{"…", "…"}`. Категории: «Оформление» → `catAppearance`, «Проводник» → `catExplorer`, «Панель задач» → `catTaskbar`, «Система» → `catSystemCtl`. Ключевые слова, ключи, значения, `Default` и `Notify` не меняются.

- [ ] **Step 6: Индекс и стартовый список по языку**

```go
// Index — индекс для нечёткого поиска.
type Index struct {
	items []Item
	lang  Lang
}

// NewIndex строит индекс по каталогу страниц и контролов на языке l: заголовок — на языке интерфейса,
// второй язык — подписью. Ищется всё на обоих языках.
func NewIndex(pages []Page, controls []Control, l Lang) *Index {
	other := otherLang(l)
	ix := &Index{items: make([]Item, 0, len(pages)+len(controls)), lang: l}
	for i, p := range pages {
		name, second := p.Name.pick(l), p.Name.pick(other)
		ix.items = append(ix.items, Item{
			Kind: ItemPage, Index: i, Title: name, Subtitle: second, Category: p.Category.pick(l),
			fields: []field{
				newField(name, 6, true),
				newField(second, 4, false),
				newField(p.Keywords, 4, false),
				newField(p.Category.both(), 2, false),
				newField(p.URI, 1, false),
			},
		})
	}
	for i, c := range controls {
		name, second := c.Name.pick(l), c.Name.pick(other)
		ix.items = append(ix.items, Item{
			Kind: ItemControl, Index: i, Title: name, Subtitle: second, Category: c.Category.pick(l),
			fields: []field{
				newField(name, 6, true),
				newField(second, 4, false),
				newField(c.Keywords, 4, false),
				newField(c.Category.both(), 2, false),
				newField(c.Key+" "+c.Value, 1, false),
			},
		})
	}
	return ix
}
```

```go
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
```

В `Search` пустой запрос возвращает `defaultResults(ix.lang)`.

- [ ] **Step 7: Состояния контролов на `Text`**

```go
// State — текущее состояние контрола.
type State struct {
	Index   int  // индекс варианта; -1 — значение не распознано
	Present bool // значение (или ключ) существует в реестре
	Raw     Text // что сейчас в реестре, для строки состояния
}
```

В `ReadControl` три ветки «нет значения» и ветка ключа:

```go
	if errors.Is(err, registry.ErrNotExist) {
		return State{Index: c.Default, Raw: Text{RU: uiRU.NoValue, EN: uiEN.NoValue}}, nil
	}
	...
	case KindKeyExists:
		return State{Index: 1, Present: true, Raw: Text{RU: uiRU.KeyExists, EN: uiEN.KeyExists}}, nil
	...
		return State{Index: idx, Present: true, Raw: plain(fmt.Sprintf("%d", v))}, nil
	...
		return State{Index: idx, Present: true, Raw: plain(`"` + s + `"`)}, nil
```

В `RefreshStates`:

```go
		if err != nil {
			st = State{Index: -1, Raw: Text{RU: uiRU.ReadError + err.Error(), EN: uiEN.ReadError + err.Error()}}
		}
```

- [ ] **Step 8: Места вызова в `main.go` (язык пока русский)**

| Было | Стало |
|---|---|
| `fmt.Fprintf(w, "page\t%s\t%s\t%s\t%s\n", p.URI, p.RU, p.EN, p.Category)` | `… p.URI, p.Name.RU, p.Name.EN, p.Category.RU)` |
| `fmt.Fprintf(w, "control\t%s\t%s\t%s\n", c.ID, c.RU, states[i].Raw)` | `… c.ID, c.Name.RU, states[i].Raw.RU)` |
| `ix = NewIndex(pages, controls)` (в `printBench`) | `ix = NewIndex(pages, controls, LangRU)` |
| `current.results = defaultResults()` | `current.results = defaultResults(LangRU)` |
| `app.index = NewIndex(pages, controls)` | `app.index = NewIndex(pages, controls, LangRU)` |
| `app.status = "Открыто: " + p.RU` | `… + p.Name.RU` |
| `"dry-run: " + c.RU + " → " + c.Options[next].Label` | `"dry-run: " + c.Name.RU + " → " + c.Options[next].Label.RU` |
| `"Изменено: " + c.Options[next].Label + " · Ctrl+Z — отменить"` | `"Изменено: " + c.Options[next].Label.RU + …` |
| `app.status = "Отменено: " + c.RU` | `… + c.Name.RU` |
| `m.Item.Category + " · " + controls[m.Item.Index].Effect` | `… + controls[m.Item.Index].Effect.RU` |
| `label = c.Options[st.Index].Label` | `label = c.Options[st.Index].Label.RU` |
| `" = " + app.states[m.Item.Index].Raw + " · " + c.Effect` | `" = " + app.states[m.Item.Index].Raw.RU + " · " + c.Effect.RU` |

- [ ] **Step 9: Запустить проверки**

Run: `gofmt -l .`; `go vet ./...`; `go test ./... -v`
Expected: `gofmt` ничего не печатает; vet чист; все тесты PASS, 2 SKIP (запись в реестр). Поведение окна не изменилось: интерфейс русский.

- [ ] **Step 10: Коммит**

```powershell
git add catalog.go catalog_test.go search.go search_test.go controls.go controls_test.go main.go main_test.go
git commit -m "feat: catalogue, index and toggle states in two languages"
```

---

### Task 3: Окно, флаги `--lang` и `--theme`, иконка окна

**Files:**
- Modify: `main.go`
- Modify: `main_test.go`

**Interfaces:**
- Consumes: всё из Tasks 1–2.
- Produces: `type themeMode uint8` (`themeAuto`, `themeLight`, `themeDark`), `func parseTheme(s string) (themeMode, bool)`; `type options struct{ hotkeySpec string; noHotkey bool; journal string; dryRun bool; shot, shotQuery, lang, theme string }`; `func printList(w *cliWriter, l Lang)`; `func printBench(w *cliWriter)`; `func searchTimes(ix *Index, queries []string, reps int) (avg, lo, hi float64)`; `func run(o options, l Lang, tm themeMode)`; `func loadAppIcon(hInst uintptr) uintptr`; поля `app`: `lang Lang`, `s *uiStrings`, `themeMode themeMode`.

- [ ] **Step 1: Обновить тесты окна (падающие)**

Добавить в импорты `main_test.go` пакет `fmt`. Замены:

```go
// newTestApp: стало
	return &app{dpi: 96, cw: 744, ch: 521, lang: LangRU, s: stringsFor(LangRU), results: defaultResults(LangRU), states: RefreshStates(), journal: j, dryRun: true}
```

```go
// TestActivateAndUndoDryRun: стало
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
```

```go
// TestWindowApplyAndUndo: стало
	if !strings.HasPrefix(a.status, uiRU.Changed) {
		t.Fatalf("activate: status=%q", a.status)
	}
	...
	if !strings.HasPrefix(a.status, uiRU.Undone) {
		t.Fatalf("undo: status=%q", a.status)
	}
	...
	if a.status != uiRU.NothingToUndo {
		t.Errorf("повторная отмена: status=%q", a.status)
	}
```

Новые тесты (без открытия «Параметров» и без записи в реестр):

```go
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
```

- [ ] **Step 2: Запустить тесты и убедиться, что они падают**

Run: `go vet ./...`
Expected: `undefined: parseTheme`, `undefined: themeMode`, `a.themeMode undefined`, `undefined: loadAppIcon`.

- [ ] **Step 3: Правки `main.go`**

Удалить константу `titleText`. В `app` добавить поля:

```go
	lang      Lang
	s         *uiStrings
	themeMode themeMode
```

В `options` добавить `lang, theme string`. Добавить разбор темы и загрузку иконки:

```go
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
```

`main()`:

```go
func main() {
	s := stringsFor(langFromArgs(os.Args[1:], systemLangID()))
	list := flag.Bool("list", false, s.FlagList)
	bench := flag.Bool("bench", false, s.FlagBench)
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
	case *bench:
		printBench(cli)
	default:
		run(o, l, tm)
	}
}
```

`printList`:

```go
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
```

`printBench` и новый помощник:

```go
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
```

`run(o options, l Lang, tm themeMode)`:

```go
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
		HIcon:         icon,
		HCursor:       loadCursor(),
		LpszClassName: &cls[0],
		HIconSm:       icon,
	}
	if r, _, _ := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		fmt.Fprintln(os.Stderr, current.s.RegisterFail)
		os.Exit(1)
	}
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	title := u16(current.s.Title)
	...
	if hwnd == 0 {
		fmt.Fprintln(os.Stderr, current.s.CreateFail)
		os.Exit(1)
	}
	...
			current.status = fmt.Sprintf(current.s.HotkeyParse, o.hotkeySpec)
	...
				current.status = fmt.Sprintf(current.s.HotkeyBusy, o.hotkeySpec)
	...
		current.hint = current.s.Hotkey + o.hotkeySpec
```

`drawCue`: `utf16.Encode([]rune("Поиск настроек…"))` → `utf16.Encode([]rune(app.s.Cue))`.

`onCreate` — строка заголовка всегда следует теме:

```go
	v := uint32(0)
	if app.dark {
		v = 1
	}
	pDwmSetWindowAttribute.Call(hwnd, 20, uintptr(unsafe.Pointer(&v)), 4) // DWMWA_USE_IMMERSIVE_DARK_MODE
```

`initTheme`:

```go
func (app *app) initTheme() {
	switch app.themeMode {
	case themeLight:
		app.dark = false
	case themeDark:
		app.dark = true
	default:
		app.dark = systemDark()
	}
```

`onQueryChanged`: `app.index = NewIndex(pages, controls, app.lang)`.

`activate`:

```go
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
```

`undo`:

```go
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
```

`subtitle`: `return m.Item.Category + " · " + controls[m.Item.Index].Effect.pick(app.lang)`.

`drawState`: `label := app.s.Unset`; `label = c.Options[st.Index].Label.pick(app.lang)`.

`drawStatus`: `right = fmt.Sprintf(app.s.Count, len(app.results), len(pages)+len(controls))`.

`detail`:

```go
	if m.Item.Kind == ItemPage {
		return fmt.Sprintf(app.s.EnterOpen, pages[m.Item.Index].URI)
	}
	c := &controls[m.Item.Index]
	v := ""
	if c.Value != "" {
		v = `\` + c.Value
	}
	return `HKCU\` + c.Key + v + " = " + app.states[m.Item.Index].Raw.pick(app.lang) + " · " + c.Effect.pick(app.lang)
```

- [ ] **Step 4: Запустить все проверки**

Run: `gofmt -l .`; `go vet ./...`; `go test ./... -v`
Expected: `gofmt` молчит; vet чист; все тесты PASS, 2 SKIP.

- [ ] **Step 5: Собрать и проверить флаги**

```powershell
go build -ldflags="-H=windowsgui -s -w" -o setti.exe .
cmd /c ".\setti.exe --list --lang en > _scratch\list-en.txt"
Get-Content _scratch\list-en.txt -TotalCount 3
cmd /c ".\setti.exe --bench > _scratch\bench.json"
Get-Content _scratch\bench.json
cmd /c ".\setti.exe --lang de 2> _scratch\badlang.txt"
Get-Content _scratch\badlang.txt
```

Expected: первые строки `--list` — `page<TAB>ms-settings:workplace<TAB>Access work or school<TAB>Доступ к работе или школе<TAB>Accounts`; `--bench` печатает JSON с `search_avg_us` и `search_avg_us_en`; `--lang de` печатает ошибку про неизвестный язык.

- [ ] **Step 6: Коммит**

```powershell
git add main.go main_test.go
git commit -m "feat: --lang and --theme flags, localized window, window icon"
```

---

### Task 4: Иконка — `setti.ico`, ресурс в `exe`, уменьшенная копия

**Files:**
- Create: `tools/mkicon/main.go`
- Create: `tools/mkicon/main_test.go`
- Create: `assets/setti-icon.png` (512×512, прозрачный)
- Create: `setti.ico` (16, 32, 48, 64, 256)
- Create: `rsrc_windows_amd64.syso`
- Modify: `main.go` (две строки `//go:generate`)
- Modify: `main_test.go` (тест ресурса)

**Interfaces:**
- Consumes: исходный прозрачный PNG `_scratch/ac59d6d1-465c-41ae-9c51-f4e4fb92f7fe-no-bg.png` (4096×4096, 3 729 184 байта) — в репозиторий не попадает.
- Produces: `setti.ico` с записями 16/32/48/64 (BMP 32 bpp + AND-маска) и 256 (PNG); `rsrc_windows_amd64.syso` с `RT_GROUP_ICON` ID 1; `assets/setti-icon.png`.

- [ ] **Step 1: Написать инструмент `tools/mkicon`**

```go
// FILE tools/mkicon/main.go
// Copyright (C) 2026 Balanov (https://github.com/Balanov)
// SPDX-License-Identifier: AGPL-3.0-or-later

// mkicon собирает иконку приложения из исходного PNG: уменьшенную копию для README и setti.ico.
//
//	go run ./tools/mkicon -src assets/setti-icon.png -ico setti.ico
//
// Картинка не редактируется: только уменьшение с усреднением по площади.
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

var sizes = []int{16, 32, 48, 64, 256}

const masterSize = 512

func main() {
	src := flag.String("src", "", "исходный PNG")
	ico := flag.String("ico", "", "выходной .ico")
	master := flag.String("png", "", "выходной PNG 512x512 (необязательно)")
	flag.Parse()
	if *src == "" || *ico == "" {
		fmt.Fprintln(os.Stderr, "usage: mkicon -src in.png -ico out.ico [-png master.png]")
		os.Exit(2)
	}
	f, err := os.Open(*src)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	img, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if b := img.Bounds(); b.Dx() != b.Dy() || b.Dx() < 256 {
		fmt.Fprintf(os.Stderr, "mkicon: нужен квадратный PNG не меньше 256 px, получено %dx%d\n", b.Dx(), b.Dy())
		os.Exit(1)
	}
	m := resize(img, masterSize, masterSize)
	if *master != "" {
		if err := os.MkdirAll(filepath.Dir(*master), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := writePNG(*master, m); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("%s: %dx%d, непрозрачных пикселей %.1f%%\n", *master, masterSize, masterSize, opaque(m)*100)
	}
	imgs := make([]*image.NRGBA, len(sizes))
	for i, s := range sizes {
		imgs[i] = resize(m, s, s)
	}
	if err := writeICO(*ico, imgs); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("%s: записи", *ico)
	for _, s := range sizes {
		fmt.Printf(" %d", s)
	}
	fmt.Println()
}

// overlap — длина пересечения отрезков [a0,a1) и [b0,b1).
func overlap(a0, a1, b0, b1 float64) float64 {
	lo, hi := math.Max(a0, b0), math.Min(a1, b1)
	if hi <= lo {
		return 0
	}
	return hi - lo
}

// resize — уменьшение с усреднением по площади в premultiplied-пространстве: прозрачные края не темнеют.
func resize(src image.Image, w, h int) *image.NRGBA {
	b := src.Bounds()
	sx, sy := float64(b.Dx())/float64(w), float64(b.Dy())/float64(h)
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		y0, y1 := float64(b.Min.Y)+float64(y)*sy, float64(b.Min.Y)+float64(y+1)*sy
		for x := 0; x < w; x++ {
			x0, x1 := float64(b.Min.X)+float64(x)*sx, float64(b.Min.X)+float64(x+1)*sx
			var r, g, bl, a, wsum float64
			for py := int(math.Floor(y0)); py < int(math.Ceil(y1)); py++ {
				wy := overlap(float64(py), float64(py+1), y0, y1)
				for px := int(math.Floor(x0)); px < int(math.Ceil(x1)); px++ {
					ww := wy * overlap(float64(px), float64(px+1), x0, x1)
					if ww <= 0 {
						continue
					}
					cr, cg, cb, ca := src.At(px, py).RGBA() // premultiplied, 0..65535
					r += float64(cr) * ww
					g += float64(cg) * ww
					bl += float64(cb) * ww
					a += float64(ca) * ww
					wsum += ww
				}
			}
			if wsum == 0 || a == 0 {
				continue
			}
			out.SetNRGBA(x, y, color.NRGBA{
				R: uint8(math.Round(r / a * 255)),
				G: uint8(math.Round(g / a * 255)),
				B: uint8(math.Round(bl / a * 255)),
				A: uint8(math.Round(a / wsum / 257)),
			})
		}
	}
	return out
}

// opaque — доля пикселей с альфой больше нуля.
func opaque(im *image.NRGBA) float64 {
	b := im.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if im.NRGBAAt(x, y).A > 0 {
				n++
			}
		}
	}
	return float64(n) / float64(b.Dx()*b.Dy())
}

func writePNG(path string, im image.Image) error {
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func writeICO(path string, imgs []*image.NRGBA) error {
	blobs := make([][]byte, len(imgs))
	for i, im := range imgs {
		if im.Bounds().Dx() >= 256 {
			var buf bytes.Buffer
			if err := png.Encode(&buf, im); err != nil {
				return err
			}
			blobs[i] = buf.Bytes()
		} else {
			blobs[i] = dib(im)
		}
	}
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, [3]uint16{0, 1, uint16(len(imgs))})
	offset := 6 + 16*len(imgs)
	for i, im := range imgs {
		w, h := im.Bounds().Dx(), im.Bounds().Dy()
		dim := func(v int) byte {
			if v >= 256 {
				return 0
			}
			return byte(v)
		}
		buf.Write([]byte{dim(w), dim(h), 0, 0})
		binary.Write(&buf, binary.LittleEndian, uint16(1))  // плоскости
		binary.Write(&buf, binary.LittleEndian, uint16(32)) // бит на пиксель
		binary.Write(&buf, binary.LittleEndian, uint32(len(blobs[i])))
		binary.Write(&buf, binary.LittleEndian, uint32(offset))
		offset += len(blobs[i])
	}
	for _, b := range blobs {
		buf.Write(b)
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// dib — запись иконки в формате BITMAPINFOHEADER: XOR-данные снизу вверх (BGRA) и AND-маска.
func dib(im *image.NRGBA) []byte {
	w, h := im.Bounds().Dx(), im.Bounds().Dy()
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, struct {
		Size, Width, Height          int32
		Planes, BitCount             uint16
		Compression, SizeImage       uint32
		XPelsPerMeter, YPelsPerMeter int32
		ClrUsed, ClrImportant        uint32
	}{40, int32(w), int32(2 * h), 1, 32, 0, 0, 0, 0, 0, 0})
	for y := h - 1; y >= 0; y-- {
		for x := 0; x < w; x++ {
			c := im.NRGBAAt(x, y)
			buf.Write([]byte{c.B, c.G, c.R, c.A})
		}
	}
	row := (w + 31) / 32 * 4
	and := make([]byte, row*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if im.NRGBAAt(x, y).A == 0 {
				and[y*row+x/8] |= 0x80 >> (x % 8)
			}
		}
	}
	for y := h - 1; y >= 0; y-- {
		buf.Write(and[y*row : (y+1)*row])
	}
	return buf.Bytes()
}
```

- [ ] **Step 2: Собрать иконку и копию**

```powershell
go vet ./tools/mkicon
go test ./tools/mkicon
go run ./tools/mkicon -src _scratch\ac59d6d1-465c-41ae-9c51-f4e4fb92f7fe-no-bg.png -ico setti.ico -png assets\setti-icon.png
```

Expected: `assets/setti-icon.png: 512x512, непрозрачных пикселей NN.N%` (доля больше 20 % и меньше 100 %: фон прозрачен, глиф на месте) и `setti.ico: записи 16 32 48 64 256`. Картинку не открывать.

- [ ] **Step 3: Встроить ресурс**

```powershell
go run github.com/tc-hib/go-winres@v0.3.3 simply --arch amd64 --icon setti.ico --manifest none
```

Expected: создан `rsrc_windows_amd64.syso` (других `.syso` нет). Добавить в `main.go` после заголовка лицензии:

```go
//go:generate go run ./tools/mkicon -src assets/setti-icon.png -ico setti.ico
//go:generate go run github.com/tc-hib/go-winres@v0.3.3 simply --arch amd64 --icon setti.ico --manifest none
```

- [ ] **Step 4: Проверить, что ресурс попал в `exe`**

```powershell
go build -ldflags="-H=windowsgui -s -w" -o setti.exe .
go run github.com/tc-hib/go-winres@v0.3.3 extract --dir _scratch\extract setti.exe
Get-ChildItem -Recurse -File _scratch\extract | Select-Object FullName, Length
.\setti.exe --shot _scratch\icon-check.png --no-hotkey --lang en
```

Expected: в `_scratch\extract` есть файлы ресурсов иконки; снимок `_scratch\icon-check.png` показывает в заголовке окна синюю плитку с лупой, а не системную заглушку (снимок окна смотреть можно — это не сгенерированная картинка).

Добавить в `main_test.go` тест ресурса:

```go
func TestAppIconResource(t *testing.T) {
	hInst, _, _ := pGetModuleHandleW.Call(0)
	if h, _, _ := pLoadIconW.Call(hInst, 1); h == 0 {
		t.Error("ресурс иконки (ID 1) не найден в исполняемом файле")
	}
}
```

Run: `go test ./... -run 'TestAppIconResource|TestLoadAppIcon' -v` — Expected: PASS.

- [ ] **Step 5: Убедиться, что файлы не игнорируются**

```powershell
git check-ignore -v setti.ico rsrc_windows_amd64.syso assets/setti-icon.png
git status --short
```

Expected: `check-ignore` ничего не печатает; в статусе три новых файла и `tools/mkicon/main.go`.

- [ ] **Step 6: Коммит**

```powershell
git add tools/mkicon/main.go assets/setti-icon.png setti.ico rsrc_windows_amd64.syso main.go main_test.go
git commit -m "feat: application icon as an embedded resource"
```

---

### Task 5: Снимки, перемер, README на двух языках

**Files:**
- Create: `docs/screenshots/en-light-search.png`, `en-dark-search.png`, `en-light-toggles.png`, `en-dark-toggles.png`, `ru-light-search.png`, `ru-dark-search.png`, `ru-light-toggles.png`, `ru-dark-toggles.png`
- Modify: `README.md`, `README.ru.md`

**Interfaces:**
- Consumes: собранный `setti.exe` с флагами `--lang`, `--theme`, `--shot`, `--shot-query`; харнесс `bench/cold-start.ps1`; `--bench`; `go test -bench`.
- Produces: восемь снимков 760×560 и два README с числами из перемера.

- [ ] **Step 1: Снять восемь кадров**

```powershell
.\setti.exe --shot docs\screenshots\en-light-search.png  --shot-query sound    --lang en --theme light --no-hotkey
.\setti.exe --shot docs\screenshots\en-dark-search.png   --shot-query sound    --lang en --theme dark  --no-hotkey
.\setti.exe --shot docs\screenshots\en-light-toggles.png --lang en --theme light --no-hotkey
.\setti.exe --shot docs\screenshots\en-dark-toggles.png  --lang en --theme dark  --no-hotkey
.\setti.exe --shot docs\screenshots\ru-light-search.png  --shot-query звук     --lang ru --theme light --no-hotkey
.\setti.exe --shot docs\screenshots\ru-dark-search.png   --shot-query звук     --lang ru --theme dark  --no-hotkey
.\setti.exe --shot docs\screenshots\ru-light-toggles.png --lang ru --theme light --no-hotkey
.\setti.exe --shot docs\screenshots\ru-dark-toggles.png  --lang ru --theme dark  --no-hotkey
Get-ChildItem docs\screenshots | Select-Object Name, Length
```

Expected: восемь PNG, у каждого размер 760×560. Открыть по одному снимку каждого вида и проверить: язык, тема, читаемость, иконка в заголовке, в поле поиска — запрос, в статусе — счётчик. Запрос выбран по результату: `display` в английском индексе выводит первой страницу Accessibility, поэтому взят `sound` (и `звук` для русского).

- [ ] **Step 2: Перемерить числа**

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File bench\cold-start.ps1
cmd /c ".\setti.exe --bench > _scratch\bench1.json"
cmd /c ".\setti.exe --bench > _scratch\bench2.json"
cmd /c ".\setti.exe --bench > _scratch\bench3.json"
go test ./... -run XXX -bench BenchmarkSearch -benchmem -benchtime=2s
go test ./... -run XXX -bench BenchmarkSearch -benchmem -benchtime=2s
go test ./... -run XXX -bench BenchmarkSearch -benchmem -benchtime=2s
go test ./... -v
(Get-Item .\setti.exe).Length
```

Expected: `bench\cold-start.json` с медианой, минимумом, максимумом, средним и `ws1_mb`/`ws2_mb` для обеих целей (n = 20); три JSON `--bench`; три прогона бенчмарка с подбенчмарками `ru` и `en`; число тестов PASS/SKIP; размер бинарника в байтах. Все числа README берутся отсюда.

Харнесс закрывает «Параметры» и `setti.exe` между запусками — это его обычная работа, на машине пользователя он уже выполнялся для v0.1.0.

- [ ] **Step 3: Переписать `README.md`**

Шапка (центрирование, логотип, описание, бейджи, навигация, герой-снимок):

```markdown
<div align="center">
  <img src="assets/setti-icon.png" width="128" alt="Setti icon">
  <h1>Setti</h1>
  <p>Native Windows settings launcher: instant fuzzy search over all 220 Windows Settings pages and 25 native toggles in one <SIZE> MB executable.</p>
  <p>
    <a href="https://github.com/Balanov/setti/actions/workflows/ci.yml"><img src="https://github.com/Balanov/setti/actions/workflows/ci.yml/badge.svg" alt="ci"></a>
    <a href="https://github.com/Balanov/setti/releases/latest"><img src="https://img.shields.io/github/v/release/Balanov/setti?display_name=tag&sort=semver" alt="release"></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/license-AGPL--3.0-blue" alt="license"></a>
    <img src="https://img.shields.io/badge/platform-Windows%2011-0078D4" alt="platform">
    <img src="https://img.shields.io/badge/Go-1.27-00ADD8" alt="Go 1.27">
  </p>
  <p>
    <a href="README.ru.md">Русский</a> · <a href="#why">Why</a> · <a href="#what-it-does">What it does</a> · <a href="#benchmarks">Benchmarks</a> · <a href="#download">Download</a> · <a href="#usage">Usage</a> · <a href="#license">License</a>
  </p>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/en-dark-search.png">
    <img src="docs/screenshots/en-light-search.png" width="760" alt="Setti: search results for display">
  </picture>
</div>
```

Дальше — существующие разделы в том же порядке (Why, What it does, Benchmarks, Download, Usage, What it does not do, Verification and limits, Project layout, License) со следующими правками:

- Второй снимок (список переключателей) — `<picture>` с `en-dark-toggles.png` / `en-light-toggles.png` после первого абзаца «Why».
- Таблица из 25 переключателей оборачивается в `<details><summary>Catalog: 25 toggles</summary>…</details>` внутри «What it does»; текст таблицы не меняется.
- «The interface is in Russian; English page names are searchable.» → «The interface is in Russian and English and follows the system language; `--lang ru|en|auto` overrides it. Search matches Russian and English names, keywords, categories and URIs in both.»
- В таблицу флагов добавляются строки `--lang ru|en|auto` и `--theme auto|light|dark`.
- Числа в «Benchmarks» и «Memory and size» заменяются результатами Step 2; добавляется строка про английский индекс («Search, English interface»).
- «Verification and limits»: новое число тестов из `go test ./... -v`; «`go vet ./...` is clean».
- «Project layout»: добавить `i18n.go` (language, bilingual strings, interface tables), `tools/mkicon/main.go` (builds `setti.ico`), `setti.ico`, `assets/setti-icon.png`, `rsrc_windows_amd64.syso` (icon resource for `go build`), `docs/screenshots/`.
- Размер в описании и в «Memory and size» — из `(Get-Item .\setti.exe).Length`; подпись «3.4 MB» пересчитывается.

- [ ] **Step 4: Переписать `README.ru.md`**

Та же структура на русском: шапка с `README.md` в навигации, якоря `#зачем`, `#что-умеет`, `#замеры`, `#скачать`, `#управление`, `#лицензия`, снимки `ru-*-search.png` и `ru-*-toggles.png`, те же правки по смыслу.

- [ ] **Step 5: Проверить ссылки и числа**

Run: `Select-String -Path README.md,README.ru.md -Pattern 'docs/screenshots|assets/setti-icon|3\.4 MB|23 tests|117 µs'`
Expected: все пути к снимкам существуют; старых чисел (3.4 MB, 23 теста, 117 мкс) нет.

- [ ] **Step 6: Коммит**

```powershell
git add README.md README.ru.md docs/screenshots
git commit -m "docs: bilingual README with icon, badges and light/dark screenshots"
```

---

### Task 6: Публикация и релиз `v0.2.0`

**Files:** без изменений в репозитории; загрузка через коннектор GitHub и браузер пользователя.

**Interfaces:**
- Consumes: коммиты Tasks 1–5.
- Produces: `main` на `github.com/Balanov/setti` с тем же деревом, что локально; тег и релиз `v0.2.0` с ассетами `setti.exe`, `sha256.txt`, `screenshot.png`, `screenshot-search.png`.

- [ ] **Step 1: Показать пользователю точное содержимое и дождаться подтверждения**

Показать: список файлов к загрузке (`git diff --stat cb9be9c..HEAD`), шапку обоих README, снимки `en-light-search.png`, `ru-light-search.png` и `en-dark-toggles.png`. Один вопрос с двумя вариантами: загружать / не загружать.

- [ ] **Step 2: Загрузить текстовые файлы одним коммитом**

```powershell
mcode-tools connector call connector__github__push_files --args-file _scratch\push-v020-text.json
```

В `push-v020-text.json`: `owner: Balanov`, `repo: setti`, `branch: main`, `message: "v0.2.0: icon, English interface, screenshots, README"`, `files` — все изменённые и новые текстовые файлы (`main.go`, `i18n.go`, `catalog.go`, `search.go`, `controls.go`, `win32.go`, `*_test.go`, `tools/mkicon/main.go`, `README.md`, `README.ru.md`, `docs/superpowers/plans/2026-12-23-setti-polish.md`) с содержимым как в рабочей папке, UTF-8, перевод строки LF.

- [ ] **Step 3: Загрузить двоичные файлы через браузер пользователя**

`setti.ico`, `rsrc_windows_amd64.syso`, `assets/setti-icon.png`, восемь `docs/screenshots/*.png` — на странице `https://github.com/Balanov/setti/upload/main` через `DataTransfer` (как для превью-картинки), коммит «Add icon assets and screenshots». Коннектор принимает только текст, двоичные файлы через него передать нельзя.

- [ ] **Step 4: Сверить дерево**

```powershell
git hash-object setti.ico rsrc_windows_amd64.syso assets/setti-icon.png docs/screenshots/*.png
mcode-tools connector call connector__github__get_repository_tree --args '{"owner":"Balanov","repo":"setti","recursive":true}'
```

Expected: SHA каждого загруженного файла совпадает с локальным.

- [ ] **Step 5: Запустить релиз**

В браузере пользователя: `Actions → release → Run workflow`, вход `tag` = `v0.2.0`. Дождаться зелёного прогона (сборка, `sha256.txt`, снимки, публикация релиза).

- [ ] **Step 6: Проверить релиз**

```powershell
mcode-tools connector call connector__github__get_release_by_tag --args '{"owner":"Balanov","repo":"setti","tag":"v0.2.0"}'
```

Expected: релиз существует, четыре ассета на месте, `setti.exe` из релиза совпадает по SHA-256 с `sha256.txt`.

После релиза (отдельные шаги, каждый с показом пользователю и подтверждением): новая превью-картинка репозитория, комментарий-обновление в треде Show HN, комментарий в теме Software Showoff Sunday.
