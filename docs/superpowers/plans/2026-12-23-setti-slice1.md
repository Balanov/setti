# Setti v1 (срез 1) — план реализации

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Собрать первый рабочий `setti.exe` — нативное окно Windows с мгновенным нечётким поиском по всем страницам `ms-settings:*`, нативными переключателями частых настроек, журналом изменений и отменой, вызовом по хоткею.

**Architecture:** Один модуль Go, плоский `package main`. Данные (каталог страниц и контролов) отделены от логики (поиск, журнал, реестр) и от интерфейса (сырой Win32, собственный список с двойной буферизацией). Любое изменение настройки проходит через `ApplyControl`, которая пишет запись в журнал и умеет откатить последнюю запись через `UndoEntry`.

**Tech Stack:** Go 1.27.5, `golang.org/x/sys v0.50.0` (`windows`, `windows/registry`), Win32 (user32, gdi32, shell32, uxtheme, dwmapi). Сборка: `go build -ldflags="-H=windowsgui -s -w" -o setti.exe .`. CI: GitHub Actions `windows-latest`.

## Global Constraints

- Модуль `github.com/Balanov/setti`, лицензия AGPL-3.0-or-later + платная коммерческая лицензия, весь код с нуля (код Argus не используется).
- На машине пользователя — только чтение. Тесты записи в реестр выполняются только при `SETTI_TEST_WRITE=1` (CI); локально пропускаются.
- Никакого синтетического ввода (клавиши, мышь) на рабочем столе пользователя.
- В README только измеренные числа с методом и числом прогонов; оценки помечаются как оценки.
- Приложение не делает сетевых вызовов.
- Все контролы — только `HKCU`, без прав администратора.
- Перед публикацией показать пользователю имя и содержимое репозитория.

---

### Task 1: Каталог страниц и контролов

**Files:**
- Create: `catalog.go`
- Create: `catalog_test.go`

**Interfaces:**
- Consumes: ничего.
- Produces: `type Page struct{ URI, EN, RU, Keywords, Category string }`; `type Option struct{ Label string; Num uint64; Str string }`; `type Control struct{ ID, RU, EN, Category, Keywords, Key, Value string; Kind Kind; Options []Option; Default int; Notify Notify; Effect string }`; `var pages []Page`; `var controls []Control`; `func categoryOf(uri string) string`.

- [ ] **Step 1: Написать падающий тест каталога**

```go
// FILE catalog_test.go
package main

import "testing"

func TestPages(t *testing.T) {
	if len(pages) < 200 {
		t.Fatalf("страниц в каталоге %d, нужно не меньше 200", len(pages))
	}
	seen := map[string]bool{}
	for _, p := range pages {
		if len(p.URI) < len("ms-settings:") || p.URI[:len("ms-settings:")] != "ms-settings:" {
			t.Errorf("плохой URI: %q", p.URI)
		}
		if seen[p.URI] {
			t.Errorf("дубль URI: %q", p.URI)
		}
		seen[p.URI] = true
		if p.RU == "" || p.EN == "" || p.Category == "" {
			t.Errorf("пустое поле у %q: %+v", p.URI, p)
		}
	}
	for uri, ru := range map[string]string{
		"ms-settings:display":      "Дисплей",
		"ms-settings:bluetooth":    "Bluetooth",
		"ms-settings:network-wifi": "Wi-Fi",
		"ms-settings:windowsupdate": "Центр обновления Windows",
	} {
		found := false
		for _, p := range pages {
			if p.URI == uri {
				found = true
				if p.RU != ru {
					t.Errorf("%s: RU %q, ожидалось %q", uri, p.RU, ru)
				}
			}
		}
		if !found {
			t.Errorf("нет страницы %s", uri)
		}
	}
}

func TestControls(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range controls {
		if seen[c.ID] {
			t.Errorf("дубль ID: %q", c.ID)
		}
		seen[c.ID] = true
		if c.RU == "" || c.EN == "" || c.Effect == "" || c.Key == "" {
			t.Errorf("пустое поле у %q", c.ID)
		}
		if len(c.Options) < 2 {
			t.Errorf("у %q вариантов %d, нужно не меньше 2", c.ID, len(c.Options))
		}
		if c.Default < -1 || c.Default >= len(c.Options) {
			t.Errorf("у %q Default=%d вне диапазона", c.ID, c.Default)
		}
		for _, o := range c.Options {
			if o.Label == "" {
				t.Errorf("у %q пустая подпись варианта", c.ID)
			}
		}
	}
	if len(controls) < 20 {
		t.Fatalf("контролов %d, нужно не меньше 20", len(controls))
	}
}

func TestCategoryOf(t *testing.T) {
	for uri, want := range map[string]string{
		"ms-settings:network-wifi":            "Сеть и Интернет",
		"ms-settings:privacy-location":        "Конфиденциальность",
		"ms-settings:personalization-colors":  "Персонализация",
		"ms-settings:gaming-gamemode":         "Игры",
		"ms-settings:easeofaccess-magnifier":  "Специальные возможности",
		"ms-settings:windowsupdate-options":   "Обновление и безопасность",
		"ms-settings:regionlanguage":          "Время и язык",
		"ms-settings:signinoptions":           "Учётные записи",
		"ms-settings:appsfeatures":            "Приложения",
		"ms-settings:display":                 "Система",
	} {
		if got := categoryOf(uri); got != want {
			t.Errorf("%s: %q, ожидалось %q", uri, got, want)
		}
	}
}
```

- [ ] **Step 2: Запустить тест и убедиться, что он падает**

Run: `go test ./... -run 'TestPages|TestControls|TestCategoryOf' -v`
Expected: FAIL — `undefined: pages`, `undefined: controls`, `undefined: categoryOf`.

- [ ] **Step 3: Создать catalog.go с типами, таблицей страниц и контролами**

Таблица страниц — официальный список URI Microsoft Learn (https://learn.microsoft.com/en-us/windows/apps/develop/launch/launch-settings-app), формат `uri<TAB>en<TAB>ru<TAB>keywords`, по одной странице на строку. Категория берётся из `categoryOf`. Список контролов (все — `HKCU`, без прав администратора):

| ID | RU | Ключ (относительно HKCU) | Значение | Тип | Варианты | Значение по умолчанию | Когда применится |
|---|---|---|---|---|---|---|---|
| theme.apps | Тема приложений | `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize` | AppsUseLightTheme | DWORD | Тёмная 0 / Светлая 1 | 1 | сразу |
| theme.system | Тема системы | `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize` | SystemUsesLightTheme | DWORD | Тёмная 0 / Светлая 1 | 1 | сразу |
| theme.transparency | Прозрачность | `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize` | EnableTransparency | DWORD | Выкл 0 / Вкл 1 | 1 | сразу |
| anim.windows | Анимация окон | `Control Panel\Desktop\WindowMetrics` | MinAnimate | SZ | Выкл "0" / Вкл "1" | 1 | сразу |
| explorer.ext | Расширения имён файлов | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced` | HideFileExt | DWORD | Показаны 0 / Скрыты 1 | 0 | сразу |
| explorer.hidden | Скрытые файлы | `…\Explorer\Advanced` | Hidden | DWORD | Скрыты 2 / Показаны 1 | 2 | сразу |
| explorer.superhidden | Защищённые системные файлы | `…\Explorer\Advanced` | ShowSuperHidden | DWORD | Скрыты 0 / Показаны 1 | 0 | сразу |
| explorer.fullpath | Полный путь в заголовке | `…\Explorer\Advanced` | FullPath | DWORD | Выкл 0 / Вкл 1 | 0 | после перезапуска Проводника |
| explorer.statusbar | Строка состояния | `…\Explorer\Advanced` | ShowStatusBar | DWORD | Выкл 0 / Вкл 1 | 1 | после перезапуска Проводника |
| explorer.allfolders | Все папки в области навигации | `…\Explorer\Advanced` | NavPaneShowAllFolders | DWORD | Выкл 0 / Вкл 1 | 0 | после перезапуска Проводника |
| explorer.iconsonly | Значки вместо эскизов | `…\Explorer\Advanced` | IconsOnly | DWORD | Выкл 0 / Вкл 1 | 0 | после перезапуска Проводника |
| explorer.sharewizard | Мастер общего доступа | `…\Explorer\Advanced` | SharingWizardOn | DWORD | Выкл 0 / Вкл 1 | 1 | после перезапуска Проводника |
| explorer.separateprocess | Отдельный процесс для папок | `…\Explorer\Advanced` | SeparateProcess | DWORD | Выкл 0 / Вкл 1 | 0 | для новых окон |
| explorer.restore | Восстанавливать окна папок | `…\Explorer\Advanced` | PersistBrowsers | DWORD | Выкл 0 / Вкл 1 | 0 | после перезапуска Проводника |
| explorer.compact | Компактный вид | `…\Explorer\Advanced` | UseCompactMode | DWORD | Выкл 0 / Вкл 1 | 0 | после перезапуска Проводника |
| explorer.colors | Цвета зашифрованных и сжатых файлов | `…\Explorer\Advanced` | ShowEncryptCompressedColor | DWORD | Выкл 0 / Вкл 1 | 1 | после перезапуска Проводника |
| explorer.emptydrives | Скрывать пустые диски | `…\Explorer\Advanced` | HideDrivesWithNoMedia | DWORD | Выкл 0 / Вкл 1 | 1 | после перезапуска Проводника |
| explorer.infotip | Подсказки для папок и файлов | `…\Explorer\Advanced` | ShowInfoTip | DWORD | Выкл 0 / Вкл 1 | 1 | после перезапуска Проводника |
| explorer.shake | Встряхивание окна | `…\Explorer\Advanced` | DisallowShaking | DWORD | Разрешить 0 / Запретить 1 | 0 | сразу |
| explorer.launchto | Открывать Проводник в | `…\Explorer\Advanced` | LaunchTo | DWORD | Главная 1 / Этот компьютер 2 | 1 | после перезапуска Проводника |
| taskbar.align | Выравнивание панели задач | `…\Explorer\Advanced` | TaskbarAl | DWORD | Слева 0 / По центру 1 | 1 | после перезапуска Проводника |
| taskbar.search | Поиск на панели задач | `Software\Microsoft\Windows\CurrentVersion\Search` | SearchboxTaskbarMode | DWORD | Скрыт 0 / Значок 1 / Поле 2 | -1 | после перезапуска Проводника |
| taskbar.classicmenu | Классическое контекстное меню | `Software\Classes\CLSID\{86ca1aa0-34aa-4e8b-a509-50c905bae2a2}\InprocServer32` | (ключ) | KeyExists | Новое меню / Классическое меню | 0 | после перезапуска Проводника |
| system.clipboard | Журнал буфера обмена | `Software\Microsoft\Clipboard` | EnableClipboardHistory | DWORD | Выкл 0 / Вкл 1 | 1 | сразу |
| system.gamemode | Игровой режим | `Software\Microsoft\GameBar` | AllowAutoGameMode | DWORD | Выкл 0 / Вкл 1 | 1 | сразу |

В коде `Default` — индекс варианта из `Options`, соответствующий этому значению. Код типов и загрузчика:

```go
// FILE catalog.go
package main

import "strings"

// Kind — тип значения реестра, которым управляет контрол.
type Kind uint8

const (
	KindKeyExists Kind = iota // состояние — существование ключа
	KindDword                 // REG_DWORD
	KindString                // REG_SZ
)

// Notify — какое сообщение отправить системе после записи.
type Notify uint8

const (
	NotifyNone Notify = iota
	NotifyTheme
	NotifyAnimation
	NotifyShell
)

// Page — встроенная страница «Параметров».
type Page struct {
	URI      string
	EN, RU   string
	Keywords string
	Category string
}

// Option — вариант значения контрола.
type Option struct {
	Label string
	Num   uint64
	Str   string
}

// Control — нативный переключатель настройки (только HKCU).
type Control struct {
	ID       string
	RU, EN   string
	Category string
	Keywords string
	Key      string // путь относительно HKCU
	Value    string // имя значения; пусто — значение по умолчанию
	Kind     Kind
	Options  []Option
	Default  int    // индекс варианта, когда значение отсутствует; -1 — неизвестно
	Notify   Notify
	Effect   string // когда изменение вступает в силу
}

func loadPages() []Page {
	out := make([]Page, 0, 256)
	for _, line := range strings.Split(pagesTSV, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) < 3 {
			continue
		}
		p := Page{URI: f[0], EN: f[1], RU: f[2]}
		if len(f) > 3 {
			p.Keywords = f[3]
		}
		p.Category = categoryOf(p.URI)
		out = append(out, p)
	}
	return out
}
```

Таблица `pagesTSV` и список `controls` заполняются в этом же файле; `categoryOf` — упорядоченный список правил «префикс URI → категория» (первое совпадение выигрывает), покрывающий все URI каталога.

- [ ] **Step 4: Сверить каталог с официальным списком**

Скачать страницу Microsoft Learn, выписать все токены `ms-settings:[a-z0-9-]+` и строки таблиц вида `| Name | ms-settings:uri … |`. Дописать в `pagesTSV` URI, которых там нет, с английским названием из строки таблицы и русским переводом; удалить URI, которых нет на официальной странице.

Expected: множество URI каталога совпадает с официальным списком (допустимо отсутствие не более 5 URI, упомянутых только в примечаниях).

- [ ] **Step 5: Запустить тесты**

Run: `go test ./... -v`
Expected: PASS для `TestPages`, `TestControls`, `TestCategoryOf`.

- [ ] **Step 6: Коммит**

```bash
git add catalog.go catalog_test.go
git commit -m "feat: settings page catalog and native control definitions"
```

---

### Task 2: Нечёткий поиск

**Files:**
- Create: `search.go`
- Create: `search_test.go`

**Interfaces:**
- Consumes: `Page`, `Control`, `pages`, `controls` из Task 1.
- Produces: `type ItemKind uint8` (`ItemPage`, `ItemControl`); `type Item struct{ Kind ItemKind; Index int; Title, Subtitle, Category string }`; `type Match struct{ Item Item; Score int; Start, End int }`; `type Index struct`; `func NewIndex(pages []Page, controls []Control) *Index`; `func (ix *Index) Len() int`; `func (ix *Index) Default() []Match`; `func (ix *Index) Search(query string) []Match`; `func normalize(s string) string`.

- [ ] **Step 1: Написать падающие тесты**

```go
// FILE search_test.go
package main

import (
	"testing"
)

func hasURI(m []Match, uri string) bool {
	for _, x := range m {
		if x.Item.Kind == ItemPage && pages[x.Item.Index].URI == uri {
			return true
		}
	}
	return false
}

func hasControl(m []Match, id string) bool {
	for _, x := range m {
		if x.Item.Kind == ItemControl && controls[x.Item.Index].ID == id {
			return true
		}
	}
	return false
}

func TestSearchRussianTitle(t *testing.T) {
	ix := NewIndex(pages, controls)
	m := ix.Search("дисплей")
	if len(m) == 0 || m[0].Item.Kind != ItemPage || pages[m[0].Item.Index].URI != "ms-settings:display" {
		t.Fatalf("ожидалась страница display первой, получено %d результатов", len(m))
	}
	if m[0].Start < 0 || m[0].End <= m[0].Start {
		t.Errorf("нет диапазона подсветки: %+v", m[0])
	}
}

func TestSearchEnglish(t *testing.T) {
	ix := NewIndex(pages, controls)
	if !hasURI(ix.Search("bluetooth"), "ms-settings:bluetooth") {
		t.Error("bluetooth не найден")
	}
	if !hasURI(ix.Search("night light"), "ms-settings:nightlight") {
		t.Error("night light не найден")
	}
}

func TestSearchTypo(t *testing.T) {
	ix := NewIndex(pages, controls)
	if !hasURI(ix.Search("дисплй"), "ms-settings:display") {
		t.Error("опечатка «дисплй» не найдена")
	}
	if !hasURI(ix.Search("bluethooth"), "ms-settings:bluetooth") {
		t.Error("перестановка «bluethooth» не найдена")
	}
}

func TestSearchControl(t *testing.T) {
	ix := NewIndex(pages, controls)
	if !hasControl(ix.Search("тёмная тема"), "theme.apps") {
		t.Error("контрол темы не найден по «тёмная тема»")
	}
	if !hasControl(ix.Search("расширения файлов"), "explorer.ext") {
		t.Error("контрол расширений не найден")
	}
}

func TestSearchAllWordsRequired(t *testing.T) {
	ix := NewIndex(pages, controls)
	if hasURI(ix.Search("bluetooth принтер"), "ms-settings:bluetooth") {
		t.Error("лишнее слово не должно давать совпадение")
	}
}

func TestSearchEmptyAndNone(t *testing.T) {
	ix := NewIndex(pages, controls)
	d := ix.Search("")
	if len(d) != ix.Len() {
		t.Fatalf("пустой запрос: %d из %d", len(d), ix.Len())
	}
	if d[0].Item.Kind != ItemControl {
		t.Error("при пустом запросе первыми идут контролы")
	}
	if len(ix.Search("щщщщщ")) != 0 {
		t.Error("бессмысленный запрос должен давать пусто")
	}
}

func TestNormalize(t *testing.T) {
	if got := normalize("  Ёлка, Wi-Fi! "); got != "елка wi fi" {
		t.Errorf("normalize: %q", got)
	}
}

func BenchmarkSearch(b *testing.B) {
	ix := NewIndex(pages, controls)
	queries := []string{"тема", "bluetooth", "сеть", "экран", "буфер", "панель задач", "дисплй", "ms settings display"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ix.Search(queries[i%len(queries)])
	}
}

```

- [ ] **Step 2: Запустить тесты и убедиться, что они падают**

Run: `go test ./... -run 'TestSearch|TestNormalize' -v`
Expected: FAIL — `undefined: NewIndex`.

- [ ] **Step 3: Реализовать search.go**

```go
// FILE search.go
package main

import (
	"sort"
	"strings"
	"unicode"
)

// ItemKind — что нашёл поиск: страницу «Параметров» или нативный контрол.
type ItemKind uint8

const (
	ItemPage ItemKind = iota
	ItemControl
)

// field — нормализованное поле элемента с весом.
type field struct {
	r      []rune
	weight int
	title  bool
}

// Item — элемент списка.
type Item struct {
	Kind     ItemKind
	Index    int
	Title    string
	Subtitle string
	Category string
	fields   []field
}

// Match — результат поиска. Start и End — диапазон подсветки в Title (в рунах), -1 — без подсветки.
type Match struct {
	Item       Item
	Score      int
	Start, End int
}

// Index — индекс для нечёткого поиска.
type Index struct{ items []Item }

// NewIndex строит индекс по каталогу страниц и контролов.
func NewIndex(pages []Page, controls []Control) *Index {
	ix := &Index{items: make([]Item, 0, len(pages)+len(controls))}
	for i, p := range pages {
		ix.items = append(ix.items, Item{
			Kind: ItemPage, Index: i, Title: p.RU, Subtitle: p.EN, Category: p.Category,
			fields: []field{
				{r: alignRunes(p.RU), weight: 3, title: true},
				{r: alignRunes(p.EN), weight: 2},
				{r: alignRunes(p.Keywords), weight: 2},
				{r: alignRunes(p.Category), weight: 1},
				{r: alignRunes(p.URI), weight: 1},
			},
		})
	}
	for i, c := range controls {
		ix.items = append(ix.items, Item{
			Kind: ItemControl, Index: i, Title: c.RU, Subtitle: c.Category, Category: c.Category,
			fields: []field{
				{r: alignRunes(c.RU), weight: 3, title: true},
				{r: alignRunes(c.EN), weight: 2},
				{r: alignRunes(c.Keywords), weight: 2},
				{r: alignRunes(c.Category), weight: 1},
				{r: alignRunes(c.Key + " " + c.Value), weight: 1},
			},
		})
	}
	return ix
}

// Len — число элементов в индексе.
func (ix *Index) Len() int { return len(ix.items) }

// Default — список без запроса: сначала контролы, затем страницы.
func (ix *Index) Default() []Match {
	out := make([]Match, 0, len(ix.items))
	for _, it := range ix.items {
		if it.Kind == ItemControl {
			out = append(out, Match{Item: it, Start: -1, End: -1})
		}
	}
	for _, it := range ix.items {
		if it.Kind == ItemPage {
			out = append(out, Match{Item: it, Start: -1, End: -1})
		}
	}
	return out
}

// Search — нечёткий поиск. Все слова запроса должны совпасть; результат отсортирован по убыванию Score.
func (ix *Index) Search(query string) []Match {
	q := normalize(query)
	if q == "" {
		return ix.Default()
	}
	qw := make([][]rune, 0, 4)
	for _, w := range strings.Fields(q) {
		qw = append(qw, []rune(w))
	}
	out := make([]Match, 0, 32)
	for i := range ix.items {
		it := &ix.items[i]
		total, hs, he, ok := 0, -1, -1, true
		for _, w := range qw {
			best, s, e := it.best(w)
			if best == 0 {
				ok = false
				break
			}
			total += best
			if s >= 0 && hs < 0 {
				hs, he = s, e
			}
		}
		if ok {
			out = append(out, Match{Item: *it, Score: total, Start: hs, End: he})
		}
	}
	sort.SliceStable(out, func(a, b int) bool {
		if out[a].Score != out[b].Score {
			return out[a].Score > out[b].Score
		}
		return len([]rune(out[a].Item.Title)) < len([]rune(out[b].Item.Title))
	})
	return out
}

// best — лучший вес совпадения слова w по полям элемента и диапазон подсветки в заголовке.
func (it *Item) best(w []rune) (int, int, int) {
	best, hs, he := 0, -1, -1
	for fi := range it.fields {
		f := &it.fields[fi]
		sc, s, e := scoreField(f.r, w)
		if sc <= 0 {
			continue
		}
		if f.title && s >= 0 && hs < 0 {
			hs, he = s, e
		}
		if sc*f.weight > best {
			best = sc * f.weight
		}
	}
	return best, hs, he
}

// scoreField — вес совпадения слова q в поле hay: подстрока, затем подпоследовательность, затем опечатка.
func scoreField(hay, q []rune) (int, int, int) {
	if i := indexRunes(hay, q); i >= 0 {
		s := 100
		if i == 0 {
			s += 30
		}
		if i == 0 || hay[i-1] == ' ' {
			s += 20
		}
		return s, i, i + len(q)
	}
	if len(q) >= 2 {
		if s, a, b := subseqScore(hay, q); s > 0 {
			return s, a, b
		}
	}
	maxD := 0
	switch {
	case len(q) >= 8:
		maxD = 2
	case len(q) >= 4:
		maxD = 1
	}
	if maxD == 0 {
		return 0, -1, -1
	}
	best := 0
	for _, w := range words(hay) {
		if len(w) < 3 {
			continue
		}
		if d := damerau(q, w, maxD); d <= maxD {
			if s := 50 - 15*d; s > best {
				best = s
			}
		}
	}
	return best, -1, -1
}

// indexRunes — индекс первого вхождения needle в hay или -1.
func indexRunes(hay, needle []rune) int {
	if len(needle) == 0 || len(needle) > len(hay) {
		return -1
	}
	for i := 0; i+len(needle) <= len(hay); i++ {
		ok := true
		for j, r := range needle {
			if hay[i+j] != r {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}

// subseqScore — вес совпадения, когда буквы q идут по порядку с пропусками.
func subseqScore(hay, q []rune) (int, int, int) {
	qi, gaps, start := 0, 0, -1
	for i, r := range hay {
		if qi < len(q) && r == q[qi] {
			if start < 0 {
				start = i
			}
			qi++
			if qi == len(q) {
				s := 40 - 2*minInt(gaps, 10)
				return s, start, i + 1
			}
		} else if start >= 0 {
			gaps++
		}
	}
	return 0, -1, -1
}

// words — слова поля (разделитель — пробел).
func words(hay []rune) [][]rune {
	var out [][]rune
	start := -1
	for i, r := range hay {
		if r == ' ' {
			if start >= 0 {
				out = append(out, hay[start:i])
				start = -1
			}
		} else if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		out = append(out, hay[start:])
	}
	return out
}

// damerau — расстояние Дамерау—Левенштейна (OSA) с ранним выходом по max.
func damerau(a, b []rune, max int) int {
	if len(a) > len(b) {
		a, b = b, a
	}
	la, lb := len(a), len(b)
	if lb-la > max || la > 32 {
		return max + 1
	}
	var buf [3][33]int
	prev2, prev, cur := &buf[0], &buf[1], &buf[2]
	for i := 0; i <= la; i++ {
		prev[i] = i
	}
	for j := 1; j <= lb; j++ {
		cur[0] = j
		rowMin := cur[0]
		for i := 1; i <= la; i++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			v := cur[i-1] + 1
			if prev[i]+1 < v {
				v = prev[i] + 1
			}
			if prev[i-1]+cost < v {
				v = prev[i-1] + cost
			}
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				if prev2[i-2]+1 < v {
					v = prev2[i-2] + 1
				}
			}
			cur[i] = v
			if v < rowMin {
				rowMin = v
			}
		}
		if rowMin > max {
			return max + 1
		}
		prev2, prev, cur = prev, cur, prev2
	}
	return prev[la]
}

// alignRunes — нормализация по рунам один к одному: нижний регистр, ё→е, всё кроме букв и цифр — пробел.
// Длина результата равна длине исходной строки в рунах, поэтому индексы совпадения годятся для подсветки.
func alignRunes(s string) []rune {
	out := make([]rune, 0, len(s))
	for _, r := range strings.ToLower(s) {
		switch {
		case r == 'ё':
			r = 'е'
		case unicode.IsLetter(r) || unicode.IsDigit(r):
		default:
			r = ' '
		}
		out = append(out, r)
	}
	return out
}

// normalize — нормализованная строка запроса: буквы и цифры в нижнем регистре, один пробел между словами.
func normalize(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	space := false
	for _, r := range alignRunes(s) {
		if r == ' ' {
			if !space && b.Len() > 0 {
				b.WriteRune(' ')
			}
			space = true
			continue
		}
		space = false
		b.WriteRune(r)
	}
	return strings.TrimRight(b.String(), " ")
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
```

- [ ] **Step 4: Запустить тесты и бенчмарк**

Run: `go test ./... -v` затем `go test ./... -run XXX -bench BenchmarkSearch -benchmem`
Expected: PASS; бенчмарк показывает время на один поиск (записать в README после финального замера).

- [ ] **Step 5: Коммит**

```bash
git add search.go search_test.go
git commit -m "feat: fuzzy search over settings pages and controls"
```

---

### Task 3: Журнал изменений

**Files:**
- Create: `journal.go`
- Create: `journal_test.go`

**Interfaces:**
- Consumes: ничего.
- Produces: `type JournalEntry struct{ Seq int; TS, ID, Key, Value, Kind string; OldPresent bool; OldNum uint64; OldStr string; NewPresent bool; NewNum uint64; NewStr string; CreatedKeys []string; UndoOf int }`; `type Journal struct`; `func DefaultJournalPath() string`; `func OpenJournal(path string) (*Journal, error)`; `func (j *Journal) Append(e JournalEntry) error`; `func (j *Journal) Last() (JournalEntry, bool, error)`; `func (j *Journal) UndoLast(undo func(JournalEntry) error) (JournalEntry, bool, error)`.

- [ ] **Step 1: Написать падающие тесты**

```go
// FILE journal_test.go
package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestJournalRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "journal.jsonl")
	j, err := OpenJournal(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := j.Last(); err != nil || ok {
		t.Fatalf("пустой журнал: ok=%v err=%v", ok, err)
	}
	if err := j.Append(JournalEntry{ID: "a", Kind: "dword", NewNum: 1}); err != nil {
		t.Fatal(err)
	}
	if err := j.Append(JournalEntry{ID: "b", Kind: "dword", NewNum: 0}); err != nil {
		t.Fatal(err)
	}
	e, ok, err := j.Last()
	if err != nil || !ok || e.ID != "b" || e.Seq != 2 || e.TS == "" {
		t.Fatalf("Last: %+v ok=%v err=%v", e, ok, err)
	}
	var undone JournalEntry
	got, ok, err := j.UndoLast(func(x JournalEntry) error { undone = x; return nil })
	if err != nil || !ok || got.ID != "b" || undone.ID != "b" {
		t.Fatalf("UndoLast: %+v ok=%v err=%v", got, ok, err)
	}
	e, ok, err = j.Last()
	if err != nil || !ok || e.ID != "a" {
		t.Fatalf("после отмены Last: %+v ok=%v err=%v", e, ok, err)
	}
	if _, ok, err = j.UndoLast(func(JournalEntry) error { return nil }); err != nil || !ok {
		t.Fatalf("вторая отмена: ok=%v err=%v", ok, err)
	}
	if _, ok, err = j.Last(); err != nil || ok {
		t.Fatalf("после двух отмен: ok=%v err=%v", ok, err)
	}
}

func TestJournalSkipsCorruptLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.jsonl")
	if err := os.WriteFile(path, []byte("{битая строка\n{\"id\":\"ok\"}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	j, _ := OpenJournal(path)
	e, ok, err := j.Last()
	if err != nil || !ok || e.ID != "ok" {
		t.Fatalf("Last: %+v ok=%v err=%v", e, ok, err)
	}
}

func TestJournalUndoKeepsEntryOnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.jsonl")
	j, _ := OpenJournal(path)
	_ = j.Append(JournalEntry{ID: "a"})
	if _, _, err := j.UndoLast(func(JournalEntry) error { return os.ErrPermission }); err == nil {
		t.Fatal("ожидалась ошибка отмены")
	}
	if e, ok, _ := j.Last(); !ok || e.ID != "a" {
		t.Fatal("запись не должна считаться отменённой при ошибке")
	}
}
```

- [ ] **Step 2: Запустить тесты и убедиться, что они падают**

Run: `go test ./... -run TestJournal -v`
Expected: FAIL — `undefined: OpenJournal`.

- [ ] **Step 3: Реализовать journal.go**

```go
// FILE journal.go
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// JournalEntry — одна запись журнала. UndoOf > 0 — запись об отмене записи с этим Seq.
type JournalEntry struct {
	Seq         int      `json:"seq"`
	TS          string   `json:"ts"`
	ID          string   `json:"id"`
	Key         string   `json:"key"`
	Value       string   `json:"value,omitempty"`
	Kind        string   `json:"kind"`
	OldPresent  bool     `json:"old_present"`
	OldNum      uint64   `json:"old_num,omitempty"`
	OldStr      string   `json:"old_str,omitempty"`
	NewPresent  bool     `json:"new_present,omitempty"`
	NewNum      uint64   `json:"new_num,omitempty"`
	NewStr      string   `json:"new_str,omitempty"`
	CreatedKeys []string `json:"created_keys,omitempty"`
	UndoOf      int      `json:"undo_of,omitempty"`
}

// Journal — JSONL-журнал изменений в %LocalAppData%\Setti\journal.jsonl.
type Journal struct{ path string }

// DefaultJournalPath — путь журнала; переопределяется переменной окружения SETTI_JOURNAL.
func DefaultJournalPath() string {
	if p := os.Getenv("SETTI_JOURNAL"); p != "" {
		return p
	}
	return filepath.Join(os.Getenv("LocalAppData"), "Setti", "journal.jsonl")
}

// OpenJournal открывает журнал по пути (файл создаётся при первой записи).
func OpenJournal(path string) (*Journal, error) {
	if path == "" {
		return nil, errors.New("journal: пустой путь")
	}
	return &Journal{path: path}, nil
}

// Append дописывает запись в конец файла.
func (j *Journal) Append(e JournalEntry) error {
	f, err := os.OpenFile(j.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(j.path), 0o700); err != nil {
			return err
		}
		f, err = os.OpenFile(j.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return err
		}
	}
	defer f.Close()
	if e.TS == "" {
		e.TS = time.Now().UTC().Format(time.RFC3339Nano)
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = f.Write(append(b, '\n'))
	return err
}

// Last — последняя не отменённая запись. Второй результат false, если такой нет.
func (j *Journal) Last() (JournalEntry, bool, error) {
	f, err := os.Open(j.path)
	if errors.Is(err, os.ErrNotExist) {
		return JournalEntry{}, false, nil
	}
	if err != nil {
		return JournalEntry{}, false, err
	}
	defer f.Close()
	var entries []JournalEntry
	undone := map[int]bool{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var e JournalEntry
		if err := json.Unmarshal(line, &e); err != nil {
			continue
		}
		if e.UndoOf > 0 {
			undone[e.UndoOf] = true
			continue
		}
		e.Seq = len(entries) + 1
		entries = append(entries, e)
	}
	if err := sc.Err(); err != nil {
		return JournalEntry{}, false, err
	}
	for i := len(entries) - 1; i >= 0; i-- {
		if !undone[entries[i].Seq] {
			return entries[i], true, nil
		}
	}
	return JournalEntry{}, false, nil
}

// UndoLast откатывает последнюю не отменённую запись: вызывает undo и помечает запись отменённой.
// При ошибке undo запись остаётся не отменённой.
func (j *Journal) UndoLast(undo func(JournalEntry) error) (JournalEntry, bool, error) {
	e, ok, err := j.Last()
	if err != nil || !ok {
		return JournalEntry{}, false, err
	}
	if err := undo(e); err != nil {
		return JournalEntry{}, false, err
	}
	if err := j.Append(JournalEntry{UndoOf: e.Seq}); err != nil {
		return e, true, err
	}
	return e, true, nil
}
```

- [ ] **Step 4: Запустить тесты**

Run: `go test ./... -run TestJournal -v`
Expected: PASS (4 теста).

- [ ] **Step 5: Коммит**

```bash
git add journal.go journal_test.go
git commit -m "feat: JSONL change journal with undo of last entry"
```

---

### Task 4: Нативные контролы (реестр)

**Files:**
- Create: `controls.go`
- Create: `controls_test.go`

**Interfaces:**
- Consumes: `Control`, `Option`, `Kind`, `Notify`, `controls` (Task 1); `Journal`, `JournalEntry` (Task 3); Win32-обвязка из `win32.go`.
- Produces: `type State struct{ Index int; Present bool; Raw string }`; `func ReadControl(c *Control) (State, error)`; `func ApplyControl(c *Control, idx int, j *Journal) (JournalEntry, error)`; `func UndoEntry(e JournalEntry) error`; `func RefreshStates() []State`; `func findControl(id string) *Control`.

- [ ] **Step 1: Написать падающие тесты**

```go
// FILE controls_test.go
package main

import (
	"os"
	"testing"
	"time"
)

func TestReadControls(t *testing.T) {
	for i := range controls {
		c := &controls[i]
		st, err := ReadControl(c)
		if err != nil {
			t.Errorf("%s: %v", c.ID, err)
			continue
		}
		if st.Index < -1 || st.Index >= len(c.Options) {
			t.Errorf("%s: Index=%d", c.ID, st.Index)
		}
		if st.Raw == "" {
			t.Errorf("%s: пустой Raw", c.ID)
		}
	}
}

func TestWriteUndoRoundTrip(t *testing.T) {
	if os.Getenv("SETTI_TEST_WRITE") != "1" {
		t.Skip("запись в реестр только при SETTI_TEST_WRITE=1")
	}
	j, err := OpenJournal(t.TempDir() + `\journal.jsonl`)
	if err != nil {
		t.Fatal(err)
	}
	base := `Software\SettiTest\` + time.Now().Format("20060102150405")
	mk := func(id, val string, kind Kind, opts []Option) *Control {
		return &Control{ID: id, Key: base + `\` + id, Value: val, Kind: kind, Options: opts, Default: 0, Effect: "тест"}
	}
	dw := mk("dw", "V", KindDword, []Option{{Label: "0", Num: 0}, {Label: "1", Num: 1}})
	st := mk("st", "V", KindString, []Option{{Label: "off", Str: "0"}, {Label: "on", Str: "1"}})
	ky := mk("ky", "", KindKeyExists, []Option{{Label: "нет"}, {Label: "есть"}})

	for _, c := range []*Control{dw, st, ky} {
		for round := 0; round < 2; round++ {
			if _, err := ApplyControl(c, 1, j); err != nil {
				t.Fatalf("%s apply: %v", c.ID, err)
			}
			if s, err := ReadControl(c); err != nil || s.Index != 1 || !s.Present {
				t.Fatalf("%s после apply: %+v err=%v", c.ID, s, err)
			}
			if _, err := ApplyControl(c, 0, j); err != nil {
				t.Fatalf("%s apply 0: %v", c.ID, err)
			}
			if s, err := ReadControl(c); err != nil || s.Index != 0 {
				t.Fatalf("%s после apply 0: %+v err=%v", c.ID, s, err)
			}
			e, ok, err := j.Last()
			if err != nil || !ok {
				t.Fatalf("%s Last: ok=%v err=%v", c.ID, ok, err)
			}
			if err := UndoEntry(e); err != nil {
				t.Fatalf("%s undo: %v", c.ID, err)
			}
			if s, err := ReadControl(c); err != nil || s.Index != 1 {
				t.Fatalf("%s после undo: %+v err=%v", c.ID, s, err)
			}
			if _, ok, err := j.UndoLast(UndoEntry); err != nil || !ok {
				t.Fatalf("%s UndoLast: ok=%v err=%v", c.ID, ok, err)
			}
			if s, err := ReadControl(c); err != nil || s.Present {
				t.Fatalf("%s после полной отмены: %+v err=%v", c.ID, s, err)
			}
		}
	}
}
```

- [ ] **Step 2: Запустить тесты и убедиться, что они падают**

Run: `go test ./... -run 'TestReadControls|TestWriteUndoRoundTrip' -v`
Expected: FAIL — `undefined: ReadControl`.

- [ ] **Step 3: Реализовать controls.go**

Правила:
- `ReadControl`: `KindKeyExists` — состояние 1, если ключ открывается; `KindDword` — `GetIntegerValue`; `KindString` — `GetStringValue`. Отсутствие значения или ключа — не ошибка: `Index = c.Default`, `Present = false`, `Raw = "нет значения"`. Неизвестное значение — `Index = -1`, `Raw` показывает фактическое значение.
- `ApplyControl`: читает прежнее состояние; `ensureKey` создаёт недостающие подключи и возвращает их список (сверху вниз); пишет значение; для `KindKeyExists` вариант 1 — создать ключ и пустое значение по умолчанию, вариант 0 — удалить ключ целиком; добавляет запись в журнал; вызывает `notifyChange`.
- `UndoEntry`: восстанавливает прежнее значение (или удаляет значение, если его не было); удаляет созданные ключи в обратном порядке; для `KindKeyExists` — удаляет ключ, если его не было, либо пересоздаёт с прежним значением по умолчанию.
- `notifyChange`: `NotifyTheme` — `broadcastSettingChange("ImmersiveColorSet")`; `NotifyAnimation` — `SystemParametersInfoW(SPI_SETCLIENTAREAANIMATION, 0, value, SPIF_UPDATEINIFILE|SPIF_SENDCHANGE)`; `NotifyShell` — `SHChangeNotify(SHCNE_ASSOCCHANGED, SHCNF_IDLIST, 0, 0)`.

```go
// FILE controls.go
package main

import (
	"errors"
	"fmt"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// State — текущее состояние контрола.
type State struct {
	Index   int    // индекс варианта; -1 — значение не распознано
	Present bool   // значение (или ключ) существует в реестре
	Raw     string // что сейчас в реестре, для строки состояния
}

func kindName(k Kind) string {
	switch k {
	case KindDword:
		return "dword"
	case KindString:
		return "string"
	}
	return "key"
}

// ReadControl читает состояние контрола из HKCU. Отсутствие значения — не ошибка.
func ReadControl(c *Control) (State, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, c.Key, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return State{Index: c.Default, Raw: "нет значения"}, nil
	}
	if err != nil {
		return State{}, err
	}
	defer k.Close()
	switch c.Kind {
	case KindKeyExists:
		return State{Index: 1, Present: true, Raw: "ключ существует"}, nil
	case KindDword:
		v, _, err := k.GetIntegerValue(c.Value)
		if errors.Is(err, registry.ErrNotExist) {
			return State{Index: c.Default, Raw: "нет значения"}, nil
		}
		if err != nil {
			return State{}, err
		}
		idx := -1
		for i, o := range c.Options {
			if o.Num == v {
				idx = i
			}
		}
		return State{Index: idx, Present: true, Raw: fmt.Sprintf("%d", v)}, nil
	default:
		s, _, err := k.GetStringValue(c.Value)
		if errors.Is(err, registry.ErrNotExist) {
			return State{Index: c.Default, Raw: "нет значения"}, nil
		}
		if err != nil {
			return State{}, err
		}
		idx := -1
		for i, o := range c.Options {
			if o.Str == s {
				idx = i
			}
		}
		return State{Index: idx, Present: true, Raw: `"` + s + `"`}, nil
	}
}

// readRaw читает фактическое значение контрола: присутствие, число, строку.
func readRaw(c *Control) (present bool, num uint64, str string, err error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, c.Key, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return false, 0, "", nil
	}
	if err != nil {
		return false, 0, "", err
	}
	defer k.Close()
	var e error
	switch c.Kind {
	case KindKeyExists:
		str, _, e = k.GetStringValue("")
		if errors.Is(e, registry.ErrNotExist) {
			return true, 0, "", nil
		}
	case KindDword:
		num, _, e = k.GetIntegerValue(c.Value)
		if errors.Is(e, registry.ErrNotExist) {
			return false, 0, "", nil
		}
	default:
		str, _, e = k.GetStringValue(c.Value)
		if errors.Is(e, registry.ErrNotExist) {
			return false, 0, "", nil
		}
	}
	if e != nil {
		return false, 0, "", e
	}
	return true, num, str, nil
}

// ensureKey создаёт недостающие подключи пути относительно HKCU и возвращает созданные сверху вниз.
func ensureKey(path string) ([]string, error) {
	var created []string
	cur := ""
	for _, p := range strings.Split(path, `\`) {
		if p == "" {
			continue
		}
		if cur == "" {
			cur = p
		} else {
			cur += `\` + p
		}
		k, err := registry.OpenKey(registry.CURRENT_USER, cur, registry.QUERY_VALUE)
		if err == nil {
			k.Close()
			continue
		}
		if !errors.Is(err, registry.ErrNotExist) {
			return created, err
		}
		nk, _, err := registry.CreateKey(registry.CURRENT_USER, cur, registry.SET_VALUE|registry.QUERY_VALUE)
		if err != nil {
			return created, err
		}
		nk.Close()
		created = append(created, cur)
	}
	return created, nil
}

// deleteTree удаляет ключ со всеми значениями и подключами. Отсутствие ключа — не ошибка.
func deleteTree(path string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, path, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE|registry.SET_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	names, err := k.ReadSubKeyNames(-1)
	if err != nil {
		k.Close()
		return err
	}
	values, err := k.ReadValueNames(-1)
	if err != nil {
		k.Close()
		return err
	}
	for _, v := range values {
		if err := k.DeleteValue(v); err != nil && !errors.Is(err, registry.ErrNotExist) {
			k.Close()
			return err
		}
	}
	k.Close()
	for _, n := range names {
		if err := deleteTree(path + `\` + n); err != nil {
			return err
		}
	}
	err = registry.DeleteKey(registry.CURRENT_USER, path)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	return err
}

// ApplyControl записывает вариант idx, добавляет запись в журнал и уведомляет систему.
func ApplyControl(c *Control, idx int, j *Journal) (JournalEntry, error) {
	if idx < 0 || idx >= len(c.Options) {
		return JournalEntry{}, fmt.Errorf("controls: вариант %d вне диапазона у %s", idx, c.ID)
	}
	opt := c.Options[idx]
	oldPresent, oldNum, oldStr, err := readRaw(c)
	if err != nil {
		return JournalEntry{}, err
	}
	e := JournalEntry{
		ID: c.ID, Key: c.Key, Value: c.Value, Kind: kindName(c.Kind),
		OldPresent: oldPresent, OldNum: oldNum, OldStr: oldStr,
		NewNum: opt.Num, NewStr: opt.Str,
	}
	if c.Kind == KindKeyExists && idx == 0 {
		if err := deleteTree(c.Key); err != nil {
			return e, err
		}
	} else {
		created, err := ensureKey(c.Key)
		e.CreatedKeys = created
		if err != nil {
			return e, err
		}
		k, err := registry.OpenKey(registry.CURRENT_USER, c.Key, registry.SET_VALUE)
		if err != nil {
			return e, err
		}
		switch c.Kind {
		case KindKeyExists:
			err = k.SetStringValue("", "")
		case KindDword:
			err = k.SetDWordValue(c.Value, uint32(opt.Num))
		default:
			err = k.SetStringValue(c.Value, opt.Str)
		}
		k.Close()
		if err != nil {
			return e, err
		}
		e.NewPresent = true
	}
	if j != nil {
		if err := j.Append(e); err != nil {
			return e, err
		}
	}
	notifyChange(c, idx)
	return e, nil
}

// UndoEntry возвращает реестр к состоянию до записи журнала.
func UndoEntry(e JournalEntry) error {
	switch e.Kind {
	case "key":
		if !e.NewPresent {
			if !e.OldPresent {
				return nil
			}
			if _, err := ensureKey(e.Key); err != nil {
				return err
			}
			k, err := registry.OpenKey(registry.CURRENT_USER, e.Key, registry.SET_VALUE)
			if err != nil {
				return err
			}
			err = k.SetStringValue("", e.OldStr)
			k.Close()
			return err
		}
		if e.OldPresent {
			k, err := registry.OpenKey(registry.CURRENT_USER, e.Key, registry.SET_VALUE)
			if err != nil {
				return err
			}
			err = k.SetStringValue("", e.OldStr)
			k.Close()
			return err
		}
		for i := len(e.CreatedKeys) - 1; i >= 0; i-- {
			if err := registry.DeleteKey(registry.CURRENT_USER, e.CreatedKeys[i]); err != nil && !errors.Is(err, registry.ErrNotExist) {
				return err
			}
		}
		return nil
	case "dword", "string":
		k, err := registry.OpenKey(registry.CURRENT_USER, e.Key, registry.SET_VALUE|registry.QUERY_VALUE)
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		switch {
		case !e.OldPresent:
			err = k.DeleteValue(e.Value)
			if errors.Is(err, registry.ErrNotExist) {
				err = nil
			}
		case e.Kind == "dword":
			err = k.SetDWordValue(e.Value, uint32(e.OldNum))
		default:
			err = k.SetStringValue(e.Value, e.OldStr)
		}
		k.Close()
		if err != nil {
			return err
		}
		for i := len(e.CreatedKeys) - 1; i >= 0; i-- {
			_ = registry.DeleteKey(registry.CURRENT_USER, e.CreatedKeys[i])
		}
		return nil
	}
	return fmt.Errorf("controls: неизвестный тип записи %q", e.Kind)
}

// notifyChange сообщает системе об изменении настройки.
func notifyChange(c *Control, idx int) {
	switch c.Notify {
	case NotifyTheme:
		broadcastSettingChange("ImmersiveColorSet")
	case NotifyAnimation:
		var on uintptr
		if idx == 1 {
			on = 1
		}
		pSystemParametersInfoW.Call(spiSetClientAreaAnimation, 0, on, spifUpdateIniFile|spifSendChange)
	case NotifyShell:
		pSHChangeNotify.Call(shcneAssocChanged, shcnfIdList, 0, 0)
	}
}

// RefreshStates перечитывает состояние всех контролов.
func RefreshStates() []State {
	out := make([]State, len(controls))
	for i := range controls {
		st, err := ReadControl(&controls[i])
		if err != nil {
			st = State{Index: -1, Raw: "ошибка: " + err.Error()}
		}
		out[i] = st
	}
	return out
}

// findControl возвращает контрол по ID или nil.
func findControl(id string) *Control {
	for i := range controls {
		if controls[i].ID == id {
			return &controls[i]
		}
	}
	return nil
}
```

- [ ] **Step 4: Запустить тесты**

Run: `go test ./... -run 'TestReadControls|TestWriteUndoRoundTrip' -v`
Expected: `TestReadControls` PASS; `TestWriteUndoRoundTrip` SKIP (нет `SETTI_TEST_WRITE`). Затем `SETTI_TEST_WRITE=1 go test ./... -run TestWriteUndoRoundTrip -v` — только в CI.

- [ ] **Step 5: Коммит**

```bash
git add controls.go controls_test.go
git commit -m "feat: native HKCU controls with journaled apply and undo"
```

---

### Task 5: Окно, поиск, хоткей

**Files:**
- Modify: `win32.go` (добавить процедуры и константы)
- Create: `main.go`

**Interfaces:**
- Consumes: `Index`, `Match`, `NewIndex` (Task 2); `State`, `ReadControl`, `ApplyControl`, `UndoEntry`, `RefreshStates` (Task 4); `Journal`, `OpenJournal`, `DefaultJournalPath`, `JournalEntry` (Task 3); `pages`, `controls` (Task 1).
- Produces: `func main()`; флаги `--list`, `--bench`, `--shot <png>`, `--shot-query <q>`, `--hotkey <spec>`, `--no-hotkey`, `--journal <path>`, `--dry-run`.

- [ ] **Step 1: Дополнить win32.go**

Добавить процедуры: `SetBkColor`, `RegisterHotKey`, `UnregisterHotKey`, `SendMessageTimeoutW`, `FindWindowW`, `SetForegroundWindow`, `IsWindowVisible` (user32); `CreateMutexW`, `AttachConsole` (kernel32); `SHChangeNotify` (shell32); `GetTextExtentPoint32W` (gdi32). Константы: `wmCreate = 0x0001`, `wmHotKey = 0x0312`, `wmDpiChanged = 0x02E0`, `wmLButtonDblClk = 0x0203`, `wmApp = 0x8000`, `wmShow = wmApp + 1`, `wmCapture = wmApp + 2`, `modAlt = 0x0001`, `modControl = 0x0002`, `modShift = 0x0004`, `modWin = 0x0008`, `modNoRepeat = 0x4000`, `swHide = 0`, `swShow = 5`, `vkSpace = 0x20`, `spiSetClientAreaAnimation = 0x1043`, `spifUpdateIniFile = 0x01`, `spifSendChange = 0x02`, `shcneAssocChanged = 0x08000000`, `shcnfIdList = 0x0000`, `smtoAbortIfHung = 0x0002`, `hwndBroadcast = 0xFFFF`, `dpiAwarePerMonitorV2 = -4`, `pwRenderFullContent = 2`, `dtRight = 0x0002`. Тип `size`. Функции:

```go
func gw(v int) uintptr { return uintptr(v) }

func makeFontPx(face string, px, weight int) uintptr {
	var lf logFontW
	lf.Height = -int32(px)
	lf.Weight = int32(weight)
	lf.CharSet = 1
	lf.Quality = 5
	copy(lf.FaceName[:], u16(face))
	h, _, _ := pCreateFontIndirectW.Call(uintptr(unsafe.Pointer(&lf)))
	return h
}

func broadcastSettingChange(section string) {
	s := u16(section)
	var res uintptr
	pSendMessageTimeoutW.Call(hwndBroadcast, wmSettingChange, 0, uintptr(unsafe.Pointer(&s[0])), smtoAbortIfHung, 1000, uintptr(unsafe.Pointer(&res)))
}
```

Run: `gofmt -w win32.go; go vet ./...`
Expected: без ошибок.

- [ ] **Step 2: Написать main.go**

Состав: разбор флагов; `--list` печатает TSV `page<TAB>uri<TAB>ru<TAB>en<TAB>category` и `control<TAB>id<TAB>ru<TAB>state`; `--bench` печатает JSON (время сборки индекса, чтения контролов, медиана, p99 и максимум поиска по 8 запросам × 1000 повторов, число элементов); `--shot` после первого кадра снимает окно через `PrintWindow` в PNG; `--shot-query` задаёт запрос для снимка; `--hotkey` задаёт хоткей (формат `Ctrl+Alt+Space`, клавиша — буква A–Z или `Space`); `--no-hotkey` отключает хоткей; `--journal` задаёт путь журнала; `--dry-run` — при действии над контролом запись в реестр и журнал не выполняется, в строке состояния показывается, что изменилось бы. Вывод `--list` и `--bench` пишется в стандартный вывод, а если он недоступен — в консоль родителя через `AttachConsole`.

Окно: класс `SettiWindow`, 760×560, `WS_OVERLAPPEDWINDOW`, `SetProcessDpiAwarenessContext`, тёмная тема по `SystemUsesLightTheme`; поле `EDIT` с подсказкой «Поиск настроек…» и подклассом для клавиш; список рисуется в `WM_PAINT` с двойной буферизацией; `WM_ERASEBKGND` возвращает 1. Клавиши в подклассе `EDIT`: `↑/↓` — выбор, `Ctrl+Home/Ctrl+End` — начало и конец, `PageUp/PageDown` — страница, `Enter` — открыть страницу или переключить контрол, `Ctrl+Z` — отменить последнее изменение, `Esc` — скрыть окно при активном хоткее, иначе выйти. Мышь: `WM_LBUTTONDOWN` — выбор строки, `WM_LBUTTONDBLCLK` — действие, `WM_MOUSEWHEEL` — прокрутка по 3 строки. Хоткей: `RegisterHotKey`; `WM_HOTKEY` — показать или скрыть окно. Один экземпляр: `CreateMutexW`; если мьютекс уже существует — `FindWindowW` + `PostMessageW(hwnd, wmShow)` и выход. Строка состояния: для выбранного контрола — `HKCU\<Key>\<Value> = <Raw> · <Effect>`; для страницы — `Enter — открыть <URI>`.

```go
// FILE main.go
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"sort"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	className = "SettiWindow"
	mutexName = "SettiSingleInstance"
	titleText = "Setti — настройки Windows"

	winW, winH = 760, 560
	rowH       = 52 // высота строки списка при 96 dpi
	searchH    = 48 // высота области поиска
	statusH    = 30 // высота строки состояния
	padX       = 14
	scrollW    = 6

	editID = 1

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
}

var (
	wndProcCB = syscall.NewCallback(wndProc)
	editCB    = syscall.NewCallback(editProc)
	current   *app // состояние окна; глобальная ссылка, чтобы сборщик мусора его не освободил
)

func main() {
	list := flag.Bool("list", false, "напечатать каталог и выйти")
	bench := flag.Bool("bench", false, "напечатать замеры и выйти")
	var o options
	flag.StringVar(&o.shot, "shot", "", "сохранить снимок окна в PNG и выйти")
	flag.StringVar(&o.shotQuery, "shot-query", "", "запрос для снимка")
	flag.StringVar(&o.hotkeySpec, "hotkey", "Ctrl+Alt+Space", "хоткей вызова, например Ctrl+Alt+Space")
	flag.BoolVar(&o.noHotkey, "no-hotkey", false, "не регистрировать хоткей")
	flag.StringVar(&o.journal, "journal", DefaultJournalPath(), "путь журнала")
	flag.BoolVar(&o.dryRun, "dry-run", false, "не писать в реестр и журнал")
	cli := &cliWriter{}
	flag.CommandLine.SetOutput(cli)
	flag.Parse()

	switch {
	case *list:
		printList(cli)
	case *bench:
		printBench(cli)
	default:
		run(o)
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

func printList(w *cliWriter) {
	for _, p := range pages {
		fmt.Fprintf(w, "page\t%s\t%s\t%s\t%s\n", p.URI, p.RU, p.EN, p.Category)
	}
	states := RefreshStates()
	for i, c := range controls {
		fmt.Fprintf(w, "control\t%s\t%s\t%s\n", c.ID, c.RU, states[i].Raw)
	}
}

func printBench(w *cliWriter) {
	t0 := time.Now()
	ix := NewIndex(pages, controls)
	build := time.Since(t0)
	t1 := time.Now()
	RefreshStates()
	read := time.Since(t1)
	queries := []string{"тема", "bluetooth", "сеть", "экран", "буфер", "панель задач", "дисплй", "ms settings display"}
	const reps = 1000
	lat := make([]time.Duration, 0, len(queries)*reps)
	for r := 0; r < reps; r++ {
		for _, q := range queries {
			s := time.Now()
			ix.Search(q)
			lat = append(lat, time.Since(s))
		}
	}
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	us := func(d time.Duration) float64 { return float64(d.Nanoseconds()) / 1000 }
	fmt.Fprintf(w, "{\"items\":%d,\"pages\":%d,\"controls\":%d,\"index_build_us\":%d,\"controls_read_us\":%d,\"search_median_us\":%.1f,\"search_p99_us\":%.1f,\"search_max_us\":%.1f,\"queries\":%d,\"reps\":%d}\n",
		ix.Len(), len(pages), len(controls), build.Microseconds(), read.Microseconds(),
		us(lat[len(lat)/2]), us(lat[len(lat)*99/100]), us(lat[len(lat)-1]), len(queries), reps)
}

func run(o options) {
	name := u16(mutexName)
	if _, _, err := pCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(&name[0]))); err == windows.ERROR_ALREADY_EXISTS {
		cls := u16(className)
		if hw, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(&cls[0])), 0); hw != 0 {
			pPostMessageW.Call(hw, wmShow, 0, 0)
		}
		return
	}
	pSetProcessDpiAwarenessContext.Call(gw(dpiAwarePerMonitorV2))

	current = &app{dpi: 96, dryRun: o.dryRun, shotPath: o.shot}
	current.journal, _ = OpenJournal(o.journal)
	current.index = NewIndex(pages, controls)
	current.results = current.index.Default()
	current.states = RefreshStates()

	hInst, _, _ := pGetModuleHandleW.Call(0)
	cls := u16(className)
	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		Style:         0x0003, // CS_HREDRAW | CS_VREDRAW
		LpfnWndProc:   wndProcCB,
		HInstance:     hInst,
		HCursor:       loadCursor(),
		LpszClassName: &cls[0],
	}
	if r, _, _ := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		fmt.Fprintln(os.Stderr, "setti: не удалось зарегистрировать класс окна")
		os.Exit(1)
	}
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	title := u16(titleText)
	hwnd, _, _ := pCreateWindowExW.Call(0,
		uintptr(unsafe.Pointer(&cls[0])),
		uintptr(unsafe.Pointer(&title[0])),
		wsOverlappedWindow,
		uintptr((int(sw)-winW)/2), uintptr((int(sh)-winH)/2), winW, winH,
		0, 0, hInst, 0)
	if hwnd == 0 {
		fmt.Fprintln(os.Stderr, "setti: не удалось создать окно")
		os.Exit(1)
	}

	if !o.noHotkey {
		mods, vk, ok := parseHotkey(o.hotkeySpec)
		switch {
		case !ok:
			current.status = "Не удалось разобрать хоткей " + o.hotkeySpec
		default:
			if r, _, _ := pRegisterHotKey.Call(hwnd, 1, mods|modNoRepeat, vk); r != 0 {
				current.hotkey = true
			} else {
				current.status = "Хоткей " + o.hotkeySpec + " занят другим приложением"
			}
		}
	}

	pShowWindow.Call(hwnd, swShow)
	pUpdateWindow.Call(hwnd)
	pSetFocus.Call(current.edit)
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
	if app.dark {
		v := uint32(1)
		pDwmSetWindowAttribute.Call(hwnd, 20, uintptr(unsafe.Pointer(&v)), 4) // DWMWA_USE_IMMERSIVE_DARK_MODE
	}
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
	cue := u16("Поиск настроек…")
	pSendMessageW.Call(app.edit, emSetCueBanner, 1, uintptr(unsafe.Pointer(&cue[0])))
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
	app.dark = systemDark()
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
	if double {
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
		app.status = "Открыто: " + p.RU
		app.invalidate()
		return
	}
	c := &controls[m.Item.Index]
	next := (app.states[m.Item.Index].Index + 1) % len(c.Options)
	if app.dryRun {
		app.status = "dry-run: " + c.RU + " → " + c.Options[next].Label
		app.invalidate()
		return
	}
	if _, err := ApplyControl(c, next, app.journal); err != nil {
		app.status = "Ошибка: " + err.Error()
	} else {
		app.states = RefreshStates()
		app.status = "Изменено: " + c.Options[next].Label + " · Ctrl+Z — отменить"
	}
	app.invalidate()
}

func (app *app) undo() {
	if app.dryRun {
		app.status = "dry-run: отмена не выполняется"
		app.invalidate()
		return
	}
	e, ok, err := app.journal.UndoLast(UndoEntry)
	switch {
	case err != nil:
		app.status = "Ошибка отмены: " + err.Error()
	case !ok:
		app.status = "Отменять нечего"
	default:
		app.status = "Отменено: " + e.ID
		if c := findControl(e.ID); c != nil {
			app.status = "Отменено: " + c.RU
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
	if m.Start >= 0 && m.End > m.Start && m.End <= len(title) {
		x1 := x + app.textWidth(hdc, title[:m.Start])
		x2 := x + app.textWidth(hdc, title[:m.End])
		pSetTextColor.Call(hdc, app.th.text)
		app.text(hdc, title[:m.Start], x, ty, tw, app.px(20), textFlags)
		pSetTextColor.Call(hdc, app.th.accent)
		app.text(hdc, title[m.Start:m.End], x1, ty, tw, app.px(20), textFlags)
		pSetTextColor.Call(hdc, app.th.text)
		app.text(hdc, title[m.End:], x2, ty, tw, app.px(20), textFlags)
	} else {
		pSetTextColor.Call(hdc, app.th.text)
		app.text(hdc, title, x, ty, tw, app.px(20), textFlags)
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
	return m.Item.Category + " · " + controls[m.Item.Index].Effect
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
	label := "не задано"
	if st.Index >= 0 && st.Index < len(c.Options) {
		label = c.Options[st.Index].Label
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
		right = fmt.Sprintf("%d из %d", len(app.results), app.index.Len())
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
		return "Enter — открыть " + pages[m.Item.Index].URI
	}
	c := &controls[m.Item.Index]
	v := ""
	if c.Value != "" {
		v = `\` + c.Value
	}
	return `HKCU\` + c.Key + v + " = " + app.states[m.Item.Index].Raw + " · " + c.Effect
}

func (app *app) captureShot() {
	pUpdateWindow.Call(app.hwnd)
	w, h := app.cw, app.ch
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
```

Run: `go build -ldflags="-H=windowsgui -s -w" -o setti.exe .`
Expected: сборка без ошибок.

- [ ] **Step 3: Проверить без окна**

Run: `.\setti.exe --list | Measure-Object -Line; .\setti.exe --bench`
Expected: `--list` печатает не меньше 220 строк; `--bench` печатает JSON с числами.

- [ ] **Step 4: Снять скриншот и посмотреть его**

Run: `.\setti.exe --shot shot-empty.png; .\setti.exe --shot shot-theme.png --shot-query "тёмная тема"`
Expected: два PNG; открыть оба и убедиться, что видны поле поиска, список, строка состояния и переключатели.

- [ ] **Step 5: Коммит**

```bash
git add win32.go main.go
git commit -m "feat: native window with instant search, toggles and hotkey"
```

---

### Task 6: Замеры, README, CI

**Files:**
- Create: `README.md`
- Create: `LICENSE`
- Create: `.github/workflows/ci.yml`
- Create: `.github/workflows/release.yml`
- Modify: `.gitignore`

**Interfaces:**
- Consumes: собранный `setti.exe`.
- Produces: README с измеренными числами; CI на `windows-latest`; релиз по тегу `v*`.

- [ ] **Step 1: Измерить холодный старт одним харнессом**

Харнесс (PowerShell + `Add-Type`): `EnumWindows` + `IsWindowVisible` + `GetWindowThreadProcessId` + `GetWindowRect`, опрос раз в 1 мс до появления видимого окна нужного PID; запуск через `Start-Process -PassThru`; `Stop-Process` только для процессов, запущенных скриптом. Прогнать n=20 для `setti.exe` и n=20 для `ms-settings:display`. Записать медиану, min, max.

Expected: по одной строке на цель; числа сохранить для README.

- [ ] **Step 2: Измерить память и размер бинарника**

Run: `(Get-Item setti.exe).Length`; рабочий набор — `Get-Process setti` после запуска, `WorkingSet64`.
Expected: числа для README.

- [ ] **Step 3: Написать README.md**

Разделы: что это; зачем (сравнение с «Параметрами»); замеры (таблица: холодный старт, поиск, память, размер бинарника — у каждого числа метод и n); что умеет; чего не делает (не деблоатер, не оптимизатор); управление; флаги; каталог (число страниц и контролов); проверка и ограничения (запись и отмена проверены в CI; эффект на машине пользователя не измерялся); лицензия.

- [ ] **Step 4: LICENSE (AGPL-3.0-or-later) и `.gitignore`**

`.gitignore` дополнить: `setti.exe`, `*.png` в корне (скриншоты), `shot-*.png`.

- [ ] **Step 5: CI и релиз**

```yaml
# .github/workflows/ci.yml
name: ci
on: [push, pull_request]
jobs:
  test:
    runs-on: windows-latest
    env:
      SETTI_TEST_WRITE: "1"
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.27'
          cache: true
      - run: go vet ./...
      - run: go test ./... -v
      - run: go build -ldflags="-H=windowsgui -s -w" -o setti.exe .
```

```yaml
# .github/workflows/release.yml
name: release
on:
  push:
    tags: ['v*']
jobs:
  release:
    runs-on: windows-latest
    permissions:
      contents: write
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.27'
      - run: go build -ldflags="-H=windowsgui -s -w" -o setti.exe .
      - uses: softprops/action-gh-release@v2
        with:
          files: setti.exe
```

- [ ] **Step 6: Удалить прототипы и собрать всё**

Run: `rm -r _proto`; `go vet ./...; go test ./...; go build -ldflags="-H=windowsgui -s -w" -o setti.exe .`
Expected: всё зелёное.

- [ ] **Step 7: Коммит**

```bash
git add -A
git commit -m "docs: README with measured numbers, AGPL-3.0-or-later license, CI and release workflows"
```

---

### Task 7: Показ пользователю и публикация

- [ ] **Step 1:** Показать пользователю точное имя репозитория, список файлов и содержимое README. Дождаться подтверждения.
- [ ] **Step 2:** Создать репозиторий на github.com/Balanov через подключённый коннектор, загрузить файлы, запустить workflow релиза по тегу `v0.1.0`.
- [ ] **Step 3:** Продвижение: Show HN, профильные сабреддиты, awesome-списки. Собрать статистику: звёзды, форки, скачивания ассетов релиза.

---

## Отклонения реализации от плана

Записано после выполнения задач 1–5.

- **`Default` в `Control`** — индекс варианта из `Options`, а не значение (у `explorer.hidden` и `explorer.launchto` значения вариантов не 0/1).
- **GDI-процедуры** привязаны к `gdi32.dll`, а не к `user32.dll` (`CreateCompatibleDC`, `CreateCompatibleBitmap`, `SelectObject`, `BitBlt`, `DeleteObject`, `DeleteDC`, `SetTextColor`, `SetBkMode`, `SetBkColor`).
- **Состояние окна** — в глобальной переменной `current`, без `SetWindowLongPtr(GWLP_USERDATA)` и без `unsafe.Pointer(uintptr)`: иначе `go vet` ругается на `unsafeptr`.
- **Поиск:** `Match.Item` — указатель; слова полей считаются при сборке индекса; индекс строится лениво при первом вводе; пустой запрос возвращает `defaultResults()` (без индекса); подсветка — список позиций совпавших рун (`Match.Hi`), а не диапазон; веса полей 6/4/4/2/1 (заголовок, EN, ключевые слова, категория, URI); совпадение с пропусками стоит 3 очка за пропущенную букву и отбрасывается при неположительном весе; двухбуквенный запрос засчитывается, только если первая буква начинает слово.
- **`--bench`** измеряет средние по пакетам повторов и печатает шаг таймера: на этой машине таймер тикает раз в ~0,5 мс, одиночные замеры бессмысленны.
- **`--shot`** снимает окно через `GetWindowRect` + `PrintWindow(PW_RENDERFULLCONTENT)` (с заголовком и строкой состояния); подсказка поля поиска рисуется вручную — системная `EM_SETCUEBANNER` в тёмной теме не видна.
- **Клик:** переключатель и подпись состояния справа срабатывают с одного клика; в стиль класса добавлен `CS_DBLCLKS`; двойной клик по области состояния не переключает обратно.
- **Подсказка про хоткей** в строке состояния на первые 6 секунд (таймер `WM_TIMER`).
- **Тесты логики окна без окна** (`main_test.go`): стартовый список, прокрутка, клик, активация и отмена в `--dry-run`, разбор хоткея; путь записи и отмены через методы окна — только при `SETTI_TEST_WRITE=1`.
- **Каталог:** `system.clipboard` — по умолчанию выключено (`EnableClipboardHistory` отсутствует или 0); `taskbar.search` — по умолчанию «Поле» (2), добавлен четвёртый вариант «Значок с подписью» (3).

