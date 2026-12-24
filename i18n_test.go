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
