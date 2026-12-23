// Copyright (C) 2026 Balanov (https://github.com/Balanov)
// SPDX-License-Identifier: AGPL-3.0-or-later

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
		"ms-settings:display":       "Дисплей",
		"ms-settings:bluetooth":     "Bluetooth",
		"ms-settings:network-wifi":  "Wi-Fi",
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
		"ms-settings:network-wifi":           "Сеть и Интернет",
		"ms-settings:privacy-location":       "Конфиденциальность",
		"ms-settings:personalization-colors": "Персонализация",
		"ms-settings:gaming-gamemode":        "Игры",
		"ms-settings:easeofaccess-magnifier": "Специальные возможности",
		"ms-settings:windowsupdate-options":  "Обновление и безопасность",
		"ms-settings:regionlanguage":         "Время и язык",
		"ms-settings:signinoptions":          "Учётные записи",
		"ms-settings:appsfeatures":           "Приложения",
		"ms-settings:display":                "Система",
	} {
		if got := categoryOf(uri); got != want {
			t.Errorf("%s: %q, ожидалось %q", uri, got, want)
		}
	}
}
