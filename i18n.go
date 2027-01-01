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
	FlagJSON      string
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
	FlagJSON:      "напечатать каталог страниц в JSON и выйти",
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
	FlagJSON:      "print the page catalogue as JSON and exit",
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
