// Copyright (C) 2026 Balanov (https://github.com/Balanov)
// SPDX-License-Identifier: AGPL-3.0-or-later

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
	ix := NewIndex(pages, controls, LangRU)
	m := ix.Search("дисплей")
	if len(m) == 0 || m[0].Item.Kind != ItemPage || pages[m[0].Item.Index].URI != "ms-settings:display" {
		t.Fatalf("ожидалась страница display первой, получено %d результатов", len(m))
	}
	if len(m[0].Hi) != len([]rune("дисплей")) {
		t.Errorf("нет подсветки: %+v", m[0])
	}
}

func TestSearchHighlight(t *testing.T) {
	ix := NewIndex(pages, controls, LangRU)
	eq := func(got []uint16, want ...int) bool {
		if len(got) != len(want) {
			return false
		}
		for i, v := range want {
			if int(got[i]) != v {
				return false
			}
		}
		return true
	}
	find := func(m []Match, title string) *Match {
		for i := range m {
			if m[i].Item.Title == title {
				return &m[i]
			}
		}
		return nil
	}
	// Подстрока: подсвечено ровно слово.
	if m := find(ix.Search("дисплей"), "Дисплей"); m == nil || !eq(m.Hi, 0, 1, 2, 3, 4, 5, 6) {
		t.Errorf("подстрока: %+v", m)
	}
	// Опечатка: подсвечены совпавшие буквы, пропущенная не подсвечена.
	if m := find(ix.Search("дисплй"), "Дисплей"); m == nil || !eq(m.Hi, 0, 1, 2, 3, 4, 6) {
		t.Errorf("опечатка: %+v", m)
	}
	// Подпоследовательность: подсвечены только совпавшие буквы.
	if m := find(ix.Search("bt"), "Bluetooth"); m == nil || !eq(m.Hi, 0, 4) {
		t.Errorf("подпоследовательность: %+v", m)
	}
	// Два слова: позиции обоих слов по возрастанию.
	if m := find(ix.Search("панель задач"), "Панель задач"); m == nil || !eq(m.Hi, 0, 1, 2, 3, 4, 5, 7, 8, 9, 10, 11) {
		t.Errorf("два слова: %+v", m)
	}
}

func TestSearchDropsScatteredNoise(t *testing.T) {
	ix := NewIndex(pages, controls, LangRU)
	// Буквы «дисплей» размазаны по двум словам — это шум, а не совпадение.
	for _, m := range ix.Search("дисплей") {
		if m.Item.Title == "Диагностика приложений" {
			t.Error("шум: «Диагностика приложений» попала в результаты по «дисплей»")
		}
	}
	if !hasURI(ix.Search("bt"), "ms-settings:bluetooth") {
		t.Error("сокращение «bt» не нашло bluetooth")
	}
}

func TestSearchEnglish(t *testing.T) {
	ix := NewIndex(pages, controls, LangRU)
	if !hasURI(ix.Search("bluetooth"), "ms-settings:bluetooth") {
		t.Error("bluetooth не найден")
	}
	if !hasURI(ix.Search("night light"), "ms-settings:nightlight") {
		t.Error("night light не найден")
	}
}

func TestSearchTypo(t *testing.T) {
	ix := NewIndex(pages, controls, LangRU)
	if !hasURI(ix.Search("дисплй"), "ms-settings:display") {
		t.Error("опечатка «дисплй» не найдена")
	}
	if !hasURI(ix.Search("bluethooth"), "ms-settings:bluetooth") {
		t.Error("перестановка «bluethooth» не найдена")
	}
}

func TestSearchControl(t *testing.T) {
	ix := NewIndex(pages, controls, LangRU)
	if !hasControl(ix.Search("тёмная тема"), "theme.apps") {
		t.Error("контрол темы не найден по «тёмная тема»")
	}
	if !hasControl(ix.Search("расширения файлов"), "explorer.ext") {
		t.Error("контрол расширений не найден")
	}
}

func TestSearchAllWordsRequired(t *testing.T) {
	ix := NewIndex(pages, controls, LangRU)
	if hasURI(ix.Search("bluetooth принтер"), "ms-settings:bluetooth") {
		t.Error("лишнее слово не должно давать совпадение")
	}
}

func TestSearchEmptyAndNone(t *testing.T) {
	ix := NewIndex(pages, controls, LangRU)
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

func BenchmarkCatalogLoad(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		loadPages()
		loadControls()
	}
}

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
