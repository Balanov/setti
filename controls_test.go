//go:build windows

// Copyright (C) 2026 Balanov (https://github.com/Balanov)
// SPDX-License-Identifier: AGPL-3.0-or-later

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
		if st.Raw.RU == "" || st.Raw.EN == "" {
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
		return &Control{ID: id, Key: base + `\` + id, Value: val, Kind: kind, Options: opts, Default: 0, Effect: plain("test")}
	}
	dw := mk("dw", "V", KindDword, []Option{{Label: plain("0"), Num: 0}, {Label: plain("1"), Num: 1}})
	st := mk("st", "V", KindString, []Option{{Label: plain("off"), Str: "0"}, {Label: plain("on"), Str: "1"}})
	ky := mk("ky", "", KindKeyExists, []Option{{Label: plain("no")}, {Label: plain("yes")}})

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
			// UndoEntry журнал не правит: помечаем запись отменённой, иначе
			// следующий UndoLast снова откатит её, а не предыдущую.
			if err := j.Append(JournalEntry{UndoOf: e.Seq}); err != nil {
				t.Fatalf("%s mark: %v", c.ID, err)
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
