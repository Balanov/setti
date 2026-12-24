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
		if p.Name.RU == "" || p.Name.EN == "" || p.Category.RU == "" || p.Category.EN == "" {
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
				if p.Name.RU != ru {
					t.Errorf("%s: RU %q, ожидалось %q", uri, p.Name.RU, ru)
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
		if c.Name.RU == "" || c.Name.EN == "" || c.Effect.RU == "" || c.Effect.EN == "" ||
			c.Category.RU == "" || c.Category.EN == "" || c.Key == "" {
			t.Errorf("пустое поле у %q", c.ID)
		}
		if len(c.Options) < 2 {
			t.Errorf("у %q вариантов %d, нужно не меньше 2", c.ID, len(c.Options))
		}
		if c.Default < -1 || c.Default >= len(c.Options) {
			t.Errorf("у %q Default=%d вне диапазона", c.ID, c.Default)
		}
		for _, o := range c.Options {
			if o.Label.RU == "" || o.Label.EN == "" {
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
		if got := categoryOf(uri).RU; got != want {
			t.Errorf("%s: %q, ожидалось %q", uri, got, want)
		}
	}
}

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
